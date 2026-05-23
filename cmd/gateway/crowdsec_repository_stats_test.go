package main

// Targeted tests for crowdsec_repository.go covering the 6 funcs still at 0%%
// coverage after the existing batch / history / reconciliation test files.
// All 6 use the getDB closure pattern; sqlmock fits cleanly.
//
//   GetActiveDecisionsPaginated -- 2 sequential queries (COUNT + SELECT)
//   GetExpiredDecisions        -- single SELECT with 18-column scan
//   ExpireDecisions            -- single stored-function call
//   UpsertDecision             -- conditional flow: SELECT existing -> UPDATE OR CreateDecision fallback
//   GetAlertStatistics         -- COUNT FILTER QueryRow
//   GetDecisionStatistics      -- COUNT FILTER QueryRow

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// newCrowdSecRepoForTest is defined in crowdsec_repository_history_test.go.

// ============================================================================
// GetActiveDecisionsPaginated
// ============================================================================

func TestCrowdSecRepo_GetActiveDecisionsPaginated_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)

	// Step 1: COUNT(*) total
	mock.ExpectQuery(`SELECT COUNT\(\*\)\s+FROM crowdsec_decisions\s+WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(42))

	// Step 2: paginated SELECT with 27 columns
	cols := []string{
		"id", "agent_id", "decision_id", "ip_address", "cidr_range",
		"decision_type", "origin", "scenario", "scope", "value",
		"duration", "created_at", "expires_at", "deleted_at", "is_active",
		"reason", "metadata", "created_by", "updated_at",
		"threat_domain", "threat_category_id", "threat_category_name", "threat_severity",
		"threat_priority", "mitre_tactic_id", "classification_confidence", "classified_at",
	}
	now := time.Now().Truncate(time.Second)
	durationStr := "1h0m0s"
	mock.ExpectQuery(`FROM crowdsec_decisions.*ORDER BY CASE WHEN origin = 'manual'`).
		WithArgs("agent-1", 10, 0).
		WillReturnRows(sqlmock.NewRows(cols).AddRow(
			int64(1), "agent-1", "d1", "1.2.3.4", nil,
			"ban", "crowdsec", "scenario1", "ip", "1.2.3.4",
			&durationStr, now, &now, nil, true,
			nil, []byte(`{"k":"v"}`), nil, &now,
			nil, nil, nil, nil,
			nil, nil, nil, nil,
		))
	got, total, err := r.GetActiveDecisionsPaginated(context.Background(), "agent-1", 10, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if total != 42 {
		t.Errorf("total = %d", total)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
	if got[0].IPAddress.String() != "1.2.3.4" {
		t.Errorf("IPAddress not parsed: %v", got[0].IPAddress)
	}
	if got[0].Duration == nil || got[0].Duration.String() != "1h0m0s" {
		t.Errorf("Duration not parsed: %v", got[0].Duration)
	}
}

func TestCrowdSecRepo_GetActiveDecisionsPaginated_WithTimeRangeFilter(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\).*AND created_at >= NOW\(\) - INTERVAL '24 hours'`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(5))
	cols := []string{
		"id", "agent_id", "decision_id", "ip_address", "cidr_range",
		"decision_type", "origin", "scenario", "scope", "value",
		"duration", "created_at", "expires_at", "deleted_at", "is_active",
		"reason", "metadata", "created_by", "updated_at",
		"threat_domain", "threat_category_id", "threat_category_name", "threat_severity",
		"threat_priority", "mitre_tactic_id", "classification_confidence", "classified_at",
	}
	mock.ExpectQuery(`FROM crowdsec_decisions.*INTERVAL '24 hours'`).
		WithArgs("agent-1", 10, 0).
		WillReturnRows(sqlmock.NewRows(cols))
	_, total, err := r.GetActiveDecisionsPaginated(context.Background(), "agent-1", 10, 0, 24)
	if err != nil {
		t.Fatal(err)
	}
	if total != 5 {
		t.Errorf("total = %d", total)
	}
}

func TestCrowdSecRepo_GetActiveDecisionsPaginated_CountError(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).WillReturnError(errors.New("count boom"))
	if _, _, err := r.GetActiveDecisionsPaginated(context.Background(), "a", 10, 0, 0); err == nil {
		t.Fatal("expected error")
	}
}

func TestCrowdSecRepo_GetActiveDecisionsPaginated_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`FROM crowdsec_decisions`).WillReturnError(errors.New("query boom"))
	if _, _, err := r.GetActiveDecisionsPaginated(context.Background(), "a", 10, 0, 0); err == nil {
		t.Fatal("expected error")
	}
}

func TestCrowdSecRepo_GetActiveDecisionsPaginated_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`FROM crowdsec_decisions`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(1)))
	if _, _, err := r.GetActiveDecisionsPaginated(context.Background(), "a", 10, 0, 0); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// GetExpiredDecisions
// ============================================================================

func TestCrowdSecRepo_GetExpiredDecisions_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	cols := []string{
		"id", "agent_id", "decision_id", "ip_address",
		"decision_type", "origin", "scenario", "scope", "value",
		"duration", "created_at", "expires_at", "deleted_at",
		"is_active", "reason", "metadata", "created_by", "updated_at",
	}
	expiredAt := time.Now().Add(-time.Hour)
	durationStr := "2h0m0s"
	mock.ExpectQuery(`FROM crowdsec_decisions\s+WHERE is_active = true\s+AND expires_at IS NOT NULL`).
		WillReturnRows(sqlmock.NewRows(cols).AddRow(
			int64(7), "agent-1", "d-expired", "5.6.7.8",
			"ban", "crowdsec", "scenario", "ip", "5.6.7.8",
			&durationStr, time.Now(), &expiredAt, nil,
			true, nil, []byte(`{}`), nil, nil,
		))
	got, err := r.GetExpiredDecisions(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
	if got[0].IPAddress.String() != "5.6.7.8" {
		t.Errorf("IPAddress = %v", got[0].IPAddress)
	}
}

func TestCrowdSecRepo_GetExpiredDecisions_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	mock.ExpectQuery(`FROM crowdsec_decisions`).WillReturnError(errors.New("boom"))
	if _, err := r.GetExpiredDecisions(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestCrowdSecRepo_GetExpiredDecisions_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	mock.ExpectQuery(`FROM crowdsec_decisions`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(1)))
	if _, err := r.GetExpiredDecisions(context.Background()); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// ExpireDecisions (single stored-function exec)
// ============================================================================

func TestCrowdSecRepo_ExpireDecisions_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	mock.ExpectExec(`SELECT expire_crowdsec_decisions\(\)`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.ExpireDecisions(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestCrowdSecRepo_ExpireDecisions_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	mock.ExpectExec(`expire_crowdsec_decisions`).WillReturnError(errors.New("boom"))
	if err := r.ExpireDecisions(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// UpsertDecision -- two-branch flow
// ============================================================================

func TestCrowdSecRepo_UpsertDecision_UpdateExistingChanged(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	dur := time.Hour
	expires := now.Add(dur)
	// Step 1: SELECT existing -> returns row
	mock.ExpectQuery(`SELECT id, created_at, origin FROM crowdsec_decisions\s+WHERE agent_id = \$1 AND ip_address = \$2 AND is_active = true LIMIT 1`).
		WithArgs("agent-1", "1.2.3.4").
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "origin"}).AddRow(int64(99), now, "crowdsec"))
	// Step 2: UPDATE with conditional WHERE returns row -> updated_at scanned back
	mock.ExpectQuery(`UPDATE crowdsec_decisions SET\s+decision_id = \$1.*RETURNING updated_at`).
		WillReturnRows(sqlmock.NewRows([]string{"updated_at"}).AddRow(now.Add(time.Minute)))

	decisionID := "d1"
	scenario := "scen1"
	scope := "ip"
	value := "1.2.3.4"
	decision := &CrowdSecDecision{
		AgentID:      "agent-1",
		DecisionID:   &decisionID,
		IPAddress:    net.ParseIP("1.2.3.4"),
		DecisionType: "ban",
		Origin:       "crowdsec",
		Scenario:     &scenario,
		Scope:        &scope,
		Value:        &value,
		Duration:     &dur,
		ExpiresAt:    &expires,
	}
	if err := r.UpsertDecision(context.Background(), decision); err != nil {
		t.Fatal(err)
	}
	if decision.ID != 99 {
		t.Errorf("ID = %d", decision.ID)
	}
}

func TestCrowdSecRepo_UpsertDecision_UpdateExistingNoChange(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`SELECT id, created_at, origin FROM crowdsec_decisions`).
		WithArgs("agent-1", "1.2.3.4").
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "origin"}).AddRow(int64(99), now, "crowdsec"))
	// UPDATE returns sql.ErrNoRows -> conditional WHERE matched zero rows ->
	// production code maps that to "no-op success" and sets UpdatedAt = &existingCreatedAt.
	mock.ExpectQuery(`UPDATE crowdsec_decisions SET`).WillReturnError(sql.ErrNoRows)

	decision := &CrowdSecDecision{
		AgentID:   "agent-1",
		IPAddress: net.ParseIP("1.2.3.4"),
		Origin:    "crowdsec",
	}
	if err := r.UpsertDecision(context.Background(), decision); err != nil {
		t.Fatal(err)
	}
	if decision.ID != 99 {
		t.Errorf("ID not propagated from existing: %d", decision.ID)
	}
	if decision.UpdatedAt == nil {
		t.Error("UpdatedAt should be set to existing CreatedAt on no-op")
	}
}

func TestCrowdSecRepo_UpsertDecision_UpdatePreservesManualOrigin(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	// Existing origin = "manual" -- production code MUST pass "manual" as $3 not "crowdsec".
	mock.ExpectQuery(`SELECT id, created_at, origin FROM crowdsec_decisions`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "origin"}).AddRow(int64(50), now, "manual"))
	mock.ExpectQuery(`UPDATE crowdsec_decisions SET`).
		WithArgs(
			(*string)(nil), "ban", "manual", // <- $3 must be "manual", not the incoming "crowdsec"
			(*string)(nil), (*string)(nil), (*string)(nil),
			(*string)(nil), (*time.Time)(nil), int64(50),
		).
		WillReturnRows(sqlmock.NewRows([]string{"updated_at"}).AddRow(now))
	decision := &CrowdSecDecision{
		AgentID:      "agent-1",
		IPAddress:    net.ParseIP("1.2.3.4"),
		DecisionType: "ban",
		Origin:       "crowdsec", // should be coerced to "manual"
	}
	if err := r.UpsertDecision(context.Background(), decision); err != nil {
		t.Fatal(err)
	}
}

func TestCrowdSecRepo_UpsertDecision_UpdateDBError(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`SELECT id, created_at, origin FROM crowdsec_decisions`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "origin"}).AddRow(int64(1), now, "crowdsec"))
	mock.ExpectQuery(`UPDATE crowdsec_decisions SET`).WillReturnError(errors.New("update boom"))
	decision := &CrowdSecDecision{
		AgentID: "agent-1", IPAddress: net.ParseIP("1.2.3.4"), Origin: "crowdsec",
	}
	if err := r.UpsertDecision(context.Background(), decision); err == nil {
		t.Fatal("expected error")
	}
}

func TestCrowdSecRepo_UpsertDecision_FallbackToCreate(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	// Step 1: SELECT existing -> ErrNoRows (no active decision)
	mock.ExpectQuery(`SELECT id, created_at, origin FROM crowdsec_decisions`).
		WillReturnError(sql.ErrNoRows)
	// Step 2: CreateDecision INSERT — RETURNS id, created_at, updated_at (3 cols).
	// We leave Scenario nil so the taxonomy classification branch is skipped.
	now := time.Now()
	mock.ExpectQuery(`INSERT INTO crowdsec_decisions`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(int64(7), now, now))
	decision := &CrowdSecDecision{
		AgentID: "agent-1", IPAddress: net.ParseIP("8.8.8.8"),
		DecisionType: "ban", Origin: "crowdsec",
	}
	if err := r.UpsertDecision(context.Background(), decision); err != nil {
		t.Fatal(err)
	}
	if decision.ID != 7 {
		t.Errorf("ID not set from INSERT: %d", decision.ID)
	}
}

// ============================================================================
// GetAlertStatistics
// ============================================================================

func TestCrowdSecRepo_GetAlertStatistics_NoTimeRange(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	mock.ExpectQuery(`SELECT\s+COUNT\(\*\) as total_count.*FROM crowdsec_alerts\s+WHERE agent_id = \$1$`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"total", "last_hour", "last_24h"}).AddRow(100, 5, 20))
	stats, err := r.GetAlertStatistics(context.Background(), "agent-1", "")
	if err != nil {
		t.Fatal(err)
	}
	if stats.TotalCount != 100 || stats.LastHour != 5 || stats.Last24h != 20 {
		t.Errorf("stats = %+v", stats)
	}
}

func TestCrowdSecRepo_GetAlertStatistics_WithTimeRange(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	// timeRange = "7d" -> interpolated into INTERVAL '7d'
	mock.ExpectQuery(`FROM crowdsec_alerts.*INTERVAL '7d'`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"total", "last_hour", "last_24h"}).AddRow(10, 1, 3))
	stats, err := r.GetAlertStatistics(context.Background(), "agent-1", "7d")
	if err != nil {
		t.Fatal(err)
	}
	if stats.TotalCount != 10 {
		t.Errorf("TotalCount = %d", stats.TotalCount)
	}
}

func TestCrowdSecRepo_GetAlertStatistics_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	mock.ExpectQuery(`FROM crowdsec_alerts`).WillReturnError(errors.New("boom"))
	if _, err := r.GetAlertStatistics(context.Background(), "a", ""); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetDecisionStatistics
// ============================================================================

func TestCrowdSecRepo_GetDecisionStatistics_NoTimeRange(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	mock.ExpectQuery(`SELECT\s+COUNT\(\*\) as total_count,\s+COUNT\(\*\) FILTER \(WHERE is_active = TRUE\).*FROM crowdsec_decisions\s+WHERE agent_id = \$1$`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{
			"total", "active", "expired", "manual", "community", "ban",
		}).AddRow(500, 200, 300, 10, 150, 250))
	stats, err := r.GetDecisionStatistics(context.Background(), "agent-1", "")
	if err != nil {
		t.Fatal(err)
	}
	if stats.TotalCount != 500 || stats.ManualCount != 10 || stats.BanCount != 250 {
		t.Errorf("stats = %+v", stats)
	}
}

func TestCrowdSecRepo_GetDecisionStatistics_WithTimeRange(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	mock.ExpectQuery(`FROM crowdsec_decisions.*INTERVAL '1h'`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"total", "active", "expired", "manual", "community", "ban"}).
			AddRow(50, 30, 20, 1, 10, 25))
	stats, err := r.GetDecisionStatistics(context.Background(), "agent-1", "1h")
	if err != nil {
		t.Fatal(err)
	}
	if stats.ActiveCount != 30 {
		t.Errorf("ActiveCount = %d", stats.ActiveCount)
	}
}

func TestCrowdSecRepo_GetDecisionStatistics_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	mock.ExpectQuery(`FROM crowdsec_decisions`).WillReturnError(errors.New("boom"))
	if _, err := r.GetDecisionStatistics(context.Background(), "a", ""); err == nil {
		t.Fatal("expected error")
	}
}
