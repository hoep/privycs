package main

// Characterization (behavior-pinning) tests for the HTTP handlers in
// agent_metrics_agent_specific.go. These pin the CURRENT observable behavior
// (HTTP status + key JSON body facts) of every reachable branch of each
// handler:
//
//   handleAgentSystemHistory   -- dbManager nil 503, db-error 500, happy 200
//   handleAgentNetworkHistory  -- dbManager nil 503, db-error 500, happy 200
//   handleAgentClientBreakdown -- missing-id 400, db nil 503, db-error 500, happy 200
//   handleAgentClientHistory   -- missing-id 400, db nil 503, db-error 500, happy 200
//
// They assert behavior as it is TODAY (a refactor safety net), NOT as it
// "should" be. Surprising behavior is pinned with a CONTRACT PIN / SUSPECTED
// BUG comment.
//
// SUSPECTED BUG (pinned, not fixed) -- INCONSISTENT empty-agentId handling
// across the four handlers in this file:
//   * handleAgentClientBreakdown and handleAgentClientHistory explicitly
//     reject an empty agentId with HTTP 400 "Missing agentId".
//   * handleAgentSystemHistory and handleAgentNetworkHistory have NO such
//     guard -- an empty agentId is passed straight into the SQL query and a
//     normal 200 (empty data set) is returned. See
//     TestAgentSystemHistory_Char_EmptyAgentId_NoGuard_Returns200.
//
// SUSPECTED BUG (pinned, not fixed) -- ASYMMETRIC nil-dbManager safety:
//   * handleAgentSystemHistory / handleAgentNetworkHistory nil-check
//     h.gateway.dbManager BEFORE use -> graceful 503.
//   * handleAgentClientBreakdown / handleAgentClientHistory call
//     h.gateway.dbManager.GetDB() WITHOUT a nil-check on dbManager; they only
//     check the returned *sql.DB. A nil dbManager would therefore panic
//     rather than return 503. These tests cover the db==nil 503 path (which
//     requires a non-nil dbManager whose GetDB() yields nil) and do NOT
//     exercise the panic, to keep the suite deterministic.

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// newAgentMetricsSpecificTestGateway builds a Gateway whose dbManager is
// backed by a sqlmock connection so the handlers' QueryContext /
// QueryRowContext calls can be driven.
func newAgentMetricsSpecificTestGateway(t *testing.T) (*AgentMetricsAPIHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	gw := &Gateway{
		dbManager: &DatabaseManager{
			connectionPool: &ConnectionPoolManager{currentDB: db},
		},
	}
	return &AgentMetricsAPIHandler{gateway: gw}, mock
}

// agentMetricsSpecificRequest issues a GET request with the given agentId set
// as the {agentId} mux var and returns the recorder.
func agentMetricsSpecificRequest(t *testing.T, agentID string, invoke func(w http.ResponseWriter, r *http.Request)) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, "/x", nil)
	r = mux.SetURLVars(r, map[string]string{"agentId": agentID})
	w := httptest.NewRecorder()
	invoke(w, r)
	return w
}

// decodeAgentMetricsSpecificBody decodes the JSON response body into a map.
func decodeAgentMetricsSpecificBody(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v -- raw=%q", err, w.Body.String())
	}
	return body
}

// ============================================================================
// handleAgentSystemHistory
// ============================================================================

// CONTRACT PIN: a nil dbManager yields 503 "Database not available".
func TestAgentSystemHistory_Char_NilDBManager_Returns503(t *testing.T) {
	h := &AgentMetricsAPIHandler{gateway: &Gateway{}}
	w := agentMetricsSpecificRequest(t, "agent-x", h.handleAgentSystemHistory)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d", w.Code)
	}
	body := decodeAgentMetricsSpecificBody(t, w)
	if body["success"] != false {
		t.Errorf("want success=false, got %v", body["success"])
	}
	if body["message"] != "Database not available" {
		t.Errorf("unexpected message: %v", body["message"])
	}
}

// CONTRACT PIN: a query error yields 500 "Failed to query system metrics".
func TestAgentSystemHistory_Char_QueryError_Returns500(t *testing.T) {
	h, mock := newAgentMetricsSpecificTestGateway(t)
	mock.ExpectQuery("FROM system_metrics_timeseries").
		WillReturnError(errors.New("boom"))

	w := agentMetricsSpecificRequest(t, "agent-x", h.handleAgentSystemHistory)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
	body := decodeAgentMetricsSpecificBody(t, w)
	if body["message"] != "Failed to query system metrics" {
		t.Errorf("unexpected message: %v", body["message"])
	}
	if body["error"] != "boom" {
		t.Errorf("want error=boom, got %v", body["error"])
	}
}

// CONTRACT PIN: happy path returns 200 with success=true, the scanned row in
// data, count=1, and the agentId echoed back. The flattened fields (e.g.
// cpu_usage_percent, os_name) mirror the nested structures.
func TestAgentSystemHistory_Char_HappyPath_Returns200(t *testing.T) {
	h, mock := newAgentMetricsSpecificTestGateway(t)

	ts := time.Date(2026, 6, 4, 12, 0, 0, 0, time.UTC)
	cols := systemHistoryCols()
	rows := sqlmock.NewRows(cols).AddRow(
		ts, 42.5, 60.0, int64(1000), int64(2000), 3, 12345,
		0.1, 0.2, 0.3, 99, "Linux", "12", "6.1", "x86_64", "Intel",
		4, 8, "eth0", 10.0, 100.0, 12.0,
	)
	mock.ExpectQuery("FROM system_metrics_timeseries").
		WithArgs("agent-x", 150).
		WillReturnRows(rows)

	w := agentMetricsSpecificRequest(t, "agent-x", h.handleAgentSystemHistory)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d -- body=%s", w.Code, w.Body.String())
	}
	body := decodeAgentMetricsSpecificBody(t, w)
	if body["success"] != true {
		t.Errorf("want success=true, got %v", body["success"])
	}
	if body["count"] != float64(1) {
		t.Errorf("want count=1, got %v", body["count"])
	}
	if body["agentId"] != "agent-x" {
		t.Errorf("want agentId=agent-x, got %v", body["agentId"])
	}
	data, ok := body["data"].([]interface{})
	if !ok || len(data) != 1 {
		t.Fatalf("want 1 data point, got %v", body["data"])
	}
	point := data[0].(map[string]interface{})
	// Flattened-for-frontend fields mirror the nested scan targets.
	if point["cpu_usage_percent"] != 42.5 {
		t.Errorf("want flattened cpu_usage_percent=42.5, got %v", point["cpu_usage_percent"])
	}
	if point["os_name"] != "Linux" {
		t.Errorf("want flattened os_name=Linux, got %v", point["os_name"])
	}
	if point["cpu_cores"] != float64(4) {
		t.Errorf("want flattened cpu_cores=4, got %v", point["cpu_cores"])
	}
}

// CONTRACT PIN / SUSPECTED BUG: handleAgentSystemHistory does NOT guard an
// empty agentId. Unlike handleAgentClientBreakdown/History (which 400), it
// passes the empty string straight into the query and returns 200 with an
// empty data set. Pinned, not fixed.
func TestAgentSystemHistory_Char_EmptyAgentId_NoGuard_Returns200(t *testing.T) {
	h, mock := newAgentMetricsSpecificTestGateway(t)
	mock.ExpectQuery("FROM system_metrics_timeseries").
		WithArgs("", 150).
		WillReturnRows(sqlmock.NewRows(systemHistoryCols()))

	w := agentMetricsSpecificRequest(t, "", h.handleAgentSystemHistory)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200 (no empty-id guard), got %d", w.Code)
	}
	body := decodeAgentMetricsSpecificBody(t, w)
	if body["count"] != float64(0) {
		t.Errorf("want count=0, got %v", body["count"])
	}
	if body["agentId"] != "" {
		t.Errorf("want empty agentId echoed, got %v", body["agentId"])
	}
}

// CONTRACT PIN: a custom ?limit= is parsed and forwarded as the $2 bind.
func TestAgentSystemHistory_Char_LimitParam_Forwarded(t *testing.T) {
	h, mock := newAgentMetricsSpecificTestGateway(t)
	mock.ExpectQuery("FROM system_metrics_timeseries").
		WithArgs("agent-x", 7).
		WillReturnRows(sqlmock.NewRows(systemHistoryCols()))

	r := httptest.NewRequest(http.MethodGet, "/x?limit=7", nil)
	r = mux.SetURLVars(r, map[string]string{"agentId": "agent-x"})
	w := httptest.NewRecorder()
	h.handleAgentSystemHistory(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d -- body=%s", w.Code, w.Body.String())
	}
}

// systemHistoryCols returns the column set the handler scans for the system
// metrics timeseries query (in order).
func systemHistoryCols() []string {
	return []string{
		"time", "cpu_usage_percent", "memory_used_percent",
		"network_total_rx_bytes", "network_total_tx_bytes",
		"vpn_active_connections", "system_uptime_seconds",
		"system_load_avg_1m", "system_load_avg_5m", "system_load_avg_15m",
		"system_processes", "system_os_name", "system_os_version",
		"system_kernel_version", "system_architecture", "system_cpu_model",
		"system_cpu_cores_physical", "system_cpu_threads_logical",
		"system_primary_interface", "system_root_disk_usage_gb",
		"system_root_disk_total_gb", "system_disk_usage_percent",
	}
}

// ============================================================================
// handleAgentNetworkHistory
// ============================================================================

// CONTRACT PIN: a nil dbManager yields 503 "Database not available".
func TestAgentNetworkHistory_Char_NilDBManager_Returns503(t *testing.T) {
	h := &AgentMetricsAPIHandler{gateway: &Gateway{}}
	w := agentMetricsSpecificRequest(t, "agent-x", h.handleAgentNetworkHistory)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d", w.Code)
	}
	body := decodeAgentMetricsSpecificBody(t, w)
	if body["message"] != "Database not available" {
		t.Errorf("unexpected message: %v", body["message"])
	}
}

// CONTRACT PIN: a query error yields 500 "Failed to query network metrics".
func TestAgentNetworkHistory_Char_QueryError_Returns500(t *testing.T) {
	h, mock := newAgentMetricsSpecificTestGateway(t)
	mock.ExpectQuery("network_metrics_timeseries").
		WillReturnError(errors.New("netboom"))

	w := agentMetricsSpecificRequest(t, "agent-x", h.handleAgentNetworkHistory)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
	body := decodeAgentMetricsSpecificBody(t, w)
	if body["message"] != "Failed to query network metrics" {
		t.Errorf("unexpected message: %v", body["message"])
	}
	if body["error"] != "netboom" {
		t.Errorf("want error=netboom, got %v", body["error"])
	}
}

// CONTRACT PIN: happy path returns 200 with success=true, the scanned network
// point in data, count=1, and the agentId echoed back. Default limit is 50.
func TestAgentNetworkHistory_Char_HappyPath_Returns200(t *testing.T) {
	h, mock := newAgentMetricsSpecificTestGateway(t)
	ts := time.Date(2026, 6, 4, 12, 0, 0, 0, time.UTC)
	cols := []string{
		"time", "total_rx_bytes", "total_tx_bytes",
		"total_rx_packets", "total_tx_packets",
		"rx_bytes_per_sec", "tx_bytes_per_sec",
	}
	rows := sqlmock.NewRows(cols).AddRow(
		ts, int64(111), int64(222), int64(33), int64(44), 5.5, 6.6,
	)
	mock.ExpectQuery("network_metrics_timeseries").
		WithArgs("agent-x", 50).
		WillReturnRows(rows)

	w := agentMetricsSpecificRequest(t, "agent-x", h.handleAgentNetworkHistory)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d -- body=%s", w.Code, w.Body.String())
	}
	body := decodeAgentMetricsSpecificBody(t, w)
	if body["success"] != true {
		t.Errorf("want success=true, got %v", body["success"])
	}
	if body["count"] != float64(1) {
		t.Errorf("want count=1, got %v", body["count"])
	}
	if body["agentId"] != "agent-x" {
		t.Errorf("want agentId=agent-x, got %v", body["agentId"])
	}
	data, ok := body["data"].([]interface{})
	if !ok || len(data) != 1 {
		t.Fatalf("want 1 data point, got %v", body["data"])
	}
	point := data[0].(map[string]interface{})
	if point["rx_bytes"] != float64(111) {
		t.Errorf("want rx_bytes=111, got %v", point["rx_bytes"])
	}
	if point["tx_bytes_per_sec"] != 6.6 {
		t.Errorf("want tx_bytes_per_sec=6.6, got %v", point["tx_bytes_per_sec"])
	}
}

// CONTRACT PIN / SUSPECTED BUG: like handleAgentSystemHistory, this handler
// has no empty-agentId guard -- it returns 200 with empty data. Pinned, not
// fixed.
func TestAgentNetworkHistory_Char_EmptyAgentId_NoGuard_Returns200(t *testing.T) {
	h, mock := newAgentMetricsSpecificTestGateway(t)
	cols := []string{
		"time", "total_rx_bytes", "total_tx_bytes",
		"total_rx_packets", "total_tx_packets",
		"rx_bytes_per_sec", "tx_bytes_per_sec",
	}
	mock.ExpectQuery("network_metrics_timeseries").
		WithArgs("", 50).
		WillReturnRows(sqlmock.NewRows(cols))

	w := agentMetricsSpecificRequest(t, "", h.handleAgentNetworkHistory)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200 (no empty-id guard), got %d", w.Code)
	}
	body := decodeAgentMetricsSpecificBody(t, w)
	if body["count"] != float64(0) {
		t.Errorf("want count=0, got %v", body["count"])
	}
}

// ============================================================================
// handleAgentClientBreakdown
// ============================================================================

// CONTRACT PIN: an empty agentId is rejected with 400 "Missing agentId"
// BEFORE any DB access.
func TestAgentClientBreakdown_Char_MissingAgentId_Returns400(t *testing.T) {
	h := &AgentMetricsAPIHandler{}
	w := agentMetricsSpecificRequest(t, "", h.handleAgentClientBreakdown)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
	body := decodeAgentMetricsSpecificBody(t, w)
	if body["message"] != "Missing agentId" {
		t.Errorf("unexpected message: %v", body["message"])
	}
}

// CONTRACT PIN: when GetDB() returns nil (non-nil dbManager, nil pool DB), the
// handler responds 503 "Database not available".
func TestAgentClientBreakdown_Char_NilDB_Returns503(t *testing.T) {
	h := &AgentMetricsAPIHandler{gateway: &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: nil}},
	}}
	w := agentMetricsSpecificRequest(t, "agent-x", h.handleAgentClientBreakdown)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d", w.Code)
	}
	body := decodeAgentMetricsSpecificBody(t, w)
	if body["message"] != "Database not available" {
		t.Errorf("unexpected message: %v", body["message"])
	}
}

// CONTRACT PIN: a scan/query error yields 500 "Failed to query client
// breakdown". Note: respondWithError is called with nil err here, so the body
// carries NO "error" field (unlike the system/network handlers).
func TestAgentClientBreakdown_Char_QueryError_Returns500(t *testing.T) {
	h, mock := newAgentMetricsSpecificTestGateway(t)
	mock.ExpectQuery("wireguard_clients").
		WillReturnError(errors.New("bdboom"))

	w := agentMetricsSpecificRequest(t, "agent-x", h.handleAgentClientBreakdown)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
	body := decodeAgentMetricsSpecificBody(t, w)
	if body["message"] != "Failed to query client breakdown" {
		t.Errorf("unexpected message: %v", body["message"])
	}
	// CONTRACT PIN: err is intentionally swallowed (respondWithError nil err)
	// -> no "error" key surfaced to the client.
	if _, present := body["error"]; present {
		t.Errorf("did not expect error field, got %v", body["error"])
	}
}

// CONTRACT PIN: happy path returns 200 with per-protocol counts and a computed
// total_clients = wg + ovpn + ipsec, plus the agent_id echoed back.
func TestAgentClientBreakdown_Char_HappyPath_Returns200(t *testing.T) {
	h, mock := newAgentMetricsSpecificTestGateway(t)
	rows := sqlmock.NewRows([]string{"wireguard_clients", "openvpn_clients", "ipsec_clients"}).
		AddRow(2, 3, 4)
	mock.ExpectQuery("wireguard_clients").
		WithArgs("agent-x").
		WillReturnRows(rows)

	w := agentMetricsSpecificRequest(t, "agent-x", h.handleAgentClientBreakdown)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d -- body=%s", w.Code, w.Body.String())
	}
	body := decodeAgentMetricsSpecificBody(t, w)
	if body["agent_id"] != "agent-x" {
		t.Errorf("want agent_id=agent-x, got %v", body["agent_id"])
	}
	if body["wireguard_clients"] != float64(2) {
		t.Errorf("want wireguard_clients=2, got %v", body["wireguard_clients"])
	}
	if body["openvpn_clients"] != float64(3) {
		t.Errorf("want openvpn_clients=3, got %v", body["openvpn_clients"])
	}
	if body["ipsec_clients"] != float64(4) {
		t.Errorf("want ipsec_clients=4, got %v", body["ipsec_clients"])
	}
	if body["total_clients"] != float64(9) {
		t.Errorf("want total_clients=9, got %v", body["total_clients"])
	}
}

// ============================================================================
// handleAgentClientHistory
// ============================================================================

// CONTRACT PIN: an empty agentId is rejected with 400 "Missing agentId"
// BEFORE any DB access.
func TestAgentClientHistory_Char_MissingAgentId_Returns400(t *testing.T) {
	h := &AgentMetricsAPIHandler{}
	w := agentMetricsSpecificRequest(t, "", h.handleAgentClientHistory)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
	body := decodeAgentMetricsSpecificBody(t, w)
	if body["message"] != "Missing agentId" {
		t.Errorf("unexpected message: %v", body["message"])
	}
}

// CONTRACT PIN: when GetDB() returns nil, the handler responds 503
// "Database not available".
func TestAgentClientHistory_Char_NilDB_Returns503(t *testing.T) {
	h := &AgentMetricsAPIHandler{gateway: &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: nil}},
	}}
	w := agentMetricsSpecificRequest(t, "agent-x", h.handleAgentClientHistory)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d", w.Code)
	}
	body := decodeAgentMetricsSpecificBody(t, w)
	if body["message"] != "Database not available" {
		t.Errorf("unexpected message: %v", body["message"])
	}
}

// CONTRACT PIN: the FIRST query (WG client-history buckets) failing yields 500
// "Failed to query client history" (err swallowed -> no "error" field).
func TestAgentClientHistory_Char_WGQueryError_Returns500(t *testing.T) {
	h, mock := newAgentMetricsSpecificTestGateway(t)
	mock.ExpectQuery("time_buckets").
		WillReturnError(errors.New("chboom"))

	w := agentMetricsSpecificRequest(t, "agent-x", h.handleAgentClientHistory)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
	body := decodeAgentMetricsSpecificBody(t, w)
	if body["message"] != "Failed to query client history" {
		t.Errorf("unexpected message: %v", body["message"])
	}
	if _, present := body["error"]; present {
		t.Errorf("did not expect error field, got %v", body["error"])
	}
}

// CONTRACT PIN: happy path with WG buckets present. The handler fans out:
// WG history rows -> then OVPN snapshot -> then IPSec snapshot. Each bucket's
// OVPN/IPSec counts are back-filled from the snapshots and total_clients is
// recomputed per bucket. range is the literal "1h".
func TestAgentClientHistory_Char_HappyPath_WithBuckets_Returns200(t *testing.T) {
	h, mock := newAgentMetricsSpecificTestGateway(t)
	ts := time.Date(2026, 6, 4, 12, 0, 0, 0, time.UTC)

	// 1) WG client-history buckets (2 buckets).
	mock.ExpectQuery("time_buckets").
		WithArgs("agent-x").
		WillReturnRows(sqlmock.NewRows([]string{"bucket", "wg_clients"}).
			AddRow(ts, 5).
			AddRow(ts.Add(2*time.Minute), 7))

	// 2) OpenVPN current snapshot.
	mock.ExpectQuery("openvpn_clients").
		WithArgs("agent-x").
		WillReturnRows(sqlmock.NewRows([]string{"ovpn"}).AddRow(3))

	// 3) IPSec current snapshot.
	mock.ExpectQuery("ipsec_connections").
		WithArgs("agent-x").
		WillReturnRows(sqlmock.NewRows([]string{"ipsec"}).AddRow(2))

	w := agentMetricsSpecificRequest(t, "agent-x", h.handleAgentClientHistory)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d -- body=%s", w.Code, w.Body.String())
	}
	body := decodeAgentMetricsSpecificBody(t, w)
	if body["agent_id"] != "agent-x" {
		t.Errorf("want agent_id=agent-x, got %v", body["agent_id"])
	}
	if body["count"] != float64(2) {
		t.Errorf("want count=2, got %v", body["count"])
	}
	if body["range"] != "1h" {
		t.Errorf("want range=1h, got %v", body["range"])
	}
	data, ok := body["data"].([]interface{})
	if !ok || len(data) != 2 {
		t.Fatalf("want 2 data points, got %v", body["data"])
	}
	first := data[0].(map[string]interface{})
	if first["wireguard_clients"] != float64(5) {
		t.Errorf("want wireguard_clients=5, got %v", first["wireguard_clients"])
	}
	if first["openvpn_clients"] != float64(3) {
		t.Errorf("want backfilled openvpn_clients=3, got %v", first["openvpn_clients"])
	}
	if first["ipsec_clients"] != float64(2) {
		t.Errorf("want backfilled ipsec_clients=2, got %v", first["ipsec_clients"])
	}
	// total = wg(5) + ovpn(3) + ipsec(2) = 10
	if first["total_clients"] != float64(10) {
		t.Errorf("want total_clients=10, got %v", first["total_clients"])
	}
}

// CONTRACT PIN: with NO WG buckets, the handler falls through to a single
// current-state point. Here the WG snapshot fallback returns >0, so exactly
// one data point is synthesized (count=1) carrying the current counts.
func TestAgentClientHistory_Char_NoBuckets_FallbackPoint_Returns200(t *testing.T) {
	h, mock := newAgentMetricsSpecificTestGateway(t)

	// 1) WG buckets empty.
	mock.ExpectQuery("time_buckets").
		WithArgs("agent-x").
		WillReturnRows(sqlmock.NewRows([]string{"bucket", "wg_clients"}))

	// 2) OpenVPN snapshot.
	mock.ExpectQuery("openvpn_clients").
		WithArgs("agent-x").
		WillReturnRows(sqlmock.NewRows([]string{"ovpn"}).AddRow(1))

	// 3) IPSec snapshot.
	mock.ExpectQuery("ipsec_connections").
		WithArgs("agent-x").
		WillReturnRows(sqlmock.NewRows([]string{"ipsec"}).AddRow(0))

	// 4) WG current-count fallback (len(dataPoints)==0 branch).
	mock.ExpectQuery("SELECT COUNT").
		WithArgs("agent-x").
		WillReturnRows(sqlmock.NewRows([]string{"wg"}).AddRow(4))

	w := agentMetricsSpecificRequest(t, "agent-x", h.handleAgentClientHistory)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d -- body=%s", w.Code, w.Body.String())
	}
	body := decodeAgentMetricsSpecificBody(t, w)
	if body["count"] != float64(1) {
		t.Errorf("want count=1 fallback point, got %v", body["count"])
	}
	data, ok := body["data"].([]interface{})
	if !ok || len(data) != 1 {
		t.Fatalf("want 1 fallback data point, got %v", body["data"])
	}
	point := data[0].(map[string]interface{})
	if point["wireguard_clients"] != float64(4) {
		t.Errorf("want wireguard_clients=4, got %v", point["wireguard_clients"])
	}
	// total = wg(4) + ovpn(1) + ipsec(0) = 5
	if point["total_clients"] != float64(5) {
		t.Errorf("want total_clients=5, got %v", point["total_clients"])
	}
}

// CONTRACT PIN: with NO WG buckets AND all current counts == 0, NO fallback
// point is synthesized -> count=0, data is null/empty. range is still "1h".
func TestAgentClientHistory_Char_NoBuckets_AllZero_EmptyData_Returns200(t *testing.T) {
	h, mock := newAgentMetricsSpecificTestGateway(t)

	mock.ExpectQuery("time_buckets").
		WithArgs("agent-x").
		WillReturnRows(sqlmock.NewRows([]string{"bucket", "wg_clients"}))
	mock.ExpectQuery("openvpn_clients").
		WithArgs("agent-x").
		WillReturnRows(sqlmock.NewRows([]string{"ovpn"}).AddRow(0))
	mock.ExpectQuery("ipsec_connections").
		WithArgs("agent-x").
		WillReturnRows(sqlmock.NewRows([]string{"ipsec"}).AddRow(0))
	mock.ExpectQuery("SELECT COUNT").
		WithArgs("agent-x").
		WillReturnRows(sqlmock.NewRows([]string{"wg"}).AddRow(0))

	w := agentMetricsSpecificRequest(t, "agent-x", h.handleAgentClientHistory)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d -- body=%s", w.Code, w.Body.String())
	}
	body := decodeAgentMetricsSpecificBody(t, w)
	if body["count"] != float64(0) {
		t.Errorf("want count=0, got %v", body["count"])
	}
	if body["range"] != "1h" {
		t.Errorf("want range=1h, got %v", body["range"])
	}
}
