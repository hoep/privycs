package main

// Coverage tests for previously-untested unified VPN connection HTTP handlers
// in unified_vpn_connection_handlers.go.
//
// All tests drive the handlers via httptest + sqlmock; no real database or
// agent WebSocket is touched. The Gateway is built so that both dbManager and
// the unifiedVPNRepo resolve to the same mocked *sql.DB, letting the repository
// queries be satisfied (or made to error) deterministically.
//
// Async handlers (create / delete) are exercised only on their early-return
// validation/error branches that fire BEFORE any goroutine is spawned, keeping
// the suite race-clean under `go test -race`.
//
// Helper names are prefixed uvcCov to avoid colliding with existing helpers
// (newHandlerCovGateway, covWithClaims, newSQLMockDBManager).

import (
	"bytes"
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

// uvcCovGateway builds a Gateway whose dbManager, connectionPool and
// unifiedVPNRepo all resolve to the same mocked *sql.DB.
func uvcCovGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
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

// uvcConnectionCols mirrors the 26-column SELECT used by GetConnection /
// ListConnections / GetInterfaceConnections.
var uvcConnectionCols = []string{
	"protocol", "id", "interface_id", "interface_name", "agent_id",
	"connection_name", "identifier", "certificate_cn", "endpoint",
	"assigned_networks", "peer_networks", "server_networks", "persistent_keepalive", "is_connected",
	"last_handshake_time", "transfer_rx", "transfer_tx",
	"routing_provider_peer_id", "routing_policy", "created_at", "updated_at",
	"peer_type", "client_type", "interface_role", "user_id",
	"obfuscation_enabled",
}

// uvcConnRow returns a single connection row for the given protocol/id/name.
func uvcConnRow(protocol string, id int, name string) *sqlmock.Rows {
	now := time.Now().Truncate(time.Second)
	return sqlmock.NewRows(uvcConnectionCols).AddRow(
		protocol, id, 7, "tun0", "agent-1",
		name, nil, "cn-1", nil,
		nil, nil, nil, nil, true,
		nil, int64(0), int64(0),
		nil, nil, now, now,
		"client", "standard", "server", nil,
		false,
	)
}

// uvcInterfaceCols mirrors the 23-column SELECT used by GetInterface.
var uvcInterfaceCols = []string{
	"protocol", "id", "agent_id", "interface_name", "interface_type",
	"interface_role", "interface_mode", "listen_port", "network_address",
	"server_network", "dns_servers", "mtu", "has_private_key", "public_key",
	"status", "overlay_provider_interface_id", "overlay_routing_policy",
	"autostart", "connection_count", "connected_count", "created_at", "updated_at",
	"obfuscation_enabled",
}

func uvcIfaceRow(protocol string, id int) *sqlmock.Rows {
	now := time.Now().Truncate(time.Second)
	return sqlmock.NewRows(uvcInterfaceCols).AddRow(
		protocol, id, "agent-1", "tun0", "tun",
		"server", "server", 1194, nil,
		nil, nil, nil, true, "pubkey",
		"active", nil, nil,
		true, 0, 0, now, now,
		false,
	)
}

// ===========================================================================
// HandleListUnifiedConnections
// ===========================================================================

func TestUVCList_RoundTrip_200(t *testing.T) {
	g, mock := uvcCovGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM`).WillReturnRows(
		sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`FROM unified_vpn_connections`).WillReturnRows(
		uvcConnRow("openvpn", 1, "client-a"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/connections?page=2&page_size=5&protocol=openvpn&is_connected=true&search=client", nil)
	w := httptest.NewRecorder()
	g.HandleListUnifiedConnections(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var body UnifiedConnectionListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Total != 1 || len(body.Connections) != 1 {
		t.Errorf("unexpected list: total=%d len=%d", body.Total, len(body.Connections))
	}
}

func TestUVCList_DBError_500(t *testing.T) {
	g, mock := uvcCovGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM`).WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/connections", nil)
	w := httptest.NewRecorder()
	g.HandleListUnifiedConnections(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleGetInterfaceConnections
// ===========================================================================

func TestUVCGetInterfaceConnections_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "abc"})
	w := httptest.NewRecorder()
	g.HandleGetInterfaceConnections(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestUVCGetInterfaceConnections_BadProtocol_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "carrier-pigeon", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleGetInterfaceConnections(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestUVCGetInterfaceConnections_NotFound_404(t *testing.T) {
	g, mock := uvcCovGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/interfaces/wireguard/3/connections", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleGetInterfaceConnections(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUVCGetInterfaceConnections_DBError_500(t *testing.T) {
	g, mock := uvcCovGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("openvpn", 3).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/interfaces/openvpn/3/connections", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "openvpn", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleGetInterfaceConnections(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleGetUnifiedConnection
// ===========================================================================

func TestUVCGetConnection_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "openvpn", "id": "xyz"})
	w := httptest.NewRecorder()
	g.HandleGetUnifiedConnection(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestUVCGetConnection_BadProtocol_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "nope", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleGetUnifiedConnection(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestUVCGetConnection_NotFound_404(t *testing.T) {
	g, mock := uvcCovGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("openvpn", 3).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/connections/openvpn/3", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "openvpn", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleGetUnifiedConnection(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUVCGetConnection_RoundTrip_200(t *testing.T) {
	g, mock := uvcCovGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("openvpn", 3).
		WillReturnRows(uvcConnRow("openvpn", 3, "client-z"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/connections/openvpn/3", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "openvpn", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleGetUnifiedConnection(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var conn UnifiedVPNConnection
	if err := json.Unmarshal(w.Body.Bytes(), &conn); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if conn.ConnectionName != "client-z" {
		t.Errorf("want client-z, got %q", conn.ConnectionName)
	}
}

// ===========================================================================
// HandleCreateUnifiedConnection -- early branches (no goroutine, no agent)
// ===========================================================================

func TestUVCCreate_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "bad"})
	w := httptest.NewRecorder()
	g.HandleCreateUnifiedConnection(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestUVCCreate_InterfaceNotFound_404(t *testing.T) {
	g, mock := uvcCovGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/interfaces/wireguard/3/connections",
		bytes.NewBufferString(`{"connection_name":"peer-a"}`))
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleCreateUnifiedConnection(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUVCCreate_BadJSON_400(t *testing.T) {
	g, mock := uvcCovGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnRows(uvcIfaceRow("wireguard", 3))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/interfaces/wireguard/3/connections",
		bytes.NewBufferString(`{not-json`))
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleCreateUnifiedConnection(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUVCCreate_MissingName_400(t *testing.T) {
	g, mock := uvcCovGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnRows(uvcIfaceRow("wireguard", 3))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/interfaces/wireguard/3/connections",
		bytes.NewBufferString(`{"connection_name":""}`))
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleCreateUnifiedConnection(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

// IPSec dispatch returns 501 Not Implemented before any agent contact.
func TestUVCCreate_IPSec_501(t *testing.T) {
	g, mock := uvcCovGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("ipsec", 3).
		WillReturnRows(uvcIfaceRow("ipsec", 3))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/interfaces/ipsec/3/connections",
		bytes.NewBufferString(`{"connection_name":"conn-a"}`))
	req = mux.SetURLVars(req, map[string]string{"protocol": "ipsec", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleCreateUnifiedConnection(w, req)

	if w.Code != http.StatusNotImplemented {
		t.Fatalf("want 501, got %d body=%s", w.Code, w.Body.String())
	}
}

// createWireGuardConnectionUnified rejects a missing public_key (400) before
// dispatching to the agent.
func TestUVCCreate_WireGuardMissingPubKey_400(t *testing.T) {
	g, mock := uvcCovGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnRows(uvcIfaceRow("wireguard", 3))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/interfaces/wireguard/3/connections",
		bytes.NewBufferString(`{"connection_name":"peer-a"}`))
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleCreateUnifiedConnection(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleUpdateUnifiedConnection -- early branches
// ===========================================================================

func TestUVCUpdate_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "bad"})
	w := httptest.NewRecorder()
	g.HandleUpdateUnifiedConnection(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestUVCUpdate_NotFound_404(t *testing.T) {
	g, mock := uvcCovGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("wireguard", 3).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/vpn/connections/wireguard/3",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleUpdateUnifiedConnection(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUVCUpdate_BadJSON_400(t *testing.T) {
	g, mock := uvcCovGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("wireguard", 3).
		WillReturnRows(uvcConnRow("wireguard", 3, "peer-a"))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/vpn/connections/wireguard/3",
		bytes.NewBufferString(`{not-json`))
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleUpdateUnifiedConnection(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

// Empty update body (no user_id, no protocol fields) skips both the DB write
// and the agent dispatch, returning 202 Accepted.
func TestUVCUpdate_NoFields_202(t *testing.T) {
	g, mock := uvcCovGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("ipsec", 3).
		WillReturnRows(uvcConnRow("ipsec", 3, "conn-a"))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/vpn/connections/ipsec/3",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"protocol": "ipsec", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleUpdateUnifiedConnection(w, req)

	if w.Code != http.StatusAccepted {
		t.Fatalf("want 202, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleDeleteUnifiedConnection -- early branches (before twin guard)
// ===========================================================================

func TestUVCDelete_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "bad"})
	w := httptest.NewRecorder()
	g.HandleDeleteUnifiedConnection(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestUVCDelete_NotFound_404(t *testing.T) {
	g, mock := uvcCovGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("wireguard", 3).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/vpn/connections/wireguard/3", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleDeleteUnifiedConnection(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUVCDelete_GetError_500(t *testing.T) {
	g, mock := uvcCovGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("wireguard", 3).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/vpn/connections/wireguard/3", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleDeleteUnifiedConnection(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleBulkDeleteUnifiedConnections -- validation branches (no agent)
// ===========================================================================

func TestUVCBulkDelete_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/connections/bulk-delete",
		bytes.NewBufferString(`{not-json`))
	w := httptest.NewRecorder()
	g.HandleBulkDeleteUnifiedConnections(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestUVCBulkDelete_Empty_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/connections/bulk-delete",
		bytes.NewBufferString(`{"connection_ids":[]}`))
	w := httptest.NewRecorder()
	g.HandleBulkDeleteUnifiedConnections(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// A connection that cannot be fetched is recorded as a per-row "not found"
// failure; the batch still returns 200 with success=0.
func TestUVCBulkDelete_NotFoundRow_200(t *testing.T) {
	g, mock := uvcCovGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("wireguard", 99).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/connections/bulk-delete",
		bytes.NewBufferString(`{"connection_ids":[{"protocol":"wireguard","id":99}]}`))
	w := httptest.NewRecorder()
	g.HandleBulkDeleteUnifiedConnections(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var body struct {
		Total   int `json:"total"`
		Success int `json:"success"`
		Failed  int `json:"failed"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Total != 1 || body.Success != 0 || body.Failed != 1 {
		t.Errorf("unexpected counts: %+v", body)
	}
}

// ===========================================================================
// HandleDisconnectUnifiedConnection
// ===========================================================================

func TestUVCDisconnect_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "openvpn", "id": "bad"})
	w := httptest.NewRecorder()
	g.HandleDisconnectUnifiedConnection(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestUVCDisconnect_NotFound_404(t *testing.T) {
	g, mock := uvcCovGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("openvpn", 3).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/connections/openvpn/3/disconnect", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "openvpn", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleDisconnectUnifiedConnection(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// WireGuard peers cannot be force-disconnected -> 400 before any agent call.
func TestUVCDisconnect_WireGuard_400(t *testing.T) {
	g, mock := uvcCovGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("wireguard", 3).
		WillReturnRows(uvcConnRow("wireguard", 3, "peer-a"))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/connections/wireguard/3/disconnect", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleDisconnectUnifiedConnection(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleDownloadUnifiedConnectionConfig + downloadOpenVPNClientConfig
// ===========================================================================

func TestUVCDownload_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "openvpn", "id": "bad"})
	w := httptest.NewRecorder()
	g.HandleDownloadUnifiedConnectionConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestUVCDownload_NotFound_404(t *testing.T) {
	g, mock := uvcCovGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("openvpn", 3).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/connections/openvpn/3/config", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "openvpn", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleDownloadUnifiedConnectionConfig(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// OpenVPN config download is fully local (no DB, no agent) -> 200 .ovpn file.
func TestUVCDownload_OpenVPN_200(t *testing.T) {
	g, mock := uvcCovGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("openvpn", 3).
		WillReturnRows(uvcConnRow("openvpn", 3, "client-dl"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/connections/openvpn/3/config", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "openvpn", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleDownloadUnifiedConnectionConfig(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/x-openvpn-profile" {
		t.Errorf("unexpected content-type %q", ct)
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("client-dl")) {
		t.Errorf("ovpn body missing connection name")
	}
}
