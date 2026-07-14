package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// ============================================================================
// posture_sync acknowledgement -- THE ACK MUST TELL THE TRUTH.
//
// handlePostureSync answers the gateway with a posture_sync_ack. An agent that
// has no posture collector running collects nothing at all. If it still acked
// success, the gateway would record a healthy, posture-reporting agent that is
// in fact reporting nothing -- the failure would be invisible for exactly as
// long as nobody went looking. The ack must carry the REAL outcome.
//
// These tests pin the ack payload, not merely the absence of a panic.
// ============================================================================

// postureAckNewAgent builds an authenticated WebSocketAgent whose priority send
// channel is a plain buffered channel, so the ack can be read back without a
// live WebSocket connection.
func postureAckNewAgent() *WebSocketAgent {
	return &WebSocketAgent{
		config:         &GatewayClientConfig{AgentID: "posture-ack-test"},
		prioritySendCh: make(chan []byte, 8),
		authenticated:  true,
	}
}

// postureAckDrain reads the next message off the priority channel and asserts it
// is a posture_sync_ack, returning its Data payload.
func postureAckDrain(t *testing.T, w *WebSocketAgent) map[string]interface{} {
	t.Helper()
	select {
	case raw := <-w.prioritySendCh:
		var msg GatewayMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			t.Fatalf("unmarshal posture ack: %v", err)
		}
		if msg.Type != "posture_sync_ack" {
			t.Fatalf("expected posture_sync_ack, got %q", msg.Type)
		}
		return msg.Data
	default:
		t.Fatal("handlePostureSync sent no acknowledgement at all: " +
			"the gateway would wait forever for an answer that never comes")
		return nil
	}
}

// TestPostureSyncWithoutCollectorAcksFailure is the core pin: no collector means
// no posture was collected, and the ack must say so.
func TestPostureSyncWithoutCollectorAcksFailure(t *testing.T) {
	w := postureAckNewAgent()
	// postureCollector deliberately left nil: this agent collects nothing.

	w.handlePostureSync(GatewayMessage{})

	data := postureAckDrain(t, w)

	success, ok := data["success"].(bool)
	if !ok {
		t.Fatalf("ack has no boolean success field: %#v", data)
	}
	if success {
		t.Fatal("posture_sync acked SUCCESS with no posture collector running: " +
			"no posture was collected, so this ack is a lie the gateway will believe")
	}

	errMsg, _ := data["error"].(string)
	if errMsg == "" {
		t.Fatal("a failed posture_sync must carry a caller-visible error explaining " +
			"that nothing was collected")
	}
	if !strings.Contains(errMsg, "collector") {
		t.Fatalf("the error must name the reason (no posture collector), got: %q", errMsg)
	}
}

// TestPostureSyncAckIsAddressedToThisAgent guards the ack routing: an ack that
// does not identify its agent cannot be attributed to the failing agent.
func TestPostureSyncAckIsAddressedToThisAgent(t *testing.T) {
	w := postureAckNewAgent()

	w.handlePostureSync(GatewayMessage{})

	select {
	case raw := <-w.prioritySendCh:
		var msg GatewayMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			t.Fatalf("unmarshal posture ack: %v", err)
		}
		if msg.AgentID != "posture-ack-test" {
			t.Fatalf("ack must identify the agent it speaks for, got %q", msg.AgentID)
		}
	default:
		t.Fatal("no posture_sync_ack was sent")
	}
}

// TestPostureSyncFailureAckSurvivesUnauthenticatedSend documents the boundary:
// when the agent cannot even deliver the ack, it must not panic and must not
// silently convert the failure into a success somewhere upstream. There is no
// connection here, so nothing is enqueued -- but the handler must still run to
// completion and report the send failure through its own logging path.
func TestPostureSyncFailureAckSurvivesUnauthenticatedSend(t *testing.T) {
	w := &WebSocketAgent{
		config:         &GatewayClientConfig{AgentID: "posture-ack-test"},
		prioritySendCh: make(chan []byte, 1),
		authenticated:  false, // SendMessage will refuse
	}

	w.handlePostureSync(GatewayMessage{})

	// Nothing may be enqueued: SendMessage rejects before touching the channel.
	select {
	case raw := <-w.prioritySendCh:
		t.Fatalf("unauthenticated agent must not enqueue an ack, got %s", string(raw))
	default:
	}
}
