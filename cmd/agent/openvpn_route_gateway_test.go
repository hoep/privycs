package main

import "testing"

// A client with an address from the pool has no fixed address. It still needs the
// gateway of the tunnel, or it sends nothing through it.
func TestOpenvpnRouteGateway(t *testing.T) {
	for _, tc := range []struct{ client, server, want string }{
		{"", "10.72.0.1", "10.72.0.1"},
		{"10.72.0.9", "10.72.0.1", "10.72.0.1"},
		{"10.72.0.9", "", "10.72.0.254"},
		{"", "", ""},
		{"x", "y", ""},
		{"fd00::5", "fd00::1", ""},
	} {
		if got := openvpnRouteGateway(tc.client, tc.server); got != tc.want {
			t.Errorf("client %q, server %q: %q, want %q", tc.client, tc.server, got, tc.want)
		}
	}
}
