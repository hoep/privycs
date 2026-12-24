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
	if len(delta.RoutesToAdd) != 0 {
		t.Fatalf("a gateway-less tunN route must never be replayed, got add=%d", len(delta.RoutesToAdd))
	}

	// Missing from the kernel (OpenVPN mid-restart): still not re-added by name.
	delta = w.calculateRouteDelta(desired, nil)
	if len(delta.RoutesToAdd) != 0 {
		t.Fatalf("a missing tunN device route must be left to OpenVPN, got add=%d", len(delta.RoutesToAdd))
	}
}

// The host-mutating re-pin must be off under go test.
func TestRoutingSyncRepinDisabledInTests(t *testing.T) {
	if routingSyncRepinsOpenVPN {
		t.Fatal("routingSyncRepinsOpenVPN must be false under go test")
	}
}
