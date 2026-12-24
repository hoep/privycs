package repository

// Tests for network_analytics_repository.go.
//
// The repo uses adaptive table selection (1min/5min/hourly/daily) based on
// query duration -- the SQL is dynamically built with the table name
// interpolated via fmt.Sprintf and bound parameters $1/$2/$3. Tests use
// regex matchers that match any of the table-name variants so we don't
// have to mirror the production table-selection logic in test arguments.

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

func newNetworkAnalyticsRepoForTest(t *testing.T) (*NetworkAnalyticsRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewNetworkAnalyticsRepository(func() *sql.DB { return db }), mock
}

// ============================================================================
// selectNetworkMetricsTable (pure function, 5 branches)
// ============================================================================

func TestNetworkAnalyticsRepo_selectNetworkMetricsTable(t *testing.T) {
	t.Parallel()
	r := &NetworkAnalyticsRepository{}
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		dur  time.Duration
		want string
	}{
		{"1H", 30 * time.Minute, "network_metrics_1min"},
		{"exactly 1H", time.Hour, "network_metrics_1min"},
		{"1D", 6 * time.Hour, "network_metrics_5min"},
		{"exactly 24H", 24 * time.Hour, "network_metrics_5min"},
		{"1W", 3 * 24 * time.Hour, "network_metrics_hourly"},
		{"exactly 7D", 7 * 24 * time.Hour, "network_metrics_hourly"},
		{"1M", 15 * 24 * time.Hour, "network_metrics_daily"},
		{"exactly 30D", 30 * 24 * time.Hour, "network_metrics_daily"},
		{"1Y", 365 * 24 * time.Hour, "network_metrics_daily"},
	}
	for _, c := range cases {
		got := r.selectNetworkMetricsTable(now, now.Add(c.dur))
		if got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
}

// ============================================================================
// getTableType + getGranularity (pure switch maps)
// ============================================================================

func TestGetTableType(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"network_metrics_1min":   "1min",
		"network_metrics_5min":   "5min",
		"network_metrics_hourly": "hourly",
		"network_metrics_daily":  "daily",
		"unknown_table":          "raw",
		"":                       "raw",
	}
	for in, want := range cases {
		if got := getTableType(in); got != want {
			t.Errorf("getTableType(%q) = %q want %q", in, got, want)
		}
	}
}

func TestGetGranularity(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"network_metrics_1min":   "1 minute",
		"network_metrics_5min":   "5 minutes",
		"network_metrics_hourly": "hourly",
		"network_metrics_daily":  "daily",
		"weird_table":            "raw (unaggregated)",
	}
	for in, want := range cases {
		if got := getGranularity(in); got != want {
			t.Errorf("getGranularity(%q) = %q want %q", in, got, want)
		}
	}
}

// ============================================================================
// NewNetworkAnalyticsRepository
// ============================================================================

func TestNewNetworkAnalyticsRepository(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	r := NewNetworkAnalyticsRepository(func() *sql.DB { return db })
	if r == nil || r.getDB == nil {
		t.Fatal("constructor did not initialise repo")
	}
	if r.getDB() != db {
		t.Error("getDB closure not stored correctly")
	}
}

// ============================================================================
// GetNetworkMetrics
// ============================================================================

func TestNetworkAnalyticsRepo_GetNetworkMetrics_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newNetworkAnalyticsRepoForTest(t)
	from := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	to := from.Add(time.Hour) // -> network_metrics_1min
	// 7 cols: total_traffic, total_rx, total_tx, total_rx_packets, total_tx_packets, active_interfaces, row_count
	mock.ExpectQuery(`SUM\(rx_bytes \+ tx_bytes\) FILTER.*FROM network_metrics_1min`).
		WithArgs("agent-1", from, to).
		WillReturnRows(sqlmock.NewRows([]string{
			"total_traffic", "total_rx", "total_tx",
			"total_rx_packets", "total_tx_packets",
			"active_interfaces", "row_count",
		}).AddRow(int64(2_000_000), int64(1_500_000), int64(500_000), int64(1500), int64(500), 3, int64(60)))
	got, err := r.GetNetworkMetrics(context.Background(), "agent-1", from, to)
	if err != nil {
		t.Fatal(err)
	}
	if got.TotalTrafficBytes != 2_000_000 || got.ActiveInterfaces != 3 {
		t.Errorf("summary = %+v", got)
	}
	// Bandwidth: 2MB * 8 = 16Mb in 3600s = ~0.00444 Mbps
	if got.AvgBandwidthMbps <= 0 {
		t.Errorf("AvgBandwidthMbps not calculated: %f", got.AvgBandwidthMbps)
	}
	if got.NetworkEfficiency <= 0 {
		t.Errorf("NetworkEfficiency not calculated: %f", got.NetworkEfficiency)
	}
	if got.TableName != "network_metrics_1min" || got.TableType != "1min" || got.Granularity != "1 minute" {
		t.Errorf("table metadata wrong: %+v", got)
	}
	if got.RowsReturned != 60 {
		t.Errorf("RowsReturned = %d", got.RowsReturned)
	}
}

func TestNetworkAnalyticsRepo_GetNetworkMetrics_ZeroTraffic(t *testing.T) {
	t.Parallel()
	r, mock := newNetworkAnalyticsRepoForTest(t)
	from := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	to := from.Add(time.Hour)
	// All-zero values -> AvgBandwidthMbps stays 0 (divide-by-positive-duration but zero traffic)
	// NetworkEfficiency stays 0 (no traffic to divide).
	mock.ExpectQuery(`FROM network_metrics_`).
		WillReturnRows(sqlmock.NewRows([]string{
			"total_traffic", "total_rx", "total_tx",
			"total_rx_packets", "total_tx_packets",
			"active_interfaces", "row_count",
		}).AddRow(int64(0), int64(0), int64(0), int64(0), int64(0), 0, int64(0)))
	got, err := r.GetNetworkMetrics(context.Background(), "agent-1", from, to)
	if err != nil {
		t.Fatal(err)
	}
	if got.AvgBandwidthMbps != 0 || got.NetworkEfficiency != 0 {
		t.Errorf("expected zero metrics: %+v", got)
	}
}

func TestNetworkAnalyticsRepo_GetNetworkMetrics_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newNetworkAnalyticsRepoForTest(t)
	mock.ExpectQuery(`FROM network_metrics_`).WillReturnError(errors.New("boom"))
	from := time.Now()
	to := from.Add(time.Hour)
	if _, err := r.GetNetworkMetrics(context.Background(), "a", from, to); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetNetworkTraffic (time-series)
// ============================================================================

func TestNetworkAnalyticsRepo_GetNetworkTraffic_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newNetworkAnalyticsRepoForTest(t)
	from := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	to := from.Add(24 * time.Hour) // -> network_metrics_5min
	t1 := from.Add(5 * time.Minute)
	t2 := from.Add(10 * time.Minute)
	mock.ExpectQuery(`SELECT time, SUM\(rx_bytes\).*FROM network_metrics_5min`).
		WithArgs("agent-1", from, to).
		WillReturnRows(sqlmock.NewRows([]string{"time", "rx_bytes", "tx_bytes", "rx_packets", "tx_packets"}).
			AddRow(t1, int64(1000), int64(500), int64(10), int64(5)).
			AddRow(t2, int64(2000), int64(1000), int64(20), int64(10)))
	got, err := r.GetNetworkTraffic(context.Background(), "agent-1", from, to)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
	if got[0].RxBytes != 1000 || got[1].TxPackets != 10 {
		t.Errorf("points = %+v", got)
	}
}

func TestNetworkAnalyticsRepo_GetNetworkTraffic_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newNetworkAnalyticsRepoForTest(t)
	mock.ExpectQuery(`FROM network_metrics_`).WillReturnError(errors.New("boom"))
	from := time.Now()
	to := from.Add(time.Hour)
	if _, err := r.GetNetworkTraffic(context.Background(), "a", from, to); err == nil {
		t.Fatal("expected error")
	}
}

func TestNetworkAnalyticsRepo_GetNetworkTraffic_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newNetworkAnalyticsRepoForTest(t)
	mock.ExpectQuery(`FROM network_metrics_`).
		WillReturnRows(sqlmock.NewRows([]string{"time"}).AddRow(time.Now()))
	from := time.Now()
	to := from.Add(time.Hour)
	if _, err := r.GetNetworkTraffic(context.Background(), "a", from, to); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// GetInterfaceStats (per-interface aggregation with uptime calculation)
// ============================================================================

func TestNetworkAnalyticsRepo_GetInterfaceStats_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newNetworkAnalyticsRepoForTest(t)
	from := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	to := from.Add(7 * 24 * time.Hour) // -> network_metrics_hourly
	mock.ExpectQuery(`SELECT interface_name, COALESCE\(SUM\(rx_bytes\).*FROM network_metrics_hourly`).
		WithArgs("agent-1", from, to).
		WillReturnRows(sqlmock.NewRows([]string{
			"interface_name", "total_rx", "total_tx",
			"total_rx_packets", "total_tx_packets",
			"avg_speed", "status", "data_points", "up_points",
		}).
			AddRow("eth0", int64(1_000_000), int64(500_000), int64(1000), int64(500),
				1000.0, "up", 100, 95).
			AddRow("eth1", int64(0), int64(0), int64(0), int64(0),
				0.0, "down", 100, 0))
	got, err := r.GetInterfaceStats(context.Background(), "agent-1", from, to)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
	if got[0].TotalTrafficBytes != 1_500_000 {
		t.Errorf("Total = %d (rx+tx not summed)", got[0].TotalTrafficBytes)
	}
	if got[0].UptimePercent != 95.0 {
		t.Errorf("Uptime%% = %f (expected 95)", got[0].UptimePercent)
	}
	if got[1].UptimePercent != 0 {
		t.Errorf("eth1 uptime should be 0%%, got %f", got[1].UptimePercent)
	}
}

func TestNetworkAnalyticsRepo_GetInterfaceStats_ZeroDataPoints(t *testing.T) {
	t.Parallel()
	r, mock := newNetworkAnalyticsRepoForTest(t)
	from := time.Now()
	to := from.Add(time.Hour)
	mock.ExpectQuery(`FROM network_metrics_`).
		WillReturnRows(sqlmock.NewRows([]string{
			"interface_name", "total_rx", "total_tx",
			"total_rx_packets", "total_tx_packets",
			"avg_speed", "status", "data_points", "up_points",
		}).AddRow("eth0", int64(0), int64(0), int64(0), int64(0),
			0.0, "unknown", 0, 0))
	got, err := r.GetInterfaceStats(context.Background(), "agent-1", from, to)
	if err != nil {
		t.Fatal(err)
	}
	// data_points == 0 -> skip uptime calculation -> stays 0.
	if got[0].UptimePercent != 0 {
		t.Errorf("expected 0%% uptime, got %f", got[0].UptimePercent)
	}
}

func TestNetworkAnalyticsRepo_GetInterfaceStats_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newNetworkAnalyticsRepoForTest(t)
	mock.ExpectQuery(`FROM network_metrics_`).WillReturnError(errors.New("boom"))
	from := time.Now()
	to := from.Add(time.Hour)
	if _, err := r.GetInterfaceStats(context.Background(), "a", from, to); err == nil {
		t.Fatal("expected error")
	}
}

func TestNetworkAnalyticsRepo_GetInterfaceStats_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newNetworkAnalyticsRepoForTest(t)
	mock.ExpectQuery(`FROM network_metrics_`).
		WillReturnRows(sqlmock.NewRows([]string{"interface_name"}).AddRow("eth0"))
	from := time.Now()
	to := from.Add(time.Hour)
	if _, err := r.GetInterfaceStats(context.Background(), "a", from, to); err == nil {
		t.Fatal("expected scan error")
	}
}
