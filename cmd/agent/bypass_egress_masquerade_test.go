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

// TestIsPlainL3EgressDevice verifies only plain L3 uplinks (eth*/en*)
// are eligible for bypass return SNAT; tunnels, site2site routers,
// overlay veths and shield interfaces must be excluded so the
// transparent site2site path and the overlay exit are not regressed.
func TestIsPlainL3EgressDevice(t *testing.T) {
	eligible := []string{"eth0", "eth1", "enp3s0", "eno1", "ens18"}
	for _, d := range eligible {
		if !isPlainL3EgressDevice(d) {
			t.Errorf("isPlainL3EgressDevice(%q) = false, want true", d)
		}
	}
	excluded := []string{
		"", "wgRouter1", "wgShield2", "awgShield2", "wgMobile2",
		"tun0", "v0-1452430", "v1-1452430", "xfrm0", "lo", "docker0",
	}
	for _, d := range excluded {
		if isPlainL3EgressDevice(d) {
			t.Errorf("isPlainL3EgressDevice(%q) = true, want false", d)
		}
	}
}
