package main

import "testing"

// Incident 2026-07-12 replayed: the discovered snapshot says the shield client
// subnet lives on tun1, but after a restart OpenVPN put it on tun0. The sync
// must not "update" the correct kernel route to the stale device name.
func TestCalculateRouteDelta_SkipsSwappedTunDeviceRoute(t *testing.T) {
	w := &WebSocketAgent{}
	tun1 := "tun1"
	desired := []AgentRouteExpanded{
		{DestinationCIDR: "10.100.121.0/24", InterfaceName: &tun1, RoutingTableID: 254},
	}
	current := []RouteEntry{
		{DestinationCIDR: "10.100.121.0/24", Interface: "tun0", RoutingTableID: 254},
	}
	delta := w.calculateRouteDelta(desired, current)
	if len(delta.RoutesToUpdate) != 0 || len(delta.RoutesToAdd) != 0 {
		t.Fatalf("a gateway-less tunN route must never be replayed, got update=%d add=%d",
			len(delta.RoutesToUpdate), len(delta.RoutesToAdd))
	}

	// Missing from the kernel (OpenVPN mid-restart): still not re-added by name.
	delta = w.calculateRouteDelta(desired, nil)
	if len(delta.RoutesToAdd) != 0 {
		t.Fatalf("a missing tunN device route must be left to OpenVPN, got add=%d", len(delta.RoutesToAdd))
	}
}

// Only start-order devices without a gateway are skipped; WireGuard device
// routes and static routes via a gateway keep the old behaviour.
func TestIsStartOrderDeviceRoute(t *testing.T) {
	gw := "10.100.11.254"
	cases := []struct {
		name  string
		iface string
		gw    *string
		want  bool
	}{
		{"openvpn tun", "tun0", nil, true},
		{"openvpn tap", "tap12", nil, true},
		{"wireguard stable name", "wgShield1", nil, false},
		{"tun prefix but named", "tunnel0", nil, false},
		{"static route via gateway on tun", "tun0", &gw, false},
		{"lan route", "eth1", &gw, false},
	}
	for _, c := range cases {
		iface := c.iface
		r := AgentRouteExpanded{DestinationCIDR: "10.0.0.0/24", InterfaceName: &iface, Gateway: c.gw}
		if got := isStartOrderDeviceRoute(r); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
	if isStartOrderDeviceRoute(AgentRouteExpanded{DestinationCIDR: "10.0.0.0/24"}) {
		t.Error("a route without interface is not a device route")
	}
}

// The host-mutating re-pin must be off under go test.
func TestRoutingSyncRepinDisabledInTests(t *testing.T) {
	if routingSyncRepinsOpenVPN {
		t.Fatal("routingSyncRepinsOpenVPN must be false under go test")
	}
}
