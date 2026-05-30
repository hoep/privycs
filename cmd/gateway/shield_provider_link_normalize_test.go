package main

// Coverage tests for normalizeSubnet (Phase F-193).
//
// Pure function that converts an IP/mask string to its network
// address. The shield-provider bypass logic uses this to dedupe
// equivalent CIDRs (e.g., 10.0.0.1/24 and 10.0.0.5/24 both become
// 10.0.0.0/24).

import (
	"testing"
)

// CONTRACT PIN: /24+ subnets normalize to the network address by
// zeroing the last octet. Without this, the bypass list would
// retain duplicates for every host on the same /24.
func TestNormalizeSubnet_SlashTwentyFour(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in, want string
	}{
		{"10.100.113.1/24", "10.100.113.0/24"},
		{"10.100.113.255/24", "10.100.113.0/24"},
		{"192.168.1.42/25", "192.168.1.0/25"}, // /25 is also >= 24
		{"172.16.0.42/32", "172.16.0.0/32"},   // host route
	}
	for _, c := range cases {
		got := normalizeSubnet(c.in)
		if got != c.want {
			t.Errorf("input %q: got %q want %q", c.in, got, c.want)
		}
	}
}

// CONTRACT PIN: < /24 subnets pass through unchanged. The
// function doesn't try to zero higher octets; the caller is
// expected to use net.ParseCIDR for non-/24 ranges.
func TestNormalizeSubnet_LessThanSlash24PassesThrough(t *testing.T) {
	t.Parallel()
	cases := []string{
		"10.0.0.5/16", "10.5.5.5/8", "172.16.0.0/12",
	}
	for _, c := range cases {
		got := normalizeSubnet(c)
		if got != c {
			t.Errorf("input %q: should pass through, got %q", c, got)
		}
	}
}

// CONTRACT PIN: malformed input returns the raw input. The
// function is best-effort -- the caller validates CIDR shape
// upstream; this is just a normaliser for already-validated input.
func TestNormalizeSubnet_MalformedPassesThrough(t *testing.T) {
	t.Parallel()
	cases := []string{
		"",                // empty
		"10.0.0.1",        // no mask
		"not-a-cidr",      // garbage
		"10.0.0.1/foo",    // non-numeric mask
		"10.0/24",         // not 4 octets
		"10.0.0.1/2/3/24", // too many slashes
	}
	for _, c := range cases {
		got := normalizeSubnet(c)
		if got != c {
			t.Errorf("input %q: malformed input must pass through, got %q", c, got)
		}
	}
}
