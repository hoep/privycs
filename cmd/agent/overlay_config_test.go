package main

import "testing"

// saveWGOverlayConfig snapshots the global WireGuard overlay config so tests that
// mutate it can restore the original values, keeping the shared global state clean
// for other tests in the package. Mirrors saveOvpnOverlayConfig in the OpenVPN
// sibling test.
func saveWGOverlayConfig(t *testing.T) {
	t.Helper()
	base, prefix := GetOverlayNetworkConfig()
	t.Cleanup(func() {
		overlayNetConfig.mutex.Lock()
		overlayNetConfig.VethBaseSubnet = base
		overlayNetConfig.VethPrefixLength = prefix
		overlayNetConfig.mutex.Unlock()
	})
}

// resetWGOverlayConfigToDefaults forces the global config back to the documented
// defaults so individual cases are deterministic regardless of prior mutations.
func resetWGOverlayConfigToDefaults() {
	overlayNetConfig.mutex.Lock()
	overlayNetConfig.VethBaseSubnet = "10.200.0.0/16"
	overlayNetConfig.VethPrefixLength = 30
	overlayNetConfig.mutex.Unlock()
}

func TestWGOverlayDefaults(t *testing.T) {
	saveWGOverlayConfig(t)
	resetWGOverlayConfigToDefaults()

	base, prefix := GetOverlayNetworkConfig()
	if base != "10.200.0.0/16" {
		t.Errorf("default base subnet = %q, want 10.200.0.0/16", base)
	}
	if prefix != 30 {
		t.Errorf("default prefix length = %d, want 30", prefix)
	}
	// The WireGuard overlay base MUST differ from OpenVPN's 10.201.x.x range to
	// avoid veth-subnet collisions when both overlay types run on the same host.
	if base == "10.201.0.0/16" {
		t.Errorf("WireGuard overlay base collides with OpenVPN range: %q", base)
	}
}

func TestWGSetOverlayNetworkConfig(t *testing.T) {
	saveWGOverlayConfig(t)

	cases := []struct {
		name       string
		base       string
		prefix     int
		wantBase   string
		wantPrefix int
	}{
		{
			name:       "both fields set",
			base:       "10.150.0.0/16",
			prefix:     29,
			wantBase:   "10.150.0.0/16",
			wantPrefix: 29,
		},
		{
			name:       "empty base keeps default",
			base:       "",
			prefix:     28,
			wantBase:   "10.200.0.0/16",
			wantPrefix: 28,
		},
		{
			name:       "zero prefix keeps default",
			base:       "10.99.0.0/16",
			prefix:     0,
			wantBase:   "10.99.0.0/16",
			wantPrefix: 30,
		},
		{
			name:       "negative prefix keeps default",
			base:       "10.88.0.0/16",
			prefix:     -7,
			wantBase:   "10.88.0.0/16",
			wantPrefix: 30,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resetWGOverlayConfigToDefaults()
			SetOverlayNetworkConfig(tc.base, tc.prefix)
			base, prefix := GetOverlayNetworkConfig()
			if base != tc.wantBase {
				t.Errorf("base = %q, want %q", base, tc.wantBase)
			}
			if prefix != tc.wantPrefix {
				t.Errorf("prefix = %d, want %d", prefix, tc.wantPrefix)
			}
		})
	}
}

// TestWGCalculateVethSubnetFromIndex pins the deterministic encoded-index math.
// The gateway encodes a subnet as thirdOctet*256 + fourthOctet; the agent decodes
// it back and emits firstOctet.secondOctet.thirdOctet.{net,net+1,net+2}. The
// first/second octets come from the base subnet, the third/fourth from the index.
func TestWGCalculateVethSubnetFromIndex(t *testing.T) {
	saveWGOverlayConfig(t)

	cases := []struct {
		name             string
		base             string
		prefix           int
		encodedIndex     int
		wantHostIP       string
		wantNsIP         string
		wantHostIPNoMask string
		wantSubnetCIDR   string
	}{
		{
			name:             "index 100*256 -> network .0",
			base:             "10.200.0.0/16",
			prefix:           30,
			encodedIndex:     100 * 256, // third=100 fourth=0
			wantHostIP:       "10.200.100.1/30",
			wantNsIP:         "10.200.100.2/30",
			wantHostIPNoMask: "10.200.100.1",
			wantSubnetCIDR:   "10.200.100.0/30",
		},
		{
			name:             "gateway /28 allocation 10.156.248.0",
			base:             "10.200.0.0/16",
			prefix:           30,
			encodedIndex:     156*256 + 248, // third=156 fourth=248
			wantHostIP:       "10.200.156.249/30",
			wantNsIP:         "10.200.156.250/30",
			wantHostIPNoMask: "10.200.156.249",
			wantSubnetCIDR:   "10.200.156.248/30",
		},
		{
			name:             "fourth octet aligned to /30 boundary",
			base:             "10.200.0.0/16",
			prefix:           30,
			encodedIndex:     120*256 + 96, // already aligned
			wantHostIP:       "10.200.120.97/30",
			wantNsIP:         "10.200.120.98/30",
			wantHostIPNoMask: "10.200.120.97",
			wantSubnetCIDR:   "10.200.120.96/30",
		},
		{
			name:             "fourth octet NOT aligned is re-aligned down to /30",
			base:             "10.200.0.0/16",
			prefix:           30,
			encodedIndex:     100*256 + 6, // fourth=6 -> network 4
			wantHostIP:       "10.200.100.5/30",
			wantNsIP:         "10.200.100.6/30",
			wantHostIPNoMask: "10.200.100.5",
			wantSubnetCIDR:   "10.200.100.4/30",
		},
		{
			name:             "custom base octets honored",
			base:             "172.16.0.0/16",
			prefix:           28,
			encodedIndex:     50*256 + 32, // third=50 fourth=32
			wantHostIP:       "172.16.50.33/28",
			wantNsIP:         "172.16.50.34/28",
			wantHostIPNoMask: "172.16.50.33",
			wantSubnetCIDR:   "172.16.50.32/28",
		},
		{
			name:             "invalid base falls back to 10.200 second octet",
			base:             "not-a-cidr",
			prefix:           30,
			encodedIndex:     100 * 256,
			wantHostIP:       "10.200.100.1/30",
			wantNsIP:         "10.200.100.2/30",
			wantHostIPNoMask: "10.200.100.1",
			wantSubnetCIDR:   "10.200.100.0/30",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resetWGOverlayConfigToDefaults()
			// Inject base directly so we can exercise the unparseable fallback
			// path (SetOverlayNetworkConfig validates non-empty only, not CIDR).
			overlayNetConfig.mutex.Lock()
			overlayNetConfig.VethBaseSubnet = tc.base
			overlayNetConfig.VethPrefixLength = tc.prefix
			overlayNetConfig.mutex.Unlock()

			host, ns, hostNoMask, cidr := CalculateVethSubnetFromIndex(tc.encodedIndex)
			if host != tc.wantHostIP {
				t.Errorf("hostIP = %q, want %q", host, tc.wantHostIP)
			}
			if ns != tc.wantNsIP {
				t.Errorf("nsIP = %q, want %q", ns, tc.wantNsIP)
			}
			if hostNoMask != tc.wantHostIPNoMask {
				t.Errorf("hostIPNoMask = %q, want %q", hostNoMask, tc.wantHostIPNoMask)
			}
			if cidr != tc.wantSubnetCIDR {
				t.Errorf("subnetCIDR = %q, want %q", cidr, tc.wantSubnetCIDR)
			}
		})
	}
}

// TestWGCalculateVethSubnet pins the hash-based peer->subnet allocation. These
// expectations are computed directly from the documented algorithm
// (Knuth multiplicative hash, %2496, third=100+idx/16, fourth=(idx%16)*16).
func TestWGCalculateVethSubnet(t *testing.T) {
	saveWGOverlayConfig(t)
	resetWGOverlayConfigToDefaults()

	cases := []struct {
		name           string
		peerID         int
		wantHostIP     string
		wantNsIP       string
		wantSubnetCIDR string
	}{
		{
			name:           "peer 0 -> uniqueIndex 0 -> 10.200.100.0/30",
			peerID:         0,
			wantHostIP:     "10.200.100.1/30",
			wantNsIP:       "10.200.100.2/30",
			wantSubnetCIDR: "10.200.100.0/30",
		},
		{
			name:           "peer 1 -> uniqueIndex 326",
			peerID:         1,
			wantHostIP:     "10.200.120.97/30",
			wantNsIP:       "10.200.120.98/30",
			wantSubnetCIDR: "10.200.120.96/30",
		},
		{
			name:           "peer 5 -> uniqueIndex 2336",
			peerID:         5,
			wantHostIP:     "10.200.246.1/30",
			wantNsIP:       "10.200.246.2/30",
			wantSubnetCIDR: "10.200.246.0/30",
		},
		{
			// peerID 9984 == one full OpenVPN-style modulo cycle; the hash
			// approach deliberately does NOT collide with peer 0.
			name:           "peer 9984 does not collide with peer 0",
			peerID:         9984,
			wantHostIP:     "10.200.208.145/30",
			wantNsIP:       "10.200.208.146/30",
			wantSubnetCIDR: "10.200.208.144/30",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			host, ns, _, cidr := CalculateVethSubnet(tc.peerID)
			if host != tc.wantHostIP {
				t.Errorf("hostIP = %q, want %q", host, tc.wantHostIP)
			}
			if ns != tc.wantNsIP {
				t.Errorf("nsIP = %q, want %q", ns, tc.wantNsIP)
			}
			if cidr != tc.wantSubnetCIDR {
				t.Errorf("subnetCIDR = %q, want %q", cidr, tc.wantSubnetCIDR)
			}
		})
	}
}

// TestWGCalculateVethSubnetDeterministic guards that the hash allocation is
// stable across calls (config sync relies on the same peer always mapping to the
// same veth subnet).
func TestWGCalculateVethSubnetDeterministic(t *testing.T) {
	saveWGOverlayConfig(t)
	resetWGOverlayConfigToDefaults()

	for _, pid := range []int{0, 1, 42, 9984, 100000} {
		a1, a2, a3, a4 := CalculateVethSubnet(pid)
		b1, b2, b3, b4 := CalculateVethSubnet(pid)
		if a1 != b1 || a2 != b2 || a3 != b3 || a4 != b4 {
			t.Errorf("CalculateVethSubnet(%d) not deterministic: %v vs %v", pid,
				[]string{a1, a2, a3, a4}, []string{b1, b2, b3, b4})
		}
	}
}

func TestWGGetVethBasePrefix(t *testing.T) {
	saveWGOverlayConfig(t)

	cases := []struct {
		name string
		base string
		want string
	}{
		{name: "default base", base: "10.200.0.0/16", want: "10."},
		{name: "custom 172 base", base: "172.16.0.0/16", want: "172."},
		{name: "invalid base falls back to 10.", base: "not-a-cidr", want: "10."},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resetWGOverlayConfigToDefaults()
			overlayNetConfig.mutex.Lock()
			overlayNetConfig.VethBaseSubnet = tc.base
			overlayNetConfig.mutex.Unlock()
			if got := GetVethBasePrefix(); got != tc.want {
				t.Errorf("GetVethBasePrefix() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestWGGetVethAddressRange(t *testing.T) {
	saveWGOverlayConfig(t)

	cases := []struct {
		name      string
		base      string
		wantFirst int
		wantMin   int
		wantMax   int
	}{
		// The algorithm always allocates second octet 100..255 regardless of the
		// base's own second octet, so only the FIRST octet tracks the base.
		{name: "default base", base: "10.200.0.0/16", wantFirst: 10, wantMin: 100, wantMax: 255},
		{name: "custom 172 base", base: "172.16.0.0/16", wantFirst: 172, wantMin: 100, wantMax: 255},
		{name: "invalid base falls back to 10/200/255", base: "not-a-cidr", wantFirst: 10, wantMin: 200, wantMax: 255},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resetWGOverlayConfigToDefaults()
			overlayNetConfig.mutex.Lock()
			overlayNetConfig.VethBaseSubnet = tc.base
			overlayNetConfig.mutex.Unlock()
			first, min, max := GetVethAddressRange()
			if first != tc.wantFirst || min != tc.wantMin || max != tc.wantMax {
				t.Errorf("GetVethAddressRange() = (%d,%d,%d), want (%d,%d,%d)",
					first, min, max, tc.wantFirst, tc.wantMin, tc.wantMax)
			}
		})
	}
}

// TestWGIsOverlayVethSubnet documents the ACTUAL membership behavior, including
// the false-negative and cross-protocol collision bugs flagged below.
func TestWGIsOverlayVethSubnet(t *testing.T) {
	saveWGOverlayConfig(t)
	resetWGOverlayConfigToDefaults()

	cases := []struct {
		name string
		cidr string
		want bool
	}{
		// Real veth subnet for peer 0 (third octet 100, %4==0) -> matches.
		{name: "real veth peer0 matches", cidr: "10.200.100.0/30", want: true},
		// /24 vpn pool is too large -> never veth infrastructure.
		{name: "vpn pool /24 not veth", cidr: "10.100.10.0/24", want: false},
		// First octet differs from base -> not veth.
		{name: "wrong first octet", cidr: "192.168.1.0/30", want: false},
		// A plain host IP (4th octet 1, not /30-aligned) is NOT a veth subnet after the
		// fourth-octet fix; veth ROUTE destinations are the /30 network (4th octet aligned),
		// which still matches (see "real veth peer0 matches" above).
		{name: "plain host ip not aligned", cidr: "10.200.100.1", want: false},
		{name: "empty string not veth", cidr: "", want: false},
		{name: "ipv6 not veth", cidr: "fe80::1/64", want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsOverlayVethSubnet(tc.cidr); got != tc.want {
				t.Errorf("IsOverlayVethSubnet(%q) = %v, want %v", tc.cidr, got, tc.want)
			}
		})
	}
}

// TestWGIsOverlayVethSubnet_FalseNegativeBug demonstrates that a genuine,
// algorithm-allocated veth subnet is NOT recognized when its third octet is not
// a multiple of 4. Peer 5 allocates 10.200.246.0/30 (third octet 246, 246%4==2),
// which IsOverlayVethSubnet wrongly classifies as a legitimate (non-veth) route.
//
// BUG (MEDIUM): the %4-alignment heuristic in IsOverlayVethSubnet inspects the
// IP's THIRD octet, but CalculateVethSubnet aligns the FOURTH octet to the /30
// boundary and lets the third octet be any value in 100..255. So roughly 3/4 of
// real veth subnets fail this membership test -> their infrastructure routes are
// NOT filtered. The correct expectation is `true`; the assertion below fails to
// keep the bug visible. NOT dead code: IsOverlayVethSubnet is used for route
// filtering.
func TestWGIsOverlayVethSubnet_FalseNegativeBug(t *testing.T) {
	// REGRESSION GUARD (was a confirmed bug, now FIXED): IsOverlayVethSubnet previously checked
	// the THIRD octet %4, but CalculateVethSubnet puts an arbitrary value (100-255) there and
	// /30-aligns the FOURTH octet. So a real veth /30 like peer 5's 10.200.246.0/30 was NOT
	// recognized and leaked past the route-discovery/sync filters. The fix inspects ipv4[3];
	// this asserts the real veth subnet is now recognized by the fallback heuristic.
	saveWGOverlayConfig(t)
	resetWGOverlayConfigToDefaults()

	// Sanity: this IS the subnet CalculateVethSubnet hands out for peer 5.
	_, _, _, cidr := CalculateVethSubnet(5)
	if cidr != "10.200.246.0/30" {
		t.Fatalf("precondition: peer 5 subnet = %q, want 10.200.246.0/30", cidr)
	}

	if got := IsOverlayVethSubnet(cidr); got != true {
		t.Errorf("BUG: real veth subnet %q misclassified IsOverlayVethSubnet=%v, want true "+
			"(%%4 heuristic checks wrong octet)", cidr, got)
	}
}

// TestWGIsOverlayVethSubnet_MatchesOpenVPNOverlayVeth documents that
// IsOverlayVethSubnet is GENERIC overlay-veth detection, not WireGuard-specific: it
// also matches an OpenVPN-overlay veth subnet (10.201.x.x). This is intended, not a
// bug -- both consumers (route_discovery / routing_sync) must exclude overlay veth
// infrastructure regardless of which overlay protocol created it. (The original
// "cross-protocol collision" framing was incorrect; only the third-vs-fourth-octet
// false negative -- see the skipped test above -- is a real defect.)
func TestWGIsOverlayVethSubnet_MatchesOpenVPNOverlayVeth(t *testing.T) {
	saveWGOverlayConfig(t)
	resetWGOverlayConfigToDefaults()

	const ovpnVeth = "10.201.4.0/30" // an OpenVPN overlay veth subnet
	if got := IsOverlayVethSubnet(ovpnVeth); got != true {
		t.Errorf("expected OpenVPN overlay veth %q to be treated as overlay infra (true), got %v", ovpnVeth, got)
	}
}

// TestWGIsOverlayVethSubnetMethod_OverlayStateExactMatch verifies the
// (*WebSocketAgent).isOverlayVethSubnet method: it recognizes a state-tracked veth via an
// exact OverlayState match, does not misclassify a legitimate /24, and falls back to the
// corrected heuristic when there is no overlayState.
func TestWGIsOverlayVethSubnetMethod_OverlayStateExactMatch(t *testing.T) {
	saveWGOverlayConfig(t)
	resetWGOverlayConfigToDefaults()

	st := NewOverlayState("agent-test")
	st.SetNamespace(&OverlayNamespaceEntry{PeerName: "p", PeerID: 5, VethSubnet: "10.200.246.0/30"})
	w := &WebSocketAgent{overlayState: st}

	// Exact OverlayState allocation -> recognized as overlay infrastructure.
	if !w.isOverlayVethSubnet("10.200.246.0/30") {
		t.Error("allocated veth subnet must be recognized via OverlayState exact-match")
	}
	// A legitimate /24 in the veth IP range is NOT veth infrastructure.
	if w.isOverlayVethSubnet("10.100.10.0/24") {
		t.Error("a legit /24 route must not be treated as veth")
	}
	// No overlayState -> falls back to the corrected heuristic, which still recognizes an
	// aligned veth /30 (the third-vs-fourth-octet fix).
	wNil := &WebSocketAgent{}
	if !wNil.isOverlayVethSubnet("10.200.244.0/30") {
		t.Error("with no overlayState the corrected heuristic should recognize an aligned veth /30")
	}
}

// TestWGGetVethSubnetForPeer covers the state-vs-calculation precedence: a
// Gateway-allocated subnet in OverlayState wins; otherwise it falls back to the
// local hash calculation. SetNamespace is in-memory only (no disk I/O).
func TestWGGetVethSubnetForPeer(t *testing.T) {
	saveWGOverlayConfig(t)
	resetWGOverlayConfigToDefaults()

	// nil state -> pure local calculation, identical to CalculateVethSubnet.
	t.Run("nil state falls back to calculation", func(t *testing.T) {
		gotHost, gotNs, gotNoMask, gotCIDR := GetVethSubnetForPeer(5, nil)
		wantHost, wantNs, wantNoMask, wantCIDR := CalculateVethSubnet(5)
		if gotHost != wantHost || gotNs != wantNs || gotNoMask != wantNoMask || gotCIDR != wantCIDR {
			t.Errorf("nil-state GetVethSubnetForPeer mismatch: got %v want %v",
				[]string{gotHost, gotNs, gotNoMask, gotCIDR},
				[]string{wantHost, wantNs, wantNoMask, wantCIDR})
		}
	})

	// State with a Gateway-allocated /28 subnet -> uses parseSubnetToVethIPs.
	t.Run("gateway-allocated subnet wins", func(t *testing.T) {
		st := NewOverlayState("agent-test")
		st.SetNamespace(&OverlayNamespaceEntry{
			PeerName:   "peerA",
			PeerID:     5,
			VethSubnet: "10.156.248.0/28",
		})
		host, ns, noMask, cidr := GetVethSubnetForPeer(5, st)
		if host != "10.156.248.1/28" {
			t.Errorf("hostIP = %q, want 10.156.248.1/28", host)
		}
		if ns != "10.156.248.2/28" {
			t.Errorf("nsIP = %q, want 10.156.248.2/28", ns)
		}
		if noMask != "10.156.248.1" {
			t.Errorf("hostIPNoMask = %q, want 10.156.248.1", noMask)
		}
		if cidr != "10.156.248.0/28" {
			t.Errorf("subnetCIDR = %q, want 10.156.248.0/28", cidr)
		}
	})

	// State exists but the peer is absent (or has an empty subnet) -> falls back.
	t.Run("absent peer in state falls back to calculation", func(t *testing.T) {
		st := NewOverlayState("agent-test")
		st.SetNamespace(&OverlayNamespaceEntry{PeerName: "other", PeerID: 999, VethSubnet: "10.156.248.0/28"})
		gotHost, _, _, gotCIDR := GetVethSubnetForPeer(5, st)
		wantHost, _, _, wantCIDR := CalculateVethSubnet(5)
		if gotHost != wantHost || gotCIDR != wantCIDR {
			t.Errorf("absent-peer fallback mismatch: got (%s,%s) want (%s,%s)",
				gotHost, gotCIDR, wantHost, wantCIDR)
		}
	})
}

// TestWGParseSubnetToVethIPs covers the Gateway-subnet -> veth-IP conversion,
// including the invalid-input fallback to the documented 10.100.0.x/28 defaults.
func TestWGParseSubnetToVethIPs(t *testing.T) {
	cases := []struct {
		name           string
		subnetCIDR     string
		wantHostMask   string
		wantNsMask     string
		wantHostNoMask string
		wantCIDR       string
	}{
		{
			name:           "valid /28 subnet",
			subnetCIDR:     "10.156.248.0/28",
			wantHostMask:   "10.156.248.1/28",
			wantNsMask:     "10.156.248.2/28",
			wantHostNoMask: "10.156.248.1",
			wantCIDR:       "10.156.248.0/28",
		},
		{
			name:           "valid /30 subnet",
			subnetCIDR:     "10.200.120.96/30",
			wantHostMask:   "10.200.120.97/30",
			wantNsMask:     "10.200.120.98/30",
			wantHostNoMask: "10.200.120.97",
			wantCIDR:       "10.200.120.96/30",
		},
		{
			name:           "invalid CIDR falls back to defaults",
			subnetCIDR:     "garbage",
			wantHostMask:   "10.100.0.1/28",
			wantNsMask:     "10.100.0.2/28",
			wantHostNoMask: "10.100.0.1",
			wantCIDR:       "10.100.0.0/28",
		},
		{
			name:           "empty string falls back to defaults",
			subnetCIDR:     "",
			wantHostMask:   "10.100.0.1/28",
			wantNsMask:     "10.100.0.2/28",
			wantHostNoMask: "10.100.0.1",
			wantCIDR:       "10.100.0.0/28",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			host, ns, noMask, cidr := parseSubnetToVethIPs(tc.subnetCIDR)
			if host != tc.wantHostMask {
				t.Errorf("hostIP = %q, want %q", host, tc.wantHostMask)
			}
			if ns != tc.wantNsMask {
				t.Errorf("nsIP = %q, want %q", ns, tc.wantNsMask)
			}
			if noMask != tc.wantHostNoMask {
				t.Errorf("hostIPNoMask = %q, want %q", noMask, tc.wantHostNoMask)
			}
			if cidr != tc.wantCIDR {
				t.Errorf("subnetCIDR = %q, want %q", cidr, tc.wantCIDR)
			}
		})
	}
}
