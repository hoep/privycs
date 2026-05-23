package main

// Tests for crowdsec_repository_history.go:
//   - GetDecisionsHistoryByOrigin (the main query, 22-column result set)
//   - convertIntervalToPostgreSQL (mapping helper)
//   - convertIntervalToPostgreSQLInterval (mapping helper)

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// newCrowdSecRepoForTest returns a CrowdSecRepository whose getDB() closure
// resolves to the sqlmock-backed *sql.DB.
func newCrowdSecRepoForTest(t *testing.T) (*CrowdSecRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewCrowdSecRepository(func() *sql.DB { return db }), mock
}

// decisionsHistoryColumns enumerates the 22 columns returned by the query.
var decisionsHistoryColumns = []string{
	"time", "active_bans", "new_bans", "expired_bans",
	"reconnaissance", "unauthorized_access", "execution_exploitation",
	"command_control", "exfiltration_impact", "policy_reputation",
	"new_reconnaissance", "new_unauthorized_access", "new_execution_exploitation",
	"new_command_control", "new_exfiltration_impact", "new_policy_reputation",
	"expired_reconnaissance", "expired_unauthorized_access", "expired_execution_exploitation",
	"expired_command_control", "expired_exfiltration_impact", "expired_policy_reputation",
}

func TestGetDecisionsHistoryByOrigin_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	from := time.Now().Add(-24 * time.Hour)
	to := time.Now()
	rows := sqlmock.NewRows(decisionsHistoryColumns).
		AddRow(from, 10, 2, 1, 3, 2, 1, 1, 1, 2, 1, 1, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0).
		AddRow(to, 11, 1, 0, 3, 2, 1, 1, 2, 2, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0)

	mock.ExpectQuery(`WITH time_series AS`).
		WithArgs(from, to, "15 minutes").
		WillReturnRows(rows)

	got, err := r.GetDecisionsHistoryByOrigin(context.Background(), from, to, "1d", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 rows, got %d", len(got))
	}
	if got[0]["active_bans"] != 10 {
		t.Errorf("first row mismatch: %+v", got[0])
	}
}

func TestGetDecisionsHistoryByOrigin_WithOriginAndAgentFilters(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	from := time.Now().Add(-1 * time.Hour)
	to := time.Now()
	mock.ExpectQuery(`AND origin = \$4`).
		WithArgs(from, to, "1 minute", "crowdsec", "agent-1").
		WillReturnRows(sqlmock.NewRows(decisionsHistoryColumns))

	_, err := r.GetDecisionsHistoryByOrigin(context.Background(), from, to, "1h", "crowdsec", "agent-1")
	if err != nil {
		t.Fatal(err)
	}
}

func TestGetDecisionsHistoryByOrigin_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	mock.ExpectQuery(`WITH time_series AS`).
		WillReturnError(errors.New("connection lost"))
	_, err := r.GetDecisionsHistoryByOrigin(context.Background(), time.Now(), time.Now(), "1h", "", "")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestGetDecisionsHistoryByOrigin_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	// Wrong-typed column to force Scan error: time column receives a string.
	bad := sqlmock.NewRows(decisionsHistoryColumns).
		AddRow("not-a-time", 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
	mock.ExpectQuery(`WITH time_series AS`).WillReturnRows(bad)
	if _, err := r.GetDecisionsHistoryByOrigin(context.Background(), time.Now(), time.Now(), "1h", "", ""); err == nil {
		t.Fatal("expected scan error")
	}
}

func TestGetDecisionsHistoryByOrigin_EmptyResult(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	mock.ExpectQuery(`WITH time_series AS`).
		WillReturnRows(sqlmock.NewRows(decisionsHistoryColumns))
	got, err := r.GetDecisionsHistoryByOrigin(context.Background(), time.Now(), time.Now(), "1h", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("empty result expected, got %v", got)
	}
}

// ===== interval converters (pure functions, no DB) =====

func TestConvertIntervalToPostgreSQL(t *testing.T) {
	t.Parallel()
	tests := map[string]string{
		"1h":      "hour",
		"1d":      "day",
		"24h":     "day",
		"1W":      "week",
		"1M":      "month",
		"1Y":      "year",
		"unknown": "hour", // default fallback
	}
	for in, want := range tests {
		if got := convertIntervalToPostgreSQL(in); got != want {
			t.Errorf("convertIntervalToPostgreSQL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestConvertIntervalToPostgreSQLInterval(t *testing.T) {
	t.Parallel()
	tests := map[string]string{
		"1h":      "1 minute",
		"1d":      "15 minutes",
		"24h":     "15 minutes",
		"1W":      "1 hour",
		"1M":      "6 hours",
		"1Y":      "1 day",
		"unknown": "1 minute", // default fallback
	}
	for in, want := range tests {
		if got := convertIntervalToPostgreSQLInterval(in); got != want {
			t.Errorf("convertIntervalToPostgreSQLInterval(%q) = %q, want %q", in, got, want)
		}
	}
}
