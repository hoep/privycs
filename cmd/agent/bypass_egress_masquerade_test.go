package main

import "testing"

// TestParseBypassEgressDevice covers extraction of the egress device
// from realistic `ip route show table 50 <net>` output shapes.
func TestParseBypassEgressDevice(t *testing.T) {
	tests := []struct {
		name string
		line string
		want string
	}{
		{"via gateway dev eth1", "10.10.10.0/24 via 10.100.11.254 dev eth1 ", "eth1"},
		{"scope link dev eth1", "10.100.10.0/24 dev eth1 proto kernel scope link src 10.100.10.150", "eth1"},
		{"site2site wg dev", "10.10.10.0/24 dev wgRouter1 scope link ", "wgRouter1"},
		{"ipv6 via gw dev eth0", "2001:db8:f601:6b00::/56 via 2001:db8:a:1c61::2 dev eth0 metric 1024 pref medium", "eth0"},
		{"no dev token", "blackhole 10.0.0.0/8", ""},
		{"empty", "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseBypassEgressDevice(tc.line); got != tc.want {
				t.Fatalf("parseBypassEgressDevice(%q) = %q, want %q", tc.line, got, tc.want)
			}
		})
	}
}

// TestIsBypassSnatEligibleDevice verifies the universal denylist: every
// uplink/site-to-site forwarding device is eligible for bypass return
// SNAT (NOT limited to eth*/en*), and only overlay veths, the client
// shield/mobile tunnels, the OpenVPN exit and loopback are excluded.
func TestIsBypassSnatEligibleDevice(t *testing.T) {
	eligible := []string{
		"eth0", "eth1", "enp3s0", "eno1", "ens18",
		"wgRouter1", "wgRouter9", "wgSite2Site", "wg0",
		"br0", "bond0", "vlan100", "vmbr0",
	}
	for _, d := range eligible {
		if !isBypassSnatEligibleDevice(d) {
			t.Errorf("isBypassSnatEligibleDevice(%q) = false, want true", d)
		}
	}
	excluded := []string{
		"", "lo",
		"v0-1452430", "v1-1452430",
		"tun0", "tun1",
		"wgMobile2", "awgMobile1",
		"awgShield2", "wgShield2", "awgShield1",
	}
	for _, d := range excluded {
		if isBypassSnatEligibleDevice(d) {
			t.Errorf("isBypassSnatEligibleDevice(%q) = true, want false", d)
		}
	}
}
