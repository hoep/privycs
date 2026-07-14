package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestMetricsSQL_GetLatestSystemMetricsRows verifies the system-metrics
// read issues the bound query and hands rows back for caller scanning.
//
// The expectation used to pin `SELECT timestamp, server_id, cpu_usage`. None of
// those columns exist: system_metrics_timeseries is keyed (time, agent_id) and
// carries cpu_usage_percent/memory_used_percent/..., so the query failed with
// ERROR: column "timestamp" does not exist on every call and GET /api/metrics
// never returned a row. The columns are now aliased back to the names the
// caller scans and emits as JSON keys.
//
// The FROM clause is pinned deliberately. system_metrics_timeseries is the only
// table whose agent_id holds real agent IDs; switching to the similarly-named
// server_metrics_timeseries would PREPARE fine and return zero rows for every
// agent -- a silent empty response instead of a loud failure. Pinning the table
// keeps that trap closed.
func TestMetricsSQL_GetLatestSystemMetricsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT time\s+AS timestamp,\s+agent_id\s+AS server_id,\s+cpu_usage_percent\s+AS cpu_usage[\s\S]*FROM system_metrics_timeseries`).
		WithArgs("agentA", 10).
		WillReturnRows(sqlmock.NewRows([]string{"server_id"}).AddRow("agentA"))

	rows, err := NewMetricsSQL(db).GetLatestSystemMetricsRows(context.Background(), "agentA", 10)
	if err != nil {
		t.Fatalf("GetLatestSystemMetricsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestMetricsSQL_CountActiveOpenVPNInterfacesRow verifies the active
// interface count projection.
func TestMetricsSQL_CountActiveOpenVPNInterfacesRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_interfaces WHERE status = 'active'`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))

	var n int
	if err := NewMetricsSQL(db).CountActiveOpenVPNInterfacesRow(context.Background()).Scan(&n); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if n != 3 {
		t.Errorf("got %d, want 3", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
