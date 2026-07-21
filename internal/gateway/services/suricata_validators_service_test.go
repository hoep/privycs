package services

// Ported from cmd/gateway/suricata_api_validators_test.go (the IsValid* leaf
// tests). The request-struct validator tests stay in cmd/gateway.

import (
	"strings"
	"testing"
)

func TestIsValidUUID(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		{"550e8400-e29b-41d4-a716-446655440000", true},
		{"00000000-0000-0000-0000-000000000000", true},
		// REGRESSION GUARD: this is a *basic* shape check, NOT a strict
		// v4-uniqueness check. Any 8-4-4-4-12 hex layout passes.
		{"abcdefab-cdef-abcd-efab-cdefabcdefab", true},
		{"too-short", false},
		{"550e8400e29b41d4a716446655440000", false},     // missing hyphens
		{"550e8400-e29b-41d4-a716-44665544000", false},  // 11-char tail
		{"550e8400-e29b-41d4-a71-4466554400000", false}, // 3-char part 4
		{"", false},
	}
	for _, c := range cases {
		if got := IsValidUUID(c.s); got != c.want {
			t.Errorf("IsValidUUID(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}

func TestIsValidInterface(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		{"eth0", true},
		{"wlan0", true},
		{"enp0s3", true},
		{"under_score_ok", true},
		// 16 chars is the inclusive max.
		{strings.Repeat("a", 16), true},
		{strings.Repeat("a", 17), false},
		{"", false},
		{"eth-0", false}, // hyphen rejected
		{"eth 0", false}, // space rejected
		{"eth0!", false}, // punctuation rejected
		{"日本語0", false},  // multibyte chars rejected
	}
	for _, c := range cases {
		if got := IsValidInterface(c.s); got != c.want {
			t.Errorf("IsValidInterface(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}

func TestIsValidCIDR(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		{"10.0.0.0/24", true},
		{"192.168.1.0/16", true},
		{"0.0.0.0/0", true},
		{"::/0", true},
		{"2001:db8::/32", true},
		// Multi-CIDR list with comma, semicolon, newline separators.
		{"10.0.0.0/24,192.168.0.0/16", true},
		{"10.0.0.0/24;192.168.0.0/16", true},
		{"10.0.0.0/24\n192.168.0.0/16", true},
		// REGRESSION GUARD: blank elements between separators are tolerated.
		{"10.0.0.0/24,,192.168.0.0/16", true},
		{"", false},
		{"not-a-cidr", false},
		{"10.0.0.0", false},          // missing prefix
		{"10.0.0.0/33", false},       // IPv4 prefix > 32
		{"256.0.0.0/24", false},      // octet > 255
		{"10.0.0.0/24,bogus", false}, // any element invalid -> whole invalid
	}
	for _, c := range cases {
		if got := IsValidCIDR(c.s); got != c.want {
			t.Errorf("IsValidCIDR(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}

func TestIsValidSingleCIDR(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		{"10.0.0.0/24", true},
		{"0.0.0.0/0", true},
		{"255.255.255.255/32", true},
		{"::1/128", true},
		{"2001:db8::/32", true},
		{"fe80::1/64", true},
		{"", false},
		{"10.0.0.0", false},     // no slash
		{"10.0.0.0/x", false},   // non-numeric prefix
		{"10.0.0.0/33", false},  // IPv4 prefix > 32
		{"10.0.0.0/-1", false},  // negative
		{"256.0.0.0/24", false}, // octet overflow
		{"10.0.0/24", false},    // 3-octet IPv4
		{"::1/129", false},      // IPv6 prefix > 128
		// REGRESSION GUARD: the IPv6 branch is intentionally a coarse
		// "contains colon" check, not full address parsing.
		{"this::contains::colons/64", true},
	}
	for _, c := range cases {
		if got := IsValidSingleCIDR(c.s); got != c.want {
			t.Errorf("IsValidSingleCIDR(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}

func TestIsValidServiceAction(t *testing.T) {
	for _, a := range []string{"start", "stop", "restart"} {
		if !IsValidServiceAction(a) {
			t.Errorf("IsValidServiceAction(%q) should be true", a)
		}
	}
	for _, a := range []string{"reload", "kill", "Start", "", " start"} {
		if IsValidServiceAction(a) {
			t.Errorf("IsValidServiceAction(%q) should be false", a)
		}
	}
}

func TestIsValidTimeRange(t *testing.T) {
	// "all" is in this list because the handlers' error message has always named
	// it: it used to reject the very value it told callers to use.
	for _, a := range []string{"1h", "24h", "7d", "30d", "1y", "all"} {
		if !IsValidTimeRange(a) {
			t.Errorf("IsValidTimeRange(%q) should be true", a)
		}
	}
	for _, a := range []string{"2h", "365d", "", "1H", "24 h", "ALL", "1Y"} {
		if IsValidTimeRange(a) {
			t.Errorf("IsValidTimeRange(%q) should be false", a)
		}
	}
}

func TestIsValidSeverity(t *testing.T) {
	for _, a := range []string{"critical", "high", "medium", "low"} {
		if !IsValidSeverity(a) {
			t.Errorf("IsValidSeverity(%q) should be true", a)
		}
	}
	for _, a := range []string{"Critical", "info", "warning", "", "HIGH"} {
		if IsValidSeverity(a) {
			t.Errorf("IsValidSeverity(%q) should be false", a)
		}
	}
}
