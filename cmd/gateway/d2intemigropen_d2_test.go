package main

import (
	"context"
	"testing"
)

// Tests in this file cover interface_migration_openvpn.go DB-backed functions
// using Strategy 1 (DB-error path): a sqlmock-backed *DatabaseManager/
// *ConnectionPoolManager with no expectations registered means the first
// query/exec fails, exercising the error-handling code paths.

func D2InteMigrOpenNewGateway(t *testing.T) *Gateway {
	t.Helper()
	dbm := newSQLMockDBManager(t)
	return &Gateway{
		dbManager:      dbm,
		connectionPool: dbm.connectionPool,
		agents:         map[string]*AgentConnection{},
	}
}

func TestD2InteMigrOpenPreviewOpenVPNFailsOnDBError(t *testing.T) {
	gw := D2InteMigrOpenNewGateway(t)
	ms := NewMigrationService(gw)
	db := gw.dbManager.GetDB()

	req := MigrationRequest{
		SourceAgentID: "source-agent",
		TargetAgentID: "target-agent",
		Protocol:      "openvpn",
		Mode:          "clone",
		InterfaceID:   1,
	}

	preview, err := ms.previewOpenVPN(context.Background(), db, req)
	if err == nil {
		t.Fatal("expected error from previewOpenVPN with no DB expectations, got nil")
	}
	if preview != nil {
		t.Fatalf("expected nil preview on error, got %+v", preview)
	}
}

func TestD2InteMigrOpenMigrateOpenVPNFailsOnDBError(t *testing.T) {
	gw := D2InteMigrOpenNewGateway(t)
	ms := NewMigrationService(gw)
	db := gw.dbManager.GetDB()

	job := &MigrationJob{ID: "job-1", Protocol: "openvpn", Mode: "clone"}
	req := MigrationRequest{
		SourceAgentID: "source-agent",
		TargetAgentID: "target-agent",
		Protocol:      "openvpn",
		Mode:          "clone",
		InterfaceID:   1,
	}

	// The interface-copy INSERT has no expectations registered and fails,
	// so migrateOpenVPN returns an error before touching the agent path.
	if err := ms.migrateOpenVPN(context.Background(), job, db, req); err == nil {
		t.Fatal("expected error from migrateOpenVPN with no DB expectations, got nil")
	}
}

func TestD2InteMigrOpenReEncryptOpenVPNKeysForTargetAgentNoPanic(t *testing.T) {
	gw := D2InteMigrOpenNewGateway(t)
	ms := NewMigrationService(gw)
	db := gw.dbManager.GetDB()

	// agentKeyManager is nil on the fresh Gateway, so the function returns
	// right after the source/target guard clause without touching the DB.
	ms.reEncryptOpenVPNKeysForTargetAgent(context.Background(), db, "source-agent", "target-agent", 42)
}

func TestD2InteMigrOpenReEncryptOpenVPNKeysForTargetAgentSameAgentNoop(t *testing.T) {
	gw := D2InteMigrOpenNewGateway(t)
	ms := NewMigrationService(gw)
	db := gw.dbManager.GetDB()

	// source == target -> early return, exercising that guard branch too.
	ms.reEncryptOpenVPNKeysForTargetAgent(context.Background(), db, "same-agent", "same-agent", 42)
}

func TestD2InteMigrOpenDeployOpenVPNToAgentFailsWhenAgentNotConnected(t *testing.T) {
	gw := D2InteMigrOpenNewGateway(t)
	ms := NewMigrationService(gw)
	db := gw.dbManager.GetDB()

	if err := ms.deployOpenVPNToAgent(context.Background(), db, "not-connected-agent", 1); err == nil {
		t.Fatal("expected error from deployOpenVPNToAgent when agent not connected, got nil")
	}
}

func TestD2InteMigrOpenDeployOpenVPNClientCCDsNoPanic(t *testing.T) {
	gw := D2InteMigrOpenNewGateway(t)
	ms := NewMigrationService(gw)
	db := gw.dbManager.GetDB()

	// The client-list query fails on the errored mock, so the function
	// returns immediately without sending any agent commands.
	ms.deployOpenVPNClientCCDs(context.Background(), db, "agent-1", "ovnShield1", "server", 1)
}
