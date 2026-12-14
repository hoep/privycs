package main

// Coverage tests for ipsec_overlay_client_routing_api.go and
// openvpn_interfaces_control.go.
//
// The pre-DB validation branches (bad ID, bad JSON, missing required field)
// and the "first DB call errors" 500/unassigned branches for both files are
// already covered by sibling *_test.go files in this package. This file adds
// the SUCCESS (200) round trips that were not reachable via the
// no-expectations sqlmock strategy, by registering the exact ordered
// sqlmock expectations each handler's happy path issues, plus a couple of
// previously-unexercised branches (OpenVPN Reload DB-error, agent-not-found
// 404, and the agent-send-failure branches of GetStatus/SetAutostart).
//
// Gateway.agents holds *AgentConnection values with a nil websocket Conn;
// AgentConnection.SendMessage / SendCommand both handle a nil Conn/channel
// gracefully (return an error, never panic or touch the network), so these
// are safe, hermetic stand-ins for a "connected but silent" agent.

import (
	"bytes"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/testutil"
)

// ---------------------------------------------------------------------------
// shared Gateway builder
// ---------------------------------------------------------------------------

func gwCovNewGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	pool := &ConnectionPoolManager{currentDB: db}
	return &Gateway{
		dbManager:       &DatabaseManager{connectionPool: pool},
		connectionPool:  pool,
		agents:          map[string]*AgentConnection{},
		pendingCommands: map[string]chan *GatewayMessage{},
		// The OpenVPN control handlers dispatch on the TRACKED path, which touches
		// g.commandTracker. Without one they nil-panic. Mirrors ctdGateway
		// (command_tracked_dispatch_test.go): no timeout monitor is started, so the
		// tracker stays inert apart from the persist-then-dispatch this exercises.
		commandTracker: &CommandTracker{
			db:          db,
			commands:    make(map[uuid.UUID]*Command),
			agentIndex:  make(map[string][]uuid.UUID),
			stopMonitor: make(chan struct{}),
		},
	}, mock
}

// ===========================================================================
// IPSec overlay client routing API -- success round trips
// ===========================================================================

func TestGwCovIpsecAssignRouting_Success200(t *testing.T) {
	g, mock := gwCovNewGateway(t)

	mock.ExpectQuery(`SELECT ic.virtual_ip, ic.virtual_ip_ipv6, ii.interface_name`).
		WithArgs(10).
		WillReturnRows(sqlmock.NewRows([]string{
			"virtual_ip", "virtual_ip_ipv6", "interface_name", "agent_id", "interface_role", "push_dns",
		}).AddRow("10.50.0.2/32", "fd00::5/128", "ipsec0", "agent-1", "overlay_clients", "{}"))

	mock.ExpectQuery(`FROM ipsec_overlay_exits`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"exit_name", "network_namespace", "is_active"}).
			AddRow("exit1", "ns-ipsec-1", true))

	mock.ExpectExec(`DELETE FROM peer_routing_rules`).
		WithArgs(10).
		WillReturnResult(sqlmock.NewResult(0, 0))

	mock.ExpectQuery(`INSERT INTO peer_routing_rules`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/connections/10/routing",
		bytes.NewBufferString(`{"exit_id":7}`))
	req = mux.SetURLVars(req, map[string]string{"id": "10"})
	w := httptest.NewRecorder()
	g.HandleAssignIPSecConnectionRouting(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestGwCovIpsecAssignRouting_NonOverlayRole400(t *testing.T) {
	g, mock := gwCovNewGateway(t)

	mock.ExpectQuery(`SELECT ic.virtual_ip, ic.virtual_ip_ipv6, ii.interface_name`).
		WithArgs(11).
		WillReturnRows(sqlmock.NewRows([]string{
			"virtual_ip", "virtual_ip_ipv6", "interface_name", "agent_id", "interface_role", "push_dns",
		}).AddRow("10.50.0.3/32", nil, "ipsec0", "agent-1", "server", "{}"))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/connections/11/routing",
		bytes.NewBufferString(`{"exit_id":7}`))
	req = mux.SetURLVars(req, map[string]string{"id": "11"})
	w := httptest.NewRecorder()
	g.HandleAssignIPSecConnectionRouting(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestGwCovIpsecAssignRouting_NoVirtualIP400(t *testing.T) {
	g, mock := gwCovNewGateway(t)

	mock.ExpectQuery(`SELECT ic.virtual_ip, ic.virtual_ip_ipv6, ii.interface_name`).
		WithArgs(12).
		WillReturnRows(sqlmock.NewRows([]string{
			"virtual_ip", "virtual_ip_ipv6", "interface_name", "agent_id", "interface_role", "push_dns",
		}).AddRow(nil, nil, "ipsec0", "agent-1", "overlay_clients", "{}"))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/connections/12/routing",
		bytes.NewBufferString(`{"exit_id":7}`))
	req = mux.SetURLVars(req, map[string]string{"id": "12"})
	w := httptest.NewRecorder()
	g.HandleAssignIPSecConnectionRouting(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestGwCovIpsecAssignRouting_ExitNotFound404(t *testing.T) {
	g, mock := gwCovNewGateway(t)

	mock.ExpectQuery(`SELECT ic.virtual_ip, ic.virtual_ip_ipv6, ii.interface_name`).
		WithArgs(13).
		WillReturnRows(sqlmock.NewRows([]string{
			"virtual_ip", "virtual_ip_ipv6", "interface_name", "agent_id", "interface_role", "push_dns",
		}).AddRow("10.50.0.4/32", nil, "ipsec0", "agent-1", "overlay_clients", "{}"))

	mock.ExpectQuery(`FROM ipsec_overlay_exits`).
		WithArgs(9).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/connections/13/routing",
		bytes.NewBufferString(`{"exit_id":9}`))
	req = mux.SetURLVars(req, map[string]string{"id": "13"})
	w := httptest.NewRecorder()
	g.HandleAssignIPSecConnectionRouting(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestGwCovIpsecRemoveRouting_Success200(t *testing.T) {
	g, mock := gwCovNewGateway(t)

	mock.ExpectQuery(`SELECT ic.virtual_ip, ic.virtual_ip_ipv6, ii.agent_id`).
		WithArgs(20).
		WillReturnRows(sqlmock.NewRows([]string{"virtual_ip", "virtual_ip_ipv6", "agent_id"}).
			AddRow("10.50.0.9/32", "fd00::9/128", "agent-2"))

	mock.ExpectExec(`DELETE FROM peer_routing_rules`).
		WithArgs(20).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/ipsec/connections/20/routing", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "20"})
	w := httptest.NewRecorder()
	g.HandleRemoveIPSecConnectionRouting(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestGwCovIpsecGetRouting_AssignedTrue200(t *testing.T) {
	g, mock := gwCovNewGateway(t)

	mock.ExpectQuery(`FROM get_client_routing_assignment`).
		WithArgs(30).
		WillReturnRows(sqlmock.NewRows([]string{
			"exit_protocol", "exit_id", "exit_name", "routing_policy", "namespace", "veth_host", "veth_ns",
		}).AddRow("wireguard", 3, "exit1", "manual", "ns-ipsec-1", "veth-h1", "veth-n1"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/connections/30/routing", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "30"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecConnectionRouting(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if got := w.Body.String(); !strings.Contains(got, `"assigned":true`) {
		t.Errorf("expected assigned:true, got: %s", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestGwCovIpsecListBypassNetworks_Success200(t *testing.T) {
	g, mock := gwCovNewGateway(t)

	mock.ExpectQuery(`FROM ipsec_bypass_networks`).
		WithArgs(40, "bypass").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "connection_id", "network", "description", "enabled", "priority", "created_at",
		}).AddRow(1, 40, "192.168.1.0/24", "lan", true, 100, time.Now()))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/connections/40/bypass-networks", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "40"})
	w := httptest.NewRecorder()
	g.HandleListIPSecBypassNetworks(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if got := w.Body.String(); !strings.Contains(got, `"count":1`) {
		t.Errorf("expected count:1, got: %s", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestGwCovIpsecAddBypassNetwork_Success200(t *testing.T) {
	g, mock := gwCovNewGateway(t)

	// The twin-clone guard's underlying interface-resolution query is left
	// unmocked (matches sibling test convention): it errors harmlessly and
	// resolveIPSecConnInterface falls back to 0, so the guard no-ops.
	mock.ExpectQuery(`INSERT INTO ipsec_bypass_networks`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(99))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/connections/50/bypass-networks",
		bytes.NewBufferString(`{"network":"10.20.0.0/24","description":"office"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "50"})
	w := httptest.NewRecorder()
	g.HandleAddIPSecBypassNetwork(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if got := w.Body.String(); !strings.Contains(got, `"network":"10.20.0.0/24"`) {
		t.Errorf("unexpected body: %s", got)
	}
}

func TestGwCovIpsecDeleteBypassNetwork_Success200(t *testing.T) {
	g, mock := gwCovNewGateway(t)

	mock.ExpectExec(`DELETE FROM ipsec_bypass_networks`).
		WithArgs(7, 60).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/ipsec/connections/60/bypass-networks/7", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "60", "networkId": "7"})
	w := httptest.NewRecorder()
	g.HandleDeleteIPSecBypassNetwork(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestGwCovIpsecDeleteBypassNetwork_NoRowsDeleted404(t *testing.T) {
	g, mock := gwCovNewGateway(t)

	mock.ExpectExec(`DELETE FROM ipsec_bypass_networks`).
		WithArgs(8, 61).
		WillReturnResult(sqlmock.NewResult(0, 0))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/ipsec/connections/61/bypass-networks/8", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "61", "networkId": "8"})
	w := httptest.NewRecorder()
	g.HandleDeleteIPSecBypassNetwork(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// OpenVPN interface control -- full-row success + previously-unreached
// error branches
// ===========================================================================

// gwCovOpenVPNInterfaceRows builds a single-row *sqlmock.Rows matching the
// 66-column openvpnInterfaceSelectQuery scan order in
// openvpn_interfaces_repository.go's scanInterface, so GetByID succeeds and
// the handlers can reach past prepareOpenVPNControlContext.
func gwCovOpenVPNInterfaceRows(agentID string) *sqlmock.Rows {
	cols := []string{
		"id", "agent_id", "interface_name", "interface_type", "interface_role", "interface_mode",
		"listen_address", "listen_port", "protocol", "device_type", "topology",
		"server_network", "server_network_ipv6", "push_routes", "push_dns", "push_options",
		"ca_id", "server_cert", "server_key_encrypted", "dh_params", "tls_auth_key", "tls_crypt_key",
		"tls_mode", "tls_crypt_v2_server_key", "crl_verify",
		"auth_type", "auth_user_pass_verify", "auth_user_pass_optional", "username_as_common_name",
		"cipher", "auth_digest", "tls_version_min", "tls_cipher",
		"keepalive_interval", "keepalive_timeout", "max_clients", "duplicate_cn", "client_to_client",
		"compress", "log_file", "log_verbosity", "status_file", "status_interval",
		"management_address", "management_port", "management_password_encrypted",
		"client_connect_script", "client_disconnect_script", "up_script", "down_script", "learn_address_script",
		"tun_mtu", "description",
		"config_file_path", "status", "process_id", "autostart", "systemd_enabled",
		"overlay_provider_interface_id", "overlay_provider_vpn_type", "overlay_routing_policy",
		"created_at", "updated_at", "ca_name", "client_count", "connected_count",
	}
	now := time.Now()
	return sqlmock.NewRows(cols).AddRow(
		1, agentID, "tun-test0", "server", "server", "server",
		"0.0.0.0", 1194, "udp", "tun", "subnet",
		nil, nil, "{}", "{}", "{}",
		nil, nil, nil, nil, nil, nil,
		"tls-crypt", nil, false,
		"certificate", nil, false, false,
		"AES-256-GCM", "SHA256", "1.2", nil,
		10, 60, 100, false, false,
		nil, nil, 3, nil, 30,
		nil, nil, nil,
		nil, nil, nil, nil, nil,
		1420, "test interface",
		nil, "active", nil, false, false,
		nil, nil, "lowest_latency",
		now, now, nil, 0, 0,
	)
}

func gwCovOpenVPNGatewayWithAgent(t *testing.T, agentID string, connected bool) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	g, mock := gwCovNewGateway(t)
	if connected {
		g.agents[agentID] = &AgentConnection{ID: agentID}
	}
	return g, mock
}

// The command cannot be persisted (no INSERT expectation), so it never
// reaches the site: the handler must not report success.
func TestGwCovOpenVPNStart_DispatchFailure503(t *testing.T) {
	g, mock := gwCovOpenVPNGatewayWithAgent(t, "agent-1", true)
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WithArgs(1).
		WillReturnRows(gwCovOpenVPNInterfaceRows("agent-1"))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/1/start", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleStartOpenVPNInterface(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d body=%s", w.Code, w.Body.String())
	}
}

// The command cannot be persisted (no INSERT expectation), so it never
// reaches the site: the handler must not report success.
func TestGwCovOpenVPNStop_DispatchFailure503(t *testing.T) {
	g, mock := gwCovOpenVPNGatewayWithAgent(t, "agent-1", true)
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WithArgs(1).
		WillReturnRows(gwCovOpenVPNInterfaceRows("agent-1"))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/1/stop", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleStopOpenVPNInterface(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d body=%s", w.Code, w.Body.String())
	}
}

// The command cannot be persisted (no INSERT expectation), so it never
// reaches the site: the handler must not report success.
func TestGwCovOpenVPNRestart_DispatchFailure503(t *testing.T) {
	g, mock := gwCovOpenVPNGatewayWithAgent(t, "agent-1", true)
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WithArgs(1).
		WillReturnRows(gwCovOpenVPNInterfaceRows("agent-1"))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/1/restart", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleRestartOpenVPNInterface(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d body=%s", w.Code, w.Body.String())
	}
}

// HandleReloadOpenVPNInterface has no DB-error or success coverage anywhere
// else in the package (only its bad-ID 400 branch is tested elsewhere).

func TestGwCovOpenVPNReload_DBError500(t *testing.T) {
	g, mock := gwCovNewGateway(t)
	// No expectations registered: the interface lookup query errors.
	_ = mock

	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/1/reload", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleReloadOpenVPNInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// The command cannot be persisted (no INSERT expectation), so it never
// reaches the site: the handler must not report success.
func TestGwCovOpenVPNReload_DispatchFailure503(t *testing.T) {
	g, mock := gwCovOpenVPNGatewayWithAgent(t, "agent-1", true)
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WithArgs(1).
		WillReturnRows(gwCovOpenVPNInterfaceRows("agent-1"))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/1/reload", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleReloadOpenVPNInterface(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d body=%s", w.Code, w.Body.String())
	}
}

// The interface is found but no matching agent connection is registered:
// prepareOpenVPNControlContext's "agent not found" 404 branch, unreached by
// any sibling test file (all others fail earlier, at the DB lookup itself).
func TestGwCovOpenVPNStart_AgentNotConnected404(t *testing.T) {
	g, mock := gwCovOpenVPNGatewayWithAgent(t, "agent-1", false)
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WithArgs(1).
		WillReturnRows(gwCovOpenVPNInterfaceRows("agent-1"))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/1/start", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleStartOpenVPNInterface(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// HandleGetOpenVPNInterfaceStatus: interface found, agent found, but the
// agent's websocket Conn is nil so SendMessage fails immediately inside
// sendCommandWithTimeout -- a branch none of the no-expectations-DB tests
// can reach because they never get past the interface lookup.
func TestGwCovOpenVPNGetStatus_AgentSendFails500(t *testing.T) {
	g, mock := gwCovOpenVPNGatewayWithAgent(t, "agent-1", true)
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WithArgs(1).
		WillReturnRows(gwCovOpenVPNInterfaceRows("agent-1"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/interfaces/1/status", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNInterfaceStatus(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// HandleSetOpenVPNAutostart: same shape -- sendAgentCommand's SendMessage
// call fails immediately (nil Conn), hitting the "Failed to communicate
// with agent" 500 branch that no other test in the package reaches.
func TestGwCovOpenVPNSetAutostart_AgentSendFails500(t *testing.T) {
	g, mock := gwCovOpenVPNGatewayWithAgent(t, "agent-1", true)
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WithArgs(1).
		WillReturnRows(gwCovOpenVPNInterfaceRows("agent-1"))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn/interfaces/1/autostart",
		bytes.NewBufferString(`{"autostart":true}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleSetOpenVPNAutostart(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}
