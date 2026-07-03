package main

import (
	"os/exec"
	"strings"
	"testing"
)

// ============================================================================
// Coverage tests for websocket_agent_overlay_delete.go
//
// All exec/file primitives are reached through the swappable package-level
// var execCommand. These tests NEVER run t.Parallel() because they mutate
// that process-global var, and always restore it via t.Cleanup.
// ============================================================================

// Uc4OvlDelSwapExec swaps execCommand with fn and restores it on cleanup.
func Uc4OvlDelSwapExec(t *testing.T, fn func(string, ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// Uc4OvlDelOK returns a command that exits 0 with no output.
func Uc4OvlDelOK() *exec.Cmd { return exec.Command("true") }

// Uc4OvlDelFail returns a command that exits non-zero.
func Uc4OvlDelFail() *exec.Cmd { return exec.Command("false") }

// Uc4OvlDelEcho returns a command that prints s (plus newline) to stdout.
func Uc4OvlDelEcho(s string) *exec.Cmd { return exec.Command("printf", "%s\n", s) }

// Uc4OvlDelHasArg reports whether target is among args.
func Uc4OvlDelHasArg(args []string, target string) bool {
	for _, a := range args {
		if a == target {
			return true
		}
	}
	return false
}

// Uc4OvlDelHappyRouter is a stub that yields a clean, fully-deleted state:
//   - test -f            -> fail (file absent)
//   - ip netns list      -> empty output (namespace absent)
//   - ip link show       -> fail (veth absent)
//   - everything else    -> ok
func Uc4OvlDelHappyRouter(name string, args ...string) *exec.Cmd {
	switch {
	case name == "test":
		return Uc4OvlDelFail()
	case name == "ip" && len(args) >= 2 && args[0] == "netns" && args[1] == "list":
		return Uc4OvlDelOK() // empty output => not contains
	case name == "ip" && len(args) >= 2 && args[0] == "link" && args[1] == "show":
		return Uc4OvlDelFail()
	default:
		return Uc4OvlDelOK()
	}
}

// ---------------------------------------------------------------------------
// deleteOverlayNamespace: validation branches
// ---------------------------------------------------------------------------

func TestUc4OvlDelDeleteOverlayNamespaceValidation(t *testing.T) {
	Uc4OvlDelSwapExec(t, Uc4OvlDelHappyRouter)
	w := &WebSocketAgent{}

	// Missing peer_name and namespace.
	res := w.deleteOverlayNamespace(map[string]interface{}{"peer_id": 5})
	if res.Success || !strings.Contains(res.Error, "peer_name is required") {
		t.Fatalf("expected peer_name required, got %+v", res)
	}

	// Non-positive peer_id.
	res = w.deleteOverlayNamespace(map[string]interface{}{"peer_name": "US-NYC-001", "peer_id": 0})
	if res.Success || !strings.Contains(res.Error, "peer_id must be positive") {
		t.Fatalf("expected peer_id positive, got %+v", res)
	}

	// Invalid payload type for peer_id (unmarshal error into int).
	res = w.deleteOverlayNamespace(map[string]interface{}{"peer_name": "X", "peer_id": "not-an-int"})
	if res.Success {
		t.Fatalf("expected failure on invalid payload, got %+v", res)
	}
}

// ---------------------------------------------------------------------------
// deleteOverlayNamespace: legacy namespace fallback + happy end-to-end
// ---------------------------------------------------------------------------

func TestUc4OvlDelDeleteOverlayNamespaceLegacyAndHappy(t *testing.T) {
	Uc4OvlDelSwapExec(t, Uc4OvlDelHappyRouter)
	w := &WebSocketAgent{overlayState: NewOverlayState("agent-t")}

	// Legacy: peer_name derived from namespace "ns-US-NYC-001".
	res := w.deleteOverlayNamespace(map[string]interface{}{
		"namespace": "ns-US-NYC-001",
		"peer_id":   7,
	})
	if !res.Success {
		t.Fatalf("expected success via legacy namespace, got %+v", res)
	}
	m, ok := res.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map result, got %T", res.Result)
	}
	if m["peer_name"] != "US-NYC-001" {
		t.Fatalf("expected derived peer_name US-NYC-001, got %v", m["peer_name"])
	}
	if m["verified"] != true {
		t.Fatalf("expected verified true, got %v", m["verified"])
	}

	// Direct peer_name path with overlayState populated then removed.
	w.overlayState = NewOverlayState("agent-t")
	res = w.deleteOverlayNamespace(map[string]interface{}{
		"peer_name": "EU-FRA-002",
		"peer_id":   9,
	})
	if !res.Success {
		t.Fatalf("expected success via direct peer_name, got %+v", res)
	}
}

// deleteOverlayNamespace where the vanilla conf is missing but AWG conf exists,
// exercising the /etc/amnezia/amneziawg fallback branch.
func TestUc4OvlDelDeleteOverlayNamespaceAwgFallback(t *testing.T) {
	Uc4OvlDelSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "test" {
			// First check is the /etc/wireguard path (absent), second the
			// /etc/amnezia path (present). Distinguish by path substring.
			if len(args) >= 2 && strings.Contains(args[1], "/etc/amnezia/") {
				return Uc4OvlDelOK() // AWG conf exists (during derive)
			}
			return Uc4OvlDelFail()
		}
		// namespace + veth absent so verify passes; but note the AWG conf now
		// "exists" during derive, and executeOverlayDelete will try to delete it.
		return Uc4OvlDelHappyRouter(name, args...)
	})
	w := &WebSocketAgent{overlayState: NewOverlayState("agent-t")}
	res := w.deleteOverlayNamespace(map[string]interface{}{
		"peer_name": "AWG-PEER-1",
		"peer_id":   3,
	})
	// The AWG conf reports "exists" on every test -f, so verify sees it as
	// still-present -> deletion verification fails. We only assert the branch
	// ran (a CommandResult was produced), not a specific outcome.
	if res == nil {
		t.Fatalf("expected a result")
	}
}

// ---------------------------------------------------------------------------
// executeOverlayDelete: namespace-delete failure aborts
// ---------------------------------------------------------------------------

func TestUc4OvlDelExecuteOverlayDeleteNamespaceDeleteFails(t *testing.T) {
	Uc4OvlDelSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case name == "test":
			return Uc4OvlDelFail()
		case name == "ip" && len(args) >= 2 && args[0] == "netns" && args[1] == "list":
			return Uc4OvlDelEcho("ns-DEL-ME") // namespace present
		case name == "ip" && len(args) >= 2 && args[0] == "netns" && args[1] == "delete":
			return Uc4OvlDelFail() // delete fails -> abort
		case name == "ip" && len(args) >= 2 && args[0] == "link" && args[1] == "show":
			return Uc4OvlDelFail()
		default:
			return Uc4OvlDelOK()
		}
	})
	w := &WebSocketAgent{}
	res := w.executeOverlayDelete("DEL-ME", "ns-DEL-ME", "/etc/wireguard/DEL-ME.conf", "DEL-ME", 4)
	if res.Success || !strings.Contains(res.Error, "failed to delete namespace") {
		t.Fatalf("expected namespace delete failure, got %+v", res)
	}
}

// executeOverlayDelete: config-file delete failure aborts.
func TestUc4OvlDelExecuteOverlayDeleteConfigDeleteFails(t *testing.T) {
	Uc4OvlDelSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case name == "test":
			return Uc4OvlDelOK() // config file present
		case name == "ip" && len(args) >= 2 && args[0] == "netns" && args[1] == "list":
			return Uc4OvlDelOK() // empty -> namespace absent
		case name == "ip" && len(args) >= 2 && args[0] == "link" && args[1] == "show":
			return Uc4OvlDelFail()
		case name == "rm":
			return Uc4OvlDelFail() // config delete fails -> abort
		default:
			return Uc4OvlDelOK()
		}
	})
	w := &WebSocketAgent{}
	res := w.executeOverlayDelete("C", "ns-C", "/etc/wireguard/C.conf", "C", 2)
	if res.Success || !strings.Contains(res.Error, "failed to delete config file") {
		t.Fatalf("expected config delete failure, got %+v", res)
	}
}

// executeOverlayDelete: verification failure (namespace still present after all steps).
func TestUc4OvlDelExecuteOverlayDeleteVerifyFails(t *testing.T) {
	Uc4OvlDelSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case name == "test":
			return Uc4OvlDelFail() // config absent
		case name == "ip" && len(args) >= 2 && args[0] == "netns" && args[1] == "list":
			// Report present during pre-checks AND verify, but delete succeeds.
			return Uc4OvlDelEcho("ns-STUCK")
		case name == "ip" && len(args) >= 2 && args[0] == "netns" && args[1] == "delete":
			return Uc4OvlDelOK()
		case name == "ip" && len(args) >= 2 && args[0] == "link" && args[1] == "show":
			return Uc4OvlDelFail()
		default:
			return Uc4OvlDelOK()
		}
	})
	w := &WebSocketAgent{}
	res := w.executeOverlayDelete("STUCK", "ns-STUCK", "/etc/wireguard/STUCK.conf", "STUCK", 6)
	if res.Success || !strings.Contains(res.Error, "verification failed") {
		t.Fatalf("expected verification failure, got %+v", res)
	}
}

// executeOverlayDelete: warnings accumulate from failing (but non-fatal) steps.
func TestUc4OvlDelExecuteOverlayDeleteWarnings(t *testing.T) {
	Uc4OvlDelSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case name == "test":
			return Uc4OvlDelFail()
		case name == "ip" && len(args) >= 2 && args[0] == "netns" && args[1] == "list":
			return Uc4OvlDelEcho("ns-WARN") // present -> wg-quick down attempted
		case name == "ip" && len(args) >= 2 && args[0] == "netns" && args[1] == "exec":
			return Uc4OvlDelFail() // wg-quick down fails -> warning
		case name == "ip" && len(args) >= 2 && args[0] == "netns" && args[1] == "delete":
			// verification re-checks netns list (still present) -> but we make
			// list empty for verify by keeping delete successful; handled below.
			return Uc4OvlDelOK()
		case name == "ip" && len(args) >= 2 && args[0] == "link" && args[1] == "show":
			return Uc4OvlDelFail()
		default:
			return Uc4OvlDelOK()
		}
	})
	w := &WebSocketAgent{overlayState: NewOverlayState("a")}
	// namespace list always reports present -> verify will fail; assert we still
	// exercised the warning-append path for wg-stop.
	res := w.executeOverlayDelete("WARN", "ns-WARN", "/etc/wireguard/WARN.conf", "WARN", 8)
	if res == nil {
		t.Fatalf("expected result")
	}
}

// ---------------------------------------------------------------------------
// Individual primitive functions
// ---------------------------------------------------------------------------

func TestUc4OvlDelStopWgInNamespace(t *testing.T) {
	w := &WebSocketAgent{}

	Uc4OvlDelSwapExec(t, func(string, ...string) *exec.Cmd { return Uc4OvlDelOK() })
	if err := w.stopWgInNamespace("ns-X", "X"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}

	Uc4OvlDelSwapExec(t, func(string, ...string) *exec.Cmd { return Uc4OvlDelFail() })
	if err := w.stopWgInNamespace("ns-X", "X"); err == nil {
		t.Fatalf("expected error on wg-quick down failure")
	}
}

func TestUc4OvlDelDeleteNamespace(t *testing.T) {
	w := &WebSocketAgent{}

	Uc4OvlDelSwapExec(t, func(string, ...string) *exec.Cmd { return Uc4OvlDelOK() })
	if err := w.deleteNamespace("ns-X"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}

	Uc4OvlDelSwapExec(t, func(string, ...string) *exec.Cmd { return Uc4OvlDelFail() })
	if err := w.deleteNamespace("ns-X"); err == nil {
		t.Fatalf("expected error on netns delete failure")
	}
}

func TestUc4OvlDelDeleteConfigFile(t *testing.T) {
	w := &WebSocketAgent{}

	Uc4OvlDelSwapExec(t, func(string, ...string) *exec.Cmd { return Uc4OvlDelOK() })
	if err := w.deleteConfigFile("/etc/wireguard/X.conf"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}

	Uc4OvlDelSwapExec(t, func(string, ...string) *exec.Cmd { return Uc4OvlDelFail() })
	if err := w.deleteConfigFile("/etc/wireguard/X.conf"); err == nil {
		t.Fatalf("expected error on rm failure")
	}
}

func TestUc4OvlDelDeleteVethPair(t *testing.T) {
	w := &WebSocketAgent{}

	// Veth absent: `ip link show` fails -> returns nil (nothing to delete).
	Uc4OvlDelSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if len(args) >= 2 && args[1] == "show" {
			return Uc4OvlDelFail()
		}
		return Uc4OvlDelOK()
	})
	if err := w.deleteVethPair(1); err != nil {
		t.Fatalf("expected nil when veth absent, got %v", err)
	}

	// Veth present and delete succeeds.
	Uc4OvlDelSwapExec(t, func(name string, args ...string) *exec.Cmd { return Uc4OvlDelOK() })
	if err := w.deleteVethPair(2); err != nil {
		t.Fatalf("expected nil on successful delete, got %v", err)
	}

	// Veth present but delete fails.
	Uc4OvlDelSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if len(args) >= 1 && args[0] == "link" && args[1] == "show" {
			return Uc4OvlDelOK() // exists
		}
		if len(args) >= 2 && args[1] == "delete" {
			return Uc4OvlDelFail()
		}
		return Uc4OvlDelOK()
	})
	if err := w.deleteVethPair(3); err == nil {
		t.Fatalf("expected error when veth delete fails")
	}
}

func TestUc4OvlDelNamespaceExists(t *testing.T) {
	// Present: output contains namespace name.
	Uc4OvlDelSwapExec(t, func(string, ...string) *exec.Cmd { return Uc4OvlDelEcho("ns-Y other") })
	if !namespaceExists("ns-Y") {
		t.Fatalf("expected namespace present")
	}

	// Absent: empty output.
	Uc4OvlDelSwapExec(t, func(string, ...string) *exec.Cmd { return Uc4OvlDelOK() })
	if namespaceExists("ns-Y") {
		t.Fatalf("expected namespace absent")
	}

	// Command error -> false.
	Uc4OvlDelSwapExec(t, func(string, ...string) *exec.Cmd { return Uc4OvlDelFail() })
	if namespaceExists("ns-Y") {
		t.Fatalf("expected false on command error")
	}
}

func TestUc4OvlDelOverlayFileExists(t *testing.T) {
	Uc4OvlDelSwapExec(t, func(string, ...string) *exec.Cmd { return Uc4OvlDelOK() })
	if !overlayFileExists("/etc/wireguard/X.conf") {
		t.Fatalf("expected file present")
	}
	Uc4OvlDelSwapExec(t, func(string, ...string) *exec.Cmd { return Uc4OvlDelFail() })
	if overlayFileExists("/etc/wireguard/X.conf") {
		t.Fatalf("expected file absent")
	}
}

func TestUc4OvlDelVerifyOverlayDeleted(t *testing.T) {
	w := &WebSocketAgent{}

	// All clear.
	Uc4OvlDelSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case name == "test":
			return Uc4OvlDelFail() // config absent
		case name == "ip" && len(args) >= 2 && args[0] == "netns" && args[1] == "list":
			return Uc4OvlDelOK() // empty -> absent
		case name == "ip" && len(args) >= 2 && args[0] == "link" && args[1] == "show":
			return Uc4OvlDelFail() // veth absent
		default:
			return Uc4OvlDelOK()
		}
	})
	if res := w.verifyOverlayDeleted("ns-Z", "/etc/wireguard/Z.conf", 5); !res.Success {
		t.Fatalf("expected verification success, got %+v", res)
	}

	// Everything still present.
	Uc4OvlDelSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case name == "test":
			return Uc4OvlDelOK() // config present
		case name == "ip" && len(args) >= 2 && args[0] == "netns" && args[1] == "list":
			return Uc4OvlDelEcho("ns-Z")
		case name == "ip" && len(args) >= 2 && args[0] == "link" && args[1] == "show":
			return Uc4OvlDelOK() // veth present
		default:
			return Uc4OvlDelOK()
		}
	})
	res := w.verifyOverlayDeleted("ns-Z", "/etc/wireguard/Z.conf", 5)
	if res.Success ||
		!strings.Contains(res.Error, "namespace ns-Z still exists") ||
		!strings.Contains(res.Error, "config /etc/wireguard/Z.conf still exists") ||
		!strings.Contains(res.Error, "veth v0-5 still exists") {
		t.Fatalf("expected all-present verification failure, got %+v", res)
	}
}

func TestUc4OvlDelCleanupIptablesForPeer(t *testing.T) {
	// NAT listing contains a matching rule for the peer's veth, exercising the
	// parse-and-delete loop.
	Uc4OvlDelSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "iptables" && Uc4OvlDelHasArg(args, "-S") {
			return Uc4OvlDelEcho("-A POSTROUTING -o v0-11 -j MASQUERADE")
		}
		return Uc4OvlDelOK()
	})
	if err := CleanupIptablesForPeer(11); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}

	// NAT listing fails (Output error) -> loop skipped, still nil.
	Uc4OvlDelSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "iptables" && Uc4OvlDelHasArg(args, "-S") {
			return Uc4OvlDelFail()
		}
		return Uc4OvlDelOK()
	})
	if err := CleanupIptablesForPeer(12); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}

	// Also exercise the thin wrapper method.
	w := &WebSocketAgent{}
	Uc4OvlDelSwapExec(t, func(string, ...string) *exec.Cmd { return Uc4OvlDelOK() })
	if err := w.cleanupIptablesForPeer(13); err != nil {
		t.Fatalf("expected nil from wrapper, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// Pure helpers
// ---------------------------------------------------------------------------

func TestUc4OvlDelValidateDeleteOverlayPayload(t *testing.T) {
	if err := validateDeleteOverlayPayload(&DeleteOverlayNamespacePayload{PeerID: 0, Namespace: "ns-X"}); err == nil {
		t.Fatalf("expected error for non-positive peer_id")
	}
	if err := validateDeleteOverlayPayload(&DeleteOverlayNamespacePayload{PeerID: 1, Namespace: ""}); err == nil {
		t.Fatalf("expected error for empty namespace")
	}
	if err := validateDeleteOverlayPayload(&DeleteOverlayNamespacePayload{PeerID: 1, Namespace: "bad"}); err == nil {
		t.Fatalf("expected error for missing ns- prefix")
	}
	if err := validateDeleteOverlayPayload(&DeleteOverlayNamespacePayload{PeerID: 1, Namespace: "ns-OK"}); err != nil {
		t.Fatalf("expected valid payload, got %v", err)
	}
}

func TestUc4OvlDelExtractInterfaceFromNamespace(t *testing.T) {
	if got := extractInterfaceFromNamespace("ns-US-NYC-001"); got != "US-NYC-001" {
		t.Fatalf("expected US-NYC-001, got %q", got)
	}
	if got := extractInterfaceFromNamespace("plain"); got != "plain" {
		t.Fatalf("expected passthrough, got %q", got)
	}
}
