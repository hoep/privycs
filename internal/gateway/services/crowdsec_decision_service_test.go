package services

// Tests for crowdsec_decision_service.go.

import (
	"net"
	"strings"
	"testing"
)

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
