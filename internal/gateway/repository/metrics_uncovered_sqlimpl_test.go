package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// newMetricsMock builds a regexp-matching sqlmock pair for MetricsSQL tests.
func newMetricsMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock
}

var errMetricsBoom = errors.New("metrics boom")

// --- aggregation Exec wrappers -------------------------------------------

func TestMetricsSQL_RunDailyMetricsAggregation(t *testing.T) {
	db, mock := newMetricsMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`SELECT aggregate_all_metrics_to_daily\(\)`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := NewMetricsSQL(db).RunDailyMetricsAggregation(context.Background()); err != nil {
		t.Fatalf("RunDailyMetricsAggregation: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestMetricsSQL_RunDailyMetricsAggregation_Error(t *testing.T) {
	db, mock := newMetricsMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`SELECT aggregate_all_metrics_to_daily\(\)`).
		WillReturnError(errMetricsBoom)
	if err := NewMetricsSQL(db).RunDailyMetricsAggregation(context.Background()); !errors.Is(err, errMetricsBoom) {
		t.Fatalf("expected errMetricsBoom, got %v", err)
	}
}

func TestMetricsSQL_RunAggregateAllToOneMin(t *testing.T) {
	db, mock := newMetricsMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`SELECT aggregate_all_to_1min\(\)`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := NewMetricsSQL(db).RunAggregateAllToOneMin(context.Background()); err != nil {
		t.Fatalf("RunAggregateAllToOneMin: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestMetricsSQL_RunAggregateAllOneMinToFiveMin(t *testing.T) {
	db, mock := newMetricsMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`SELECT aggregate_all_1min_to_5min\(\)`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := NewMetricsSQL(db).RunAggregateAllOneMinToFiveMin(context.Background()); err != nil {
		t.Fatalf("RunAggregateAllOneMinToFiveMin: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestMetricsSQL_RunAggregateAllFiveMinToHourly(t *testing.T) {
	db, mock := newMetricsMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`SELECT aggregate_all_5min_to_hourly\(\)`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := NewMetricsSQL(db).RunAggregateAllFiveMinToHourly(context.Background()); err != nil {
		t.Fatalf("RunAggregateAllFiveMinToHourly: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- config / count rows --------------------------------------------------

func TestMetricsSQL_GetAggregationConfigRow(t *testing.T) {
	db, mock := newMetricsMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM data_retention_aggregation_config`).
		WillReturnRows(sqlmock.NewRows([]string{"enabled", "ts1", "om5", "fh"}).
			AddRow(true, 1, 5, 60))
	var enabled bool
	var a, b, c int
	if err := NewMetricsSQL(db).GetAggregationConfigRow(context.Background()).Scan(&enabled, &a, &b, &c); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !enabled || a != 1 || b != 5 || c != 60 {
		t.Errorf("unexpected scan: %v %d %d %d", enabled, a, b, c)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestMetricsSQL_CountDailyMetricsLast7Days(t *testing.T) {
	db, mock := newMetricsMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM network_metrics_daily`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(42)))
	n, err := NewMetricsSQL(db).CountDailyMetricsLast7Days(context.Background())
	if err != nil {
		t.Fatalf("CountDailyMetricsLast7Days: %v", err)
	}
	if n != 42 {
		t.Errorf("got %d, want 42", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestMetricsSQL_CountDailyMetricsLast7Days_Error(t *testing.T) {
	db, mock := newMetricsMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM network_metrics_daily`).
		WillReturnError(errMetricsBoom)
	if _, err := NewMetricsSQL(db).CountDailyMetricsLast7Days(context.Background()); !errors.Is(err, errMetricsBoom) {
		t.Fatalf("expected errMetricsBoom, got %v", err)
	}
}

func TestMetricsSQL_RunAggregationFunctionRow(t *testing.T) {
	db, mock := newMetricsMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT \* FROM aggregate_protocol_rollups\(\)`).
		WillReturnRows(sqlmock.NewRows([]string{"rows", "ws", "we", "ms"}).
			AddRow(int64(7), time.Now(), time.Now(), int64(12)))
	var rows, ms int64
	var ws, we time.Time
	if err := NewMetricsSQL(db).RunAggregationFunctionRow(context.Background(), "aggregate_protocol_rollups").Scan(&rows, &ws, &we, &ms); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if rows != 7 || ms != 12 {
		t.Errorf("unexpected scan: %d %d", rows, ms)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestMetricsSQL_RunGapBackfillFunctionRow(t *testing.T) {
	db, mock := newMetricsMock(t)
	defer func() { _ = db.Close() }()
	start := time.Now().Add(-time.Hour)
	end := time.Now()
	mock.ExpectQuery(`SELECT \* FROM backfill_gap_network_metrics\(\$1, \$2\)`).
		WithArgs(start, end).
		WillReturnRows(sqlmock.NewRows([]string{"rows", "ms"}).AddRow(int64(3), int64(9)))
	var rows, ms int64
	if err := NewMetricsSQL(db).RunGapBackfillFunctionRow(context.Background(), "backfill_gap_network_metrics", start, end).Scan(&rows, &ms); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if rows != 3 || ms != 9 {
		t.Errorf("unexpected scan: %d %d", rows, ms)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- dashboard summary rows ----------------------------------------------

func TestMetricsSQL_GetWGAgentSummaryRow(t *testing.T) {
	db, mock := newMetricsMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`WITH active_agents AS`).
		WillReturnRows(sqlmock.NewRows([]string{"total_agents", "wireguard_endpoints", "connected_clients", "total_peers"}).
			AddRow(int64(2), int64(3), int64(5), int64(8)))
	var totalAgents, endpoints, connected, peers int64
	if err := NewMetricsSQL(db).GetWGAgentSummaryRow(context.Background()).Scan(&totalAgents, &endpoints, &connected, &peers); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if totalAgents != 2 || endpoints != 3 || connected != 5 || peers != 8 {
		t.Errorf("unexpected scan: %d %d %d %d", totalAgents, endpoints, connected, peers)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestMetricsSQL_GetVPNProviderPeerStatsRow(t *testing.T) {
	db, mock := newMetricsMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`WHERE wi.interface_role = 'overlay_providers'`).
		WillReturnRows(sqlmock.NewRows([]string{"total", "connected", "healthy"}).
			AddRow(int64(4), int64(3), int64(2)))
	var total, connected, healthy int64
	if err := NewMetricsSQL(db).GetVPNProviderPeerStatsRow(context.Background()).Scan(&total, &connected, &healthy); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if total != 4 || connected != 3 || healthy != 2 {
		t.Errorf("unexpected scan: %d %d %d", total, connected, healthy)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestMetricsSQL_GetUserPeerStatsRow(t *testing.T) {
	db, mock := newMetricsMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`WHERE wi.interface_role != 'overlay_providers'`).
		WillReturnRows(sqlmock.NewRows([]string{"total", "connected"}).AddRow(int64(9), int64(6)))
	var total, connected int64
	if err := NewMetricsSQL(db).GetUserPeerStatsRow(context.Background()).Scan(&total, &connected); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if total != 9 || connected != 6 {
		t.Errorf("unexpected scan: %d %d", total, connected)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestMetricsSQL_GetOpenVPNClientStatsRow(t *testing.T) {
	db, mock := newMetricsMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM openvpn_clients c`).
		WillReturnRows(sqlmock.NewRows([]string{"total", "connected"}).AddRow(int64(11), int64(7)))
	var total, connected int64
	if err := NewMetricsSQL(db).GetOpenVPNClientStatsRow(context.Background()).Scan(&total, &connected); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if total != 11 || connected != 7 {
		t.Errorf("unexpected scan: %d %d", total, connected)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestMetricsSQL_GetOpenVPNExitStatsRow(t *testing.T) {
	db, mock := newMetricsMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM openvpn_overlay_exits`).
		WillReturnRows(sqlmock.NewRows([]string{"total", "connected", "healthy"}).
			AddRow(int64(3), int64(2), int64(2)))
	var total, connected, healthy int64
	if err := NewMetricsSQL(db).GetOpenVPNExitStatsRow(context.Background()).Scan(&total, &connected, &healthy); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if total != 3 || connected != 2 || healthy != 2 {
		t.Errorf("unexpected scan: %d %d %d", total, connected, healthy)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestMetricsSQL_CountActiveIPSecInterfacesRow(t *testing.T) {
	db, mock := newMetricsMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_interfaces WHERE status = 'active'`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(4)))
	var n int64
	if err := NewMetricsSQL(db).CountActiveIPSecInterfacesRow(context.Background()).Scan(&n); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if n != 4 {
		t.Errorf("got %d, want 4", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestMetricsSQL_GetIPSecConnectionStatsRow(t *testing.T) {
	db, mock := newMetricsMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_connections c`).
		WillReturnRows(sqlmock.NewRows([]string{"total", "connected"}).AddRow(int64(6), int64(4)))
	var total, connected int64
	if err := NewMetricsSQL(db).GetIPSecConnectionStatsRow(context.Background()).Scan(&total, &connected); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if total != 6 || connected != 4 {
		t.Errorf("unexpected scan: %d %d", total, connected)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestMetricsSQL_GetVPNAggregatedMetricsRow(t *testing.T) {
	db, mock := newMetricsMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`WITH wg_active_agents AS`).
		WillReturnRows(sqlmock.NewRows([]string{"mbps", "bytes", "lat", "loss"}).
			AddRow(12.5, int64(1000), 3.2, 0.1))
	var mbps, lat, loss float64
	var bytes int64
	if err := NewMetricsSQL(db).GetVPNAggregatedMetricsRow(context.Background()).Scan(&mbps, &bytes, &lat, &loss); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if mbps != 12.5 || bytes != 1000 {
		t.Errorf("unexpected scan: %v %d", mbps, bytes)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestMetricsSQL_GetAgentStatusBreakdownRows(t *testing.T) {
	db, mock := newMetricsMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`WITH active_agents AS`).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("agent-1"))
	rows, err := NewMetricsSQL(db).GetAgentStatusBreakdownRows(context.Background())
	if err != nil {
		t.Fatalf("GetAgentStatusBreakdownRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestMetricsSQL_GetLastVPNMetricTimeRow(t *testing.T) {
	db, mock := newMetricsMock(t)
	defer func() { _ = db.Close() }()
	now := time.Now()
	mock.ExpectQuery(`SELECT MAX\(time\)\s+FROM wireguard_metrics_timeseries`).
		WillReturnRows(sqlmock.NewRows([]string{"max"}).AddRow(now))
	var ts time.Time
	if err := NewMetricsSQL(db).GetLastVPNMetricTimeRow(context.Background()).Scan(&ts); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
