package main

import (
	"context"
	"testing"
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

	// DeletePeer errors against the unmatched mock; rollbackPeerCreation logs
	// and returns without panicking.
	gw.rollbackPeerCreation(context.Background(), 42)
}
