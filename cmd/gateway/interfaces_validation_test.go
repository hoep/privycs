package main

// Coverage tests for interfaces_validation.go (Phase F-94).
//
// Three thin wrappers around entities helpers:
//   getRoleModeDisplayName
//   getRoleModeDescription
//   requiresNATForRoleMode
//
// All three just convert string args to typed Role/Mode and delegate
// to the entities package. The contract being pinned is the
// wrapper -> entity dispatch, not the entity-level outcome (which has
// its own tests in internal/vpn-service/domain/entities).

import (
	"strings"
	"testing"
)

// =========================================================================
// getRoleModeDisplayName
// =========================================================================

func TestGetRoleModeDisplayName_KnownCombinations(t *testing.T) {
	t.Parallel()
	cases := []struct {
		role, mode string
		want       string
	}{
		{"server", "server", "VPN Server"},
		{"server", "client", "VPN Client"},
		{"server", "hybrid", "Cascaded VPN"},
		{"routing", "server", "Site Hub"},
		{"routing", "client", "Site Spoke"},
		{"routing", "hybrid", "Site Mesh"},
		{"overlay", "server", "Chain Entry"},
		{"overlay", "client", "Chain Exit"},
		{"overlay", "hybrid", "Chain Bridge"},
	}
	for _, c := range cases {
		if got := getRoleModeDisplayName(c.role, c.mode); got != c.want {
			t.Errorf("getRoleModeDisplayName(%q, %q) = %q, want %q", c.role, c.mode, got, c.want)
		}
	}
}

// REGRESSION GUARD: unknown role+mode falls back to "<role> (<mode>
// mode)" rather than empty string or panic.
func TestGetRoleModeDisplayName_UnknownFallback(t *testing.T) {
	t.Parallel()
	got := getRoleModeDisplayName("bogus", "weird")
	if !strings.Contains(got, "bogus") || !strings.Contains(got, "weird") {
		t.Errorf("expected fallback to include both inputs, got %q", got)
	}
}

// =========================================================================
// getRoleModeDescription
// =========================================================================

func TestGetRoleModeDescription_KnownCombinationsNonEmpty(t *testing.T) {
	t.Parallel()
	// We don't pin exact strings (they're operator-facing copy and
	// likely to be edited), just that each combination returns a
	// substantive (non-empty, distinct-looking) description.
	combos := []struct{ role, mode string }{
		{"server", "server"},
		{"server", "client"},
		{"server", "hybrid"},
		{"routing", "server"},
		{"routing", "client"},
		{"routing", "hybrid"},
		{"overlay", "server"},
		{"overlay", "client"},
		{"overlay", "hybrid"},
	}
	seen := make(map[string]struct{}, len(combos))
	for _, c := range combos {
		got := getRoleModeDescription(c.role, c.mode)
		if got == "" {
			t.Errorf("getRoleModeDescription(%q, %q) returned empty", c.role, c.mode)
		}
		if len(got) < 20 {
			t.Errorf("getRoleModeDescription(%q, %q) suspiciously short: %q", c.role, c.mode, got)
		}
		// Distinctness pinned -- two role+mode combos must not share
		// the same description text.
		if _, dup := seen[got]; dup {
			t.Errorf("description %q is duplicated across role+mode combos", got)
		}
		seen[got] = struct{}{}
	}
}

func TestGetRoleModeDescription_UnknownFallback(t *testing.T) {
	t.Parallel()
	got := getRoleModeDescription("bogus", "weird")
	if !strings.Contains(got, "bogus") || !strings.Contains(got, "weird") {
		t.Errorf("expected fallback to include both inputs, got %q", got)
	}
}

// =========================================================================
// requiresNATForRoleMode
// =========================================================================

// REGRESSION GUARD: server role ALWAYS requires NAT (regardless of mode).
// Pinned because changing this would silently break NAT-out for VPN
// servers.
func TestRequiresNATForRoleMode_ServerAlwaysTrue(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"server", "client", "hybrid"} {
		if !requiresNATForRoleMode("server", mode) {
			t.Errorf("server+%s should require NAT", mode)
		}
	}
}

// REGRESSION GUARD: routing role NEVER requires NAT -- preserves
// source IPs for hub-spoke / mesh topologies.
func TestRequiresNATForRoleMode_RoutingAlwaysFalse(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"server", "client", "hybrid"} {
		if requiresNATForRoleMode("routing", mode) {
			t.Errorf("routing+%s should NOT require NAT", mode)
		}
	}
}

// Smoke: unknown inputs don't panic.
func TestRequiresNATForRoleMode_UnknownDoesNotPanic(t *testing.T) {
	t.Parallel()
	_ = requiresNATForRoleMode("bogus", "weird")
}
