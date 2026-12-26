package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// ============================================================================
// Test helpers for websocket_agent_overlay_namespace.go
//
// The overlay namespace commands shell out through the package-level swappable
// var execCommand (and friends). These tests swap execCommand to drive both the
// success and error branches without any real kernel/netns state.
//
// CRITICAL: execCommand is a process-global. Tests MUST NOT run in parallel and
// MUST restore the original via t.Cleanup.
// ============================================================================

// Uc4OvlNsSwapExec swaps execCommand to a fixed factory and restores it after.
func Uc4OvlNsSwapExec(t *testing.T, f func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = f
}

// Uc4OvlNsAllOK makes every shelled command exit 0 with no output.
func Uc4OvlNsAllOK(string, ...string) *exec.Cmd { return exec.Command("true") }

// Uc4OvlNsAllFail makes every shelled command exit non-zero.
func Uc4OvlNsAllFail(string, ...string) *exec.Cmd { return exec.Command("false") }

// Uc4OvlNsAgent returns a bare agent (all overlay sub-managers nil, exercising
// the manual-fallback branches that don't need real state).
func Uc4OvlNsAgent() *WebSocketAgent { return &WebSocketAgent{} }

// ============================================================================
// isValidNamespaceName
// ============================================================================

func TestUc4OvlNsIsValidNamespaceName(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want bool
	}{
		{"empty", "", false},
		{"simple", "peer1", true},
		{"hyphen-underscore", "AT-VIE_001", true},
		{"space invalid", "bad name", false},
		{"slash invalid", "bad/name", false},
		{"dot invalid", "a.b", false},
		{"too long", strings.Repeat("a", 65), false},
		{"max len ok", strings.Repeat("a", 64), true},
	}
	for _, c := range cases {
		if got := isValidNamespaceName(c.in); got != c.want {
			t.Errorf("%s: isValidNamespaceName(%q)=%v want %v", c.name, c.in, got, c.want)
		}
	}
}

// ============================================================================
// overlayNamespaceCreateCommand
// ============================================================================

func TestUc4OvlNsCreateCommandValidation(t *testing.T) {
	w := Uc4OvlNsAgent()

	if r := w.overlayNamespaceCreateCommand(map[string]interface{}{}); r.Success || r.Error != "peer_name required" {
		t.Errorf("missing peer_name: got %+v", r)
	}
	if r := w.overlayNamespaceCreateCommand(map[string]interface{}{"peer_name": "p"}); r.Success || r.Error != "peer_id required" {
		t.Errorf("missing peer_id: got %+v", r)
	}
	if r := w.overlayNamespaceCreateCommand(map[string]interface{}{"peer_name": "bad name", "peer_id": float64(5)}); r.Success {
		t.Errorf("invalid name should fail: got %+v", r)
	}
}

func TestUc4OvlNsCreateCommandSuccess(t *testing.T) {
	// netns list returns matching name so createNetworkNamespace early-returns;
	// "ip link show" exits 0 so createVethPairByID early-returns (already exists).
	Uc4OvlNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		joined := strings.Join(args, " ")
		if strings.Contains(joined, "netns list") {
			return exec.Command("printf", "%s", "ns-mkpeer\n")
		}
		return exec.Command("true")
	})
	w := Uc4OvlNsAgent()
	r := w.overlayNamespaceCreateCommand(map[string]interface{}{"peer_name": "mkpeer", "peer_id": float64(7)})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
	m, ok := r.Result.(map[string]interface{})
	if !ok || m["namespace"] != "ns-mkpeer" {
		t.Errorf("unexpected result: %+v", r.Result)
	}
}

func TestUc4OvlNsCreateCommandVethFailureCleansUp(t *testing.T) {
	// netns list matches (create ns ok early), but veth "ip link show" fails and
	// then "ip link add" also fails -> createVethPairByID returns error path.
	Uc4OvlNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		joined := strings.Join(args, " ")
		if strings.Contains(joined, "netns list") {
			return exec.Command("printf", "%s", "ns-vethfail\n")
		}
		return exec.Command("false")
	})
	w := Uc4OvlNsAgent()
	r := w.overlayNamespaceCreateCommand(map[string]interface{}{"peer_name": "vethfail", "peer_id": float64(9)})
	if r.Success || !strings.Contains(r.Error, "create veth pair failed") {
		t.Errorf("expected veth failure, got %+v", r)
	}
}

// ============================================================================
// createNetworkNamespace / createVethPairByID direct
// ============================================================================

func TestUc4OvlNsCreateNetworkNamespaceEarlyReturn(t *testing.T) {
	Uc4OvlNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "ns-early\n")
	})
	w := Uc4OvlNsAgent()
	if err := w.createNetworkNamespace("ns-early"); err != nil {
		t.Errorf("expected nil (already exists), got %v", err)
	}
}

func TestUc4OvlNsCreateNetworkNamespaceFullPath(t *testing.T) {
	// list output does not contain the namespace -> proceeds through validation +
	// create + loopback (all exit 0).
	Uc4OvlNsSwapExec(t, Uc4OvlNsAllOK)
	w := Uc4OvlNsAgent()
	if err := w.createNetworkNamespace("ns-fresh"); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestUc4OvlNsCreateNetworkNamespaceAddFails(t *testing.T) {
	// list empty (no match) then "ip netns add" fails via CombinedOutput.
	Uc4OvlNsSwapExec(t, Uc4OvlNsAllFail)
	w := Uc4OvlNsAgent()
	if err := w.createNetworkNamespace("ns-addfail"); err == nil {
		t.Error("expected error from ip netns add")
	}
}

func TestUc4OvlNsCreateVethPairAlreadyExists(t *testing.T) {
	Uc4OvlNsSwapExec(t, Uc4OvlNsAllOK) // "ip link show" exits 0 -> early return
	w := Uc4OvlNsAgent()
	if err := w.createVethPairByID("ns-x", 3); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestUc4OvlNsCreateVethPairFreshPath(t *testing.T) {
	// "ip link show" must fail (not exist) but everything after succeeds.
	Uc4OvlNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		joined := strings.Join(args, " ")
		if strings.HasPrefix(joined, "link show") {
			return exec.Command("false")
		}
		return exec.Command("true")
	})
	w := Uc4OvlNsAgent()
	if err := w.createVethPairByID("ns-y", 4); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

// ============================================================================
// overlayNamespaceSetupRoutingCommand / setupVethRoutingByID
// ============================================================================

func TestUc4OvlNsSetupRoutingValidation(t *testing.T) {
	w := Uc4OvlNsAgent()
	if r := w.overlayNamespaceSetupRoutingCommand(map[string]interface{}{}); r.Success || r.Error != "peer_name required" {
		t.Errorf("missing peer_name: %+v", r)
	}
	if r := w.overlayNamespaceSetupRoutingCommand(map[string]interface{}{"peer_name": "p"}); r.Success || r.Error != "peer_id required" {
		t.Errorf("missing peer_id: %+v", r)
	}
}

func TestUc4OvlNsSetupRoutingSuccess(t *testing.T) {
	Uc4OvlNsSwapExec(t, Uc4OvlNsAllOK)
	w := Uc4OvlNsAgent()
	r := w.overlayNamespaceSetupRoutingCommand(map[string]interface{}{
		"peer_name":    "routep",
		"peer_id":      float64(12),
		"vpn_endpoint": "203.0.113.5:51820",
		"veth_subnet":  "10.200.5.0/30",
	})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
}

func TestUc4OvlNsSetupVethRoutingBranches(t *testing.T) {
	Uc4OvlNsSwapExec(t, Uc4OvlNsAllOK)
	w := Uc4OvlNsAgent()

	// Branch 1: Gateway CIDR wins (verbatim).
	if err := w.setupVethRoutingByID("ns-a", 1, 5, "10.200.9.0/30", "198.51.100.7:51820"); err != nil {
		t.Errorf("cidr branch: %v", err)
	}
	// Branch 2: encoded subnet index >= 25600.
	if err := w.setupVethRoutingByID("ns-b", 2, 25700, "", "198.51.100.8"); err != nil {
		t.Errorf("index branch: %v", err)
	}
	// Branch 3: fallback from peerID (no CIDR, small index).
	if err := w.setupVethRoutingByID("ns-c", 33, 5, "", ""); err != nil {
		t.Errorf("fallback branch: %v", err)
	}
}

// ============================================================================
// startWireGuardInNamespace / addEndpointRouteInNamespace
// ============================================================================

func TestUc4OvlNsStartWireGuardFreshSuccess(t *testing.T) {
	Uc4OvlNsSwapExec(t, Uc4OvlNsAllOK)
	w := Uc4OvlNsAgent()
	if err := w.startWireGuardInNamespace("ns-wg", "wg", false); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestUc4OvlNsStartWireGuardUpFails(t *testing.T) {
	// wg-quick up fails and output has no "already exists" -> hard error.
	Uc4OvlNsSwapExec(t, Uc4OvlNsAllFail)
	w := Uc4OvlNsAgent()
	if err := w.startWireGuardInNamespace("ns-wg2", "wg", false); err == nil {
		t.Error("expected wg-quick up failure")
	}
}

func TestUc4OvlNsAddEndpointRouteNoEndpoint(t *testing.T) {
	// wg/awg show endpoints fails -> function logs a warning and returns nil.
	Uc4OvlNsSwapExec(t, Uc4OvlNsAllFail)
	w := Uc4OvlNsAgent()
	if err := w.addEndpointRouteInNamespace("ns-e", "wg"); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestUc4OvlNsAddEndpointRouteParsesEndpoint(t *testing.T) {
	// wg show endpoints returns a pubkey\tIP:port line; route "show dev v1-*" and
	// fallback "ip route" return empty (no gateway) -> still returns nil.
	Uc4OvlNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		joined := strings.Join(args, " ")
		if strings.Contains(joined, "wg show") || strings.Contains(joined, "awg show") {
			return exec.Command("printf", "%s", "PUBKEY\t203.0.113.9:51820\n")
		}
		return exec.Command("true")
	})
	w := Uc4OvlNsAgent()
	if err := w.addEndpointRouteInNamespace("ns-ep", "wg"); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

// The route to the exit's server has to leave through the veth pair, whose host
// end is the address below the namespace's own, not the .1 of the /24.
func TestUc4OvlNsAddEndpointRouteUsesHostEndOfVeth(t *testing.T) {
	for _, tc := range []struct{ name, onDev, all string }{
		{"by device", "10.200.63.200/30 proto kernel scope link src 10.200.63.202\n", ""},
		{"by route list", "", "default dev VIENNA scope link\n10.200.63.200/30 dev v1-3254 proto kernel scope link src 10.200.63.202\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var set []string
			Uc4OvlNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
				joined := strings.Join(args, " ")
				switch {
				case strings.Contains(joined, "show") && strings.Contains(joined, "endpoints"):
					return exec.Command("printf", "%s", "PUBKEY\t203.0.113.9:51840\n")
				case strings.Contains(joined, "route show dev"):
					return exec.Command("printf", "%s", tc.onDev)
				case strings.HasSuffix(joined, "ip route"):
					return exec.Command("printf", "%s", tc.all)
				case strings.Contains(joined, "203.0.113.9"):
					set = append(set, joined)
				}
				return exec.Command("true")
			})
			if err := Uc4OvlNsAgent().addEndpointRouteInNamespace("ns-VIENNA", "VIENNA"); err != nil {
				t.Fatal(err)
			}
			if len(set) != 1 || !strings.HasSuffix(set[0], "ip route replace 203.0.113.9 via 10.200.63.201") {
				t.Errorf("endpoint route: %q", set)
			}
		})
	}
}

// ============================================================================
// overlayNamespaceStopWireguardCommand
// ============================================================================

func TestUc4OvlNsStopWireguard(t *testing.T) {
	w := Uc4OvlNsAgent()
	if r := w.overlayNamespaceStopWireguardCommand(map[string]interface{}{}); r.Success || r.Error != "peer_name required" {
		t.Errorf("missing peer_name: %+v", r)
	}

	Uc4OvlNsSwapExec(t, Uc4OvlNsAllOK)
	if r := w.overlayNamespaceStopWireguardCommand(map[string]interface{}{"peer_name": "stopp"}); !r.Success {
		t.Errorf("expected success, got %+v", r)
	}
}

func TestUc4OvlNsStopWireguardFails(t *testing.T) {
	Uc4OvlNsSwapExec(t, Uc4OvlNsAllFail)
	w := Uc4OvlNsAgent()
	if r := w.overlayNamespaceStopWireguardCommand(map[string]interface{}{"peer_name": "stopf"}); r.Success {
		t.Errorf("expected failure, got %+v", r)
	}
}

// ============================================================================
// deleteNetworkNamespace / overlayNamespaceDeleteCommand
// ============================================================================

func TestUc4OvlNsDeleteNetworkNamespace(t *testing.T) {
	Uc4OvlNsSwapExec(t, Uc4OvlNsAllOK)
	w := Uc4OvlNsAgent()
	if err := w.deleteNetworkNamespace("ns-del"); err != nil {
		t.Errorf("expected nil, got %v", err)
	}

	Uc4OvlNsSwapExec(t, Uc4OvlNsAllFail)
	if err := w.deleteNetworkNamespace("ns-del2"); err == nil {
		t.Error("expected error")
	}
}

func TestUc4OvlNsDeleteCommandValidation(t *testing.T) {
	w := Uc4OvlNsAgent()
	if r := w.overlayNamespaceDeleteCommand(map[string]interface{}{}); r.Success || r.Error != "peer_name required" {
		t.Errorf("missing peer_name: %+v", r)
	}
	if r := w.overlayNamespaceDeleteCommand(map[string]interface{}{"peer_name": "p"}); r.Success || r.Error != "peer_id required" {
		t.Errorf("missing peer_id: %+v", r)
	}
}

func TestUc4OvlNsDeleteCommandSuccess(t *testing.T) {
	// All shelled commands (wg-quick down, rm -f, ip link del, ip netns del)
	// exit 0 -> full cleanup success, os.Remove fallback never reached.
	Uc4OvlNsSwapExec(t, Uc4OvlNsAllOK)
	w := Uc4OvlNsAgent()
	r := w.overlayNamespaceDeleteCommand(map[string]interface{}{"peer_name": "delp", "peer_id": float64(6)})
	if !r.Success {
		t.Errorf("expected success, got %+v", r)
	}
}

func TestUc4OvlNsDeleteCommandNamespaceDelFails(t *testing.T) {
	// netns del fails -> command reports failure.
	Uc4OvlNsSwapExec(t, Uc4OvlNsAllFail)
	w := Uc4OvlNsAgent()
	r := w.overlayNamespaceDeleteCommand(map[string]interface{}{"peer_name": "delf", "peer_id": float64(8)})
	if r.Success || !strings.Contains(r.Error, "delete namespace failed") {
		t.Errorf("expected delete namespace failure, got %+v", r)
	}
}

// ============================================================================
// overlayNamespaceStatusCommand
// ============================================================================

func TestUc4OvlNsStatusValidation(t *testing.T) {
	w := Uc4OvlNsAgent()
	if r := w.overlayNamespaceStatusCommand(map[string]interface{}{}); r.Success || r.Error != "peer_name required" {
		t.Errorf("missing peer_name: %+v", r)
	}
}

func TestUc4OvlNsStatusNamespaceMissing(t *testing.T) {
	// netns list errors -> namespace_exists false, connectivity_ok false,
	// avoids the NSChecker connectivity subprocess.
	Uc4OvlNsSwapExec(t, Uc4OvlNsAllFail)
	w := Uc4OvlNsAgent()
	r := w.overlayNamespaceStatusCommand(map[string]interface{}{"peer_name": "statp"})
	if !r.Success {
		t.Fatalf("expected success wrapper, got %+v", r)
	}
	m := r.Result.(map[string]interface{})
	if m["namespace_exists"].(bool) {
		t.Errorf("expected namespace_exists false")
	}
	if m["connectivity_ok"].(bool) {
		t.Errorf("expected connectivity_ok false")
	}
}

func TestUc4OvlNsStatusNamespaceExistsWireguardDown(t *testing.T) {
	// netns list contains the namespace, but wg/awg show fails -> wireguard_up
	// false, so the connectivity NSChecker subprocess is skipped.
	Uc4OvlNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		joined := strings.Join(args, " ")
		if strings.Contains(joined, "netns list") {
			return exec.Command("printf", "%s", "ns-statup\n")
		}
		return exec.Command("false")
	})
	w := Uc4OvlNsAgent()
	r := w.overlayNamespaceStatusCommand(map[string]interface{}{"peer_name": "statup"})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
	m := r.Result.(map[string]interface{})
	if !m["namespace_exists"].(bool) {
		t.Errorf("expected namespace_exists true")
	}
	if m["wireguard_up"].(bool) {
		t.Errorf("expected wireguard_up false")
	}
}

// ============================================================================
// overlayNamespaceDeactivateCommand (manual-fallback branch, overlayStartup nil)
// ============================================================================

func TestUc4OvlNsDeactivateValidation(t *testing.T) {
	w := Uc4OvlNsAgent()
	if r := w.overlayNamespaceDeactivateCommand(map[string]interface{}{}); r.Success || r.Error != "peer_name required" {
		t.Errorf("missing peer_name: %+v", r)
	}
}

func TestUc4OvlNsDeactivateManualCleanup(t *testing.T) {
	Uc4OvlNsSwapExec(t, Uc4OvlNsAllOK)
	w := Uc4OvlNsAgent() // overlayStartup nil -> CleanupNamespace fallback
	r := w.overlayNamespaceDeactivateCommand(map[string]interface{}{"peer_name": "deacp", "remove_autostart": true})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
	m := r.Result.(map[string]interface{})
	if m["status"] != "inactive" || m["remove_autostart"] != true {
		t.Errorf("unexpected result: %+v", m)
	}
}

// ============================================================================
// overlayNamespaceListCommand / overlayNamespaceSyncCommand
// ============================================================================

func TestUc4OvlNsListEmpty(t *testing.T) {
	// netns list returns empty -> no running namespaces, count 0.
	Uc4OvlNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "")
	})
	w := Uc4OvlNsAgent()
	r := w.overlayNamespaceListCommand(map[string]interface{}{})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
	m := r.Result.(map[string]interface{})
	if m["count"].(int) != 0 {
		t.Errorf("expected count 0, got %v", m["count"])
	}
}

func TestUc4OvlNsListError(t *testing.T) {
	// netns list errors -> GetRunningNamespaces fails -> command reports failure.
	Uc4OvlNsSwapExec(t, Uc4OvlNsAllFail)
	w := Uc4OvlNsAgent()
	if r := w.overlayNamespaceListCommand(map[string]interface{}{}); r.Success {
		t.Errorf("expected failure, got %+v", r)
	}
}

func TestUc4OvlNsSyncFallback(t *testing.T) {
	// overlayStartup nil + overlayState nil -> fallback lists running namespaces.
	Uc4OvlNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "")
	})
	w := Uc4OvlNsAgent()
	r := w.overlayNamespaceSyncCommand(map[string]interface{}{
		"valid_peer_names": []interface{}{"a", "b"},
	})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
	m := r.Result.(map[string]interface{})
	if _, ok := m["running_namespaces"]; !ok {
		t.Errorf("expected running_namespaces key: %+v", m)
	}
}

// ============================================================================
// overlayNamespaceStartWireguardCommand (no-config branch) & Activate validation
// ============================================================================

func TestUc4OvlNsStartWireguardCommandValidation(t *testing.T) {
	w := Uc4OvlNsAgent()
	if r := w.overlayNamespaceStartWireguardCommand(map[string]interface{}{}); r.Success || r.Error != "peer_name required" {
		t.Errorf("missing peer_name: %+v", r)
	}
}

func TestUc4OvlNsStartWireguardCommandNoConfig(t *testing.T) {
	// config_content empty + veth_subnet provided -> skips file write and the
	// overlayState lookup; just starts existing config (no reapply).
	Uc4OvlNsSwapExec(t, Uc4OvlNsAllOK)
	w := Uc4OvlNsAgent()
	r := w.overlayNamespaceStartWireguardCommand(map[string]interface{}{
		"peer_name":   "swgp",
		"peer_id":     float64(4),
		"veth_subnet": "10.200.1.0/30",
	})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
	m := r.Result.(map[string]interface{})
	if m["namespace"] != "ns-swgp" || m["interface_name"] != "swgp" {
		t.Errorf("unexpected result: %+v", m)
	}
}

func TestUc4OvlNsActivateValidation(t *testing.T) {
	w := Uc4OvlNsAgent()
	if r := w.overlayNamespaceActivateCommand(map[string]interface{}{"peer_name": "p"}); r.Success ||
		r.Error != "peer_name and config_content required" {
		t.Errorf("missing config_content: %+v", r)
	}
	// invalid name (config_content present so we pass the first gate).
	if r := w.overlayNamespaceActivateCommand(map[string]interface{}{
		"peer_name": "bad name", "config_content": "[Interface]",
	}); r.Success || r.Error != "invalid peer_name" {
		t.Errorf("invalid name: %+v", r)
	}
}

// Guard: ensure os import is used even if a branch above changes.
var _ = os.Getpid
