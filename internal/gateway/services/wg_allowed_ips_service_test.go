package services

import "testing"

func TestComputeWGClientAllowedIPsBase(t *testing.T) {
	cases := []struct {
		name             string
		peerType         string
		isOverlayClient  bool
		serverNetworks   string
		interfaceAddress string
		want             string
	}{
		// Router: split networks win; else fall back to first interface address; no ::/0 append.
		{"router with networks", "router", false, "10.0.0.0/24, 10.1.0.0/24", "192.168.1.1/24", "10.0.0.0/24, 10.1.0.0/24"},
		{"router no networks -> first iface addr", "router", false, "", "192.168.1.1/24, fd00::1/64", "192.168.1.1/24"},
		{"router no networks no addr -> empty", "router", false, "", "", ""},
		// Non-router full-tunnel: empty networks -> default already has ::/0.
		{"client full-tunnel", "client", false, "", "10.9.9.9/32", "0.0.0.0/0, ::/0"},
		{"overlay full-tunnel", "client", true, "", "10.9.9.9/32", "0.0.0.0/0, ::/0"},
		// Non-router split-tunnel WITHOUT v6 -> fail-closed ::/0 is appended.
		{"client split v4-only appends ::/0", "client", false, "10.100.0.0/16", "", "10.100.0.0/16, ::/0"},
		{"overlay split v4-only appends ::/0", "mobile", true, "10.100.0.0/16", "", "10.100.0.0/16, ::/0"},
		// Split-tunnel that ALREADY claims ::/0 -> no duplicate append.
		{"split already has ::/0", "client", false, "10.0.0.0/8, ::/0", "", "10.0.0.0/8, ::/0"},
		// Unknown peer type behaves like the non-router branch.
		{"standard split appends ::/0", "standard", false, "172.16.0.0/12", "", "172.16.0.0/12, ::/0"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ComputeWGClientAllowedIPsBase(c.peerType, c.isOverlayClient, c.serverNetworks, c.interfaceAddress)
			if got != c.want {
				t.Errorf("ComputeWGClientAllowedIPsBase(%q,%v,%q,%q) = %q, want %q",
					c.peerType, c.isOverlayClient, c.serverNetworks, c.interfaceAddress, got, c.want)
			}
		})
	}
}
