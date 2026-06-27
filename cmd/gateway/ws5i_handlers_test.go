package main

// WS5 (batch I) coverage for additional SIMPLE read-only HTTP handlers
// (GET/list endpoints whose body is essentially "run one or a few SELECTs and
// write JSON", plus a few pure param-validation / not-connected guard paths).
// Same approach as the earlier WS5/WS5b..WS5h batches: httptest + a
// sqlmock-backed database (newReadHandlerGateway from
// simple_read_handlers_coverage_test.go), asserting the documented status code
// and the response-body shape on happy / empty / error paths.
//
// (Filename is ws5i_* because a prior batch already claimed ws5h_handlers_test.go
// with a disjoint set of handlers; this avoids any symbol/file collision.)
//
// Query regexps are byte-faithful to the source SQL (anchored on a stable
// fragment) so a query-text change surfaces as a test failure rather than
// silently passing.
//
// Handlers covered here (all previously 0% in cmd/gateway):
//   PosturePolicyAPIHandler.handleListReports        (posture_policy_api.go)
//   PosturePolicyAPIHandler.handleGetAgentReport     (posture_policy_api.go)
//   SiteLatencyHistoryAPIHandler.HandleGetHistory    (site_gateway_latency_history_api.go)
//   Gateway.handleGetUnifiedSecurityEvents           (security_events_api.go)
//   Gateway.HandleGetExitPoints                      (shield_api.go)
//   Gateway.HandleGetShieldDetails (not-found path)  (shield_api.go)
//   Gateway.HandleGetBulkExitImportJob               (bulk_exit_import_api.go)
//   Gateway.HandleCrossProtocolStats (DB-error path) (unified_routing_api.go)
//   Gateway.handleGetActiveFirewallRules (not-connected) (agent_config_agent_api.go)
//   Gateway.HandleGetInterfaceExitPoints (validation) (unified_vpn_exit_handlers.go)
//
// SKIPPED (and why), encountered while sweeping the remaining 0% GET handlers:
//   Gateway.HandleListUnifiedInterfaces / HandleGetInterfaceExitPoints happy
//       path -- both reach through g.unifiedVPNRepo, which newReadHandlerGateway
//       does not wire (nil -> panic). Only the pre-repo param-validation
//       branches are exercised here.
//   Gateway.HandleGetTwinAutosyncSettings -- reads through the package-global
//       twinSettings TTL cache; a value populated by any other test can satisfy
//       the read from cache without touching the DB, so it is not an isolated
//       SELECT and would couple global state across the package.
//   Gateway.HandleGetInterface -- single QueryRow but with 31 projected
//       columns and a derived CASE status; the scan target list is large and
//       brittle, out of scope for a "simple" sweep.

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// --- PosturePolicyAPIHandler.handleListReports ------------------------------
//
// One SELECT FROM posture_reports (LEFT JOIN agent_configurations for hostname)
// scanned into 6 columns. Response shape: {success, reports}. A scan failure is
// skipped silently, so a well-formed row maps 1:1 to a report entry.

func ws5iReportsCols() []string {
	return []string{
		"agent_id", "report_data", "compliance_status", "violations", "last_checked", "hostname",
	}
}

func TestWS5I_HandleListReports_Happy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	h := &PosturePolicyAPIHandler{gateway: g}
	rows := sqlmock.NewRows(ws5iReportsCols()).AddRow(
		"agent-1", []byte(`{"os":"linux"}`), "compliant", []byte(`[]`), "2026-06-25T00:00:00Z", "host-1")
	mock.ExpectQuery("FROM posture_reports pr").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/posture/reports", nil)
	w := httptest.NewRecorder()
	h.handleListReports(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool `json:"success"`
		Reports []struct {
			AgentID          string `json:"agent_id"`
			Hostname         string `json:"hostname"`
			ComplianceStatus string `json:"compliance_status"`
		} `json:"reports"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || len(resp.Reports) != 1 ||
		resp.Reports[0].AgentID != "agent-1" || resp.Reports[0].Hostname != "host-1" ||
		resp.Reports[0].ComplianceStatus != "compliant" {
		t.Errorf("unexpected reports body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5I_HandleListReports_Empty(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	h := &PosturePolicyAPIHandler{gateway: g}
	mock.ExpectQuery("FROM posture_reports pr").WillReturnRows(sqlmock.NewRows(ws5iReportsCols()))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.handleListReports(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	// reports must serialise as [] (not null) when there are no rows.
	if body := w.Body.String(); !contains(body, `"reports":[]`) {
		t.Errorf("expected empty reports array, got %s", body)
	}
}

func TestWS5I_HandleListReports_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	h := &PosturePolicyAPIHandler{gateway: g}
	mock.ExpectQuery("FROM posture_reports pr").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.handleListReports(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- PosturePolicyAPIHandler.handleGetAgentReport ---------------------------
//
// QueryRow FROM posture_reports (4 cols) then a follow-up history SELECT. On
// the happy path both run; sql.ErrNoRows on the first maps to 404.

func TestWS5I_HandleGetAgentReport_Happy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	h := &PosturePolicyAPIHandler{gateway: g}
	mock.ExpectQuery("FROM posture_reports WHERE agent_id").WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"report_data", "compliance_status", "violations", "last_checked"}).
			AddRow([]byte(`{"os":"linux"}`), "compliant", []byte(`[]`), "2026-06-25T00:00:00Z"))
	mock.ExpectQuery("FROM posture_report_history").WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"time", "compliance_status", "violations"}).
			AddRow("2026-06-24T00:00:00Z", "compliant", []byte(`[]`)))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/posture/reports/agent-1", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.handleGetAgentReport(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if body := w.Body.String(); !contains(body, `"success":true`) || !contains(body, `"agent_id":"agent-1"`) {
		t.Errorf("unexpected report body: %s", body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5I_HandleGetAgentReport_NotFound_404(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	h := &PosturePolicyAPIHandler{gateway: g}
	mock.ExpectQuery("FROM posture_reports WHERE agent_id").WithArgs("agent-x").
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-x"})
	w := httptest.NewRecorder()
	h.handleGetAgentReport(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d", w.Code)
	}
}

func TestWS5I_HandleGetAgentReport_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	h := &PosturePolicyAPIHandler{gateway: g}
	mock.ExpectQuery("FROM posture_reports WHERE agent_id").WithArgs("agent-1").
		WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.handleGetAgentReport(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- SiteLatencyHistoryAPIHandler.HandleGetHistory --------------------------
//
// Requires agent_id + gateway_id query params. time_range selects the source
// table; the empty default ("") uses site_gateway_latency_5min. Response is the
// SiteLatencyHistoryResponse object directly.

func ws5iLatencyCols() []string {
	return []string{"timestamp", "latency_ms", "packet_loss_percent", "jitter_ms", "hostname"}
}

func TestWS5I_HandleGetHistory_Happy(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	h := NewSiteLatencyHistoryAPIHandler(func() *sql.DB { return db })

	now := time.Now()
	// time_range=1h uses the raw site_gateway_latency table.
	mock.ExpectQuery("FROM site_gateway_latency\n").
		WithArgs("agent-1", "gw-1", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(ws5iLatencyCols()).
			AddRow(now, 12.5, 0.0, 1.2, "host-1"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/sites/latency/history?agent_id=agent-1&gateway_id=gw-1&time_range=1h", nil)
	w := httptest.NewRecorder()
	h.HandleGetHistory(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp SiteLatencyHistoryResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.AgentID != "agent-1" || resp.GatewayID != "gw-1" ||
		resp.TableUsed != "site_gateway_latency" || len(resp.DataPoints) != 1 ||
		resp.DataPoints[0].LatencyMS != 12.5 {
		t.Errorf("unexpected latency body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5I_HandleGetHistory_Empty_DefaultRange(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	h := NewSiteLatencyHistoryAPIHandler(func() *sql.DB { return db })

	// No time_range -> aggregated site_gateway_latency_5min table, no rows.
	mock.ExpectQuery("FROM site_gateway_latency_5min").
		WillReturnRows(sqlmock.NewRows(ws5iLatencyCols()))

	req := httptest.NewRequest(http.MethodGet, "/x?agent_id=agent-1&gateway_id=gw-1", nil)
	w := httptest.NewRecorder()
	h.HandleGetHistory(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"table_used":"site_gateway_latency_5min"`) {
		t.Errorf("expected 5min table, got %s", body)
	}
}

func TestWS5I_HandleGetHistory_MissingParams_400(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	h := NewSiteLatencyHistoryAPIHandler(func() *sql.DB { return db })

	req := httptest.NewRequest(http.MethodGet, "/x?agent_id=agent-1", nil) // no gateway_id
	w := httptest.NewRecorder()
	h.HandleGetHistory(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestWS5I_HandleGetHistory_DBError_500(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	h := NewSiteLatencyHistoryAPIHandler(func() *sql.DB { return db })

	mock.ExpectQuery("FROM site_gateway_latency_5min").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x?agent_id=agent-1&gateway_id=gw-1", nil)
	w := httptest.NewRecorder()
	h.HandleGetHistory(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.handleGetUnifiedSecurityEvents ---------------------------------
//
// One big UNION-ALL SELECT bound with cutoff + limit + limit ($1,$2,$3) and
// scanned into 11 columns. Response shape: {success, events, count}.

func ws5iSecurityEventCols() []string {
	return []string{
		"id", "source", "event_type", "severity", "ip",
		"title", "category", "agent_id", "ts", "active", "action",
	}
}

func TestWS5I_HandleGetUnifiedSecurityEvents_Happy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	now := time.Now()
	mock.ExpectQuery("FROM suricata_alerts WHERE").
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(ws5iSecurityEventCols()).AddRow(
			"suricata:1", "suricata", "alert", "high", "1.2.3.4",
			"ET SCAN", "scan", "agent-1", now, true, "block"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/security-events?range=7d&limit=150", nil)
	w := httptest.NewRecorder()
	g.handleGetUnifiedSecurityEvents(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool `json:"success"`
		Count   int  `json:"count"`
		Events  []struct {
			ID       string `json:"id"`
			Source   string `json:"source"`
			Severity string `json:"severity"`
		} `json:"events"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || resp.Count != 1 || len(resp.Events) != 1 ||
		resp.Events[0].ID != "suricata:1" || resp.Events[0].Source != "suricata" ||
		resp.Events[0].Severity != "high" {
		t.Errorf("unexpected security-events body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5I_HandleGetUnifiedSecurityEvents_Empty(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM suricata_alerts WHERE").
		WillReturnRows(sqlmock.NewRows(ws5iSecurityEventCols()))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.handleGetUnifiedSecurityEvents(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"count":0`) || !contains(body, `"events":[]`) {
		t.Errorf("expected empty events + count 0, got %s", body)
	}
}

func TestWS5I_HandleGetUnifiedSecurityEvents_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM suricata_alerts WHERE").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.handleGetUnifiedSecurityEvents(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleGetExitPoints --------------------------------------------
//
// With no peer_id query param the handler skips the routing-policy lookup and
// runs the "all healthy exit points" branch -- a single SELECT FROM
// wireguard_peers p (11 projected columns). Response shape:
// {status, exit_points, count}.

func ws5iExitPointCols() []string {
	return []string{
		"id", "peer_name", "agent_id", "country_code", "country_name",
		"city", "latitude", "longitude", "active_clients", "avg_latency_ms", "status",
	}
}

func TestWS5I_HandleGetExitPoints_Happy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM wireguard_peers p").
		WillReturnRows(sqlmock.NewRows(ws5iExitPointCols()).AddRow(
			5, "exit-de", "agent-1", "DE", "DE", "Berlin", 0, 0, 2, 18.0, "online"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/overlay/exit-points", nil)
	w := httptest.NewRecorder()
	g.HandleGetExitPoints(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Status     string `json:"status"`
		Count      int    `json:"count"`
		ExitPoints []struct {
			ID       int    `json:"id"`
			PeerName string `json:"peer_name"`
		} `json:"exit_points"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Status != "success" || resp.Count != 1 || len(resp.ExitPoints) != 1 ||
		resp.ExitPoints[0].ID != 5 || resp.ExitPoints[0].PeerName != "exit-de" {
		t.Errorf("unexpected exit-points body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5I_HandleGetExitPoints_Empty(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM wireguard_peers p").
		WillReturnRows(sqlmock.NewRows(ws5iExitPointCols()))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleGetExitPoints(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"count":0`) || !contains(body, `"exit_points":[]`) {
		t.Errorf("expected empty exit_points + count 0, got %s", body)
	}
}

func TestWS5I_HandleGetExitPoints_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM wireguard_peers p").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleGetExitPoints(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleGetShieldDetails (not-found path) ------------------------
//
// One QueryRow FROM overlay_shield_connections (29 cols). Any scan error -- in
// particular sql.ErrNoRows for a missing peer -- maps to 404. The happy path's
// 29-column scan is brittle and out of scope; the not-found guard is the
// isolated branch worth pinning.

func TestWS5I_HandleGetShieldDetails_NotFound_404(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM overlay_shield_connections osc").WithArgs("99").
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/overlay/shields/99", nil)
	req = mux.SetURLVars(req, map[string]string{"peer_id": "99"})
	w := httptest.NewRecorder()
	g.HandleGetShieldDetails(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
}

// --- Gateway.HandleGetBulkExitImportJob -------------------------------------
//
// Parses an int64 job id, then QueryRow FROM bulk_exit_import_jobs (11 cols).
// Invalid id -> 400, ErrNoRows -> 404, DB error -> 500. The happy path's second
// (items) query is exercised only indirectly; the guard branches are the
// isolated single-statement paths.

func TestWS5I_HandleGetBulkExitImportJob_InvalidID_400(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-number"})
	w := httptest.NewRecorder()
	g.HandleGetBulkExitImportJob(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestWS5I_HandleGetBulkExitImportJob_NotFound_404(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM bulk_exit_import_jobs WHERE id").WithArgs(int64(7)).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()
	g.HandleGetBulkExitImportJob(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d", w.Code)
	}
}

func TestWS5I_HandleGetBulkExitImportJob_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM bulk_exit_import_jobs WHERE id").WithArgs(int64(7)).
		WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()
	g.HandleGetBulkExitImportJob(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleCrossProtocolStats (DB-error path) -----------------------
//
// getUnifiedRoutingEngine() lazily builds a non-nil engine from
// g.dbManager.GetDB, so the handler proceeds into GetCrossProtocolStats. The
// first SELECT (CountClientsByProtocolRow) failing short-circuits the whole
// stats build with a 500 -- only that one query needs to be expected.

func TestWS5I_HandleCrossProtocolStats_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/unified-routing/stats", nil)
	w := httptest.NewRecorder()
	g.HandleCrossProtocolStats(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// --- Gateway.handleGetActiveFirewallRules (not-connected path) --------------
//
// No DB. With no agent in g.agents for the requested agent_id, the handler
// short-circuits with 503 before any WebSocket command is sent.

func TestWS5I_HandleGetActiveFirewallRules_AgentNotConnected_503(t *testing.T) {
	g, _ := newReadHandlerGateway(t) // g.agents is empty

	req := httptest.NewRequest(http.MethodGet, "/api/v1/agents/agent-x/firewall/rules", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-x"})
	w := httptest.NewRecorder()
	g.handleGetActiveFirewallRules(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("want 503, got %d (%s)", w.Code, w.Body.String())
	}
}

// --- Gateway.HandleGetInterfaceExitPoints (validation branches) -------------
//
// No DB on these paths. The handler validates protocol + numeric id + a fixed
// protocol allow-list before ever touching g.unifiedVPNRepo, so the bad-input
// branches are exercisable without wiring the repo.

func TestWS5I_HandleGetInterfaceExitPoints_InvalidID_400(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "abc"})
	w := httptest.NewRecorder()
	g.HandleGetInterfaceExitPoints(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestWS5I_HandleGetInterfaceExitPoints_UnsupportedProtocol_400(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "ssh", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleGetInterfaceExitPoints(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
