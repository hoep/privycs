//go:build integration

package main

import (
	"database/sql"
	"testing"

	"github.com/hoep/privycs/internal/test/containers"
)

// integration_harness_test.go is the shared foundation for cmd/gateway
// critical-flow integration tests (WS2 / Phase-G). Unlike the unit tests that
// mock the database with sqlmock (see test_db_helper_test.go), these tests run
// the REAL handler/service/repository code against a REAL PostgreSQL container
// booted by containers.PostgresContainer -- the only external dependency.
//
// All files in this group carry the //go:build integration tag, so they are
// excluded from the default `go test ./...` run and only execute under
// `go test -tags=integration`.

// newIntegrationGateway returns a *Gateway whose dbManager is backed by a real
// PostgreSQL container (full production schema applied via golang-migrate
// baseline). It mirrors newSQLMockDBManager's wiring -- a DatabaseManager whose
// ConnectionPoolManager.currentDB is set -- but with a live *sql.DB instead of
// a mock, so QueryContext/ExecContext/BeginTx hit a real engine.
//
// The container, the *sql.DB, and all schema are torn down automatically via
// t.Cleanup inside PostgresContainer. If Docker is unavailable the underlying
// helper skips the test rather than failing it.
//
// The returned *sql.DB is the same handle wired into the gateway and is handed
// back for convenience so flow tests can assert directly against the database
// after exercising the real code path. Call g.dbManager.GetDB() for the same
// handle from inside handler/service code.
//
// Keep this minimal: only the dbManager/connectionPool seam is wired, because
// the enrollment flow (and the planned sibling flows) reach the database solely
// through g.dbManager.GetDB(). Add further gateway fields here only when a new
// flow genuinely needs them.
func newIntegrationGateway(t *testing.T) (*Gateway, *sql.DB) {
	t.Helper()

	db := containers.PostgresContainer(t)

	// The golang-migrate baseline is a pg_dump that contains
	//   SELECT pg_catalog.set_config('search_path', '', false);
	// which pins the (pooled) connection's search_path to empty. Production
	// connects with the default search_path ("$user", public) and the gateway's
	// SQL uses unqualified table names (e.g. INSERT INTO agent_enrollment_tokens
	// ...), so without this reset those statements fail with
	// `relation "..." does not exist`. Pin search_path at the database level so
	// every connection the pool hands out resolves the public schema, matching
	// production semantics. Deterministic and idempotent.
	if _, err := db.Exec(`ALTER DATABASE privycs SET search_path TO "$user", public`); err != nil {
		t.Fatalf("set database search_path: %v", err)
	}
	// ALTER DATABASE only takes effect on connections opened after it, so retire
	// every connection currently in the pool (including the one that cached the
	// empty search_path during migration). Forcing MaxIdleConns to 0 closes all
	// idle connections; subsequent queries open fresh ones that inherit the new
	// database default. Deterministic -- no reliance on which pooled connection
	// runs the reset.
	db.SetMaxIdleConns(0)
	db.SetMaxIdleConns(5)

	g := &Gateway{
		dbManager: &DatabaseManager{
			connectionPool: &ConnectionPoolManager{currentDB: db},
		},
	}
	return g, db
}
