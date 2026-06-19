package main

import "testing"

// Tests for the pure helper functions in openvpn_config_introspection.go.
//
// The two top-level entry points (collectOpenVPNInterfaceNetworkInfos and
// parseOpenVPNConfigNetworks) both shell out via execCommand("cat"/"ls")
// and read root-owned files, so they are exec/file-IO bound and are NOT
// unit-testable without invoking sudo on the host. They are intentionally
// skipped here. Their parsing logic is exercised indirectly through the
// pure helpers below, which carry all the value-conversion behaviour:
//   - ipAndMaskToHostCIDR   (IPv4 ip + dotted mask -> host CIDR)
//   - parseDottedMask       (dotted-decimal netmask -> net.IPMask)
//   - ipv6NetworkToGatewayCIDR (IPv6 network CIDR -> ::1 gateway CIDR)
//
// All three are live code: parseOpenVPNConfigNetworks calls them, and it is
// in turn called from openvpn_log_monitor.go and websocket_agent_openvpn.go.

func TestOVPNIntrospectionIPAndMaskToHostCIDR(t *testing.T) {
	tests := []struct {
		name string
		ip   string
		mask string
		want string
	}{
		// Privycs-native gateway-IP form: host portion is preserved, NOT
		// masked down to the network address.
		{"standard /24 keeps host octet", "10.100.130.254", "255.255.255.0", "10.100.130.254/24"},
		{"network address keeps zero host", "10.100.130.0", "255.255.255.0", "10.100.130.0/24"},
		{"/16 mask", "172.16.5.10", "255.255.0.0", "172.16.5.10/16"},
		{"/25 non-octet boundary", "192.168.1.130", "255.255.255.128", "192.168.1.130/25"},
		{"/32 host route", "10.0.0.1", "255.255.255.255", "10.0.0.1/32"},

		// /0 mask: ones=0 but bits=32, so the bits==0 guard does NOT reject
		// it -- the function returns a "/0" CIDR. (Documents real behaviour.)
		{"zero mask yields /0", "10.0.0.1", "0.0.0.0", "10.0.0.1/0"},

		// Invalid IP inputs.
		{"empty ip", "", "255.255.255.0", ""},
		{"garbage ip", "not-an-ip", "255.255.255.0", ""},
		{"ipv6 rejected (no To4)", "fd42::1", "255.255.255.0", ""},

		// Invalid / non-canonical masks.
		{"empty mask", "10.0.0.1", "", ""},
		{"too few mask octets", "10.0.0.1", "255.255.255", ""},
		{"mask octet over 255", "10.0.0.1", "256.0.0.0", ""},
		{"non-contiguous mask rejected", "10.0.0.1", "255.0.255.0", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ipAndMaskToHostCIDR(tt.ip, tt.mask)
			if got != tt.want {
				t.Errorf("ipAndMaskToHostCIDR(%q, %q) = %q, want %q", tt.ip, tt.mask, got, tt.want)
			}
		})
	}
}

func TestOVPNIntrospectionParseDottedMask(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantNil  bool
		wantOnes int // only checked when wantNil is false
		wantBits int // only checked when wantNil is false
	}{
		{"class C", "255.255.255.0", false, 24, 32},
		{"class B", "255.255.0.0", false, 16, 32},
		{"full mask", "255.255.255.255", false, 32, 32},
		{"zero mask is canonical", "0.0.0.0", false, 0, 32},
		{"/25", "255.255.255.128", false, 25, 32},

		// net.IPMask.Size() returns (0,0) for non-contiguous masks. The
		// mask is non-nil but Size reports bits==0; callers use bits==0
		// to reject it.
		{"non-contiguous mask non-nil but Size 0/0", "255.0.255.0", false, 0, 0},

		// Regex / range rejections return nil outright.
		{"three octets", "255.255.255", true, 0, 0},
		{"five octets", "255.255.255.255.0", true, 0, 0},
		{"octet over 255", "255.255.255.256", true, 0, 0},
		{"empty string", "", true, 0, 0},
		{"non-numeric", "a.b.c.d", true, 0, 0},
		{"trailing dot", "255.255.255.0.", true, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := parseDottedMask(tt.input)
			if tt.wantNil {
				if m != nil {
					t.Errorf("parseDottedMask(%q) = %v, want nil", tt.input, m)
				}
				return
			}
			if m == nil {
				t.Fatalf("parseDottedMask(%q) = nil, want non-nil mask", tt.input)
			}
			ones, bits := m.Size()
			if ones != tt.wantOnes || bits != tt.wantBits {
				t.Errorf("parseDottedMask(%q).Size() = (%d, %d), want (%d, %d)",
					tt.input, ones, bits, tt.wantOnes, tt.wantBits)
			}
		})
	}
}

func TestOVPNIntrospectionIPv6NetworkToGatewayCIDR(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		// ParseCIDR masks the address to the network, then ::1 is synthesised.
		{"ULA /64", "fd42::/64", "fd42::1/64"},
		{"longer ULA prefix", "fd42:43:45::/64", "fd42:43:45::1/64"},
		{"global /32", "2001:db8::/32", "2001:db8::1/32"},

		// Host bits in input are masked away first, so a non-zero host still
		// yields the ::1 gateway of the network.
		{"input with host bits normalised to ::1", "fd42::ff/64", "fd42::1/64"},

		// ParseCIDR("::/0") is valid; bits==128 so it is accepted, ones=0.
		{"all-zero /0 accepted", "::/0", "::1/0"},

		// Rejections.
		{"ipv4 cidr rejected (To4 non-nil)", "10.0.0.0/24", ""},
		{"bare ipv6 without prefix", "fd42::", ""},
		{"garbage", "not-a-cidr", ""},
		{"empty", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ipv6NetworkToGatewayCIDR(tt.input)
			if got != tt.want {
				t.Errorf("ipv6NetworkToGatewayCIDR(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
