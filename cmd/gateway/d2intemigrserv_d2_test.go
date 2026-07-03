package main

import (
	"context"
	"testing"
)

// Tests in this file add further coverage of interface_migration_service.go
// DB-backed functions (executeMigration, cleanupSource, Rollback) beyond the
// wireguard-only scenarios already covered in d1intemigrserv_d1_test.go,
// exercising the openvpn/ipsec protocol branches using Strategy 1 (DB-error
// path): a sqlmock-backed *DatabaseManager/*ConnectionPoolManager with no
// expectations registered means the first query/exec fails.

func D2InteMigrServNewGateway(t *testing.T) *Gateway {
	t.Helper()
	dbm := newSQLMockDBManager(t)
	return &Gateway{
		dbManager:      dbm,
		connectionPool: dbm.connectionPool,
		agents:         map[string]*AgentConnection{},
	}
}

func TestD2InteMigrServExecuteMigrationOpenVPNLogsFailureOnDBError(t *testing.T) {
	gw := D2InteMigrServNewGateway(t)
	ms := NewMigrationService(gw)

	job := &MigrationJob{ID: "job-2", Protocol: "openvpn", Mode: "clone"}
	req := MigrationRequest{
		SourceAgentID: "source-agent",
		TargetAgentID: "target-agent",
		Protocol:      "openvpn",
		Mode:          "clone",
		InterfaceID:   1,
	}

	// migrateOpenVPN's first query has no expectations and fails, so
	// executeMigration takes the failure path (updateJobStatus "failed").
	// Called directly and synchronously, no goroutine involved.
	ms.executeMigration(job, req)
}

func TestD2InteMigrServExecuteMigrationIPSecLogsFailureOnDBError(t *testing.T) {
	gw := D2InteMigrServNewGateway(t)
	ms := NewMigrationService(gw)

	job := &MigrationJob{ID: "job-3", Protocol: "ipsec", Mode: "move"}
	req := MigrationRequest{
		SourceAgentID: "source-agent",
		TargetAgentID: "target-agent",
		Protocol:      "ipsec",
		Mode:          "move",
		InterfaceID:   1,
	}

	ms.executeMigration(job, req)
}

func TestD2InteMigrServCleanupSourceOpenVPNFailsOnDBError(t *testing.T) {
	gw := D2InteMigrServNewGateway(t)
	ms := NewMigrationService(gw)
	db := gw.connectionPool.GetDB()

	req := MigrationRequest{
		SourceAgentID: "source-agent", // not connected -> agent lookup returns nil, DB delete still runs
		Protocol:      "openvpn",
		InterfaceID:   1,
	}

	if err := ms.cleanupSource(context.Background(), db, req); err == nil {
		t.Fatal("expected error from cleanupSource (openvpn) with no DB expectations, got nil")
	}
}

func TestD2InteMigrServCleanupSourceIPSecFailsOnDBError(t *testing.T) {
	gw := D2InteMigrServNewGateway(t)
	ms := NewMigrationService(gw)
	db := gw.connectionPool.GetDB()

	req := MigrationRequest{
		SourceAgentID: "source-agent",
		Protocol:      "ipsec",
		InterfaceID:   1,
	}

	if err := ms.cleanupSource(context.Background(), db, req); err == nil {
		t.Fatal("expected error from cleanupSource (ipsec) with no DB expectations, got nil")
	}
}

func TestD2InteMigrServCleanupSourceAgentConnectedStillFailsOnDBError(t *testing.T) {
	gw := D2InteMigrServNewGateway(t)
	gw.agents["source-agent"] = &AgentConnection{ID: "source-agent"}
	ms := NewMigrationService(gw)
	db := gw.connectionPool.GetDB()

	req := MigrationRequest{
		SourceAgentID: "source-agent", // connected -> exercises the sendCommandToAgent branch too
		Protocol:      "wireguard",
		InterfaceID:   1,
	}

	// GetInterfaceName fails on the errored mock (name stays empty), agent
	// commands are attempted (no-op against a stub connection), and the
	// final DeleteInterface still fails, returning an error.
	if err := ms.cleanupSource(context.Background(), db, req); err == nil {
		t.Fatal("expected error from cleanupSource with connected agent, got nil")
	}
}

func TestD2InteMigrServRollbackDifferentJobID(t *testing.T) {
	gw := D2InteMigrServNewGateway(t)
	ms := NewMigrationService(gw)

	if err := ms.Rollback(context.Background(), "job-does-not-exist"); err == nil {
		t.Fatal("expected error from Rollback with no DB expectations, got nil")
	}
}
