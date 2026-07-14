package main

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// uc6ipsecovlroute_ultracov_test.go -- additional coverage for
// ipsec_overlay_client_routing.go.
//
// The existing ucagipsecroute_ultracov_test.go only exercises the argument-
// validation early returns and the no-match branch of removeMarkRulesFromOutput.
// This file lifts coverage of the exec-backed happy paths by swapping the
// package-level `execCommand` (and, for the setup happy path, the file/run DI
// seams) so the handlers run end-to-end against fake commands that always
// succeed with controlled output.
//
// CRITICAL: every swap targets a PROCESS-GLOBAL var, so these tests MUST NOT
// run t.Parallel(); each swap is restored via t.Cleanup so `go test -race`
// stays green.
//
// All top-level identifiers are prefixed "Uc6IpsecOvlRoute" to avoid colliding
// with the many other *_ultracov_test.go files in this package.

// --- fake-command primitives --------------------------------------------------

// uc6IpsecOvlRoutePrintf returns a *exec.Cmd that exits 0 and prints out
// verbatim on stdout (so .Output()/.CombinedOutput() yield out, .Run() -> nil).
func uc6IpsecOvlRoutePrintf(out string) *exec.Cmd {
	return exec.Command("printf", "%s", out)
}

// uc6IpsecOvlRouteFalse returns a *exec.Cmd that exits non-zero.
func uc6IpsecOvlRouteFalse() *exec.Cmd {
	return exec.Command("false")
}

// uc6IpsecOvlRouteSetExec swaps execCommand and restores it after the test.
func uc6IpsecOvlRouteSetExec(t *testing.T, fn func(string, ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// --- getVethGatewayIPForIPSecExit: system-veth (step 2) path ------------------

func TestUc6IpsecOvlRouteVethGatewayFromSystemVeth(t *testing.T) {
	w := &WebSocketAgent{}

	uc6IpsecOvlRouteSetExec(t, func(name string, args ...string) *exec.Cmd {
		j := name + " " + strings.Join(args, " ")
		switch {
		case strings.Contains(j, "netns list"):
			// Namespace does NOT exist -> manager step 1 fails, fall to step 2.
			return uc6IpsecOvlRoutePrintf("ns-ipsec-OTHER (id: 9)\n")
		case strings.Contains(j, "addr show"):
			return uc6IpsecOvlRoutePrintf("2: vi0-6: <BROADCAST,UP> mtu 1500\n    inet 10.202.0.6/24 scope global vi0-6\n")
		default:
			return uc6IpsecOvlRoutePrintf("")
		}
	})

	got, err := w.getVethGatewayIPForIPSecExit("DE-FRA-MV", 6)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	// host IP .6 -> namespace IP .7 (hostToNamespaceIP adds 1 to last octet).
	if got != "10.202.0.7" {
		t.Fatalf("veth gateway IP = %q, want 10.202.0.7", got)
	}
}

// --- getVethGatewayIPForIPSecExit: calculated (step 3) fallback ---------------

func TestUc6IpsecOvlRouteVethGatewayCalculatedFallback(t *testing.T) {
	w := &WebSocketAgent{}

	uc6IpsecOvlRouteSetExec(t, func(name string, args ...string) *exec.Cmd {
		j := name + " " + strings.Join(args, " ")
		switch {
		case strings.Contains(j, "netns list"):
			return uc6IpsecOvlRoutePrintf("") // namespace absent
		case strings.Contains(j, "addr show"):
			return uc6IpsecOvlRouteFalse() // no veth interface -> step 2 fails
		default:
			return uc6IpsecOvlRoutePrintf("")
		}
	})

	// exitID 3: thirdOctet=0, fourthBase=(3%256)*4=12 -> 10.202.0.14
	got, err := w.getVethGatewayIPForIPSecExit("DE-FRA-MV", 3)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if got != "10.202.0.14" {
		t.Fatalf("calculated veth gateway IP = %q, want 10.202.0.14", got)
	}
}

// --- getIPSecOverlayClientRoutingStatusCommand: success path ------------------

func TestUc6IpsecOvlRouteStatusSuccess(t *testing.T) {
	w := &WebSocketAgent{}

	// connection 5 -> table 305.
	uc6IpsecOvlRouteSetExec(t, func(name string, args ...string) *exec.Cmd {
		j := name + " " + strings.Join(args, " ")
		switch {
		case strings.Contains(j, "route show table"):
			return uc6IpsecOvlRoutePrintf("default via 10.202.0.7 dev vi0-6\n")
		case strings.Contains(j, "rule list"):
			return uc6IpsecOvlRoutePrintf(
				"1000:\tfrom 10.100.126.2/32 lookup 305\n500:\tfrom 10.100.126.2 to 192.168.0.0/16 lookup main\n")
		default:
			return uc6IpsecOvlRoutePrintf("")
		}
	})

	res := w.getIPSecOverlayClientRoutingStatusCommand(map[string]interface{}{
		"connection_id": float64(5),
	})
	if res == nil || !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
	m, ok := res.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("Result not a map: %T", res.Result)
	}
	if m["routing_table"] != 305 {
		t.Fatalf("routing_table=%v want 305", m["routing_table"])
	}
	if m["has_routes"] != true {
		t.Fatalf("has_routes=%v want true", m["has_routes"])
	}
	if m["has_rules"] != true {
		t.Fatalf("has_rules=%v want true", m["has_rules"])
	}
	if bp, ok := m["bypass_rules"].([]string); !ok || len(bp) != 1 {
		t.Fatalf("bypass_rules=%v want one entry", m["bypass_rules"])
	}
}

// getIPSecOverlayClientRoutingStatusCommand success path with an EMPTY routing
// table (error/empty branch of the route lookup).
func TestUc6IpsecOvlRouteStatusEmptyTable(t *testing.T) {
	w := &WebSocketAgent{}

	uc6IpsecOvlRouteSetExec(t, func(name string, args ...string) *exec.Cmd {
		j := name + " " + strings.Join(args, " ")
		if strings.Contains(j, "route show table") {
			return uc6IpsecOvlRouteFalse() // route lookup fails -> has_routes false
		}
		return uc6IpsecOvlRoutePrintf("") // no rules
	})

	res := w.getIPSecOverlayClientRoutingStatusCommand(map[string]interface{}{
		"connection_id": float64(8),
	})
	if res == nil || !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
	m := res.Result.(map[string]interface{})
	if m["has_routes"] != false {
		t.Fatalf("has_routes=%v want false", m["has_routes"])
	}
	if m["has_rules"] != false {
		t.Fatalf("has_rules=%v want false", m["has_rules"])
	}
}

// --- removeIPSecOverlayClientRoutingCommand: VIP-known path -------------------

func TestUc6IpsecOvlRouteRemoveWithVIPs(t *testing.T) {
	w := &WebSocketAgent{}

	// connection 5 -> table 305 -> mark 0x131. Feed the mangle -S output a
	// matching MARK line so removeAllMarkRulesForMark actually deletes (covers
	// the delete branch for both iptables and ip6tables).
	uc6IpsecOvlRouteSetExec(t, func(name string, args ...string) *exec.Cmd {
		j := name + " " + strings.Join(args, " ")
		if strings.Contains(j, "mangle -S PREROUTING") {
			return uc6IpsecOvlRoutePrintf("-A PREROUTING -s 10.100.126.2 -j MARK --set-mark 0x131\n")
		}
		return uc6IpsecOvlRoutePrintf("")
	})

	res := w.removeIPSecOverlayClientRoutingCommand(map[string]interface{}{
		"connection_id":          float64(5),
		"client_virtual_ip":      "10.100.126.2",
		"client_virtual_ip_ipv6": "fd00::2",
	})
	if res == nil || !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
	m := res.Result.(map[string]interface{})
	if m["routing_table"] != 305 {
		t.Fatalf("routing_table=%v want 305", m["routing_table"])
	}
}

// removeIPSecOverlayClientRoutingCommand VIP-UNKNOWN path exercises the
// table-scanning fallbacks removeIPRulesForTable + removeIPv6RulesForTable.
func TestUc6IpsecOvlRouteRemoveVIPUnknown(t *testing.T) {
	w := &WebSocketAgent{}

	// connection 12 -> table 312 -> mark 0x138.
	uc6IpsecOvlRouteSetExec(t, func(name string, args ...string) *exec.Cmd {
		j := name + " " + strings.Join(args, " ")
		switch {
		case strings.Contains(j, "mangle -S PREROUTING"):
			return uc6IpsecOvlRoutePrintf("-A PREROUTING -s 10.100.126.5 -j MARK --set-mark 0x138\n")
		case strings.Contains(j, "-6") && strings.Contains(j, "rule show"):
			// removeIPv6RulesForTable: from-clause branch.
			return uc6IpsecOvlRoutePrintf("1000:\tfrom fd00::5/128 lookup 312\n")
		case strings.Contains(j, "rule list"):
			// removeIPRulesForTable: an "all" line (skipped) + a real from line.
			return uc6IpsecOvlRoutePrintf("999:\tfrom all lookup 312\n1000:\tfrom 10.100.126.5/32 lookup 312\n")
		default:
			return uc6IpsecOvlRoutePrintf("")
		}
	})

	res := w.removeIPSecOverlayClientRoutingCommand(map[string]interface{}{
		"connection_id": float64(12),
	})
	if res == nil || !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
}

// --- removeMarkRulesFromOutput: matching line (delete branch) ----------------

func TestUc6IpsecOvlRouteRemoveMarkRulesMatch(t *testing.T) {
	w := &WebSocketAgent{}

	// Successful delete: execCommand del returns exit 0.
	uc6IpsecOvlRouteSetExec(t, func(string, ...string) *exec.Cmd {
		return uc6IpsecOvlRoutePrintf("")
	})
	out := "-A PREROUTING -s 10.100.126.2 -j MARK --set-mark 0x131\n" +
		"-A PREROUTING -j MARK --set-mark 0x131\n" // no -s -> inner loop finds nothing
	w.removeMarkRulesFromOutput(out, "0x131", "iptables")

	// Failing delete: execCommand del returns non-zero (exercises the
	// `if delCmd.Run() == nil` false branch).
	uc6IpsecOvlRouteSetExec(t, func(string, ...string) *exec.Cmd {
		return uc6IpsecOvlRouteFalse()
	})
	w.removeMarkRulesFromOutput("-A PREROUTING -s 10.0.0.9 -j MARK --set-mark 0x131\n", "0x131", "ip6tables")
}

// --- removeAllMarkRulesForMark direct ----------------------------------------

func TestUc6IpsecOvlRouteRemoveAllMarkRulesForMark(t *testing.T) {
	w := &WebSocketAgent{}

	uc6IpsecOvlRouteSetExec(t, func(name string, args ...string) *exec.Cmd {
		j := name + " " + strings.Join(args, " ")
		if strings.Contains(j, "mangle -S PREROUTING") {
			return uc6IpsecOvlRoutePrintf("-A PREROUTING -s 10.100.126.2 -j MARK --set-mark 0x131\n")
		}
		return uc6IpsecOvlRoutePrintf("")
	})

	w.removeAllMarkRulesForMark("0x131")

	// Both list commands failing -> function returns without deleting.
	uc6IpsecOvlRouteSetExec(t, func(string, ...string) *exec.Cmd {
		return uc6IpsecOvlRouteFalse()
	})
	w.removeAllMarkRulesForMark("0x131")
}

// --- removeIPRulesForTable direct --------------------------------------------

func TestUc6IpsecOvlRouteRemoveIPRulesForTable(t *testing.T) {
	w := &WebSocketAgent{}

	uc6IpsecOvlRouteSetExec(t, func(name string, args ...string) *exec.Cmd {
		j := name + " " + strings.Join(args, " ")
		if strings.Contains(j, "rule list") {
			return uc6IpsecOvlRoutePrintf(
				"999:\tfrom all lookup 320\n1000:\tfrom 10.100.126.9/32 lookup overlay_client_320\n")
		}
		return uc6IpsecOvlRoutePrintf("")
	})
	w.removeIPRulesForTable(320)

	// List command error -> early return.
	uc6IpsecOvlRouteSetExec(t, func(string, ...string) *exec.Cmd {
		return uc6IpsecOvlRouteFalse()
	})
	w.removeIPRulesForTable(320)
}

// --- updateIPSecBypassNetworksCommand: success path --------------------------

func TestUc6IpsecOvlRouteBypassSuccess(t *testing.T) {
	w := &WebSocketAgent{}

	uc6IpsecOvlRouteSetExec(t, func(name string, args ...string) *exec.Cmd {
		j := name + " " + strings.Join(args, " ")
		// ensureBypassRoutingTable takes the "already initialized" early return
		// when the bypass table lookup returns >10 bytes.
		if strings.Contains(j, "route show table") {
			return uc6IpsecOvlRoutePrintf("10.100.0.0/24 dev eth0 scope link\n")
		}
		return uc6IpsecOvlRoutePrintf("")
	})

	res := w.updateIPSecBypassNetworksCommand(map[string]interface{}{
		"connection_id":          float64(7),
		"client_virtual_ip":      "10.100.126.2",
		"client_virtual_ip_ipv6": "fd00::2",
		"networks":               []interface{}{"192.168.0.0/16", "2001:db8::/32"},
	})
	if res == nil || !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
	m := res.Result.(map[string]interface{})
	if m["network_count"] != 2 {
		t.Fatalf("network_count=%v want 2", m["network_count"])
	}
}

// updateIPSecBypassNetworksCommand: an IPv6 network requested for a connection
// with no IPv6 VIP cannot be installed and MUST be reported as a failure.
//
// This test previously asserted Success==true for that case, codifying the
// silent drop: the gateway was told the bypass was in place while no ip rule
// existed and the client's supposedly-bypassed v6 traffic kept leaving through
// the exit. The command now fails and names the network and the reason.
func TestUc6IpsecOvlRouteBypassSkipsV6WithoutVIP(t *testing.T) {
	w := &WebSocketAgent{}

	uc6IpsecOvlRouteSetExec(t, func(name string, args ...string) *exec.Cmd {
		j := name + " " + strings.Join(args, " ")
		if strings.Contains(j, "route show table") {
			return uc6IpsecOvlRoutePrintf("10.100.0.0/24 dev eth0 scope link\n")
		}
		return uc6IpsecOvlRoutePrintf("")
	})

	res := w.updateIPSecBypassNetworksCommand(map[string]interface{}{
		"connection_id":     float64(7),
		"client_virtual_ip": "10.100.126.2",
		"networks":          []interface{}{"192.168.0.0/16", "2001:db8::/32"},
	})
	if res == nil || res.Success {
		t.Fatalf("expected failure for an un-installable IPv6 bypass network, got %+v", res)
	}
	if !strings.Contains(res.Error, "2001:db8::/32") {
		t.Fatalf("error must name the dropped network, got %q", res.Error)
	}
	m := res.Result.(map[string]interface{})
	// Only the IPv4 network is applied; the v6 network is reported as failed.
	if m["network_count"] != 1 {
		t.Fatalf("network_count=%v want 1", m["network_count"])
	}
	failed, _ := m["failed_networks"].([]string)
	if len(failed) != 1 || failed[0] != "2001:db8::/32" {
		t.Fatalf("failed_networks=%v want [2001:db8::/32]", m["failed_networks"])
	}
	reasons, _ := m["failure_reasons"].([]string)
	if len(reasons) != 1 || !strings.Contains(reasons[0], "no IPv6 VIP") {
		t.Fatalf("failure_reasons=%v want a no-IPv6-VIP reason", m["failure_reasons"])
	}
}

// --- setupIPSecOverlayClientRoutingCommand: cross-protocol happy path ---------

// uc6IpsecOvlRouteSwapAllVars swaps every process-global DI seam this package
// exposes so the full setup handler runs end-to-end against fakes. execCommand
// is driven by execFn; all others become success no-ops.
func uc6IpsecOvlRouteSwapAllVars(t *testing.T, execFn func(string, ...string) *exec.Cmd) {
	t.Helper()

	oEC := execCommand
	oECC := execCommandContext
	oECW := execCommandWithoutSudo
	oRC := runCommand
	oRCC := runCommandContext
	oWF := writeFileWithSudo
	oRF := readFileWithSudo
	oMK := mkdirWithSudo
	oAF := appendFileWithSudo
	t.Cleanup(func() {
		execCommand = oEC
		execCommandContext = oECC
		execCommandWithoutSudo = oECW
		runCommand = oRC
		runCommandContext = oRCC
		writeFileWithSudo = oWF
		readFileWithSudo = oRF
		mkdirWithSudo = oMK
		appendFileWithSudo = oAF
	})

	execCommand = execFn
	execCommandContext = func(_ context.Context, name string, args ...string) *exec.Cmd {
		return execFn(name, args...)
	}
	execCommandWithoutSudo = execFn
	runCommand = func(string, ...string) (string, error) { return "", nil }
	runCommandContext = func(_ context.Context, name string, args ...string) *exec.Cmd {
		return execFn(name, args...)
	}
	writeFileWithSudo = func(string, []byte, os.FileMode) error { return nil }
	readFileWithSudo = func(string) ([]byte, error) { return []byte(""), nil }
	mkdirWithSudo = func(string, os.FileMode) error { return nil }
	appendFileWithSudo = func(string, []byte) error { return nil }
}

func TestUc6IpsecOvlRouteSetupCrossProtocolSuccess(t *testing.T) {
	w := &WebSocketAgent{}

	// veth_gateway_ip provided -> skips the IPSec namespace manager entirely
	// (cross-protocol routing). Every fake command succeeds; the veth link
	// check requires "state UP" to avoid the leak-prevention error.
	uc6IpsecOvlRouteSwapAllVars(t, func(name string, args ...string) *exec.Cmd {
		j := name + " " + strings.Join(args, " ")
		if strings.Contains(j, "link show") {
			return uc6IpsecOvlRoutePrintf("3: v0-3: <BROADCAST,MULTICAST,UP> mtu 1420 state UP\n")
		}
		return uc6IpsecOvlRoutePrintf("")
	})

	res := w.setupIPSecOverlayClientRoutingCommand(map[string]interface{}{
		"connection_id":          float64(5),
		"client_virtual_ip":      "10.100.126.2",
		"client_virtual_ip_ipv6": "fd00::2",
		"exit_namespace":         "ns-DE-FRA-MV-403",
		"exit_id":                float64(3),
		"veth_gateway_ip":        "10.202.0.5",
	})
	if res == nil || !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
	m := res.Result.(map[string]interface{})
	if m["routing_table"] != 305 {
		t.Fatalf("routing_table=%v want 305", m["routing_table"])
	}
	if m["veth_gateway"] != "10.202.0.5" {
		t.Fatalf("veth_gateway=%v want 10.202.0.5", m["veth_gateway"])
	}
}
