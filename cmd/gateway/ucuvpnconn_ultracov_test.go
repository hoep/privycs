package main

// Additional coverage for unified_vpn_connection_handlers.go.
//
// This file complements unified_vpn_connection_handlers_coverage_test.go by
// exercising branches that file leaves untouched: the WireGuard config-download
// success path, the twin-clone read-only 409 guard, the DB-only user_id
// assignment/clear path, the "send to agent" 500 error paths (agent not
// connected — synchronous, no goroutine spawned), the OpenVPN disconnect
// branches, and several unsupported-protocol dispatch defaults.
//
// Every top-level identifier is prefixed UcUvpnConn so this file can never
// collide with other test files when merged. All handlers are driven via
// httptest + sqlmock; no real DB or agent WebSocket is touched.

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

// UcUvpnConnGateway builds a Gateway whose dbManager, connectionPool and
// unifiedVPNRepo all resolve to the same mocked *sql.DB.
func UcUvpnConnGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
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

// UcUvpnConnConnCols mirrors the 26-column SELECT used by GetConnection /
// ListConnections / GetInterfaceConnections.
var UcUvpnConnConnCols = []string{
	"protocol", "id", "interface_id", "interface_name", "agent_id",
	"connection_name", "identifier", "certificate_cn", "endpoint",
	"assigned_networks", "peer_networks", "server_networks", "persistent_keepalive", "is_connected",
	"last_handshake_time", "transfer_rx", "transfer_tx",
	"routing_provider_peer_id", "routing_policy", "created_at", "updated_at",
	"peer_type", "client_type", "interface_role", "user_id",
	"obfuscation_enabled",
}

// UcUvpnConnConnRow returns one connection row with the caller controlling the
// fields that drive branch selection in the handlers.
func UcUvpnConnConnRow(protocol string, id int, name, peerType string, isConnected bool, assignedNetworks interface{}) *sqlmock.Rows {
	now := time.Now().Truncate(time.Second)
	return sqlmock.NewRows(UcUvpnConnConnCols).AddRow(
		protocol, id, 7, "tun0", "agent-1",
		name, "peer-pubkey", "cn-1", nil,
		assignedNetworks, nil, nil, int64(25), isConnected,
		nil, int64(0), int64(0),
		nil, nil, now, now,
		peerType, "standard", "server", nil,
		false,
	)
}

// UcUvpnConnIfaceCols mirrors the 23-column SELECT used by GetInterface.
var UcUvpnConnIfaceCols = []string{
	"protocol", "id", "agent_id", "interface_name", "interface_type",
	"interface_role", "interface_mode", "listen_port", "network_address",
	"server_network", "dns_servers", "mtu", "has_private_key", "public_key",
	"status", "overlay_provider_interface_id", "overlay_routing_policy",
	"autostart", "connection_count", "connected_count", "created_at", "updated_at",
	"obfuscation_enabled",
}

func UcUvpnConnIfaceRow(protocol string, id int) *sqlmock.Rows {
	now := time.Now().Truncate(time.Second)
	return sqlmock.NewRows(UcUvpnConnIfaceCols).AddRow(
		protocol, id, "agent-1", "tun0", "tun",
		"server", "server", 51820, nil,
		nil, "10.0.0.1", nil, true, "server-pubkey",
		"active", nil, nil,
		true, 0, 0, now, now,
		false,
	)
}

// ===========================================================================
// HandleGetInterfaceConnections -- success path (both queries succeed)
// ===========================================================================

func TestUcUvpnConnGetInterfaceConnections_Success_200(t *testing.T) {
	g, mock := UcUvpnConnGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnRows(UcUvpnConnIfaceRow("wireguard", 3))
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("wireguard", 3).
		WillReturnRows(UcUvpnConnConnRow("wireguard", 1, "peer-a", "client", true, nil))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/interfaces/wireguard/3/connections", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleGetInterfaceConnections(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var body struct {
		Total       int `json:"total"`
		Connections []struct {
			ConnectionName string `json:"connection_name"`
		} `json:"connections"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Total != 1 || len(body.Connections) != 1 {
		t.Fatalf("unexpected body: %+v", body)
	}
}

// GetInterfaceConnections error (interface exists, connection query fails) -> 500.
func TestUcUvpnConnGetInterfaceConnections_ConnQueryError_500(t *testing.T) {
	g, mock := UcUvpnConnGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("openvpn", 3).
		WillReturnRows(UcUvpnConnIfaceRow("openvpn", 3))
	mock.ExpectQuery(`FROM unified_vpn_connections`).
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
// HandleListUnifiedConnections -- param parsing with invalid numeric values
// (they are silently ignored, keeping the defaults) still yields 200.
// ===========================================================================

func TestUcUvpnConnList_InvalidNumericParams_200(t *testing.T) {
	g, mock := UcUvpnConnGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM`).WillReturnRows(
		sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`FROM unified_vpn_connections`).WillReturnRows(
		sqlmock.NewRows(UcUvpnConnConnCols))

	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/vpn/connections?interface_id=notint&agent_id=agent-1&page=abc&page_size=xyz&is_connected=false", nil)
	w := httptest.NewRecorder()
	g.HandleListUnifiedConnections(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleDownloadUnifiedConnectionConfig -- WireGuard success + unsupported
// ===========================================================================

// WireGuard config download for a router peer skips the excluded-networks
// query (computeWGAllowedIPsWithExclusions returns the base unchanged for
// peerType=="router") and returns a 200 .conf file.
func TestUcUvpnConnDownloadWireGuard_Router_200(t *testing.T) {
	g, mock := UcUvpnConnGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("wireguard", 3).
		WillReturnRows(UcUvpnConnConnRow("wireguard", 3, "wg-dl", "router", false, "10.9.0.5/32"))
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 7).
		WillReturnRows(UcUvpnConnIfaceRow("wireguard", 7))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/connections/wireguard/3/config", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleDownloadUnifiedConnectionConfig(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !bytes.Contains(w.Body.Bytes(), []byte("[Interface]")) ||
		!bytes.Contains(w.Body.Bytes(), []byte("[Peer]")) {
		t.Fatalf("conf missing sections: %s", body)
	}
	// /32 host address must appear as an Address line, keepalive as configured.
	if !bytes.Contains(w.Body.Bytes(), []byte("Address = 10.9.0.5/32")) {
		t.Errorf("missing Address line: %s", body)
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("PersistentKeepalive = 25")) {
		t.Errorf("missing keepalive line: %s", body)
	}
	if cd := w.Header().Get("Content-Disposition"); cd == "" {
		t.Errorf("missing Content-Disposition header")
	}
}

// WireGuard download when the interface has vanished -> 404.
func TestUcUvpnConnDownloadWireGuard_InterfaceGone_404(t *testing.T) {
	g, mock := UcUvpnConnGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("wireguard", 3).
		WillReturnRows(UcUvpnConnConnRow("wireguard", 3, "wg-dl", "router", false, nil))
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 7).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/connections/wireguard/3/config", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleDownloadUnifiedConnectionConfig(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// Downloading an IPSec connection config hits the unsupported-protocol default.
func TestUcUvpnConnDownload_UnsupportedProtocol_400(t *testing.T) {
	g, mock := UcUvpnConnGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("ipsec", 3).
		WillReturnRows(UcUvpnConnConnRow("ipsec", 3, "conn-a", "client", false, nil))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/connections/ipsec/3/config", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "ipsec", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleDownloadUnifiedConnectionConfig(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleDeleteUnifiedConnection -- twin-clone read-only guard (409)
// ===========================================================================

func TestUcUvpnConnDelete_TwinClone_409(t *testing.T) {
	g, mock := UcUvpnConnGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("wireguard", 3).
		WillReturnRows(UcUvpnConnConnRow("wireguard", 3, "peer-a", "client", false, nil))
	// isManagedTwinClone returns a row -> the connection's interface is a
	// managed clone -> handler writes 409 and stops.
	mock.ExpectQuery(`FROM interface_twins WHERE protocol = \$1 AND clone_interface_id = \$2`).
		WithArgs("wireguard", 7).
		WillReturnRows(sqlmock.NewRows([]string{"?column?"}).AddRow(1))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/vpn/connections/wireguard/3", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleDeleteUnifiedConnection(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleUpdateUnifiedConnection -- DB-only user_id assign / clear (202)
// ===========================================================================

func TestUcUvpnConnUpdate_UserIDAssign_202(t *testing.T) {
	g, mock := UcUvpnConnGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("wireguard", 3).
		WillReturnRows(UcUvpnConnConnRow("wireguard", 3, "peer-a", "client", false, nil))
	// The new owner must exist.
	mock.ExpectQuery(`SELECT EXISTS \(SELECT 1 FROM users WHERE id = \$1\)`).WithArgs("user-42").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectQuery(`UPDATE wireguard_peers SET user_id = \$1 WHERE id = \$2 RETURNING id`).
		WithArgs("user-42", 3).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(3))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/vpn/connections/wireguard/3",
		bytes.NewBufferString(`{"user_id":"user-42"}`))
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleUpdateUnifiedConnection(w, req)

	if w.Code != http.StatusAccepted {
		t.Fatalf("want 202, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUcUvpnConnUpdate_UserIDClear_202(t *testing.T) {
	g, mock := UcUvpnConnGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("openvpn", 3).
		WillReturnRows(UcUvpnConnConnRow("openvpn", 3, "client-a", "client", false, nil))
	mock.ExpectQuery(`UPDATE openvpn_clients SET user_id = NULL WHERE id = \$1 RETURNING id`).
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(3))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/vpn/connections/openvpn/3",
		bytes.NewBufferString(`{"user_id":""}`))
	req = mux.SetURLVars(req, map[string]string{"protocol": "openvpn", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleUpdateUnifiedConnection(w, req)

	if w.Code != http.StatusAccepted {
		t.Fatalf("want 202, got %d body=%s", w.Code, w.Body.String())
	}
}

// An unknown owner is refused before anything is written.
func TestUcUvpnConnUpdate_UnknownUser_400(t *testing.T) {
	g, mock := UcUvpnConnGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("wireguard", 3).
		WillReturnRows(UcUvpnConnConnRow("wireguard", 3, "peer-a", "client", false, nil))
	mock.ExpectQuery(`SELECT EXISTS`).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/vpn/connections/wireguard/3",
		bytes.NewBufferString(`{"user_id":"nobody"}`))
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleUpdateUnifiedConnection(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

// Assigning a device to the system account is refused (it owns
// infrastructure peers, whose access rules depend on it).
func TestUcUvpnConnUpdate_SystemOwner_409(t *testing.T) {
	g, mock := UcUvpnConnGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("wireguard", 3).
		WillReturnRows(UcUvpnConnConnRow("wireguard", 3, "peer-a", "client", false, nil))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/vpn/connections/wireguard/3",
		bytes.NewBufferString(`{"user_id":"system"}`))
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleUpdateUnifiedConnection(w, req)
	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d body=%s", w.Code, w.Body.String())
	}
}

// user_id update DB failure -> 500.
func TestUcUvpnConnUpdate_UserIDDBError_500(t *testing.T) {
	g, mock := UcUvpnConnGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("wireguard", 3).
		WillReturnRows(UcUvpnConnConnRow("wireguard", 3, "peer-a", "client", false, nil))
	// The new owner must exist.
	mock.ExpectQuery(`SELECT EXISTS \(SELECT 1 FROM users WHERE id = \$1\)`).WithArgs("user-42").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectQuery(`UPDATE wireguard_peers SET user_id = \$1 WHERE id = \$2 RETURNING id`).
		WithArgs("user-42", 3).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/vpn/connections/wireguard/3",
		bytes.NewBufferString(`{"user_id":"user-42"}`))
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleUpdateUnifiedConnection(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleCreateUnifiedConnection -- protocol handlers reach the agent and 500
// because no agent is connected (synchronous, no goroutine spawned).
// ===========================================================================

func TestUcUvpnConnCreate_WireGuardAgentUnavailable_409(t *testing.T) {
	g, mock := UcUvpnConnGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnRows(UcUvpnConnIfaceRow("wireguard", 3))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/interfaces/wireguard/3/connections",
		bytes.NewBufferString(`{"connection_name":"peer-a","public_key":"abc123"}`))
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleCreateUnifiedConnection(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUcUvpnConnCreate_OpenVPNAgentUnavailable_409(t *testing.T) {
	g, mock := UcUvpnConnGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("openvpn", 3).
		WillReturnRows(UcUvpnConnIfaceRow("openvpn", 3))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/interfaces/openvpn/3/connections",
		bytes.NewBufferString(`{"connection_name":"client-a","generate_certificate":true}`))
	req = mux.SetURLVars(req, map[string]string{"protocol": "openvpn", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleCreateUnifiedConnection(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUcUvpnConnCreate_UnsupportedProtocol_400(t *testing.T) {
	g, mock := UcUvpnConnGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("carrier", 3).
		WillReturnRows(UcUvpnConnIfaceRow("carrier", 3))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/interfaces/carrier/3/connections",
		bytes.NewBufferString(`{"connection_name":"c"}`))
	req = mux.SetURLVars(req, map[string]string{"protocol": "carrier", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleCreateUnifiedConnection(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleDisconnectUnifiedConnection -- OpenVPN branches
// ===========================================================================

// OpenVPN client that is not connected -> 400 before any agent contact.
func TestUcUvpnConnDisconnect_OpenVPNNotConnected_400(t *testing.T) {
	g, mock := UcUvpnConnGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("openvpn", 3).
		WillReturnRows(UcUvpnConnConnRow("openvpn", 3, "client-a", "client", false, nil))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/connections/openvpn/3/disconnect", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "openvpn", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleDisconnectUnifiedConnection(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

// Connected OpenVPN client, agent not connected -> 500 (reaches agent dispatch).
func TestUcUvpnConnDisconnect_OpenVPNAgentUnavailable_409(t *testing.T) {
	g, mock := UcUvpnConnGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("openvpn", 3).
		WillReturnRows(UcUvpnConnConnRow("openvpn", 3, "client-a", "client", true, nil))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/connections/openvpn/3/disconnect", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "openvpn", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleDisconnectUnifiedConnection(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d body=%s", w.Code, w.Body.String())
	}
}

// IPSec disconnect hits the unsupported-protocol default -> 400.
func TestUcUvpnConnDisconnect_UnsupportedProtocol_400(t *testing.T) {
	g, mock := UcUvpnConnGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WithArgs("ipsec", 3).
		WillReturnRows(UcUvpnConnConnRow("ipsec", 3, "conn-a", "client", true, nil))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/connections/ipsec/3/disconnect", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "ipsec", "id": "3"})
	w := httptest.NewRecorder()
	g.HandleDisconnectUnifiedConnection(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleBulkDeleteUnifiedConnections -- batch cap
// ===========================================================================

func TestUcUvpnConnBulkDelete_TooMany_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}

	// Build a request body with 501 connection refs.
	var buf bytes.Buffer
	buf.WriteString(`{"connection_ids":[`)
	for i := 0; i < 501; i++ {
		if i > 0 {
			buf.WriteByte(',')
		}
		buf.WriteString(`{"protocol":"wireguard","id":`)
		buf.WriteString(itoaUcUvpnConn(i + 1))
		buf.WriteByte('}')
	}
	buf.WriteString(`]}`)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/connections/bulk-delete", &buf)
	w := httptest.NewRecorder()
	g.HandleBulkDeleteUnifiedConnections(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

// itoaUcUvpnConn is a tiny local int->string helper so the bulk-delete body
// builder above does not need to import strconv (kept prefix-local).
func itoaUcUvpnConn(n int) string {
	if n == 0 {
		return "0"
	}
	var b [12]byte
	pos := len(b)
	for n > 0 {
		pos--
		b[pos] = byte('0' + n%10)
		n /= 10
	}
	return string(b[pos:])
}
