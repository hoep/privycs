package main

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/vpn-service/application/usecases"
)

// D1VpnPeerBulk tests cover the DB-backed functions in
// vpn_peers_bulk_api.go via Strategy 1 (DB-error path): a fresh sqlmock
// DB with no expectations registered means every query fails, so we
// assert the documented error-handling / best-effort behaviour.

func d1VpnPeerBulkNewDB(t *testing.T) *sql.DB {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestD1VpnPeerBulkMarkPeersForBulkDeletion(t *testing.T) {
	g := &Gateway{}
	db := d1VpnPeerBulkNewDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	id := 123
	peers := []usecases.PeerOperationItem{{ID: &id}}
	result, err := g.markPeersForBulkDeletion(ctx, db, peers)
	if err != nil {
		t.Errorf("markPeersForBulkDeletion should not error on individual peer lookup failures, got %v", err)
	}
	if len(result) != 0 {
		t.Errorf("expected no peers marked when the lookup query fails, got %v", result)
	}
}

func TestD1VpnPeerBulkMarkPeersForBulkDeletionInvalidDBType(t *testing.T) {
	g := &Gateway{}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := g.markPeersForBulkDeletion(ctx, "not-a-db", nil)
	if err == nil {
		t.Error("expected error for invalid database type")
	}
}

func TestD1VpnPeerBulkExecuteBulkPeerDeletion(t *testing.T) {
	g := &Gateway{}
	db := d1VpnPeerBulkNewDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	success, failure, err := g.executeBulkPeerDeletion(ctx, db, 1, nil)
	if err == nil {
		t.Error("expected error when interface info lookup fails (mock DB)")
	}
	if success != 0 || failure != 0 {
		t.Errorf("expected 0/0 counts on early error, got success=%d failure=%d", success, failure)
	}
}

func TestD1VpnPeerBulkExecuteBulkPeerDeletionInvalidDBType(t *testing.T) {
	g := &Gateway{}
	_, _, err := g.executeBulkPeerDeletion(context.Background(), "not-a-db", 1, nil)
	if err == nil {
		t.Error("expected error for invalid database type")
	}
}

func TestD1VpnPeerBulkDeleteOverlayPeerViaAgent(t *testing.T) {
	g := &Gateway{}
	db := d1VpnPeerBulkNewDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	info := PeerDeleteInfo{PeerID: 1, PeerName: "peer-1", PeerType: "vpn_exit"}
	// agentID is not connected (g.agents is nil) -> SendCommandAndWait fails
	// immediately, so this exercises the rollback (UnmarkPeerPendingDeletion)
	// path and returns false without panicking.
	ok := g.deleteOverlayPeerViaAgent(ctx, db, "agent-1", nil, info)
	if ok {
		t.Error("expected false when agent is not connected")
	}
}

func TestD1VpnPeerBulkDeleteRegularPeerViaAgent(t *testing.T) {
	g := &Gateway{}
	db := d1VpnPeerBulkNewDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	info := PeerDeleteInfo{PeerID: 1, PeerName: "peer-1", PeerType: "client", InterfaceName: "wg0"}
	ok := g.deleteRegularPeerViaAgent(ctx, db, "agent-1", nil, info)
	if ok {
		t.Error("expected false when agent is not connected")
	}
}
