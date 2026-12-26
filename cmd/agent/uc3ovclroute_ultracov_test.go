package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// ============================================================================
// Test helpers for cmd/agent/websocket_agent_overlay_client_routing.go
//
// These tests exercise the overlay-client routing command handlers, their
// exec/file shell-out paths (via the package-level swappable vars), and the
// pure parsers. NEVER call t.Parallel() here: the swapped vars are process
// globals; every swap is restored via t.Cleanup.
// ============================================================================

// uc3OvClRouteOut returns an exec.Cmd whose .Output()/.CombinedOutput()/.Run()
// yields the given string verbatim on stdout with exit code 0.
func uc3OvClRouteOut(s string) *exec.Cmd { return exec.Command("printf", "%s", s) }

// uc3OvClRouteFail returns an exec.Cmd that exits non-zero (error branch).
func uc3OvClRouteFail() *exec.Cmd { return exec.Command("false") }

// uc3OvClRouteHas reports whether args contains sub.
func uc3OvClRouteHas(args []string, sub string) bool {
	for _, a := range args {
		if a == sub {
			return true
		}
	}
	return false
}

// uc3OvClRouteSwapExec swaps execCommand and restores it on cleanup.
func uc3OvClRouteSwapExec(t *testing.T, fn func(string, ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// uc3OvClRouteSwapFiles neutralizes the file-with-sudo primitives.
func uc3OvClRouteSwapFiles(t *testing.T) {
	t.Helper()
	ow, oa, om, or := writeFileWithSudo, appendFileWithSudo, mkdirWithSudo, readFileWithSudo
	t.Cleanup(func() {
		writeFileWithSudo = ow
		appendFileWithSudo = oa
		mkdirWithSudo = om
		readFileWithSudo = or
	})
	writeFileWithSudo = func(string, []byte, os.FileMode) error { return nil }
	appendFileWithSudo = func(string, []byte) error { return nil }
	mkdirWithSudo = func(string, os.FileMode) error { return nil }
	readFileWithSudo = func(string) ([]byte, error) { return []byte(""), nil }
}

// uc3OvClRouteAllOK is a universal mock: everything succeeds with empty output.
func uc3OvClRouteAllOK(string, ...string) *exec.Cmd { return uc3OvClRouteOut("") }

// ----------------------------------------------------------------------------
// Pure helpers (no exec).
// ----------------------------------------------------------------------------

func TestUc3OvClRoutePureStringHelpers(t *testing.T) {
	if !isIPv6("fd00::1") || isIPv6("10.0.0.1") || !isIPv6("fd00::1/64") {
		t.Fatal("isIPv6 wrong")
	}
	if determineIPFlag("fd00::1") != "-6" || determineIPFlag("10.0.0.1") != "-4" {
		t.Fatal("determineIPFlag wrong")
	}
	if got := netmaskToCIDR("169.0.0.0", "255.128.0.0"); got != "169.0.0.0/9" {
		t.Fatalf("netmaskToCIDR = %q", got)
	}
	if netmaskToCIDR("bad", "255.0.0.0") != "" {
		t.Fatal("netmaskToCIDR should fail on bad ip")
	}
	if viaTraceFragment("") != "" || viaTraceFragment("1.2.3.4") != " via 1.2.3.4" {
		t.Fatal("viaTraceFragment wrong")
	}
	if got := firstFE80("  inet6 fe80::1/64 scope link\n"); got != "fe80::1" {
		t.Fatalf("firstFE80 = %q", got)
	}
	if firstFE80("nothing here") != "" {
		t.Fatal("firstFE80 should be empty")
	}
	if got := extractDefaultRouteLine("10.0.0.0/24 dev eth0\ndefault via 10.0.0.1 dev eth0\n"); !strings.HasPrefix(got, "default") {
		t.Fatalf("extractDefaultRouteLine = %q", got)
	}
	if extractDefaultRouteLine("10.0.0.0/24 dev eth0") != "" {
		t.Fatal("extractDefaultRouteLine should be empty")
	}
}

func TestUc3OvClRouteSubnetHelpers(t *testing.T) {
	w := &WebSocketAgent{}
	if got := w.getClientSubnet("10.100.113.2"); got != "10.100.113.0/24" {
		t.Fatalf("getClientSubnet = %q", got)
	}
	if got := w.getClientSubnet("10.100.113.2/32"); got != "10.100.113.0/24" {
		t.Fatalf("getClientSubnet cidr = %q", got)
	}
	if got := w.getClientSubnetIPv6("fd43:43:45::6"); got != "fd43:43:45::/64" {
		t.Fatalf("getClientSubnetIPv6 = %q", got)
	}
	if w.getClientSubnetIPv6("10.0.0.1") != "" || w.getClientSubnetIPv6("") != "" {
		t.Fatal("getClientSubnetIPv6 should reject v4/empty")
	}
	if got := w.hostToNamespaceIP("10.200.5.145"); got != "10.200.5.146" {
		t.Fatalf("hostToNamespaceIP = %q", got)
	}
	if w.hostToNamespaceIP("bad") != "bad" {
		t.Fatal("hostToNamespaceIP passthrough")
	}
	if got := w.namespaceToHostIP("10.200.130.34"); got != "10.200.130.33" {
		t.Fatalf("namespaceToHostIP = %q", got)
	}
	if w.namespaceToHostIP("bad") != "bad" {
		t.Fatal("namespaceToHostIP passthrough")
	}
}

func TestUc3OvClRouteExtractClientIP(t *testing.T) {
	if got := extractClientIP("10.100.113.4/32,fd43:43:45::4/128"); got != "10.100.113.4" {
		t.Fatalf("extractClientIP = %q", got)
	}
	if extractClientIP("") != "" || extractClientIP("fd00::1/128") != "" {
		t.Fatal("extractClientIP empty/v6-only should be empty")
	}
	if got := extractClientIPv6("10.100.113.4/32,fd43:43:45::4/128"); got != "fd43:43:45::4" {
		t.Fatalf("extractClientIPv6 = %q", got)
	}
	if extractClientIPv6("10.0.0.1/32") != "" {
		t.Fatal("extractClientIPv6 v4-only should be empty")
	}
	if extractClientIPv6("fe80::1/64") != "" {
		t.Fatal("extractClientIPv6 should skip link-local")
	}
}

func TestUc3OvClRouteParsePinnedDNS(t *testing.T) {
	if parsePinnedDNS(nil) != nil {
		t.Fatal("nil -> nil")
	}
	got := parsePinnedDNS([]interface{}{"10.0.0.1/32", "10.0.0.2 10.0.0.3"})
	if len(got) != 3 || got[0] != "10.0.0.1" || got[2] != "10.0.0.3" {
		t.Fatalf("parsePinnedDNS iface = %v", got)
	}
	got = parsePinnedDNS([]string{"fd00::1/128"})
	if len(got) != 1 || got[0] != "fd00::1" {
		t.Fatalf("parsePinnedDNS []string = %v", got)
	}
	got = parsePinnedDNS("8.8.8.8,8.8.4.4")
	if len(got) != 2 {
		t.Fatalf("parsePinnedDNS string = %v", got)
	}
	if parsePinnedDNS(42) != nil {
		t.Fatal("unknown shape -> nil")
	}
}

func TestUc3OvClRouteBypassPureHelpers(t *testing.T) {
	if got := parseBypassEgressDevice("10.10.0.0/24 via 10.0.0.1 dev eth1 scope link"); got != "eth1" {
		t.Fatalf("parseBypassEgressDevice = %q", got)
	}
	if parseBypassEgressDevice("10.10.0.0/24 scope link") != "" {
		t.Fatal("parseBypassEgressDevice no dev")
	}
	eligible := []string{"eth0", "en0", "wgRouter1", "br0", "bond0"}
	for _, d := range eligible {
		if !isBypassSnatEligibleDevice(d) {
			t.Fatalf("%s should be eligible", d)
		}
	}
	ineligible := []string{"", "lo", "v0-5", "v1-5", "tun0", "wgMobile1", "awgMobile1", "wgShield1"}
	for _, d := range ineligible {
		if isBypassSnatEligibleDevice(d) {
			t.Fatalf("%s should be ineligible", d)
		}
	}
}

func TestUc3OvClRouteOrphanBypassSources(t *testing.T) {
	valid := map[string]struct{}{"10.0.0.1": {}}
	lines := []string{
		"500:\tfrom 10.0.0.9/32 to 10.10.0.0/24 lookup 50",
		"500:\tfrom 10.0.0.1/32 to 10.10.0.0/24 lookup 50", // valid -> skip
		"500:\tfrom 10.0.0.9/32 to 10.20.0.0/24 lookup 50", // dup -> skip
		"1000:\tfrom 10.0.0.7 lookup overlay_client_5",     // wrong prio
		"500:\tfrom all lookup 50",                         // no source
	}
	got := orphanBypassSources(lines, valid)
	if len(got) != 1 || got[0] != "10.0.0.9" {
		t.Fatalf("orphanBypassSources = %v", got)
	}
}

func TestUc3OvClRouteParseRulePriority1000(t *testing.T) {
	e := parseRulePriority1000("1000:\tfrom 10.100.113.4 lookup overlay_client_18961", "4")
	if e == nil || e["source"] != "10.100.113.4" || e["table"] != "overlay_client_18961" || e["family"] != "ipv4" {
		t.Fatalf("parseRulePriority1000 src = %v", e)
	}
	e = parseRulePriority1000("1000:\tfrom all fwmark 0x4a11 lookup overlay_client_1", "6")
	if e == nil || e["fwmark"] != "0x4a11" || e["family"] != "ipv6" {
		t.Fatalf("parseRulePriority1000 fwmark = %v", e)
	}
	if parseRulePriority1000("1000:\tfrom 10.0.0.1 blackhole", "4") != nil {
		t.Fatal("no table -> nil")
	}
	if parseRulePriority1000("no colon", "4") != nil {
		t.Fatal("no colon -> nil")
	}
}

func TestUc3OvClRouteCalculateVethSubnet(t *testing.T) {
	w := &WebSocketAgent{}
	got := w.calculateVethSubnet("10.200.5.1")
	if !strings.HasPrefix(got, "10.200.5.") || !strings.Contains(got, "/") {
		t.Fatalf("calculateVethSubnet = %q", got)
	}
	if w.calculateVethSubnet("bad") == "" {
		t.Fatal("calculateVethSubnet passthrough")
	}
}

// ----------------------------------------------------------------------------
// getVethGatewayIP — two live-read code paths (no overlayState fallback).
// ----------------------------------------------------------------------------

func TestUc3OvClRouteGetVethGatewayIPNamespaceRead(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case uc3OvClRouteHas(args, "link") && uc3OvClRouteHas(args, "show"):
			return uc3OvClRouteOut("12: v0-5@v1-5: <UP> link-netns nsFoo")
		case uc3OvClRouteHas(args, "netns"):
			return uc3OvClRouteOut("    inet 10.200.5.146/30 scope global v1-5")
		}
		return uc3OvClRouteOut("")
	})
	got, err := w.getVethGatewayIP(5)
	if err != nil || got != "10.200.5.146" {
		t.Fatalf("getVethGatewayIP namespace-read = %q err=%v", got, err)
	}
}

func TestUc3OvClRouteGetVethGatewayIPHostConvert(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case uc3OvClRouteHas(args, "link") && uc3OvClRouteHas(args, "show"):
			return uc3OvClRouteOut("12: v0-5: <UP>") // no link-netns
		case uc3OvClRouteHas(args, "addr") && uc3OvClRouteHas(args, "show"):
			return uc3OvClRouteOut("    inet 10.200.5.145/30 scope global v0-5")
		}
		return uc3OvClRouteOut("")
	})
	got, err := w.getVethGatewayIP(5)
	if err != nil || got != "10.200.5.146" {
		t.Fatalf("getVethGatewayIP host-convert = %q err=%v", got, err)
	}
}

// ----------------------------------------------------------------------------
// Link-local IPv6 readers.
// ----------------------------------------------------------------------------

func TestUc3OvClRouteGetVethLinkLocalIPv6Present(t *testing.T) {
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvClRouteOut("    inet6 fe80::1/64 scope link")
	})
	if got := getVethLinkLocalIPv6("v0-5"); got != "fe80::1" {
		t.Fatalf("getVethLinkLocalIPv6 present = %q", got)
	}
}

func TestUc3OvClRouteGetVethLinkLocalIPv6Assign(t *testing.T) {
	calls := 0
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "add") {
			return uc3OvClRouteOut("")
		}
		calls++
		if calls == 1 {
			return uc3OvClRouteOut("no link-local yet")
		}
		return uc3OvClRouteOut("    inet6 fe80::1/64 scope link")
	})
	if got := getVethLinkLocalIPv6("v0-5"); got != "fe80::1" {
		t.Fatalf("getVethLinkLocalIPv6 assign = %q", got)
	}
}

func TestUc3OvClRouteGetVethLinkLocalIPv6Error(t *testing.T) {
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvClRouteFail()
	})
	if got := getVethLinkLocalIPv6("v0-5"); got != "" {
		t.Fatalf("getVethLinkLocalIPv6 error = %q", got)
	}
}

func TestUc3OvClRouteGetNamespaceVethLinkLocalIPv6(t *testing.T) {
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "netns") {
			return uc3OvClRouteOut("    inet6 fe80::2/64 scope link")
		}
		return uc3OvClRouteOut("")
	})
	if got := getNamespaceVethLinkLocalIPv6("nsFoo", "v1-5"); got != "fe80::2" {
		t.Fatalf("getNamespaceVethLinkLocalIPv6 = %q", got)
	}
}

func TestUc3OvClRouteGetNamespaceVethLinkLocalIPv6ForExit(t *testing.T) {
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case uc3OvClRouteHas(args, "netns"):
			return uc3OvClRouteOut("    inet6 fe80::2/64 scope link")
		case uc3OvClRouteHas(args, "link") && uc3OvClRouteHas(args, "show"):
			return uc3OvClRouteOut("12: v0-5@v1-5: <UP> link-netns nsFoo")
		}
		return uc3OvClRouteOut("")
	})
	if got := getNamespaceVethLinkLocalIPv6ForExit("wireguard", 5); got != "fe80::2" {
		t.Fatalf("getNamespaceVethLinkLocalIPv6ForExit = %q", got)
	}
}

// ----------------------------------------------------------------------------
// Namespace return routes.
// ----------------------------------------------------------------------------

func TestUc3OvClRouteEnsureNamespaceReturnRoute(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "list") {
			return uc3OvClRouteOut("nsFoo\n") // namespace exists
		}
		return uc3OvClRouteOut("") // route show empty -> add path
	})
	if err := w.ensureNamespaceReturnRoute("nsFoo", "10.100.113.0/24", "10.200.5.146"); err != nil {
		t.Fatalf("ensureNamespaceReturnRoute = %v", err)
	}
}

func TestUc3OvClRouteEnsureNamespaceReturnRouteMissingNS(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "list") {
			return uc3OvClRouteOut("otherNS\n")
		}
		return uc3OvClRouteOut("")
	})
	if err := w.ensureNamespaceReturnRoute("nsFoo", "10.100.113.0/24", "10.200.5.146"); err == nil {
		t.Fatal("expected error for missing namespace")
	}
}

func TestUc3OvClRouteAddSingleNamespaceRouteExists(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		// route show returns an existing "via" route -> early return nil
		return uc3OvClRouteOut("10.100.113.0/24 via 10.200.5.145 dev v1-5")
	})
	if err := w.addSingleNamespaceRoute("nsFoo", "10.100.113.0/24", "10.200.5.145"); err != nil {
		t.Fatalf("addSingleNamespaceRoute exists = %v", err)
	}
}

func TestUc3OvClRouteEnsureNamespaceReturnRouteIPv6(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case uc3OvClRouteHas(args, "list"):
			return uc3OvClRouteOut("nsFoo\n")
		case uc3OvClRouteHas(args, "scope") && uc3OvClRouteHas(args, "link"):
			return uc3OvClRouteOut("    inet6 fe80::1/64 scope link")
		}
		return uc3OvClRouteOut("") // route show empty -> add
	})
	if err := w.ensureNamespaceReturnRouteIPv6("nsFoo", "fd43:43:45::/64", 5, "wireguard"); err != nil {
		t.Fatalf("ensureNamespaceReturnRouteIPv6 = %v", err)
	}
	// Empty subnet is a no-op.
	if err := w.ensureNamespaceReturnRouteIPv6("nsFoo", "", 5, "wireguard"); err != nil {
		t.Fatalf("ensureNamespaceReturnRouteIPv6 empty = %v", err)
	}
}

func TestUc3OvClRouteEnsureHostRouteForClient(t *testing.T) {
	w := &WebSocketAgent{}
	// Route already exists -> early return.
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvClRouteOut("10.100.113.0/24 dev wgShield1")
	})
	if err := w.ensureHostRouteForClient("wgShield1", "10.100.113.0/24"); err != nil {
		t.Fatalf("ensureHostRouteForClient exists = %v", err)
	}
	// Route missing -> add path.
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "show") {
			return uc3OvClRouteOut("")
		}
		return uc3OvClRouteOut("")
	})
	if err := w.ensureHostRouteForClient("wgShield1", "10.100.113.0/24"); err != nil {
		t.Fatalf("ensureHostRouteForClient add = %v", err)
	}
}

// ----------------------------------------------------------------------------
// Routing table definition (file-with-sudo paths).
// ----------------------------------------------------------------------------

func TestUc3OvClRouteEnsureRoutingTableDefinedCreatePath(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapFiles(t)
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		// test -d / test -f / grep -q all fail -> exercise mkdir/write/append.
		if name == "test" || name == "grep" {
			return uc3OvClRouteFail()
		}
		return uc3OvClRouteOut("")
	})
	// Should not panic; writes go through swapped file primitives.
	w.ensureRoutingTableDefined(105, "overlay_client_105")
}

func TestUc3OvClRouteEnsureRoutingTableDefinedInvalidName(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapFiles(t)
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "test" {
			return uc3OvClRouteOut("") // dir/file exist
		}
		return uc3OvClRouteOut("")
	})
	// Invalid name aborts before grep — must not panic.
	w.ensureRoutingTableDefined(105, "bad name;rm")
}

// ----------------------------------------------------------------------------
// Client routing rules (IPv4 + IPv6).
// ----------------------------------------------------------------------------

func TestUc3OvClRouteAddClientRoutingRule(t *testing.T) {
	w := &WebSocketAgent{}
	var ran []string
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		ran = append(ran, name+" "+strings.Join(args, " "))
		return uc3OvClRouteAllOK(name, args...)
	})
	if err := w.addClientRoutingRule("10.100.113.4", 105); err != nil {
		t.Fatalf("addClientRoutingRule = %v", err)
	}
	if !strings.Contains(strings.Join(ran, "\n"), "TCPMSS --clamp-mss-to-pmtu") {
		t.Error("TCP packet size is not limited for a device behind a shield")
	}
}

func TestUc3OvClRouteAddClientRoutingRuleSrcFail(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		// source-based `ip rule add ... from .../32 ...` must fail.
		if name == "ip" && uc3OvClRouteHas(args, "add") && uc3OvClRouteHas(args, "from") {
			return uc3OvClRouteFail()
		}
		return uc3OvClRouteOut("")
	})
	if err := w.addClientRoutingRule("10.100.113.4", 105); err == nil {
		t.Fatal("expected source rule add failure")
	}
}

func TestUc3OvClRouteAddClientRoutingRuleIPv6(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapExec(t, uc3OvClRouteAllOK)
	if err := w.addClientRoutingRuleIPv6("fd43:43:45::4", 105); err != nil {
		t.Fatalf("addClientRoutingRuleIPv6 = %v", err)
	}
}

func TestUc3OvClRouteEnsureClientForwardAccept(t *testing.T) {
	w := &WebSocketAgent{}
	// Rule present (-C succeeds) -> no add.
	uc3OvClRouteSwapExec(t, uc3OvClRouteAllOK)
	w.ensureClientForwardAccept("10.0.0.5")
	w.ensureClientForwardAccept("fd00::5")
	w.ensureClientForwardAccept("") // no-op
	// Rule absent (-C fails) -> add path (v4 + v6).
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "-C") {
			return uc3OvClRouteFail()
		}
		return uc3OvClRouteOut("")
	})
	w.ensureClientForwardAccept("10.0.0.5")
	w.ensureClientForwardAccept("fd00::5")
}

func TestUc3OvClRouteEnsureAllOverlayClientForwardAccepts(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "rule") && uc3OvClRouteHas(args, "list") {
			return uc3OvClRouteOut("1000:\tfrom 10.0.0.5 lookup overlay_client_105\n" +
				"1000:\tfrom fd00::5 lookup xproto_client_9\n" +
				"32766:\tfrom all lookup main")
		}
		return uc3OvClRouteOut("")
	})
	w.ensureAllOverlayClientForwardAccepts()
}

func TestUc3OvClRouteCleanupStaleMarkRules(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "-S") {
			return uc3OvClRouteOut(
				"-A PREROUTING -s 10.0.0.9/32 -j MARK --set-mark 0x64\n" +
					"-A PREROUTING -s 10.0.0.5/32 -j MARK --set-xmark 0x999/0xffffffff\n")
		}
		return uc3OvClRouteOut("")
	})
	// mark 0x64, current client 10.0.0.5 -> triggers both case1 and case2.
	w.cleanupStaleMarkRules("0x64", "10.0.0.5")
}

func TestUc3OvClRouteCleanupStaleMarkRulesIPv6(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "-S") {
			return uc3OvClRouteOut(
				"-A PREROUTING -s fd00::9/128 -j MARK --set-mark 0x64\n" +
					"-A PREROUTING -s fd00::5/128 -j MARK --set-mark 0x999\n")
		}
		return uc3OvClRouteOut("")
	})
	w.cleanupStaleMarkRulesIPv6("0x64", "fd00::5")
}

func TestUc3OvClRouteRemoveAllMarkRulesForMarkIPv6(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "-S") {
			return uc3OvClRouteOut("-A PREROUTING -s fd00::5 -j MARK --set-mark 0x64\n")
		}
		return uc3OvClRouteOut("")
	})
	w.removeAllMarkRulesForMarkIPv6("0x64")
}

func TestUc3OvClRouteRemoveIPv6RulesForTable(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "show") {
			return uc3OvClRouteOut(
				"1000:\tfrom fd00::5 lookup 105\n" +
					"999:\tfrom all fwmark 0x69 lookup 105\n")
		}
		return uc3OvClRouteOut("")
	})
	w.removeIPv6RulesForTable(105)
}

func TestUc3OvClRouteDisableRpFilter(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapExec(t, uc3OvClRouteAllOK)
	w.disableRpFilter()
}

// ----------------------------------------------------------------------------
// MASQUERADE helpers.
// ----------------------------------------------------------------------------

func TestUc3OvClRouteEnsureNATMasquerade(t *testing.T) {
	w := &WebSocketAgent{}
	// Invalid namespace format (no ns- prefix).
	uc3OvClRouteSwapExec(t, uc3OvClRouteAllOK)
	if err := w.ensureNATMasquerade(5, "badns"); err == nil {
		t.Fatal("expected invalid namespace error")
	}
	// Rule absent (-C fails) -> add path.
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "-C") {
			return uc3OvClRouteFail()
		}
		return uc3OvClRouteOut("")
	})
	if err := w.ensureNATMasquerade(5, "ns-tun0"); err != nil {
		t.Fatalf("ensureNATMasquerade add = %v", err)
	}
	// Rule present -> early return.
	uc3OvClRouteSwapExec(t, uc3OvClRouteAllOK)
	if err := w.ensureNATMasquerade(5, "ns-tun0"); err != nil {
		t.Fatalf("ensureNATMasquerade exists = %v", err)
	}
}

func TestUc3OvClRouteEnsureNATMasqueradeIPv6(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapExec(t, uc3OvClRouteAllOK)
	if err := w.ensureNATMasqueradeIPv6(5, "badns", "wireguard"); err == nil {
		t.Fatal("expected invalid namespace error")
	}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "-C") {
			return uc3OvClRouteFail()
		}
		return uc3OvClRouteOut("")
	})
	if err := w.ensureNATMasqueradeIPv6(5, "ns-tun0", "wireguard"); err != nil {
		t.Fatalf("ensureNATMasqueradeIPv6 add = %v", err)
	}
}

func TestUc3OvClRouteDetectExternalInterface(t *testing.T) {
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvClRouteOut("default via 10.0.0.1 dev eth9 proto static")
	})
	if got := detectExternalInterface(); got != "eth9" {
		t.Fatalf("detectExternalInterface = %q", got)
	}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvClRouteFail()
	})
	if got := detectExternalInterface(); got != "eth0" {
		t.Fatalf("detectExternalInterface fallback = %q", got)
	}
}

func TestUc3OvClRouteEnsureVIPSubnetMasquerade(t *testing.T) {
	w := &WebSocketAgent{}
	if err := w.ensureVIPSubnetMasquerade(""); err == nil {
		t.Fatal("expected error for empty subnet")
	}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "default") {
			return uc3OvClRouteOut("default via 10.0.0.1 dev eth0")
		}
		if uc3OvClRouteHas(args, "-C") {
			return uc3OvClRouteFail()
		}
		return uc3OvClRouteOut("")
	})
	if err := w.ensureVIPSubnetMasquerade("10.100.113.0/24"); err != nil {
		t.Fatalf("ensureVIPSubnetMasquerade = %v", err)
	}
}

func TestUc3OvClRouteEnsureVIPSubnetMasqueradeIPv6(t *testing.T) {
	w := &WebSocketAgent{}
	if err := w.ensureVIPSubnetMasqueradeIPv6(""); err != nil {
		t.Fatalf("empty VIP -> nil, got %v", err)
	}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		// swanctl --list-pools empty -> fallback /112; iptables -C fail -> add.
		if uc3OvClRouteHas(args, "-C") {
			return uc3OvClRouteFail()
		}
		return uc3OvClRouteOut("")
	})
	if err := w.ensureVIPSubnetMasqueradeIPv6("fd00::1"); err != nil {
		t.Fatalf("ensureVIPSubnetMasqueradeIPv6 = %v", err)
	}
}

func TestUc3OvClRouteEnsureVPNPoolMasqueradeIPv6(t *testing.T) {
	w := &WebSocketAgent{}
	if err := w.ensureVPNPoolMasqueradeIPv6(""); err != nil {
		t.Fatalf("empty -> nil, got %v", err)
	}
	if err := w.ensureVPNPoolMasqueradeIPv6("10.0.0.0/24"); err != nil {
		t.Fatalf("v4 -> nil, got %v", err)
	}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "-C") {
			return uc3OvClRouteFail()
		}
		return uc3OvClRouteOut("")
	})
	if err := w.ensureVPNPoolMasqueradeIPv6("fd00::/64"); err != nil {
		t.Fatalf("ensureVPNPoolMasqueradeIPv6 = %v", err)
	}
}

func TestUc3OvClRouteGetIPv6VIPSubnet(t *testing.T) {
	w := &WebSocketAgent{}
	if got := w.getIPv6VIPSubnet("not-an-ip"); got != "" {
		t.Fatalf("getIPv6VIPSubnet bad = %q", got)
	}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvClRouteOut("") // no pools -> /112 fallback
	})
	if got := w.getIPv6VIPSubnet("fd00::1"); got != "fd00::/112" {
		t.Fatalf("getIPv6VIPSubnet fallback = %q", got)
	}
}

// ----------------------------------------------------------------------------
// DNS pinning / cleanup.
// ----------------------------------------------------------------------------

func TestUc3OvClRouteCleanupCrossAgentDNSDNAT(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapExec(t, uc3OvClRouteAllOK)
	w.cleanupCrossAgentDNSDNAT([]string{"10.0.0.150/32", "fd00::150", ""})
	w.ensureCrossAgentDNSDNAT([]string{"10.0.0.150"})
}

func TestUc3OvClRoutePinPushedDNSRoutes(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "get") {
			return uc3OvClRouteOut("10.0.0.150 via 10.0.1.254 dev eth1 src 10.0.1.9")
		}
		if uc3OvClRouteHas(args, "-C") {
			return uc3OvClRouteFail() // MASQ absent -> add
		}
		return uc3OvClRouteOut("")
	})
	w.pinPushedDNSRoutes("105", []string{"10.0.0.150", ""})
}

func TestUc3OvClRoutePinPushedDNSRoutesLoopGuard(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "get") {
			// egress resolves to overlay veth -> refuse to pin (loop guard).
			return uc3OvClRouteOut("10.0.0.150 dev v0-5 src 10.200.5.146")
		}
		return uc3OvClRouteOut("")
	})
	w.pinPushedDNSRoutes("105", []string{"10.0.0.150"})
}

// ----------------------------------------------------------------------------
// setupClientRoutingTable (v4 + v6).
// ----------------------------------------------------------------------------

func TestUc3OvClRouteSetupClientRoutingTable(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapFiles(t)
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "link") && uc3OvClRouteHas(args, "show") {
			return uc3OvClRouteOut("12: v0-5: <BROADCAST,UP,LOWER_UP> state UP")
		}
		return uc3OvClRouteOut("")
	})
	if err := w.setupClientRoutingTable(105, "10.200.5.146", 5, nil); err != nil {
		t.Fatalf("setupClientRoutingTable = %v", err)
	}
}

func TestUc3OvClRouteSetupClientRoutingTableVethMissing(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapFiles(t)
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "link") && uc3OvClRouteHas(args, "show") {
			return uc3OvClRouteFail() // veth does not exist
		}
		return uc3OvClRouteOut("")
	})
	if err := w.setupClientRoutingTable(105, "10.200.5.146", 5, nil); err == nil {
		t.Fatal("expected error for missing veth")
	}
}

func TestUc3OvClRouteSetupClientRoutingTableIPv6(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case uc3OvClRouteHas(args, "netns"):
			return uc3OvClRouteOut("    inet6 fe80::2/64 scope link")
		case uc3OvClRouteHas(args, "link") && uc3OvClRouteHas(args, "show"):
			return uc3OvClRouteOut("12: v0-5@v1-5: <UP> link-netns nsFoo")
		}
		return uc3OvClRouteOut("")
	})
	if err := w.setupClientRoutingTableIPv6(105, "10.200.5.146", 5); err != nil {
		t.Fatalf("setupClientRoutingTableIPv6 = %v", err)
	}
}

// ----------------------------------------------------------------------------
// Bypass networks.
// ----------------------------------------------------------------------------

func TestUc3OvClRouteRemoveBypassRulesForClient(t *testing.T) {
	w := &WebSocketAgent{}
	if err := w.removeBypassRulesForClient(""); err != nil {
		t.Fatalf("empty -> nil, got %v", err)
	}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "list") {
			return uc3OvClRouteOut("500:\tfrom 10.0.0.5 to 10.10.0.0/24 lookup 50")
		}
		return uc3OvClRouteOut("")
	})
	if err := w.removeBypassRulesForClient("10.0.0.5/32"); err != nil {
		t.Fatalf("removeBypassRulesForClient = %v", err)
	}
}

func TestUc3OvClRouteAddBypassNetworkRule(t *testing.T) {
	w := &WebSocketAgent{}
	if err := w.addBypassNetworkRule("", "10.10.0.0/24", 105); err == nil {
		t.Fatal("expected error for empty client/network")
	}
	// Address-family mismatch (v4 client, v6 network): the kernel cannot express
	// this rule, so NO rule is installed. This must be reported as an error --
	// returning nil here would tell the caller the bypass network was applied
	// when it was not, and the caller would count it among the applied ones.
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvClRouteOut("10.10.0.0/24 dev eth1 scope link") // >10 -> table initialized
	})
	err := w.addBypassNetworkRule("10.0.0.5", "fd00::/64", 105)
	if err == nil {
		t.Fatal("address family mismatch must return an error, not a silent nil: " +
			"no ip rule is installed for a v6 network with a v4 client")
	}
	// The error must name the network that failed, so the operator can act on it.
	if !strings.Contains(err.Error(), "fd00::/64") {
		t.Fatalf("mismatch error must name the offending network, got %v", err)
	}
	// v4 happy path.
	if err := w.addBypassNetworkRule("10.0.0.5", "10.10.0.0/24", 105); err != nil {
		t.Fatalf("addBypassNetworkRule v4 = %v", err)
	}
}

func TestUc3OvClRouteEnsureBypassEgressMasquerade(t *testing.T) {
	w := &WebSocketAgent{}
	// Empty -> no-op.
	w.ensureBypassEgressMasquerade("", "", false)
	// Eligible egress -> add path.
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "show") {
			return uc3OvClRouteOut("10.10.0.0/24 via 10.0.1.254 dev eth1 scope link")
		}
		if uc3OvClRouteHas(args, "-C") {
			return uc3OvClRouteFail()
		}
		return uc3OvClRouteOut("")
	})
	w.ensureBypassEgressMasquerade("10.0.0.5", "10.10.0.0/24", false)
	// Ineligible egress (tun*) -> early return.
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "show") {
			return uc3OvClRouteOut("10.10.0.0/24 dev tun0 scope link")
		}
		return uc3OvClRouteOut("")
	})
	w.ensureBypassEgressMasquerade("10.0.0.5", "10.10.0.0/24", false)
}

func TestUc3OvClRouteEnsureBypassRouteIPv6(t *testing.T) {
	// Already present -> nil.
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "show") && !uc3OvClRouteHas(args, "default") {
			return uc3OvClRouteOut("fd00:10::/64 via fd00::1 dev eth0")
		}
		return uc3OvClRouteOut("")
	})
	if err := ensureBypassRouteIPv6("fd00:10::/64"); err != nil {
		t.Fatalf("ensureBypassRouteIPv6 present = %v", err)
	}
	// Absent -> resolve default gw -> add.
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "default") {
			return uc3OvClRouteOut("default via fd00::1 dev eth0 metric 1024")
		}
		if uc3OvClRouteHas(args, "show") {
			return uc3OvClRouteOut("") // table 50 lookup empty
		}
		return uc3OvClRouteOut("")
	})
	if err := ensureBypassRouteIPv6("fd00:10::/64"); err != nil {
		t.Fatalf("ensureBypassRouteIPv6 add = %v", err)
	}
}

func TestUc3OvClRouteGetDefaultIPv6Gateway(t *testing.T) {
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvClRouteOut("default via fd00::1 dev eth0 metric 1024 pref medium")
	})
	gw, dev, err := getDefaultIPv6Gateway()
	if err != nil || gw != "fd00::1" || dev != "eth0" {
		t.Fatalf("getDefaultIPv6Gateway = %q %q %v", gw, dev, err)
	}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvClRouteOut("") // no default route
	})
	if _, _, err := getDefaultIPv6Gateway(); err == nil {
		t.Fatal("expected error for no default route")
	}
}

func TestUc3OvClRouteEnsureBypassRoutingTable(t *testing.T) {
	w := &WebSocketAgent{}
	// Already initialized (>10 bytes) -> sync path.
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvClRouteOut("10.10.0.0/24 dev eth1 scope link proto kernel")
	})
	if err := w.ensureBypassRoutingTable(); err != nil {
		t.Fatalf("ensureBypassRoutingTable initialized = %v", err)
	}
	// Not initialized -> copy main routes.
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "main") {
			return uc3OvClRouteOut("10.10.0.0/24 dev eth1\ndefault via 10.0.0.1 dev eth0\n169.254.0.0/16 dev eth0\n")
		}
		if uc3OvClRouteHas(args, "50") {
			return uc3OvClRouteOut("") // empty -> init
		}
		return uc3OvClRouteOut("")
	})
	if err := w.ensureBypassRoutingTable(); err != nil {
		t.Fatalf("ensureBypassRoutingTable init = %v", err)
	}
}

func TestUc3OvClRouteSyncRoutingInterfaceRoutesFamily(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "main") {
			return uc3OvClRouteOut("10.10.0.0/24 dev wgRouter1\ndefault via 10.0.0.1 dev eth0\n")
		}
		return uc3OvClRouteOut("") // bypass table empty
	})
	w.syncRoutingInterfaceRoutesFamily("4")
	w.syncRoutingInterfaceRoutesFamily("6")
	w.syncRoutingInterfaceRoutesToBypassTable()
}

// ----------------------------------------------------------------------------
// Command handlers.
// ----------------------------------------------------------------------------

func TestUc3OvClRouteSetupOverlayClientRoutingCommandValidation(t *testing.T) {
	w := &WebSocketAgent{}
	if r := w.setupOverlayClientRoutingCommand(map[string]interface{}{}); r.Success {
		t.Fatal("missing client_peer_id should fail")
	}
	if r := w.setupOverlayClientRoutingCommand(map[string]interface{}{
		"client_peer_id": float64(1),
	}); r.Success {
		t.Fatal("missing exit_peer_id should fail")
	}
	if r := w.setupOverlayClientRoutingCommand(map[string]interface{}{
		"client_peer_id": float64(1),
		"exit_peer_id":   float64(2),
	}); r.Success {
		t.Fatal("missing exit_namespace should fail")
	}
}

func TestUc3OvClRouteRemoveOverlayClientRoutingCommand(t *testing.T) {
	w := &WebSocketAgent{}
	if r := w.removeOverlayClientRoutingCommand(map[string]interface{}{}); r.Success {
		t.Fatal("missing client_peer_id should fail")
	}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "list") {
			return uc3OvClRouteOut("")
		}
		return uc3OvClRouteOut("")
	})
	r := w.removeOverlayClientRoutingCommand(map[string]interface{}{
		"client_peer_id": float64(5),
		"client_ip":      "10.100.113.5",
	})
	if !r.Success {
		t.Fatalf("removeOverlayClientRoutingCommand = %+v", r)
	}
}

func TestUc3OvClRouteGetOverlayClientRoutingStatusCommand(t *testing.T) {
	w := &WebSocketAgent{}
	if r := w.getOverlayClientRoutingStatusCommand(map[string]interface{}{}); r.Success {
		t.Fatal("missing client_peer_id should fail")
	}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "list") {
			return uc3OvClRouteOut("1000:\tfrom 10.0.0.5 lookup 105\n500:\tfrom 10.0.0.5 to 10.10.0.0/24 lookup 50\n")
		}
		return uc3OvClRouteOut("default via 10.200.5.146 dev v0-5")
	})
	r := w.getOverlayClientRoutingStatusCommand(map[string]interface{}{"client_peer_id": float64(5)})
	if !r.Success {
		t.Fatalf("getOverlayClientRoutingStatusCommand = %+v", r)
	}
}

func TestUc3OvClRoutePruneOrphanBypassRulesCommand(t *testing.T) {
	w := &WebSocketAgent{}
	// Empty valid set -> skipped no-op.
	r := w.pruneOrphanBypassRulesCommand(map[string]interface{}{})
	if !r.Success {
		t.Fatalf("empty set = %+v", r)
	}
	// Non-empty valid set with one orphan.
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "list") {
			return uc3OvClRouteOut("500:\tfrom 10.0.0.9/32 to 10.10.0.0/24 lookup 50")
		}
		return uc3OvClRouteOut("")
	})
	r = w.pruneOrphanBypassRulesCommand(map[string]interface{}{
		"valid_ips": []interface{}{"10.0.0.1", "10.0.0.2/32"},
	})
	if !r.Success {
		t.Fatalf("pruneOrphanBypassRulesCommand = %+v", r)
	}
}

func TestUc3OvClRouteSyncBypassRoutingTableCommand(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "main") {
			return uc3OvClRouteOut("10.10.0.0/24 dev wgRouter1\n")
		}
		return uc3OvClRouteOut("10.10.0.0/24 dev eth1 scope link proto kernel") // >10 -> initialized
	})
	r := w.syncBypassRoutingTableCommand(map[string]interface{}{})
	if !r.Success {
		t.Fatalf("syncBypassRoutingTableCommand = %+v", r)
	}
}

func TestUc3OvClRouteUpdatePeerBypassNetworksCommand(t *testing.T) {
	w := &WebSocketAgent{}
	if r := w.updatePeerBypassNetworksCommand(map[string]interface{}{}); r.Success {
		t.Fatal("missing peer_id should fail")
	}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvClRouteOut("10.10.0.0/24 dev eth1 scope link proto kernel")
	})
	r := w.updatePeerBypassNetworksCommand(map[string]interface{}{
		"peer_id":         float64(5),
		"interface_name":  "wgShield1",
		"peer_allowed_ip": "10.100.113.5/32,fd43:43:45::5/128",
		"networks":        []interface{}{"10.10.0.0/24", "fd00:10::/64"},
	})
	if !r.Success {
		t.Fatalf("updatePeerBypassNetworksCommand = %+v", r)
	}
}

func TestUc3OvClRouteUpdateOverlayClientBypassNetworksCommand(t *testing.T) {
	w := &WebSocketAgent{}
	if r := w.updateOverlayClientBypassNetworksCommand(map[string]interface{}{}); r.Success {
		t.Fatal("missing client_id should fail")
	}
	if r := w.updateOverlayClientBypassNetworksCommand(map[string]interface{}{
		"client_id": float64(5),
	}); r.Success {
		t.Fatal("missing client_ip should fail")
	}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvClRouteOut("10.10.0.0/24 dev eth1 scope link proto kernel")
	})
	r := w.updateOverlayClientBypassNetworksCommand(map[string]interface{}{
		"client_id":       float64(5),
		"client_protocol": "openvpn",
		"interface_name":  "tun0",
		"client_ip":       "10.100.113.5",
		"client_ipv6":     "fd43:43:45::5",
		"networks":        []interface{}{"10.10.0.0/24", "fd00:10::/64"},
	})
	if !r.Success {
		t.Fatalf("updateOverlayClientBypassNetworksCommand = %+v", r)
	}
}

func TestUc3OvClRouteListOverlayClientRoutingCommand(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case uc3OvClRouteHas(args, "rule") && uc3OvClRouteHas(args, "list"):
			return uc3OvClRouteOut("1000:\tfrom 10.0.0.5 lookup overlay_client_105\n500:\tfrom 10.0.0.5 to 10.10.0.0/24 lookup 50\n")
		case uc3OvClRouteHas(args, "all"):
			return uc3OvClRouteOut("default via 10.200.5.146 dev v0-5 table overlay_client_105\n")
		case uc3OvClRouteHas(args, "-L"):
			return uc3OvClRouteOut("Chain PREROUTING (policy ACCEPT)")
		}
		return uc3OvClRouteOut("default via 10.200.5.146 dev v0-5")
	})
	r := w.listOverlayClientRoutingCommand(nil)
	if !r.Success {
		t.Fatalf("listOverlayClientRoutingCommand = %+v", r)
	}
}

func TestUc3OvClRouteRemoveOrphanRoutingArtefactsCommand(t *testing.T) {
	w := &WebSocketAgent{}
	if r := w.removeOrphanRoutingArtefactsCommand(map[string]interface{}{}); r.Success {
		t.Fatal("missing table_name should fail")
	}
	if r := w.removeOrphanRoutingArtefactsCommand(map[string]interface{}{
		"table_name": "main",
	}); r.Success {
		t.Fatal("non-overlay table_name should be rejected")
	}
	uc3OvClRouteSwapExec(t, uc3OvClRouteAllOK)
	r := w.removeOrphanRoutingArtefactsCommand(map[string]interface{}{
		"table_name": "overlay_client_105",
		"source_ip":  "10.100.113.5",
		"protocol":   "wireguard",
	})
	if !r.Success {
		t.Fatalf("removeOrphanRoutingArtefactsCommand = %+v", r)
	}
	// IPv6 source variant.
	r = w.removeOrphanRoutingArtefactsCommand(map[string]interface{}{
		"table_name": "xproto_client_9",
		"source_ip":  "fd43:43:45::5",
	})
	if !r.Success {
		t.Fatalf("removeOrphanRoutingArtefactsCommand v6 = %+v", r)
	}
}

// ----------------------------------------------------------------------------
// OpenVPN IPv6 reconciliation.
// ----------------------------------------------------------------------------

func TestUc3OvClRouteDiscoverOpenVPNTunIPv6Prefixes(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvClRouteOut("lo               UNKNOWN        ::1/128\n" +
			"tun0@if5         UP             fd00:99::1/64\n" +
			"eth0             UP             fe80::1/64\n")
	})
	got := w.discoverOpenVPNTunIPv6Prefixes()
	if len(got) != 1 || got[0] != "fd00:99::/64" {
		t.Fatalf("discoverOpenVPNTunIPv6Prefixes = %v", got)
	}
}

func TestUc3OvClRouteReconcileOVNIPv6ReturnRoutes(t *testing.T) {
	w := &WebSocketAgent{}
	// No OpenVPN prefixes -> early return.
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvClRouteOut("") // no tun interfaces
	})
	w.ReconcileOVNIPv6ReturnRoutes()
	// With a prefix and a discoverable veth namespace -> ensure loop runs.
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case uc3OvClRouteHas(args, "-br") && uc3OvClRouteHas(args, "addr"):
			return uc3OvClRouteOut("tun0@if5 UP fd00:99::1/64\n")
		case uc3OvClRouteHas(args, "-br") && uc3OvClRouteHas(args, "link"):
			return uc3OvClRouteOut("v0-5@if12 UP\nlo UNKNOWN\n")
		case uc3OvClRouteHas(args, "link") && uc3OvClRouteHas(args, "show"):
			return uc3OvClRouteOut("12: v0-5@v1-5: <UP> link-netns nsFoo")
		case uc3OvClRouteHas(args, "list"):
			return uc3OvClRouteOut("nsFoo\n")
		case uc3OvClRouteHas(args, "scope") && uc3OvClRouteHas(args, "link"):
			return uc3OvClRouteOut("    inet6 fe80::1/64 scope link")
		}
		return uc3OvClRouteOut("")
	})
	w.ReconcileOVNIPv6ReturnRoutes()
}

// ----------------------------------------------------------------------------
// wg/awg-backed client IP lookups (execCommand via wgShowInterface).
// ----------------------------------------------------------------------------

func TestUc3OvClRouteGetClientWireGuardIP(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvClRouteOut("PUBKEYAAA\t10.100.113.6/32,fd43:43:45::6/128\n")
	})
	got, err := w.getClientWireGuardIP("wgShield1", 6)
	if err != nil || got != "10.100.113.6" {
		t.Fatalf("getClientWireGuardIP = %q err=%v", got, err)
	}
}

func TestUc3OvClRouteGetClientIPv6FromPeer(t *testing.T) {
	w := &WebSocketAgent{}
	if w.getClientIPv6FromPeer("", "10.0.0.1") != "" {
		t.Fatal("empty interface -> empty")
	}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvClRouteOut("PUBKEYAAA\t10.100.113.6/32\tfd43:43:45::6/128\n")
	})
	if got := w.getClientIPv6FromPeer("wgShield1", "10.100.113.6/32"); got != "fd43:43:45::6" {
		t.Fatalf("getClientIPv6FromPeer = %q", got)
	}
}

func TestUc3OvClRouteEnsureBypassRouteIPv4(t *testing.T) {
	// Non-public destinations never touch the routing table.
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		t.Fatalf("unexpected command for non-public destination: %s %v", name, args)
		return nil
	})
	for _, n := range []string{"10.10.10.0/24", "192.168.9.0/24", "172.16.0.0/12", "100.64.1.0/24", "127.0.0.1", "169.254.0.0/16"} {
		if err := ensureBypassRouteIPv4(n); err != nil {
			t.Fatalf("ensureBypassRouteIPv4(%s) = %v", n, err)
		}
	}
	if err := ensureBypassRouteIPv4("not-a-network"); err == nil {
		t.Fatal("expected error for invalid network")
	}

	// Already covered by table 50 -> nothing added.
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc3OvClRouteHas(args, "match") {
			return uc3OvClRouteOut("203.0.113.0/29 via 192.0.2.1 dev eth0")
		}
		t.Fatalf("unexpected command when route present: %v", args)
		return nil
	})
	if err := ensureBypassRouteIPv4("203.0.113.0/29"); err != nil {
		t.Fatalf("ensureBypassRouteIPv4 present = %v", err)
	}

	// Absent -> route added via the default gateway, onlink carried over,
	// bare host address normalised to /32.
	var added []string
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case uc3OvClRouteHas(args, "match"):
			return uc3OvClRouteOut("")
		case uc3OvClRouteHas(args, "default"):
			return uc3OvClRouteOut("default via 172.31.1.1 dev eth0 onlink")
		case uc3OvClRouteHas(args, "add"):
			added = args
		}
		return uc3OvClRouteOut("")
	})
	if err := ensureBypassRouteIPv4("203.0.113.1"); err != nil {
		t.Fatalf("ensureBypassRouteIPv4 add = %v", err)
	}
	want := "-4 route add 203.0.113.1/32 via 172.31.1.1 dev eth0 onlink table 50"
	if got := strings.Join(added, " "); got != want {
		t.Fatalf("route add args = %q, want %q", got, want)
	}

	// Add fails -> error reported; "File exists" is success.
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case uc3OvClRouteHas(args, "match"):
			return uc3OvClRouteOut("")
		case uc3OvClRouteHas(args, "default"):
			return uc3OvClRouteOut("default via 192.0.2.1 dev eth0")
		}
		return exec.Command("sh", "-c", "echo 'RTNETLINK answers: File exists'; exit 2")
	})
	if err := ensureBypassRouteIPv4("203.0.113.0/29"); err != nil {
		t.Fatalf("File exists must be success, got %v", err)
	}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case uc3OvClRouteHas(args, "match"):
			return uc3OvClRouteOut("")
		case uc3OvClRouteHas(args, "default"):
			return uc3OvClRouteOut("")
		}
		return uc3OvClRouteOut("")
	})
	if err := ensureBypassRouteIPv4("203.0.113.0/29"); err == nil {
		t.Fatal("expected error without default route")
	}
}

func TestUc3OvClRouteGetDefaultIPv4Gateway(t *testing.T) {
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvClRouteOut("default via 198.51.100.162 dev eth0 \n")
	})
	gw, dev, onlink, err := getDefaultIPv4Gateway()
	if err != nil || gw != "198.51.100.162" || dev != "eth0" || onlink {
		t.Fatalf("getDefaultIPv4Gateway = %q %q %v %v", gw, dev, onlink, err)
	}
	uc3OvClRouteSwapExec(t, func(name string, args ...string) *exec.Cmd { return uc3OvClRouteFail() })
	if _, _, _, err := getDefaultIPv4Gateway(); err == nil {
		t.Fatal("expected error when ip fails")
	}
}
