package main

import (
	"os/exec"
	"testing"
)

// Tests for cmd/agent/websocket_agent_handlers.go

// ---------------------------------------------------------------------------
// handleHeartbeat (PURE) - intentionally a no-op, just verify it never panics
// ---------------------------------------------------------------------------

func TestAG1WebsAgenHand_handleHeartbeat_NoOp(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{}
	w.handleHeartbeat(GatewayMessage{Type: "heartbeat"})
}

// ---------------------------------------------------------------------------
// handleSystemConfig (PURE) - swap execCommand to a no-op so
// applyDNSEnforcement's teardown path (mode defaults to "off"/"") never
// touches real iptables/ipset state.
// ---------------------------------------------------------------------------

func TestAG1WebsAgenHand_handleSystemConfig_AppliesRuntimeConfig(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		// #nosec G204 -- constant, no-op success stub
		return exec.Command("true")
	}

	w := &WebSocketAgent{}
	msg := GatewayMessage{Data: map[string]interface{}{
		"metrics_collection_interval": "5s",
		"vpn_monitor_interval":        "not-a-duration", // invalid -> falls back to default
		"overlay_veth_base_subnet":    "10.223.0.0/16",
		"overlay_veth_prefix_length":  float64(30),
		"dns_networks":                []interface{}{"10.50.0.0/16", 123},
		"dns_enforcement_mode":        "",
	}}

	w.handleSystemConfig(msg)

	if w.runtimeConfig == nil {
		t.Fatal("expected runtimeConfig to be initialized")
	}
	base, _ := GetOverlayNetworkConfig()
	if base != "10.223.0.0/16" {
		t.Errorf("expected overlay base subnet applied, got %s", base)
	}
	networks := w.GetDNSNetworks()
	if len(networks) != 1 || networks[0] != "10.50.0.0/16" {
		t.Errorf("expected dns_networks filtered to valid strings, got %v", networks)
	}
}

// ---------------------------------------------------------------------------
// rebuildAllOverlayNamespaces (PURE) - nil overlayState short-circuit
// ---------------------------------------------------------------------------

func TestAG1WebsAgenHand_rebuildAllOverlayNamespaces_NoOverlayState(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{}
	w.rebuildAllOverlayNamespaces("10.224.0.0/16", 30)

	base, prefix := GetOverlayNetworkConfig()
	if base != "10.224.0.0/16" || prefix != 30 {
		t.Errorf("expected global overlay config updated even with nil overlayState, got %s/%d", base, prefix)
	}
}
