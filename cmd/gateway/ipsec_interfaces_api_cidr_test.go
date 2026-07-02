package main

// Coverage tests for cidrToSubnet (Phase F-217).

import (
	"testing"

	"github.com/hoep/privycs/internal/gateway/netutil"
)

// CONTRACT PIN: a valid host CIDR (e.g. "10.0.0.5/24") MUST yield
// the network address ("10.0.0.0/24"). This is the canonical
// representation used to dedupe networks across the gateway.
func TestCidrToSubnet_HostToNetwork(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in, want string
	}{
		{"10.0.0.5/24", "10.0.0.0/24"},
		{"192.168.42.99/16", "192.168.0.0/16"},
		{"172.16.5.10/12", "172.16.0.0/12"},
		{"10.0.0.0/24", "10.0.0.0/24"}, // already-network passes through
	}
	for _, c := range cases {
		got := netutil.CIDRToSubnet(c.in)
		if got != c.want {
			t.Errorf("input %q: got %q want %q", c.in, got, c.want)
		}
	}
}

// CONTRACT PIN: an invalid CIDR yields empty string. The caller
// uses len()==0 as the "skip" signal; without this guard, a
// malformed CIDR would panic the network creation path.
func TestCidrToSubnet_InvalidReturnsEmpty(t *testing.T) {
	t.Parallel()
	for _, in := range []string{"", "not-a-cidr", "10.0.0.1", "10.0.0.1/99"} {
		if got := netutil.CIDRToSubnet(in); got != "" {
			t.Errorf("input %q: malformed must yield empty, got %q", in, got)
		}
	}
}

// CONTRACT PIN: IPv6 CIDRs also pass through to network form.
func TestCidrToSubnet_IPv6(t *testing.T) {
	t.Parallel()
	got := netutil.CIDRToSubnet("2001:db8::42/64")
	if got != "2001:db8::/64" {
		t.Errorf("got %q want 2001:db8::/64", got)
	}
}
