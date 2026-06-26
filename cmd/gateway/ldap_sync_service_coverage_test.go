package main

// Coverage tests for ldap_sync_service.go (WS5 monolith grind).
//
// Scope (DB-only / pre-network paths -- NO real LDAP dial is performed):
//   - loadLDAPConfig      (sqlmock reader; happy with empty bind password so
//                          the decrypt branch is skipped, plus query-error)
//   - updateSyncStatus    (sqlmock exec; happy + error swallow)
//   - authenticateViaLDAP (config-load error + "not enabled" guard, both of
//                          which return before connectLDAP dials)
//   - testLDAPConnection  (config-load error path, before connectLDAP dials)
//
// The bind/search portions of authenticateViaLDAP / testLDAPConnection reach
// out over the network and are deliberately NOT exercised. All names are
// prefixed ldapCov / TestLdapCov to avoid collisions.

import (
	"context"
	"database/sql"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func ldapCovDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock, func() { _ = db.Close() }
}

func ldapCovGateway(db *sql.DB) *Gateway {
	return &Gateway{
		connectionPool: &ConnectionPoolManager{currentDB: db},
		dbManager:      &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
	}
}

// 21-column projection mirrored from GetConfigForSyncRow / loadLDAPConfig Scan.
var ldapCovCols = []string{
	"enabled", "server_url", "bind_dn", "bind_password_encrypted",
	"base_dn", "search_filter", "username_attr", "email_attr",
	"firstname_attr", "lastname_attr", "group_filter", "group_dn",
	"default_role", "admin_group_dn", "sync_interval_hours",
	"use_tls", "skip_tls_verify", "sync_running",
	"last_sync_at", "last_sync_result", "last_sync_error",
}

// ldapCovConfigRow builds a config row. bind_password_encrypted is left empty
// on purpose so loadLDAPConfig skips the agentKeyManager.decryptKey branch.
func ldapCovConfigRow(enabled bool) *sqlmock.Rows {
	return sqlmock.NewRows(ldapCovCols).AddRow(
		enabled, "ldaps://dir.example:636", "cn=svc,dc=ex", "", // empty enc password
		"dc=ex", "(objectClass=user)", "sAMAccountName", "mail",
		"givenName", "sn", "(objectClass=group)", "ou=g,dc=ex",
		"user", "cn=admins,dc=ex", 24,
		true, false, false,
		nil, "success", "",
	)
}

// ----------------------------------------------------------------------------
// loadLDAPConfig (sqlmock)
// ----------------------------------------------------------------------------

func TestLdapCovLoadConfig_HappyEmptyPassword(t *testing.T) {
	db, mock, done := ldapCovDB(t)
	defer done()
	g := ldapCovGateway(db)

	mock.ExpectQuery("FROM ldap_configurations").WillReturnRows(ldapCovConfigRow(true))

	cfg, err := loadLDAPConfig(context.Background(), g)
	if err != nil {
		t.Fatalf("loadLDAPConfig: %v", err)
	}
	if !cfg.Enabled {
		t.Fatalf("Enabled = false, want true")
	}
	if cfg.ServerURL != "ldaps://dir.example:636" {
		t.Fatalf("ServerURL = %q", cfg.ServerURL)
	}
	if cfg.EmailAttr != "mail" || cfg.SyncIntervalHours != 24 {
		t.Fatalf("unexpected cfg: emailAttr=%q syncHours=%d", cfg.EmailAttr, cfg.SyncIntervalHours)
	}
	// Empty encrypted password => decrypt branch skipped => BindPassword stays "".
	if cfg.BindPassword != "" {
		t.Fatalf("BindPassword = %q, want empty (decrypt branch should be skipped)", cfg.BindPassword)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}
}

func TestLdapCovLoadConfig_QueryError(t *testing.T) {
	db, mock, done := ldapCovDB(t)
	defer done()
	g := ldapCovGateway(db)

	mock.ExpectQuery("FROM ldap_configurations").WillReturnError(sql.ErrConnDone)

	if _, err := loadLDAPConfig(context.Background(), g); err == nil {
		t.Fatal("expected error when config query fails")
	}
}

// ----------------------------------------------------------------------------
// updateSyncStatus (sqlmock)
// ----------------------------------------------------------------------------

func TestLdapCovUpdateSyncStatus_Happy(t *testing.T) {
	db, mock, done := ldapCovDB(t)
	defer done()

	mock.ExpectExec("UPDATE ldap_configurations").
		WithArgs("success", "").
		WillReturnResult(sqlmock.NewResult(0, 1))

	// updateSyncStatus swallows the error; success means the expectation is met.
	updateSyncStatus(context.Background(), db, "success", "")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}
}

func TestLdapCovUpdateSyncStatus_ErrorSwallowed(t *testing.T) {
	db, mock, done := ldapCovDB(t)
	defer done()

	mock.ExpectExec("UPDATE ldap_configurations").
		WithArgs("failed", "boom").
		WillReturnError(sql.ErrConnDone)

	// Must not panic; the error is intentionally discarded.
	updateSyncStatus(context.Background(), db, "failed", "boom")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}
}

// ----------------------------------------------------------------------------
// authenticateViaLDAP -- pre-dial guard paths
// ----------------------------------------------------------------------------

func TestLdapCovAuthenticate_ConfigLoadError(t *testing.T) {
	db, mock, done := ldapCovDB(t)
	defer done()
	g := ldapCovGateway(db)

	mock.ExpectQuery("FROM ldap_configurations").WillReturnError(sql.ErrConnDone)

	err := authenticateViaLDAP(context.Background(), g, "user@example.com", "pw")
	if err == nil {
		t.Fatal("expected error when config load fails")
	}
}

func TestLdapCovAuthenticate_NotEnabled(t *testing.T) {
	db, mock, done := ldapCovDB(t)
	defer done()
	g := ldapCovGateway(db)

	// Config loads OK but LDAP is disabled -> guard returns before connectLDAP.
	mock.ExpectQuery("FROM ldap_configurations").WillReturnRows(ldapCovConfigRow(false))

	err := authenticateViaLDAP(context.Background(), g, "user@example.com", "pw")
	if err == nil {
		t.Fatal("expected error when LDAP is not enabled")
	}
	if err.Error() != "LDAP authentication is not enabled" {
		t.Fatalf("error = %q, want 'LDAP authentication is not enabled'", err.Error())
	}
}

// ----------------------------------------------------------------------------
// testLDAPConnection -- config-load error path (before dial)
// ----------------------------------------------------------------------------

func TestLdapCovTestConnection_ConfigLoadError(t *testing.T) {
	db, mock, done := ldapCovDB(t)
	defer done()
	g := ldapCovGateway(db)

	mock.ExpectQuery("FROM ldap_configurations").WillReturnError(sql.ErrConnDone)

	n, err := testLDAPConnection(context.Background(), g)
	if err == nil {
		t.Fatal("expected error when config load fails")
	}
	if n != 0 {
		t.Fatalf("count = %d, want 0 on error", n)
	}
}
