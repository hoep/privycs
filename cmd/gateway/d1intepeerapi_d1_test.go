package main

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestD1IntePeerApi_getInterfaceAgentInfo_dbError(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}

	agentID, ifaceName, err := gw.getInterfaceAgentInfo(context.Background(), 1)
	if err == nil {
		t.Fatalf("expected error from GetInterfaceAgentAndName DB failure")
	}
	if agentID != "" || ifaceName != "" {
		t.Fatalf("expected empty agentID/ifaceName on error, got %q/%q", agentID, ifaceName)
	}
}

func TestD1IntePeerApi_insertPeerToDB_dbError(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}

	req := &AddPeerRequest{
		PeerName:  "peer-1",
		PeerType:  "client",
		PublicKey: "pubkey",
	}

	peerID, err := gw.insertPeerToDB(context.Background(), 1, req, nil, "enc-priv", "enc-psk")
	if err == nil {
		t.Fatalf("expected error from InsertPeerReturningIDRow DB failure, got peerID=%d", peerID)
	}
	if peerID != 0 {
		t.Fatalf("expected zero peerID on error, got %d", peerID)
	}
}

func TestD1IntePeerApi_rollbackPeerCreation_noPanic(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}

	// mayBeOnAgent=false: the command provably never reached the agent, so the
	// row is simply deleted. DeletePeer errors against the unmatched mock;
	// rollbackPeerCreation logs and returns without panicking.
	gw.rollbackPeerCreation(context.Background(), 42, 1, "agent-1", "wg0", "pubkey", false)
}

// TestD1IntePeerApi_rollbackPeerCreation_unconfirmedKeepsRow locks in the
// invariant this rollback exists for: when the peer MIGHT be live on the
// interface and the agent cannot confirm its removal, the database row must be
// KEPT and flagged pending_deletion -- never deleted. Deleting it would leave a
// fully authorized peer on the wire with no record anywhere.
func TestD1IntePeerApi_rollbackPeerCreation_unconfirmedKeepsRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	// No agents are connected, so the remove_wireguard_peer command cannot be
	// confirmed by anyone.
	gw := &Gateway{dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}}}

	mock.ExpectQuery("SELECT COALESCE\\(obfuscation_enabled, false\\) FROM wireguard_interfaces").
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"obfuscation_enabled"}).AddRow(false))

	// The ONLY write allowed on this path: mark the row pending_deletion.
	// A DELETE would be an unexpected statement and fail the test.
	mock.ExpectExec("UPDATE wireguard_peers").
		WithArgs(42).
		WillReturnResult(sqlmock.NewResult(0, 1))

	gw.rollbackPeerCreation(context.Background(), 42, 7, "agent-1", "wg0", "pubkey", true)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unconfirmed rollback did not keep and flag the peer row: %v", err)
	}
}
