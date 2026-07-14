package main

// Proof for the OpenVPN overlay exit UPDATE path (openvpn_overlay_exits_api.go).
//
// Before the fix, HandleUpdateOpenVPNOverlayExit updated the database row, fired a
// configuration-less "ovpn_overlay_exit_update" command at the agent fire-and-forget
// (never reading the reply -- not even "Unknown command"), and returned
// {"success": true, "message": "Exit updated successfully"} unconditionally. The live
// exit kept running the OLD configuration while the operator was told it was updated.
//
// These tests pin the three properties of the fix:
//   A. an ACTIVE exit is re-applied through the real activation path, so the command
//      that reaches the agent is "ovpn_overlay_activate" WITH config_content,
//   B. the agent's reply is read,
//   C. the HTTP response reflects what actually happened -- a failure to re-apply the
//      live exit is reported as a failure, not as a clean success.

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

// --- fixtures ---------------------------------------------------------------

const (
	ovxReapplyExitID     = 5
	ovxReapplyProviderID = 2
	ovxReapplyAgentID    = "agent-ovx"
)

// ovxReapplyExitRows mirrors PostgresOpenVPNOverlayExitRepository.selectQuery().
// host/port/protocol are parameterised because the exit is read TWICE: once by the
// handler (pre-update row) and once by activateOpenVPNOverlayExitByID, which reloads
// the exit AFTER the UPDATE committed and therefore sees the new values -- exactly as
// a real database would serve them.
func ovxReapplyExitRows(isActive bool, host string, port int, protocol string) *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "provider_id", "interface_id", "exit_name", "description",
		"server_hostname", "server_ip", "port", "protocol",
		"cipher", "auth", "auth_username", "auth_password_encrypted", "extra_config",
		"country_code", "country_name", "city", "region", "latitude", "longitude",
		"network_namespace", "veth_host", "veth_namespace", "veth_subnet", "tunnel_ip",
		"is_active", "health_status", "latency_ms", "last_health_check", "consecutive_failures",
		"bytes_received", "bytes_sent",
		"max_connections", "current_connections", "weight",
		"autostart", "config_hash",
		"created_at", "updated_at",
	}).AddRow(
		ovxReapplyExitID, ovxReapplyProviderID, nil, "AT-VIE-001", nil,
		host, nil, port, protocol,
		nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil,
		"ns-AT-VIE-001", nil, nil, "10.201.4.0/30", nil,
		isActive, "healthy", nil, nil, 0,
		int64(0), int64(0),
		1000, 0, 100,
		false, nil,
		time.Now(), time.Now(),
	)
}

// ovxReapplyProviderRows mirrors PostgresOpenVPNOverlayProviderRepository.GetByID().
func ovxReapplyProviderRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "agent_id", "name", "description",
		"provider_type", "auth_type",
		"ca_certificate", "client_certificate", "client_key_encrypted",
		"tls_auth_key", "tls_auth_direction", "tls_crypt_key",
		"auth_username", "auth_password_encrypted",
		"default_cipher", "default_auth", "use_dco",
		"extra_options", "enabled",
		"created_at", "updated_at", "created_by",
	}).AddRow(
		ovxReapplyProviderID, ovxReapplyAgentID, "provider-ovx", nil,
		"custom", "cert",
		"ca-pem", nil, nil,
		nil, nil, nil,
		nil, nil,
		"AES-256-GCM", "SHA512", false,
		nil, true,
		time.Now(), time.Now(), nil,
	)
}

// ovxReapplyGateway wires a Gateway onto a controllable sqlmock DB. The DB serves the
// exit + provider rows for the handler AND for the activation helper it delegates to.
func ovxReapplyGateway(t *testing.T, isActive bool) *Gateway {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	// Ordered, mirroring the real call sequence of the handler.
	// 1. the handler loads the exit as it is stored today
	mock.ExpectQuery("FROM openvpn_overlay_exits").
		WillReturnRows(ovxReapplyExitRows(isActive, "vie.example.com", 1194, "udp"))
	// 2. the handler persists the new settings
	mock.ExpectExec("UPDATE openvpn_overlay_exits").WillReturnResult(sqlmock.NewResult(0, 1))
	// 3. the handler resolves the provider to find the agent (active exits only)
	mock.ExpectQuery("FROM openvpn_overlay_providers").WillReturnRows(ovxReapplyProviderRows())
	// 4. activateOpenVPNOverlayExitByID reloads the exit -- now with the persisted new values
	mock.ExpectQuery("FROM openvpn_overlay_exits").
		WillReturnRows(ovxReapplyExitRows(isActive, "new-host.example.com", 443, "tcp"))
	// 5. ... and its provider, to regenerate config_content
	mock.ExpectQuery("FROM openvpn_overlay_providers").WillReturnRows(ovxReapplyProviderRows())
	// 6. SetActive, only reached when the agent confirmed the re-apply
	mock.ExpectExec("UPDATE openvpn_overlay_exits").WillReturnResult(sqlmock.NewResult(0, 1))

	return &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agents:    map[string]*AgentConnection{},
	}
}

func ovxReapplyRequest(gw *Gateway) *httptest.ResponseRecorder {
	router := mux.NewRouter()
	router.HandleFunc("/api/v1/openvpn/overlay/exits/{id}", gw.HandleUpdateOpenVPNOverlayExit).Methods(http.MethodPut)
	req := httptest.NewRequest(http.MethodPut,
		"/api/v1/openvpn/overlay/exits/5",
		bytes.NewBufferString(`{"remote_host":"new-host.example.com","remote_port":443,"protocol":"tcp"}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func ovxReapplyBody(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not JSON: %v (%s)", err, w.Body.String())
	}
	return body
}

// ovxReapplyConnectAgent attaches a WebSocket-backed agent to the gateway and answers the
// ONE command the gateway sends with the given reply. It returns a channel carrying the
// command the agent actually received, so the test can assert on the real payload.
func ovxReapplyConnectAgent(t *testing.T, gw *Gateway, reply map[string]interface{}) chan map[string]interface{} {
	t.Helper()
	received := make(chan map[string]interface{}, 1)
	upgrader := websocket.Upgrader{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		serverConn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = serverConn.Close() }()

		// Read the command the gateway sends to the agent.
		var msg map[string]interface{}
		if err := serverConn.ReadJSON(&msg); err != nil {
			return
		}
		received <- msg

		// Deliver the agent's reply the way the real message router does: hand it to
		// the response channel sendCommandWithTimeout registered for this RequestID.
		requestID, _ := msg["request_id"].(string)
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			gw.pendingCommandsMutex.Lock()
			ch, ok := gw.pendingCommands[requestID]
			gw.pendingCommandsMutex.Unlock()
			if ok {
				ch <- &GatewayMessage{Type: "command_response", RequestID: requestID, Data: reply}
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Errorf("no pending command registered for request_id %q", requestID)
	}))
	t.Cleanup(srv.Close)

	clientConn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatalf("dial fake agent: %v", err)
	}
	t.Cleanup(func() { _ = clientConn.Close() })

	gw.agents[ovxReapplyAgentID] = &AgentConnection{ID: ovxReapplyAgentID, Conn: clientConn}
	return received
}

// --- C: a live exit that cannot be re-applied must NOT be reported as updated --------

// The exact production failure: the agent rejects the command it cannot handle. Before the
// fix this reply was never even read and the endpoint answered "Exit updated successfully".
func TestOvxReapplyActiveExit_AgentRejects_EndpointReportsFailure(t *testing.T) {
	gw := ovxReapplyGateway(t, true)
	ovxReapplyConnectAgent(t, gw, map[string]interface{}{
		"success": false,
		"error":   "Unknown command: ovpn_overlay_exit_update",
	})

	w := ovxReapplyRequest(gw)

	if w.Code == http.StatusOK {
		t.Fatalf("endpoint returned 200 OK although the live exit was never re-applied: %s", w.Body.String())
	}
	if w.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d (%s)", w.Code, http.StatusBadGateway, w.Body.String())
	}

	body := ovxReapplyBody(t, w)
	if success, _ := body["success"].(bool); success {
		t.Fatalf(`response reports success:true for a live exit that was never re-applied: %s`, w.Body.String())
	}
	if reApplied, _ := body["re_applied"].(bool); reApplied {
		t.Fatalf("response reports re_applied:true although the agent rejected the command: %s", w.Body.String())
	}
	if live, _ := body["live_config"].(string); live != "stale" {
		t.Errorf(`live_config = %q, want "stale"`, live)
	}
	msg, _ := body["message"].(string)
	if strings.Contains(msg, "Exit updated successfully") {
		t.Fatalf("response still claims a clean update: %q", msg)
	}
	if !strings.Contains(msg, "previous configuration") {
		t.Errorf("message does not tell the operator the live exit still runs the old config: %q", msg)
	}
	if errMsg, _ := body["error"].(string); !strings.Contains(errMsg, "Unknown command") {
		t.Errorf("agent error not surfaced to the caller: %q", errMsg)
	}
}

// The agent is not reachable at all: nothing can be re-applied, so the endpoint must say so.
func TestOvxReapplyActiveExit_AgentNotConnected_EndpointReportsFailure(t *testing.T) {
	gw := ovxReapplyGateway(t, true) // no agent registered

	w := ovxReapplyRequest(gw)

	if w.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d (%s)", w.Code, http.StatusBadGateway, w.Body.String())
	}
	body := ovxReapplyBody(t, w)
	if success, _ := body["success"].(bool); success {
		t.Fatalf("response reports success:true although no agent could apply the config: %s", w.Body.String())
	}
	if errMsg, _ := body["error"].(string); !strings.Contains(errMsg, "not connected") {
		t.Errorf("error = %q, want it to name the disconnected agent", errMsg)
	}
}

// --- A + B: the command the agent receives is one it can actually act on -------------

func TestOvxReapplyActiveExit_SendsActivateWithConfigAndReportsSuccess(t *testing.T) {
	gw := ovxReapplyGateway(t, true)
	received := ovxReapplyConnectAgent(t, gw, map[string]interface{}{"success": true})

	w := ovxReapplyRequest(gw)

	// A: the agent got "ovpn_overlay_activate" -- an existing, handled command -- carrying
	// the regenerated configuration, not the configuration-less "ovpn_overlay_exit_update".
	var msg map[string]interface{}
	select {
	case msg = <-received:
	case <-time.After(5 * time.Second):
		t.Fatal("agent never received a command")
	}
	data, _ := msg["data"].(map[string]interface{})
	command, _ := data["command"].(string)
	if command != "ovpn_overlay_activate" {
		t.Fatalf("agent received command %q, want %q", command, "ovpn_overlay_activate")
	}
	args, _ := data["args"].(map[string]interface{})
	configContent, _ := args["config_content"].(string)
	if configContent == "" {
		t.Fatal("command carries no config_content - the agent cannot re-apply anything from it")
	}
	// The regenerated config must contain the NEW settings from the update request.
	if !strings.Contains(configContent, "remote new-host.example.com 443") {
		t.Errorf("config_content does not carry the updated endpoint:\n%s", configContent)
	}
	if !strings.Contains(configContent, "proto tcp") {
		t.Errorf("config_content does not carry the updated protocol:\n%s", configContent)
	}
	if _, ok := args["vpn_endpoint"]; !ok {
		t.Error("command carries no vpn_endpoint")
	}

	// B + C: the reply was read, and only THEN is success reported.
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (%s)", w.Code, w.Body.String())
	}
	body := ovxReapplyBody(t, w)
	if success, _ := body["success"].(bool); !success {
		t.Fatalf("success = false although the agent applied the config: %s", w.Body.String())
	}
	if reApplied, _ := body["re_applied"].(bool); !reApplied {
		t.Errorf("re_applied = false although the agent applied the config: %s", w.Body.String())
	}
}

// --- an INACTIVE exit has no live tunnel: DB-only update, no agent round-trip ---------

func TestOvxReapplyInactiveExit_DatabaseOnlyUpdateSucceedsWithoutAgent(t *testing.T) {
	gw := ovxReapplyGateway(t, false) // no agent registered, and none needed

	w := ovxReapplyRequest(gw)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (%s)", w.Code, w.Body.String())
	}
	body := ovxReapplyBody(t, w)
	if success, _ := body["success"].(bool); !success {
		t.Fatalf("success = false for a DB-only update of an inactive exit: %s", w.Body.String())
	}
	if reApplied, _ := body["re_applied"].(bool); reApplied {
		t.Errorf("re_applied = true although the exit is not live: %s", w.Body.String())
	}
	if wasActive, _ := body["was_active"].(bool); wasActive {
		t.Errorf("was_active = true for an inactive exit: %s", w.Body.String())
	}
}
