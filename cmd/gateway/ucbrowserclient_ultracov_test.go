package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// ucBrowserClientUpgrader is a permissive upgrader used only by the test server
// below so that websocket.DefaultDialer (with an httptest origin) is accepted.
var ucBrowserClientUpgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// ucBrowserClientPair spins up a real in-process websocket connection and returns
// the server-side *BrowserClient (with its conn wired) plus the client-side
// *websocket.Conn used to observe what the BrowserClient writes. Using a genuine
// gorilla connection lets us exercise sendMessage / handleBrowserMessage without
// stubbing the transport. The gateway is a minimal, DB-less *Gateway that the
// covered helpers tolerate (nil dbManager, nil checkers, empty agents map).
func ucBrowserClientPair(t *testing.T) (*BrowserClient, *websocket.Conn) {
	t.Helper()

	connCh := make(chan *websocket.Conn, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := ucBrowserClientUpgrader.Upgrade(w, r, nil)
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

	bc := &BrowserClient{
		conn:          serverConn,
		gateway:       &Gateway{},
		authenticated: true, // broadcasts/status are gated on authentication
	}
	return bc, clientConn
}

// ucBrowserClientReadType reads exactly one JSON envelope from the client side and
// returns its "type" field. It fails the test on read error (e.g. a message the
// production code should have sent but did not).
func ucBrowserClientReadType(t *testing.T, conn *websocket.Conn) string {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	var msg map[string]interface{}
	if err := conn.ReadJSON(&msg); err != nil {
		t.Fatalf("expected a message, got read error: %v", err)
	}
	typ, _ := msg["type"].(string)
	return typ
}

// ucBrowserClientExpectNoMessage asserts the BrowserClient wrote nothing by
// observing a read timeout on the client side within a short window.
func ucBrowserClientExpectNoMessage(t *testing.T, conn *websocket.Conn) {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
	var msg map[string]interface{}
	if err := conn.ReadJSON(&msg); err == nil {
		t.Fatalf("expected no message, but received one: %+v", msg)
	}
}

func TestUcBrowserClientSendMessageRoundTrip(t *testing.T) {
	bc, client := ucBrowserClientPair(t)

	bc.sendMessage("hello", map[string]interface{}{"k": "v"})

	_ = client.SetReadDeadline(time.Now().Add(3 * time.Second))
	var msg map[string]interface{}
	if err := client.ReadJSON(&msg); err != nil {
		t.Fatalf("ReadJSON: %v", err)
	}
	if msg["type"] != "hello" {
		t.Fatalf("type = %v, want hello", msg["type"])
	}
	if _, ok := msg["timestamp"]; !ok {
		t.Fatalf("envelope missing timestamp: %+v", msg)
	}
	data, ok := msg["data"].(map[string]interface{})
	if !ok || data["k"] != "v" {
		t.Fatalf("data payload not preserved: %+v", msg["data"])
	}
}

func TestUcBrowserClientHandleMessagePing(t *testing.T) {
	bc, client := ucBrowserClientPair(t)
	bc.clientID = "browser-42"

	bc.handleBrowserMessage(map[string]interface{}{"type": "ping"})

	if got := ucBrowserClientReadType(t, client); got != "pong" {
		t.Fatalf("type = %q, want pong", got)
	}
}

func TestUcBrowserClientHandleMessageAuthNoToken(t *testing.T) {
	bc, client := ucBrowserClientPair(t)
	bc.authenticated = false // exercise the auth-failure path from an unauthenticated start

	bc.handleBrowserMessage(map[string]interface{}{"type": "auth"})

	if got := ucBrowserClientReadType(t, client); got != "auth_failed" {
		t.Fatalf("type = %q, want auth_failed", got)
	}
	if bc.authenticated {
		t.Fatalf("authenticated should stay false when no token provided")
	}
}

func TestUcBrowserClientHandleMessageAuthServiceUnavailable(t *testing.T) {
	bc, client := ucBrowserClientPair(t)
	bc.authenticated = false // exercise the auth-failure path from an unauthenticated start
	// gateway.authManager is nil -> "Authentication service not available" branch.

	bc.handleBrowserMessage(map[string]interface{}{"type": "auth", "token": "some-token"})

	if got := ucBrowserClientReadType(t, client); got != "auth_failed" {
		t.Fatalf("type = %q, want auth_failed", got)
	}
	if bc.authenticated {
		t.Fatalf("authenticated should stay false when auth service unavailable")
	}
}

func TestUcBrowserClientHandleMessageGetStatus(t *testing.T) {
	bc, client := ucBrowserClientPair(t)
	// Minimal gateway: GetDashboardStats tolerates nil dbManager / empty agents.

	bc.handleBrowserMessage(map[string]interface{}{"type": "get_status"})

	if got := ucBrowserClientReadType(t, client); got != "status" {
		t.Fatalf("type = %q, want status", got)
	}
}

func TestUcBrowserClientHandleMessageGetAgents(t *testing.T) {
	bc, client := ucBrowserClientPair(t)

	bc.handleBrowserMessage(map[string]interface{}{"type": "get_agents"})

	if got := ucBrowserClientReadType(t, client); got != "agents" {
		t.Fatalf("type = %q, want agents", got)
	}
}

func TestUcBrowserClientHandleMessageSubscribeNoWrite(t *testing.T) {
	bc, client := ucBrowserClientPair(t)

	// subscribeToMetrics is a no-op today: it must not write to the socket.
	bc.handleBrowserMessage(map[string]interface{}{"type": "subscribe_metrics", "agent_id": "a1"})

	ucBrowserClientExpectNoMessage(t, client)
}

func TestUcBrowserClientHandleMessageUnknownNoWrite(t *testing.T) {
	bc, client := ucBrowserClientPair(t)

	// Unknown / default branch must be silent.
	bc.handleBrowserMessage(map[string]interface{}{"type": "totally-unknown"})

	ucBrowserClientExpectNoMessage(t, client)
}

func TestUcBrowserClientSendStatusDirect(t *testing.T) {
	bc, client := ucBrowserClientPair(t)

	bc.sendStatus()

	if got := ucBrowserClientReadType(t, client); got != "status" {
		t.Fatalf("type = %q, want status", got)
	}
}

func TestUcBrowserClientSendAgentListDirect(t *testing.T) {
	bc, client := ucBrowserClientPair(t)

	bc.sendAgentList()

	if got := ucBrowserClientReadType(t, client); got != "agents" {
		t.Fatalf("type = %q, want agents", got)
	}
}

func TestUcBrowserClientSendMetricsUpdateNilCheckers(t *testing.T) {
	bc, client := ucBrowserClientPair(t)
	// nil systemMetricsChecker + nil latencyMonitor + empty agents map:
	// sendMetricsUpdate walks all branches yet writes nothing.

	bc.sendMetricsUpdate()

	ucBrowserClientExpectNoMessage(t, client)
}

func TestUcBrowserClientSendGatewaySystemMetricsNilChecker(t *testing.T) {
	bc, client := ucBrowserClientPair(t)

	bc.sendGatewaySystemMetrics() // early return: systemMetricsChecker == nil

	ucBrowserClientExpectNoMessage(t, client)
}

func TestUcBrowserClientSendGatewayLatencyMetricsNilMonitor(t *testing.T) {
	bc, client := ucBrowserClientPair(t)

	bc.sendGatewayLatencyMetrics() // early return: latencyMonitor == nil

	ucBrowserClientExpectNoMessage(t, client)
}

func TestUcBrowserClientSubscribeToMetricsNoPanic(t *testing.T) {
	bc, _ := ucBrowserClientPair(t)

	// Direct call to the no-op; asserts it never panics and stays silent.
	bc.subscribeToMetrics("agent-xyz")
}

func TestUcBrowserClientGatewayIdentityNoManager(t *testing.T) {
	bc := &BrowserClient{gateway: &Gateway{}}

	agentID, location := bc.gatewayIdentity()

	host, _ := os.Hostname()
	if location != host {
		t.Fatalf("location = %q, want hostname %q", location, host)
	}
	// With no systemAgentManager, agentID falls back to the hostname.
	if agentID != host {
		t.Fatalf("agentID = %q, want hostname %q", agentID, host)
	}
}

func TestUcBrowserClientGatewayIdentityWithSystemAgentID(t *testing.T) {
	g := &Gateway{
		agents: map[string]*AgentConnection{
			"sys-agent-1": {IsSystemAgent: true},
		},
	}
	g.systemAgentManager = &SystemAgentManager{gateway: g}
	bc := &BrowserClient{gateway: g}

	agentID, location := bc.gatewayIdentity()

	host, _ := os.Hostname()
	if location != host {
		t.Fatalf("location = %q, want hostname %q", location, host)
	}
	if agentID != "sys-agent-1" {
		t.Fatalf("agentID = %q, want system agent id sys-agent-1", agentID)
	}
}
