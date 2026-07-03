package main

import (
	"os/exec"
	"strings"
	"testing"
)

// ============================================================================
// Coverage tests for cmd/agent/overlay_endpoint_routes.go
//
// The overlay endpoint-route helpers shell out through the package-level
// `execCommand` var (directly and via wgShowInterface). By swapping that var
// for a fake that runs `printf`/`false`, we exercise the output parsers and
// success/error branches without any real kernel/netns state.
//
// CRITICAL: execCommand is a process-global var. These tests MUST NOT run in
// parallel and MUST always restore the original via t.Cleanup.
// ============================================================================

// uc3OvlEndpFakeExec swaps execCommand so every invocation returns a command
// that prints `output` verbatim (exit 0). printf "%s" prints its argument
// literally, preserving embedded tabs and newlines.
func uc3OvlEndpFakeExec(t *testing.T, output string) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", output)
	}
}

// uc3OvlEndpFailExec swaps execCommand so every invocation fails (non-zero
// exit, empty output).
func uc3OvlEndpFailExec(t *testing.T) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}
}

// ----------------------------------------------------------------------------
// Pure helpers
// ----------------------------------------------------------------------------

func TestUc3OvlEndpIsIPAddress(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"1.2.3.4", true},
		{"10.200.220.129", true},
		{"example.com", false},
		{"1.2.3", false},
		{"1.2.3.", false},
		{"1.a.3.4", false},
		{"", false},
		{"1.2.3.4.5", false},
	}
	for _, c := range cases {
		if got := isIPAddress(c.in); got != c.want {
			t.Errorf("isIPAddress(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestUc3OvlEndpExtractEndpointIPFromConfig(t *testing.T) {
	ip := extractEndpointIPFromConfig("[Peer]\nEndpoint = 1.2.3.4:51820\n")
	if ip != "1.2.3.4" {
		t.Errorf("expected 1.2.3.4, got %q", ip)
	}

	host := extractEndpointIPFromConfig("[Peer]\nEndpoint = vpn.example.com:51820\n")
	if host != "" {
		t.Errorf("hostname endpoint should yield empty, got %q", host)
	}

	none := extractEndpointIPFromConfig("[Interface]\nPrivateKey = abc\n")
	if none != "" {
		t.Errorf("no endpoint should yield empty, got %q", none)
	}
}

func TestUc3OvlEndpAddEndpointRouteToConfig(t *testing.T) {
	// Case: no endpoint -> unchanged.
	noEP := "[Interface]\nPrivateKey = abc\n"
	if out := AddEndpointRouteToConfig(noEP, 42, "peer1", ""); out != noEP {
		t.Errorf("config without endpoint should be unchanged")
	}

	// Case: Table=off + [Peer], explicit vethSubnet -> PostUp + PreDown added.
	cfg := "[Interface]\nPrivateKey = abc\nTable = off\n\n[Peer]\nEndpoint = 1.2.3.4:51820\n"
	out := AddEndpointRouteToConfig(cfg, 42, "peer1", "10.200.220.128/28")
	if !strings.Contains(out, "PostUp = ip route add 1.2.3.4") {
		t.Errorf("expected PostUp route add, got:\n%s", out)
	}
	if !strings.Contains(out, "PreDown = ip route del 1.2.3.4") {
		t.Errorf("expected PreDown route del, got:\n%s", out)
	}

	// Case: fallback calculation path (empty vethSubnet).
	out2 := AddEndpointRouteToConfig(cfg, 7, "peer7", "")
	if !strings.Contains(out2, "PostUp = ip route add 1.2.3.4") {
		t.Errorf("fallback path should still add route, got:\n%s", out2)
	}

	// Case: route already present -> unchanged.
	already := "[Interface]\nPostUp = ip route add 1.2.3.4 via 10.0.0.1 dev v1-42\n[Peer]\nEndpoint = 1.2.3.4:51820\n"
	if out3 := AddEndpointRouteToConfig(already, 42, "peer1", "10.200.220.128/28"); out3 != already {
		t.Errorf("config already containing route should be unchanged")
	}

	// Case: endpoint but no Table/[Peer] -> PostUp appended at end.
	noPeer := "[Interface]\nEndpoint = 1.2.3.4:51820\n"
	out4 := AddEndpointRouteToConfig(noPeer, 42, "peer1", "10.200.220.128/28")
	if !strings.Contains(out4, "PostUp = ip route add 1.2.3.4") {
		t.Errorf("no-peer path should append PostUp, got:\n%s", out4)
	}
}

// ----------------------------------------------------------------------------
// System-IP parsers
// ----------------------------------------------------------------------------

func TestUc3OvlEndpGetVethHostIPFromSystem(t *testing.T) {
	m := &OverlayStartupManager{}

	uc3OvlEndpFakeExec(t, "5: v0-42: <BROADCAST>\n    inet 10.200.220.129/28 brd 10.200.220.143 scope global v0-42\n")
	if ip := m.getVethHostIPFromSystem(42); ip != "10.200.220.129" {
		t.Errorf("expected 10.200.220.129, got %q", ip)
	}

	uc3OvlEndpFailExec(t)
	if ip := m.getVethHostIPFromSystem(42); ip != "" {
		t.Errorf("error should yield empty, got %q", ip)
	}

	uc3OvlEndpFakeExec(t, "5: v0-42: <BROADCAST>\n    link/ether aa:bb\n")
	if ip := m.getVethHostIPFromSystem(42); ip != "" {
		t.Errorf("no inet line should yield empty, got %q", ip)
	}
}

func TestUc3OvlEndpFindNamespaceVeth1(t *testing.T) {
	m := &OverlayStartupManager{}

	uc3OvlEndpFakeExec(t, "1: lo: <LOOPBACK>\n5: v1-42@if4: <BROADCAST>\n")
	if v := m.findNamespaceVeth1("ns-peer1"); v != "v1-42" {
		t.Errorf("expected v1-42, got %q", v)
	}

	uc3OvlEndpFailExec(t)
	if v := m.findNamespaceVeth1("ns-peer1"); v != "" {
		t.Errorf("error should yield empty, got %q", v)
	}

	uc3OvlEndpFakeExec(t, "1: lo: <LOOPBACK>\n2: eth0: <BROADCAST>\n")
	if v := m.findNamespaceVeth1("ns-peer1"); v != "" {
		t.Errorf("no v1-* should yield empty, got %q", v)
	}
}

func TestUc3OvlEndpGetVethHostIPForNamespace(t *testing.T) {
	m := &OverlayStartupManager{}

	// A single crafted line satisfies both findNamespaceVeth1 (fields[1]=v1 name)
	// and the addr parse (fields[3]=ip/mask).
	uc3OvlEndpFakeExec(t, "5: v1-42@if4: inet 10.200.220.129/28 scope global\n")
	if ip := m.getVethHostIPForNamespace("ns-peer1"); ip != "10.200.220.129" {
		t.Errorf("expected 10.200.220.129, got %q", ip)
	}

	uc3OvlEndpFailExec(t)
	if ip := m.getVethHostIPForNamespace("ns-peer1"); ip != "" {
		t.Errorf("no veth should yield empty, got %q", ip)
	}
}

func TestUc3OvlEndpGetWireGuardClientInterfaces(t *testing.T) {
	m := &OverlayStartupManager{}

	uc3OvlEndpFakeExec(t, "1: lo: <LOOPBACK>\n3: wgShield1: <BROADCAST>\n4: awgShield2@if5: <BROADCAST>\n5: eth0: <BROADCAST>\n6: wgRouter1: <BROADCAST>\n")
	got := m.getWireGuardClientInterfaces()
	if len(got) != 2 || got[0] != "wgShield1" || got[1] != "awgShield2" {
		t.Errorf("expected [wgShield1 awgShield2], got %v", got)
	}

	uc3OvlEndpFailExec(t)
	if got := m.getWireGuardClientInterfaces(); len(got) != 0 {
		t.Errorf("error should yield no interfaces, got %v", got)
	}
}

func TestUc3OvlEndpGetPeerIDFromNamespace(t *testing.T) {
	m := &OverlayStartupManager{}

	uc3OvlEndpFakeExec(t, "1: lo: <LOOPBACK>\n5: v1-42@if4: <BROADCAST>\n")
	if id := m.getPeerIDFromNamespace("peer1"); id != 42 {
		t.Errorf("expected 42, got %d", id)
	}

	uc3OvlEndpFailExec(t)
	if id := m.getPeerIDFromNamespace("peer1"); id != 0 {
		t.Errorf("error should yield 0, got %d", id)
	}

	uc3OvlEndpFakeExec(t, "1: lo: <LOOPBACK>\n2: eth0: <BROADCAST>\n")
	if id := m.getPeerIDFromNamespace("peer1"); id != 0 {
		t.Errorf("no v1-* should yield 0, got %d", id)
	}
}

func TestUc3OvlEndpGetVPNIPv4SubnetsNilAgent(t *testing.T) {
	m := &OverlayStartupManager{}
	if s := m.getVPNIPv4Subnets(); s != nil {
		t.Errorf("nil agent should yield nil subnets, got %v", s)
	}
}

func TestUc3OvlEndpGetVPNIPv6SubnetsNilAgent(t *testing.T) {
	m := &OverlayStartupManager{}

	// Phase 1 parses `ip -6 addr show` (no agent required).
	uc3OvlEndpFakeExec(t, "3: wgShield1: <BROADCAST>\n    inet6 fd43:43:45::1/64 scope global\n")
	got := m.getVPNIPv6Subnets()
	if len(got) != 1 || got[0] != "fd43:43:45::/64" {
		t.Errorf("expected [fd43:43:45::/64], got %v", got)
	}

	uc3OvlEndpFailExec(t)
	if got := m.getVPNIPv6Subnets(); len(got) != 0 {
		t.Errorf("error should yield no subnets, got %v", got)
	}
}

// ----------------------------------------------------------------------------
// Endpoint-route ensure/replace
// ----------------------------------------------------------------------------

func TestUc3OvlEndpEnsureEndpointRoute(t *testing.T) {
	m := &OverlayStartupManager{}

	// Empty vethHostIP -> early return (no exec at all).
	m.ensureEndpointRoute("ns-peer1", "peer1", "")

	// wgShowInterface fails -> debug + return.
	uc3OvlEndpFailExec(t)
	m.ensureEndpointRoute("ns-peer1", "peer1", "10.0.0.1")

	// Route already correct: output serves both the endpoint dump and the
	// `ip route get` result (contains "via 10.0.0.1").
	uc3OvlEndpFakeExec(t, "pubkey\t1.2.3.4:51820\nvia 10.0.0.1 dev v1-42\n")
	m.ensureEndpointRoute("ns-peer1", "peer1", "10.0.0.1")

	// Route missing/incorrect -> replace + flush (both succeed via printf).
	uc3OvlEndpFakeExec(t, "pubkey\t1.2.3.4:51820\n")
	m.ensureEndpointRoute("ns-peer1", "peer1", "10.99.99.99")
}

func TestUc3OvlEndpAddEndpointRouteAfterWGStart(t *testing.T) {
	m := &OverlayStartupManager{}

	// Success: endpoint parsed, replace + flush run.
	uc3OvlEndpFakeExec(t, "pubkey\t1.2.3.4:51820\n")
	if err := m.addEndpointRouteAfterWGStart("ns-peer1", "peer1", "10.0.0.1"); err != nil {
		t.Errorf("expected nil error, got %v", err)
	}

	// wgShowInterface error -> "failed to get endpoints".
	uc3OvlEndpFailExec(t)
	if err := m.addEndpointRouteAfterWGStart("ns-peer1", "peer1", "10.0.0.1"); err == nil {
		t.Errorf("expected error when wg show fails")
	}

	// No endpoint in output -> "no endpoint found".
	uc3OvlEndpFakeExec(t, "noendpointhere\n")
	if err := m.addEndpointRouteAfterWGStart("ns-peer1", "peer1", "10.0.0.1"); err == nil {
		t.Errorf("expected error when no endpoint present")
	}
}

// ----------------------------------------------------------------------------
// Namespace NAT / routing
// ----------------------------------------------------------------------------

func TestUc3OvlEndpEnsureNamespaceNAT(t *testing.T) {
	m := &OverlayStartupManager{}

	// Success: -C checks pass (rule "exists") -> add branches skipped.
	uc3OvlEndpFakeExec(t, "")
	m.ensureNamespaceNAT("ns-peer1", "wgShield1")

	// Failure: -C checks fail -> add branches run (also fail, logged).
	uc3OvlEndpFailExec(t)
	m.ensureNamespaceNAT("ns-peer1", "wgShield1")
}

func TestUc3OvlEndpEnsureNamespaceIPv4Routing(t *testing.T) {
	m := &OverlayStartupManager{}

	// No v1-* veth -> early return.
	uc3OvlEndpFailExec(t)
	m.ensureNamespaceIPv4Routing("ns-peer1", "10.0.0.1")

	// veth found, explicit host IP, nil agent -> empty subnet loop.
	uc3OvlEndpFakeExec(t, "5: v1-42@if4: <BROADCAST>\n")
	m.ensureNamespaceIPv4Routing("ns-peer1", "10.0.0.1")

	// veth found, empty host IP -> fallback discovery via paired v0 addr.
	uc3OvlEndpFakeExec(t, "5: v1-42@if4: inet 10.200.220.129/28 scope global\n")
	m.ensureNamespaceIPv4Routing("ns-peer1", "")
}

func TestUc3OvlEndpEnsureNamespaceIPv6Routing(t *testing.T) {
	m := &OverlayStartupManager{}

	// No host link-local -> early return.
	uc3OvlEndpFailExec(t)
	m.ensureNamespaceIPv6Routing("ns-peer1", "peer1", 42)

	// Host link-local present, empty subnet + interface sets -> full pass.
	uc3OvlEndpFakeExec(t, "    inet6 fe80::1/64 scope link\n")
	m.ensureNamespaceIPv6Routing("ns-peer1", "peer1", 42)
}

func TestUc3OvlEndpEnsureDNSRoutes(t *testing.T) {
	// Nil agent -> no DNS networks -> warning + return.
	mNil := &OverlayStartupManager{}
	uc3OvlEndpFakeExec(t, "")
	mNil.ensureDNSRoutes("ns-peer1", "10.0.0.1")

	// Agent with DNS networks -> add-route loop executes.
	agent := &WebSocketAgent{}
	agent.SetDNSNetworks([]string{"10.100.10.0/24"})
	m := &OverlayStartupManager{agent: agent}

	// add succeeds (printf) -> "Added DNS route" branch.
	uc3OvlEndpFakeExec(t, "")
	m.ensureDNSRoutes("ns-peer1", "10.0.0.1")

	// add fails then replace fails -> warning branch.
	uc3OvlEndpFailExec(t)
	m.ensureDNSRoutes("ns-peer1", "10.0.0.1")
}

// ----------------------------------------------------------------------------
// Orchestrators
// ----------------------------------------------------------------------------

func TestUc3OvlEndpEnsureEndpointRouteForRunningNamespace(t *testing.T) {
	m := &OverlayStartupManager{} // nil agent, nil state

	// Output serves getVethHostIPFromSystem (inet line), wgShowInterface
	// (endpoint line) and findNamespaceVeth1 (v1-* line) simultaneously.
	out := "pubkey\t1.2.3.4:51820\n5: v1-42@if4: <BROADCAST>\n    inet 10.200.220.129/28 scope global\n"
	uc3OvlEndpFakeExec(t, out)
	// peerID passed explicitly; getVethHostIPFromSystem returns non-empty so
	// the nil m.state is never dereferenced.
	m.ensureEndpointRouteForRunningNamespace("peer1", 42)
}

func TestUc3OvlEndpRefreshAllNamespaceReturnRoutes(t *testing.T) {
	m := &OverlayStartupManager{}

	// netns list fails on both attempts -> warning + return.
	uc3OvlEndpFailExec(t)
	m.RefreshAllNamespaceReturnRoutes()

	// One ns-* namespace with a v1-* interface and an inet line so peerID and
	// veth host IP both resolve -> refreshed path runs end to end.
	out := "ns-peer1\n5: v1-42@if4: <BROADCAST>\n    inet 10.200.220.129/28 scope global\n"
	uc3OvlEndpFakeExec(t, out)
	m.RefreshAllNamespaceReturnRoutes()
}
