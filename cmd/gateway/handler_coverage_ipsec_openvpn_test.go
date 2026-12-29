package main

// Coverage tests for previously-untested IPSec and OpenVPN HTTP handlers.
//
// All tests drive the handlers via httptest + sqlmock; no real database or
// network is touched. Each handler is exercised on its happy path (where it is
// reachable without a live agent WebSocket) plus its easy error branches
// (400 bad method/param, 404 not found, 500 DB error, 401 unauthenticated).
//
// The shared Gateway is built with dbManager and connectionPool pointing at the
// same mocked *sql.DB, mirroring the pattern in ipsec_connections_api_test.go.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/testutil"
)

// newHandlerCovGateway builds a Gateway whose dbManager and connectionPool both
// resolve to the same mocked *sql.DB.
func newHandlerCovGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	pool := &ConnectionPoolManager{currentDB: db}
	return &Gateway{
		dbManager:      &DatabaseManager{connectionPool: pool},
		connectionPool: pool,
		agents:         map[string]*AgentConnection{},
	}, mock
}

// covWithClaims attaches a minimal authenticated JWTClaims to the request
// context so handlers gated by GetUserClaims proceed past the 401 branch.
func covWithClaims(r *http.Request) *http.Request {
	claims := &JWTClaims{Role: "admin"}
	return r.WithContext(context.WithValue(r.Context(), ctxKeyUserClaims, claims))
}

// ===========================================================================
// HandleListOpenVPNClientTemplates -- GET list, full round-trip
// ===========================================================================

// openvpnClientTemplateColumns mirrors the 23-column SELECT in
// OpenVPNClientTemplateOperationsUseCase.ListTemplates.
var openvpnClientTemplateColumns = []string{
	"id", "template_name", "interface_id", "interface_name", "interface_role",
	"tunnel_type", "redirect_gateway", "push_routes", "iroute", "bypass_networks", "excluded_networks",
	"push_dns", "push_options", "client_type", "keepalive_ping", "keepalive_timeout",
	"push_reset", "description", "created_by", "default_username", "default_password",
	"created_at", "updated_at",
}

func TestHandleListOpenVPNClientTemplates_RoundTrip(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	now := time.Now().Truncate(time.Second)

	mock.ExpectQuery(`FROM openvpn_client_templates`).
		WillReturnRows(sqlmock.NewRows(openvpnClientTemplateColumns).AddRow(
			5, "tmpl-full", 3, "tun0", "server",
			"full", true, "{10.0.0.0/24}", "{}", "{}", "{}",
			"{1.1.1.1}", "{}", "user", 10, 60,
			false, "desc", "admin", "alice", "secret",
			now, now,
		))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/client-templates", nil)
	w := httptest.NewRecorder()
	g.HandleListOpenVPNClientTemplates(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var body struct {
		Success bool `json:"success"`
		Count   int  `json:"count"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !body.Success || body.Count != 1 {
		t.Errorf("envelope wrong: success=%v count=%d", body.Success, body.Count)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestHandleListOpenVPNClientTemplates_DBError_500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM openvpn_client_templates`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/client-templates", nil)
	w := httptest.NewRecorder()
	g.HandleListOpenVPNClientTemplates(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleListOpenVPNClientTemplatesByInterface -- bad ID + DB error
// ===========================================================================

func TestHandleListOpenVPNClientTemplatesByInterface_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleListOpenVPNClientTemplatesByInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleListOpenVPNClientTemplatesByInterface_DBError_500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM openvpn_client_templates`).
		WithArgs(3).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/interfaces/3/templates", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleListOpenVPNClientTemplatesByInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleListIPSecTemplates -- empty round-trip + DB error
// ===========================================================================

var ipsecTemplateColumns = []string{
	"id", "template_name", "interface_id", "description", "template_type",
	"local_ts", "remote_ts",
	"auth_method", "ike_version", "ike_proposals", "ike_lifetime",
	"esp_proposals", "child_lifetime",
	"dpd_delay", "dpd_timeout", "dpd_action",
	"start_action", "close_action", "mode",
	"rekey_time", "reauth_time", "fragmentation",
	"bypass_networks", "push_routes", "peer_networks",
	"created_by", "created_at", "updated_at",
	"interface_name",
}

func TestHandleListIPSecTemplates_EmptyRoundTrip(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM ipsec_connection_templates`).
		WillReturnRows(sqlmock.NewRows(ipsecTemplateColumns))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/templates", nil)
	w := httptest.NewRecorder()
	g.HandleListIPSecTemplates(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var body struct {
		Templates []interface{} `json:"templates"`
		Count     int           `json:"count"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Count != 0 || len(body.Templates) != 0 {
		t.Errorf("want empty list, got count=%d len=%d", body.Count, len(body.Templates))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestHandleListIPSecTemplates_DBError_500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM ipsec_connection_templates`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/templates", nil)
	w := httptest.NewRecorder()
	g.HandleListIPSecTemplates(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleDeleteIPSecEAPUser -- full round-trip + error branches
// ===========================================================================

func TestHandleDeleteIPSecEAPUser_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleDeleteIPSecEAPUser(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleDeleteIPSecEAPUser_NotFound_404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`SELECT username, interface_id FROM ipsec_eap_users WHERE id = \$1`).
		WithArgs(9).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/ipsec/eap-users/9", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleDeleteIPSecEAPUser(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestHandleDeleteIPSecEAPUser_LookupError_500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`SELECT username, interface_id FROM ipsec_eap_users WHERE id = \$1`).
		WithArgs(9).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/ipsec/eap-users/9", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleDeleteIPSecEAPUser(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestHandleDeleteIPSecEAPUser_RoundTrip_204(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`SELECT username, interface_id FROM ipsec_eap_users WHERE id = \$1`).
		WithArgs(9).
		WillReturnRows(sqlmock.NewRows([]string{"username", "interface_id"}).AddRow("bob", 4))
	mock.ExpectQuery(`FROM ipsec_eap_users u`).WithArgs(9).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	mock.ExpectExec(`DELETE FROM ipsec_eap_users WHERE id = \$1`).
		WithArgs(9).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`COALESCE\(ppk_required, false\)`).WithArgs(4).
		WillReturnRows(sqlmock.NewRows([]string{"pq_safe", "ppk_required", "is_running"}).AddRow(false, false, false))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/ipsec/eap-users/9", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleDeleteIPSecEAPUser(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("want 204, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestHandleDeleteIPSecEAPUser_DeleteError_500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`SELECT username, interface_id FROM ipsec_eap_users WHERE id = \$1`).
		WithArgs(9).
		WillReturnRows(sqlmock.NewRows([]string{"username", "interface_id"}).AddRow("bob", 4))
	mock.ExpectExec(`DELETE FROM ipsec_eap_users WHERE id = \$1`).
		WithArgs(9).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/ipsec/eap-users/9", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleDeleteIPSecEAPUser(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleIPSecClientsGeoGraph / HandleOpenVPNClientsGeoGraph
// ===========================================================================

func TestHandleIPSecClientsGeoGraph_Unauthenticated_401(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/clients/geo-graph", nil)
	w := httptest.NewRecorder()
	g.HandleIPSecClientsGeoGraph(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", w.Code)
	}
}

func TestHandleIPSecClientsGeoGraph_EmptyGraph_200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	// Agent public-IP lookup (warning-only on error, but supply empty rows).
	mock.ExpectQuery(`FROM agent_configurations`).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "public_ipv4", "public_fqdn"}))
	// Main IPSec geo query returns no rows -> empty graph.
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WillReturnRows(sqlmock.NewRows([]string{
			"interface_id", "interface_name", "interface_type", "interface_role",
			"agent_id", "status", "listen_port", "connection_id", "connection_name",
			"remote_address", "remote_id", "is_connected", "connected_since",
		}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/clients/geo-graph", nil)
	req = covWithClaims(req)
	w := httptest.NewRecorder()
	g.HandleIPSecClientsGeoGraph(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestHandleIPSecClientsGeoGraph_DBError_500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM agent_configurations`).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "public_ipv4", "public_fqdn"}))
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/clients/geo-graph", nil)
	req = covWithClaims(req)
	w := httptest.NewRecorder()
	g.HandleIPSecClientsGeoGraph(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestHandleOpenVPNClientsGeoGraph_Unauthenticated_401(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/clients/geo-graph", nil)
	w := httptest.NewRecorder()
	g.HandleOpenVPNClientsGeoGraph(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", w.Code)
	}
}

func TestHandleOpenVPNClientsGeoGraph_EmptyGraph_200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM agent_configurations`).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "public_ipv4", "public_fqdn"}))
	mock.ExpectQuery(`FROM openvpn_interfaces i`).
		WillReturnRows(sqlmock.NewRows([]string{
			"interface_id", "interface_name", "interface_role", "agent_id",
			"status", "listen_address", "listen_port", "client_id", "client_name",
			"certificate_cn", "is_connected", "real_address", "virtual_address",
			"connected_since",
		}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/clients/geo-graph", nil)
	req = covWithClaims(req)
	w := httptest.NewRecorder()
	g.HandleOpenVPNClientsGeoGraph(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// OpenVPN interface control handlers -- reachable error branches
//
// prepareOpenVPNControlContext is shared by Start/Stop/Restart/Reload/Status.
// Its bad-ID (400), interface-not-found (404), DB-error (500) and
// agent-not-connected (404) branches are reachable without a live agent.
// ===========================================================================

func TestHandleStartOpenVPNInterface_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleStartOpenVPNInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// The repository wraps sql.ErrNoRows with %w; prepareOpenVPNControlContext now
// detects it via errors.Is, so a missing interface returns 404 (previously the
// direct err == sql.ErrNoRows comparison fell through to a generic 500).
func TestHandleStopOpenVPNInterface_WrappedNoRows_404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WithArgs(3).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/3/stop", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleStopOpenVPNInterface(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestHandleRestartOpenVPNInterface_DBError_500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WithArgs(3).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/3/restart", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleRestartOpenVPNInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestHandleReloadOpenVPNInterface_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleReloadOpenVPNInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleGetOpenVPNInterfaceStatus_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNInterfaceStatus(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// HandleSetOpenVPNAutostart decodes the JSON body before the control context,
// so a malformed body short-circuits to 400 with no DB access.
func TestHandleSetOpenVPNAutostart_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn/interfaces/3/autostart",
		bytes.NewBufferString(`{not-json`))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleSetOpenVPNAutostart(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}
