package main

import (
	"context"
	"testing"
)

// Coverage tests for cmd/gateway/peer_clone_move_ipsec.go DB-backed
// functions. Strategy: sqlmock-backed *sql.DB with NO expectations
// registered, so the first query errors and we exercise the
// error-handling path deterministically.

func TestD1PeerClonMove_processOneIPSecConnection_DBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	db := g.dbManager.GetDB()
	ctx := context.Background()

	target := &targetInterfaceInfo{
		ID:            2,
		InterfaceName: "ipsecShield1",
		AgentID:       "agent-tgt",
	}

	result := g.processOneIPSecConnection(ctx, db, 1, target, "clone")
	if result.Status != "error" {
		t.Errorf("expected error status when connection load fails, got %q", result.Status)
	}
}

func TestD1PeerClonMove_copyIPSecRoutingRule_DBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	db := g.dbManager.GetDB()
	ctx := context.Background()

	// No return value: verify it does not panic when the routing-rule
	// lookup query fails.
	g.copyIPSecRoutingRule(ctx, db, 1, 2, 3)
}

func TestD1PeerClonMove_removeIPSecConnectionFromSource_DBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	db := g.dbManager.GetDB()
	ctx := context.Background()

	src := &ipsecConnectionSource{
		ID:             1,
		ConnectionName: "conn1",
		InterfaceID:    1,
		InterfaceName:  "ipsecShield0",
		AgentID:        "agent-not-connected",
	}

	// No return value: agent is not connected so SendCommandAndWait errors
	// (ignored by the caller), and the subsequent DB deletes also error
	// (ignored). Verify no panic.
	g.removeIPSecConnectionFromSource(ctx, db, 1, src)
}

func TestD1PeerClonMove_reEncryptIPSecConnectionSecretsForAgent_NoKeyManager(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	db := g.dbManager.GetDB()
	ctx := context.Background()

	// gateway.agentKeyManager is nil, so this must return immediately
	// without touching the DB and without panicking.
	g.reEncryptIPSecConnectionSecretsForAgent(ctx, db, 1, "agent-src", "agent-tgt")
}
