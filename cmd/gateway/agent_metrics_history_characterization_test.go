package main

// Characterization (behavior-pinning) tests for the DB-touching branches of
// the handlers in agent_metrics_history.go. These pin the CURRENT observable
// HTTP status + key response-body facts as a safety net before a future
// refactor. The validation/guard branches (limit bounds) are already covered
// by agent_metrics_history_validation_test.go and are NOT duplicated here.

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// errCharDB is a sentinel DB error used to drive the db-error -> 500 branches.
var errCharDB = errors.New("characterization: simulated db failure")

// newMetricsHistoryTestGateway builds a *Gateway backed by go-sqlmock. The
// metricsReader is wired to the same pool so GetVPNAggregatedMetrics works.
func newMetricsHistoryTestGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	return &Gateway{
		dbManager: &DatabaseManager{
			connectionPool: pool,
			metricsReader:  &DatabaseMetricsReader{connectionPool: pool},
		},
		agents: map[string]*AgentConnection{},
	}, mock
}

func newMetricsHistoryHandler(t *testing.T) (*AgentMetricsAPIHandler, sqlmock.Sqlmock) {
	t.Helper()
	gw, mock := newMetricsHistoryTestGateway(t)
	return &AgentMetricsAPIHandler{gateway: gw}, mock
}

// expectedMetricsServerID mirrors the handler's default serverID (the host's own
// metrics key) so the mock arg matches the dynamic identity, not "privycs-server".
func expectedMetricsServerID(h *AgentMetricsAPIHandler) string {
	_, id := gatewayMetricsIdentity(h.gateway)
	return id
}

// ---------------------------------------------------------------------------
// handleServerMetricsHistory
// ---------------------------------------------------------------------------

func TestCharServerMetricsHistory_Happy_200(t *testing.T) {
	h, mock := newMetricsHistoryHandler(t)

	ts := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	rows := sqlmock.NewRows([]string{"timestamp", "cpu_usage_percent", "memory_usage_percent", "disk_usage_percent"}).
		AddRow(ts, 12.5, 34.0, 56.0).
		AddRow(ts.Add(time.Second), 13.0, 35.0, 57.0)
	mock.ExpectQuery("FROM server_metrics_timeseries").
		WithArgs(expectedMetricsServerID(h), 30).
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.handleServerMetricsHistory(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var resp ServerMetricsHistoryResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Count != 2 || len(resp.Data) != 2 {
		t.Errorf("want count 2, got %d (data=%d)", resp.Count, len(resp.Data))
	}
	if resp.Source != "database_historical" {
		t.Errorf("source = %q", resp.Source)
	}
	if resp.IntervalSeconds != 2 {
		t.Errorf("interval = %d", resp.IntervalSeconds)
	}
	// Handler reverses rows to chronological order (oldest first): the second
	// DB row (cpu 13.0) ends up first.
	if resp.Data[0].CPUUsagePercent != 13.0 {
		t.Errorf("reverse order not applied: first cpu = %v", resp.Data[0].CPUUsagePercent)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestCharServerMetricsHistory_Empty_200(t *testing.T) {
	h, mock := newMetricsHistoryHandler(t)

	rows := sqlmock.NewRows([]string{"timestamp", "cpu_usage_percent", "memory_usage_percent", "disk_usage_percent"})
	mock.ExpectQuery("FROM server_metrics_timeseries").
		WithArgs(expectedMetricsServerID(h), 30).
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.handleServerMetricsHistory(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	var resp ServerMetricsHistoryResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Count != 0 {
		t.Errorf("want count 0, got %d", resp.Count)
	}
}

func TestCharServerMetricsHistory_DBError_500(t *testing.T) {
	h, mock := newMetricsHistoryHandler(t)

	mock.ExpectQuery("FROM server_metrics_timeseries").
		WithArgs(expectedMetricsServerID(h), 30).
		WillReturnError(errCharDB)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.handleServerMetricsHistory(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "server metrics history") {
		t.Errorf("error wording: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// handleVPNMetricsHistory
// ---------------------------------------------------------------------------

func TestCharVPNMetricsHistory_Happy_200(t *testing.T) {
	h, mock := newMetricsHistoryHandler(t)

	ts := time.Date(2026, 2, 2, 0, 0, 0, 0, time.UTC)
	// total_throughput_bytes = 2 MiB => 2.0 MB/s
	rows := sqlmock.NewRows([]string{"time", "avg_latency", "total_throughput_bytes"}).
		AddRow(ts, 15.0, float64(2*1024*1024)).
		AddRow(ts.Add(time.Second), nil, nil)
	// With no ?agent_id the handler first looks up the most-recently-active agent.
	mock.ExpectQuery("SELECT agent_id FROM wireguard_metrics_timeseries").
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("agent-privycs-dev"))
	mock.ExpectQuery("FROM wireguard_metrics_timeseries").
		WithArgs("agent-privycs-dev", 30).
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.handleVPNMetricsHistory(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var resp VPNMetricsHistoryResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Count != 2 {
		t.Errorf("want count 2, got %d", resp.Count)
	}
	if resp.Source != "database_historical" {
		t.Errorf("source = %q", resp.Source)
	}
	// After reversal the NULL row is first -> latency 0, throughput 0.
	if resp.Data[0].VPNLatencyMS != 0 || resp.Data[0].VPNThroughputMBPerSec != 0 {
		t.Errorf("nullable handling: latency=%v thr=%v", resp.Data[0].VPNLatencyMS, resp.Data[0].VPNThroughputMBPerSec)
	}
	// The non-null row: 2 MiB/s converted to MB/s == 2.0.
	if resp.Data[1].VPNThroughputMBPerSec != 2.0 {
		t.Errorf("throughput conversion: got %v want 2.0", resp.Data[1].VPNThroughputMBPerSec)
	}
	if resp.Data[1].VPNLatencyMS != 15.0 {
		t.Errorf("latency: got %v want 15.0", resp.Data[1].VPNLatencyMS)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestCharVPNMetricsHistory_DBError_500(t *testing.T) {
	h, mock := newMetricsHistoryHandler(t)

	mock.ExpectQuery("SELECT agent_id FROM wireguard_metrics_timeseries").
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("agent-privycs-dev"))
	mock.ExpectQuery("FROM wireguard_metrics_timeseries").
		WithArgs("agent-privycs-dev", 30).
		WillReturnError(errCharDB)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.handleVPNMetricsHistory(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "VPN metrics history") {
		t.Errorf("error wording: %s", w.Body.String())
	}
}

// With an explicit ?agent_id the handler skips the latest-agent lookup and
// queries that agent directly.
func TestCharVPNMetricsHistory_ExplicitAgentID_NoLookup(t *testing.T) {
	h, mock := newMetricsHistoryHandler(t)

	ts := time.Date(2026, 2, 2, 0, 0, 0, 0, time.UTC)
	rows := sqlmock.NewRows([]string{"time", "avg_latency", "total_throughput_bytes"}).
		AddRow(ts, 9.0, float64(1024*1024))
	mock.ExpectQuery("FROM wireguard_metrics_timeseries").
		WithArgs("agent-xyz", 30).
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/x?agent_id=agent-xyz", nil)
	w := httptest.NewRecorder()
	h.handleVPNMetricsHistory(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations (a stray lookup query means the param was ignored): %v", err)
	}
}

// A custom ?server_id overrides the default for the server-metrics endpoint.
func TestCharServerMetricsHistory_ExplicitServerID(t *testing.T) {
	h, mock := newMetricsHistoryHandler(t)

	ts := time.Date(2026, 2, 2, 0, 0, 0, 0, time.UTC)
	rows := sqlmock.NewRows([]string{"timestamp", "cpu_usage_percent", "memory_usage_percent", "disk_usage_percent"}).
		AddRow(ts, 12.5, 34.0, 56.0)
	mock.ExpectQuery("FROM server_metrics_timeseries").
		WithArgs("edge-01", 30).
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/x?server_id=edge-01", nil)
	w := httptest.NewRecorder()
	h.handleServerMetricsHistory(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// handleCurrentBandwidth (via DatabaseManager.GetVPNAggregatedMetrics)
// ---------------------------------------------------------------------------

func TestCharCurrentBandwidth_Happy_200(t *testing.T) {
	h, mock := newMetricsHistoryHandler(t)

	rows := sqlmock.NewRows([]string{"total_bandwidth_mbps", "total_traffic_bytes", "avg_latency_ms", "avg_packet_loss"}).
		AddRow(42.5, int64(1000), 7.0, 0.0)
	mock.ExpectQuery("total_bandwidth_mbps").
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.handleCurrentBandwidth(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var resp BandwidthResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.TotalBandwidthMbps != 42.5 {
		t.Errorf("bandwidth = %v want 42.5", resp.TotalBandwidthMbps)
	}
	if resp.Source != "database_aggregated" {
		t.Errorf("source = %q", resp.Source)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestCharCurrentBandwidth_DBError_500(t *testing.T) {
	h, mock := newMetricsHistoryHandler(t)

	mock.ExpectQuery("total_bandwidth_mbps").
		WillReturnError(errCharDB)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.handleCurrentBandwidth(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "bandwidth") {
		t.Errorf("error wording: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// handleBandwidthHistory
// ---------------------------------------------------------------------------

func TestCharBandwidthHistory_Happy_200(t *testing.T) {
	h, mock := newMetricsHistoryHandler(t)

	ts := time.Date(2026, 3, 3, 0, 0, 0, 0, time.UTC)
	rows := sqlmock.NewRows([]string{"time", "rx_bytes_per_sec", "tx_bytes_per_sec", "bandwidth_mbps"}).
		AddRow(ts, int64(1000), int64(2000), 0.0228).
		AddRow(ts.Add(5*time.Second), int64(1500), int64(2500), 0.0305)
	// Default limit is 50; query is invoked with (limit+1, limit) == (51, 50).
	mock.ExpectQuery("FROM bucketed").
		WithArgs(51, 50).
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.handleBandwidthHistory(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var resp BandwidthHistoryResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Count != 2 {
		t.Errorf("want count 2, got %d", resp.Count)
	}
	if resp.Source != "database_raw_timeseries" {
		t.Errorf("source = %q", resp.Source)
	}
	// No reversal in this handler: data stays in query (ASC) order.
	if resp.Data[0].RxBytesPerSec != 1000 || resp.Data[0].TxBytesPerSec != 2000 {
		t.Errorf("first point rx/tx = %d/%d", resp.Data[0].RxBytesPerSec, resp.Data[0].TxBytesPerSec)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestCharBandwidthHistory_DBError_500(t *testing.T) {
	h, mock := newMetricsHistoryHandler(t)

	mock.ExpectQuery("FROM bucketed").
		WithArgs(51, 50).
		WillReturnError(errCharDB)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.handleBandwidthHistory(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "bandwidth history") {
		t.Errorf("error wording: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// handleConnectedClientsHistory
// ---------------------------------------------------------------------------

// The "1w" range is the simplest query (single SELECT FROM
// connected_clients_12hourly), so it is the representative happy/empty/error
// branch.
func TestCharConnectedClientsHistory_1w_Happy_200(t *testing.T) {
	h, mock := newMetricsHistoryHandler(t)

	ts := time.Date(2026, 4, 4, 0, 0, 0, 0, time.UTC)
	rows := sqlmock.NewRows([]string{"time", "total_connected_clients"}).
		AddRow(ts, 5).
		AddRow(ts.Add(12*time.Hour), 7)
	// 1w => limit 14.
	mock.ExpectQuery("FROM connected_clients_12hourly").
		WithArgs(14).
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"range": "1w"})
	w := httptest.NewRecorder()
	h.handleConnectedClientsHistory(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var resp ConnectedClientsHistoryResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Count != 2 {
		t.Errorf("want count 2, got %d", resp.Count)
	}
	if resp.Range != "1w" {
		t.Errorf("range = %q want 1w", resp.Range)
	}
	if resp.Source != "database_historical" {
		t.Errorf("source = %q", resp.Source)
	}
	// Reversed to chronological order: DB row 2 (7) becomes first.
	if resp.Data[0].ConnectedClients != 7 {
		t.Errorf("reverse order: first = %d want 7", resp.Data[0].ConnectedClients)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestCharConnectedClientsHistory_1mo_Happy_200(t *testing.T) {
	h, mock := newMetricsHistoryHandler(t)

	ts := time.Date(2026, 5, 5, 0, 0, 0, 0, time.UTC)
	rows := sqlmock.NewRows([]string{"time", "total_connected_clients"}).
		AddRow(ts, 3)
	// 1mo => limit 30, table connected_clients_daily.
	mock.ExpectQuery("FROM connected_clients_daily").
		WithArgs(30).
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"range": "1mo"})
	w := httptest.NewRecorder()
	h.handleConnectedClientsHistory(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var resp ConnectedClientsHistoryResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Range != "1mo" {
		t.Errorf("range = %q want 1mo", resp.Range)
	}
	if resp.Count != 1 {
		t.Errorf("count = %d want 1", resp.Count)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestCharConnectedClientsHistory_1w_DBError_500(t *testing.T) {
	h, mock := newMetricsHistoryHandler(t)

	mock.ExpectQuery("FROM connected_clients_12hourly").
		WithArgs(14).
		WillReturnError(errCharDB)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"range": "1w"})
	w := httptest.NewRecorder()
	h.handleConnectedClientsHistory(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "connected clients history") {
		t.Errorf("error wording: %s", w.Body.String())
	}
}
