package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// ============================================================================
// Tests for cmd/agent/websocket_agent_cross_protocol_routing.go
//
// These exercise the cross-protocol overlay routing command handlers, their
// exec/file shell-out paths (via the package-level swappable vars), and the
// pure parsers. NEVER call t.Parallel() here: the swapped vars are process
// globals; every swap is restored via t.Cleanup.
// ============================================================================

// uc4CrossProtoOut returns an exec.Cmd whose .Output()/.CombinedOutput()/.Run()
// yields the given string verbatim on stdout with exit code 0.
func uc4CrossProtoOut(s string) *exec.Cmd { return exec.Command("printf", "%s", s) }

// uc4CrossProtoFail returns an exec.Cmd that exits non-zero (error branch).
func uc4CrossProtoFail() *exec.Cmd { return exec.Command("false") }

// uc4CrossProtoHas reports whether args contains sub.
func uc4CrossProtoHas(args []string, sub string) bool {
	for _, a := range args {
		if a == sub {
			return true
		}
	}
	return false
}

// uc4CrossProtoSwapExec swaps execCommand and restores it on cleanup.
func uc4CrossProtoSwapExec(t *testing.T, fn func(string, ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// uc4CrossProtoSwapFiles neutralizes the file-with-sudo primitives.
func uc4CrossProtoSwapFiles(t *testing.T) {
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

// uc4CrossProtoAllOK is a universal mock: everything succeeds with empty output.
func uc4CrossProtoAllOK(string, ...string) *exec.Cmd { return uc4CrossProtoOut("") }

// uc4CmdsContainSeq reports whether any recorded command (name+args, flattened)
// contains seq as a contiguous subsequence.
func uc4CmdsContainSeq(cmds [][]string, seq ...string) bool {
	for _, c := range cmds {
		if len(seq) > len(c) {
			continue
		}
		for i := 0; i+len(seq) <= len(c); i++ {
			match := true
			for j := range seq {
				if c[i+j] != seq[j] {
					match = false
					break
				}
			}
			if match {
				return true
			}
		}
	}
	return false
}

// ----------------------------------------------------------------------------
// Pure parsers.
// ----------------------------------------------------------------------------

func TestUc4CrossProtoExtractClientIPFromNetwork(t *testing.T) {
	if got := extractClientIPFromNetwork("10.8.0.2/24"); got != "10.8.0.2" {
		t.Fatalf("extractClientIPFromNetwork v4 = %q", got)
	}
	if got := extractClientIPFromNetwork("fd43:43:45::6/128"); got != "fd43:43:45::6" {
		t.Fatalf("extractClientIPFromNetwork v6 = %q", got)
	}
	if got := extractClientIPFromNetwork("10.8.0.2"); got != "10.8.0.2" {
		t.Fatalf("extractClientIPFromNetwork bare = %q", got)
	}
	if extractClientIPFromNetwork("") != "" {
		t.Fatal("empty -> empty")
	}
	if extractClientIPFromNetwork("not-an-ip/24") != "" {
		t.Fatal("garbage -> empty")
	}
}

func TestUc4CrossProtoExtractIPFromVeth(t *testing.T) {
	if got := extractIPFromVeth("10.200.1.2/30"); got != "10.200.1.2" {
		t.Fatalf("extractIPFromVeth cidr = %q", got)
	}
	if got := extractIPFromVeth("10.200.1.2"); got != "10.200.1.2" {
		t.Fatalf("extractIPFromVeth bare = %q", got)
	}
	if extractIPFromVeth("v1-123") != "" {
		t.Fatal("device name -> empty")
	}
	if extractIPFromVeth("") != "" {
		t.Fatal("empty -> empty")
	}
}

// ----------------------------------------------------------------------------
// getOpenVPNNamespaceGateway — state-hit vs calculation fallback.
// ----------------------------------------------------------------------------

func TestUc4CrossProtoGetOpenVPNNamespaceGatewayFromState(t *testing.T) {
	w := &WebSocketAgent{overlayState: NewOverlayState("agent-x")}
	w.overlayState.Namespaces["ovpn-a"] = &OverlayNamespaceEntry{
		PeerID:     5,
		VethSubnet: "10.156.248.0/28",
	}
	got := w.getOpenVPNNamespaceGateway("ovpn-a", 5)
	if got == "" || !strings.HasPrefix(got, "10.156.248.") {
		t.Fatalf("getOpenVPNNamespaceGateway state = %q", got)
	}
}

func TestUc4CrossProtoGetOpenVPNNamespaceGatewayFallback(t *testing.T) {
	w := &WebSocketAgent{overlayState: NewOverlayState("agent-x")}
	// No matching entry -> calculation fallback.
	got := w.getOpenVPNNamespaceGateway("ovpn-b", 7)
	if got == "" {
		t.Fatal("getOpenVPNNamespaceGateway fallback empty")
	}
}

// ----------------------------------------------------------------------------
// setupCrossProtocolRoutingTable — WireGuard exit, OpenVPN exit (device exists),
// OpenVPN exit (fallback to WG naming).
// ----------------------------------------------------------------------------

func TestUc4CrossProtoSetupRoutingTableWireGuardExit(t *testing.T) {
	w := &WebSocketAgent{}
	uc4CrossProtoSwapFiles(t)
	uc4CrossProtoSwapExec(t, uc4CrossProtoAllOK)
	if err := w.setupCrossProtocolRoutingTable(6001, "10.200.5.146", 5, "wireguard", ""); err != nil {
		t.Fatalf("setupCrossProtocolRoutingTable wg = %v", err)
	}
}

// TestExitVethNames locks the single naming authority: WireGuard exits use
// v0-<id>/v1-<id>, OpenVPN exits use v0-ovpn-<id>/v1-ovpn-<id>.
func TestExitVethNames(t *testing.T) {
	cases := []struct {
		proto            string
		id               int
		wantHost, wantNs string
	}{
		{"wireguard", 5, "v0-5", "v1-5"},
		{"openvpn", 5, "v0-ovpn-5", "v1-ovpn-5"},
		{"openvpn", 123, "v0-ovpn-123", "v1-ovpn-123"},
	}
	for _, tc := range cases {
		host, ns := exitVethNames(tc.proto, tc.id)
		if host != tc.wantHost || ns != tc.wantNs {
			t.Fatalf("exitVethNames(%q,%d) = (%q,%q), want (%q,%q)",
				tc.proto, tc.id, host, ns, tc.wantHost, tc.wantNs)
		}
	}
}

// TestUc4CrossProtoSetupRoutingTableOpenVPNExitUsesOvpnDev proves that an
// OpenVPN exit routes via the real OpenVPN veth (v0-ovpn-<id>) and never via
// the WireGuard name (v0-<id>) nor the old transposed non-existent name
// (ovpn-v0-<id>). Replaces the obsolete DeviceExists/Fallback tests whose
// fallback behavior has been removed.
func TestUc4CrossProtoSetupRoutingTableOpenVPNExitUsesOvpnDev(t *testing.T) {
	w := &WebSocketAgent{}
	uc4CrossProtoSwapFiles(t)
	var cmds [][]string
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		cmds = append(cmds, append([]string{name}, args...))
		return uc4CrossProtoOut("")
	})
	if err := w.setupCrossProtocolRoutingTable(5005, "10.200.5.146", 5, "openvpn", ""); err != nil {
		t.Fatalf("setupCrossProtocolRoutingTable ovpn = %v", err)
	}
	if !uc4CmdsContainSeq(cmds, "ip", "route", "add", "default", "via", "10.200.5.146", "dev", "v0-ovpn-5", "table", "5005") {
		t.Fatalf("expected default route dev v0-ovpn-5 table 5005, got: %v", cmds)
	}
	for _, c := range cmds {
		if uc4CrossProtoHas(c, "v0-5") {
			t.Fatalf("command used WireGuard dev v0-5 for an OpenVPN exit: %v", c)
		}
		if uc4CrossProtoHas(c, "ovpn-v0-5") {
			t.Fatalf("command used removed transposed dev ovpn-v0-5: %v", c)
		}
	}
}

// TestUc4CrossProtoSetupRoutingTablePrefersVethHost proves the gateway-sent
// veth_host wins over the locally-computed name.
func TestUc4CrossProtoSetupRoutingTablePrefersVethHost(t *testing.T) {
	w := &WebSocketAgent{}
	uc4CrossProtoSwapFiles(t)
	var cmds [][]string
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		cmds = append(cmds, append([]string{name}, args...))
		return uc4CrossProtoOut("")
	})
	if err := w.setupCrossProtocolRoutingTable(5005, "10.200.5.146", 5, "openvpn", "v0-ovpn-9"); err != nil {
		t.Fatalf("setupCrossProtocolRoutingTable prefers veth_host = %v", err)
	}
	if !uc4CmdsContainSeq(cmds, "ip", "route", "add", "default", "via", "10.200.5.146", "dev", "v0-ovpn-9", "table", "5005") {
		t.Fatalf("expected default route dev v0-ovpn-9 (gateway-sent) table 5005, got: %v", cmds)
	}
	// No route-table plumbing command may use the computed v0-ovpn-5: the
	// gateway-sent veth_host must win. (The IPv6 link-local resolver legitimately
	// still queries the computed device via `ip [-6] addr/link show` — it keys
	// off exitProtocol+exitID, not veth_host — so we exempt those show commands.)
	for _, c := range cmds {
		if uc4CrossProtoHas(c, "route") && uc4CrossProtoHas(c, "table") && uc4CrossProtoHas(c, "v0-ovpn-5") {
			t.Fatalf("gateway-sent veth_host ignored, route table used computed v0-ovpn-5: %v", c)
		}
	}
}

func TestUc4CrossProtoSetupRoutingTableAddAndReplaceFail(t *testing.T) {
	w := &WebSocketAgent{}
	uc4CrossProtoSwapFiles(t)
	// default-route add AND replace both fail -> error return.
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc4CrossProtoHas(args, "default") &&
			(uc4CrossProtoHas(args, "add") || uc4CrossProtoHas(args, "replace")) {
			return uc4CrossProtoFail()
		}
		return uc4CrossProtoOut("")
	})
	if err := w.setupCrossProtocolRoutingTable(6001, "10.200.5.146", 5, "wireguard", ""); err == nil {
		t.Fatal("expected default-route add+replace failure")
	}
}

func TestUc4CrossProtoSetupRoutingTableWithIPv6LinkLocal(t *testing.T) {
	w := &WebSocketAgent{}
	uc4CrossProtoSwapFiles(t)
	// getNamespaceVethLinkLocalIPv6ForExit resolves a fe80 -> IPv6 default add path.
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case uc4CrossProtoHas(args, "netns"):
			return uc4CrossProtoOut("    inet6 fe80::2/64 scope link")
		case uc4CrossProtoHas(args, "link") && uc4CrossProtoHas(args, "show"):
			return uc4CrossProtoOut("12: v0-5@v1-5: <UP> link-netns nsFoo")
		}
		return uc4CrossProtoOut("")
	})
	if err := w.setupCrossProtocolRoutingTable(6001, "10.200.5.146", 5, "wireguard", ""); err != nil {
		t.Fatalf("setupCrossProtocolRoutingTable v6 = %v", err)
	}
}

// ----------------------------------------------------------------------------
// ensureCrossProtocolNATMasquerade — WG exit, OpenVPN exit, invalid namespace.
// ----------------------------------------------------------------------------

func TestUc4CrossProtoEnsureNATMasqueradeInvalidNamespace(t *testing.T) {
	w := &WebSocketAgent{}
	uc4CrossProtoSwapExec(t, uc4CrossProtoAllOK)
	// WG exit with namespace lacking ns- prefix -> tunnelInterface == namespace -> error.
	if err := w.ensureCrossProtocolNATMasquerade("wgShield1", "wireguard", ""); err == nil {
		t.Fatal("expected invalid namespace error")
	}
}

func TestUc4CrossProtoEnsureNATMasqueradeWireGuardExists(t *testing.T) {
	w := &WebSocketAgent{}
	// -C succeeds -> rule already present -> nil.
	uc4CrossProtoSwapExec(t, uc4CrossProtoAllOK)
	if err := w.ensureCrossProtocolNATMasquerade("ns-wgShield1", "wireguard", ""); err != nil {
		t.Fatalf("ensureCrossProtocolNATMasquerade exists = %v", err)
	}
}

func TestUc4CrossProtoEnsureNATMasqueradeOpenVPNAdd(t *testing.T) {
	w := &WebSocketAgent{}
	// OpenVPN exit: detect tun interface from netns link output, then -C fails -> add.
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case uc4CrossProtoHas(args, "netns") && uc4CrossProtoHas(args, "type"):
			return uc4CrossProtoOut("3: tun0@if5: <POINTOPOINT,UP> mtu 1420\n")
		case uc4CrossProtoHas(args, "-C"):
			return uc4CrossProtoFail()
		}
		return uc4CrossProtoOut("")
	})
	if err := w.ensureCrossProtocolNATMasquerade("ovpn-exit1", "openvpn", "10.8.0.1"); err != nil {
		t.Fatalf("ensureCrossProtocolNATMasquerade ovpn add = %v", err)
	}
}

func TestUc4CrossProtoEnsureNATMasqueradeAddFails(t *testing.T) {
	w := &WebSocketAgent{}
	// -C fails (needs add) and -A also fails -> error.
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc4CrossProtoHas(args, "-C") || uc4CrossProtoHas(args, "-A") {
			return uc4CrossProtoFail()
		}
		return uc4CrossProtoOut("")
	})
	if err := w.ensureCrossProtocolNATMasquerade("ns-wgShield1", "wireguard", ""); err == nil {
		t.Fatal("expected MASQUERADE add failure")
	}
}

// ----------------------------------------------------------------------------
// ensureOpenVPNClientRouting / ensureMSSClamping / ensureS2SEgressMSSClamp.
// ----------------------------------------------------------------------------

func TestUc4CrossProtoEnsureOpenVPNClientRoutingPresent(t *testing.T) {
	w := &WebSocketAgent{}
	// All -C checks succeed -> no add paths; nil registry -> ensureS2SEgressMSSClamp no-op.
	uc4CrossProtoSwapExec(t, uc4CrossProtoAllOK)
	if err := w.ensureOpenVPNClientRouting("10.100.121.2", "10.100.121.2/24"); err != nil {
		t.Fatalf("ensureOpenVPNClientRouting present = %v", err)
	}
}

func TestUc4CrossProtoEnsureOpenVPNClientRoutingAdd(t *testing.T) {
	w := &WebSocketAgent{}
	// -C fails everywhere -> exercise the -I/-A add branches.
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc4CrossProtoHas(args, "-C") {
			return uc4CrossProtoFail()
		}
		return uc4CrossProtoOut("")
	})
	if err := w.ensureOpenVPNClientRouting("10.100.121.2", "10.100.121.2/24"); err != nil {
		t.Fatalf("ensureOpenVPNClientRouting add = %v", err)
	}
}

func TestUc4CrossProtoEnsureMSSClamping(t *testing.T) {
	w := &WebSocketAgent{}
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc4CrossProtoHas(args, "-C") {
			return uc4CrossProtoFail() // absent -> add branch
		}
		return uc4CrossProtoOut("")
	})
	w.ensureMSSClamping()
}

func TestUc4CrossProtoEnsureS2SEgressMSSClampNilRegistry(t *testing.T) {
	w := &WebSocketAgent{}
	// interfaceRegistry nil -> early return, no exec.
	w.ensureS2SEgressMSSClamp()
}

func TestUc4CrossProtoEnsureS2SEgressMSSClampWithRouters(t *testing.T) {
	w := &WebSocketAgent{interfaceRegistry: NewInterfaceRegistry()}
	// One IPv6-underlay router (gets clamped) and one IPv4-only router (stale-clear).
	w.interfaceRegistry.Upsert(InterfaceMeta{Name: "wgRouter1", Protocol: "wireguard", Role: "routing"})
	w.interfaceRegistry.Upsert(InterfaceMeta{Name: "wg_DC1_US", Protocol: "amneziawg", Role: "routing"})
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc4CrossProtoHas(args, "endpoints") {
			// wgRouter1 has a bracketed v6 endpoint; wg_DC1_US does not.
			if uc4CrossProtoHas(args, "wgRouter1") {
				return uc4CrossProtoOut("PEERKEY\t[2a03:4000::1]:51820\n")
			}
			return uc4CrossProtoOut("PEERKEY\t1.2.3.4:51820\n")
		}
		// legacy delete loop: return failure so it breaks after first pass.
		if uc4CrossProtoHas(args, "-D") && uc4CrossProtoHas(args, "wgRouter+") {
			return uc4CrossProtoFail()
		}
		return uc4CrossProtoOut("")
	})
	w.ensureS2SEgressMSSClamp()
}

func TestUc4CrossProtoRouterHasIPv6Peer(t *testing.T) {
	w := &WebSocketAgent{}
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4CrossProtoOut("PEERKEY\t[2a03:4000::1]:51820\n")
	})
	if !w.routerHasIPv6Peer("wgRouter1", "wireguard") {
		t.Fatal("expected IPv6 peer detected")
	}
	// amneziawg uses awg binary; IPv4-only endpoint -> false.
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4CrossProtoOut("PEERKEY\t1.2.3.4:51820\n")
	})
	if w.routerHasIPv6Peer("awgR", "amneziawg") {
		t.Fatal("expected no IPv6 peer")
	}
	// exec error -> false.
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4CrossProtoFail()
	})
	if w.routerHasIPv6Peer("wgRouter1", "wireguard") {
		t.Fatal("error -> false")
	}
}

// ----------------------------------------------------------------------------
// removeCrossProtocolRoutingCommand.
// ----------------------------------------------------------------------------

func TestUc4CrossProtoRemoveRoutingCommandValidation(t *testing.T) {
	w := &WebSocketAgent{}
	if r := w.removeCrossProtocolRoutingCommand(map[string]interface{}{}); r.Success {
		t.Fatal("missing client_id should fail")
	}
}

func TestUc4CrossProtoRemoveRoutingCommandWireGuard(t *testing.T) {
	w := &WebSocketAgent{}
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc4CrossProtoHas(args, "list") {
			return uc4CrossProtoOut("")
		}
		return uc4CrossProtoOut("")
	})
	r := w.removeCrossProtocolRoutingCommand(map[string]interface{}{
		"client_id":       float64(18961),
		"client_protocol": "wireguard",
		"client_ip":       "10.100.113.5",
	})
	if !r.Success {
		t.Fatalf("removeCrossProtocolRoutingCommand wg = %+v", r)
	}
	if r.Result.(map[string]interface{})["routing_table"] != overlayClientTableBase+18961 {
		t.Fatalf("wrong table: %+v", r.Result)
	}
}

func TestUc4CrossProtoRemoveRoutingCommandOpenVPN(t *testing.T) {
	w := &WebSocketAgent{}
	uc4CrossProtoSwapExec(t, uc4CrossProtoAllOK)
	// OpenVPN client (non-empty protocol != wireguard) uses table base 5000; no client_ip.
	r := w.removeCrossProtocolRoutingCommand(map[string]interface{}{
		"client_id":       float64(5),
		"client_protocol": "openvpn",
	})
	if !r.Success {
		t.Fatalf("removeCrossProtocolRoutingCommand ovpn = %+v", r)
	}
	if r.Result.(map[string]interface{})["routing_table"] != 5005 {
		t.Fatalf("wrong table: %+v", r.Result)
	}
}

// ----------------------------------------------------------------------------
// MTU helpers: applyOpenVPNInterfaceMTU / findTunInterfaceForNetwork /
// getInterfaceMTU.
// ----------------------------------------------------------------------------

func TestUc4CrossProtoApplyOpenVPNInterfaceMTUInvalid(t *testing.T) {
	w := &WebSocketAgent{}
	if err := w.applyOpenVPNInterfaceMTU("10.100.121.1/24", 0); err == nil {
		t.Fatal("MTU 0 should error")
	}
	if err := w.applyOpenVPNInterfaceMTU("10.100.121.1/24", 70000); err == nil {
		t.Fatal("MTU too large should error")
	}
}

func TestUc4CrossProtoApplyOpenVPNInterfaceMTUApply(t *testing.T) {
	w := &WebSocketAgent{}
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case name == "cat":
			return uc4CrossProtoOut("1500") // current MTU differs from 1420
		case uc4CrossProtoHas(args, "addr") && uc4CrossProtoHas(args, "show"):
			return uc4CrossProtoOut("5: tun1    inet 10.100.121.254/24 brd 10.100.121.255 scope global tun1")
		}
		return uc4CrossProtoOut("")
	})
	if err := w.applyOpenVPNInterfaceMTU("10.100.121.1/24", 1420); err != nil {
		t.Fatalf("applyOpenVPNInterfaceMTU = %v", err)
	}
}

func TestUc4CrossProtoApplyOpenVPNInterfaceMTUAlreadySet(t *testing.T) {
	w := &WebSocketAgent{}
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case name == "cat":
			return uc4CrossProtoOut("1420") // already equals target -> skip
		case uc4CrossProtoHas(args, "addr") && uc4CrossProtoHas(args, "show"):
			return uc4CrossProtoOut("5: tun1    inet 10.100.121.254/24 brd 10.100.121.255 scope global tun1")
		}
		return uc4CrossProtoOut("")
	})
	if err := w.applyOpenVPNInterfaceMTU("10.100.121.1/24", 1420); err != nil {
		t.Fatalf("applyOpenVPNInterfaceMTU already-set = %v", err)
	}
}

func TestUc4CrossProtoApplyOpenVPNInterfaceMTUNoTun(t *testing.T) {
	w := &WebSocketAgent{}
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4CrossProtoOut("") // no interfaces listed -> no tun found
	})
	if err := w.applyOpenVPNInterfaceMTU("10.100.121.1/24", 1420); err == nil {
		t.Fatal("expected no-tun-interface error")
	}
}

func TestUc4CrossProtoFindTunInterfaceForNetwork(t *testing.T) {
	w := &WebSocketAgent{}
	if _, err := w.findTunInterfaceForNetwork("bad-network"); err == nil {
		t.Fatal("bad network should error")
	}
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4CrossProtoOut("5: tun1    inet 10.100.121.254/24 brd 10.100.121.255 scope global tun1\n" +
			"6: tun2    inet 10.100.99.1/24 scope global tun2\n")
	})
	got, err := w.findTunInterfaceForNetwork("10.100.121.1/24")
	if err != nil || got != "tun1" {
		t.Fatalf("findTunInterfaceForNetwork = %q err=%v", got, err)
	}
	// No matching subnet -> error.
	if _, err := w.findTunInterfaceForNetwork("10.200.200.1/24"); err == nil {
		t.Fatal("expected no-match error")
	}
}

func TestUc4CrossProtoGetInterfaceMTU(t *testing.T) {
	w := &WebSocketAgent{}
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4CrossProtoOut("1420\n")
	})
	if got, err := w.getInterfaceMTU("tun1"); err != nil || got != 1420 {
		t.Fatalf("getInterfaceMTU = %d err=%v", got, err)
	}
	// cat fails -> error.
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4CrossProtoFail()
	})
	if _, err := w.getInterfaceMTU("tun1"); err == nil {
		t.Fatal("expected cat error")
	}
	// non-numeric -> parse error.
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4CrossProtoOut("notanumber")
	})
	if _, err := w.getInterfaceMTU("tun1"); err == nil {
		t.Fatal("expected parse error")
	}
}

// ----------------------------------------------------------------------------
// checkRoutingTableEmptyCommand.
// ----------------------------------------------------------------------------

func TestUc4CrossProtoCheckRoutingTableEmptyValidation(t *testing.T) {
	w := &WebSocketAgent{}
	if r := w.checkRoutingTableEmptyCommand(map[string]interface{}{}); r.Success {
		t.Fatal("missing table_num should fail")
	}
}

func TestUc4CrossProtoCheckRoutingTableEmptyEmpty(t *testing.T) {
	w := &WebSocketAgent{}
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4CrossProtoOut("") // empty output -> is_empty true
	})
	r := w.checkRoutingTableEmptyCommand(map[string]interface{}{"table_num": float64(105)})
	if !r.Success || r.Result.(map[string]interface{})["is_empty"] != true {
		t.Fatalf("checkRoutingTableEmptyCommand empty = %+v", r)
	}
}

func TestUc4CrossProtoCheckRoutingTableEmptyNonEmpty(t *testing.T) {
	w := &WebSocketAgent{}
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4CrossProtoOut("default via 10.200.5.146 dev v0-5\n10.200.5.144/30 dev v0-5\n")
	})
	r := w.checkRoutingTableEmptyCommand(map[string]interface{}{"table_num": float64(105)})
	res := r.Result.(map[string]interface{})
	if !r.Success || res["is_empty"] != false || res["route_count"] != 2 {
		t.Fatalf("checkRoutingTableEmptyCommand non-empty = %+v", r)
	}
}

func TestUc4CrossProtoCheckRoutingTableEmptyExecError(t *testing.T) {
	w := &WebSocketAgent{}
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4CrossProtoFail() // Output() errors -> is_empty true
	})
	r := w.checkRoutingTableEmptyCommand(map[string]interface{}{"table_num": float64(105)})
	if !r.Success || r.Result.(map[string]interface{})["is_empty"] != true {
		t.Fatalf("checkRoutingTableEmptyCommand exec-error = %+v", r)
	}
}

// ----------------------------------------------------------------------------
// resolveClientIPv6.
// ----------------------------------------------------------------------------

func TestUc4CrossProtoResolveClientIPv6NonOpenVPN(t *testing.T) {
	w := &WebSocketAgent{}
	if w.resolveClientIPv6("wireguard", 5, "10.8.0.2") != "" {
		t.Fatal("wireguard -> empty")
	}
	if w.resolveClientIPv6("openvpn", 5, "") != "" {
		t.Fatal("empty ipv4 -> empty")
	}
}

func TestUc4CrossProtoResolveClientIPv6Match(t *testing.T) {
	w := &WebSocketAgent{}
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		// cat of status file with a matching CLIENT_LIST row.
		return uc4CrossProtoOut("TITLE,OpenVPN 2.5\n" +
			"CLIENT_LIST,cn1,1.2.3.4:5000,10.8.0.2,fd00:8::2,100,200,ts\n")
	})
	if got := w.resolveClientIPv6("openvpn", 5, "10.8.0.2/24"); got != "fd00:8::2" {
		t.Fatalf("resolveClientIPv6 = %q", got)
	}
}

func TestUc4CrossProtoResolveClientIPv6NoMatch(t *testing.T) {
	w := &WebSocketAgent{}
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		// No CLIENT_LIST match for the requested v4 -> empty.
		return uc4CrossProtoOut("CLIENT_LIST,cn1,1.2.3.4:5000,10.8.0.99,fd00:8::99,1,2,ts\n")
	})
	if got := w.resolveClientIPv6("openvpn", 5, "10.8.0.2"); got != "" {
		t.Fatalf("resolveClientIPv6 no-match = %q", got)
	}
}

// ----------------------------------------------------------------------------
// applyCrossProtocolRoutingCommand — validation + happy paths.
// ----------------------------------------------------------------------------

func TestUc4CrossProtoApplyRoutingValidation(t *testing.T) {
	w := &WebSocketAgent{overlayState: NewOverlayState("agent-x")}
	base := func() map[string]interface{} {
		return map[string]interface{}{
			"client_id":       float64(18961),
			"client_protocol": "wireguard",
			"client_network":  "10.100.113.5/32",
			"exit_id":         float64(5),
			"exit_protocol":   "wireguard",
			"namespace":       "ns-wgShield1",
		}
	}
	// Each missing required field yields a failure.
	for _, k := range []string{"client_id", "client_protocol", "client_network", "exit_id", "exit_protocol", "namespace"} {
		args := base()
		delete(args, k)
		if r := w.applyCrossProtocolRoutingCommand(args); r.Success {
			t.Fatalf("missing %s should fail", k)
		}
	}
	// Invalid client_network format -> failure.
	args := base()
	args["client_network"] = "garbage"
	if r := w.applyCrossProtocolRoutingCommand(args); r.Success {
		t.Fatal("invalid client_network should fail")
	}
	// gateway_ip absent + veth_ns absent + wireguard exit resolve failing.
	uc4CrossProtoSwapExec(t, func(name string, a ...string) *exec.Cmd {
		return uc4CrossProtoFail() // getVethGatewayIP fails
	})
	if r := w.applyCrossProtocolRoutingCommand(base()); r.Success {
		t.Fatal("unresolvable veth gateway should fail")
	}
}

func TestUc4CrossProtoApplyRoutingWireGuardHappyPath(t *testing.T) {
	w := &WebSocketAgent{overlayState: NewOverlayState("agent-x")}
	uc4CrossProtoSwapFiles(t)
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc4CrossProtoHas(args, "list") {
			return uc4CrossProtoOut("ns-wgShield1\n") // namespace exists
		}
		return uc4CrossProtoOut("")
	})
	r := w.applyCrossProtocolRoutingCommand(map[string]interface{}{
		"client_id":       float64(18961),
		"client_protocol": "wireguard",
		"client_network":  "10.100.113.5/32",
		"exit_id":         float64(5),
		"exit_protocol":   "wireguard",
		"namespace":       "ns-wgShield1",
		"gateway_ip":      "10.200.5.146",
		"request_id":      "req-1",
	})
	if !r.Success {
		t.Fatalf("applyCrossProtocolRoutingCommand wg happy = %+v", r)
	}
	res := r.Result.(map[string]interface{})
	if res["routing_table"] != overlayClientTableBase+18961 || res["veth_gateway"] != "10.200.5.146" {
		t.Fatalf("unexpected result: %+v", res)
	}
}

func TestUc4CrossProtoApplyRoutingOpenVPNToWireGuardHappyPath(t *testing.T) {
	w := &WebSocketAgent{overlayState: NewOverlayState("agent-x")}
	uc4CrossProtoSwapFiles(t)
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc4CrossProtoHas(args, "list") {
			return uc4CrossProtoOut("ns-wgShield1\n")
		}
		return uc4CrossProtoOut("")
	})
	r := w.applyCrossProtocolRoutingCommand(map[string]interface{}{
		"client_id":       float64(7),
		"client_protocol": "openvpn",
		"client_network":  "10.100.121.2/24",
		"exit_id":         float64(5),
		"exit_protocol":   "wireguard",
		"namespace":       "ns-wgShield1",
		"gateway_ip":      "10.200.5.146",
		"overlay_mtu":     float64(1420),
		"request_id":      "req-2",
	})
	if !r.Success {
		t.Fatalf("applyCrossProtocolRoutingCommand ovpn->wg = %+v", r)
	}
	if r.Result.(map[string]interface{})["routing_table"] != 5007 {
		t.Fatalf("openvpn table base wrong: %+v", r.Result)
	}
}

func TestUc4CrossProtoApplyRoutingVethNsCarriesIP(t *testing.T) {
	w := &WebSocketAgent{overlayState: NewOverlayState("agent-x")}
	uc4CrossProtoSwapFiles(t)
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc4CrossProtoHas(args, "list") {
			return uc4CrossProtoOut("ns-wgShield1\n")
		}
		return uc4CrossProtoOut("")
	})
	// No gateway_ip; veth_ns carries an IP -> extractIPFromVeth branch.
	r := w.applyCrossProtocolRoutingCommand(map[string]interface{}{
		"client_id":       float64(42),
		"client_protocol": "wireguard",
		"client_network":  "10.100.113.42/32",
		"exit_id":         float64(5),
		"exit_protocol":   "wireguard",
		"namespace":       "ns-wgShield1",
		"veth_ns":         "10.200.5.146/30",
	})
	if !r.Success {
		t.Fatalf("applyCrossProtocolRoutingCommand veth_ns-ip = %+v", r)
	}
	if r.Result.(map[string]interface{})["veth_gateway"] != "10.200.5.146" {
		t.Fatalf("veth gateway not from veth_ns: %+v", r.Result)
	}
}

// ----------------------------------------------------------------------------
// Protocol-aware exit-side interface/veth resolution (the fixed defect).
// ----------------------------------------------------------------------------

// TestEnsureNATMasqueradeIPv6OpenVPNDetectsTun proves the IPv6 MASQUERADE for an
// OpenVPN exit targets the detected tun device (tun0), NOT the ns- suffix.
func TestEnsureNATMasqueradeIPv6OpenVPNDetectsTun(t *testing.T) {
	w := &WebSocketAgent{}
	var cmds [][]string
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		cmds = append(cmds, append([]string{name}, args...))
		if uc4CrossProtoHas(args, "link") && uc4CrossProtoHas(args, "show") && uc4CrossProtoHas(args, "type") {
			return uc4CrossProtoOut("3: tun0: <POINTOPOINT,MULTICAST,NOARP,UP,LOWER_UP> mtu 1500")
		}
		if uc4CrossProtoHas(args, "-C") {
			return uc4CrossProtoFail() // rule absent -> add path
		}
		return uc4CrossProtoOut("")
	})
	if err := w.ensureNATMasqueradeIPv6(5, "ns-usx", "openvpn"); err != nil {
		t.Fatalf("ensureNATMasqueradeIPv6 openvpn = %v", err)
	}
	if !uc4CmdsContainSeq(cmds, "ip6tables", "-t", "nat", "-A", "POSTROUTING", "-o", "tun0", "-j", "MASQUERADE") {
		t.Fatalf("expected POSTROUTING -o tun0, got: %v", cmds)
	}
	for _, c := range cmds {
		if uc4CrossProtoHas(c, "usx") {
			t.Fatalf("OpenVPN MASQUERADE used ns suffix 'usx' instead of tun0: %v", c)
		}
	}
}

// TestEnsureNATMasqueradeIPv6WireGuardUnchanged is a regression guard: a
// WireGuard exit still MASQUERADEs on the ns- suffix (byte-for-byte unchanged).
func TestEnsureNATMasqueradeIPv6WireGuardUnchanged(t *testing.T) {
	w := &WebSocketAgent{}
	var cmds [][]string
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		cmds = append(cmds, append([]string{name}, args...))
		if uc4CrossProtoHas(args, "-C") {
			return uc4CrossProtoFail()
		}
		return uc4CrossProtoOut("")
	})
	if err := w.ensureNATMasqueradeIPv6(5, "ns-wgShield1", "wireguard"); err != nil {
		t.Fatalf("ensureNATMasqueradeIPv6 wireguard = %v", err)
	}
	if !uc4CmdsContainSeq(cmds, "ip6tables", "-t", "nat", "-A", "POSTROUTING", "-o", "wgShield1", "-j", "MASQUERADE") {
		t.Fatalf("expected POSTROUTING -o wgShield1, got: %v", cmds)
	}
}

// TestGetNamespaceVethLinkLocalIPv6ForExitOpenVPN proves the link-local resolver
// queries the OpenVPN veth devices (v0-ovpn-5 / v1-ovpn-5), never v0-5/v1-5.
func TestGetNamespaceVethLinkLocalIPv6ForExitOpenVPN(t *testing.T) {
	var cmds [][]string
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		cmds = append(cmds, append([]string{name}, args...))
		switch {
		case uc4CrossProtoHas(args, "netns"):
			// `ip netns exec nsFoo ip -6 addr show dev v1-ovpn-5 scope link`
			return uc4CrossProtoOut("    inet6 fe80::2/64 scope link")
		case uc4CrossProtoHas(args, "link") && uc4CrossProtoHas(args, "show"):
			return uc4CrossProtoOut("12: v0-ovpn-5@v1-ovpn-5: <UP> link-netns nsFoo")
		}
		return uc4CrossProtoOut("")
	})
	if got := getNamespaceVethLinkLocalIPv6ForExit("openvpn", 5); got != "fe80::2" {
		t.Fatalf("getNamespaceVethLinkLocalIPv6ForExit openvpn = %q", got)
	}
	if !uc4CmdsContainSeq(cmds, "ip", "link", "show", "v0-ovpn-5") {
		t.Fatalf("expected `ip link show v0-ovpn-5`, got: %v", cmds)
	}
	if !uc4CmdsContainSeq(cmds, "dev", "v1-ovpn-5", "scope", "link") {
		t.Fatalf("expected namespace query on dev v1-ovpn-5, got: %v", cmds)
	}
	for _, c := range cmds {
		if uc4CrossProtoHas(c, "v0-5") || uc4CrossProtoHas(c, "v1-5") {
			t.Fatalf("OpenVPN link-local resolver queried WireGuard devices: %v", c)
		}
	}
}

// TestEnsureNamespaceReturnRouteIPv6OpenVPNUsesOvpnVeth proves the IPv6 return
// route inside an OpenVPN exit namespace is installed on the OpenVPN veth
// (v1-ovpn-5), not v1-5.
func TestEnsureNamespaceReturnRouteIPv6OpenVPNUsesOvpnVeth(t *testing.T) {
	w := &WebSocketAgent{}
	var cmds [][]string
	uc4CrossProtoSwapExec(t, func(name string, args ...string) *exec.Cmd {
		cmds = append(cmds, append([]string{name}, args...))
		if uc4CrossProtoHas(args, "list") {
			return uc4CrossProtoOut("ns-usx\n") // namespace exists
		}
		return uc4CrossProtoOut("") // route show empty -> replace path
	})
	if err := w.ensureNamespaceReturnRouteIPv6("ns-usx", "fd12::/64", 5, "openvpn"); err != nil {
		t.Fatalf("ensureNamespaceReturnRouteIPv6 openvpn = %v", err)
	}
	if !uc4CmdsContainSeq(cmds, "ip", "-6", "route", "replace", "fd12::/64", "via", "fe80::1", "dev", "v1-ovpn-5") {
		t.Fatalf("expected return route via fe80::1 dev v1-ovpn-5, got: %v", cmds)
	}
	for _, c := range cmds {
		if uc4CrossProtoHas(c, "v1-5") {
			t.Fatalf("OpenVPN return route used WireGuard dev v1-5: %v", c)
		}
	}
}
