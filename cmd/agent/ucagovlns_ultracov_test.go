package main

import (
	"strings"
	"testing"
)

// ============================================================================
// Coverage tests for cmd/agent/websocket_agent_overlay_namespace.go
//
// Scope: the cleanly-testable surface of this file — the pure validator
// isValidNamespaceName and the pre-system validation/early-return branches of
// the overlay namespace command handlers. Every handler asserted here returns a
// CommandResult BEFORE any execCommand/netns/root system call is reached, so a
// zero-value *WebSocketAgent is sufficient and no command runner is injected.
// System-bound paths (veth/netns creation, wg-quick, iptables) are intentionally
// NOT exercised.
// ============================================================================

// UcAgOvlNsExpectFail asserts a handler returned a failure with a substring.
func UcAgOvlNsExpectFail(t *testing.T, name string, res *CommandResult, wantSub string) {
	t.Helper()
	if res == nil {
		t.Fatalf("%s: nil CommandResult", name)
	}
	if res.Success {
		t.Fatalf("%s: expected Success=false, got true (result=%v)", name, res.Result)
	}
	if wantSub != "" && !strings.Contains(res.Error, wantSub) {
		t.Fatalf("%s: expected error containing %q, got %q", name, wantSub, res.Error)
	}
}

// TestUcAgOvlNsIsValidNamespaceName exercises the pure name validator.
func TestUcAgOvlNsIsValidNamespaceName(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"simple lowercase", "peer1", true},
		{"uppercase allowed", "PeerName", true},
		{"digits", "12345", true},
		{"hyphen allowed", "peer-name", true},
		{"underscore allowed", "peer_name", true},
		{"mixed allowed", "Peer_1-A", true},
		{"single char", "a", true},
		{"empty rejected", "", false},
		{"space rejected", "peer name", false},
		{"dot rejected", "peer.name", false},
		{"slash rejected", "peer/name", false},
		{"colon rejected", "peer:name", false},
		{"at sign rejected", "peer@name", false},
		{"unicode rejected", "peerü", false},
		{"newline rejected", "peer\nname", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidNamespaceName(tt.input); got != tt.want {
				t.Errorf("isValidNamespaceName(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

// TestUcAgOvlNsIsValidNamespaceNameLength verifies the 1..64 length bounds.
func TestUcAgOvlNsIsValidNamespaceNameLength(t *testing.T) {
	if !isValidNamespaceName(strings.Repeat("a", 64)) {
		t.Errorf("expected 64-char name to be valid")
	}
	if isValidNamespaceName(strings.Repeat("a", 65)) {
		t.Errorf("expected 65-char name to be rejected")
	}
	if !isValidNamespaceName(strings.Repeat("a", 1)) {
		t.Errorf("expected 1-char name to be valid")
	}
}

// TestUcAgOvlNsCreateValidation covers overlayNamespaceCreateCommand early returns.
func TestUcAgOvlNsCreateValidation(t *testing.T) {
	w := &WebSocketAgent{}

	UcAgOvlNsExpectFail(t, "missing peer_name",
		w.overlayNamespaceCreateCommand(map[string]interface{}{"peer_id": float64(5)}),
		"peer_name required")

	UcAgOvlNsExpectFail(t, "missing peer_id",
		w.overlayNamespaceCreateCommand(map[string]interface{}{"peer_name": "good"}),
		"peer_id required")

	UcAgOvlNsExpectFail(t, "invalid peer_name",
		w.overlayNamespaceCreateCommand(map[string]interface{}{"peer_name": "bad name", "peer_id": float64(5)}),
		"invalid peer_name")
}

// TestUcAgOvlNsSetupRoutingValidation covers overlayNamespaceSetupRoutingCommand early returns.
func TestUcAgOvlNsSetupRoutingValidation(t *testing.T) {
	w := &WebSocketAgent{}

	UcAgOvlNsExpectFail(t, "missing peer_name",
		w.overlayNamespaceSetupRoutingCommand(map[string]interface{}{"peer_id": float64(5)}),
		"peer_name required")

	UcAgOvlNsExpectFail(t, "missing peer_id",
		w.overlayNamespaceSetupRoutingCommand(map[string]interface{}{"peer_name": "good"}),
		"peer_id required")
}

// TestUcAgOvlNsStartWireguardValidation covers overlayNamespaceStartWireguardCommand early return.
func TestUcAgOvlNsStartWireguardValidation(t *testing.T) {
	w := &WebSocketAgent{}
	UcAgOvlNsExpectFail(t, "missing peer_name",
		w.overlayNamespaceStartWireguardCommand(map[string]interface{}{"peer_id": float64(5)}),
		"peer_name required")
}

// TestUcAgOvlNsStopWireguardValidation covers overlayNamespaceStopWireguardCommand early return.
func TestUcAgOvlNsStopWireguardValidation(t *testing.T) {
	w := &WebSocketAgent{}
	UcAgOvlNsExpectFail(t, "missing peer_name",
		w.overlayNamespaceStopWireguardCommand(map[string]interface{}{}),
		"peer_name required")
}

// TestUcAgOvlNsDeleteValidation covers overlayNamespaceDeleteCommand early returns.
func TestUcAgOvlNsDeleteValidation(t *testing.T) {
	w := &WebSocketAgent{}

	UcAgOvlNsExpectFail(t, "missing peer_name",
		w.overlayNamespaceDeleteCommand(map[string]interface{}{"peer_id": float64(5)}),
		"peer_name required")

	UcAgOvlNsExpectFail(t, "missing peer_id",
		w.overlayNamespaceDeleteCommand(map[string]interface{}{"peer_name": "good"}),
		"peer_id required")
}

// TestUcAgOvlNsStatusValidation covers overlayNamespaceStatusCommand early return.
func TestUcAgOvlNsStatusValidation(t *testing.T) {
	w := &WebSocketAgent{}
	UcAgOvlNsExpectFail(t, "missing peer_name",
		w.overlayNamespaceStatusCommand(map[string]interface{}{}),
		"peer_name required")
}

// TestUcAgOvlNsActivateValidation covers overlayNamespaceActivateCommand early returns.
func TestUcAgOvlNsActivateValidation(t *testing.T) {
	w := &WebSocketAgent{}

	UcAgOvlNsExpectFail(t, "missing peer_name and config",
		w.overlayNamespaceActivateCommand(map[string]interface{}{}),
		"peer_name and config_content required")

	UcAgOvlNsExpectFail(t, "missing config_content",
		w.overlayNamespaceActivateCommand(map[string]interface{}{"peer_name": "good"}),
		"peer_name and config_content required")

	UcAgOvlNsExpectFail(t, "invalid peer_name",
		w.overlayNamespaceActivateCommand(map[string]interface{}{
			"peer_name":      "bad name",
			"config_content": "[Interface]\n",
		}),
		"invalid peer_name")
}

// TestUcAgOvlNsDeactivateValidation covers overlayNamespaceDeactivateCommand early return.
func TestUcAgOvlNsDeactivateValidation(t *testing.T) {
	w := &WebSocketAgent{}
	UcAgOvlNsExpectFail(t, "missing peer_name",
		w.overlayNamespaceDeactivateCommand(map[string]interface{}{"remove_autostart": true}),
		"peer_name required")
}
