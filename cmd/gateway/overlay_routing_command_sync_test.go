package main

// Proof for the second half of the rule (overlay_client_routing_agent_triggers.go).
//
// The agent was taught to tell the truth: it now answers with success:false and an
// error naming exactly which bypass networks it could not install. That fix was
// cosmetic for as long as the gateway dispatched routing commands fire-and-forget
// and never read the reply -- the agent was telling the truth into a socket nobody
// was listening to, which is indistinguishable from a lie.
//
// These tests pin that the answer is READ and that the failure ESCAPES:
//   A. sendOverlayRoutingCommandSync returns the agent's own error, verbatim and
//      naming the networks, as a Go error a caller can act on -- not a log line,
//   B. the non-blocking dispatch path (used from the WebSocket message-queue
//      workers, where blocking would deadlock the pipeline) still reads the reply
//      and escalates it to an operator-visible notification,
//   C. an ordered chain stops at the first failure instead of installing rules
//      against a routing table the failed step never created.

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

const ovrsAgentID = "agent-ovrs"

// ovrsBypassRejection is the shape of the agent's honest answer: it applied
// nothing and it says which networks are missing.
var ovrsBypassRejection = map[string]interface{}{
	"success": false,
	"error":   "could not apply bypass networks: 10.10.10.0/24, 192.168.7.0/24",
}

func ovrsGateway() *Gateway {
	return &Gateway{agents: map[string]*AgentConnection{}}
}

// ovrsConnectAgent attaches a WebSocket-backed agent that answers each command it
// receives with the next reply in the list (defaulting to success once the list is
// exhausted). Every command it receives is published on the returned channel, so a
// test can assert on what the agent was actually sent -- and on what it was NOT.
func ovrsConnectAgent(t *testing.T, gw *Gateway, replies ...map[string]interface{}) chan map[string]interface{} {
	t.Helper()
	received := make(chan map[string]interface{}, 8)
	upgrader := websocket.Upgrader{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		serverConn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = serverConn.Close() }()

		for i := 0; ; i++ {
			var msg map[string]interface{}
			if err := serverConn.ReadJSON(&msg); err != nil {
				return
			}
			received <- msg

			reply := map[string]interface{}{"success": true}
			if i < len(replies) {
				reply = replies[i]
			}

			// Deliver the answer the way the real message router does: into the
			// response channel sendCommandWithTimeout registered for this RequestID.
			requestID, _ := msg["request_id"].(string)
			deadline := time.Now().Add(5 * time.Second)
			for time.Now().Before(deadline) {
				gw.pendingCommandsMutex.Lock()
				ch, ok := gw.pendingCommands[requestID]
				gw.pendingCommandsMutex.Unlock()
				if ok {
					ch <- &GatewayMessage{Type: "command_response", RequestID: requestID, Data: reply}
					break
				}
				time.Sleep(5 * time.Millisecond)
			}
		}
	}))
	t.Cleanup(srv.Close)

	clientConn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatalf("dial fake agent: %v", err)
	}
	t.Cleanup(func() { _ = clientConn.Close() })

	gw.agents[ovrsAgentID] = &AgentConnection{ID: ovrsAgentID, Conn: clientConn}
	return received
}

func ovrsBypassCommand() map[string]interface{} {
	return map[string]interface{}{
		"command": "update_bypass_networks",
		"args": map[string]interface{}{
			"interface_id":   4,
			"interface_name": "wg-shield",
			"networks":       []string{"10.10.10.0/24", "192.168.7.0/24"},
		},
	}
}

// --- A: the agent's error escapes as a return value ---------------------------

// The load-bearing assertion of this whole run: the agent said it could not apply
// two bypass networks, and that statement must come back OUT of the function as an
// error. If this returns nil, every honesty fix in the agent is decoration.
func TestOverlayRoutingSync_AgentFailureEscapesAsError(t *testing.T) {
	gw := ovrsGateway()
	ovrsConnectAgent(t, gw, ovrsBypassRejection)

	err := gw.sendOverlayRoutingCommandSync(ovrsAgentID, ovrsBypassCommand())

	if err == nil {
		t.Fatal("agent reported it could not apply the bypass networks, and the gateway returned nil: " +
			"the failure died inside the function")
	}
	// The caller can only act on networks the error actually names.
	for _, network := range []string{"10.10.10.0/24", "192.168.7.0/24"} {
		if !strings.Contains(err.Error(), network) {
			t.Errorf("error does not name the unapplied network %s: %v", network, err)
		}
	}
	if !strings.Contains(err.Error(), ovrsAgentID) {
		t.Errorf("error does not name the agent that failed to apply: %v", err)
	}
}

// A command that cannot even be delivered is not a command that was applied.
func TestOverlayRoutingSync_AgentNotConnectedIsAnError(t *testing.T) {
	gw := ovrsGateway() // no agent attached

	err := gw.sendOverlayRoutingCommandSync(ovrsAgentID, ovrsBypassCommand())

	if err == nil {
		t.Fatal("no agent was connected, so nothing was applied: must not return nil")
	}
	if !strings.Contains(err.Error(), "not connected") {
		t.Errorf("error = %v, want it to name the disconnected agent", err)
	}
}

// nil is reserved for work that was actually done.
func TestOverlayRoutingSync_AppliedCommandReturnsNil(t *testing.T) {
	gw := ovrsGateway()
	received := ovrsConnectAgent(t, gw, map[string]interface{}{"success": true})

	if err := gw.sendOverlayRoutingCommandSync(ovrsAgentID, ovrsBypassCommand()); err != nil {
		t.Fatalf("agent applied the command, want nil, got: %v", err)
	}

	// The agent must have been sent the command under its real name, with its args:
	// a reply can only be trusted if it answers the command we meant to send.
	select {
	case msg := <-received:
		data, _ := msg["data"].(map[string]interface{})
		if cmd, _ := data["command"].(string); cmd != "update_bypass_networks" {
			t.Errorf("agent received command %q, want update_bypass_networks", cmd)
		}
		if _, ok := data["args"].(map[string]interface{}); !ok {
			t.Errorf("agent received no args map: %v", data)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("agent never received the command")
	}
}

// --- B: the non-blocking path reads the reply and escalates it ----------------

// sendOverlayRoutingCommand cannot return an error -- its callers run on the
// agent's message-queue workers, where blocking would deadlock the pipeline. That
// is exactly the shape in which this bug class hides, so the failure must instead
// be escalated where an operator will see it. A log line is one grep away from
// invisible; the notification is not.
func TestOverlayRoutingFireAndForget_ReadsReplyAndEscalatesToOperator(t *testing.T) {
	gw := ovrsGateway()
	events := make(chan NotificationEvent, 4)
	gw.notificationDispatcher = &NotificationDispatcher{eventChan: events}
	ovrsConnectAgent(t, gw, ovrsBypassRejection)

	gw.sendOverlayRoutingCommand(ovrsAgentID, ovrsBypassCommand())

	select {
	case event := <-events:
		if event.Type != "overlay_routing_not_applied" {
			t.Errorf("event type = %q, want overlay_routing_not_applied", event.Type)
		}
		if event.Severity != SeverityCritical {
			t.Errorf("severity = %v, want critical: the client is not routed as configured", event.Severity)
		}
		// The agent's own words -- the networks it could not install -- must survive
		// all the way into the operator-facing message.
		if !strings.Contains(event.Message, "10.10.10.0/24") {
			t.Errorf("operator notification does not name the unapplied network: %q", event.Message)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("agent rejected the routing command and no operator notification was raised: " +
			"the reply was discarded, exactly as before the fix")
	}
}

// --- C: an ordered chain stops at the first failure ---------------------------

// The commands are order-dependent: the bypass rules are installed into the
// routing table the preceding command creates. Continuing after a failed step
// would install rules against a table that does not exist -- and would let a
// later success paper over an earlier failure.
func TestOverlayRoutingChain_StopsAtFirstFailure(t *testing.T) {
	gw := ovrsGateway()
	gw.notificationDispatcher = &NotificationDispatcher{eventChan: make(chan NotificationEvent, 4)}
	// The FIRST command is rejected; the second must therefore never be sent.
	received := ovrsConnectAgent(t, gw, ovrsBypassRejection)

	first := map[string]interface{}{
		"command": "setup_client_routing",
		"args":    map[string]interface{}{"peer_id": 11},
	}
	second := ovrsBypassCommand()

	gw.dispatchOverlayRoutingCommandsAsync(ovrsAgentID, first, second)

	select {
	case msg := <-received:
		data, _ := msg["data"].(map[string]interface{})
		if cmd, _ := data["command"].(string); cmd != "setup_client_routing" {
			t.Fatalf("first command sent = %q, want setup_client_routing", cmd)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the first command was never sent")
	}

	// Nothing may follow the failed step.
	select {
	case msg := <-received:
		data, _ := msg["data"].(map[string]interface{})
		cmd, _ := data["command"].(string)
		t.Fatalf("dependent command %q was sent although the preceding command failed", cmd)
	case <-time.After(500 * time.Millisecond):
	}
}
