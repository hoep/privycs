package main

// Coverage tests for wireguard_client_config.go (batch P2).
//
// resolveHostnameToIP and buildNATTraversalInfo's "no NAT traversal
// configured" branch are pure/DB-error-guarded and tested directly.
// handleGetPeerClientConfig is exercised on the "peer not found" branch,
// which is the first thing the handler can hit (GetWGClientConfigDataRow's
// Scan fails against a sqlmock DB with no expectations registered).

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func TestP2WireClieConfResolveHostnameToIP_Empty(t *testing.T) {
	if got := resolveHostnameToIP(""); got != "" {
		t.Errorf("expected empty result for empty host, got %q", got)
	}
}

func TestP2WireClieConfResolveHostnameToIP_IPv4Literal(t *testing.T) {
	if got := resolveHostnameToIP("198.51.100.7"); got != "198.51.100.7" {
		t.Errorf("expected IPv4 literal to be returned as-is, got %q", got)
	}
}

func TestP2WireClieConfResolveHostnameToIP_IPv4LiteralWithPort(t *testing.T) {
	if got := resolveHostnameToIP("198.51.100.7:51820"); got != "198.51.100.7" {
		t.Errorf("expected port to be stripped from IPv4 literal, got %q", got)
	}
}

func TestP2WireClieConfResolveHostnameToIP_IPv6Literal(t *testing.T) {
	if got := resolveHostnameToIP("2001:db8::1"); got != "2001:db8::1" {
		t.Errorf("expected IPv6 literal to be returned as-is, got %q", got)
	}
}

func TestP2WireClieConfResolveHostnameToIP_UnresolvableHostReturnsEmpty(t *testing.T) {
	// A hostname under a reserved, guaranteed-invalid TLD so DNS resolution
	// fails deterministically without depending on network availability
	// behaving one particular way (it may also just time out - either way
	// resolveHostnameToIP must return "" rather than panic or hang past its
	// internal 2s timeout).
	got := resolveHostnameToIP("this-host-does-not-exist.invalid")
	if got != "" {
		t.Errorf("expected empty result for unresolvable host, got %q", got)
	}
}

func TestP2WireClieConfBuildNATTraversalInfo_DBErrorReturnsNil(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}

	// No expectations registered -> GetNATTraversalConfig's query fails,
	// so buildNATTraversalInfo must return nil without attempting to build
	// STUN/TURN credentials.
	info := g.buildNATTraversalInfo(context.Background(), "agent-1", "peer-1", "vpn.example.com")
	if info != nil {
		t.Errorf("expected nil NAT traversal info on DB error, got %+v", info)
	}
}

func TestP2WireClieConfHandleGetPeerClientConfig_PeerNotFound(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/wireguard/peers/999/client-config", nil)
	req = mux.SetURLVars(req, map[string]string{"peer_id": "999"})
	rec := httptest.NewRecorder()

	g.handleGetPeerClientConfig(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404 when peer config lookup fails, got %d", rec.Code)
	}
}
