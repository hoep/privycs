package main

import (
	"testing"
	"time"
)

// One malformed message must not end the gateway, and the messages after it
// must still be handled.
func TestAPanicInOneMessageIsContained(t *testing.T) {
	after := false
	safelyHandle("a", "broken", func() { var m map[string]interface{}; m["x"] = 1 })
	safelyHandle("a", "fine", func() { after = true })
	if !after {
		t.Fatal("the next message was not handled")
	}
}

// These messages used to panic: no data at all, and a key shorter than the
// part that is logged.
func TestMalformedMessagesDoNotPanic(t *testing.T) {
	g := &Gateway{
		config:                  &GatewayConfig{MetricsWriteBuffer: 100},
		peerConnectionStates:    map[string]bool{},
		pendingPeerStateChanges: map[string]*PendingPeerStateChange{},
		startupTime:             time.Now(),
		startupGracePeriod:      time.Hour,
	}
	agent := NewAgentConnection(nil, "192.0.2.1:1")
	agent.ID = "a"
	g.handleAgentMetrics(agent, GatewayMessage{Type: "metrics"})
	g.handlePeerStateChangeWithDebounce("abc", "", "", "wg0", "a", "", nil, true)
	if got := shortKey("abc"); got != "abc" {
		t.Fatalf("shortKey = %q", got)
	}
}

// A client whose routing command failed must be set up again on its next report.
func TestFailedRoutingIsNotRemembered(t *testing.T) {
	d := appliedRoutingDecision{AgentID: "a", ExitProtocol: "wireguard", ExitID: 1}
	keys := []string{"wg:990001", "ipsec:990002", "wg:990003"}
	for _, k := range keys {
		globalOverlayAppliedState.matchesAndApply(k, d)
		defer globalOverlayAppliedState.invalidate(k)
	}
	forgetAppliedRouting([]map[string]interface{}{
		{"command": "setup_overlay_client_routing", "args": map[string]interface{}{"client_peer_id": 990001}},
		{"command": "setup_ipsec_overlay_client_routing", "args": map[string]interface{}{"connection_id": 990002}},
		{"command": "update_peer_bypass_networks", "args": map[string]interface{}{"peer_id": 990003}},
	})
	for i, want := range []bool{false, false, true} {
		if got := globalOverlayAppliedState.matchesAndApply(keys[i], d); got != want {
			t.Errorf("%s remembered = %v, want %v", keys[i], got, want)
		}
	}
}
