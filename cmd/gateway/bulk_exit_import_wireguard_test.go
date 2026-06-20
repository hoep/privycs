package main

import "testing"

// TestEndpointHost verifies the host extraction used to feed geo enrichment
// from a WireGuard peer Endpoint (host:port, [v6]:port, bare host, bare v6).
func TestEndpointHost(t *testing.T) {
	cases := []struct {
		name     string
		endpoint string
		want     string
	}{
		{"ipv4 with port", "203.0.113.10:51820", "203.0.113.10"},
		{"hostname with port", "vpn.example.com:51820", "vpn.example.com"},
		{"ipv6 bracketed with port", "[2001:db8::1]:51820", "2001:db8::1"},
		{"bare ipv4 no port", "203.0.113.10", "203.0.113.10"},
		{"bare hostname no port", "vpn.example.com", "vpn.example.com"},
		{"bare ipv6 bracketed no port", "[2001:db8::1]", "2001:db8::1"},
		{"whitespace trimmed", "  203.0.113.10:51820  ", "203.0.113.10"},
		{"empty", "", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := endpointHost(tc.endpoint); got != tc.want {
				t.Errorf("endpointHost(%q) = %q, want %q", tc.endpoint, got, tc.want)
			}
		})
	}
}
