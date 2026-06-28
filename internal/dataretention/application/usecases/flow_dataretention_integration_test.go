//go:build integration

package usecases

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/dataretention/domain/entities"
	"github.com/hoep/privycs/internal/dataretention/infrastructure/persistence"
	"github.com/hoep/privycs/internal/test/containers"
)

// TestFlowDataRetention drives the data-retention critical flow
// (policy -> job execution) end-to-end against a REAL PostgreSQL container
// (PG17 + the full golang-migrate baseline). No sqlmock, no fakes: every layer
// below the test is production code -- the real PostgresRetentionConfigRepository,
// the real PostgresJobLogRepository, the real TriggerAggregationUseCase, and the
// real plpgsql aggregation functions shipped in the migration baseline.
//
// The flow exercised:
//
//  1. POLICY        -- A retention policy (balanced preset) is persisted through
//     the real config repository and asserted to be the GetActive() policy.
//  2. SEED RAW      -- Raw system_metrics_timeseries rows are inserted inside the
//     window the aggregate_system_to_1min() function consumes (NOW-1min .. now,
//     truncated so they fall in v_window_start <= time < v_window_end), for two
//     distinct agents -> two 1-min buckets.
//  3. EXECUTE JOB   -- TriggerAggregationUseCase.Execute(tier=1min) runs the real
//     SQL aggregation functions against the real DB. This is the production
//     "job execution" path: it creates a job-log row (running), invokes the
//     aggregate_*_to_1min() functions, then updates the job-log row to succeeded.
//  4. ASSERT EFFECT -- The aggregation MOVED data: system_metrics_1min now holds
//     the two aggregated buckets; the returned output reports them; and a
//     data_retention_job_log row exists in status 'succeeded' with the expected
//     tier/type and a recorded duration (the audit/job-log effect).
func TestFlowDataRetention(t *testing.T) {
	db := containers.PostgresContainer(t)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// The golang-migrate baseline is a pg_dump that pins the session
	// search_path to '' (empty). Production deployments run with 'public' in
	// the path, which is what the (unqualified) repository SQL relies on. Align
	// the container pool with the production search_path so we exercise the real
	// repository queries verbatim. ALTER DATABASE applies to every pooled
	// connection this test opens.
	if _, err := db.ExecContext(ctx, `ALTER DATABASE privycs SET search_path TO public`); err != nil {
		t.Fatalf("set search_path to public: %v", err)
	}
	// Force fresh connections so the new default search_path takes effect.
	db.SetMaxIdleConns(0)

	const drFlowAgentA = "drflow-agent-a"
	const drFlowAgentB = "drflow-agent-b"

	// --- 1. POLICY: persist + activate a retention policy via the real repo. ---
	configRepo := persistence.NewPostgresRetentionConfigRepository(db)

	policy, err := entities.NewRetentionConfig(entities.PresetBalanced, "drflow-admin")
	if err != nil {
		t.Fatalf("build retention policy: %v", err)
	}
	policy.ChangeReason = "integration flow seed"
	if err := configRepo.Create(ctx, policy); err != nil {
		t.Fatalf("create retention policy: %v", err)
	}
	if policy.ID == 0 {
		t.Fatal("expected retention policy to receive a generated ID")
	}

	active, err := configRepo.GetActive(ctx)
	if err != nil {
		t.Fatalf("get active retention policy: %v", err)
	}
	if active.ID != policy.ID {
		t.Fatalf("active policy ID = %d, want %d", active.ID, policy.ID)
	}
	if active.Preset != entities.PresetBalanced || !active.Enabled {
		t.Fatalf("active policy mismatch: preset=%s enabled=%v", active.Preset, active.Enabled)
	}

	// --- 2. SEED RAW: rows inside the aggregate_system_to_1min() window. ---
	//
	// The function aggregates system_metrics_timeseries WHERE
	//   time >= date_trunc('minute', NOW()-'1 minute') - '2 minutes'
	//   AND  time <  date_trunc('minute', NOW()-'1 minute')
	// i.e. roughly the [NOW-3min, NOW-1min) window. We anchor the seed at the
	// truncated minute one minute before that upper bound so all rows land in a
	// single, deterministic minute bucket per agent.
	bucketMinute := time.Now().Add(-2 * time.Minute).Truncate(time.Minute)
	seedTimes := []time.Time{
		bucketMinute.Add(5 * time.Second),
		bucketMinute.Add(20 * time.Second),
		bucketMinute.Add(40 * time.Second),
	}
	for _, agent := range []string{drFlowAgentA, drFlowAgentB} {
		for i, ts := range seedTimes {
			drFlowInsertSystemMetric(ctx, t, db, agent, ts, float64(10+i))
		}
	}

	// Sanity: raw rows are present before aggregation runs.
	if got := drFlowCountRows(ctx, t, db,
		`SELECT count(*) FROM system_metrics_timeseries WHERE agent_id IN ($1, $2)`,
		drFlowAgentA, drFlowAgentB); got != int64(len(seedTimes)*2) {
		t.Fatalf("seeded raw rows = %d, want %d", got, len(seedTimes)*2)
	}
	// Precondition: the 1min target has no rows for our agents yet.
	if got := drFlowCountRows(ctx, t, db,
		`SELECT count(*) FROM system_metrics_1min WHERE agent_id IN ($1, $2)`,
		drFlowAgentA, drFlowAgentB); got != 0 {
		t.Fatalf("system_metrics_1min should start empty for test agents, got %d", got)
	}

	// --- 3. EXECUTE JOB: run the real aggregation use case against the DB. ---
	jobLogRepo := persistence.NewPostgresJobLogRepository(db)
	aggUC := NewTriggerAggregationUseCase(jobLogRepo, db)

	out, err := aggUC.Execute(ctx, &TriggerAggregationInput{
		Tier:            entities.JobTier1Min,
		TriggeredByUser: "drflow-admin",
		DryRun:          false,
	})
	if err != nil {
		t.Fatalf("aggregation job execution failed: %v", err)
	}
	if out == nil || out.JobLog == nil {
		t.Fatal("aggregation returned nil output/job-log")
	}

	// --- 4a. ASSERT EFFECT: data was aggregated into the 1min tier table. ---
	agg := drFlowCountRows(ctx, t, db,
		`SELECT count(*) FROM system_metrics_1min WHERE agent_id IN ($1, $2)`,
		drFlowAgentA, drFlowAgentB)
	if agg != 2 {
		t.Fatalf("system_metrics_1min rows after aggregation = %d, want 2 (one bucket per agent)", agg)
	}

	// The job output must report at least the rows we aggregated and name the
	// system_metrics table among the processed tables. (The shared container DB
	// may have other agents' raw rows, so use >= for the count.)
	if out.RowsProcessed < 2 {
		t.Fatalf("output RowsProcessed = %d, want >= 2", out.RowsProcessed)
	}
	if !drFlowContainsSubstr(out.TablesProcessed, "system_metrics") {
		t.Fatalf("expected system_metrics among processed tables, got %v", out.TablesProcessed)
	}

	// --- 4b. ASSERT EFFECT: a succeeded job-log row was recorded (audit). ---
	jobLog := out.JobLog
	if jobLog.ID == 0 {
		t.Fatal("expected job-log row to receive a generated ID")
	}

	persisted, err := jobLogRepo.GetByID(ctx, jobLog.ID)
	if err != nil {
		t.Fatalf("reload job-log row: %v", err)
	}
	if persisted.Status != entities.JobStatusSucceeded {
		t.Fatalf("job-log status = %s, want %s", persisted.Status, entities.JobStatusSucceeded)
	}
	if persisted.JobType != entities.JobTypeAggregation {
		t.Fatalf("job-log type = %s, want %s", persisted.JobType, entities.JobTypeAggregation)
	}
	if persisted.Tier == nil || *persisted.Tier != entities.JobTier1Min {
		t.Fatalf("job-log tier = %v, want %s", persisted.Tier, entities.JobTier1Min)
	}
	if persisted.TriggeredBy != entities.TriggerSourceManual {
		t.Fatalf("job-log trigger = %s, want %s", persisted.TriggeredBy, entities.TriggerSourceManual)
	}
	if persisted.EndTime == nil {
		t.Fatal("succeeded job-log must have an end_time recorded")
	}
	if persisted.Metrics.DurationMS == nil {
		t.Fatal("succeeded job-log must have duration_ms recorded")
	}

	// And it must be findable through the production query path used by the UI.
	if rate, err := jobLogRepo.GetSuccessRate(ctx, entities.JobTypeAggregation, time.Now().Add(-time.Hour)); err != nil {
		t.Fatalf("get success rate: %v", err)
	} else if rate <= 0 {
		t.Fatalf("aggregation success rate = %.2f, want > 0", rate)
	}

	t.Logf("data-retention flow OK: policy=%d active, aggregated %d 1min rows, job-log #%d succeeded (%d ms)",
		policy.ID, agg, persisted.ID, *persisted.Metrics.DurationMS)
}

// drFlowInsertSystemMetric inserts one raw system_metrics_timeseries row at the
// given time for the given agent. Only the NOT NULL columns (time, agent_id)
// plus a couple of representative numeric columns are set; everything else falls
// back to the schema defaults.
func drFlowInsertSystemMetric(ctx context.Context, t *testing.T, db *sql.DB, agentID string, ts time.Time, cpu float64) {
	t.Helper()
	_, err := db.ExecContext(ctx, `
		INSERT INTO system_metrics_timeseries (
			time, agent_id, cpu_usage_percent, memory_used_percent,
			network_total_rx_bytes, network_total_tx_bytes
		) VALUES ($1, $2, $3, $4, $5, $6)
	`, ts, agentID, cpu, cpu+1.0, int64(1000+int(cpu)), int64(2000+int(cpu)))
	if err != nil {
		t.Fatalf("insert system_metrics_timeseries (%s @ %s): %v", agentID, ts, err)
	}
}

// drFlowCountRows runs a COUNT(*) query and returns the scalar result.
func drFlowCountRows(ctx context.Context, t *testing.T, db *sql.DB, query string, args ...interface{}) int64 {
	t.Helper()
	var n int64
	if err := db.QueryRowContext(ctx, query, args...).Scan(&n); err != nil {
		t.Fatalf("count query failed (%s): %v", query, err)
	}
	return n
}

// drFlowContainsSubstr reports whether any element of items contains sub.
func drFlowContainsSubstr(items []string, sub string) bool {
	for _, it := range items {
		if len(sub) == 0 {
			return true
		}
		if drFlowIndexOf(it, sub) >= 0 {
			return true
		}
	}
	return false
}

// drFlowIndexOf is a tiny substring search to avoid importing strings just for
// one call site (keeps the helper set self-contained).
func drFlowIndexOf(s, sub string) int {
	n, m := len(s), len(sub)
	if m == 0 {
		return 0
	}
	for i := 0; i+m <= n; i++ {
		if s[i:i+m] == sub {
			return i
		}
	}
	return -1
}
