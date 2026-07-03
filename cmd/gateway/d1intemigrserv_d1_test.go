package main

import (
	"context"
	"testing"
)

// Tests in this file cover interface_migration_service.go DB-backed functions
// using Strategy 1 (DB-error path): a sqlmock-backed *DatabaseManager/
// *ConnectionPoolManager with no expectations registered means the first
// query/exec fails, exercising the error-handling code paths.

func D1InteMigrServNewGateway(t *testing.T) *Gateway {
	t.Helper()
	dbm := newSQLMockDBManager(t)
	return &Gateway{
		dbManager:      dbm,
		connectionPool: dbm.connectionPool,
		agents:         map[string]*AgentConnection{},
	}
}

func TestD1InteMigrServExecuteFailsOnDBError(t *testing.T) {
	gw := D1InteMigrServNewGateway(t)
	gw.agents["target-agent"] = &AgentConnection{ID: "target-agent"}
	ms := NewMigrationService(gw)

	req := MigrationRequest{
		SourceAgentID: "source-agent",
		TargetAgentID: "target-agent",
		Protocol:      "wireguard",
		Mode:          "clone",
		InterfaceID:   1,
	}

	job, err := ms.Execute(context.Background(), req, "user-1")
	if err == nil {
		t.Fatal("expected error from Execute with no DB expectations, got nil")
	}
	if job != nil {
		t.Fatalf("expected nil job on error, got %+v", job)
	}
}

func TestD1InteMigrServExecuteValidationError(t *testing.T) {
	gw := D1InteMigrServNewGateway(t)
	ms := NewMigrationService(gw)

	// Same source/target agent -> validation error before any DB access.
	req := MigrationRequest{
		SourceAgentID: "same",
		TargetAgentID: "same",
		Protocol:      "wireguard",
		Mode:          "clone",
		InterfaceID:   1,
	}

	if _, err := ms.Execute(context.Background(), req, "user-1"); err == nil {
		t.Fatal("expected validation error, got nil")
	}
}

func TestD1InteMigrServExecuteMigrationLogsFailureOnDBError(t *testing.T) {
	gw := D1InteMigrServNewGateway(t)
	ms := NewMigrationService(gw)

	job := &MigrationJob{ID: "job-1", Protocol: "wireguard", Mode: "clone"}
	req := MigrationRequest{
		SourceAgentID: "source-agent",
		TargetAgentID: "target-agent",
		Protocol:      "wireguard",
		Mode:          "clone",
		InterfaceID:   1,
	}

	// migrateWireguard's first INSERT query has no expectations and fails,
	// so executeMigration takes the failure path (updateJobStatus "failed"),
	// which itself no-ops against the errored mock. No goroutine involved
	// since we call it directly and synchronously here.
	ms.executeMigration(job, req)
}

func TestD1InteMigrServGenerateUniqueInterfaceNameWithOverride(t *testing.T) {
	gw := D1InteMigrServNewGateway(t)
	ms := NewMigrationService(gw)
	db := gw.connectionPool.GetDB()

	req := MigrationRequest{NameOverride: "myCustomIf"}
	name := ms.generateUniqueInterfaceName(context.Background(), db, req)
	if name != "myCustomIf" {
		t.Fatalf("expected override name to be used verbatim, got %q", name)
	}
}

func TestD1InteMigrServGenerateUniqueInterfaceNameFallback(t *testing.T) {
	gw := D1InteMigrServNewGateway(t)
	ms := NewMigrationService(gw)
	db := gw.connectionPool.GetDB()

	req := MigrationRequest{InterfaceID: 1}
	// GetInterfaceName + CountInterfacesByName both fail on the errored mock,
	// so originalName falls back to "wgClone" and count<=1 short-circuits.
	name := ms.generateUniqueInterfaceName(context.Background(), db, req)
	if name != "wgClone" {
		t.Fatalf("expected fallback name 'wgClone', got %q", name)
	}
}

func TestD1InteMigrServCleanupSource(t *testing.T) {
	gw := D1InteMigrServNewGateway(t)
	ms := NewMigrationService(gw)
	db := gw.connectionPool.GetDB()

	req := MigrationRequest{
		SourceAgentID: "source-agent", // not connected -> agent lookup returns nil
		Protocol:      "wireguard",
		InterfaceID:   1,
	}

	if err := ms.cleanupSource(context.Background(), db, req); err == nil {
		t.Fatal("expected error from cleanupSource DeleteInterface with no DB expectations, got nil")
	}
}

func TestD1InteMigrServRollback(t *testing.T) {
	gw := D1InteMigrServNewGateway(t)
	ms := NewMigrationService(gw)

	if err := ms.Rollback(context.Background(), "job-1"); err == nil {
		t.Fatal("expected error from Rollback with no DB expectations, got nil")
	}
}
