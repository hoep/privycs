package main

import (
	"strconv"
	"testing"
)

// ============================================================================
// IPSec namespace manager — PURE helper tests.
//
// Scope: only the deterministic, side-effect-free math and name construction in
// ipsec_namespace_manager.go are exercised here. Everything that shells out to
// `ip netns` / `ip link` / iptables / sysctl / charon / file-IO is deliberately
// SKIPPED (see the package-level note at the bottom of this file).
//
// The IPSec overlay allocates veth IPs from the 10.202.0.0/16 pool in /30
// subnets, mirroring the WireGuard (10.200) and OpenVPN (10.201) overlay math
// in overlay_config.go / ovpn_overlay_config.go. These tests pin the ACTUAL
// computed IPs/subnets/names for representative exit IDs plus edge cases.
// ============================================================================

// ipsecTestManager returns a fresh manager instance for pure-helper tests.
// calculateVethIPs has no dependency on the allocatedIDs map or any global
// state, so a zero-value-ish manager is sufficient and avoids mutating the
// package-global ipsecNSManager.
func ipsecTestManager() *IPSecNamespaceManager {
	return &IPSecNamespaceManager{allocatedIDs: make(map[int]string)}
}

// TestIPSecConstants pins the documented pool base and naming prefixes. These
// constants are the contract the gateway and other overlay code rely on; if any
// of them drift, veth/namespace names and the IP pool silently change.
func TestIPSecConstants(t *testing.T) {
	if IPSecVethPoolBase != "10.202" {
		t.Errorf("IPSecVethPoolBase = %q, want 10.202", IPSecVethPoolBase)
	}
	// The IPSec pool MUST NOT collide with the WireGuard (10.200) or OpenVPN
	// (10.201) overlay veth ranges when all three run on the same host.
	if IPSecVethPoolBase == "10.200" || IPSecVethPoolBase == "10.201" {
		t.Errorf("IPSec veth pool %q collides with WG/OpenVPN overlay range", IPSecVethPoolBase)
	}
	if IPSecNamespacePrefix != "ns-ipsec-" {
		t.Errorf("IPSecNamespacePrefix = %q, want ns-ipsec-", IPSecNamespacePrefix)
	}
	if IPSecVethHostPrefix != "vi0-" {
		t.Errorf("IPSecVethHostPrefix = %q, want vi0-", IPSecVethHostPrefix)
	}
	if IPSecVethNSPrefix != "vi1-" {
		t.Errorf("IPSecVethNSPrefix = %q, want vi1-", IPSecVethNSPrefix)
	}
	// Host and namespace veth prefixes must differ or the pair endpoints would
	// share a name.
	if IPSecVethHostPrefix == IPSecVethNSPrefix {
		t.Errorf("host and ns veth prefixes are identical: %q", IPSecVethHostPrefix)
	}
}

// TestIPSecCalculateVethIPs pins the ACTUAL /30 allocation math. The algorithm
// (ipsec_namespace_manager.go:468-473) is:
//
//	octet3     = (exitID / 64) % 256
//	octet4Base = (exitID % 64) * 4   // /30 network address
//	host = 10.202.<octet3>.<octet4Base+1>
//	ns   = 10.202.<octet3>.<octet4Base+2>
//
// Each exit owns one /30 (network, host, ns, broadcast). 64 exits fit per third
// octet (64 * 4 = 256 addresses), so exit 64 rolls over to the next third octet.
func TestIPSecCalculateVethIPs(t *testing.T) {
	m := ipsecTestManager()

	cases := []struct {
		name       string
		exitID     int
		wantHost   string
		wantNs     string
		wantSubnet string
	}{
		{
			name:       "exit 0 -> first /30",
			exitID:     0,
			wantHost:   "10.202.0.1",
			wantNs:     "10.202.0.2",
			wantSubnet: "10.202.0.0/30",
		},
		{
			name:       "exit 1 -> second /30 (matches inline doc 10.202.0.4/30)",
			exitID:     1,
			wantHost:   "10.202.0.5",
			wantNs:     "10.202.0.6",
			wantSubnet: "10.202.0.4/30",
		},
		{
			name:       "exit 5",
			exitID:     5,
			wantHost:   "10.202.0.21",
			wantNs:     "10.202.0.22",
			wantSubnet: "10.202.0.20/30",
		},
		{
			name:       "exit 63 -> last /30 in third octet 0",
			exitID:     63,
			wantHost:   "10.202.0.253",
			wantNs:     "10.202.0.254",
			wantSubnet: "10.202.0.252/30",
		},
		{
			name:       "exit 64 -> rolls to third octet 1 (matches inline doc 10.202.1.0/30)",
			exitID:     64,
			wantHost:   "10.202.1.1",
			wantNs:     "10.202.1.2",
			wantSubnet: "10.202.1.0/30",
		},
		{
			name:       "exit 65",
			exitID:     65,
			wantHost:   "10.202.1.5",
			wantNs:     "10.202.1.6",
			wantSubnet: "10.202.1.4/30",
		},
		{
			name:       "exit 4096 -> third octet 64",
			exitID:     4096,
			wantHost:   "10.202.64.1",
			wantNs:     "10.202.64.2",
			wantSubnet: "10.202.64.0/30",
		},
		{
			name:       "exit 16383 -> top of /16 pool",
			exitID:     16383,
			wantHost:   "10.202.255.253",
			wantNs:     "10.202.255.254",
			wantSubnet: "10.202.255.252/30",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			host, ns, subnet := m.calculateVethIPs(tc.exitID)
			if host != tc.wantHost {
				t.Errorf("hostIP = %q, want %q", host, tc.wantHost)
			}
			if ns != tc.wantNs {
				t.Errorf("nsIP = %q, want %q", ns, tc.wantNs)
			}
			if subnet != tc.wantSubnet {
				t.Errorf("subnet = %q, want %q", subnet, tc.wantSubnet)
			}
			// Structural invariants for every allocation: host = network+1,
			// ns = network+2, both inside the returned /30.
			if host != cidrNetworkPlus(subnet, 1) {
				t.Errorf("host %q is not network+1 of %q", host, subnet)
			}
			if ns != cidrNetworkPlus(subnet, 2) {
				t.Errorf("ns %q is not network+2 of %q", ns, subnet)
			}
		})
	}
}

// cidrNetworkPlus is a tiny test helper: given "10.202.0.4/30" and delta 1 it
// returns "10.202.0.5". It only handles the well-formed /30 strings produced by
// calculateVethIPs, which is all this test needs.
func cidrNetworkPlus(cidr string, delta int) string {
	// Strip the mask.
	slash := -1
	for i := 0; i < len(cidr); i++ {
		if cidr[i] == '/' {
			slash = i
			break
		}
	}
	ip := cidr
	if slash >= 0 {
		ip = cidr[:slash]
	}
	// Split into octets.
	var octets []string
	start := 0
	for i := 0; i <= len(ip); i++ {
		if i == len(ip) || ip[i] == '.' {
			octets = append(octets, ip[start:i])
			start = i + 1
		}
	}
	if len(octets) != 4 {
		return cidr // malformed; let the assertion fail loudly elsewhere
	}
	last, err := strconv.Atoi(octets[3])
	if err != nil {
		return cidr
	}
	return octets[0] + "." + octets[1] + "." + octets[2] + "." + strconv.Itoa(last+delta)
}

// TestIPSecCalculateVethIPs_WrapAround documents the intentional /16-exhaustion
// wrap: 16384 distinct exits fill the pool, after which the allocation aliases
// back to exit 0. This is documented behavior ("unlikely to have that many"),
// not a bug, but the collision is asserted so it cannot regress silently.
func TestIPSecCalculateVethIPs_WrapAround(t *testing.T) {
	m := ipsecTestManager()

	h0, n0, s0 := m.calculateVethIPs(0)
	hWrap, nWrap, sWrap := m.calculateVethIPs(16384)
	if h0 != hWrap || n0 != nWrap || s0 != sWrap {
		t.Errorf("expected exit 16384 to wrap onto exit 0 (%s/%s/%s), got %s/%s/%s",
			h0, n0, s0, hWrap, nWrap, sWrap)
	}

	// And the very first aliasing collision is exactly one full pool away.
	hWrap1, _, sWrap1 := m.calculateVethIPs(16385)
	h1, _, s1 := m.calculateVethIPs(1)
	if hWrap1 != h1 || sWrap1 != s1 {
		t.Errorf("exit 16385 should alias exit 1: got host=%s subnet=%s, want host=%s subnet=%s",
			hWrap1, sWrap1, h1, s1)
	}
}

// TestIPSecCalculateVethIPs_Deterministic guards that the allocation is stable
// across calls — sync/reconcile logic relies on the same exit ID always mapping
// to the same veth /30.
func TestIPSecCalculateVethIPs_Deterministic(t *testing.T) {
	m := ipsecTestManager()
	for _, id := range []int{0, 1, 42, 63, 64, 4096, 16383} {
		h1, n1, s1 := m.calculateVethIPs(id)
		h2, n2, s2 := m.calculateVethIPs(id)
		if h1 != h2 || n1 != n2 || s1 != s2 {
			t.Errorf("calculateVethIPs(%d) not deterministic: (%s,%s,%s) vs (%s,%s,%s)",
				id, h1, n1, s1, h2, n2, s2)
		}
	}
}

// TestIPSecCalculateVethIPs_NoCrossOverlayCollision asserts that no IPSec veth
// allocation ever lands in the WireGuard (10.200) or OpenVPN (10.201) overlay
// ranges. The first octets are baked into IPSecVethPoolBase, so this is a
// belt-and-braces guard against a future change to the format string.
func TestIPSecCalculateVethIPs_NoCrossOverlayCollision(t *testing.T) {
	m := ipsecTestManager()
	for _, id := range []int{0, 1, 64, 100, 1000, 16383} {
		host, ns, subnet := m.calculateVethIPs(id)
		for _, addr := range []string{host, ns, subnet} {
			if has10Prefix(addr, "10.200.") || has10Prefix(addr, "10.201.") {
				t.Errorf("exit %d produced %q which collides with WG/OpenVPN overlay range", id, addr)
			}
			if !has10Prefix(addr, "10.202.") {
				t.Errorf("exit %d produced %q outside the 10.202 IPSec pool", id, addr)
			}
		}
	}
}

func has10Prefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

// TestIPSecVethNamesFromExitID pins veth/namespace name construction. These are
// the strings CreateNamespace/DeleteNamespace/SetupFirewallRules build from the
// prefixes + exit ID; they are tested here without invoking the exec paths.
func TestIPSecVethNamesFromExitID(t *testing.T) {
	cases := []struct {
		exitID    int
		exitName  string
		wantHost  string
		wantNS    string
		wantNSDev string
	}{
		{exitID: 0, exitName: "exit1", wantHost: "vi0-0", wantNS: "vi1-0", wantNSDev: "ns-ipsec-exit1"},
		{exitID: 7, exitName: "my-exit", wantHost: "vi0-7", wantNS: "vi1-7", wantNSDev: "ns-ipsec-my-exit"},
		{exitID: 123, exitName: "edge_node", wantHost: "vi0-123", wantNS: "vi1-123", wantNSDev: "ns-ipsec-edge_node"},
	}
	for _, tc := range cases {
		vethHost := IPSecVethHostPrefix + strconv.Itoa(tc.exitID)
		vethNS := IPSecVethNSPrefix + strconv.Itoa(tc.exitID)
		namespace := IPSecNamespacePrefix + tc.exitName
		if vethHost != tc.wantHost {
			t.Errorf("vethHost(%d) = %q, want %q", tc.exitID, vethHost, tc.wantHost)
		}
		if vethNS != tc.wantNS {
			t.Errorf("vethNS(%d) = %q, want %q", tc.exitID, vethNS, tc.wantNS)
		}
		if namespace != tc.wantNSDev {
			t.Errorf("namespace(%q) = %q, want %q", tc.exitName, namespace, tc.wantNSDev)
		}
		// Host and ns veth names for the same exit must never collide.
		if vethHost == vethNS {
			t.Errorf("veth host and ns names collide for exit %d: %q", tc.exitID, vethHost)
		}
	}
}

// ----------------------------------------------------------------------------
// SKIPPED (impure — exec / netns / file-IO, not unit-testable without a live
// host and root):
//   CreateNamespace, DeleteNamespace, NamespaceExists, GetNamespaceInfo,
//   ListNamespaces, ExecInNamespace, ExecInNamespaceWithTimeout,
//   createNetworkNamespace, deleteNetworkNamespace, namespaceExists,
//   getNamespaceInfo, createVethPair, deleteVethPair, setupNamespaceRouting,
//   StartCharonInNamespace, stopCharonInNamespace, isCharonRunningInNamespace,
//   InitiateConnectionInNamespace, TerminateConnectionInNamespace,
//   GetSAStatusInNamespace, SetupFirewallRules, cleanupFirewallRules,
//   SetupClientRouting, RemoveClientRouting, CheckNamespaceHealth,
//   GetExternalIP, WriteConfigInNamespace, DeleteConfigInNamespace.
// Only calculateVethIPs and the constant-driven name construction are pure.
// ----------------------------------------------------------------------------
