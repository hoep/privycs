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

// TestMetricsSQL_GetInterfaceCountsRow verifies the counts per protocol and
// of the running interfaces.
func TestMetricsSQL_GetInterfaceCountsRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM openvpn_interfaces WHERE interface_role <> 'overlay_providers'`).
		WillReturnRows(sqlmock.NewRows([]string{"openvpn", "ipsec", "running"}).AddRow(3, 2, 7))

	var openvpn, ipsec, running int
	if err := NewMetricsSQL(db).GetInterfaceCountsRow(context.Background()).Scan(&openvpn, &ipsec, &running); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if openvpn != 3 || ipsec != 2 || running != 7 {
		t.Errorf("got %d %d %d", openvpn, ipsec, running)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
