package main

import "testing"

// TestGetClientSubnetIPv6_ProtocolAgnostic locks in the core invariant behind
// the AmneziaWG-shielded IPv6 return-route fix: the /64 subnet derivation that
// setupOverlayClientRoutingCommand (Step 6a) feeds into
// ensureNamespaceReturnRouteIPv6 must work IDENTICALLY for WireGuard
// (fd43:43:45::/64) and AmneziaWG (fd45:43:45::/64) client addresses.
//
// Regression guard: the original bug was NOT in this helper (it was always
// protocol-agnostic) but in the callers that never invoked it for AWG. This
// test documents that a single code path covers both prefixes, so the fix of
// "just call it for both" is sound.
func TestGetClientSubnetIPv6_ProtocolAgnostic(t *testing.T) {
	w := &WebSocketAgent{}

	cases := []struct {
		name       string
		clientV6   string
		wantSubnet string
	}{
		{"wireguard_shield", "fd43:43:45::6", "fd43:43:45::/64"},
		{"amneziawg_shield", "fd45:43:45::4", "fd45:43:45::/64"},
		{"amneziawg_shield_with_cidr", "fd45:43:45::4/128", "fd45:43:45::/64"},
		{"wireguard_high_host", "fd43:43:45::ffff:ffff:ffff:ffff", "fd43:43:45::/64"},
		{"ipv4_rejected", "10.100.113.6", ""},
		{"empty", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := w.getClientSubnetIPv6(tc.clientV6)
			if got != tc.wantSubnet {
				t.Errorf("getClientSubnetIPv6(%q) = %q, want %q", tc.clientV6, got, tc.wantSubnet)
			}
		})
	}
}
