package main

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// Coverage tests for cmd/gateway/interface_migration_openvpn.go DB-backed
// functions. Strategy: sqlmock-backed *sql.DB with NO expectations
// registered, so the first query errors and we exercise the
// error-handling path deterministically.

func d1InteMigrOpenNewService(t *testing.T) *MigrationService {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	return &MigrationService{
		gateway: &Gateway{
			dbManager:      &DatabaseManager{connectionPool: pool},
			connectionPool: pool,
		},
	}
}

func TestD1InteMigrOpen_previewOpenVPN_DBError(t *testing.T) {
	ms := d1InteMigrOpenNewService(t)
	db := ms.gateway.dbManager.GetDB()
	ctx := context.Background()

	req := MigrationRequest{
		SourceAgentID: "agent-src",
		TargetAgentID: "agent-tgt",
		InterfaceID:   1,
		Mode:          "clone",
	}

	preview, err := ms.previewOpenVPN(ctx, db, req)
	if err == nil {
		t.Error("expected error when source interface lookup fails")
	}
	if preview != nil {
		t.Error("expected nil preview on error")
	}
}

func TestD1InteMigrOpen_migrateOpenVPN_DBError(t *testing.T) {
	ms := d1InteMigrOpenNewService(t)
	db := ms.gateway.dbManager.GetDB()
	ctx := context.Background()

	job := &MigrationJob{ID: "job-1"}
	req := MigrationRequest{
		SourceAgentID: "agent-src",
		TargetAgentID: "agent-tgt",
		InterfaceID:   1,
		Mode:          "clone",
	}

	err := ms.migrateOpenVPN(ctx, job, db, req)
	if err == nil {
		t.Error("expected error when interface copy INSERT fails")
	}
}

func TestD1InteMigrOpen_reEncryptOpenVPNKeysForTargetAgent_NoKeyManager(t *testing.T) {
	ms := d1InteMigrOpenNewService(t)
	db := ms.gateway.dbManager.GetDB()
	ctx := context.Background()

	// gateway.agentKeyManager is nil, so this must return immediately
	// without touching the DB and without panicking.
	ms.reEncryptOpenVPNKeysForTargetAgent(ctx, db, "agent-src", "agent-tgt", 1)
}

func TestD1InteMigrOpen_deployOpenVPNToAgent_AgentNotConnected(t *testing.T) {
	ms := d1InteMigrOpenNewService(t)
	db := ms.gateway.dbManager.GetDB()
	ctx := context.Background()

	err := ms.deployOpenVPNToAgent(ctx, db, "agent-not-connected", 1)
	if err == nil {
		t.Error("expected error when target agent is not connected")
	}
}

func TestD1InteMigrOpen_deployOpenVPNClientCCDs_DBError(t *testing.T) {
	ms := d1InteMigrOpenNewService(t)
	db := ms.gateway.dbManager.GetDB()
	ctx := context.Background()

	// Best-effort function: no return value. Just verify it does not
	// panic when the client-list query fails.
	ms.deployOpenVPNClientCCDs(ctx, db, "agent-tgt", "ovnShield0", "server", 1)
}
