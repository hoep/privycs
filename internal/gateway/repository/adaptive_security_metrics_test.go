package repository

// Tests for adaptive_security_metrics_repository.go.
//
// This repo wraps a services.MetricsTableSelector that reads from a
// repositories.RetentionConfigRepository interface. We use a minimal in-test
// fake of that interface (the 7 unused methods stub-return defaults; only
// GetActive is meaningful) so we can drive the adaptive table selection
// from test code.

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/dataretention/domain/entities"
	"github.com/hoep/privycs/pkg/testutil"
)

// ============================================================================
// Fake RetentionConfigRepository for the table selector.
// Only GetActive is meaningful; all other methods stub-return defaults.
// ============================================================================

type fakeRetentionRepo struct {
	activeFn func() (*entities.RetentionConfig, error)
}

func (f *fakeRetentionRepo) Create(context.Context, *entities.RetentionConfig) error {
	return nil
}
func (f *fakeRetentionRepo) GetActive(ctx context.Context) (*entities.RetentionConfig, error) {
	return f.activeFn()
}
func (f *fakeRetentionRepo) GetByID(context.Context, int64) (*entities.RetentionConfig, error) {
	return nil, nil
}
func (f *fakeRetentionRepo) GetByPreset(context.Context, entities.Preset) ([]*entities.RetentionConfig, error) {
	return nil, nil
}
func (f *fakeRetentionRepo) Update(context.Context, *entities.RetentionConfig) error { return nil }
func (f *fakeRetentionRepo) Delete(context.Context, int64) error                     { return nil }
func (f *fakeRetentionRepo) GetHistory(context.Context, int) ([]*entities.RetentionConfig, error) {
	return nil, nil
}
func (f *fakeRetentionRepo) GetDB() *sql.DB { return nil }

// generousRetention returns a config that makes ALL retention tiers
// effectively unbounded so the selector always picks the optimal tier
// for the requested time range.
func generousRetention() *entities.RetentionConfig {
	return &entities.RetentionConfig{
		ID:                   1,
		Preset:               entities.PresetBalanced,
		RawRetentionHours:    24 * 30,     // 30 days
		OneMinRetentionDays:  30 * 12,     // 12 months
		FiveMinRetentionDays: 30 * 12,     //
		HourlyRetentionDays:  30 * 12,     //
		DailyRetentionDays:   30 * 12 * 5, // 5 years
		CleanupEnabled:       true,
		DryRun:               false,
		Enabled:              true,
	}
}

// rawOnlyRetention triggers the "cleanup disabled -> raw" branch in the selector
// (so we hit the queryRawMetrics path in production).
func rawOnlyRetention() *entities.RetentionConfig {
	return &entities.RetentionConfig{
		ID:             1,
		CleanupEnabled: false, // <- triggers raw-table path
		Enabled:        true,
	}
}

// ============================================================================
// NewAdaptiveSecurityMetricsRepository
// ============================================================================

func TestNewAdaptiveSecurityMetricsRepository(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	fake := &fakeRetentionRepo{activeFn: func() (*entities.RetentionConfig, error) {
		return generousRetention(), nil
	}}
	r := NewAdaptiveSecurityMetricsRepository(db, fake)
	if r == nil || r.db == nil || r.tableSelector == nil {
		t.Fatal("constructor did not initialise repo")
	}
}

// ============================================================================
// GetSecurityMetricsCommon -- RAW path (CleanupEnabled=false)
// Production calls queryRawMetrics which uses date_trunc('minute', timestamp)
// and GROUP BY -- it queries the base table 'security_metrics_common'.
// ============================================================================

func TestAdaptiveSecMetricsRepo_GetSecurityMetricsCommon_RawPath(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	fake := &fakeRetentionRepo{activeFn: func() (*entities.RetentionConfig, error) {
		return rawOnlyRetention(), nil
	}}
	r := NewAdaptiveSecurityMetricsRepository(db, fake)

	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM security_metrics_common\s+WHERE timestamp >= \$1 AND timestamp <= \$2`).
		WithArgs(now.Add(-time.Hour), now).
		WillReturnRows(sqlmock.NewRows([]string{
			"timestamp", "alerts_generated", "active_threats", "block_decisions_total",
			"events_processed_total", "events_processed_ok", "events_processed_failed",
			"processing_success_rate", "memory_usage_mb", "cpu_usage_percent", "collection_duration_ms",
		}).AddRow(now, int64(10), int64(5), int64(20),
			int64(1000), int64(950), int64(50),
			95.5, 128.0, 12.3, 250.0))

	results, sel, err := r.GetSecurityMetricsCommon(context.Background(), now.Add(-time.Hour), now, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if sel == nil || sel.TableName != "security_metrics_common" {
		t.Errorf("unexpected selection: %+v", sel)
	}
	if len(results) != 1 {
		t.Fatalf("len = %d", len(results))
	}
	got := results[0]
	if got.AlertsGenerated != 10 || got.MemoryUsageMb != 128 || got.CpuUsagePercent != 12.3 {
		t.Errorf("scan unpacked wrong: %+v", got)
	}
}

// ============================================================================
// GetSecurityMetricsCommon -- RAW path with agentID + source filters
// Both optional pointer params append AND clauses -> exercises argIdx
// increment loops.
// ============================================================================

func TestAdaptiveSecMetricsRepo_GetSecurityMetricsCommon_RawWithFilters(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	fake := &fakeRetentionRepo{activeFn: func() (*entities.RetentionConfig, error) {
		return rawOnlyRetention(), nil
	}}
	r := NewAdaptiveSecurityMetricsRepository(db, fake)

	now := time.Now().Truncate(time.Second)
	agentID := "agent-1"
	source := "crowdsec"
	mock.ExpectQuery(`FROM security_metrics_common\s+WHERE timestamp >= \$1 AND timestamp <= \$2\s+AND agent_id = \$3\s+AND source = \$4`).
		WithArgs(now.Add(-time.Hour), now, "agent-1", "crowdsec").
		WillReturnRows(sqlmock.NewRows([]string{
			"timestamp", "alerts_generated", "active_threats", "block_decisions_total",
			"events_processed_total", "events_processed_ok", "events_processed_failed",
			"processing_success_rate", "memory_usage_mb", "cpu_usage_percent", "collection_duration_ms",
		}))

	results, _, err := r.GetSecurityMetricsCommon(context.Background(), now.Add(-time.Hour), now, &agentID, &source)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 0 {
		t.Errorf("expected empty, got %d", len(results))
	}
}

// ============================================================================
// GetSecurityMetricsCommon -- AGGREGATED path
// Provide a generous retention so the selector picks an aggregated tier
// (e.g. _5min for 1-day query window).
// ============================================================================

func TestAdaptiveSecMetricsRepo_GetSecurityMetricsCommon_AggregatedPath(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	fake := &fakeRetentionRepo{activeFn: func() (*entities.RetentionConfig, error) {
		return generousRetention(), nil
	}}
	r := NewAdaptiveSecurityMetricsRepository(db, fake)

	now := time.Now().Truncate(time.Second)
	start := now.Add(-24 * time.Hour) // 1D -> _5min aggregation per the selector
	// Pattern just matches "FROM security_metrics_common_" because the exact
	// suffix depends on the selector's optimization rules.
	mock.ExpectQuery(`FROM security_metrics_common_\w+\s+WHERE time >= \$1 AND time <= \$2`).
		WithArgs(start, now).
		WillReturnRows(sqlmock.NewRows([]string{
			"timestamp", "alerts_generated", "active_threats", "block_decisions_total",
			"events_processed_total", "events_processed_ok", "events_processed_failed",
			"processing_success_rate", "memory_usage_mb", "cpu_usage_percent", "collection_duration_ms",
		}).AddRow(now, int64(100), int64(50), int64(200),
			int64(5000), int64(4900), int64(100),
			98.0, 256.5, 25.7, 300.0))

	results, sel, err := r.GetSecurityMetricsCommon(context.Background(), start, now, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if sel == nil || sel.TableName == "security_metrics_common" {
		t.Errorf("expected aggregated table, got: %+v", sel)
	}
	if len(results) != 1 || results[0].AlertsGenerated != 100 {
		t.Errorf("scan failed: %+v", results)
	}
}

// ============================================================================
// GetSecurityMetricsCommon -- table-selector error path (GetActive fails)
// ============================================================================

func TestAdaptiveSecMetricsRepo_GetSecurityMetricsCommon_SelectorError(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	fake := &fakeRetentionRepo{activeFn: func() (*entities.RetentionConfig, error) {
		return nil, errors.New("retention boom")
	}}
	r := NewAdaptiveSecurityMetricsRepository(db, fake)
	now := time.Now()
	_, _, err := r.GetSecurityMetricsCommon(context.Background(), now.Add(-time.Hour), now, nil, nil)
	if err == nil {
		t.Fatal("expected selector error to propagate")
	}
}

// ============================================================================
// GetSecurityMetricsCommon -- query exec error (RAW path)
// ============================================================================

func TestAdaptiveSecMetricsRepo_GetSecurityMetricsCommon_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	fake := &fakeRetentionRepo{activeFn: func() (*entities.RetentionConfig, error) {
		return rawOnlyRetention(), nil
	}}
	r := NewAdaptiveSecurityMetricsRepository(db, fake)
	now := time.Now()
	mock.ExpectQuery(`FROM security_metrics_common`).WillReturnError(errors.New("query boom"))
	_, _, err := r.GetSecurityMetricsCommon(context.Background(), now.Add(-time.Hour), now, nil, nil)
	if err == nil {
		t.Fatal("expected query error")
	}
}

// ============================================================================
// scanMetricsRows -- error path tested by handing a row with too few cols
// through GetSecurityMetricsCommon
// ============================================================================

func TestAdaptiveSecMetricsRepo_scanMetricsRows_ScanError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	fake := &fakeRetentionRepo{activeFn: func() (*entities.RetentionConfig, error) {
		return rawOnlyRetention(), nil
	}}
	r := NewAdaptiveSecurityMetricsRepository(db, fake)
	now := time.Now()
	mock.ExpectQuery(`FROM security_metrics_common`).
		WillReturnRows(sqlmock.NewRows([]string{"timestamp"}).AddRow(now))
	_, _, err := r.GetSecurityMetricsCommon(context.Background(), now.Add(-time.Hour), now, nil, nil)
	if err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// GetTableAvailability
// ============================================================================

func TestAdaptiveSecMetricsRepo_GetTableAvailability_Happy(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	fake := &fakeRetentionRepo{activeFn: func() (*entities.RetentionConfig, error) {
		return generousRetention(), nil
	}}
	r := NewAdaptiveSecurityMetricsRepository(db, fake)
	got, err := r.GetTableAvailability(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	common, ok := got["common"].(map[string]interface{})
	if !ok {
		t.Fatalf("missing 'common' key: %+v", got)
	}
	// All four keys should exist (raw / 1min / 5min / hourly) with non-empty values.
	for _, key := range []string{"raw", "1min", "5min", "hourly"} {
		v, ok := common[key]
		if !ok {
			t.Errorf("missing key 'common.%s'", key)
		}
		if s, _ := v.(string); s == "" {
			t.Errorf("'common.%s' has empty string value", key)
		}
	}
}

func TestAdaptiveSecMetricsRepo_GetTableAvailability_Error(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	fake := &fakeRetentionRepo{activeFn: func() (*entities.RetentionConfig, error) {
		return nil, errors.New("config boom")
	}}
	r := NewAdaptiveSecurityMetricsRepository(db, fake)
	_, err := r.GetTableAvailability(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
}
