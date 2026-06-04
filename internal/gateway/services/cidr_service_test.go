package services

import (
	"strings"
	"testing"
)

// TestApplyExcludedNetworksToAllowedIPs covers the per-family CIDR
// subtraction that v0.8.1.185 introduced for split-tunnel + excluded
// network combinations. The previous code silently dropped excluded
// networks for any AllowedIPs that wasn't exactly "0.0.0.0/0, ::/0".
func TestApplyExcludedNetworksToAllowedIPs(t *testing.T) {
	tests := []struct {
		name           string
		allowed        string
		excluded       []string
		mustContain    []string
		mustNotContain []string
	}{
		{
			name:           "no_excludes_returns_unchanged",
			allowed:        "0.0.0.0/0, ::/0",
			excluded:       nil,
			mustContain:    []string{"0.0.0.0/0", "::/0"},
			mustNotContain: nil,
		},
		{
			name:           "full_tunnel_v6_exclude",
			allowed:        "0.0.0.0/0, ::/0",
			excluded:       []string{"2606:4700::/32"},
			mustContain:    []string{"0.0.0.0/0"},
			mustNotContain: []string{"::/0", "2606:4700::/32"},
		},
		{
			name:           "split_tunnel_v6_exclude_preserves_v4_split",
			allowed:        "10.100.0.0/16, ::/0",
			excluded:       []string{"2606:4700::/32"},
			mustContain:    []string{"10.100.0.0/16"},
			mustNotContain: []string{"0.0.0.0/0", "::/0", "2606:4700::/32"},
		},
		{
			name:           "split_tunnel_v4_only_with_v6_exclude_no_match",
			allowed:        "10.100.0.0/16",
			excluded:       []string{"2606:4700::/32"},
			mustContain:    []string{"10.100.0.0/16"},
			mustNotContain: []string{"::/", "2606:4700"},
		},
		{
			name:           "mixed_family_excludes",
			allowed:        "0.0.0.0/0, ::/0",
			excluded:       []string{"192.168.0.0/24", "2606:4700::/32"},
			mustContain:    []string{},
			mustNotContain: []string{"0.0.0.0/0", "::/0", "192.168.0.0/24", "2606:4700::/32"},
		},
		{
			name:           "exclude_outside_v4_split_no_change",
			allowed:        "10.100.0.0/16, ::/0",
			excluded:       []string{"192.168.0.0/24"},
			mustContain:    []string{"10.100.0.0/16", "::/0"},
			mustNotContain: []string{"192.168.0.0/24"},
		},
		{
			name:        "empty_allowed_returns_empty",
			allowed:     "",
			excluded:    []string{"2606:4700::/32"},
			mustContain: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ApplyExcludedNetworksToAllowedIPs(tt.allowed, tt.excluded)
			for _, m := range tt.mustContain {
				if !strings.Contains(got, m) {
					t.Errorf("expected result to contain %q, got %q", m, got)
				}
			}
			for _, m := range tt.mustNotContain {
				if strings.Contains(got, m) {
					t.Errorf("expected result NOT to contain %q, got %q", m, got)
				}
			}
		})
	}
}

// TestApplyExcludedNetworksToAllowedIPs_v6Split verifies that the CIDR-split
// for an excluded v6 prefix produces a sufficient number of fragments and
// that no resulting fragment overlaps the excluded range.
func TestApplyExcludedNetworksToAllowedIPs_v6Split(t *testing.T) {
	got := ApplyExcludedNetworksToAllowedIPs("::/0", []string{"2606:4700::/32"})
	if got == "" {
		t.Fatal("expected non-empty result")
	}
	parts := strings.Split(got, ", ")
	if len(parts) < 5 {
		t.Errorf("expected v6 CIDR-split into multiple fragments, got %d: %s", len(parts), got)
	}
	for _, p := range parts {
		if strings.HasPrefix(strings.TrimSpace(p), "2606:4700:") {
			t.Errorf("result contains excluded prefix %q: %s", p, got)
		}
	}
}

// Golden values captured from cmd/gateway's extractSubnetPrefix before
// extraction. The prefix is ALWAYS the first three octets (the /24 prefix)
// when the input has exactly four dot-parts -- independent of the actual mask
// -- else empty. The "/16 -> 10.100." case in the original doc comment was
// wrong; the real behavior ("/16 -> 10.100.110.") is pinned here.
func TestExtractSubnetPrefix(t *testing.T) {
	cases := []struct{ in, want string }{
		{"10.100.110.254/24", "10.100.110."},
		{"10.100.110.254/16", "10.100.110."}, // mask ignored: still first 3 octets
		{"10.8.0.5", "10.8.0."},              // bare IP, no CIDR
		{"192.168.1.1:8080", "192.168.1."},   // host:port: 4 dot-parts, port rides 4th
		{"", ""},                             // empty
		{"1.2.3", ""},                        // 3 parts -> empty
		{"1.2.3.4.5", ""},                    // 5 parts -> empty
	}
	for _, c := range cases {
		if got := ExtractSubnetPrefix(c.in); got != c.want {
			t.Errorf("ExtractSubnetPrefix(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// Golden values captured from cmd/gateway's extractIPv6Prefix before extraction.
// "::" wins (up to and including it); else up to and including the last colon;
// else empty.
func TestExtractIPv6Prefix(t *testing.T) {
	cases := []struct{ in, want string }{
		{"fd42:42:42::1/128", "fd42:42:42::"},
		{"fd52:52:52::ffff:ffff:ffff:ffff/64", "fd52:52:52::"},
		{"2001:db8:1:2:3:4:5:6/64", "2001:db8:1:2:3:4:5:"}, // no "::" -> last colon
		{"fe80::1", "fe80::"},
		{"nogroups", ""}, // no colon -> empty
		{"", ""},
	}
	for _, c := range cases {
		if got := ExtractIPv6Prefix(c.in); got != c.want {
			t.Errorf("ExtractIPv6Prefix(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
