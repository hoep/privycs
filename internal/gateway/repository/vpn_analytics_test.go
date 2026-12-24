package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

func newVPNAnalyticsRepoForTest(t *testing.T) (*VPNAnalyticsRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewVPNAnalyticsRepository(func() *sql.DB { return db }), mock
}

// ===== Pure-function table selectors =====

func TestVPNAnalytics_SelectWireguardMetricsTable(t *testing.T) {
	t.Parallel()
	r := &VPNAnalyticsRepository{}
	now := time.Now()
	tests := []struct {
		dur  time.Duration
		want string
	}{
		{1 * time.Hour, "wireguard_metrics_1min"},
		{6 * time.Hour, "wireguard_metrics_1min"},
		{7 * time.Hour, "wireguard_metrics_hourly"},
		{7 * 24 * time.Hour, "wireguard_metrics_hourly"},
		{30 * 24 * time.Hour, "wireguard_metrics_daily"},
	}
	for _, tc := range tests {
		if got := r.selectWireguardMetricsTable(now.Add(-tc.dur), now); got != tc.want {
			t.Errorf("dur=%s: got %q, want %q", tc.dur, got, tc.want)
		}
	}
}

func TestVPNAnalytics_SelectPeerTrafficMetricsTable(t *testing.T) {
	t.Parallel()
	r := &VPNAnalyticsRepository{}
	now := time.Now()
	tests := []struct {
		dur  time.Duration
		want string
	}{
		{1 * time.Hour, "peer_traffic_metrics_1min"},
		{6 * time.Hour, "peer_traffic_metrics_1min"},
		{7 * time.Hour, "peer_traffic_metrics_hourly"},
		{30 * 24 * time.Hour, "peer_traffic_metrics_daily"},
	}
	for _, tc := range tests {
		if got := r.selectPeerTrafficMetricsTable(now.Add(-tc.dur), now); got != tc.want {
			t.Errorf("dur=%s: got %q, want %q", tc.dur, got, tc.want)
		}
	}
}

// ===== GetVPNMetrics =====

func TestVPNAnalytics_GetVPNMetrics_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newVPNAnalyticsRepoForTest(t)
	from := time.Now().Add(-1 * time.Hour)
	to := time.Now()

	mock.ExpectQuery(`WITH peers AS`).
		WithArgs("agent-1", from, to).
		WillReturnRows(sqlmock.NewRows([]string{
			"total_traffic", "total_rx", "total_tx", "avg_connected",
			"max_total_peers", "avg_latency", "avg_packet_loss", "row_count",
		}).AddRow(int64(1000), int64(600), int64(400), 0.8, 5, 0.0, 0.0, int64(5)))
	mock.ExpectQuery(`SELECT.*COALESCE\(AVG\(latency_ms\), 0\)`).
		WithArgs("agent-1", from, to).
		WillReturnRows(sqlmock.NewRows([]string{"avg_latency", "avg_packet_loss", "measured"}).
			AddRow(25.5, 0.5, true))

	got, err := r.GetVPNMetrics(context.Background(), "agent-1", from, to)
	if err != nil {
		t.Fatal(err)
	}
	if got.TotalVPNTrafficBytes != 1000 {
		t.Errorf("traffic = %d, want 1000", got.TotalVPNTrafficBytes)
	}
	if got.ConnectionStability != 99.5 {
		t.Errorf("stability = %g, want 99.5", got.ConnectionStability)
	}
	if got.TableUsed == "" {
		t.Error("TableUsed not set")
	}
}

func TestVPNAnalytics_GetVPNMetrics_PrimaryQueryError(t *testing.T) {
	t.Parallel()
	r, mock := newVPNAnalyticsRepoForTest(t)
	mock.ExpectQuery(`WITH peers AS`).
		WillReturnError(errors.New("boom"))
	if _, err := r.GetVPNMetrics(context.Background(), "a", time.Now(), time.Now()); err == nil {
		t.Fatal("expected error")
	}
}

func TestVPNAnalytics_GetVPNMetrics_EnrichmentErrorIgnored(t *testing.T) {
	t.Parallel()
	r, mock := newVPNAnalyticsRepoForTest(t)
	mock.ExpectQuery(`WITH peers AS`).
		WillReturnRows(sqlmock.NewRows([]string{
			"total_traffic", "total_rx", "total_tx", "avg_connected",
			"max_total_peers", "avg_latency", "avg_packet_loss", "row_count",
		}).AddRow(int64(0), int64(0), int64(0), 0.0, 0, 0.0, 0.0, int64(0)))
	mock.ExpectQuery(`COALESCE\(AVG\(latency_ms\), 0\)`).
		WillReturnError(errors.New("enrichment failed"))
	// Production code swallows enrichment error -- the summary should still be returned.
	got, err := r.GetVPNMetrics(context.Background(), "a", time.Now(), time.Now())
	if err != nil {
		t.Errorf("primary should succeed, got %v", err)
	}
	if got == nil {
		t.Fatal("nil summary")
	}
}

// ===== GetVPNTraffic =====

func TestVPNAnalytics_GetVPNTraffic_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newVPNAnalyticsRepoForTest(t)
	now := time.Now()
	rows := sqlmock.NewRows([]string{
		"time", "rx_bytes", "tx_bytes", "connected_peers", "total_peers",
		"avg_latency", "avg_packet_loss",
	}).
		AddRow(now, int64(100), int64(200), 5.0, 10.0, 25.0, 0.1).
		AddRow(now.Add(time.Minute), int64(150), int64(250), 5.0, 10.0, 28.0, 0.0)
	mock.ExpectQuery(`WITH per_interface_deltas AS`).
		WithArgs("agent-1", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(rows)

	got, err := r.GetVPNTraffic(context.Background(), "agent-1", now.Add(-time.Hour), now)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Errorf("got %d rows", len(got))
	}
	if got[0].ConnectedPeers != 5 || got[1].TxBytes != 250 {
		t.Errorf("data mismatch: %+v", got)
	}
}

func TestVPNAnalytics_GetVPNTraffic_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newVPNAnalyticsRepoForTest(t)
	mock.ExpectQuery(`WITH per_interface_deltas`).WillReturnError(errors.New("boom"))
	if _, err := r.GetVPNTraffic(context.Background(), "a", time.Now(), time.Now()); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetPeerStats =====

func TestVPNAnalytics_GetPeerStats_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newVPNAnalyticsRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	cols := []string{
		"protocol", "interface_name", "peer_public_key", "peer_name", "peer_type", "endpoint",
		"connected_ip", "total_rx", "total_tx", "last_handshake", "is_connected", "latency", "loss",
	}
	rows := sqlmock.NewRows(cols).
		AddRow("wireguard", "wg0", "peer-key-1", "Alice", "client", "1.2.3.4:51820", "10.0.0.2",
			int64(1000), int64(500), now, true, 0.0, 0.0).
		AddRow("wireguard", "wg1", "peer-key-1", "Bob", "client", "5.6.7.8:51820", "10.0.0.3",
			int64(200), int64(100), now.Add(-time.Hour), false, 0.0, 0.0)
	mock.ExpectQuery(`FROM peer_traffic_metrics_1min`).
		WithArgs("agent-1", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(rows)
	// Enrichment query
	mock.ExpectQuery(`interface_name, peer_public_key,\s+COALESCE\(AVG\(latency_ms\), 0\)`).
		WithArgs("agent-1", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"interface_name", "peer_public_key", "avg_latency", "avg_packet_loss"}).
			AddRow("wg0", "peer-key-1", 25.0, 0.0).
			AddRow("wg1", "peer-key-1", 30.0, 0.1))

	got, err := r.GetPeerStats(context.Background(), "agent-1", time.Now().Add(-1*time.Hour), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d, want 2", len(got))
	}
	if got[0].ConnectionStatus != "connected" || got[1].ConnectionStatus != "disconnected" {
		t.Errorf("status mismatch: %+v", got)
	}
	if got[0].TotalTrafficBytes != 1500 {
		t.Errorf("traffic sum wrong: %d", got[0].TotalTrafficBytes)
	}
	// Both use the same key on different interfaces.
	if got[0].AvgLatencyMs != 25.0 || got[1].AvgLatencyMs != 30.0 {
		t.Errorf("enrichment didn't apply: %g", got[0].AvgLatencyMs)
	}
}

func TestVPNAnalytics_GetPeerStats_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newVPNAnalyticsRepoForTest(t)
	mock.ExpectQuery(`FROM peer_traffic_metrics_`).
		WillReturnError(errors.New("boom"))
	if _, err := r.GetPeerStats(context.Background(), "a", time.Now(), time.Now()); err == nil {
		t.Fatal("expected error")
	}
}

func TestVPNAnalytics_GetPeerStats_EnrichmentErrorIgnored(t *testing.T) {
	t.Parallel()
	r, mock := newVPNAnalyticsRepoForTest(t)
	cols := []string{
		"protocol", "interface_name", "peer_public_key", "peer_name", "peer_type", "endpoint",
		"connected_ip", "total_rx", "total_tx", "last_handshake", "is_connected", "latency", "loss",
	}
	mock.ExpectQuery(`FROM peer_traffic_metrics_`).
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow("wireguard", "wg0", "k", "n", "client", "", "", int64(0), int64(0), time.Now(), false, 0.0, 0.0))
	mock.ExpectQuery(`interface_name, peer_public_key,\s+COALESCE\(AVG\(latency_ms\), 0\)`).
		WillReturnError(errors.New("enrichment failed"))
	got, err := r.GetPeerStats(context.Background(), "a", time.Now(), time.Now())
	if err != nil {
		t.Errorf("primary should succeed, got %v", err)
	}
	if len(got) != 1 {
		t.Errorf("expected 1 stat, got %d", len(got))
	}
}

// The peer_traffic rollups store the bytes of each bucket (deltas), so the
// summary must SUM them per peer, like GetPeerStats. MAX - MIN of deltas
// showed a few KB for hundreds of KB of traffic.
func TestVPNAnalytics_GetVPNMetrics_SumsRollupDeltas(t *testing.T) {
	t.Parallel()
	r, mock := newVPNAnalyticsRepoForTest(t)
	from := time.Now().Add(-1 * time.Hour)
	to := time.Now()
	mock.ExpectQuery(`SUM\(rx_bytes\) AS rx, SUM\(tx_bytes\) AS tx`).
		WithArgs("agent-1", from, to).
		WillReturnRows(sqlmock.NewRows([]string{
			"total_traffic", "total_rx", "total_tx", "avg_connected",
			"max_total_peers", "avg_latency", "avg_packet_loss", "row_count",
		}).AddRow(int64(0), int64(0), int64(0), 0.0, 0, 0.0, 0.0, int64(0)))
	mock.ExpectQuery(`COALESCE\(AVG\(latency_ms\), 0\)`).
		WillReturnRows(sqlmock.NewRows([]string{"avg_latency", "avg_packet_loss", "measured"}).AddRow(0.0, 0.0, false))
	if _, err := r.GetVPNMetrics(context.Background(), "agent-1", from, to); err != nil {
		t.Fatalf("summary must sum the rollup deltas: %v", err)
	}
}
