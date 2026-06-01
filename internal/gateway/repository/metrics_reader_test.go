package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestMetricsSQL_GetLatestSystemMetricsRows verifies the system-metrics
// read issues the bound query and hands rows back for caller scanning.
func TestMetricsSQL_GetLatestSystemMetricsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT timestamp, server_id, cpu_usage`).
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
