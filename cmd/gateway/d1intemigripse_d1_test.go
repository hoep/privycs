package main

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// D1InteMigrIpse tests cover the DB-backed functions in
// interface_migration_ipsec.go via Strategy 1 (DB-error path): a fresh
// sqlmock DB with no expectations registered means the first query in
// each function fails, so we assert the documented error-handling
// behaviour without needing to reproduce the exact SQL.

func d1InteMigrIpseNewService(t *testing.T) (*MigrationService, *sql.DB) {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ms := &MigrationService{gateway: &Gateway{dbManager: newSQLMockDBManager(t)}}
	return ms, db
}

func TestD1InteMigrIpsePreviewIPSec(t *testing.T) {
	ms, db := d1InteMigrIpseNewService(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req := MigrationRequest{InterfaceID: 1, SourceAgentID: "agent-1", TargetAgentID: "agent-2"}
	preview, err := ms.previewIPSec(ctx, db, req)
	if err == nil {
		t.Error("expected error when source IPSec interface is not found (mock DB)")
	}
	if preview != nil {
		t.Errorf("expected nil preview on error, got %+v", preview)
	}
}

func TestD1InteMigrIpseDeployIPSecToAgent(t *testing.T) {
	ms, db := d1InteMigrIpseNewService(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// deployIPSecInterfaceToAgent loads the interface via g.dbManager first,
	// which fails against the mock DB, so this returns an error before ever
	// touching the `db` parameter.
	err := ms.deployIPSecToAgent(ctx, db, "agent-1", 42)
	if err == nil {
		t.Error("expected error from deployIPSecToAgent against mock DB")
	}
}

func TestD1InteMigrIpseRemapIPSecConnectionRoutingRules(t *testing.T) {
	ms, db := d1InteMigrIpseNewService(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Void method; every internal query fails against the mock DB and is
	// logged/ignored. Assert only that it does not panic.
	if err := ms.remapIPSecConnectionRoutingRules(ctx, db, 1, 2); err == nil {
		t.Error("a failed copy must be an error")
	}
}

func TestD1InteMigrIpseRehomeIPSecClone(t *testing.T) {
	ms, db := d1InteMigrIpseNewService(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// No-op path: without an AddressOverride/IPv6AddressOverride, only the
	// initial (failing) SELECT runs.
	ms.rehomeIPSecClone(ctx, db, MigrationRequest{InterfaceID: 1}, 2)

	// With overrides set: the initial SELECT fails (mock), so srcV4/srcV6
	// stay empty NullStrings and prefixReplace's oldP=="" guard makes it a
	// no-op too. Exercises the AddressOverride/IPv6AddressOverride branches
	// without panicking.
	ms.rehomeIPSecClone(ctx, db, MigrationRequest{
		InterfaceID:         1,
		AddressOverride:     "10.100.115.0/24",
		IPv6AddressOverride: "fd42:42:45::/64",
	}, 2)
}
