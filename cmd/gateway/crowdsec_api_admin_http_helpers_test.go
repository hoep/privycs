package main

// Coverage tests for crowdsec_api_admin_http_helpers.go (Phase F-96).
//
// Targets parseIPForStorage (28.6% -> 100%). storeDecision is
// deferred -- the INSERT statement has 25 args and uses RETURNING,
// so a clean sqlmock test would have to duplicate the entire SQL
// string + arg list verbatim. Defer until the repo-level test
// patterns (which already cover CreateDecision end-to-end) are
// available as a shared fixture.
//
// REGRESSION GUARDS:
//   - parseIPForStorage returns the IPv4 part of a CIDR like
//     "10.0.0.0/24" (the network address, NOT the prefix). The
//     downstream DB layer wants an IP not a CIDR string.
//   - parseIPForStorage returns nil when neither isIP nor isCIDR
//     is true (the only "this input wasn't validated" guard).
//   - parseIPForStorage with a malformed CIDR (missing "/") returns
//     nil rather than partial parse.

import (
	"net"
	"testing"
)

// =========================================================================
// parseIPForStorage
// =========================================================================

func TestParseIPForStorage_IPv4Address(t *testing.T) {
	t.Parallel()
	got := parseIPForStorage("192.0.2.10", true, false)
	if got == nil || !got.Equal(net.ParseIP("192.0.2.10")) {
		t.Errorf("expected 192.0.2.10 parsed, got %v", got)
	}
}

func TestParseIPForStorage_IPv6Address(t *testing.T) {
	t.Parallel()
	got := parseIPForStorage("2001:db8::1", true, false)
	if got == nil || !got.Equal(net.ParseIP("2001:db8::1")) {
		t.Errorf("expected 2001:db8::1 parsed, got %v", got)
	}
}

// REGRESSION GUARD: CIDR -> parse the IP-side of the slash. The DB
// layer wants an IP, not the CIDR string.
func TestParseIPForStorage_CIDRReturnsNetworkIP(t *testing.T) {
	t.Parallel()
	got := parseIPForStorage("10.0.0.0/24", false, true)
	if got == nil || !got.Equal(net.ParseIP("10.0.0.0")) {
		t.Errorf("expected network IP 10.0.0.0, got %v", got)
	}
}

// REGRESSION GUARD: malformed CIDR (no slash) -> nil, NOT partial parse.
func TestParseIPForStorage_MalformedCIDRReturnsNil(t *testing.T) {
	t.Parallel()
	got := parseIPForStorage("10.0.0.0", false, true)
	if got != nil {
		t.Errorf("malformed CIDR should return nil, got %v", got)
	}
}

// REGRESSION GUARD: both flags false -> nil (the validator decided
// this isn't an acceptable input).
func TestParseIPForStorage_BothFalseReturnsNil(t *testing.T) {
	t.Parallel()
	if got := parseIPForStorage("anything", false, false); got != nil {
		t.Errorf("expected nil when neither flag set, got %v", got)
	}
}
