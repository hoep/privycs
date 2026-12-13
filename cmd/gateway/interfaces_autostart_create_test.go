package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// autostartCreateAgent attaches a WebSocket-backed fake agent that answers the
// one command it receives with reply, and returns that command.
func autostartCreateAgent(t *testing.T, gw *Gateway, agentID string, reply map[string]interface{}) (*AgentConnection, chan map[string]interface{}) {
	t.Helper()
	received := make(chan map[string]interface{}, 1)
	upgrader := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		var msg map[string]interface{}
		if err := conn.ReadJSON(&msg); err != nil {
			return
		}
		received <- msg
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
	}))
	t.Cleanup(srv.Close)
	client, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatalf("dial fake agent: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })
	agent := &AgentConnection{ID: agentID, Conn: client}
	gw.agents[agentID] = agent
	return agent, received
}

// The wizard's "Auto-Start on Boot" must reach the agent as the same command
// the autostart toggle sends; before the fix req.Autostart was dropped.
func TestEnableAutostartAfterCreate_SendsSetInterfaceAutostart(t *testing.T) {
	gw := &Gateway{agents: map[string]*AgentConnection{}}
	agent, received := autostartCreateAgent(t, gw, "agent-a", map[string]interface{}{"success": true})

	gw.enableAutostartAfterCreate(agent, InterfaceCreateRequest{
		AgentID: "agent-a", InterfaceName: "wg0", Autostart: true, ObfuscationEnabled: true,
	})

	select {
	case msg := <-received:
		data, _ := msg["data"].(map[string]interface{})
		if data["command"] != "set_interface_autostart" || data["interface_name"] != "wg0" ||
			data["autostart"] != true || data["obfuscation_enabled"] != true {
			t.Fatalf("agent got %v, want set_interface_autostart for wg0 with autostart=true, obfuscation_enabled=true", data)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("agent received no command")
	}
}

// An agent that refuses must not panic or block the already-created interface.
func TestEnableAutostartAfterCreate_AgentFailureIsTolerated(t *testing.T) {
	gw := &Gateway{agents: map[string]*AgentConnection{}}
	agent, received := autostartCreateAgent(t, gw, "agent-b", map[string]interface{}{"success": false, "error": "unit not found"})
	gw.enableAutostartAfterCreate(agent, InterfaceCreateRequest{AgentID: "agent-b", InterfaceName: "wg1", Autostart: true})
	select {
	case <-received:
	case <-time.After(5 * time.Second):
		t.Fatal("agent received no command")
	}
}
