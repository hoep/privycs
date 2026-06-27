package main

// WS5 (batch G) coverage for additional SIMPLE read-only HTTP handlers
// (GET/list endpoints whose body is essentially "run one or a few SELECTs and
// write JSON"). Same approach as the earlier WS5/WS5b..WS5f batches: httptest +
// a sqlmock-backed database, asserting the documented status code and the
// response-body shape on happy / empty / DB-error paths.
//
// Query regexps are byte-faithful to the source SQL (anchored on a stable
// fragment) so a query-text change surfaces as a test failure rather than
// silently passing.
//
// Handlers covered here (all previously 0% in cmd/gateway):
//   Gateway.HandleGetActivity                            (api_activity_handlers.go)
//   Gateway.HandleMTURecommendations                     (mtu_fix_api.go)
//   Gateway.HandleMTUDiscoveryInterfaces  (DB-error path) (mtu_discovery_api.go)
//   Gateway.HandleGetInterfaces           (empty/error)   (interfaces_api.go)
//   Gateway.handleListAgents              (empty/error)   (agent_config_admin_query.go)
//   AuthEndpoints.HandleAuthHealthCheck                  (auth_endpoints.go)
//   SimplifiedOverlayProviderAPI.HandleListProviderInterfaces (overlay_providers_simplified_api.go)
//
// SKIPPED (and why), encountered while sweeping the remaining 0% GET handlers:
//   DBMaintenanceAPIHandler.HandleGetScheduledConfig -- reads through a
//       package-global singleton worker (GetScheduledMaintenanceWorker +
//       maintenanceWorker) whose first init runs loadConfig() against the DB;
//       exercising it pollutes/serialises global state across the package and
//       is not a single isolated SELECT.
//   GatewayBackupHandler.HandleListGatewayBackups -- scans the filesystem
//       (os.ReadDir of the backup dirs), not the DB; no sqlmock surface.
//   Gateway.HandleListOpenVPNOverlayExits -- fans out to several repositories
//       (exits + provider lookup + interface-name lookup) per request; not a
//       single simple read.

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

// --- Gateway.HandleGetActivity ----------------------------------------------
//
// One big UNION-ALL SELECT bound with a single $1 (the LIMIT). The result rows
// are scanned into ActivityEvent; scan failures are skipped silently, so a
// well-formed row maps 1:1 to an event. Response shape: {status, count, range,
// events}.

func ws5gActivityCols() []string {
	// Matches the projected column order in buildActivityQuery /
	// scanActivityRow: type, event_id, event_type, interface_name, agent_id,
	// event_timestamp, peer_key, peer_name, peer_type, peer_endpoint,
	// triggered_by, success, actor_username, target_name, severity, signature,
	// old_status, new_status.
	return []string{
		"type", "event_id", "event_type", "interface_name", "agent_id", "event_timestamp",
		"peer_key", "peer_name", "peer_type", "peer_endpoint",
		"triggered_by", "success", "actor_username", "target_name", "severity",
		"signature", "old_status", "new_status",
	}
}

func TestWS5G_HandleGetActivity_Happy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	now := time.Now()
	rows := sqlmock.NewRows(ws5gActivityCols()).AddRow(
		"interface", "evt-1", "start", "wg0", "agent-1", now,
		"", "", "other", "",
		"admin", true, "", "", "info",
		"", "", "",
	)
	mock.ExpectQuery("FROM interface_control_events").WithArgs(50).WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/activity", nil)
	w := httptest.NewRecorder()
	g.HandleGetActivity(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Status string `json:"status"`
		Count  int    `json:"count"`
		Events []struct {
			ID        string `json:"id"`
			Type      string `json:"type"`
			EventType string `json:"event_type"`
		} `json:"events"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Status != "success" || resp.Count != 1 || len(resp.Events) != 1 ||
		resp.Events[0].ID != "evt-1" || resp.Events[0].Type != "interface" ||
		resp.Events[0].EventType != "start" {
		t.Errorf("unexpected activity body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5G_HandleGetActivity_Empty(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM interface_control_events").
		WillReturnRows(sqlmock.NewRows(ws5gActivityCols()))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/activity?range=1h&limit=10", nil)
	w := httptest.NewRecorder()
	g.HandleGetActivity(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	// events must serialise as [] (not null) and count 0.
	if body := w.Body.String(); !contains(body, `"events":[]`) || !contains(body, `"count":0`) {
		t.Errorf("expected empty events array + count 0, got %s", body)
	}
}

func TestWS5G_HandleGetActivity_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM interface_control_events").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleGetActivity(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleMTURecommendations ---------------------------------------
//
// Enumerates WireGuard, OpenVPN and IPSec interfaces for an agent (three
// separate SELECTs through MTUFixSQL) and emits a recommendation per row. Every
// per-protocol error is swallowed, so even a total DB failure still yields a
// 200 with an empty recommendations list -- only the happy path needs rows.

func TestWS5G_HandleMTURecommendations_Happy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM wireguard_interfaces WHERE agent_id").WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"interface_name", "interface_role", "mtu"}).
			AddRow("wg0", "overlay_clients", 1420))
	mock.ExpectQuery("FROM openvpn_interfaces WHERE agent_id").WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"interface_name", "interface_role"}).
			AddRow("ovpn0", "normal"))
	mock.ExpectQuery("FROM ipsec_interfaces WHERE agent_id").WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"interface_name", "interface_role"}).
			AddRow("ipsec0", "overlay_clients"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/agents/agent-1/mtu/recommendations", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleMTURecommendations(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success         bool `json:"success"`
		Recommendations []struct {
			InterfaceName string `json:"interface_name"`
			InterfaceRole string `json:"interface_role"`
		} `json:"recommendations"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || len(resp.Recommendations) != 3 {
		t.Errorf("expected 3 recommendations, got %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5G_HandleMTURecommendations_Empty(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM wireguard_interfaces WHERE agent_id").
		WillReturnRows(sqlmock.NewRows([]string{"interface_name", "interface_role", "mtu"}))
	mock.ExpectQuery("FROM openvpn_interfaces WHERE agent_id").
		WillReturnRows(sqlmock.NewRows([]string{"interface_name", "interface_role"}))
	mock.ExpectQuery("FROM ipsec_interfaces WHERE agent_id").
		WillReturnRows(sqlmock.NewRows([]string{"interface_name", "interface_role"}))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleMTURecommendations(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"success":true`) {
		t.Errorf("expected success:true, got %s", body)
	}
}

// A total DB failure still degrades gracefully to 200 (all per-protocol errors
// are swallowed); recommendations is null/empty.
func TestWS5G_HandleMTURecommendations_AllDBError_StillOK(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM wireguard_interfaces WHERE agent_id").WillReturnError(sql.ErrConnDone)
	mock.ExpectQuery("FROM openvpn_interfaces WHERE agent_id").WillReturnError(sql.ErrConnDone)
	mock.ExpectQuery("FROM ipsec_interfaces WHERE agent_id").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleMTURecommendations(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("want 200 even on DB error, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"success":true`) {
		t.Errorf("expected success:true, got %s", body)
	}
}

// --- Gateway.HandleMTUDiscoveryInterfaces (DB-error path) -------------------
//
// The first SELECT (WireGuard interfaces+peers) failing short-circuits the
// handler with a 500 before the OpenVPN/IPSec branches; only that one query
// needs to be expected.

func TestWS5G_HandleMTUDiscoveryInterfaces_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM wireguard_interfaces wi").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/agents/agent-1/mtu/discovery", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleMTUDiscoveryInterfaces(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleGetInterfaces (empty / DB-error) -------------------------
//
// One grouped SELECT FROM wireguard_interfaces (LEFT JOIN peers). The happy
// path projects 30 columns; the empty and DB-error branches are the simple,
// stable ones to assert here.

func TestWS5G_HandleGetInterfaces_Empty(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	// Column set is irrelevant for an empty result; the handler just iterates
	// zero rows and writes an empty interfaces array.
	mock.ExpectQuery("FROM wireguard_interfaces i").
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/interfaces", nil)
	w := httptest.NewRecorder()
	g.HandleGetInterfaces(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	// The handler writes the interfaces slice directly as a top-level JSON
	// array (frontend-compat format), so an empty result serialises as "[]".
	if body := w.Body.String(); !contains(body, `[]`) {
		t.Errorf("expected empty interfaces array, got %s", body)
	}
}

func TestWS5G_HandleGetInterfaces_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM wireguard_interfaces i").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleGetInterfaces(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.handleListAgents (empty / DB-error) ----------------------------
//
// Top-level SELECT FROM agent_configurations, then an N+1 hydration per agent.
// The empty result (no agents -> no hydration) and the top-level query failing
// are the isolated, single-query branches.

func TestWS5G_HandleListAgents_Empty(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM agent_configurations ac").
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/agents", nil)
	w := httptest.NewRecorder()
	g.handleListAgents(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5G_HandleListAgents_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM agent_configurations ac").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.handleListAgents(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- AuthEndpoints.HandleAuthHealthCheck ------------------------------------
//
// No DB. With no authManager wired, AuthHealthCheck reports "not_initialized"
// -> the handler maps any non-"healthy" status to 503. A non-GET method is
// rejected with 405 before the health check runs.

func TestWS5G_HandleAuthHealthCheck_NotInitialized_503(t *testing.T) {
	g, _ := newReadHandlerGateway(t) // authManager is nil
	ae := &AuthEndpoints{gateway: g}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/health", nil)
	w := httptest.NewRecorder()
	ae.HandleAuthHealthCheck(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d (%s)", w.Code, w.Body.String())
	}
	if body := w.Body.String(); !contains(body, "not_initialized") {
		t.Errorf("expected not_initialized status, got %s", body)
	}
}

func TestWS5G_HandleAuthHealthCheck_WrongMethod_405(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	ae := &AuthEndpoints{gateway: g}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/health", nil)
	w := httptest.NewRecorder()
	ae.HandleAuthHealthCheck(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("want 405, got %d", w.Code)
	}
}

// --- SimplifiedOverlayProviderAPI.HandleListProviderInterfaces --------------
//
// One UNION-ALL SELECT across WireGuard / OpenVPN / IPSec overlay-provider
// interfaces (16 projected columns). Response shape: {interfaces, total}.

func ws5gNewSimplifiedOverlayAPI(db *sql.DB) *SimplifiedOverlayProviderAPI {
	return &SimplifiedOverlayProviderAPI{getDB: func() *sql.DB { return db }}
}

func ws5gProviderIfaceCols() []string {
	return []string{
		"id", "agent_id", "interface_name", "interface_type", "interface_role",
		"listen_port", "public_key", "address", "dns", "mtu", "status",
		"created_at", "updated_at", "vpn_type", "peer_count", "healthy_peers",
	}
}

func TestWS5G_HandleListProviderInterfaces_Happy(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	now := time.Now()
	rows := sqlmock.NewRows(ws5gProviderIfaceCols()).AddRow(
		7, "agent-1", "wg-prov0", "wireguard", "overlay_providers",
		51820, "PUBKEY==", "10.200.0.1/24", nil, 1420, "active",
		now, now, "wireguard", 3, 2,
	)
	mock.ExpectQuery("FROM wireguard_interfaces i").WillReturnRows(rows)

	api := ws5gNewSimplifiedOverlayAPI(db)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/provider-interfaces", nil)
	w := httptest.NewRecorder()
	api.HandleListProviderInterfaces(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Total      int `json:"total"`
		Interfaces []struct {
			ID            int    `json:"id"`
			InterfaceName string `json:"interface_name"`
			Name          string `json:"name"`
			VpnType       string `json:"vpn_type"`
		} `json:"interfaces"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Total != 1 || len(resp.Interfaces) != 1 ||
		resp.Interfaces[0].ID != 7 || resp.Interfaces[0].InterfaceName != "wg-prov0" ||
		resp.Interfaces[0].Name != "wg-prov0" || resp.Interfaces[0].VpnType != "wireguard" {
		t.Errorf("unexpected provider-interfaces body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5G_HandleListProviderInterfaces_Empty(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	mock.ExpectQuery("FROM wireguard_interfaces i").
		WillReturnRows(sqlmock.NewRows(ws5gProviderIfaceCols()))

	api := ws5gNewSimplifiedOverlayAPI(db)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	api.HandleListProviderInterfaces(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"total":0`) {
		t.Errorf("expected total 0, got %s", body)
	}
}

func TestWS5G_HandleListProviderInterfaces_DBError_500(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	mock.ExpectQuery("FROM wireguard_interfaces i").WillReturnError(sql.ErrConnDone)

	api := ws5gNewSimplifiedOverlayAPI(db)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	api.HandleListProviderInterfaces(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}
