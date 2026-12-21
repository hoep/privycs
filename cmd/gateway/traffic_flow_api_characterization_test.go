package main

// Characterization (behavior-pinning) tests for traffic_flow_api.go.
//
// These tests pin the CURRENT observable behavior (HTTP status code plus
// key body facts) of the six TrafficFlowAPIHandler endpoints. They are not
// aspirational -- where the current code has surprising behavior it is PINNED
// (with a CONTRACT PIN / SUSPECTED BUG note), not "fixed".
//
// Data source per handler:
//   handleListFlows           -- DB (inline SQL, QueryContext, raw 11-col scan)
//   handleTopDestinations     -- DB (inline SQL, QueryContext, 5-col scan)
//   handleTopSources          -- DB (inline SQL, QueryContext, 4-col scan)
//   handleFlowsByAgent        -- DB (inline SQL, QueryContext, 9-col scan) + mux var
//   handleFlowSummary         -- DB (3 inline queries, errors are IGNORED via "_ =")
//   handleSetTrafficFlowInterval -- NO DB; JSON body + in-memory agents map (WS fan-out)
//
// Time routing: parseTimeRange with no query params yields since = now-1h, and
// selectTable(now-1h) returns "traffic_flows_timeseries" (duration <= 2h). So
// the default path for every DB handler hits the RAW timeseries table, which is
// what these tests mock against (substring "FROM traffic_flows_timeseries" /
// per go-sqlmock regexp matching). Column COUNT and ORDER are pinned to match
// each rows.Scan(...) call.
//
// The handler reaches the DB via gateway.connectionPool.GetDB() (NOT
// gateway.dbManager), so the test gateway wires connectionPool directly. No
// dbManager is needed; the task-template dbManager wiring is intentionally
// omitted because this handler never touches it.

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// newTrafficFlowTestGateway builds a Gateway whose connectionPool.GetDB()
// returns an sqlmock-backed *sql.DB, plus an empty agents map so the
// WS-fan-out handler does not nil-panic.
func newTrafficFlowTestGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	gw := &Gateway{
		connectionPool: &ConnectionPoolManager{currentDB: db},
		agents:         map[string]*AgentConnection{},
	}
	return gw, mock
}

func newTrafficFlowHandler(t *testing.T) (*TrafficFlowAPIHandler, sqlmock.Sqlmock) {
	t.Helper()
	gw, mock := newTrafficFlowTestGateway(t)
	return NewTrafficFlowAPIHandler(gw), mock
}

// decodeTrafficFlowBody parses the JSON response body into a generic map.
func decodeTrafficFlowBody(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response body: %v (raw: %s)", err, w.Body.String())
	}
	return body
}

// ============================================================================
// handleListFlows
// ============================================================================

// listFlowsCols mirrors the 13 columns scanned in handleListFlows (raw path):
// time, agent_id, protocol, src_ip, dst_ip, dst_port, interface_name,
// process_name, rx_bytes, tx_bytes, connection_count, src_device_name,
// dst_device_name. The last two are the resolved names (client device or overlay
// exit), COALESCE'd to ” when the address resolves to neither.
var listFlowsCols = []string{
	"time", "agent_id", "protocol", "src_ip", "dst_ip", "dst_port",
	"interface_name", "process_name", "rx_bytes", "tx_bytes", "connection_count",
	"src_device_name", "dst_device_name",
}

func TestHandleListFlows_HappyRows(t *testing.T) {
	h, mock := newTrafficFlowHandler(t)

	rows := sqlmock.NewRows(listFlowsCols).
		AddRow("2026-01-01T00:00:00Z", "agent-1", "tcp", "10.0.0.1", "1.2.3.4",
			443, "wg0", "curl", int64(100), int64(200), 3, "Alice iPhone", "")
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM traffic_flows_timeseries").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery("FROM traffic_flows_timeseries").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/traffic-flows", nil)
	w := httptest.NewRecorder()
	h.handleListFlows(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", w.Code, w.Body.String())
	}
	body := decodeTrafficFlowBody(t, w)
	if body["success"] != true {
		t.Errorf("success = %v, want true", body["success"])
	}
	if body["table"] != "traffic_flows_timeseries" {
		t.Errorf("table = %v, want traffic_flows_timeseries", body["table"])
	}
	flows, ok := body["flows"].([]interface{})
	if !ok || len(flows) != 1 {
		t.Fatalf("flows = %v, want 1 element", body["flows"])
	}
	first := flows[0].(map[string]interface{})
	if first["agent_id"] != "agent-1" || first["dst_ip"] != "1.2.3.4" {
		t.Errorf("flow row mismatch: %v", first)
	}
	// The resolved names are carried through to the response; the unresolved side
	// stays the empty string the handler emits for a raw-IP fallback.
	if first["src_device_name"] != "Alice iPhone" || first["dst_device_name"] != "" {
		t.Errorf("device names: src=%v dst=%v, want \"Alice iPhone\"/\"\"", first["src_device_name"], first["dst_device_name"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// CONTRACT PIN: empty result set yields 200 with flows == [] (never null).
func TestHandleListFlows_EmptyResult(t *testing.T) {
	h, mock := newTrafficFlowHandler(t)
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM traffic_flows_timeseries").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery("FROM traffic_flows_timeseries").
		WillReturnRows(sqlmock.NewRows(listFlowsCols))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/traffic-flows", nil)
	w := httptest.NewRecorder()
	h.handleListFlows(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	body := decodeTrafficFlowBody(t, w)
	flows, ok := body["flows"].([]interface{})
	if !ok || len(flows) != 0 {
		t.Errorf("flows = %v, want empty array", body["flows"])
	}
}

// Filter params (agent_id) just append to the SQL; pin that the happy path
// still returns 200 with the filter in play.
func TestHandleListFlows_WithFilters(t *testing.T) {
	h, mock := newTrafficFlowHandler(t)
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM traffic_flows_timeseries").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery("FROM traffic_flows_timeseries").
		WillReturnRows(sqlmock.NewRows(listFlowsCols))

	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/traffic-flows?agent_id=a1&protocol=tcp&dst_port=443", nil)
	w := httptest.NewRecorder()
	h.handleListFlows(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
}

func TestHandleListFlows_DBError(t *testing.T) {
	h, mock := newTrafficFlowHandler(t)
	mock.ExpectQuery("FROM traffic_flows_timeseries").
		WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/traffic-flows", nil)
	w := httptest.NewRecorder()
	h.handleListFlows(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", w.Code)
	}
	body := decodeTrafficFlowBody(t, w)
	if body["success"] != false {
		t.Errorf("success = %v, want false", body["success"])
	}
}

// ============================================================================
// handleTopDestinations
// ============================================================================

var topDestCols = []string{"dst_ip", "dst_port", "total_connections", "total_rx", "total_tx"}

func TestHandleTopDestinations_Happy(t *testing.T) {
	h, mock := newTrafficFlowHandler(t)
	rows := sqlmock.NewRows(topDestCols).
		AddRow("1.2.3.4", 443, int64(50), int64(1000), int64(2000))
	mock.ExpectQuery("FROM traffic_flows_timeseries").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/traffic-flows/top-destinations", nil)
	w := httptest.NewRecorder()
	h.handleTopDestinations(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", w.Code, w.Body.String())
	}
	body := decodeTrafficFlowBody(t, w)
	dests, ok := body["destinations"].([]interface{})
	if !ok || len(dests) != 1 {
		t.Fatalf("destinations = %v, want 1 element", body["destinations"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestHandleTopDestinations_EmptyResult(t *testing.T) {
	h, mock := newTrafficFlowHandler(t)
	mock.ExpectQuery("FROM traffic_flows_timeseries").
		WillReturnRows(sqlmock.NewRows(topDestCols))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/traffic-flows/top-destinations", nil)
	w := httptest.NewRecorder()
	h.handleTopDestinations(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	body := decodeTrafficFlowBody(t, w)
	if dests, ok := body["destinations"].([]interface{}); !ok || len(dests) != 0 {
		t.Errorf("destinations = %v, want empty array", body["destinations"])
	}
}

func TestHandleTopDestinations_DBError(t *testing.T) {
	h, mock := newTrafficFlowHandler(t)
	mock.ExpectQuery("FROM traffic_flows_timeseries").
		WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/traffic-flows/top-destinations", nil)
	w := httptest.NewRecorder()
	h.handleTopDestinations(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", w.Code)
	}
}

// ============================================================================
// handleTopSources
// ============================================================================

var topSrcCols = []string{"src_ip", "total_flows", "total_rx", "total_tx"}

func TestHandleTopSources_Happy(t *testing.T) {
	h, mock := newTrafficFlowHandler(t)
	rows := sqlmock.NewRows(topSrcCols).
		AddRow("10.0.0.1", int64(5), int64(100), int64(200))
	mock.ExpectQuery("FROM traffic_flows_timeseries").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/traffic-flows/top-sources", nil)
	w := httptest.NewRecorder()
	h.handleTopSources(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", w.Code, w.Body.String())
	}
	body := decodeTrafficFlowBody(t, w)
	srcs, ok := body["sources"].([]interface{})
	if !ok || len(srcs) != 1 {
		t.Fatalf("sources = %v, want 1 element", body["sources"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestHandleTopSources_DBError(t *testing.T) {
	h, mock := newTrafficFlowHandler(t)
	mock.ExpectQuery("FROM traffic_flows_timeseries").
		WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/traffic-flows/top-sources", nil)
	w := httptest.NewRecorder()
	h.handleTopSources(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", w.Code)
	}
}

// ============================================================================
// handleFlowsByAgent
// ============================================================================

var byAgentCols = []string{
	"time", "protocol", "dst_ip", "dst_port", "interface_name",
	"process_name", "rx_bytes", "tx_bytes", "connection_count",
}

func TestHandleFlowsByAgent_Happy(t *testing.T) {
	h, mock := newTrafficFlowHandler(t)
	rows := sqlmock.NewRows(byAgentCols).
		AddRow("2026-01-01T00:00:00Z", "tcp", "1.2.3.4", 443, "wg0", "curl",
			int64(100), int64(200), 3)
	mock.ExpectQuery("FROM traffic_flows_timeseries").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/traffic-flows/by-agent/agent-9", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-9"})
	w := httptest.NewRecorder()
	h.handleFlowsByAgent(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", w.Code, w.Body.String())
	}
	body := decodeTrafficFlowBody(t, w)
	if body["agent_id"] != "agent-9" {
		t.Errorf("agent_id = %v, want agent-9", body["agent_id"])
	}
	flows, ok := body["flows"].([]interface{})
	if !ok || len(flows) != 1 {
		t.Fatalf("flows = %v, want 1 element", body["flows"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// CONTRACT PIN / SUSPECTED BUG: there is NO guard for a missing/empty
// agent_id path var. The handler proceeds to query with agent_id = "" rather
// than returning 400. Pinned here as the current behavior (200, agent_id="").
func TestHandleFlowsByAgent_MissingAgentIDStillQueries(t *testing.T) {
	h, mock := newTrafficFlowHandler(t)
	mock.ExpectQuery("FROM traffic_flows_timeseries").
		WillReturnRows(sqlmock.NewRows(byAgentCols))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/traffic-flows/by-agent/", nil)
	// No mux vars set -> mux.Vars(r)["agent_id"] == "".
	w := httptest.NewRecorder()
	h.handleFlowsByAgent(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (no missing-id guard)", w.Code)
	}
	body := decodeTrafficFlowBody(t, w)
	if body["agent_id"] != "" {
		t.Errorf("agent_id = %v, want empty string", body["agent_id"])
	}
}

func TestHandleFlowsByAgent_DBError(t *testing.T) {
	h, mock := newTrafficFlowHandler(t)
	mock.ExpectQuery("FROM traffic_flows_timeseries").
		WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/traffic-flows/by-agent/agent-9", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-9"})
	w := httptest.NewRecorder()
	h.handleFlowsByAgent(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", w.Code)
	}
}

// ============================================================================
// handleFlowSummary
// ============================================================================
//
// This handler issues THREE queries and IGNORES errors on all of them
// (the two QueryRowContext use "_ =", and the QueryContext err is only used
// to decide whether to iterate). So even a totally failing DB yields 200 with
// zeroed summary fields.

func TestHandleFlowSummary_Happy(t *testing.T) {
	h, mock := newTrafficFlowHandler(t)

	// Query 1: SUM(connection_count), SUM(rx), SUM(tx)
	mock.ExpectQuery("FROM traffic_flows_timeseries").
		WillReturnRows(sqlmock.NewRows([]string{"a", "b", "c"}).
			AddRow(int64(10), int64(1000), int64(2000)))
	// Query 2: COUNT(DISTINCT dst_ip)
	mock.ExpectQuery("COUNT\\(DISTINCT dst_ip\\)").
		WillReturnRows(sqlmock.NewRows([]string{"u"}).AddRow(int64(4)))
	// Query 3: protocol breakdown
	mock.ExpectQuery("GROUP BY protocol").
		WillReturnRows(sqlmock.NewRows([]string{"protocol", "total"}).
			AddRow("tcp", int64(7)))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/traffic-flows/summary", nil)
	w := httptest.NewRecorder()
	h.handleFlowSummary(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", w.Code, w.Body.String())
	}
	body := decodeTrafficFlowBody(t, w)
	summary, ok := body["summary"].(map[string]interface{})
	if !ok {
		t.Fatalf("summary missing/not object: %v", body["summary"])
	}
	if summary["total_flows"].(float64) != 10 {
		t.Errorf("total_flows = %v, want 10", summary["total_flows"])
	}
	if summary["unique_destinations"].(float64) != 4 {
		t.Errorf("unique_destinations = %v, want 4", summary["unique_destinations"])
	}
	protos, ok := summary["protocols"].(map[string]interface{})
	if !ok || protos["tcp"].(float64) != 7 {
		t.Errorf("protocols = %v, want {tcp:7}", summary["protocols"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// A failed summary query is a 500 now; it used to be swallowed and the
// cards showed zeros, which reads as "no traffic".
func TestHandleFlowSummary_DBErrorIs500(t *testing.T) {
	h, mock := newTrafficFlowHandler(t)
	mock.ExpectQuery("FROM traffic_flows_timeseries").WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/traffic-flows/summary", nil)
	w := httptest.NewRecorder()
	h.handleFlowSummary(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", w.Code)
	}
}

// The list is paged and sorted on the server; only allowlisted columns
// reach ORDER BY, and the page size is bounded.
func TestHandleListFlows_PagingAndSort(t *testing.T) {
	h, mock := newTrafficFlowHandler(t)
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM traffic_flows_timeseries").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1234))
	mock.ExpectQuery("ORDER BY rx_bytes DESC, time DESC LIMIT \\$3 OFFSET \\$4").
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), 500, 1000).
		WillReturnRows(sqlmock.NewRows(listFlowsCols))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/traffic-flows?page=3&page_size=9999&sort=rx_bytes&order=desc", nil)
	w := httptest.NewRecorder()
	h.handleListFlows(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", w.Code, w.Body.String())
	}
	body := decodeTrafficFlowBody(t, w)
	if body["total_count"].(float64) != 1234 || body["page_size"].(float64) != 500 || body["page"].(float64) != 3 {
		t.Errorf("paging fields: %v", body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestFlowOrderBy_RejectsUnknownColumns(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/x?sort=time%3BDROP%20TABLE%20x&order=desc", nil)
	if got := flowOrderBy(r); got != "time DESC" {
		t.Errorf("unknown sort column must fall back, got %q", got)
	}
}

// ============================================================================
// handleSetTrafficFlowInterval (no DB)
// ============================================================================

func TestHandleSetTrafficFlowInterval_BadJSON(t *testing.T) {
	h, _ := newTrafficFlowHandler(t)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/traffic-flows/config/interval",
		bytes.NewBufferString("{not json"))
	w := httptest.NewRecorder()
	h.handleSetTrafficFlowInterval(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
	body := decodeTrafficFlowBody(t, w)
	if body["success"] != false {
		t.Errorf("success = %v, want false", body["success"])
	}
}

// CONTRACT PIN: interval_seconds must be within [10, 3600]; out-of-range -> 400.
func TestHandleSetTrafficFlowInterval_OutOfRange(t *testing.T) {
	cases := []int{9, 3601}
	for _, v := range cases {
		h, _ := newTrafficFlowHandler(t)
		buf, _ := json.Marshal(map[string]int{"interval_seconds": v})
		req := httptest.NewRequest(http.MethodPut,
			"/api/v1/traffic-flows/config/interval", bytes.NewReader(buf))
		w := httptest.NewRecorder()
		h.handleSetTrafficFlowInterval(w, req)

		if w.Code != http.StatusBadRequest {
			t.Fatalf("interval=%d: status = %d, want 400", v, w.Code)
		}
	}
}

// Valid interval with no connected agents -> 200, agents_sent == 0.
func TestHandleSetTrafficFlowInterval_ValidNoAgents(t *testing.T) {
	h, mock := newTrafficFlowHandler(t)
	// Stored first, so agents that connect later get it too.
	mock.ExpectExec(`INSERT INTO system_config`).
		WithArgs(trafficFlowIntervalKey, "60").
		WillReturnResult(sqlmock.NewResult(0, 1))
	buf, _ := json.Marshal(map[string]int{"interval_seconds": 60})
	req := httptest.NewRequest(http.MethodPut,
		"/api/v1/traffic-flows/config/interval", bytes.NewReader(buf))
	w := httptest.NewRecorder()
	h.handleSetTrafficFlowInterval(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", w.Code, w.Body.String())
	}
	body := decodeTrafficFlowBody(t, w)
	if body["success"] != true {
		t.Errorf("success = %v, want true", body["success"])
	}
	if body["interval"].(float64) != 60 {
		t.Errorf("interval = %v, want 60", body["interval"])
	}
	if body["agents_sent"].(float64) != 0 {
		t.Errorf("agents_sent = %v, want 0", body["agents_sent"])
	}
}
