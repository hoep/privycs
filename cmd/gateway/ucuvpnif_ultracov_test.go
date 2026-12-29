package main

// Coverage tests for unified_vpn_interface_handlers.go.
//
// The existing unified_vpn_interface_validation_test.go only covers the cheap
// bad-ID 400 branches that return before touching the repository. This file
// drives the repository-backed branches (200 / 404 / 500 / 409 / unsupported
// protocol) plus the agent-dispatch error paths, all via httptest + sqlmock so
// no real database or agent WebSocket is required.
//
// The Gateway is built so that dbManager, connectionPool and unifiedVPNRepo all
// resolve to the same mocked *sql.DB (mirroring the uvcCovGateway pattern in
// unified_vpn_connection_handlers_coverage_test.go). The agents map is empty so
// GetAgentByID always returns nil, exercising the "agent not connected" error
// branches deterministically.
//
// Every top-level identifier is prefixed UcUvpnIf so this file can be merged
// with any other *_test.go in package main without collision.

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/testutil"
)

// UcUvpnIfGateway builds a Gateway whose dbManager, connectionPool and
// unifiedVPNRepo all resolve to the same mocked *sql.DB. The agents map is empty
// so agent dispatch always fails with "agent not connected".
func UcUvpnIfGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	pool := &ConnectionPoolManager{currentDB: db}
	return &Gateway{
		dbManager:      &DatabaseManager{connectionPool: pool},
		connectionPool: pool,
		unifiedVPNRepo: NewUnifiedVPNRepository(db),
		agents:         map[string]*AgentConnection{},
	}, mock
}

// UcUvpnIfInterfaceCols mirrors the 23-column SELECT used by GetInterface.
var UcUvpnIfInterfaceCols = []string{
	"protocol", "id", "agent_id", "interface_name", "interface_type",
	"interface_role", "interface_mode", "listen_port", "network_address",
	"server_network", "dns_servers", "mtu", "has_private_key", "public_key",
	"status", "overlay_provider_interface_id", "overlay_routing_policy",
	"autostart", "connection_count", "connected_count", "created_at", "updated_at",
	"obfuscation_enabled",
}

// UcUvpnIfIfaceRow returns a single interface row for the given protocol/id.
// role defaults to "server" so start/restart do not take the overlay_providers
// skip branch.
func UcUvpnIfIfaceRow(protocol string, id int) *sqlmock.Rows {
	now := time.Now().Truncate(time.Second)
	return sqlmock.NewRows(UcUvpnIfInterfaceCols).AddRow(
		protocol, id, "agent-1", "tun0", "tun",
		"server", "server", 1194, nil,
		nil, nil, nil, true, "pubkey",
		"active", nil, nil,
		true, 0, 0, now, now,
		false,
	)
}

func UcUvpnIfVars(protocol, id string) map[string]string {
	return map[string]string{"protocol": protocol, "id": id}
}

// ===========================================================================
// HandleListUnifiedInterfaces
// ===========================================================================

func TestUcUvpnIfList_Success_200(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM`).WillReturnRows(
		sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).WillReturnRows(
		sqlmock.NewRows(UcUvpnIfInterfaceCols))

	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/vpn/interfaces?protocol=wireguard&agent_id=a-1&role=server&status=active&search=tun&page=2&page_size=50", nil)
	w := httptest.NewRecorder()
	g.HandleListUnifiedInterfaces(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var body UnifiedInterfaceListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Page != 2 || body.PageSize != 50 {
		t.Errorf("pagination not honoured: %+v", body)
	}
}

func TestUcUvpnIfList_DBError_500(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM`).WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/interfaces", nil)
	w := httptest.NewRecorder()
	g.HandleListUnifiedInterfaces(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleGetUnifiedInterfaceStats
// ===========================================================================

func TestUcUvpnIfStats_Success_200(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`get_unified_vpn_interface_stats`).WillReturnRows(
		sqlmock.NewRows([]string{
			"total_interfaces", "active_interfaces", "wireguard_count",
			"openvpn_count", "ipsec_count", "total_connections",
			"connected_connections",
		}).AddRow(3, 2, 1, 1, 1, 5, 4))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/interfaces/stats", nil)
	w := httptest.NewRecorder()
	g.HandleGetUnifiedInterfaceStats(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var stats UnifiedVPNStats
	if err := json.Unmarshal(w.Body.Bytes(), &stats); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if stats.TotalInterfaces != 3 || stats.ConnectedConnections != 4 {
		t.Errorf("unexpected stats: %+v", stats)
	}
}

func TestUcUvpnIfStats_DBError_500(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`get_unified_vpn_interface_stats`).WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/interfaces/stats", nil)
	w := httptest.NewRecorder()
	g.HandleGetUnifiedInterfaceStats(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleGetUnifiedInterface
// ===========================================================================

func TestUcUvpnIfGet_DBError_500(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/interfaces/wireguard/3", nil)
	req = mux.SetURLVars(req, UcUvpnIfVars("wireguard", "3"))
	w := httptest.NewRecorder()
	g.HandleGetUnifiedInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUcUvpnIfGet_NotFound_404(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("openvpn", 3).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/interfaces/openvpn/3", nil)
	req = mux.SetURLVars(req, UcUvpnIfVars("openvpn", "3"))
	w := httptest.NewRecorder()
	g.HandleGetUnifiedInterface(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUcUvpnIfGet_Success_200(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnRows(UcUvpnIfIfaceRow("wireguard", 3))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/interfaces/wireguard/3", nil)
	req = mux.SetURLVars(req, UcUvpnIfVars("wireguard", "3"))
	w := httptest.NewRecorder()
	g.HandleGetUnifiedInterface(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var iface UnifiedVPNInterface
	if err := json.Unmarshal(w.Body.Bytes(), &iface); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if iface.InterfaceName != "tun0" {
		t.Errorf("want tun0, got %q", iface.InterfaceName)
	}
}

// ===========================================================================
// HandleCreateUnifiedInterface
// ===========================================================================

// A listen_port already claimed by a WireGuard interface -> 409 Conflict before
// any dispatch.
func TestUcUvpnIfCreate_PortConflict_409(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM wireguard_interfaces`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	body := `{"protocol":"wireguard","agent_id":"a-1","interface_name":"wg0","listen_port":51820}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/interfaces", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateUnifiedInterface(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d body=%s", w.Code, w.Body.String())
	}
}

// IPSec create is not implemented -> 501, dispatched after basic validation.
func TestUcUvpnIfCreate_IPSec_501(t *testing.T) {
	g, _ := UcUvpnIfGateway(t)
	body := `{"protocol":"ipsec","agent_id":"a-1","interface_name":"ipsec0"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/interfaces", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateUnifiedInterface(w, req)

	if w.Code != http.StatusNotImplemented {
		t.Fatalf("want 501, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUcUvpnIfCreate_UnsupportedProtocol_400(t *testing.T) {
	g, _ := UcUvpnIfGateway(t)
	body := `{"protocol":"carrier-pigeon","agent_id":"a-1","interface_name":"cp0"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/interfaces", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateUnifiedInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

// ucUvpnIfExpectNameFree answers the global interface-name check with "unused".
func ucUvpnIfExpectNameFree(mock sqlmock.Sqlmock) {
	mock.ExpectQuery(`SELECT 'wireguard', id, agent_id, interface_name FROM wireguard_interfaces`).
		WillReturnRows(sqlmock.NewRows([]string{"protocol", "id", "agent_id", "interface_name"}))
}

// WireGuard create runs the POST /api/v1/interfaces flow: its validation, not
// a bare agent command, answers a request without an address.
func TestUcUvpnIfCreate_WireGuard_UsesInterfaceCreateFlow(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	ucUvpnIfExpectNameFree(mock)
	body := `{"protocol":"wireguard","agent_id":"a-1","interface_name":"wg0","protocol_config":{"private_key":"pk"}}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/interfaces", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateUnifiedInterface(w, req)

	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "at least one address is required") {
		t.Fatalf("want 400 from the interface create flow, got %d body=%s", w.Code, w.Body.String())
	}
}

// OpenVPN dispatch with no connected agent -> 409 site_offline.
func TestUcUvpnIfCreate_OpenVPNAgentNil_409(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	ucUvpnIfExpectNameFree(mock)
	body := `{"protocol":"openvpn","agent_id":"a-1","interface_name":"tun0","protocol_config":{"ca_id":2,"protocol":"udp","server_network":"10.9.0.0/24"}}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/interfaces", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateUnifiedInterface(w, req)

	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), siteOfflineCode) {
		t.Fatalf("want 409 site_offline, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleUpdateUnifiedInterface
// ===========================================================================

func TestUcUvpnIfUpdate_NotFound_404(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/vpn/interfaces/wireguard/3",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, UcUvpnIfVars("wireguard", "3"))
	w := httptest.NewRecorder()
	g.HandleUpdateUnifiedInterface(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUcUvpnIfUpdate_GetError_500(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/vpn/interfaces/wireguard/3",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, UcUvpnIfVars("wireguard", "3"))
	w := httptest.NewRecorder()
	g.HandleUpdateUnifiedInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUcUvpnIfUpdate_BadJSON_400(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnRows(UcUvpnIfIfaceRow("wireguard", 3))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/vpn/interfaces/wireguard/3",
		bytes.NewBufferString(`{not-json`))
	req = mux.SetURLVars(req, UcUvpnIfVars("wireguard", "3"))
	w := httptest.NewRecorder()
	g.HandleUpdateUnifiedInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

// A valid interface fetched under an unsupported protocol -> 400 in the update
// dispatch switch (which keys on the URL protocol, not the row).
func TestUcUvpnIfUpdate_UnsupportedProtocol_400(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("ipsec", 3).
		WillReturnRows(UcUvpnIfIfaceRow("ipsec", 3))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/vpn/interfaces/ipsec/3",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, UcUvpnIfVars("ipsec", "3"))
	w := httptest.NewRecorder()
	g.HandleUpdateUnifiedInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

// The WireGuard update runs the console's PUT /api/v1/interfaces/{id}: its
// own lookup answers, not a bare agent command.
func TestUcUvpnIfUpdate_WireGuard_UsesConsoleUpdate(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnRows(UcUvpnIfIfaceRow("wireguard", 3))
	mock.ExpectQuery(`SELECT COALESCE\(description, ''\) FROM wireguard_interfaces`).
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"description"}).AddRow("office"))
	mock.ExpectQuery(`FROM wireguard_interfaces`).WillReturnError(sql.ErrNoRows)

	body := `{"listen_port":51821,"autostart":true,"protocol_config":{"address":"10.0.0.2/24"}}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/vpn/interfaces/wireguard/3",
		bytes.NewBufferString(body))
	req = mux.SetURLVars(req, UcUvpnIfVars("wireguard", "3"))
	w := httptest.NewRecorder()
	g.HandleUpdateUnifiedInterface(w, req)

	if w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), "Interface not found") {
		t.Fatalf("want the console update's 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// The OpenVPN update runs the console's PUT /api/v1/openvpn/interfaces/{id}:
// the site used to get only the sent fields and wrote a config without the rest.
func TestUcUvpnIfUpdate_OpenVPN_UsesConsoleUpdate(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("openvpn", 3).
		WillReturnRows(UcUvpnIfIfaceRow("openvpn", 3))
	mock.ExpectQuery(`FROM openvpn_interfaces`).WillReturnError(sql.ErrNoRows)

	body := `{"listen_port":1195,"autostart":false}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/vpn/interfaces/openvpn/3",
		bytes.NewBufferString(body))
	req = mux.SetURLVars(req, UcUvpnIfVars("openvpn", "3"))
	w := httptest.NewRecorder()
	g.HandleUpdateUnifiedInterface(w, req)

	if w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), "Interface not found") {
		t.Fatalf("want the console update's 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleDeleteUnifiedInterface
// ===========================================================================

func TestUcUvpnIfDelete_NotFound_404(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/vpn/interfaces/wireguard/3", nil)
	req = mux.SetURLVars(req, UcUvpnIfVars("wireguard", "3"))
	w := httptest.NewRecorder()
	g.HandleDeleteUnifiedInterface(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUcUvpnIfDelete_GetError_500(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/vpn/interfaces/wireguard/3", nil)
	req = mux.SetURLVars(req, UcUvpnIfVars("wireguard", "3"))
	w := httptest.NewRecorder()
	g.HandleDeleteUnifiedInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// Unsupported protocol reaches the first (agent-dispatch) switch default -> 400.
func TestUcUvpnIfDelete_UnsupportedProtocol_400(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("carrier-pigeon", 3).
		WillReturnRows(UcUvpnIfIfaceRow("carrier-pigeon", 3))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/vpn/interfaces/carrier-pigeon/3?force=true", nil)
	req = mux.SetURLVars(req, UcUvpnIfVars("carrier-pigeon", "3"))
	w := httptest.NewRecorder()
	g.HandleDeleteUnifiedInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

// Full WireGuard delete of an offline site with ?force=true: agent dispatch
// fails (logged), then peers + interface are deleted from the DB -> 200.
func TestUcUvpnIfDelete_WireGuardSuccess_200(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnRows(UcUvpnIfIfaceRow("wireguard", 3))
	mock.ExpectQuery(`FROM domain_routing_groups`).WillReturnRows(sqlmock.NewRows([]string{"group_name"}))
	mock.ExpectExec(`DELETE FROM wireguard_peers`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`DELETE FROM wireguard_interfaces`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/vpn/interfaces/wireguard/3?force=true", nil)
	req = mux.SetURLVars(req, UcUvpnIfVars("wireguard", "3"))
	w := httptest.NewRecorder()
	g.HandleDeleteUnifiedInterface(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
}

// DB failure on the interface delete -> 500.
func TestUcUvpnIfDelete_WireGuardDBError_500(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnRows(UcUvpnIfIfaceRow("wireguard", 3))
	mock.ExpectQuery(`FROM domain_routing_groups`).WillReturnRows(sqlmock.NewRows([]string{"group_name"}))
	mock.ExpectExec(`DELETE FROM wireguard_peers`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`DELETE FROM wireguard_interfaces`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/vpn/interfaces/wireguard/3?force=true", nil)
	req = mux.SetURLVars(req, UcUvpnIfVars("wireguard", "3"))
	w := httptest.NewRecorder()
	g.HandleDeleteUnifiedInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleStartUnifiedInterface
// ===========================================================================

func TestUcUvpnIfStart_NotFound_404(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/interfaces/wireguard/3/start", nil)
	req = mux.SetURLVars(req, UcUvpnIfVars("wireguard", "3"))
	w := httptest.NewRecorder()
	g.HandleStartUnifiedInterface(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUcUvpnIfStart_WireGuardAgentNil_409(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnRows(UcUvpnIfIfaceRow("wireguard", 3))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/interfaces/wireguard/3/start", nil)
	req = mux.SetURLVars(req, UcUvpnIfVars("wireguard", "3"))
	w := httptest.NewRecorder()
	g.HandleStartUnifiedInterface(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUcUvpnIfStart_UnsupportedProtocol_400(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("carrier-pigeon", 3).
		WillReturnRows(UcUvpnIfIfaceRow("carrier-pigeon", 3))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/interfaces/carrier-pigeon/3/start", nil)
	req = mux.SetURLVars(req, UcUvpnIfVars("carrier-pigeon", "3"))
	w := httptest.NewRecorder()
	g.HandleStartUnifiedInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleStopUnifiedInterface
// ===========================================================================

func TestUcUvpnIfStop_NotFound_404(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/interfaces/wireguard/3/stop", nil)
	req = mux.SetURLVars(req, UcUvpnIfVars("wireguard", "3"))
	w := httptest.NewRecorder()
	g.HandleStopUnifiedInterface(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUcUvpnIfStop_WireGuardAgentNil_409(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnRows(UcUvpnIfIfaceRow("wireguard", 3))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/interfaces/wireguard/3/stop", nil)
	req = mux.SetURLVars(req, UcUvpnIfVars("wireguard", "3"))
	w := httptest.NewRecorder()
	g.HandleStopUnifiedInterface(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUcUvpnIfStop_IPSecAgentNil_409(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("ipsec", 3).
		WillReturnRows(UcUvpnIfIfaceRow("ipsec", 3))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/interfaces/ipsec/3/stop", nil)
	req = mux.SetURLVars(req, UcUvpnIfVars("ipsec", "3"))
	w := httptest.NewRecorder()
	g.HandleStopUnifiedInterface(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUcUvpnIfStop_UnsupportedProtocol_400(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("carrier-pigeon", 3).
		WillReturnRows(UcUvpnIfIfaceRow("carrier-pigeon", 3))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/interfaces/carrier-pigeon/3/stop", nil)
	req = mux.SetURLVars(req, UcUvpnIfVars("carrier-pigeon", "3"))
	w := httptest.NewRecorder()
	g.HandleStopUnifiedInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleRestartUnifiedInterface
// ===========================================================================

func TestUcUvpnIfRestart_NotFound_404(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/interfaces/wireguard/3/restart", nil)
	req = mux.SetURLVars(req, UcUvpnIfVars("wireguard", "3"))
	w := httptest.NewRecorder()
	g.HandleRestartUnifiedInterface(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUcUvpnIfRestart_WireGuardAgentNil_409(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnRows(UcUvpnIfIfaceRow("wireguard", 3))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/interfaces/wireguard/3/restart", nil)
	req = mux.SetURLVars(req, UcUvpnIfVars("wireguard", "3"))
	w := httptest.NewRecorder()
	g.HandleRestartUnifiedInterface(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUcUvpnIfRestart_UnsupportedProtocol_400(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("carrier-pigeon", 3).
		WillReturnRows(UcUvpnIfIfaceRow("carrier-pigeon", 3))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/interfaces/carrier-pigeon/3/restart", nil)
	req = mux.SetURLVars(req, UcUvpnIfVars("carrier-pigeon", "3"))
	w := httptest.NewRecorder()
	g.HandleRestartUnifiedInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleGetUnifiedInterfaceStatus
// ===========================================================================

func TestUcUvpnIfStatus_NotFound_404(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/interfaces/wireguard/3/status", nil)
	req = mux.SetURLVars(req, UcUvpnIfVars("wireguard", "3"))
	w := httptest.NewRecorder()
	g.HandleGetUnifiedInterfaceStatus(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUcUvpnIfStatus_Success_200(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnRows(UcUvpnIfIfaceRow("wireguard", 3))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/interfaces/wireguard/3/status", nil)
	req = mux.SetURLVars(req, UcUvpnIfVars("wireguard", "3"))
	w := httptest.NewRecorder()
	g.HandleGetUnifiedInterfaceStatus(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["status"] != "active" {
		t.Errorf("unexpected status payload: %+v", body)
	}
}

// ===========================================================================
// HandleSetUnifiedInterfaceAutostart
// ===========================================================================

func TestUcUvpnIfAutostart_NotFound_404(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/vpn/interfaces/wireguard/3/autostart",
		bytes.NewBufferString(`{"autostart":true}`))
	req = mux.SetURLVars(req, UcUvpnIfVars("wireguard", "3"))
	w := httptest.NewRecorder()
	g.HandleSetUnifiedInterfaceAutostart(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUcUvpnIfAutostart_BadJSON_400(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnRows(UcUvpnIfIfaceRow("wireguard", 3))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/vpn/interfaces/wireguard/3/autostart",
		bytes.NewBufferString(`{not-json`))
	req = mux.SetURLVars(req, UcUvpnIfVars("wireguard", "3"))
	w := httptest.NewRecorder()
	g.HandleSetUnifiedInterfaceAutostart(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUcUvpnIfAutostart_UnsupportedProtocol_400(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("carrier-pigeon", 3).
		WillReturnRows(UcUvpnIfIfaceRow("carrier-pigeon", 3))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/vpn/interfaces/carrier-pigeon/3/autostart",
		bytes.NewBufferString(`{"autostart":true}`))
	req = mux.SetURLVars(req, UcUvpnIfVars("carrier-pigeon", "3"))
	w := httptest.NewRecorder()
	g.HandleSetUnifiedInterfaceAutostart(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

// WireGuard autostart with no connected agent -> 500 (before the DB persist).
func TestUcUvpnIfAutostart_WireGuardAgentNil_409(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnRows(UcUvpnIfIfaceRow("wireguard", 3))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/vpn/interfaces/wireguard/3/autostart",
		bytes.NewBufferString(`{"autostart":true}`))
	req = mux.SetURLVars(req, UcUvpnIfVars("wireguard", "3"))
	w := httptest.NewRecorder()
	g.HandleSetUnifiedInterfaceAutostart(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// sendUnifiedVPNCommand helper
// ===========================================================================

// With no connected agent the helper returns a descriptive error rather than
// panicking.
func TestUcUvpnIfSendCommand_AgentNil_Error(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}}
	err := g.sendUnifiedVPNCommand("missing-agent", "noop", map[string]interface{}{})
	if err == nil {
		t.Fatalf("want error for disconnected agent, got nil")
	}
}
