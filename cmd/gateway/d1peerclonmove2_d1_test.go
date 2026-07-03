package main

import (
	"context"
	"testing"
)

// Tests in this file cover peer_clone_move_openvpn.go DB-backed functions
// using Strategy 1 (DB-error path): a sqlmock-backed *sql.DB with no
// expectations registered means the first query/exec fails, exercising the
// error-handling code paths.

func D1PeerClonMove2NewGateway(t *testing.T) *Gateway {
	t.Helper()
	dbm := newSQLMockDBManager(t)
	return &Gateway{
		dbManager: dbm,
		agents:    map[string]*AgentConnection{},
	}
}

func TestD1PeerClonMove2ProcessOneOpenVPNClientLoadError(t *testing.T) {
	g := D1PeerClonMove2NewGateway(t)
	db := g.dbManager.GetDB()

	target := &targetInterfaceInfo{
		ID:            1,
		InterfaceName: "ovpn0",
		AgentID:       "target-agent",
		InterfaceRole: "overlay_clients",
		Protocol:      "openvpn",
	}

	result := g.processOneOpenVPNClient(context.Background(), db, 42, target, "clone")
	if result.Status != "error" {
		t.Fatalf("expected error status when loadOpenVPNClient fails, got %+v", result)
	}
	if result.SourcePeerID != 42 {
		t.Fatalf("expected SourcePeerID 42, got %d", result.SourcePeerID)
	}
}

func TestD1PeerClonMove2CopyOpenVPNClientRoutingRule(t *testing.T) {
	g := D1PeerClonMove2NewGateway(t)
	db := g.dbManager.GetDB()

	// GetOpenVPNClientRoutingRuleRow fails against the errored mock -> the
	// function's err != nil branch is taken, no insert attempted. Void
	// return, just verify no panic.
	g.copyOpenVPNClientRoutingRule(context.Background(), db, 1, 2, 3)
}

func TestD1PeerClonMove2RemoveOpenVPNClientFromSource(t *testing.T) {
	g := D1PeerClonMove2NewGateway(t)
	db := g.dbManager.GetDB()

	src := &openvpnClientSource{
		ID:            1,
		ClientName:    "client-a",
		InterfaceName: "ovpn0",
		AgentID:       "source-agent", // not connected -> SendCommandAndWait errors internally, ignored
	}

	// DeleteClientRoutingRules and DeleteClient both fail against the errored
	// mock; errors are ignored by design. Void return, just verify no panic.
	g.removeOpenVPNClientFromSource(context.Background(), db, 1, src)
}
