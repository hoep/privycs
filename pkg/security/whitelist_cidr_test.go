package security

import "testing"

func TestNormalizeToCIDR(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		// bare IPv4 host -> /32 (the defect that let a whitelisted IP get banned)
		{"198.51.100.66", "198.51.100.66/32"},
		{"10.0.0.1", "10.0.0.1/32"},
		// bare IPv6 host -> /128
		{"2001:db8:b:14ee::150", "2001:db8:b:14ee::150/128"},
		{"fd43:43:45::a", "fd43:43:45::a/128"},
		// already-prefixed CIDRs pass through unchanged
		{"10.0.0.0/8", "10.0.0.0/8"},
		{"172.16.0.0/12", "172.16.0.0/12"},
		{"2a01::/64", "2a01::/64"},
		{"198.51.100.66/32", "198.51.100.66/32"},
		// whitespace is trimmed
		{"  203.0.113.7  ", "203.0.113.7/32"},
		// empty / non-IP left untouched
		{"", ""},
		{"not-an-ip", "not-an-ip"},
	}
	for _, c := range cases {
		if got := NormalizeToCIDR(c.in); got != c.want {
			t.Errorf("NormalizeToCIDR(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
