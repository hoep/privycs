//go:build integration

package containers

import (
	"database/sql"
	"testing"
)

// TestPostgresContainerSchemaIntegration is the reference integration test for
// the testcontainers PostgreSQL harness. It boots a real PostgreSQL container,
// applies the project's migrations, and asserts the production schema was
// reproduced.
func TestPostgresContainerSchemaIntegration(t *testing.T) {
	db := PostgresContainer(t)

	// The baseline schema creates well over twenty tables in the public
	// schema; anything substantially lower means the migration did not apply.
	var tableCount int
	if err := db.QueryRow(
		`SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public'`,
	).Scan(&tableCount); err != nil {
		t.Fatalf("failed to count public tables: %v", err)
	}
	if tableCount <= 20 {
		t.Fatalf("expected more than 20 public tables, got %d", tableCount)
	}
	t.Logf("public schema contains %d tables", tableCount)

	// Spot-check a known table that is defined in the baseline migration.
	var regclass sql.NullString
	if err := db.QueryRow(
		`SELECT to_regclass('public.wireguard_interfaces')`,
	).Scan(&regclass); err != nil {
		t.Fatalf("failed to query to_regclass for wireguard_interfaces: %v", err)
	}
	if !regclass.Valid || regclass.String == "" {
		t.Fatal("expected table public.wireguard_interfaces to exist after migration")
	}
	t.Logf("verified table exists: %s", regclass.String)
}
