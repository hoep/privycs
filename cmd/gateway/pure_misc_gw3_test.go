package main

// Covers the remaining 0%%-coverage functions in gateway_core_utils.go and
// interfaces_helpers.go: buildWireGuardConfig and sendCommandWithTimeout.
// (All other functions in these two files already have coverage in
// gateway_core_utils_test.go / interfaces_helpers_test.go.)
//
// buildWireGuardConfig is pure aside from delegating to the real
// InterfaceConfigGenerator (already unit-tested in its own package) --
// we just exercise both the success path and the convertToVPNInterface-error
// fallback-to-legacy path.
//
// sendCommandWithTimeout is exercised with a real in-process websocket pair
// (same pattern as ucBrowserClientPair in ucbrowserclient_ultracov_test.go)
// for the success path, a nil-Conn AgentConnection for the immediate
// SendMessage-error path, and a short timeout with no responder for the
// timeout path.

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// ============================================================================
// buildWireGuardConfig
// ============================================================================

// REGRESSION GUARD -- an empty InterfaceName makes convertToVPNInterface
// fail, so buildWireGuardConfig must fall back to the legacy string-based
// generator rather than returning an empty/error result.
func TestGw3BuildWireGuardConfig_ConvertErrorFallsBackToLegacy(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := InterfaceCreateRequest{
		// InterfaceName left empty -> convertToVPNInterface returns an error.
		Address:    []string{"10.0.0.1/24"},
		ListenPort: 51820,
	}
	got := g.buildWireGuardConfig(req)
	if !strings.Contains(got, "[Interface]") {
		t.Errorf("fallback config missing [Interface] header, got:\n%s", got)
	}
	if !strings.Contains(got, "Address = 10.0.0.1/24") {
		t.Errorf("fallback config missing Address line, got:\n%s", got)
	}
	if !strings.Contains(got, "ListenPort = 51820") {
		t.Errorf("fallback config missing ListenPort line, got:\n%s", got)
	}
}

// Happy path -- a valid server-role/server-mode request with a real peer
// goes through convertToVPNInterface + InterfaceConfigGenerator successfully
// and renders both the interface and peer sections.
func TestGw3BuildWireGuardConfig_SuccessPathViaGenerator(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := InterfaceCreateRequest{
		InterfaceName: "wg0",
		Address:       []string{"10.0.0.1/24"},
		ListenPort:    51820,
		Peers: []PeerCreateRequest{
			{
				PublicKey:  "PEER_PUBLIC_KEY=",
				AllowedIPs: []string{"10.0.0.2/32"},
			},
		},
	}
	got := g.buildWireGuardConfig(req)
	if !strings.Contains(got, "[Interface]") {
		t.Errorf("generated config missing [Interface] header, got:\n%s", got)
	}
	if !strings.Contains(got, "[Peer]") {
		t.Errorf("generated config missing [Peer] section, got:\n%s", got)
	}
	if !strings.Contains(got, "PEER_PUBLIC_KEY=") {
		t.Errorf("generated config missing peer public key, got:\n%s", got)
	}
}

// ============================================================================
// sendCommandWithTimeout
// ============================================================================

// gw3AgentWSPair spins up a real in-process websocket connection and returns
// an *AgentConnection wired to the server side plus the client-side
// *websocket.Conn used to simulate the agent responding.
func gw3AgentWSPair(t *testing.T) (*AgentConnection, *websocket.Conn) {
	t.Helper()

	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	connCh := make(chan *websocket.Conn, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		connCh <- c
	}))
	t.Cleanup(srv.Close)

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	clientConn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial websocket: %v", err)
	}
	t.Cleanup(func() { _ = clientConn.Close() })

	serverConn := <-connCh
	t.Cleanup(func() { _ = serverConn.Close() })

	agent := &AgentConnection{ID: "agent-gw3", Conn: serverConn}
	return agent, clientConn
}

// REGRESSION GUARD -- when the agent's SendMessage fails immediately (nil
// Conn == not connected), sendCommandWithTimeout must return the wrapped
// send error without ever waiting on the timeout.
func TestGw3SendCommandWithTimeout_SendErrorReturnsImmediately(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	agent := &AgentConnection{ID: "agent-disconnected"} // nil Conn

	msg := GatewayMessage{
		Type:      "command",
		RequestID: "req-1",
		Data:      map[string]interface{}{"command": "ping"},
	}

	resp, err := g.sendCommandWithTimeout(agent, msg, 2*time.Second)
	if err == nil {
		t.Fatal("expected error when SendMessage fails, got nil")
	}
	if !strings.Contains(err.Error(), "failed to send command") {
		t.Errorf("error = %v, want 'failed to send command' wrapper", err)
	}
	if resp != nil {
		t.Errorf("response = %+v, want nil on send error", resp)
	}
	// pendingCommands entry must be cleaned up even on the early-return path.
	g.pendingCommandsMutex.RLock()
	_, stillPending := g.pendingCommands[msg.RequestID]
	g.pendingCommandsMutex.RUnlock()
	if stillPending {
		t.Error("pendingCommands entry was not cleaned up after send error")
	}
}

// Happy path -- a real websocket connection lets SendMessage succeed; the
// "agent" side (client conn) reads the command and posts a matching response
// directly into the gateway's pendingCommands channel, exercising the
// success branch of the response select.
func TestGw3SendCommandWithTimeout_ReceivesResponse(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	agent, clientConn := gw3AgentWSPair(t)

	msg := GatewayMessage{
		Type:      "command",
		RequestID: "req-2",
		Data:      map[string]interface{}{"command": "ping"},
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		// Drain the command the gateway just wrote so the write doesn't
		// pile up unread; we don't need its content for this test.
		_ = clientConn.SetReadDeadline(time.Now().Add(3 * time.Second))
		var envelope map[string]interface{}
		_ = clientConn.ReadJSON(&envelope)

		// Simulate the agent's response arriving on the pending channel --
		// this mirrors what processAgentMessage does in production after
		// reading a matching request_id off the wire.
		g.pendingCommandsMutex.RLock()
		ch, ok := g.pendingCommands[msg.RequestID]
		g.pendingCommandsMutex.RUnlock()
		if ok {
			ch <- &GatewayMessage{Type: "command_response", RequestID: msg.RequestID, Data: map[string]interface{}{"success": true}}
		}
	}()

	resp, err := g.sendCommandWithTimeout(agent, msg, 3*time.Second)
	<-done
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp == nil || resp.RequestID != msg.RequestID {
		t.Errorf("resp = %+v, want RequestID %q", resp, msg.RequestID)
	}
}

// REGRESSION GUARD -- if no response ever arrives, sendCommandWithTimeout
// must return the timeout error after the given duration rather than
// blocking forever, and must clean up the pendingCommands entry.
func TestGw3SendCommandWithTimeout_TimesOutWithNoResponse(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	agent, clientConn := gw3AgentWSPair(t)

	// Drain whatever the gateway writes so the write call doesn't block,
	// but never respond.
	go func() {
		_ = clientConn.SetReadDeadline(time.Now().Add(2 * time.Second))
		var envelope map[string]interface{}
		_ = clientConn.ReadJSON(&envelope)
	}()

	msg := GatewayMessage{
		Type:      "command",
		RequestID: "req-3",
		Data:      map[string]interface{}{"command": "ping"},
	}

	resp, err := g.sendCommandWithTimeout(agent, msg, 50*time.Millisecond)
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
	if !strings.Contains(err.Error(), "command timeout") {
		t.Errorf("error = %v, want 'command timeout' message", err)
	}
	if resp != nil {
		t.Errorf("response = %+v, want nil on timeout", resp)
	}

	g.pendingCommandsMutex.RLock()
	_, stillPending := g.pendingCommands[msg.RequestID]
	g.pendingCommandsMutex.RUnlock()
	if stillPending {
		t.Error("pendingCommands entry was not cleaned up after timeout")
	}
}
