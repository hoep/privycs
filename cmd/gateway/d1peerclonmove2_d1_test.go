package main

import (
	"context"
	"strings"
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
	// function's err != nil branch is taken and the failure is RETURNED, so the
	// caller can record that the clone has no routing rule.
	if err := g.copyOpenVPNClientRoutingRule(context.Background(), db, 1, 2, 3); err == nil {
		t.Fatal("copyOpenVPNClientRoutingRule must return the DB failure, not swallow it: " +
			"a clone with no routing rule leaves the client on the target agent's default route")
	}
}

// TestD1PeerClonMove2CopyBypassNetworksReportsFailure pins the gateway side of
// the "bypass networks are missing on the twin" defect: the copy used to log its
// failure and return void, so the clone was reported as a clean success while
// none of the operator's bypass/excluded networks had been written.
func TestD1PeerClonMove2CopyBypassNetworksReportsFailure(t *testing.T) {
	g := D1PeerClonMove2NewGateway(t)
	db := g.dbManager.GetDB()

	// The errored mock fails the copy. The failure must reach the caller.
	if err := g.copyOpenVPNClientBypassNetworksToClone(context.Background(), db, 1, 2); err == nil {
		t.Fatal("copyOpenVPNClientBypassNetworksToClone must return the failure: a clone that " +
			"silently lands with none of the source's bypass networks, reported as success, " +
			"IS the twin defect this fix exists to prevent")
	}
}

// TestD1PeerClonMove2RemoveOpenVPNClientFromSource pins the move contract: when
// the source agent cannot confirm the client is off the source interface, the
// removal FAILS and the database rows are KEPT. Deleting the row while the
// client still connects to the source is the access-expiry lie all over again --
// the database says gone, the live session keeps running.
func TestD1PeerClonMove2RemoveOpenVPNClientFromSource(t *testing.T) {
	g := D1PeerClonMove2NewGateway(t)
	db := g.dbManager.GetDB()

	src := &openvpnClientSource{
		ID:            1,
		ClientName:    "client-a",
		InterfaceName: "ovpn0",
		AgentID:       "source-agent", // not connected -> SendCommandAndWait fails
	}

	// The source agent is not connected, so the revoke can never be confirmed.
	err := g.removeOpenVPNClientFromSource(context.Background(), db, 1, src)
	if err == nil {
		t.Fatal("removeOpenVPNClientFromSource must FAIL when the source agent never confirmed " +
			"the revoke: the client is still able to connect on the source")
	}
	// The error must point at the source agent, so the operator knows where the
	// client is still live.
	if !strings.Contains(err.Error(), "source-agent") {
		t.Fatalf("the error must name the source agent the client is still live on, got: %v", err)
	}
}

// TestD1PeerClonMove2MoveWithFailedSourceRemovalIsReportedAsError is the
// end-to-end pin: a move that could not be completed must NOT land in the
// summary's success bucket (peer_clone_move_api.go counts Status == "ok").
func TestD1PeerClonMove2MoveWithFailedSourceRemovalIsReportedAsError(t *testing.T) {
	g := D1PeerClonMove2NewGateway(t)
	db := g.dbManager.GetDB()

	target := &targetInterfaceInfo{
		ID:            1,
		InterfaceName: "ovpn1",
		AgentID:       "target-agent",
		InterfaceRole: "overlay_clients",
		Protocol:      "openvpn",
	}

	// The errored mock fails the very first load, so the move cannot complete.
	// Whatever fails, the one thing that must never happen is Status "ok".
	result := g.processOneOpenVPNClient(context.Background(), db, 7, target, "move")
	if result.Status == "ok" {
		t.Fatalf("a move that did not complete must never report ok: %+v", result)
	}
	if result.Error == "" {
		t.Fatal("a failed move must carry a caller-visible error naming what did not happen")
	}
}
