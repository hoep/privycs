package main

// WS5 (batch B) coverage for additional SIMPLE read-only HTTP handlers
// (GET/list endpoints whose body is essentially "run one or a few SELECTs and
// write JSON"). Same approach as simple_read_handlers_coverage_test.go and
// simple_read_handlers_ws5_coverage_test.go: httptest + a sqlmock-backed Gateway
// (via the shared newReadHandlerGateway helper), asserting the documented status
// code and response-body shape on happy / empty / DB-error paths.
//
// Query regexps are byte-faithful to the source SQL (anchored on a stable
// fragment) so a query-text change surfaces as a test failure rather than
// silently passing.
//
// Handlers covered here (all previously 0% in cmd/gateway):
//   Gateway.handleGetWhitelistEntries  (crowdsec_whitelist_api.go)
//   Gateway.handleGetTopCategories     (taxonomy_api_legacy.go)
//   Gateway.handleListServices         (service_discovery_handler.go)
//   Gateway.HandleGetAuditStats        (audit_log_api.go)
//   Gateway.handleListMyConfigs        (connect_my_configs_api.go)
//
// SKIPPED (and why), encountered while sweeping GET handlers:
//   HandleListIPSecEAPUsers          -- runs the 60+column getIPSecInterfaceByID
//                                       precheck scan before the simple list.
//   HandleListBackups                -- pure filesystem IO (os.ReadDir), no DB.
//   HandleGetTwinAutosyncSettings    -- reads a package-global cached settings
//                                       struct (twinSettings); not test-isolated
//                                       and would race other tests.

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// --- Gateway.handleGetWhitelistEntries --------------------------------------
//
// One SELECT FROM crowdsec_whitelist (via WhitelistService -> WhitelistRepository
// GetAllEntries). agent_id comes from the mux var.

func whitelistEntryCols() []string {
	return []string{
		"id", "agent_id", "ip_address", "cidr_notation", "whitelist_type",
		"reason", "created_by", "created_at", "updated_at", "is_active",
		"source", "sync_status",
	}
}

func TestHandleGetWhitelistEntries_Happy_ReturnsEntries(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	rows := sqlmock.NewRows(whitelistEntryCols()).AddRow(
		int64(1), "agent-1", "10.0.0.1", "10.0.0.1/32", "ip",
		"trusted host", "admin", time.Now(), nil, true,
		"gateway", "synced",
	)
	mock.ExpectQuery("FROM crowdsec_whitelist").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/agents/agent-1/whitelist", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.handleGetWhitelistEntries(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool `json:"success"`
		Entries []struct {
			CIDRNotation string `json:"cidr_notation"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || len(resp.Entries) != 1 || resp.Entries[0].CIDRNotation != "10.0.0.1/32" {
		t.Errorf("unexpected whitelist body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestHandleGetWhitelistEntries_Empty_ReturnsEmpty(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM crowdsec_whitelist").WillReturnRows(sqlmock.NewRows(whitelistEntryCols()))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.handleGetWhitelistEntries(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"success":true`) {
		t.Errorf("expected success:true, got %s", body)
	}
}

func TestHandleGetWhitelistEntries_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM crowdsec_whitelist").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.handleGetWhitelistEntries(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"success":false`) {
		t.Errorf("error body should report success:false, got %s", body)
	}
}

// --- Gateway.handleGetTopCategories -----------------------------------------
//
// Dispatches on ?source= to one of three SELECTs, then scanCategoryStats over
// (category_id, category_name, domain, severity, count). Default source
// ("consolidated") runs the combined_categories CTE; ?source=crowdsec runs the
// crowdsec_decisions query.

func categoryStatsCols() []string {
	return []string{"threat_category_id", "threat_category_name", "threat_domain", "threat_severity", "count"}
}

func TestHandleGetTopCategories_DefaultSource_Happy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	rows := sqlmock.NewRows(categoryStatsCols()).
		AddRow("cat-1", "Reconnaissance", "RECONNAISSANCE", "high", 42)
	mock.ExpectQuery("combined_categories").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/agents/agent-1/taxonomy/top", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.handleGetTopCategories(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success    bool   `json:"success"`
		Source     string `json:"source"`
		Categories []struct {
			CategoryID   string `json:"category_id"`
			CategoryName string `json:"category_name"`
			Severity     string `json:"severity"`
			Count        int    `json:"count"`
		} `json:"categories"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || resp.Source != "consolidated" || len(resp.Categories) != 1 ||
		resp.Categories[0].CategoryName != "Reconnaissance" || resp.Categories[0].Count != 42 {
		t.Errorf("unexpected categories body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// A NULL severity must default to "medium" (scanCategoryStats branch).
func TestHandleGetTopCategories_CrowdSecSource_NullSeverityDefaultsMedium(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	rows := sqlmock.NewRows(categoryStatsCols()).
		AddRow("cat-2", "C2 Beaconing", "COMMAND & CONTROL", nil, 7)
	mock.ExpectQuery("FROM crowdsec_decisions").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/x?source=crowdsec", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.handleGetTopCategories(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Source     string `json:"source"`
		Categories []struct {
			Severity string `json:"severity"`
		} `json:"categories"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Source != "crowdsec" || len(resp.Categories) != 1 || resp.Categories[0].Severity != "medium" {
		t.Errorf("null severity should default to medium: %+v", resp)
	}
}

func TestHandleGetTopCategories_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("combined_categories").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.handleGetTopCategories(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"success":false`) {
		t.Errorf("error body should report success:false, got %s", body)
	}
}

// --- Gateway.handleListServices ---------------------------------------------
//
// One SELECT FROM services LEFT JOIN networks (23 projected columns). No mux
// vars; optional filters are read from the query string.

func serviceListCols() []string {
	return []string{
		"id", "network_id", "service_name", "description", "protocol", "port",
		"internal_ip", "health_check_type", "health_check_path",
		"health_check_skip_tls", "health_check_interval_seconds",
		"health_check_timeout_seconds", "health_status", "health_last_checked_at",
		"health_last_error", "health_consecutive_failures", "dns_name",
		"is_active", "tags", "created_at", "updated_at", "created_by",
		"network_name", "network_cidr",
	}
}

func TestHandleListServices_Happy_ReturnsServices(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	rows := sqlmock.NewRows(serviceListCols()).AddRow(
		1, "net-1", "api", "edge api", "https", 443,
		"10.0.0.5", "http", "/healthz",
		false, 30,
		5, "healthy", nil,
		nil, 0, "api.svc.internal",
		true, "{web,prod}", time.Now(), time.Now(), nil,
		"core-net", "10.0.0.0/24",
	)
	mock.ExpectQuery("FROM services s").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/services", nil)
	w := httptest.NewRecorder()
	g.handleListServices(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Total    int `json:"total"`
		Services []struct {
			ServiceName string `json:"service_name"`
			Port        int    `json:"port"`
		} `json:"services"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Total != 1 || len(resp.Services) != 1 || resp.Services[0].ServiceName != "api" || resp.Services[0].Port != 443 {
		t.Errorf("unexpected services body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestHandleListServices_Empty_ReturnsEmptyArray(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM services s").WillReturnRows(sqlmock.NewRows(serviceListCols()))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.handleListServices(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	// services must serialize as [] (not null) and total 0.
	if body := w.Body.String(); !contains(body, `"services":[]`) || !contains(body, `"total":0`) {
		t.Errorf("expected empty services array + total 0, got %s", body)
	}
}

func TestHandleListServices_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM services s").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.handleListServices(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleGetAuditStats --------------------------------------------
//
// Runs three queries against the auditEventsSource UNION: a COUNT/SUM
// aggregate, a per-event-type grouping, and a recent-failures list. ALL three
// query errors are intentionally swallowed (the handler always returns 200), so
// the happy path registers all three and the "all queries fail" path still
// asserts 200 with zeroed counts.

func TestHandleGetAuditStats_Happy_ComputesStats(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\), COALESCE\(SUM`).
		WillReturnRows(sqlmock.NewRows([]string{"count", "success", "fail"}).AddRow(10, 7, 3))
	mock.ExpectQuery("GROUP BY COALESCE").
		WillReturnRows(sqlmock.NewRows([]string{"event_type", "count"}).
			AddRow("auth_login", 6).AddRow("auth_logout", 4))
	mock.ExpectQuery("success = false AND").
		WillReturnRows(sqlmock.NewRows([]string{"email", "ip_address", "error_message", "created_at"}).
			AddRow("bad@example.com", "10.0.0.9", "invalid password", time.Now()))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/audit/stats?hours=12", nil)
	w := httptest.NewRecorder()
	g.HandleGetAuditStats(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success      bool           `json:"success"`
		Total        int            `json:"total"`
		SuccessCount int            `json:"success_count"`
		FailureCount int            `json:"failure_count"`
		Hours        int            `json:"hours"`
		ByEventType  map[string]int `json:"by_event_type"`
		RecentFails  []struct {
			Email string `json:"email"`
		} `json:"recent_failures"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || resp.Total != 10 || resp.SuccessCount != 7 || resp.FailureCount != 3 ||
		resp.Hours != 12 || resp.ByEventType["auth_login"] != 6 ||
		len(resp.RecentFails) != 1 || resp.RecentFails[0].Email != "bad@example.com" {
		t.Errorf("unexpected audit stats body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// Every query failing still yields 200 with zeroed aggregate counts (the
// handler deliberately ignores each query's error).
func TestHandleGetAuditStats_AllQueriesFail_StillOKZeroed(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\), COALESCE\(SUM`).WillReturnError(sql.ErrConnDone)
	mock.ExpectQuery("GROUP BY COALESCE").WillReturnError(sql.ErrConnDone)
	mock.ExpectQuery("success = false AND").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleGetAuditStats(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200 even when queries fail, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"total":0`) || !contains(body, `"success":true`) {
		t.Errorf("expected zeroed stats with success:true, got %s", body)
	}
}

// --- Gateway.handleListMyConfigs --------------------------------------------
//
// Self-service endpoint: reads *JWTClaims from the request context, then runs
// three per-protocol SELECTs (WireGuard / OpenVPN / IPSec). Each query error is
// swallowed, so the handler returns 200 with whatever it could collect. Missing
// claims -> 401.

func withUserClaims(req *http.Request, claims *JWTClaims) *http.Request {
	return req.WithContext(context.WithValue(req.Context(), ctxKeyUserClaims, claims))
}

func TestHandleListMyConfigs_Unauthenticated_401(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/my-configs", nil)
	w := httptest.NewRecorder()
	g.handleListMyConfigs(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("missing claims should be 401, got %d", w.Code)
	}
}

func TestHandleListMyConfigs_Happy_AggregatesProtocols(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	// WireGuard: 7 columns.
	mock.ExpectQuery("FROM wireguard_peers wp").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "peer_name", "interface_name", "agent_id", "vpn_ip", "last_handshake", "obfuscation_enabled",
		}).AddRow(1, "laptop", "wg0", "agent-1", "10.8.0.2", "2026-06-25 10:00", false))
	// OpenVPN: 5 columns.
	mock.ExpectQuery("FROM openvpn_clients oc").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "client_name", "interface_name", "agent_id", "vpn_ip",
		}).AddRow(2, "phone", "tun0", "agent-1", "10.9.0.3"))
	// IPSec: 5 columns.
	mock.ExpectQuery("FROM ipsec_connections ic").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "connection_name", "interface_name", "agent_id", "vpn_ip",
		}).AddRow(3, "tablet", "ipsec0", "agent-1", "10.10.0.4"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/my-configs", nil)
	req = withUserClaims(req, &JWTClaims{UserID: "user-1", Email: "u@example.com"})
	w := httptest.NewRecorder()
	g.handleListMyConfigs(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool   `json:"success"`
		User    string `json:"user"`
		Count   int    `json:"count"`
		Configs []struct {
			Protocol string `json:"protocol"`
			PeerName string `json:"peer_name"`
		} `json:"configs"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || resp.User != "u@example.com" || resp.Count != 3 || len(resp.Configs) != 3 {
		t.Fatalf("unexpected my-configs body: %+v", resp)
	}
	gotProtocols := map[string]bool{}
	for _, c := range resp.Configs {
		gotProtocols[c.Protocol] = true
	}
	for _, want := range []string{"wireguard", "openvpn", "ipsec"} {
		if !gotProtocols[want] {
			t.Errorf("missing %s config in aggregated result: %+v", want, resp.Configs)
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// Every protocol query failing is swallowed: the handler still returns 200 with
// an empty configs list (count 0).
func TestHandleListMyConfigs_AllQueriesFail_OKEmpty(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM wireguard_peers wp").WillReturnError(sql.ErrConnDone)
	mock.ExpectQuery("FROM openvpn_clients oc").WillReturnError(sql.ErrConnDone)
	mock.ExpectQuery("FROM ipsec_connections ic").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = withUserClaims(req, &JWTClaims{UserID: "user-1", Email: "u@example.com"})
	w := httptest.NewRecorder()
	g.handleListMyConfigs(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200 even when queries fail, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"count":0`) || !contains(body, `"success":true`) {
		t.Errorf("expected empty configs with success:true, got %s", body)
	}
}
