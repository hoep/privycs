package main

// Coverage tests for the small idempotent-schema migration helpers
// (Phase F-126):
//
//   ensureAPIKeysSchema       -- api_keys table creation
//   ensureDiskCleanupSchema   -- 10 ALTER TABLE columns on server_settings
//   ensureBackupMountSchema   -- 11 ALTER TABLE columns on server_settings
//   ensureDNSOnlyExitSchema   -- 4 statements incl. recreate-view
//
// Contract: every helper MUST run all its statements even if some
// individually fail (errors are logged, not returned). This pin
// guards against a future refactor accidentally introducing
// fail-fast behaviour, which would brick fresh installs whose
// schema state straddles two migration generations.

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// ============================================================================
// ensureAPIKeysSchema
// ============================================================================

func TestEnsureAPIKeysSchema_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS api_keys").
		WillReturnResult(sqlmock.NewResult(0, 0))
	ensureAPIKeysSchema(db) // must not panic, no return value
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// CONTRACT PIN: a DB error MUST NOT propagate (function is void) and
// MUST NOT panic. The caller is gateway boot -- a failed migration
// shouldn't crash the whole gateway.
func TestEnsureAPIKeysSchema_DBErrorSwallowed(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS api_keys").
		WillReturnError(errors.New("permission denied"))
	ensureAPIKeysSchema(db) // must not panic
}

// ============================================================================
// ensureDiskCleanupSchema -- 10 ALTER columns, all-or-some-may-fail
// ============================================================================

// CONTRACT PIN: every column ALTER runs independently. If one fails,
// the remaining 9 MUST still be attempted. Loss of this invariant
// would block deployments where, say, one column was hand-added
// during a hot-fix and now conflicts with the auto-migration.
func TestEnsureDiskCleanupSchema_AllColumnsAttempted(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	// Expect 10 ALTER TABLE statements regardless of individual outcome.
	for i := 0; i < 10; i++ {
		exp := mock.ExpectExec("ALTER TABLE server_settings ADD COLUMN IF NOT EXISTS")
		if i%2 == 0 {
			exp.WillReturnResult(sqlmock.NewResult(0, 0))
		} else {
			exp.WillReturnError(errors.New("simulated column-exists conflict"))
		}
	}
	ensureDiskCleanupSchema(db)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("not all 10 ALTERs ran: %v", err)
	}
}

// ============================================================================
// ensureBackupMountSchema -- 11 ALTER columns
// ============================================================================

func TestEnsureBackupMountSchema_AllColumnsAttempted(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	for i := 0; i < 11; i++ {
		mock.ExpectExec("ALTER TABLE server_settings ADD COLUMN IF NOT EXISTS").
			WillReturnResult(sqlmock.NewResult(0, 0))
	}
	ensureBackupMountSchema(db)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("not all 11 ALTERs ran: %v", err)
	}
}

// ============================================================================
// ensureDNSOnlyExitSchema -- 4 statements (2 ALTER, 1 DROP, 1 CREATE VIEW)
// ============================================================================

// CONTRACT PIN: the view-recreate sequence MUST run in order:
// DROP VIEW THEN CREATE VIEW. sqlmock asserts the call order
// strictly, so the test fails loudly if anyone reorders the
// migrations slice in a way that breaks the view recreation.
func TestEnsureDNSOnlyExitSchema_RunsAllFourStatements(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec("ALTER TABLE wireguard_peers ADD COLUMN IF NOT EXISTS dns_only").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("ALTER TABLE openvpn_overlay_exits ADD COLUMN IF NOT EXISTS dns_only").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("DROP VIEW IF EXISTS unified_provider_exits").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("CREATE OR REPLACE VIEW unified_provider_exits").
		WillReturnResult(sqlmock.NewResult(0, 0))

	ensureDNSOnlyExitSchema(db)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expected statement sequence not honoured: %v", err)
	}
}

// ============================================================================
// ensureIPSecPQSafeSchema -- 4 statements (3 ALTER + 1 CREATE INDEX)
// ============================================================================

// CONTRACT PIN: the partial index on ppk_id (WHERE ppk_id IS NOT NULL)
// MUST be created last. Reordering would attempt the index BEFORE
// the column exists, failing the migration on a fresh DB.
func TestEnsureIPSecPQSafeSchema_RunsAllFourStatements(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec("ALTER TABLE ipsec_interfaces ADD COLUMN IF NOT EXISTS pq_safe").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("ALTER TABLE ipsec_interfaces ADD COLUMN IF NOT EXISTS ppk_id").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("ALTER TABLE ipsec_interfaces ADD COLUMN IF NOT EXISTS ppk_secret_encrypted").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("CREATE INDEX IF NOT EXISTS idx_ipsec_iface_ppk").
		WillReturnResult(sqlmock.NewResult(0, 0))

	ensureIPSecPQSafeSchema(db)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expected statement sequence not honoured: %v", err)
	}
}

// ============================================================================
// ensureUnifiedVPNConnectionsView -- single CREATE OR REPLACE VIEW
// ============================================================================

// CONTRACT PIN: the view name unified_vpn_connections is referenced
// by name from API handlers (unified connections UI). A rename here
// would silently make the page empty until handlers update.
func TestEnsureUnifiedVPNConnectionsView_HappyExecutesCreate(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec("CREATE OR REPLACE VIEW unified_vpn_connections").
		WillReturnResult(sqlmock.NewResult(0, 0))

	ensureUnifiedVPNConnectionsView(db)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestEnsureUnifiedVPNConnectionsView_DBErrorSwallowed(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec("CREATE OR REPLACE VIEW unified_vpn_connections").
		WillReturnError(errors.New("permission denied"))

	ensureUnifiedVPNConnectionsView(db) // must not panic
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// ============================================================================
// ensureOpenVPNExtendedSchema -- 2 ALTER columns on openvpn_interfaces
// ============================================================================

func TestEnsureOpenVPNExtendedSchema_RunsBothColumns(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec("ALTER TABLE openvpn_interfaces ADD COLUMN IF NOT EXISTS tun_mtu").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("ALTER TABLE openvpn_interfaces ADD COLUMN IF NOT EXISTS description").
		WillReturnResult(sqlmock.NewResult(0, 0))

	ensureOpenVPNExtendedSchema(db)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("not all 2 ALTERs ran: %v", err)
	}
}

// ============================================================================
// ensureLDAPSyncSchema -- 5 statements: CREATE TABLE + INSERT seed + 3 ALTER
// ============================================================================

// CONTRACT PIN: the seed INSERT (id=1) MUST run after the CREATE
// TABLE. The singleton row is required by the API layer; without
// it, the first GET on /api/v1/ldap/config returns 0 rows and the
// admin UI shows "ldap not configured" forever even on a freshly
// migrated DB.
func TestEnsureLDAPSyncSchema_RunsAllFiveStatements(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS ldap_configurations").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO ldap_configurations").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("ALTER TABLE users ADD COLUMN IF NOT EXISTS ldap_source").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("ALTER TABLE users ADD COLUMN IF NOT EXISTS ldap_dn").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("ALTER TABLE users ADD COLUMN IF NOT EXISTS role_override").
		WillReturnResult(sqlmock.NewResult(0, 0))

	ensureLDAPSyncSchema(db)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expected statement sequence not honoured: %v", err)
	}
}

// REGRESSION GUARD: if CREATE TABLE fails (already exists with a
// different shape, permissions), the seed + ALTERs MUST still run.
// The migration is by design tolerant to partial completion across
// reboots; aborting here would leave the users table without LDAP
// columns and lock out anyone trying to log in via LDAP.
func TestEnsureLDAPSyncSchema_PartialFailureContinues(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS ldap_configurations").
		WillReturnError(errors.New("table exists with conflicting schema"))
	mock.ExpectExec("INSERT INTO ldap_configurations").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("ALTER TABLE users ADD COLUMN IF NOT EXISTS ldap_source").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("ALTER TABLE users ADD COLUMN IF NOT EXISTS ldap_dn").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("ALTER TABLE users ADD COLUMN IF NOT EXISTS role_override").
		WillReturnResult(sqlmock.NewResult(0, 0))

	ensureLDAPSyncSchema(db)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("not all statements ran after CREATE failure: %v", err)
	}
}

// REGRESSION GUARD: a partial failure in the middle of the
// migration MUST NOT abort the remaining statements. The
// idempotency of IF NOT EXISTS protects against double-runs, but
// only if EVERY statement gets attempted.
func TestEnsureIPSecPQSafeSchema_PartialFailureContinues(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec("ALTER TABLE ipsec_interfaces ADD COLUMN IF NOT EXISTS pq_safe").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("ALTER TABLE ipsec_interfaces ADD COLUMN IF NOT EXISTS ppk_id").
		WillReturnError(errors.New("simulated permission denied"))
	mock.ExpectExec("ALTER TABLE ipsec_interfaces ADD COLUMN IF NOT EXISTS ppk_secret_encrypted").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("CREATE INDEX IF NOT EXISTS idx_ipsec_iface_ppk").
		WillReturnResult(sqlmock.NewResult(0, 0))

	ensureIPSecPQSafeSchema(db)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("not all 4 statements ran after a mid-loop failure: %v", err)
	}
}
