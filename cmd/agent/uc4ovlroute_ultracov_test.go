package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// ============================================================================
// Coverage for cmd/agent/websocket_agent_overlay_routing.go
//
// All identifiers are prefixed "Uc4OvlRoute" to avoid clashing with the many
// other *_ultracov_test.go helpers in package main. These tests swap the
// process-global exec/file primitives, so they MUST NOT run in parallel and
// MUST restore every swapped var via t.Cleanup.
// ============================================================================

// Uc4OvlRouteExecHandler decides which *exec.Cmd to return for a given invocation.
type Uc4OvlRouteExecHandler func(name string, args []string) *exec.Cmd

// Uc4OvlRouteOK returns a command that exits 0 and emits out on stdout.
func Uc4OvlRouteOK(out string) *exec.Cmd {
	return exec.Command("printf", "%s", out)
}

// Uc4OvlRouteFail returns a command that exits non-zero.
func Uc4OvlRouteFail() *exec.Cmd {
	return exec.Command("false")
}

// Uc4OvlRouteSwapExec swaps execCommand for the duration of the test.
func Uc4OvlRouteSwapExec(t *testing.T, h Uc4OvlRouteExecHandler) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return h(name, args)
	}
}

// Uc4OvlRouteSwapAppend swaps appendFileWithSudo for the duration of the test.
func Uc4OvlRouteSwapAppend(t *testing.T, fn func(path string, data []byte) error) {
	t.Helper()
	orig := appendFileWithSudo
	t.Cleanup(func() { appendFileWithSudo = orig })
	appendFileWithSudo = fn
}

// ---------------------------------------------------------------------------
// parseMultiHopArgs
// ---------------------------------------------------------------------------

func Uc4OvlRouteTestParseMultiHopArgs(t *testing.T) {
	w := &WebSocketAgent{}

	// Missing server_interface.
	if _, _, _, _, err := w.parseMultiHopArgs(map[string]interface{}{}); err == nil {
		t.Fatal("expected error for missing server_interface")
	}

	// Missing overlay_interface.
	_, _, _, _, err := w.parseMultiHopArgs(map[string]interface{}{
		"server_interface": "eth0",
	})
	if err == nil {
		t.Fatal("expected error for missing overlay_interface")
	}

	// Full success with NAT and routing config.
	si, oi, nat, rc, err := w.parseMultiHopArgs(map[string]interface{}{
		"server_interface":  "eth0",
		"overlay_interface": "wg0",
		"enable_nat":        true,
		"routing_config":    map[string]interface{}{"table_id": float64(100)},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if si != "eth0" || oi != "wg0" || !nat || rc == nil {
		t.Fatalf("unexpected parse result: %s %s %v %v", si, oi, nat, rc)
	}
}

// ---------------------------------------------------------------------------
// parseImportConfArgs
// ---------------------------------------------------------------------------

func Uc4OvlRouteTestParseImportConfArgs(t *testing.T) {
	w := &WebSocketAgent{}

	if _, _, _, err := w.parseImportConfArgs(map[string]interface{}{}); err == nil {
		t.Fatal("expected error for missing interface_name")
	}

	if _, _, _, err := w.parseImportConfArgs(map[string]interface{}{
		"interface_name": "wg0",
	}); err == nil {
		t.Fatal("expected error for missing config_content")
	}

	name, content, itype, err := w.parseImportConfArgs(map[string]interface{}{
		"interface_name": "wg0",
		"config_content": "[Interface]",
		"import_type":    "wireguard",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "wg0" || content != "[Interface]" || itype != "wireguard" {
		t.Fatalf("unexpected: %s %s %s", name, content, itype)
	}
}

// ---------------------------------------------------------------------------
// enableIPForwarding
// ---------------------------------------------------------------------------

func Uc4OvlRouteTestEnableIPForwarding(t *testing.T) {
	w := &WebSocketAgent{}

	// Both sysctl calls succeed.
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		return exec.Command("true")
	})
	if err := w.enableIPForwarding(); err != nil {
		t.Fatalf("expected success, got %v", err)
	}

	// IPv4 forwarding fails -> hard error.
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		if strings.Contains(strings.Join(args, " "), "net.ipv4.ip_forward") {
			return Uc4OvlRouteFail()
		}
		return exec.Command("true")
	})
	if err := w.enableIPForwarding(); err == nil {
		t.Fatal("expected error when IPv4 forwarding fails")
	}

	// IPv6 forwarding fails -> only a warning, still nil.
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		if strings.Contains(strings.Join(args, " "), "net.ipv6") {
			return Uc4OvlRouteFail()
		}
		return exec.Command("true")
	})
	if err := w.enableIPForwarding(); err != nil {
		t.Fatalf("IPv6 warning should not be fatal, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// setupNAT
// ---------------------------------------------------------------------------

func Uc4OvlRouteTestSetupNAT(t *testing.T) {
	w := &WebSocketAgent{}

	// Both succeed.
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		return exec.Command("true")
	})
	if err := w.setupNAT("wg0"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}

	// IPv4 (iptables) fails -> hard error.
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		if name == "iptables" {
			return Uc4OvlRouteFail()
		}
		return exec.Command("true")
	})
	if err := w.setupNAT("wg0"); err == nil {
		t.Fatal("expected error when iptables NAT fails")
	}

	// IPv6 (ip6tables) fails -> warning only, still nil.
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		if name == "ip6tables" {
			return Uc4OvlRouteFail()
		}
		return exec.Command("true")
	})
	if err := w.setupNAT("wg0"); err != nil {
		t.Fatalf("ip6tables warning should not be fatal, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// setupForwarding
// ---------------------------------------------------------------------------

func Uc4OvlRouteTestSetupForwarding(t *testing.T) {
	w := &WebSocketAgent{}

	// All succeed.
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		return exec.Command("true")
	})
	if err := w.setupForwarding("eth0", "wg0"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}

	// First iptables forward rule fails.
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		if name == "iptables" {
			return Uc4OvlRouteFail()
		}
		return exec.Command("true")
	})
	if err := w.setupForwarding("eth0", "wg0"); err == nil {
		t.Fatal("expected error when forward rule fails")
	}

	// Second iptables rule (return traffic) fails.
	count := 0
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		if Uc4OvlRouteContains(args, "-C") {
			return Uc4OvlRouteFail() // rule not present yet: appended (execAppendOnce)
		}
		if name == "iptables" {
			count++
			if count == 2 {
				return Uc4OvlRouteFail()
			}
		}
		return exec.Command("true")
	})
	if err := w.setupForwarding("eth0", "wg0"); err == nil {
		t.Fatal("expected error when return rule fails")
	}

	// IPv6 rules fail -> only debug logging, still nil.
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		if name == "ip6tables" {
			return Uc4OvlRouteFail()
		}
		return exec.Command("true")
	})
	if err := w.setupForwarding("eth0", "wg0"); err != nil {
		t.Fatalf("IPv6 failures should not be fatal, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// addRoutingTable
// ---------------------------------------------------------------------------

func Uc4OvlRouteTestAddRoutingTable(t *testing.T) {
	w := &WebSocketAgent{}

	// Invalid identifier is rejected before any file write.
	if err := w.addRoutingTable(100, "bad name;rm -rf"); err == nil {
		t.Fatal("expected error for invalid table name")
	}

	// Successful append.
	var appended []byte
	Uc4OvlRouteSwapAppend(t, func(path string, data []byte) error {
		appended = data
		return nil
	})
	if err := w.addRoutingTable(100, "overlay_100"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if !strings.Contains(string(appended), "overlay_100") {
		t.Fatalf("expected table name in appended data, got %q", string(appended))
	}

	// Append failure propagates.
	Uc4OvlRouteSwapAppend(t, func(path string, data []byte) error {
		return os.ErrPermission
	})
	if err := w.addRoutingTable(100, "overlay_100"); err == nil {
		t.Fatal("expected error when append fails")
	}
}

// ---------------------------------------------------------------------------
// setupPolicyRouting
// ---------------------------------------------------------------------------

func Uc4OvlRouteTestSetupPolicyRouting(t *testing.T) {
	w := &WebSocketAgent{}

	// Invalid table_id.
	if err := w.setupPolicyRouting(map[string]interface{}{}); err == nil {
		t.Fatal("expected error for missing table_id")
	}

	// addRoutingTable failure (append fails).
	Uc4OvlRouteSwapAppend(t, func(path string, data []byte) error { return os.ErrPermission })
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd { return exec.Command("true") })
	if err := w.setupPolicyRouting(map[string]interface{}{"table_id": float64(100)}); err == nil {
		t.Fatal("expected error when routing table add fails")
	}

	// Full success with gateway + source_network (derives default table name).
	Uc4OvlRouteSwapAppend(t, func(path string, data []byte) error { return nil })
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd { return exec.Command("true") })
	err := w.setupPolicyRouting(map[string]interface{}{
		"table_id":       float64(100),
		"gateway":        "10.0.0.1",
		"source_network": "10.8.0.0/24",
	})
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}

	// Route add fails.
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		if name == "ip" && len(args) > 0 && args[0] == "route" {
			return Uc4OvlRouteFail()
		}
		return exec.Command("true")
	})
	if err := w.setupPolicyRouting(map[string]interface{}{
		"table_id": float64(100),
		"gateway":  "10.0.0.1",
	}); err == nil {
		t.Fatal("expected error when route add fails")
	}

	// Rule add fails.
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		if name == "ip" && len(args) > 0 && args[0] == "rule" {
			return Uc4OvlRouteFail()
		}
		return exec.Command("true")
	})
	if err := w.setupPolicyRouting(map[string]interface{}{
		"table_id":       float64(100),
		"table_name":     "overlay_custom",
		"source_network": "10.8.0.0/24",
	}); err == nil {
		t.Fatal("expected error when rule add fails")
	}
}

// ---------------------------------------------------------------------------
// cleanupMultiHop (no return value — exercise the exec paths)
// ---------------------------------------------------------------------------

func Uc4OvlRouteTestCleanupMultiHop(t *testing.T) {
	w := &WebSocketAgent{}
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		return exec.Command("true")
	})
	w.cleanupMultiHop("eth0", "wg0")

	// Also with all delete commands failing (errors are ignored).
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		return Uc4OvlRouteFail()
	})
	w.cleanupMultiHop("eth0", "wg0")
}

// ---------------------------------------------------------------------------
// applyMultiHopRules
// ---------------------------------------------------------------------------

func Uc4OvlRouteTestApplyMultiHopRules(t *testing.T) {
	w := &WebSocketAgent{}

	// Success: NAT enabled + policy routing configured.
	Uc4OvlRouteSwapAppend(t, func(path string, data []byte) error { return nil })
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd { return exec.Command("true") })
	rules, err := w.applyMultiHopRules("eth0", "wg0", true, map[string]interface{}{
		"table_id": float64(100),
		"gateway":  "10.0.0.1",
	})
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	// forwarding(+1) + nat(+1) + forwarding(+2) + policy(+1)
	if rules < 4 {
		t.Fatalf("expected several rules applied, got %d", rules)
	}

	// Success without NAT and without routing config.
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd { return exec.Command("true") })
	if _, err := w.applyMultiHopRules("eth0", "wg0", false, nil); err != nil {
		t.Fatalf("expected success, got %v", err)
	}

	// IP forwarding failure.
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		if name == "sysctl" && strings.Contains(strings.Join(args, " "), "net.ipv4.ip_forward") {
			return Uc4OvlRouteFail()
		}
		return exec.Command("true")
	})
	if _, err := w.applyMultiHopRules("eth0", "wg0", true, nil); err == nil {
		t.Fatal("expected error when IP forwarding fails")
	}

	// NAT setup failure (triggers cleanup path).
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		if Uc4OvlRouteContains(args, "-C") {
			return Uc4OvlRouteFail() // rule not present yet: appended (execAppendOnce)
		}
		if name == "iptables" && len(args) > 1 && args[1] == "nat" && Uc4OvlRouteContains(args, "-A") {
			return Uc4OvlRouteFail()
		}
		return exec.Command("true")
	})
	if _, err := w.applyMultiHopRules("eth0", "wg0", true, nil); err == nil {
		t.Fatal("expected error when NAT setup fails")
	}

	// Forwarding setup failure (triggers cleanup path). No NAT so we reach forwarding.
	fwdCount := 0
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		if Uc4OvlRouteContains(args, "-C") {
			return Uc4OvlRouteFail() // rule not present yet: appended (execAppendOnce)
		}
		// Fail the first FORWARD-append iptables call.
		if name == "iptables" && Uc4OvlRouteContains(args, "FORWARD") && Uc4OvlRouteContains(args, "-A") {
			fwdCount++
			return Uc4OvlRouteFail()
		}
		return exec.Command("true")
	})
	if _, err := w.applyMultiHopRules("eth0", "wg0", false, nil); err == nil {
		t.Fatal("expected error when forwarding setup fails")
	}

	// Policy routing failure is non-fatal (logged as warning).
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		if name == "ip" && len(args) > 0 && args[0] == "route" {
			return Uc4OvlRouteFail()
		}
		return exec.Command("true")
	})
	if _, err := w.applyMultiHopRules("eth0", "wg0", false, map[string]interface{}{
		"table_id": float64(100),
		"gateway":  "10.0.0.1",
	}); err != nil {
		t.Fatalf("policy routing failure should be non-fatal, got %v", err)
	}
}

func Uc4OvlRouteContains(s []string, v string) bool {
	for _, e := range s {
		if e == v {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// multiHopSetupCommand
// ---------------------------------------------------------------------------

func Uc4OvlRouteTestMultiHopSetupCommand(t *testing.T) {
	w := &WebSocketAgent{}

	// Parse error.
	res := w.multiHopSetupCommand(map[string]interface{}{})
	if res == nil || res.Success {
		t.Fatal("expected failure for missing args")
	}

	// Apply error (IP forwarding fails).
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		if name == "sysctl" && strings.Contains(strings.Join(args, " "), "net.ipv4.ip_forward") {
			return Uc4OvlRouteFail()
		}
		return exec.Command("true")
	})
	res = w.multiHopSetupCommand(map[string]interface{}{
		"server_interface":  "eth0",
		"overlay_interface": "wg0",
	})
	if res == nil || res.Success {
		t.Fatal("expected failure when apply fails")
	}

	// Full success.
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd { return exec.Command("true") })
	res = w.multiHopSetupCommand(map[string]interface{}{
		"server_interface":  "eth0",
		"overlay_interface": "wg0",
		"enable_nat":        true,
	})
	if res == nil || !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
}

// ---------------------------------------------------------------------------
// validateWireGuardConfig
// ---------------------------------------------------------------------------

func Uc4OvlRouteTestValidateWireGuardConfig(t *testing.T) {
	w := &WebSocketAgent{}

	// Success: non-empty output.
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		return Uc4OvlRouteOK("[Interface]\nPrivateKey = x\n")
	})
	if err := w.validateWireGuardConfig("wg0"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}

	// Error: command fails.
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		return Uc4OvlRouteFail()
	})
	if err := w.validateWireGuardConfig("wg0"); err == nil {
		t.Fatal("expected error when validation command fails")
	}

	// Empty output branch.
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		return exec.Command("true")
	})
	if err := w.validateWireGuardConfig("wg0"); err == nil {
		t.Fatal("expected error for empty configuration")
	}
}

// ---------------------------------------------------------------------------
// parseAppliedConfig
// ---------------------------------------------------------------------------

func Uc4OvlRouteTestParseAppliedConfig(t *testing.T) {
	w := &WebSocketAgent{}

	// Two peers counted.
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		return Uc4OvlRouteOK("interface: wg0\n  peer: AAAA\n    latest handshake: now\n  peer: BBBB\n")
	})
	count, warnings, err := w.parseAppliedConfig("wg0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected 2 peers, got %d", count)
	}
	_ = warnings

	// wg/awg show failure (both wg and awg return error).
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		return Uc4OvlRouteFail()
	})
	if _, _, err := w.parseAppliedConfig("wg0"); err == nil {
		t.Fatal("expected error when wg/awg show fails")
	}
}

// ---------------------------------------------------------------------------
// interfaceImportConfCommand (parse error + full path)
// ---------------------------------------------------------------------------

func Uc4OvlRouteTestInterfaceImportConfCommand(t *testing.T) {
	w := &WebSocketAgent{}

	// Parse error.
	res := w.interfaceImportConfCommand(map[string]interface{}{})
	if res == nil || res.Success {
		t.Fatal("expected failure for missing args")
	}

	// Full path: writeOverlayConfig uses real os primitives (mkdir/chown to
	// root). In a non-root test environment it fails at the write step; if run
	// as root, validation fails on empty stripped output. Either way the result
	// is a well-formed failure — assert only that it does not panic and returns.
	Uc4OvlRouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		return exec.Command("true")
	})
	res = w.interfaceImportConfCommand(map[string]interface{}{
		"interface_name": "wg0",
		"config_content": "[Interface]\nPrivateKey = x\n",
		"import_type":    "wireguard",
	})
	if res == nil {
		t.Fatal("expected non-nil result")
	}
}

// ---------------------------------------------------------------------------
// Test entrypoint — sequential (no t.Parallel due to global var swaps).
// ---------------------------------------------------------------------------

func TestUc4OvlRouteSuite(t *testing.T) {
	t.Run("ParseMultiHopArgs", Uc4OvlRouteTestParseMultiHopArgs)
	t.Run("ParseImportConfArgs", Uc4OvlRouteTestParseImportConfArgs)
	t.Run("EnableIPForwarding", Uc4OvlRouteTestEnableIPForwarding)
	t.Run("SetupNAT", Uc4OvlRouteTestSetupNAT)
	t.Run("SetupForwarding", Uc4OvlRouteTestSetupForwarding)
	t.Run("AddRoutingTable", Uc4OvlRouteTestAddRoutingTable)
	t.Run("SetupPolicyRouting", Uc4OvlRouteTestSetupPolicyRouting)
	t.Run("CleanupMultiHop", Uc4OvlRouteTestCleanupMultiHop)
	t.Run("ApplyMultiHopRules", Uc4OvlRouteTestApplyMultiHopRules)
	t.Run("MultiHopSetupCommand", Uc4OvlRouteTestMultiHopSetupCommand)
	t.Run("ValidateWireGuardConfig", Uc4OvlRouteTestValidateWireGuardConfig)
	t.Run("ParseAppliedConfig", Uc4OvlRouteTestParseAppliedConfig)
	t.Run("InterfaceImportConfCommand", Uc4OvlRouteTestInterfaceImportConfCommand)
}
