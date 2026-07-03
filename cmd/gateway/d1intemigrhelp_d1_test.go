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
	// No address overrides set -> function reads (and ignores the error of)
	// the source network row, then no-ops since both overrides are empty.
	ms.rehomeOpenVPNClone(ctx, db, req, 2)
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
	// The source-network QueryRowContext errors (no expectation registered)
	// and is ignored, leaving srcV4/srcV6 as invalid NullStrings; the
	// derived old-prefix is then empty, so prefixReplace no-ops without
	// issuing any further DB call. Exercises both override branches.
	ms.rehomeOpenVPNClone(ctx, db, req, 2)
}
