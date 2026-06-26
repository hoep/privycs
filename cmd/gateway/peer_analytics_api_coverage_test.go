package main

// Coverage tests for peer_analytics_api.go.
//
// The single HTTP handler HandleGetPeerAnalytics always responds 200; its four
// adaptive query helpers (getPeerMetricsAdaptive, getPeerTrafficAdaptive,
// getPeerStatsAdaptive, getPeerConnectionHistoryAdaptive) degrade gracefully to
// nil / empty slices on a DB error, so the handler is exercised purely via
// httptest + sqlmock with no real database, network, exec, or agent traffic.
//
// Helper/test names use the distinct "pacov" prefix to avoid colliding with
// other coverage test files in package main.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// pacovGateway builds a Gateway whose dbManager resolves to a mocked *sql.DB and
// returns the mock so the test can register query expectations.
func pacovGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	return &Gateway{
		dbManager:      &DatabaseManager{connectionPool: pool},
		connectionPool: pool,
		agents:         map[string]*AgentConnection{},
	}, mock
}

// pacovMetricsRow returns the single-row metrics result the QueryRow scan expects.
func pacovMetricsRow() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"total_traffic", "active_count", "avg_handshake", "stability", "total_rx", "total_tx",
	}).AddRow(int64(1234), 2, 5.0, 100.0, int64(700), int64(534))
}

func pacovDo(t *testing.T, g *Gateway, target string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	rr := httptest.NewRecorder()
	g.HandleGetPeerAnalytics(rr, req)
	return rr
}

// pacovDecode unmarshals the response body into a PeerMetricsResponse.
func pacovDecode(t *testing.T, rr *httptest.ResponseRecorder) PeerMetricsResponse {
	t.Helper()
	var resp PeerMetricsResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode body: %v (body=%s)", err, rr.Body.String())
	}
	return resp
}

// TestPeerAnalytics_Aggregated1h_NoFilters exercises the default 1h path which
// selects the 1-minute aggregate table and the no-peer-id query branch in all
// four helpers. Every query returns a populated row so the success paths run.
func TestPeerAnalytics_Aggregated1h_NoFilters(t *testing.T) {
	g, mock := pacovGateway(t)
	now := time.Now()

	// metrics (QueryRow)
	mock.ExpectQuery(`peer_deltas`).WillReturnRows(pacovMetricsRow())
	// traffic (Query)
	mock.ExpectQuery(`time_totals`).WillReturnRows(
		sqlmock.NewRows([]string{"time", "rx_bytes", "tx_bytes"}).
			AddRow(now, int64(100), int64(200)).
			AddRow(now.Add(time.Minute), int64(-5), int64(-9)), // negative deltas -> clamped to 0
	)
	// peers (Query)
	mock.ExpectQuery(`all_peers`).WillReturnRows(
		sqlmock.NewRows([]string{
			"id", "peer_name", "interface_name", "agent_id",
			"is_connected", "transfer_rx", "transfer_tx", "last_handshake",
		}).AddRow(7, "peer-a", "wg0", "agent-1", true, int64(10), int64(20), now),
	)
	// connection history (Query)
	mock.ExpectQuery(`is_connected`).WillReturnRows(
		sqlmock.NewRows([]string{"timestamp", "peer_id", "peer_name", "is_connected"}).
			AddRow(now, 7, "peer-a", true),
	)

	rr := pacovDo(t, g, "/api/v1/analytics/peer-metrics?time_range=1h")
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	resp := pacovDecode(t, rr)
	if resp.DataSource.TableName != "peer_traffic_metrics_1min" {
		t.Errorf("table = %q, want peer_traffic_metrics_1min", resp.DataSource.TableName)
	}
	if resp.DataSource.Type != "1min" || !resp.DataSource.IsAggregated {
		t.Errorf("data source type = %q aggregated=%v, want 1min/true", resp.DataSource.Type, resp.DataSource.IsAggregated)
	}
	if resp.Metrics == nil || resp.Metrics.TotalTrafficBytes != 1234 {
		t.Errorf("metrics = %+v, want total_traffic=1234", resp.Metrics)
	}
	if len(resp.Traffic) != 2 || resp.Traffic[1].RxBytes != 0 || resp.Traffic[1].TxBytes != 0 {
		t.Errorf("traffic = %+v, want 2 points with second clamped to 0", resp.Traffic)
	}
	if len(resp.Peers) != 1 || resp.Peers[0].PeerName != "peer-a" {
		t.Errorf("peers = %+v, want one peer-a", resp.Peers)
	}
	if len(resp.ConnectionHistory) != 1 {
		t.Errorf("connection history = %+v, want one point", resp.ConnectionHistory)
	}
}

// TestPeerAnalytics_HourlyWeek_WithFilters exercises the 1w range (hourly table)
// plus agent_id and interface_name filters, which routes through BuildPtmFilter.
func TestPeerAnalytics_HourlyWeek_WithFilters(t *testing.T) {
	g, mock := pacovGateway(t)
	now := time.Now()

	mock.ExpectQuery(`peer_deltas`).WillReturnRows(pacovMetricsRow())
	mock.ExpectQuery(`time_totals`).WillReturnRows(
		sqlmock.NewRows([]string{"time", "rx_bytes", "tx_bytes"}).AddRow(now, int64(50), int64(60)),
	)
	mock.ExpectQuery(`all_peers`).WillReturnRows(
		sqlmock.NewRows([]string{
			"id", "peer_name", "interface_name", "agent_id",
			"is_connected", "transfer_rx", "transfer_tx", "last_handshake",
		}),
	)
	mock.ExpectQuery(`is_connected`).WillReturnRows(
		sqlmock.NewRows([]string{"timestamp", "peer_id", "peer_name", "is_connected"}),
	)

	rr := pacovDo(t, g, "/api/v1/analytics/peer-metrics?time_range=1w&agent_id=agent-9&interface_name=wg3")
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	resp := pacovDecode(t, rr)
	if resp.DataSource.TableName != "peer_traffic_metrics_hourly" || resp.DataSource.Type != "hourly" {
		t.Errorf("data source = %+v, want hourly table", resp.DataSource)
	}
}

// TestPeerAnalytics_DailyMonth_WithPeerID exercises the 1m range (daily table)
// plus a peer_id filter, which routes through the peerID != nil query branches.
func TestPeerAnalytics_DailyMonth_WithPeerID(t *testing.T) {
	g, mock := pacovGateway(t)
	now := time.Now()

	mock.ExpectQuery(`peer_deltas`).WillReturnRows(pacovMetricsRow())
	mock.ExpectQuery(`time_totals`).WillReturnRows(
		sqlmock.NewRows([]string{"time", "rx_bytes", "tx_bytes"}).AddRow(now, int64(1), int64(2)),
	)
	mock.ExpectQuery(`FROM wireguard_peers p`).WillReturnRows(
		sqlmock.NewRows([]string{
			"id", "peer_name", "interface_name", "agent_id",
			"is_connected", "transfer_rx", "transfer_tx", "last_handshake",
		}).AddRow(42, "peer-z", "wg1", "agent-2", false, int64(0), int64(0), nil),
	)
	mock.ExpectQuery(`is_connected`).WillReturnRows(
		sqlmock.NewRows([]string{"timestamp", "peer_id", "peer_name", "is_connected"}).
			AddRow(now, 42, "peer-z", false),
	)

	rr := pacovDo(t, g, "/api/v1/analytics/peer-metrics?time_range=1m&peer_id=42")
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	resp := pacovDecode(t, rr)
	if resp.DataSource.TableName != "peer_traffic_metrics_daily" || resp.DataSource.Type != "daily" {
		t.Errorf("data source = %+v, want daily table", resp.DataSource)
	}
	if len(resp.Peers) != 1 || resp.Peers[0].ID != 42 {
		t.Errorf("peers = %+v, want one peer id=42", resp.Peers)
	}
}

// TestPeerAnalytics_AllQueriesError verifies graceful degradation: every helper
// query fails, but the handler still returns 200 with nil metrics and empty
// slices (never a 500 or panic).
func TestPeerAnalytics_AllQueriesError(t *testing.T) {
	g, mock := pacovGateway(t)

	mock.ExpectQuery(`peer_deltas`).WillReturnError(assertErr("metrics boom"))
	mock.ExpectQuery(`time_totals`).WillReturnError(assertErr("traffic boom"))
	mock.ExpectQuery(`all_peers`).WillReturnError(assertErr("peers boom"))
	mock.ExpectQuery(`is_connected`).WillReturnError(assertErr("history boom"))

	rr := pacovDo(t, g, "/api/v1/analytics/peer-metrics?time_range=1h")
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (graceful degradation)", rr.Code)
	}
	resp := pacovDecode(t, rr)
	if resp.Metrics != nil {
		t.Errorf("metrics = %+v, want nil on query error", resp.Metrics)
	}
	if len(resp.Traffic) != 0 || len(resp.Peers) != 0 || len(resp.ConnectionHistory) != 0 {
		t.Errorf("slices not empty on error: traffic=%d peers=%d history=%d",
			len(resp.Traffic), len(resp.Peers), len(resp.ConnectionHistory))
	}
	if resp.DataSource.DataPoints != 0 {
		t.Errorf("data points = %d, want 0", resp.DataSource.DataPoints)
	}
}

// TestPeerAnalytics_DefaultTimeRange confirms an empty/unknown time_range falls
// back to the 1h / 1-minute table.
func TestPeerAnalytics_DefaultTimeRange(t *testing.T) {
	g, mock := pacovGateway(t)

	mock.ExpectQuery(`peer_deltas`).WillReturnError(assertErr("x"))
	mock.ExpectQuery(`time_totals`).WillReturnError(assertErr("x"))
	mock.ExpectQuery(`all_peers`).WillReturnError(assertErr("x"))
	mock.ExpectQuery(`is_connected`).WillReturnError(assertErr("x"))

	rr := pacovDo(t, g, "/api/v1/analytics/peer-metrics")
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	resp := pacovDecode(t, rr)
	if resp.DataSource.TimeRange != "1h" || resp.DataSource.TableName != "peer_traffic_metrics_1min" {
		t.Errorf("data source = %+v, want default 1h/1min", resp.DataSource)
	}
}

// assertErr is a tiny error helper local to this file.
type pacovErr string

func (e pacovErr) Error() string { return string(e) }

func assertErr(msg string) error { return pacovErr(msg) }
