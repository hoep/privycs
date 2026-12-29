package main

import (
	"context"
	"testing"
)

// Coverage tests for cmd/gateway/twin_autosync.go DB-backed functions.
// Strategy: sqlmock-backed *sql.DB with NO expectations registered, so the
// first query errors and we exercise the error-handling path deterministically.

func TestD1TwinAuto_listTwinEntities_AllProtocols(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	db := g.dbManager.GetDB()
	ctx := context.Background()

	for _, protocol := range []string{"wireguard", "openvpn", "ipsec"} {
		out, err := g.listTwinEntities(ctx, db, protocol, 1)
		if out != nil {
			t.Errorf("protocol %s: expected nil result on DB error, got %v", protocol, out)
		}
		// The error must surface: a swallowed enumeration error reads as
		// "the interface has no entities", which makes the backstop delete
		// every clone-side entity as clone-only.
		if err == nil {
			t.Errorf("protocol %s: expected the DB error to be returned, not swallowed", protocol)
		}
	}
}

func TestD1TwinAuto_syncIPSecConnectionFields_DBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	db := g.dbManager.GetDB()
	ctx := context.Background()

	changed, err := g.syncIPSecConnectionFields(ctx, db, 1, 2)
	if changed {
		t.Error("expected false when DB errors")
	}
	if err == nil {
		t.Error("expected the DB error to be returned, not swallowed")
	}
}

func TestD1TwinAuto_syncIPSecInterfaceFields_DBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	db := g.dbManager.GetDB()
	ctx := context.Background()

	// syncIPSecInterfaceFields now returns (bool, error): a failing interface
	// sync must reach reconcileTwinAddUpdate's syncFailed counter instead of
	// being logged and swallowed (which left last_sync_status='ok' while the
	// clone kept diverging).
	changed, err := g.syncIPSecInterfaceFields(ctx, db, 1, 2, false)
	if changed {
		t.Error("expected false when DB errors")
	}
	if err == nil {
		t.Error("expected the DB error to be returned, not swallowed")
	}
}

func TestD1TwinAuto_syncOpenVPNClientFields_DBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	db := g.dbManager.GetDB()
	ctx := context.Background()

	changed, err := g.syncOpenVPNClientFields(ctx, db, 1, 2)
	if changed {
		t.Error("expected false when DB errors")
	}
	if err == nil {
		t.Error("expected the DB error to be returned, not swallowed")
	}
}

func TestD1TwinAuto_propagateOpenVPNClientCertToTwins_DBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	ctx := context.Background()

	// Best-effort function: no return value. Just verify it does not panic
	// when the DB errors on the first query.
	g.propagateOpenVPNClientCertToTwins(ctx, 1, false)
}

func TestD1TwinAuto_propagateOpenVPNRevokeToTwins_DBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	ctx := context.Background()

	g.propagateOpenVPNRevokeToTwins(ctx, 1)
}

func TestD1TwinAuto_propagateOpenVPNCRLToTwins_DBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	ctx := context.Background()

	g.propagateOpenVPNCRLToTwins(ctx, 1)
}

func TestD1TwinAuto_propagateIPSecCertRevocationToTwins_DBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	ctx := context.Background()

	g.propagateIPSecCertRevocationToTwins(ctx, 1, "test-reason")
}

func TestD1TwinAuto_propagateIPSecCertRegenToTwins_DBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	ctx := context.Background()

	g.propagateIPSecCertRegenToTwins(ctx, 1, 2)
}
