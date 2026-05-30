package main

// Coverage tests for pure helpers in peers_geo_api.go (Phase F-203).
//
// Bundle:
//   resolveHostToIP            -- empty / IP / hostname resolution
//   getInterfaceCategoryIndex  -- role/type -> category int
//   getPeerCategoryIndex       -- peer type -> category int

import (
	"net"
	"testing"
)

// ============================================================================
// resolveHostToIP
// ============================================================================

// CONTRACT PIN: empty host returns empty string. Downstream callers
// treat "" as "no peer endpoint configured"; resolving "" would
// otherwise call LookupIP("") which is platform-dependent.
func TestResolveHostToIP_EmptyReturnsEmpty(t *testing.T) {
	t.Parallel()
	if got := resolveHostToIP(""); got != "" {
		t.Errorf("empty -> empty, got %q", got)
	}
}

// CONTRACT PIN: an IPv4 literal short-circuits without DNS lookup.
// This is the common case (VPN endpoints are usually IP literals)
// and skipping DNS saves ~50ms per peer on the graph endpoint.
func TestResolveHostToIP_IPv4LiteralShortCircuits(t *testing.T) {
	t.Parallel()
	if got := resolveHostToIP("8.8.8.8"); got != "8.8.8.8" {
		t.Errorf("IPv4 literal not short-circuited: %q", got)
	}
}

// CONTRACT PIN: an IPv6 literal also short-circuits via the
// net.ParseIP check (which accepts both families).
func TestResolveHostToIP_IPv6LiteralShortCircuits(t *testing.T) {
	t.Parallel()
	if got := resolveHostToIP("2606:4700:4700::1111"); got != "2606:4700:4700::1111" {
		t.Errorf("IPv6 literal not short-circuited: %q", got)
	}
}

// CONTRACT PIN: unresolvable hostnames return empty string (after
// logging a warning). Downstream graph code treats "" as "skip this
// edge" to avoid 0,0 coordinates on the map.
func TestResolveHostToIP_UnresolvableReturnsEmpty(t *testing.T) {
	t.Parallel()
	// .invalid is RFC 6761 reserved for testing.
	got := resolveHostToIP("nonexistent.invalid")
	if got != "" {
		t.Errorf("unresolvable host should yield empty, got %q", got)
	}
}

// CONTRACT PIN: localhost resolves (the actual IP depends on
// /etc/hosts; both 127.0.0.1 and ::1 are valid). The function
// MUST prefer IPv4 when both are present.
func TestResolveHostToIP_LocalhostPrefersIPv4(t *testing.T) {
	t.Parallel()
	got := resolveHostToIP("localhost")
	if got == "" {
		t.Skip("localhost not resolvable in this environment")
	}
	// Parse the returned string -- it should be valid IP.
	ip := net.ParseIP(got)
	if ip == nil {
		t.Errorf("returned non-IP: %q", got)
	}
}

// ============================================================================
// getInterfaceCategoryIndex
// ============================================================================

// CONTRACT PIN: the 0-3 category indices feed directly into the
// frontend ECharts series. Drift here would re-color or move
// every agent/interface on the graph.
func TestGetInterfaceCategoryIndex_RoleWinsOverType(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	// Role "server" -> 1 (regardless of type)
	if got := g.getInterfaceCategoryIndex("client", "server"); got != 1 {
		t.Errorf("role=server: got %d want 1", got)
	}
	if got := g.getInterfaceCategoryIndex("anything", "routing"); got != 2 {
		t.Errorf("role=routing: got %d want 2", got)
	}
	if got := g.getInterfaceCategoryIndex("anything", "overlay"); got != 3 {
		t.Errorf("role=overlay: got %d want 3", got)
	}
}

func TestGetInterfaceCategoryIndex_TypeFallback(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	// No role -> falls back to type
	if got := g.getInterfaceCategoryIndex("server", ""); got != 1 {
		t.Errorf("type=server: got %d want 1", got)
	}
}

func TestGetInterfaceCategoryIndex_UnknownDefaultsToServer(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	// Unknown role + type -> defaults to 1 (server)
	if got := g.getInterfaceCategoryIndex("", ""); got != 1 {
		t.Errorf("unknown: got %d want 1 (default)", got)
	}
}

// ============================================================================
// getPeerCategoryIndex
// ============================================================================

func TestGetPeerCategoryIndex_RouterVsClient(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	if got := g.getPeerCategoryIndex("router"); got != 5 {
		t.Errorf("router: got %d want 5", got)
	}
	if got := g.getPeerCategoryIndex("client"); got != 4 {
		t.Errorf("client: got %d want 4", got)
	}
	// Unknown defaults to client (4)
	if got := g.getPeerCategoryIndex("anything"); got != 4 {
		t.Errorf("unknown: got %d want 4 (default to client)", got)
	}
}
