package main

import (
	"encoding/json"
	"testing"
)

// This file adds GREEN coverage for the cleanly reachable surface of
// websocket_agent_killswitch.go.
//
// Almost every function in that file (handleKillSwitchEnable/Disable/Update,
// ensureKillSwitchChain, applyKillSwitchRules[Fallback], removeKillSwitchRules)
// shells out to iptables/iptables-restore via the GLOBAL execCommand() helper.
// Those calls are not dependency-injected, require root + a live netfilter
// stack, and mutate the real system firewall, so they are intentionally NOT
// exercised here.
//
// sendKillSwitchResponse, by contrast, is pure message construction: it enqueues
// a GatewayMessage onto the buffered prioritySendCh (via sendMessage) with no I/O
// or exec. We build the WebSocketAgent as a bare struct literal with only that
// channel populated and assert on the enqueued JSON.

// ucAgKillswDecode reads one frame from the agent's priority send channel and
// decodes it into a GatewayMessage. It fails the test if no frame is queued.
func ucAgKillswDecode(t *testing.T, w *WebSocketAgent) GatewayMessage {
	t.Helper()
	select {
	case raw := <-w.prioritySendCh:
		var msg GatewayMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			t.Fatalf("enqueued frame is not valid JSON: %v (raw=%q)", err, string(raw))
		}
		return msg
	default:
		t.Fatal("expected a message on prioritySendCh, got none")
		return GatewayMessage{}
	}
}

// TestUcAgKillswSendResponseContent verifies sendKillSwitchResponse enqueues a
// single "killswitch_status" message carrying the given status and message.
func TestUcAgKillswSendResponseContent(t *testing.T) {
	cases := []struct {
		name    string
		status  string
		message string
	}{
		{"enabled", "enabled", "Kill switch enabled"},
		{"disabled", "disabled", "Kill switch disabled"},
		{"error", "error", "Failed to enable kill switch: boom"},
		{"not_active", "not_active", "Kill switch is not currently active"},
		{"empty_message", "enabled", ""},
		{"empty_status", "", "no status"},
		{"both_empty", "", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := &WebSocketAgent{prioritySendCh: make(chan []byte, 4)}

			w.sendKillSwitchResponse(tc.status, tc.message)

			// Exactly one frame must be queued.
			if got := len(w.prioritySendCh); got != 1 {
				t.Fatalf("expected exactly 1 queued frame, got %d", got)
			}

			msg := ucAgKillswDecode(t, w)

			if msg.Type != "killswitch_status" {
				t.Errorf("Type = %q, want %q", msg.Type, "killswitch_status")
			}
			if msg.Data == nil {
				t.Fatal("Data is nil, want status+message keys")
			}
			if got, _ := msg.Data["status"].(string); got != tc.status {
				t.Errorf("Data[status] = %q, want %q", got, tc.status)
			}
			if got, _ := msg.Data["message"].(string); got != tc.message {
				t.Errorf("Data[message] = %q, want %q", got, tc.message)
			}
		})
	}
}

// TestUcAgKillswSendResponseChannelFull verifies that when the priority send
// channel is already full, sendKillSwitchResponse swallows the underlying
// sendMessage error, does not panic, and does not block (sendMessage uses a
// non-blocking select with a default branch).
func TestUcAgKillswSendResponseChannelFull(t *testing.T) {
	w := &WebSocketAgent{prioritySendCh: make(chan []byte, 1)}
	// Pre-fill the single-slot buffer so the next enqueue would block.
	w.prioritySendCh <- []byte("occupied")

	done := make(chan struct{})
	go func() {
		// Must return promptly instead of blocking; error is intentionally
		// ignored inside sendKillSwitchResponse.
		w.sendKillSwitchResponse("error", "dropped")
		close(done)
	}()

	select {
	case <-done:
		// good: returned without blocking
	default:
		// The goroutine ran synchronously above in practice; give it a direct
		// check without a timer since sendMessage never blocks.
		<-done
	}

	// The pre-existing occupant must still be the only queued frame; the
	// dropped response must not have overwritten or been appended.
	if got := len(w.prioritySendCh); got != 1 {
		t.Fatalf("expected buffer to still hold exactly the 1 pre-filled frame, got %d", got)
	}
	if raw := <-w.prioritySendCh; string(raw) != "occupied" {
		t.Errorf("unexpected frame in buffer: %q", string(raw))
	}
}

// TestUcAgKillswChainConstant is a lightweight guard on the chain name constant
// used to build every iptables rule in the file. A silent rename would break
// the enable/disable symmetry (create vs. delete target the same chain name).
func TestUcAgKillswChainConstant(t *testing.T) {
	if privycsKillSwitchChain != "PRIVYCS-KILLSWITCH" {
		t.Errorf("privycsKillSwitchChain = %q, want %q", privycsKillSwitchChain, "PRIVYCS-KILLSWITCH")
	}
}
