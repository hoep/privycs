package main

// Proof for the second half of the rule, applied to the kill switch.
//
// The kill-switch HTTP handlers (killswitch_api.go) dispatch through
// SendCommandToAgent, which writes the command to the socket and returns. It
// registers no pendingCommands channel, so nothing is waiting on the RequestID
// and the agent's reply cannot be correlated back to the request. The handlers
// answer the operator 200 {"success": true} and persist killswitch_enabled while
// the iptables work is still outstanding.
//
// The agent does NOT lie: when applyKillSwitchRules fails it sends
// killswitch_status{status:"error"} naming the reason. But the gateway had no
// case for that message type, so it fell into the router's default branch and was
// logged as "Unknown message type" -- an honest error that nobody reads is still
// a silent failure. A kill switch believed to be on while it is off is the one
// failure mode a kill switch exists to prevent: traffic leaves outside the tunnel.
//
// These tests pin that the agent's answer is now ROUTED and that a failure
// ESCAPES to an operator-visible surface rather than a log line.

import (
	"strings"
	"testing"
	"time"
)

const ksAgentID = "agent-killswitch"

func ksGateway(events chan NotificationEvent) (*Gateway, *AgentConnection) {
	agent := &AgentConnection{ID: ksAgentID, Hostname: "edge-01"}
	gw := &Gateway{
		agents:                 map[string]*AgentConnection{ksAgentID: agent},
		notificationDispatcher: &NotificationDispatcher{eventChan: events},
	}
	return gw, agent
}

// The agent's honest answer: the rules were not installed, and it says why.
func ksFailureMessage() GatewayMessage {
	return GatewayMessage{
		Type: "killswitch_status",
		Data: map[string]interface{}{
			"status":  "error",
			"message": "Failed to enable kill switch: iptables-restore: chain PRIVYCS-KILLSWITCH not found",
		},
	}
}

// The core regression pin. Before the fix, processAgentMessage had no case for
// "killswitch_status": the message hit the default branch and died there. If this
// test times out, the agent is once again telling the truth into a void.
func TestKillSwitchStatus_FailureReachesAnOperator(t *testing.T) {
	events := make(chan NotificationEvent, 4)
	gw, agent := ksGateway(events)

	gw.processAgentMessage(agent, ksFailureMessage())

	select {
	case event := <-events:
		if event.Type != "killswitch_failed" {
			t.Errorf("event type = %q, want killswitch_failed", event.Type)
		}
		// A kill switch that is believed on but is off leaks every packet the user
		// thinks is protected. Nothing less than critical is honest.
		if event.Severity != SeverityCritical {
			t.Errorf("severity = %v, want critical", event.Severity)
		}
		// The agent's own words must survive into the operator-facing message: an
		// alert that says "something failed" sends nobody to the right iptables chain.
		if !strings.Contains(event.Message, "PRIVYCS-KILLSWITCH") {
			t.Errorf("operator notification loses the agent's reason: %q", event.Message)
		}
		// The alert must be attributable to a device, or it is unactionable.
		if event.SourceID != ksAgentID {
			t.Errorf("SourceID = %q, want the agent that failed (%q)", event.SourceID, ksAgentID)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("agent reported the kill switch as NOT applied and no operator notification was raised: " +
			"the message fell into the router's default branch, exactly as before the fix")
	}
}

// The converse: a successful apply must stay quiet. An escalation path that cries
// wolf on every success gets muted, and a muted channel is another kind of void.
func TestKillSwitchStatus_SuccessDoesNotAlert(t *testing.T) {
	events := make(chan NotificationEvent, 4)
	gw, agent := ksGateway(events)

	for _, status := range []string{"enabled", "disabled", "not_active"} {
		gw.processAgentMessage(agent, GatewayMessage{
			Type: "killswitch_status",
			Data: map[string]interface{}{"status": status, "message": "Kill switch " + status},
		})
	}

	select {
	case event := <-events:
		t.Fatalf("non-failure status raised an operator alert (%q): the channel will be muted", event.Type)
	case <-time.After(200 * time.Millisecond):
	}
}

// An agent that reports failure without a reason must still raise the alarm --
// the missing detail is not a licence to stay silent.
func TestKillSwitchStatus_FailureWithoutReasonStillAlerts(t *testing.T) {
	events := make(chan NotificationEvent, 4)
	gw, agent := ksGateway(events)

	gw.processAgentMessage(agent, GatewayMessage{
		Type: "killswitch_status",
		Data: map[string]interface{}{"status": "error"},
	})

	select {
	case event := <-events:
		if event.Severity != SeverityCritical {
			t.Errorf("severity = %v, want critical", event.Severity)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a reasonless failure was swallowed; it must still reach an operator")
	}
}
