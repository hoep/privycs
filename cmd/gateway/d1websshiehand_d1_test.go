package main

import (
	"testing"
)

// Tests in this file cover websocket_shield_handler.go DB-backed functions
// using Strategy 1 (DB-error path): a sqlmock-backed *DatabaseManager with no
// expectations registered means the first query fails, exercising the
// error-handling code paths.

func D1WebsShieHandNewGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

func TestD1WebsShieHandGetOrCreateShieldInterface(t *testing.T) {
	g := D1WebsShieHandNewGateway(t)

	// GetShieldInterfaceIDRow fails, then InsertShieldInterfaceRow also fails
	// on the errored mock -> "failed to create interface" error.
	if _, err := g.getOrCreateShieldInterface("agent-1", "peer-a"); err == nil {
		t.Fatal("expected error from getOrCreateShieldInterface with no DB expectations, got nil")
	}
}

func TestD1WebsShieHandGetOrCreateShieldPeer(t *testing.T) {
	g := D1WebsShieHandNewGateway(t)

	// GetPeerIDByPublicKeyRow fails -> falls through to getOrCreateShieldInterface,
	// which also fails -> "failed to get/create interface" error.
	if _, _, err := g.getOrCreateShieldPeer("peer-a", "pubkey123", "agent-1", "wgShield1", "10.100.113.4/32"); err == nil {
		t.Fatal("expected error from getOrCreateShieldPeer with no DB expectations, got nil")
	}
}

func TestD1WebsShieHandGetRoutingPolicyForPeer(t *testing.T) {
	g := D1WebsShieHandNewGateway(t)

	// GetRoutingPolicyForPeer fails (no rows / errored mock) -> empty string, no error return.
	policy := g.getRoutingPolicyForPeer(1)
	if policy != "" {
		t.Fatalf("expected empty routing policy on DB error, got %q", policy)
	}
}

func TestD1WebsShieHandGetRoutingPolicyForPeerNilDB(t *testing.T) {
	g := &Gateway{dbManager: nil}

	policy := g.getRoutingPolicyForPeer(1)
	if policy != "" {
		t.Fatalf("expected empty routing policy when dbManager is nil, got %q", policy)
	}
}

func TestD1WebsShieHandUpsertShieldConnection(t *testing.T) {
	g := D1WebsShieHandNewGateway(t)

	conn := map[string]interface{}{
		"peer_name":       "peer-a",
		"peer_public_key": "pubkey123",
	}

	// getOrCreateShieldPeer will fail deterministically (no DB expectations)
	// before any further processing, producing "failed to get/create peer".
	if err := g.upsertShieldConnection(conn, "agent-1"); err == nil {
		t.Fatal("expected error from upsertShieldConnection with no DB expectations, got nil")
	}
}

func TestD1WebsShieHandUpsertShieldConnectionMissingPublicKey(t *testing.T) {
	g := D1WebsShieHandNewGateway(t)

	conn := map[string]interface{}{
		"peer_name": "peer-a",
	}

	if err := g.upsertShieldConnection(conn, "agent-1"); err == nil {
		t.Fatal("expected error for missing peer_public_key, got nil")
	}
}
