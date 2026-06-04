package services

// Tests for crowdsec_decision_service.go. ParseIPForStorage tests are ported
// from cmd/gateway (Phase F-96); NormalizeDecisionType and GenerateDecisionID
// were previously untested and gain coverage here.

import (
	"net"
	"strings"
	"testing"
)

// =========================================================================
// ParseIPForStorage
// =========================================================================

func TestParseIPForStorage_IPv4Address(t *testing.T) {
	t.Parallel()
	got := ParseIPForStorage("192.0.2.10", true, false)
	if got == nil || !got.Equal(net.ParseIP("192.0.2.10")) {
		t.Errorf("expected 192.0.2.10 parsed, got %v", got)
	}
}

func TestParseIPForStorage_IPv6Address(t *testing.T) {
	t.Parallel()
	got := ParseIPForStorage("2001:db8::1", true, false)
	if got == nil || !got.Equal(net.ParseIP("2001:db8::1")) {
		t.Errorf("expected 2001:db8::1 parsed, got %v", got)
	}
}

// REGRESSION GUARD: CIDR -> parse the IP-side of the slash. The DB
// layer wants an IP, not the CIDR string.
func TestParseIPForStorage_CIDRReturnsNetworkIP(t *testing.T) {
	t.Parallel()
	got := ParseIPForStorage("10.0.0.0/24", false, true)
	if got == nil || !got.Equal(net.ParseIP("10.0.0.0")) {
		t.Errorf("expected network IP 10.0.0.0, got %v", got)
	}
}

// REGRESSION GUARD: malformed CIDR (no slash) -> nil, NOT partial parse.
func TestParseIPForStorage_MalformedCIDRReturnsNil(t *testing.T) {
	t.Parallel()
	got := ParseIPForStorage("10.0.0.0", false, true)
	if got != nil {
		t.Errorf("malformed CIDR should return nil, got %v", got)
	}
}

// REGRESSION GUARD: both flags false -> nil (the validator decided
// this isn't an acceptable input).
func TestParseIPForStorage_BothFalseReturnsNil(t *testing.T) {
	t.Parallel()
	if got := ParseIPForStorage("anything", false, false); got != nil {
		t.Errorf("expected nil when neither flag set, got %v", got)
	}
}

// =========================================================================
// NormalizeDecisionType
// =========================================================================

func TestNormalizeDecisionType(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   string
		want string
	}{
		{"ban", "ban"},
		{"captcha", "captcha"},
		{"throttle", "throttle"},
		{"", "ban"},      // unknown -> default ban
		{"BAN", "ban"},   // case-sensitive: not in whitelist -> default
		{"block", "ban"}, // arbitrary unknown -> default
	}
	for _, c := range cases {
		if got := NormalizeDecisionType(c.in); got != c.want {
			t.Errorf("NormalizeDecisionType(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// =========================================================================
// GenerateDecisionID
// =========================================================================

func TestGenerateDecisionID(t *testing.T) {
	t.Parallel()
	// IPv4: prefix + IP + type + a numeric (unix-time) suffix.
	id := GenerateDecisionID(net.ParseIP("192.0.2.10"), "ban")
	if !strings.HasPrefix(id, "manual_192.0.2.10_ban_") {
		t.Errorf("unexpected IPv4 decision id: %q", id)
	}
	// IPv6: colons are replaced with underscores so the id stays token-safe.
	id6 := GenerateDecisionID(net.ParseIP("2001:db8::1"), "throttle")
	if strings.Contains(id6, ":") {
		t.Errorf("IPv6 decision id must not contain ':', got %q", id6)
	}
	if !strings.HasPrefix(id6, "manual_2001_db8__1_throttle_") {
		t.Errorf("unexpected IPv6 decision id: %q", id6)
	}
}
