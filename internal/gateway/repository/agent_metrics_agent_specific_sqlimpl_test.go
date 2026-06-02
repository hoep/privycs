package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestAgentMetricsAgentSpecificSQL_GetSystemMetricsTimeseriesRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM system_metrics_timeseries\s+WHERE agent_id = \$1.+ORDER BY time DESC\s+LIMIT \$2`).
		WithArgs("agentA", 150).
		WillReturnRows(sqlmock.NewRows([]string{"time"}).AddRow("t"))

	rows, err := NewAgentMetricsAgentSpecificSQL(db).GetSystemMetricsTimeseriesRows(context.Background(), "agentA", 150)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestAgentMetricsAgentSpecificSQL_GetNetworkMetricsDeltaRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)WITH time_aggregated AS.+FROM network_metrics_timeseries.+with_deltas AS.+ORDER BY time ASC`).
		WithArgs("agentA", 50).
		WillReturnRows(sqlmock.NewRows([]string{"time"}).AddRow("t"))

	rows, err := NewAgentMetricsAgentSpecificSQL(db).GetNetworkMetricsDeltaRows(context.Background(), "agentA", 50)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestAgentMetricsAgentSpecificSQL_GetClientBreakdownRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)wireguard_clients,.+openvpn_clients,.+ipsec_clients`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"wg", "ovpn", "ipsec"}).AddRow(3, 2, 1))

	var wg, ovpn, ips int
	if err := NewAgentMetricsAgentSpecificSQL(db).GetClientBreakdownRow(context.Background(), "agentA").Scan(&wg, &ovpn, &ips); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if wg != 3 || ovpn != 2 || ips != 1 {
		t.Errorf("got wg=%d ovpn=%d ips=%d", wg, ovpn, ips)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestAgentMetricsAgentSpecificSQL_GetWGClientHistoryRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)WITH time_buckets AS.+wg_buckets AS.+wg_exit_buckets AS.+ORDER BY tb.bucket ASC\s+LIMIT 30`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"bucket", "wg_clients"}).AddRow("t", 5))

	rows, err := NewAgentMetricsAgentSpecificSQL(db).GetWGClientHistoryRows(context.Background(), "agentA")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestAgentMetricsAgentSpecificSQL_GetOpenVPNCurrentClientCountRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM openvpn_clients oc.+FROM openvpn_overlay_exits ooe`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(4))

	var n int
	if err := NewAgentMetricsAgentSpecificSQL(db).GetOpenVPNCurrentClientCountRow(context.Background(), "agentA").Scan(&n); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if n != 4 {
		t.Errorf("n = %d, want 4", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestAgentMetricsAgentSpecificSQL_GetIPSecCurrentClientCountRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM ipsec_connections ic.+FROM ipsec_overlay_exits ioe`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(2))

	var n int
	if err := NewAgentMetricsAgentSpecificSQL(db).GetIPSecCurrentClientCountRow(context.Background(), "agentA").Scan(&n); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if n != 2 {
		t.Errorf("n = %d, want 2", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestAgentMetricsAgentSpecificSQL_GetWGCurrentClientCountRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)SELECT COUNT\(\*\) FROM wireguard_peers wp.+WHERE wp.is_connected = true AND wi.agent_id = \$1`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(7))

	var n int
	if err := NewAgentMetricsAgentSpecificSQL(db).GetWGCurrentClientCountRow(context.Background(), "agentA").Scan(&n); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if n != 7 {
		t.Errorf("n = %d, want 7", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
