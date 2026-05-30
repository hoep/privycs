package main

// Coverage tests for cross_protocol_routing_types.go (Phase F-93).
//
// Four 0% functions: ValidProtocolPreferences, ValidRoutingPolicies,
// IsValidClientProtocol, IsValidExitProtocol. All pure -- no DB, no
// syscalls.
//
// REGRESSION GUARDS:
//
//   - ValidProtocolPreferences returns the exact ordered set
//     [PreferWireGuard, PreferOpenVPN, PreferAny]. Order matters
//     because UI dropdowns iterate the slice directly.
//   - ValidRoutingPolicies returns the exact ordered set
//     [Manual, Geo, LowestLatency, RoundRobin]. UI dropdown order.
//   - IsValid* checks are CASE-SENSITIVE and EXACT-MATCH (no
//     trimming, no aliases). "WireGuard" / "Wireguard" / "  wireguard"
//     all fail -- the DB-stored values are lowercase canonical only.
//   - Empty strings are never valid.

import (
	"reflect"
	"testing"
)

// =========================================================================
// ValidProtocolPreferences
// =========================================================================

func TestValidProtocolPreferences(t *testing.T) {
	t.Parallel()
	got := ValidProtocolPreferences()
	want := []ProtocolPreference{PreferWireGuard, PreferOpenVPN, PreferAny}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ValidProtocolPreferences: got %v, want %v", got, want)
	}
	if len(got) != 3 {
		t.Errorf("expected exactly 3 protocol preferences, got %d", len(got))
	}
}

// =========================================================================
// ValidRoutingPolicies
// =========================================================================

func TestValidRoutingPolicies(t *testing.T) {
	t.Parallel()
	got := ValidRoutingPolicies()
	want := []UnifiedRoutingPolicy{
		UnifiedPolicyManual,
		UnifiedPolicyGeo,
		UnifiedPolicyLowestLatency,
		UnifiedPolicyRoundRobin,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ValidRoutingPolicies: got %v, want %v", got, want)
	}
	if len(got) != 4 {
		t.Errorf("expected exactly 4 routing policies, got %d", len(got))
	}
}

// =========================================================================
// IsValidClientProtocol
// =========================================================================

func TestIsValidClientProtocol_Valid(t *testing.T) {
	t.Parallel()
	for _, p := range []string{"wireguard", "openvpn"} {
		if !IsValidClientProtocol(p) {
			t.Errorf("expected %q to be valid", p)
		}
	}
}

// REGRESSION GUARD: case-sensitive, exact-match. The DB stores lowercase
// canonical values; the validator does not normalize.
func TestIsValidClientProtocol_Invalid(t *testing.T) {
	t.Parallel()
	for _, p := range []string{
		"",
		"WireGuard", "Wireguard", "WIREGUARD",
		"OpenVPN", "OPENVPN",
		"ipsec", // valid VPN protocol elsewhere but not a client_protocol here
		" wireguard", "wireguard ",
	} {
		if IsValidClientProtocol(p) {
			t.Errorf("expected %q to be invalid", p)
		}
	}
}

// =========================================================================
// IsValidExitProtocol
// =========================================================================

func TestIsValidExitProtocol_Valid(t *testing.T) {
	t.Parallel()
	for _, p := range []string{"wireguard", "openvpn"} {
		if !IsValidExitProtocol(p) {
			t.Errorf("expected %q to be valid", p)
		}
	}
}

func TestIsValidExitProtocol_Invalid(t *testing.T) {
	t.Parallel()
	for _, p := range []string{
		"",
		"WireGuard", "WIREGUARD",
		"OpenVPN",
		"ipsec",
		"default", // accepted in some routing contexts but NOT a valid exit_protocol value
	} {
		if IsValidExitProtocol(p) {
			t.Errorf("expected %q to be invalid", p)
		}
	}
}
