package main

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// Coverage tests for cmd/gateway/websocket_peer_health_handler.go DB-backed
// functions. Strategy: sqlmock-backed *sql.DB with NO expectations
// registered, so the first query errors and we exercise the
// error-handling path deterministically.

func TestD1WebsPeerHeal_queryCurrentHealthStatus_AllExitTypes(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()

	for _, exitType := range []string{"wireguard", "openvpn", "ipsec", "unknown"} {
		status := queryCurrentHealthStatus(ctx, db, exitType, "peer1", "agent1", 5)
		if status != "unknown" {
			t.Errorf("exitType %s: expected %q, got %q", exitType, "unknown", status)
		}
	}
}

func TestD1WebsPeerHeal_updateWireGuardPeerHealth_DBError(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()

	err = updateWireGuardPeerHealth(ctx, db, "agent1", "peer1", 5, "healthy", true, 12.5)
	if err == nil {
		t.Error("expected error on DB failure")
	}
}

func TestD1WebsPeerHeal_updateOpenVPNExitHealth_DBError(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()

	err = updateOpenVPNExitHealth(ctx, db, "exit1", "healthy", 12.5)
	if err == nil {
		t.Error("expected error on DB failure")
	}
}

func TestD1WebsPeerHeal_updateIPSecExitHealth_DBError(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()

	err = updateIPSecExitHealth(ctx, db, "exit1", "healthy", 12.5)
	if err == nil {
		t.Error("expected error on DB failure")
	}
}
