package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestPrometheusMetricsSQL_ListWGExitHealthRows verifies the WG exit-health
// reader filters on overlay_providers.
func TestPrometheusMetricsSQL_ListWGExitHealthRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM wireguard_peers p\s+JOIN wireguard_interfaces i.*interface_role = 'overlay_providers'`).
		WillReturnRows(sqlmock.NewRows([]string{"peer_name", "country", "health_status", "latency_ms", "is_connected"}).
			AddRow("exit-de", "DE", "healthy", 12.0, true))

	rows, err := NewPrometheusMetricsSQL(db).ListWGExitHealthRows(context.Background())
	if err != nil {
		t.Fatalf("ListWGExitHealthRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPrometheusMetricsSQL_ListOpenVPNExitHealthRows verifies the OpenVPN
// exit-health reader.
func TestPrometheusMetricsSQL_ListOpenVPNExitHealthRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM openvpn_overlay_exits\s+ORDER BY exit_name`).
		WillReturnRows(sqlmock.NewRows([]string{"exit_name", "country", "health_status", "latency_ms", "is_active"}).
			AddRow("ovpn-de", "DE", "healthy", 15.0, true))

	rows, err := NewPrometheusMetricsSQL(db).ListOpenVPNExitHealthRows(context.Background())
	if err != nil {
		t.Fatalf("ListOpenVPNExitHealthRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPrometheusMetricsSQL_GetLatestSystemMetricsRow verifies the latest-
// snapshot read.
func TestPrometheusMetricsSQL_GetLatestSystemMetricsRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM system_metrics_timeseries\s+ORDER BY time DESC LIMIT 1`).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "cpu", "mem_pct", "mem_total", "mem_used", "disk_used", "disk_total", "load1", "rx", "tx"}).
			AddRow("agent-1", 10.5, 40.0, int64(8e9), int64(3e9), 20.0, 100.0, 0.5, int64(1000), int64(2000)))

	var agentID string
	var cpu, memPct, diskU, diskT, load1 float64
	var memTotal, memUsed, rx, tx int64
	err = NewPrometheusMetricsSQL(db).GetLatestSystemMetricsRow(context.Background()).
		Scan(&agentID, &cpu, &memPct, &memTotal, &memUsed, &diskU, &diskT, &load1, &rx, &tx)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if agentID != "agent-1" {
		t.Errorf("got %q", agentID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
