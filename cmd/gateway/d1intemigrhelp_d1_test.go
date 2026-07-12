package main

// Tests for cmd/gateway/interface_migration_helpers.go
//
// Strategy: build a *MigrationService with a fresh sqlmock *sql.DB that has
// no expectations registered, so every query/exec errors and the function
// takes its documented "log warning and return" path. All functions under
// test here take db *sql.DB directly as a parameter (not via the gateway),
// so the sqlmock DB is passed straight through.

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func D1InteMigrHelp_newDB(t *testing.T) *sql.DB {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestD1InteMigrHelp_ReEncryptKeysForTargetAgent_DBError(t *testing.T) {
	t.Parallel()
	db := D1InteMigrHelp_newDB(t)
	ms := &MigrationService{gateway: &Gateway{}}
	ctx := context.Background()
	// No expectations registered -> both the interface-key query and the
	// peer-key query error out; the function logs warnings and returns
	// without ever dereferencing ms.gateway.agentKeyManager (which is nil
	// here since the queries never succeed).
	ms.reEncryptKeysForTargetAgent(ctx, db, "agent-src", "agent-dst", 10)
}

func TestD1InteMigrHelp_RemapClientRoutingRules_DBError(t *testing.T) {
	t.Parallel()
	db := D1InteMigrHelp_newDB(t)
	ms := &MigrationService{gateway: &Gateway{}}
	ctx := context.Background()
	// GetInterfaceAgentID errors are ignored (assigned via _), so execution
	// continues to the main INSERT which also errors with no expectation
	// registered; the function logs a warning and returns.
	ms.remapClientRoutingRules(ctx, db, 1, 2)
}

func TestD1InteMigrHelp_RemapOpenVPNClientRoutingRules_DBError(t *testing.T) {
	t.Parallel()
	db := D1InteMigrHelp_newDB(t)
	ms := &MigrationService{gateway: &Gateway{}}
	ctx := context.Background()
	ms.remapOpenVPNClientRoutingRules(ctx, db, 1, 2)
}

func TestD1InteMigrHelp_CopyOverlayProviders_DBError(t *testing.T) {
	t.Parallel()
	db := D1InteMigrHelp_newDB(t)
	ms := &MigrationService{gateway: &Gateway{}}
	ctx := context.Background()
	rb := &rollbackInfo{}
	// QueryContext errors with no expectation registered -> logged and
	// returned; rb.CreatedProviderIDs stays untouched.
	ms.copyOverlayProviders(ctx, db, 1, 2, rb)
	if len(rb.CreatedProviderIDs) != 0 {
		t.Errorf("expected no created provider IDs on DB error, got %v", rb.CreatedProviderIDs)
	}
}

func TestD1InteMigrHelp_RehomeOpenVPNClone_NoOverride(t *testing.T) {
	t.Parallel()
	db := D1InteMigrHelp_newDB(t)
	ms := &MigrationService{gateway: &Gateway{}}
	ctx := context.Background()
	req := MigrationRequest{InterfaceID: 1}
	// No overrides (move mode) -> nothing to re-home, no DB call, no error.
	if err := ms.rehomeOpenVPNClone(ctx, db, req, 2); err != nil {
		t.Fatalf("no-override re-home must be a silent no-op, got %v", err)
	}
}

func TestD1InteMigrHelp_RehomeOpenVPNClone_WithOverride_DBError(t *testing.T) {
	t.Parallel()
	db := D1InteMigrHelp_newDB(t)
	ms := &MigrationService{gateway: &Gateway{}}
	ctx := context.Background()
	req := MigrationRequest{
		InterfaceID:         1,
		AddressOverride:     "10.100.115.254/24",
		IPv6AddressOverride: "fd42:42:45::1/64",
	}
	// No expectations registered -> the advisory-lock / source-network read
	// fails. A re-home that cannot run MUST surface the error: silently
	// no-oping would deploy the clone on the SOURCE's subnet with the job
	// still reporting "completed".
	if err := ms.rehomeOpenVPNClone(ctx, db, req, 2); err == nil {
		t.Fatal("expected the DB error to propagate out of the re-home")
	}
}
