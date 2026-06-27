package main

import (
	"strings"
	"testing"
)

// ============================================================================
// Coverage tests for wireguard_client_config.go pure helpers:
//   reHomePeerIPsToInterface, determineEndpoint, resolveHostnameToIP
// No DB / network / exec; resolveHostnameToIP is exercised only with IP
// literals and empty input so it never performs a real DNS lookup.
// ============================================================================

// wgccCovStrPtr returns a pointer to s (local helper, unique prefix).
func wgccCovStrPtr(s string) *string { return &s }

func TestWGCCReHomePeerIPsV4Rehomed(t *testing.T) {
	// Interface lives in 10.0.0.0/24; a stranded peer addr in 192.168.5.0/24
	// must be re-homed onto 10.0.0., preserving the host octet.
	out := reHomePeerIPsToInterface([]string{"192.168.5.7/32"}, "10.0.0.1/24", "peerA")
	if len(out) != 1 || out[0] != "10.0.0.7/32" {
		t.Fatalf("expected [10.0.0.7/32], got %v", out)
	}
}

func TestWGCCReHomePeerIPsV4NoOp(t *testing.T) {
	// Already on the interface subnet -> unchanged.
	out := reHomePeerIPsToInterface([]string{"10.0.0.42/32"}, "10.0.0.1/24", "peerB")
	if len(out) != 1 || out[0] != "10.0.0.42/32" {
		t.Fatalf("expected unchanged [10.0.0.42/32], got %v", out)
	}
}

func TestWGCCReHomePeerIPsV6Rehomed(t *testing.T) {
	// Interface v6 prefix fd00:1::; stranded peer on fd99:9:: must be re-homed.
	out := reHomePeerIPsToInterface([]string{"fd99:9::5/128"}, "fd00:1::1/64", "peerC")
	if len(out) != 1 || out[0] != "fd00:1::5/128" {
		t.Fatalf("expected [fd00:1::5/128], got %v", out)
	}
}

func TestWGCCReHomePeerIPsMixedAddress(t *testing.T) {
	// Dual-stack interface address: both v4 and v6 prefixes derived; each peer
	// addr re-homed by family.
	out := reHomePeerIPsToInterface(
		[]string{"192.168.0.9/32", "fd99:9::9/128"},
		"10.20.30.1/24, fd00:1::1/64",
		"peerD",
	)
	if len(out) != 2 || out[0] != "10.20.30.9/32" || out[1] != "fd00:1::9/128" {
		t.Fatalf("unexpected mixed re-home: %v", out)
	}
}

func TestWGCCReHomePeerIPsNoInterfacePrefix(t *testing.T) {
	// Empty interface address -> no prefixes -> peers returned untouched.
	in := []string{"203.0.113.5/32", "fd99:9::1/128"}
	out := reHomePeerIPsToInterface(in, "", "peerE")
	if len(out) != 2 || out[0] != in[0] || out[1] != in[1] {
		t.Fatalf("expected untouched %v, got %v", in, out)
	}
}

func TestWGCCDetermineEndpointAutoNilPreference(t *testing.T) {
	// nil preference defaults to auto: fqdn first.
	got := determineEndpoint(wgccCovStrPtr("vpn.example.com"), wgccCovStrPtr("198.51.100.1"), wgccCovStrPtr("2001:db8::1"), nil)
	if got != "vpn.example.com" {
		t.Fatalf("auto: expected fqdn, got %q", got)
	}
}

func TestWGCCDetermineEndpointAutoFallsToIPv4(t *testing.T) {
	// auto with empty fqdn -> ipv4.
	pref := "auto"
	got := determineEndpoint(wgccCovStrPtr(""), wgccCovStrPtr("198.51.100.1"), wgccCovStrPtr("2001:db8::1"), &pref)
	if got != "198.51.100.1" {
		t.Fatalf("auto-no-fqdn: expected ipv4, got %q", got)
	}
}

func TestWGCCDetermineEndpointFQDNOnly(t *testing.T) {
	pref := "fqdn"
	// fqdn pref with no fqdn returns empty (does NOT fall through to ipv4).
	if got := determineEndpoint(nil, wgccCovStrPtr("198.51.100.1"), nil, &pref); got != "" {
		t.Fatalf("fqdn-only no-fqdn: expected empty, got %q", got)
	}
	if got := determineEndpoint(wgccCovStrPtr("host.example"), nil, nil, &pref); got != "host.example" {
		t.Fatalf("fqdn-only: expected host.example, got %q", got)
	}
}

func TestWGCCDetermineEndpointIPv4Only(t *testing.T) {
	pref := "ipv4"
	got := determineEndpoint(wgccCovStrPtr("vpn.example.com"), wgccCovStrPtr("198.51.100.5"), wgccCovStrPtr("2001:db8::2"), &pref)
	if got != "198.51.100.5" {
		t.Fatalf("ipv4-only: expected ipv4, got %q", got)
	}
}

func TestWGCCDetermineEndpointIPv6Only(t *testing.T) {
	pref := "ipv6"
	got := determineEndpoint(wgccCovStrPtr("vpn.example.com"), wgccCovStrPtr("198.51.100.5"), wgccCovStrPtr("2001:db8::9"), &pref)
	if got != "2001:db8::9" {
		t.Fatalf("ipv6-only: expected ipv6, got %q", got)
	}
}

func TestWGCCDetermineEndpointIPv4FirstChain(t *testing.T) {
	pref := "ipv4->ipv6->fqdn"
	// empty ipv4 -> ipv6 next.
	got := determineEndpoint(wgccCovStrPtr("vpn.example.com"), wgccCovStrPtr(""), wgccCovStrPtr("2001:db8::7"), &pref)
	if got != "2001:db8::7" {
		t.Fatalf("ipv4->ipv6->fqdn: expected ipv6, got %q", got)
	}
}

func TestWGCCDetermineEndpointIPv6FirstChain(t *testing.T) {
	pref := "ipv6->ipv4->fqdn"
	// empty ipv6 and empty ipv4 -> fqdn.
	got := determineEndpoint(wgccCovStrPtr("fallback.example"), wgccCovStrPtr(""), wgccCovStrPtr(""), &pref)
	if got != "fallback.example" {
		t.Fatalf("ipv6->ipv4->fqdn: expected fqdn, got %q", got)
	}
}

func TestWGCCDetermineEndpointUnknownPreference(t *testing.T) {
	// An unrecognized preference matches no case -> empty string.
	pref := "nonsense"
	if got := determineEndpoint(wgccCovStrPtr("a"), wgccCovStrPtr("b"), wgccCovStrPtr("c"), &pref); got != "" {
		t.Fatalf("unknown pref: expected empty, got %q", got)
	}
}

func TestWGCCDetermineEndpointAllEmpty(t *testing.T) {
	pref := "auto"
	if got := determineEndpoint(wgccCovStrPtr(""), wgccCovStrPtr(""), wgccCovStrPtr(""), &pref); got != "" {
		t.Fatalf("all-empty: expected empty, got %q", got)
	}
}

func TestWGCCResolveHostnameToIPEmpty(t *testing.T) {
	if got := resolveHostnameToIP(""); got != "" {
		t.Fatalf("empty host: expected empty, got %q", got)
	}
}

func TestWGCCResolveHostnameToIPv4Literal(t *testing.T) {
	if got := resolveHostnameToIP("203.0.113.10"); got != "203.0.113.10" {
		t.Fatalf("v4 literal: expected 203.0.113.10, got %q", got)
	}
}

func TestWGCCResolveHostnameToIPv4LiteralWithPort(t *testing.T) {
	// Port is stripped; the literal IP remains.
	if got := resolveHostnameToIP("203.0.113.11:51820"); got != "203.0.113.11" {
		t.Fatalf("v4 literal+port: expected 203.0.113.11, got %q", got)
	}
}

func TestWGCCResolveHostnameToIPv6Literal(t *testing.T) {
	// Bracketed v6 with port -> parsed, normalized form.
	got := resolveHostnameToIP("[2001:db8::1]:51820")
	if got == "" || !strings.Contains(got, "2001:db8::1") {
		t.Fatalf("v6 literal+port: expected 2001:db8::1, got %q", got)
	}
}
