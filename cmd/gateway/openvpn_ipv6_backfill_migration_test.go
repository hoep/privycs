package main

// Coverage tests for openvpn_ipv6_backfill_migration.go (Phase F-135).
//
// Covers:
//   derivePerClientIPv6 -- pure IPv4-last-octet to IPv6 mapper
//   fmtCIDRSuffix       -- trivial format helper
//
// The migration itself (ensureOpenVPNClientIPv6Backfill) needs DB
// rows to backfill; the derivation function is the load-bearing
// pure half that determines what IPv6 a given client gets.

import (
	"testing"
)

// ============================================================================
// derivePerClientIPv6 -- pure mapper
// ============================================================================

// CONTRACT PIN: a 10.0.0.42 client on server 2001:db8::1/64 must
// map to 2001:db8::2a (0x2a == 42). This is the exact algorithm
// agent-side CCD generation uses; the backfill is the *catch-up*
// path. If the two ever diverge, fleet-wide drift between the
// .ovpn file and DB starts on the next agent restart.
func TestDerivePerClientIPv6_HappyMapping(t *testing.T) {
	t.Parallel()
	got, ok := derivePerClientIPv6("10.0.0.42", "2001:db8::/64")
	if !ok {
		t.Fatal("expected derivation to succeed")
	}
	if got != "2001:db8::2a" {
		t.Errorf("got %q want 2001:db8::2a", got)
	}
}

// CONTRACT PIN: when the derived address collides with the server's
// own IPv6 (e.g. server is 2001:db8::1 and client IPv4 also ends
// in .1), the function MUST bump the next byte so client and
// server never share an IPv6. Otherwise the OpenVPN tunnel would
// see two interfaces claiming the same v6 host.
func TestDerivePerClientIPv6_CollisionWithServerBumpsByte(t *testing.T) {
	t.Parallel()
	// Server CIDR's network base ends in ::1; client IPv4 last
	// octet is .1, so the naive derivation would produce ::1
	// (collision). The function detects this and bumps the
	// second-last byte.
	got, ok := derivePerClientIPv6("10.0.0.1", "2001:db8::1/128")
	if !ok {
		t.Fatal("expected derivation to succeed")
	}
	// Output must differ from "2001:db8::1" -- the function adjusted
	// the second-to-last byte to avoid collision.
	if got == "2001:db8::1" {
		t.Errorf("collision NOT avoided: got %q", got)
	}
}

// REGRESSION GUARD: every reject branch returns ("", false) -- a
// caller who only checks ok==false but uses the string would
// otherwise paste an empty IPv6 into the DB. Pin all branches.
func TestDerivePerClientIPv6_RejectsAllInvalidInputs(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name         string
		ipv4         string
		serverV6CIDR string
	}{
		{"empty ipv4", "", "2001:db8::/64"},
		{"empty cidr", "10.0.0.42", ""},
		{"both empty", "", ""},
		{"ipv4 wrong dot count", "10.0.0", "2001:db8::/64"},
		{"ipv4 too many parts", "10.0.0.42.7", "2001:db8::/64"},
		{"ipv4 last octet not int", "10.0.0.xx", "2001:db8::/64"},
		{"ipv4 last octet 0", "10.0.0.0", "2001:db8::/64"},
		{"ipv4 last octet 255", "10.0.0.255", "2001:db8::/64"},
		{"ipv4 last octet 256", "10.0.0.256", "2001:db8::/64"},
		{"ipv4 last octet negative", "10.0.0.-1", "2001:db8::/64"},
		{"cidr is IPv4 not IPv6", "10.0.0.42", "10.0.0.0/24"},
		{"cidr is unparseable", "10.0.0.42", "not-a-cidr"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := derivePerClientIPv6(c.ipv4, c.serverV6CIDR)
			if ok {
				t.Errorf("expected reject for %s, got %q (ok=true)", c.name, got)
			}
			if got != "" {
				t.Errorf("reject path MUST return empty string, got %q", got)
			}
		})
	}
}

// CONTRACT PIN: valid IPv6 output must contain a colon (sanity
// check inside the function). Pin the happy form so a future
// refactor doesn't silently return a malformed string.
func TestDerivePerClientIPv6_OutputHasColon(t *testing.T) {
	t.Parallel()
	got, ok := derivePerClientIPv6("192.168.1.100", "fd00::/8")
	if !ok {
		t.Fatal("expected derivation to succeed")
	}
	hasColon := false
	for _, c := range got {
		if c == ':' {
			hasColon = true
			break
		}
	}
	if !hasColon {
		t.Errorf("output must be a valid IPv6 string, got %q", got)
	}
}

// ============================================================================
// fmtCIDRSuffix -- trivial format helper
// ============================================================================

func TestFmtCIDRSuffix_FormatsAddrAndPrefix(t *testing.T) {
	t.Parallel()
	got := fmtCIDRSuffix("2001:db8::1", 64)
	want := "2001:db8::1/64"
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
