package main

import "testing"

// Pure-function unit tests for connect_router_mode.go. The DB-touching methods
// (finalizeRouterModePeer / ensureRouterSubnetAccess) are covered by the
// enrollment handler tests; these pin the CIDR/AllowedIPs/ACL-dedup helpers.

func TestNormalizeCIDRList(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"":                             "",
		"  ":                           "",
		"192.168.1.0/24":               "192.168.1.0/24",
		" 192.168.1.0/24 , fd00::/64 ": "192.168.1.0/24, fd00::/64",
		"a, ,b":                        "a, b",
	}
	for in, want := range cases {
		if got := normalizeCIDRList(in); got != want {
			t.Errorf("normalizeCIDRList(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSplitCIDRSlice(t *testing.T) {
	t.Parallel()
	// Canonicalizes and drops invalid entries.
	got := splitCIDRSlice("192.168.1.5/24, not-a-cidr, fd00:cafe::7/64, ")
	want := []string{"192.168.1.0/24", "fd00:cafe::/64"}
	if len(got) != len(want) {
		t.Fatalf("splitCIDRSlice len = %d (%v), want %d", len(got), got, len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("splitCIDRSlice[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	if len(splitCIDRSlice("")) != 0 {
		t.Errorf("empty input must yield no subnets")
	}
}

func TestDeriveInterfaceSubnets(t *testing.T) {
	t.Parallel()
	got := deriveInterfaceSubnets("10.100.110.1/24, fd00:110::1/64")
	if got != "10.100.110.0/24, fd00:110::/64" {
		t.Errorf("deriveInterfaceSubnets = %q", got)
	}
	if deriveInterfaceSubnets("garbage") != "" {
		t.Errorf("unparseable address must yield empty return-route set")
	}
}

func TestValidateAdvertisedRoutes(t *testing.T) {
	t.Parallel()
	if err := validateAdvertisedRoutes(""); err == nil {
		t.Error("empty advertised routes must be rejected")
	}
	if err := validateAdvertisedRoutes("192.168.1.0/24, fd00::/64"); err != nil {
		t.Errorf("valid dual-stack CIDRs must pass: %v", err)
	}
	if err := validateAdvertisedRoutes("192.168.1.0/24, 10.0.0.1"); err == nil {
		t.Error("a bare IP (no mask) must be rejected")
	}
}

func TestRouterModeServerAllowedIPs(t *testing.T) {
	t.Parallel()
	// Non-router token: tunnel IPs returned unchanged.
	plain := &ConnectEnrollmentToken{RouterMode: false, AdvertisedRoutes: "192.168.1.0/24"}
	if got := routerModeServerAllowedIPs("10.0.0.5/32", plain); got != "10.0.0.5/32" {
		t.Errorf("non-router must be unchanged, got %q", got)
	}
	// Router token: advertised subnets appended.
	router := &ConnectEnrollmentToken{RouterMode: true, AdvertisedRoutes: " 192.168.1.0/24 , fd00::/64 "}
	if got := routerModeServerAllowedIPs("10.0.0.5/32, fd00:a::5/128", router); got != "10.0.0.5/32, fd00:a::5/128, 192.168.1.0/24, fd00::/64" {
		t.Errorf("router AllowedIPs = %q", got)
	}
	// Router token with empty routes: unchanged (defensive).
	empty := &ConnectEnrollmentToken{RouterMode: true, AdvertisedRoutes: "  "}
	if got := routerModeServerAllowedIPs("10.0.0.5/32", empty); got != "10.0.0.5/32" {
		t.Errorf("empty routes must not append, got %q", got)
	}
}

func TestRouterModeClientConfig(t *testing.T) {
	t.Parallel()
	// Non-router: fallback returned, no router block.
	ai, cfg := routerModeClientConfig(&ConnectEnrollmentToken{RouterMode: false}, "10.0.0.1/24", "0.0.0.0/0, ::/0")
	if ai != "0.0.0.0/0, ::/0" || cfg != nil {
		t.Errorf("non-router must pass through: ai=%q cfg=%v", ai, cfg)
	}
	// Router: client routes the interface subnet(s), NAT flag propagated.
	tok := &ConnectEnrollmentToken{RouterMode: true, AdvertisedRoutes: "192.168.1.0/24", RouterNAT: true}
	ai, cfg = routerModeClientConfig(tok, "10.100.110.1/24, fd00:110::1/64", "0.0.0.0/0, ::/0")
	if cfg == nil || !cfg.Enabled || !cfg.NAT {
		t.Fatalf("router cfg missing/incomplete: %+v", cfg)
	}
	if cfg.ReturnRoutes != "10.100.110.0/24, fd00:110::/64" || ai != cfg.ReturnRoutes {
		t.Errorf("client return routes = %q (ai=%q)", cfg.ReturnRoutes, ai)
	}
	if cfg.AdvertisedRoutes != "192.168.1.0/24" {
		t.Errorf("advertised routes not propagated: %q", cfg.AdvertisedRoutes)
	}
	// Router with unparseable interface address falls back so the client still connects.
	ai, cfg = routerModeClientConfig(tok, "garbage", "0.0.0.0/0, ::/0")
	if ai != "0.0.0.0/0, ::/0" || cfg.ReturnRoutes != "" {
		t.Errorf("unparseable address must fall back: ai=%q return=%q", ai, cfg.ReturnRoutes)
	}
}

func TestFindNetworkIDByCIDR(t *testing.T) {
	t.Parallel()
	nets := []map[string]interface{}{
		{"id": "net-a", "network_cidr": "192.168.1.0/24"},
		{"id": "net-b", "network_cidr": "10.0.0.0/8"},
	}
	// Host-address form must match the same masked network.
	if id := findNetworkIDByCIDR(nets, "192.168.1.0/24"); id != "net-a" {
		t.Errorf("exact match = %q, want net-a", id)
	}
	if id := findNetworkIDByCIDR(nets, "172.16.0.0/12"); id != "" {
		t.Errorf("no match must be empty, got %q", id)
	}
}

func TestHasAllUsersGrant(t *testing.T) {
	t.Parallel()
	netID := "net-a"
	other := "net-b"
	grants := []AccessGrant{
		{AppliesToAllUsers: true, IsActive: true, NetworkID: &netID},
		{AppliesToAllUsers: false, IsActive: true, NetworkID: &other},
	}
	if !hasAllUsersGrant(grants, "net-a") {
		t.Error("existing active all-users grant must be detected")
	}
	if hasAllUsersGrant(grants, "net-b") {
		t.Error("non-all-users grant must not count")
	}
	// Inactive all-users grant must not count.
	inactive := []AccessGrant{{AppliesToAllUsers: true, IsActive: false, NetworkID: &netID}}
	if hasAllUsersGrant(inactive, "net-a") {
		t.Error("inactive grant must not count")
	}
}
