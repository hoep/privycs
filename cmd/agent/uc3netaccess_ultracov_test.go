package main

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// ============================================================================
// Coverage for cmd/agent/websocket_agent_network_access.go
//
// These tests exercise the PRIVYCS-ACCESS iptables enforcement helpers by
// swapping the package-level `execCommand` var so the code hits real
// success/failure branches without touching the host firewall or netns state.
// Because the swap mutates process-global state, NONE of these tests use
// t.Parallel(); each restores the original via t.Cleanup. Only functions that
// run synchronously in the calling goroutine are exercised (the goroutine-
// spawning apply/handle entrypoints are intentionally skipped to stay
// race-clean under `go test -race`).
// ============================================================================

// uc3NetAccessSwapExec swaps execCommand for the duration of the test.
func uc3NetAccessSwapExec(t *testing.T, fn func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// uc3NetAccessOut returns a *exec.Cmd whose stdout is exactly s (no trailing
// newline) and which exits 0. Used to feed canned output to .Output().
func uc3NetAccessOut(s string) *exec.Cmd { return exec.Command("printf", "%s", s) }

// uc3NetAccessTrue returns a *exec.Cmd that exits 0 with no output.
func uc3NetAccessTrue() *exec.Cmd { return exec.Command("true") }

// uc3NetAccessFalse returns a *exec.Cmd that exits 1 with no output.
func uc3NetAccessFalse() *exec.Cmd { return exec.Command("false") }

// uc3NetAccessHas reports whether target appears in args.
func uc3NetAccessHas(args []string, target string) bool {
	for _, a := range args {
		if a == target {
			return true
		}
	}
	return false
}

// uc3NetAccessNewAgent builds a WebSocketAgent with a buffered priority channel
// so sendNetworkAccessAck can enqueue without a live WebSocket.
func uc3NetAccessNewAgent() *WebSocketAgent {
	return &WebSocketAgent{prioritySendCh: make(chan []byte, 16)}
}

// uc3NetAccessJoin joins rule lines into a single string for substring checks.
func uc3NetAccessJoin(lines []string) string { return strings.Join(lines, "\n") }

// ---------------------------------------------------------------------------
// appendNetworkRules: pure, exercises every access type branch.
// ---------------------------------------------------------------------------

func TestUc3NetAccessAppendNetworkRules(t *testing.T) {
	w := &WebSocketAgent{}
	src := "10.8.0.5/32"

	cases := []struct {
		name    string
		net     NetworkAccessEntryAgent
		wantSub string // substring expected in at least one produced line
		wantN   int    // expected number of lines produced
	}{
		{
			name:    "full",
			net:     NetworkAccessEntryAgent{NetworkCIDR: "192.168.0.0/24", AccessType: "full"},
			wantSub: "-d 192.168.0.0/24 -j ACCEPT",
			wantN:   1,
		},
		{
			name:    "ssh_only",
			net:     NetworkAccessEntryAgent{NetworkCIDR: "192.168.0.0/24", AccessType: "ssh_only"},
			wantSub: "--dport 22 -j ACCEPT",
			wantN:   1,
		},
		{
			name:    "web_only",
			net:     NetworkAccessEntryAgent{NetworkCIDR: "192.168.0.0/24", AccessType: "web_only"},
			wantSub: "--dport 443 -j ACCEPT",
			wantN:   2,
		},
		{
			name:    "rdp_only",
			net:     NetworkAccessEntryAgent{NetworkCIDR: "192.168.0.0/24", AccessType: "rdp_only"},
			wantSub: "--dport 3389 -j ACCEPT",
			wantN:   1,
		},
		{
			name: "custom ports and protocols",
			net: NetworkAccessEntryAgent{
				NetworkCIDR:      "192.168.0.0/24",
				AccessType:       "custom",
				AllowedPorts:     []int{8080, 9090},
				AllowedProtocols: []string{"tcp", "udp"},
			},
			wantSub: "-p udp --dport 9090 -j ACCEPT",
			wantN:   4, // 2 ports x 2 protocols
		},
		{
			name: "custom ports only",
			net: NetworkAccessEntryAgent{
				NetworkCIDR:  "192.168.0.0/24",
				AccessType:   "custom",
				AllowedPorts: []int{5000},
			},
			wantSub: "-p tcp --dport 5000 -j ACCEPT",
			wantN:   1,
		},
		{
			name: "custom protocols only",
			net: NetworkAccessEntryAgent{
				NetworkCIDR:      "192.168.0.0/24",
				AccessType:       "custom",
				AllowedProtocols: []string{"icmp"},
			},
			wantSub: "-p icmp -j ACCEPT",
			wantN:   1,
		},
		{
			name:    "custom default (no ports/protocols)",
			net:     NetworkAccessEntryAgent{NetworkCIDR: "192.168.0.0/24", AccessType: "custom"},
			wantSub: "-d 192.168.0.0/24 -j ACCEPT",
			wantN:   1,
		},
		{
			// Fail closed: an unknown type opens nothing (the client's final
			// DROP applies). It used to open the whole network.
			name:    "unknown type opens nothing",
			net:     NetworkAccessEntryAgent{NetworkCIDR: "192.168.0.0/24", AccessType: "banana"},
			wantSub: "",
			wantN:   0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var lines []string
			w.appendNetworkRules(&lines, src, tc.net)
			if len(lines) != tc.wantN {
				t.Fatalf("got %d lines, want %d: %v", len(lines), tc.wantN, lines)
			}
			if !strings.Contains(uc3NetAccessJoin(lines), tc.wantSub) {
				t.Fatalf("expected substring %q in %v", tc.wantSub, lines)
			}
			if tc.wantN > 0 && !strings.Contains(uc3NetAccessJoin(lines), src) {
				t.Fatalf("expected source %q in %v", src, lines)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// buildAccessRuleLines: exercises baseline, deny-first, VPN-subnet allow,
// per-network allow, default DROP for both IPv4 and IPv6 families.
// ---------------------------------------------------------------------------

func TestUc3NetAccessBuildAccessRuleLinesEmpty(t *testing.T) {
	// No overlay veth, external interface eth0.
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "ip" && uc3NetAccessHas(args, "veth") {
			return uc3NetAccessOut("") // no overlay interfaces
		}
		if name == "ip" && uc3NetAccessHas(args, "route") {
			return uc3NetAccessOut("default via 10.0.0.1 dev eth0")
		}
		return uc3NetAccessTrue()
	})

	w := &WebSocketAgent{}
	lines := w.buildAccessRuleLines(nil, nil, nil, false)
	// ESTABLISHED,RELATED + external ACCEPT + RETURN.
	joined := uc3NetAccessJoin(lines)
	if !strings.Contains(joined, "ESTABLISHED,RELATED -j ACCEPT") {
		t.Fatalf("missing ESTABLISHED baseline: %v", lines)
	}
	if !strings.Contains(joined, "-o eth0 -j PRIVYCS-INET") {
		t.Fatalf("missing external interface accept: %v", lines)
	}
	if !strings.HasSuffix(lines[len(lines)-1], "-j RETURN") {
		t.Fatalf("last line must be RETURN: %v", lines)
	}
}

func TestUc3NetAccessBuildAccessRuleLinesIPv4(t *testing.T) {
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "ip" && uc3NetAccessHas(args, "veth") {
			return uc3NetAccessOut("2: v0-abc123@if5: <BROADCAST> mtu 1500 qdisc noqueue state UP")
		}
		if name == "ip" && uc3NetAccessHas(args, "route") {
			return uc3NetAccessOut("default via 10.0.0.1 dev eth0")
		}
		return uc3NetAccessTrue()
	})

	w := &WebSocketAgent{}
	rules := []NetworkAccessRuleAgent{
		{
			SourceIP: "10.8.0.5", // no /suffix -> normalized to /32
			UserName: "alice",
			AllowedNetworks: []NetworkAccessEntryAgent{
				{NetworkCIDR: "172.16.0.0/24", AccessType: "deny"},
				{NetworkCIDR: "192.168.1.0/24", AccessType: "full"},
				{NetworkCIDR: "fd00::/64", AccessType: "full"}, // IPv6 CIDR ignored on v4 chain
			},
		},
		{SourceIP: ""}, // skipped
	}
	vpnSubnets := []string{"10.8.0.0/24"}
	mgmtIPs := []string{"10.100.10.150"}

	lines := w.buildAccessRuleLines(rules, vpnSubnets, mgmtIPs, false)
	joined := uc3NetAccessJoin(lines)

	checks := []string{
		"10.100.10.150 -p udp --dport 53 -j ACCEPT", // DNS UDP
		"10.100.10.150 -p tcp --dport 53 -j ACCEPT", // DNS TCP
		"-o v0-+ -j ACCEPT",                         // overlay veth wildcard
		"-o eth0 -j PRIVYCS-INET",                   // external interface via internet chain
		"10.8.0.5/32 -d 172.16.0.0/24 -j DROP",      // deny first, normalized /32
		"10.8.0.5/32 -d 10.8.0.0/24 -j ACCEPT",      // VPN subnet allow
		"10.8.0.5/32 -d 192.168.1.0/24 -j ACCEPT",   // per-network allow
		"10.8.0.5/32 -j DROP",                       // default deny
	}
	for _, c := range checks {
		if !strings.Contains(joined, c) {
			t.Fatalf("expected %q in rule lines:\n%s", c, joined)
		}
	}
	// The IPv6 CIDR must NOT appear on the IPv4 chain.
	if strings.Contains(joined, "fd00::/64") {
		t.Fatalf("IPv6 CIDR leaked into IPv4 chain:\n%s", joined)
	}
}

// A peer owned by the built-in 'system' user is infrastructure (site-to-site
// tunnels, router peers). Its routing already decides what it may reach, so it must
// be exempt from the ACL: one unconditional ACCEPT, and crucially NO default DROP --
// a DROP would silently blackhole every subnet the tunnel carries but the grant list
// does not name, which presents as "tunnel up, half the LAN unreachable".
func TestUc3NetAccessBuildAccessRuleLinesSystemPeerIsExempt(t *testing.T) {
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "ip" && uc3NetAccessHas(args, "route") {
			return uc3NetAccessOut("default via 10.0.0.1 dev eth0")
		}
		return uc3NetAccessTrue()
	})

	w := &WebSocketAgent{}
	rules := []NetworkAccessRuleAgent{
		{
			SourceIP: "10.100.111.2",
			UserID:   systemUserID,
			UserName: "system",
			// Deliberately narrow grants: the exemption must ignore them entirely
			// rather than degrade to "only what was granted".
			AllowedNetworks: []NetworkAccessEntryAgent{
				{NetworkCIDR: "10.10.10.0/24", AccessType: "full"},
			},
		},
		{
			SourceIP: "10.8.0.5",
			UserID:   "u1",
			UserName: "alice",
			AllowedNetworks: []NetworkAccessEntryAgent{
				{NetworkCIDR: "192.168.1.0/24", AccessType: "full"},
			},
		},
	}

	lines := w.buildAccessRuleLines(rules, []string{"10.8.0.0/24"}, []string{"10.100.10.150"}, false)
	joined := uc3NetAccessJoin(lines)

	// The system peer: blanket ACCEPT, no destination, no DROP.
	if !strings.Contains(joined, "-s 10.100.111.2/32 -j ACCEPT") {
		t.Fatalf("system peer must get an unconditional ACCEPT:\n%s", joined)
	}
	if strings.Contains(joined, "-s 10.100.111.2/32 -j DROP") {
		t.Fatalf("system peer must NOT get a default DROP:\n%s", joined)
	}
	// The exemption short-circuits: no per-network rules are emitted for it either.
	if strings.Contains(joined, "-s 10.100.111.2/32 -d 10.10.10.0/24") {
		t.Fatalf("system peer must not get per-network rules, it is exempt:\n%s", joined)
	}

	// A normal user is unaffected: still granted per network, still default-denied.
	if !strings.Contains(joined, "-s 10.8.0.5/32 -d 192.168.1.0/24 -j ACCEPT") {
		t.Fatalf("regular user lost its per-network ACCEPT:\n%s", joined)
	}
	if !strings.Contains(joined, "-s 10.8.0.5/32 -j DROP") {
		t.Fatalf("regular user lost its default DROP -- the ACL would be toothless:\n%s", joined)
	}
}

func TestUc3NetAccessBuildAccessRuleLinesIPv6(t *testing.T) {
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "ip" && uc3NetAccessHas(args, "veth") {
			return uc3NetAccessOut("") // no overlay
		}
		if name == "ip" && uc3NetAccessHas(args, "route") {
			return uc3NetAccessOut("") // detectExternalInterface -> fallback eth0
		}
		return uc3NetAccessTrue()
	})

	w := &WebSocketAgent{}
	rules := []NetworkAccessRuleAgent{
		{
			SourceIPv6: "fd00:8::5", // no /suffix -> /128
			AllowedNetworks: []NetworkAccessEntryAgent{
				{NetworkCIDR: "fd00:dead::/64", AccessType: "deny"},
				{NetworkCIDR: "fd00:beef::/64", AccessType: "full"},
				{NetworkCIDR: "10.0.0.0/24", AccessType: "full"}, // IPv4 ignored on v6 chain
			},
		},
	}
	vpnSubnets := []string{"fd00:8::/64"}
	lines := w.buildAccessRuleLines(rules, vpnSubnets, nil, true)
	joined := uc3NetAccessJoin(lines)

	if !strings.Contains(joined, "fd00:8::5/128 -d fd00:dead::/64 -j DROP") {
		t.Fatalf("expected IPv6 deny with /128 suffix:\n%s", joined)
	}
	if !strings.Contains(joined, "fd00:8::5/128 -d fd00:beef::/64 -j ACCEPT") {
		t.Fatalf("expected IPv6 allow:\n%s", joined)
	}
	if strings.Contains(joined, "10.0.0.0/24") {
		t.Fatalf("IPv4 CIDR leaked into IPv6 chain:\n%s", joined)
	}
}

// ---------------------------------------------------------------------------
// applyRestoreRules: success (cat echoes stdin) and error (false).
// ---------------------------------------------------------------------------

func TestUc3NetAccessApplyRestoreRulesSuccess(t *testing.T) {
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("cat") // echoes the restore input, exit 0
	})
	w := &WebSocketAgent{}
	lines := []string{
		"-A " + privycsAccessChain + " -m state --state ESTABLISHED,RELATED -j ACCEPT",
		"-A " + privycsAccessChain + " -j RETURN",
	}
	if err := w.applyRestoreRules("iptables-restore", lines); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestUc3NetAccessApplyRestoreRulesError(t *testing.T) {
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3NetAccessFalse()
	})
	w := &WebSocketAgent{}
	if err := w.applyRestoreRules("iptables-restore", []string{"-A X -j RETURN"}); err == nil {
		t.Fatalf("expected error on failed restore")
	}
}

// ---------------------------------------------------------------------------
// persistIPTablesRules: cover both the success and error log branches.
// ---------------------------------------------------------------------------

func TestUc3NetAccessPersistIPTablesRules(t *testing.T) {
	origDir := iptablesPersistDir
	t.Cleanup(func() { iptablesPersistDir = origDir })
	iptablesPersistDir = t.TempDir() // the commands themselves are mocked
	t.Run("no boot restore directory", func(t *testing.T) {
		iptablesPersistDir = filepath.Join(t.TempDir(), "missing")
		uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
			t.Fatalf("nothing must run without %s: %s %v", iptablesPersistDir, name, args)
			return nil
		})
		(&WebSocketAgent{}).persistIPTablesRules()
		iptablesPersistDir = t.TempDir()
	})
	t.Run("success", func(t *testing.T) {
		uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
			return uc3NetAccessTrue()
		})
		(&WebSocketAgent{}).persistIPTablesRules()
	})
	t.Run("failure", func(t *testing.T) {
		uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
			return uc3NetAccessFalse()
		})
		(&WebSocketAgent{}).persistIPTablesRules()
	})
}

// ---------------------------------------------------------------------------
// detectVPNSubnetsIPv6: parses `ip -6 -o addr show`.
// ---------------------------------------------------------------------------

func TestUc3NetAccessDetectVPNSubnetsIPv6(t *testing.T) {
	out := strings.Join([]string{
		"1: lo    inet6 ::1/128 scope host",
		"2: wg0    inet6 fd00:8::1/64 scope global",
		"2: wg0    inet6 fe80::1/64 scope link",       // link-local skipped
		"3: eth0   inet6 2001:db8::1/64 scope global", // non-VPN skipped
		"4: wg0    inet6 fd00:8::1/64 scope global",   // duplicate deduped
		"bad line", // too few fields, skipped
	}, "\n")
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3NetAccessOut(out)
	})
	subs := (&WebSocketAgent{}).detectVPNSubnetsIPv6()
	if len(subs) != 1 || subs[0] != "fd00:8::1/64" {
		t.Fatalf("expected [fd00:8::1/64], got %v", subs)
	}
}

func TestUc3NetAccessDetectVPNSubnetsIPv6Error(t *testing.T) {
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3NetAccessFalse()
	})
	if subs := (&WebSocketAgent{}).detectVPNSubnetsIPv6(); subs != nil {
		t.Fatalf("expected nil on command error, got %v", subs)
	}
}

// ---------------------------------------------------------------------------
// detectManagementIPv6s: parses `ip -6 -o addr show scope global`.
// ---------------------------------------------------------------------------

func TestUc3NetAccessDetectManagementIPv6s(t *testing.T) {
	out := strings.Join([]string{
		"2: eth0   inet6 2001:db8::10/64 scope global",
		"3: wg0    inet6 fd00:8::1/64 scope global", // VPN interface skipped
		"short", // too few fields
	}, "\n")
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3NetAccessOut(out)
	})
	ips := (&WebSocketAgent{}).detectManagementIPv6s()
	if len(ips) != 1 || ips[0] != "2001:db8::10" {
		t.Fatalf("expected [2001:db8::10], got %v", ips)
	}
}

func TestUc3NetAccessDetectManagementIPv6sError(t *testing.T) {
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3NetAccessFalse()
	})
	if ips := (&WebSocketAgent{}).detectManagementIPv6s(); ips != nil {
		t.Fatalf("expected nil on error, got %v", ips)
	}
}

// ---------------------------------------------------------------------------
// detectManagementIPs: parses `hostname -I`, with fallbacks.
// ---------------------------------------------------------------------------

func TestUc3NetAccessDetectManagementIPs(t *testing.T) {
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3NetAccessOut("10.100.10.150 fd00::1 192.168.1.1")
	})
	ips := (&WebSocketAgent{}).detectManagementIPs()
	if len(ips) != 2 || ips[0] != "10.100.10.150" || ips[1] != "192.168.1.1" {
		t.Fatalf("expected two IPv4 addresses, got %v", ips)
	}
}

func TestUc3NetAccessDetectManagementIPsErrorFallback(t *testing.T) {
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3NetAccessFalse()
	})
	ips := (&WebSocketAgent{}).detectManagementIPs()
	if len(ips) != 1 || ips[0] != "0.0.0.0/0" {
		t.Fatalf("expected fallback [0.0.0.0/0], got %v", ips)
	}
}

func TestUc3NetAccessDetectManagementIPsEmptyFallback(t *testing.T) {
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3NetAccessOut("fd00::1 fe80::2") // only IPv6 -> none kept
	})
	ips := (&WebSocketAgent{}).detectManagementIPs()
	if len(ips) != 1 || ips[0] != "0.0.0.0/0" {
		t.Fatalf("expected fallback [0.0.0.0/0], got %v", ips)
	}
}

// ---------------------------------------------------------------------------
// hasOverlayVethInterfaces: true / false / error.
// ---------------------------------------------------------------------------

func TestUc3NetAccessHasOverlayVethInterfaces(t *testing.T) {
	t.Run("present", func(t *testing.T) {
		uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
			return uc3NetAccessOut("5: v0-abc@if4: <BROADCAST> mtu 1500")
		})
		if !(&WebSocketAgent{}).hasOverlayVethInterfaces() {
			t.Fatalf("expected true when v0- veth present")
		}
	})
	t.Run("absent", func(t *testing.T) {
		uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
			return uc3NetAccessOut("5: veth-other@if4: <BROADCAST> mtu 1500")
		})
		if (&WebSocketAgent{}).hasOverlayVethInterfaces() {
			t.Fatalf("expected false when no v0- veth")
		}
	})
	t.Run("error", func(t *testing.T) {
		uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
			return uc3NetAccessFalse()
		})
		if (&WebSocketAgent{}).hasOverlayVethInterfaces() {
			t.Fatalf("expected false on command error")
		}
	})
}

// ---------------------------------------------------------------------------
// flushConntrackForDeniedClients: deny path, skip path, CIDR strip.
// ---------------------------------------------------------------------------

func TestUc3NetAccessFlushConntrackForDeniedClients(t *testing.T) {
	var conntrackSrcs []string
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "conntrack" {
			// capture the -s argument
			for i, a := range args {
				if a == "-s" && i+1 < len(args) {
					conntrackSrcs = append(conntrackSrcs, args[i+1])
				}
			}
			// alternate success/error is unnecessary; return error to hit the
			// "no entries found" debug branch which is the common real case.
			return uc3NetAccessFalse()
		}
		return uc3NetAccessTrue()
	})

	rules := []NetworkAccessRuleAgent{
		{ // has deny + CIDR source -> flushed with stripped IP
			SourceIP: "10.8.0.9/32",
			UserName: "bob",
			AllowedNetworks: []NetworkAccessEntryAgent{
				{NetworkCIDR: "172.16.0.0/24", AccessType: "deny"},
			},
		},
		{ // no deny -> skipped
			SourceIP: "10.8.0.10",
			AllowedNetworks: []NetworkAccessEntryAgent{
				{NetworkCIDR: "192.168.0.0/24", AccessType: "full"},
			},
		},
		{ // deny but empty source -> skipped
			SourceIP:        "",
			AllowedNetworks: []NetworkAccessEntryAgent{{AccessType: "deny"}},
		},
	}
	(&WebSocketAgent{}).flushConntrackForDeniedClients(rules)

	if len(conntrackSrcs) != 1 || conntrackSrcs[0] != "10.8.0.9" {
		t.Fatalf("expected conntrack flush for [10.8.0.9], got %v", conntrackSrcs)
	}
}

func TestUc3NetAccessFlushConntrackSuccess(t *testing.T) {
	called := false
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "conntrack" {
			called = true
			return uc3NetAccessTrue() // success branch (entries flushed)
		}
		return uc3NetAccessTrue()
	})
	rules := []NetworkAccessRuleAgent{{
		SourceIP:        "10.8.0.20",
		UserName:        "carol",
		AllowedNetworks: []NetworkAccessEntryAgent{{NetworkCIDR: "10.0.0.0/8", AccessType: "deny"}},
	}}
	(&WebSocketAgent{}).flushConntrackForDeniedClients(rules)
	if !called {
		t.Fatalf("expected conntrack to be invoked")
	}
}

// ---------------------------------------------------------------------------
// applyNetworkAccessRulesFallback: flush ok + per-line apply, and flush error.
// ---------------------------------------------------------------------------

func TestUc3NetAccessApplyFallbackSuccess(t *testing.T) {
	var flushed bool
	var applied int
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "iptables" && uc3NetAccessHas(args, "-F") {
			flushed = true
			return uc3NetAccessTrue()
		}
		if name == "iptables" {
			applied++
			return uc3NetAccessTrue()
		}
		return uc3NetAccessTrue()
	})
	lines := []string{
		"-A " + privycsAccessChain + " -m state --state ESTABLISHED,RELATED -j ACCEPT",
		"-A " + privycsAccessChain + " -j RETURN",
	}
	if err := (&WebSocketAgent{}).applyNetworkAccessRulesFallback("iptables", lines); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if !flushed {
		t.Fatalf("expected chain flush to run")
	}
	if applied != len(lines) {
		t.Fatalf("expected %d rules applied, got %d", len(lines), applied)
	}
}

func TestUc3NetAccessApplyFallbackFlushError(t *testing.T) {
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "iptables" && uc3NetAccessHas(args, "-F") {
			return uc3NetAccessFalse() // flush fails -> early return error
		}
		return uc3NetAccessTrue()
	})
	if err := (&WebSocketAgent{}).applyNetworkAccessRulesFallback("iptables", []string{"-A X -j RETURN"}); err == nil {
		t.Fatalf("expected error when flush fails")
	}
}

// ---------------------------------------------------------------------------
// ensureAccessChain: -N create ignored, -C check fails -> -I insert branch.
// ---------------------------------------------------------------------------

func TestUc3NetAccessEnsureAccessChain(t *testing.T) {
	var inserted []string
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case uc3NetAccessHas(args, "-N"):
			return uc3NetAccessTrue() // create; error normally ignored
		case uc3NetAccessHas(args, "-C"):
			return uc3NetAccessFalse() // not present -> force insert
		case uc3NetAccessHas(args, "-I"):
			inserted = append(inserted, name)
			return uc3NetAccessTrue()
		}
		return uc3NetAccessTrue()
	})
	(&WebSocketAgent{}).ensureAccessChain()
	// Both iptables and ip6tables should have inserted the chain.
	if len(inserted) != 2 {
		t.Fatalf("expected 2 inserts (v4+v6), got %v", inserted)
	}
}

// ---------------------------------------------------------------------------
// ensureVPNSubnetForwarding + ensureIPSecPoolForwarding: parse addr/pool
// output, drive the -C(miss) -> -I/-A insert branches for v4, v6 and IPSec.
// ---------------------------------------------------------------------------

func TestUc3NetAccessEnsureVPNSubnetForwarding(t *testing.T) {
	ipv4Addr := strings.Join([]string{
		"2: wg0    inet 10.100.110.254/24 scope global wg0",
		"3: eth0   inet 192.168.1.10/24 scope global eth0", // non-VPN skipped
		"4: v0-abc inet 10.200.0.1/30 scope global",        // overlay veth skipped
		"5: tunX   inet notacidr scope global",             // ParseCIDR fails, skipped
	}, "\n")
	ipv6Addr := "6: wg0    inet6 fd00:8::1/64 scope global"
	pools := "ipsMobile1-pool 10.100.125.1 0 / 0 / 253"

	var insertedForward, insertedNat int
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case name == "ip" && uc3NetAccessHas(args, "route"):
			return uc3NetAccessOut("default via 10.0.0.1 dev eth0")
		case name == "ip" && uc3NetAccessHas(args, "-4") && uc3NetAccessHas(args, "addr"):
			return uc3NetAccessOut(ipv4Addr)
		case name == "ip" && uc3NetAccessHas(args, "-6") && uc3NetAccessHas(args, "scope"):
			return uc3NetAccessOut(ipv6Addr)
		case name == "swanctl":
			return uc3NetAccessOut(pools)
		case name == "iptables" || name == "ip6tables":
			if uc3NetAccessHas(args, "-C") {
				return uc3NetAccessFalse() // not present -> force insert
			}
			if uc3NetAccessHas(args, "-I") {
				insertedForward++
			}
			if uc3NetAccessHas(args, "-A") {
				insertedNat++
			}
			return uc3NetAccessTrue()
		}
		return uc3NetAccessTrue()
	})

	(&WebSocketAgent{}).ensureVPNSubnetForwarding()

	// wg0 v4 + wg0 v6 + IPSec pool = at least 3 FORWARD inserts,
	// and matching MASQUERADE appends.
	if insertedForward < 3 {
		t.Fatalf("expected >=3 FORWARD inserts, got %d", insertedForward)
	}
	if insertedNat < 3 {
		t.Fatalf("expected >=3 MASQUERADE appends, got %d", insertedNat)
	}
}

func TestUc3NetAccessEnsureIPSecPoolForwardingIPv6Pool(t *testing.T) {
	// Large IPv6 pool -> /64 prefix branch.
	pools := "ipsV6-pool fd00:125::1 0 / 0 / 70000"
	var forwards, nats int
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case name == "swanctl":
			return uc3NetAccessOut(pools)
		case name == "ip6tables":
			if uc3NetAccessHas(args, "-C") {
				return uc3NetAccessFalse()
			}
			if uc3NetAccessHas(args, "-I") {
				forwards++
			}
			if uc3NetAccessHas(args, "-A") {
				nats++
			}
			return uc3NetAccessTrue()
		}
		return uc3NetAccessTrue()
	})
	(&WebSocketAgent{}).ensureIPSecPoolForwarding("eth0")
	if forwards != 1 || nats != 1 {
		t.Fatalf("expected 1 forward + 1 nat for IPv6 pool, got %d/%d", forwards, nats)
	}
}

func TestUc3NetAccessEnsureIPSecPoolForwardingNoPools(t *testing.T) {
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "swanctl" {
			return uc3NetAccessFalse() // strongSwan not installed -> early return
		}
		return uc3NetAccessTrue()
	})
	// Must not panic when swanctl unavailable.
	(&WebSocketAgent{}).ensureIPSecPoolForwarding("eth0")
}

// ---------------------------------------------------------------------------
// sendNetworkAccessAck: success and error-message variants.
// ---------------------------------------------------------------------------

func TestUc3NetAccessSendNetworkAccessAck(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		w := uc3NetAccessNewAgent()
		w.sendNetworkAccessAck(true, "")
		raw := <-w.prioritySendCh
		var msg GatewayMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			t.Fatalf("unmarshal ack: %v", err)
		}
		if msg.Type != "network_access_ack" {
			t.Fatalf("unexpected type %q", msg.Type)
		}
		if ok, _ := msg.Data["success"].(bool); !ok {
			t.Fatalf("expected success=true, got %v", msg.Data["success"])
		}
		if _, has := msg.Data["error"]; has {
			t.Fatalf("did not expect error field on success ack")
		}
	})

	t.Run("failure with message", func(t *testing.T) {
		w := uc3NetAccessNewAgent()
		w.sendNetworkAccessAck(false, "boom")
		raw := <-w.prioritySendCh
		var msg GatewayMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			t.Fatalf("unmarshal ack: %v", err)
		}
		if e, _ := msg.Data["error"].(string); e != "boom" {
			t.Fatalf("expected error=boom, got %v", msg.Data["error"])
		}
	})
}
