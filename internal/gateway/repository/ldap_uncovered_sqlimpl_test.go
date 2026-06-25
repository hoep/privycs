package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// newLdapMock builds a regexp-matching sqlmock pair for LdapSQL tests.
func newLdapMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock
}

var errLdapBoom = errors.New("ldap boom")

// --- config / status row handoffs ----------------------------------------

func TestLdapSQL_GetConfigRow(t *testing.T) {
	db, mock := newLdapMock(t)
	defer func() { _ = db.Close() }()
	cols := []string{
		"enabled", "server_url", "bind_dn", "bind_password_encrypted",
		"base_dn", "search_filter", "username_attr", "email_attr",
		"firstname_attr", "lastname_attr", "group_filter", "group_dn",
		"default_role", "admin_group_dn", "sync_interval_hours",
		"use_tls", "skip_tls_verify", "sync_running",
		"last_sync_at", "last_sync_result", "last_sync_error",
	}
	mock.ExpectQuery(`FROM ldap_configurations WHERE id = 1`).
		WillReturnRows(sqlmock.NewRows(cols).AddRow(
			true, "ldap://h:389", "cn=svc", "enc",
			"dc=x", "(objectClass=user)", "sAMAccountName", "mail",
			"givenName", "sn", "", "",
			"user", "", 6,
			true, false, false,
			"2026-01-01T00:00:00", "ok", "",
		))
	var enabled, useTLS, skipTLS, syncRunning bool
	var serverURL, bindDN, bindPw, baseDN, filter, userAttr, emailAttr string
	var firstAttr, lastAttr, groupFilter, groupDN, role, adminGroup string
	var interval int
	var lastSyncAt, lastResult, lastError string
	if err := NewLdapSQL(db).GetConfigRow(context.Background()).Scan(
		&enabled, &serverURL, &bindDN, &bindPw,
		&baseDN, &filter, &userAttr, &emailAttr,
		&firstAttr, &lastAttr, &groupFilter, &groupDN,
		&role, &adminGroup, &interval,
		&useTLS, &skipTLS, &syncRunning,
		&lastSyncAt, &lastResult, &lastError,
	); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !enabled || serverURL != "ldap://h:389" || interval != 6 || lastResult != "ok" {
		t.Errorf("unexpected scan: %v %s %d %s", enabled, serverURL, interval, lastResult)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestLdapSQL_GetSyncStatusRow(t *testing.T) {
	db, mock := newLdapMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT sync_running,`).
		WillReturnRows(sqlmock.NewRows([]string{"sync_running", "last_sync_at", "last_sync_result", "last_sync_error"}).
			AddRow(true, "2026-01-01T00:00:00", "ok", ""))
	var running bool
	var at, result, errText string
	if err := NewLdapSQL(db).GetSyncStatusRow(context.Background()).Scan(&running, &at, &result, &errText); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !running || result != "ok" {
		t.Errorf("unexpected scan: %v %s", running, result)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestLdapSQL_GetConfigForSyncRow(t *testing.T) {
	db, mock := newLdapMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT enabled, server_url, bind_dn, bind_password_encrypted`).
		WillReturnRows(sqlmock.NewRows([]string{"enabled", "server_url"}).AddRow(true, "ldap://h"))
	row := NewLdapSQL(db).GetConfigForSyncRow(context.Background())
	var enabled bool
	var url string
	if err := row.Scan(&enabled, &url); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !enabled || url != "ldap://h" {
		t.Errorf("unexpected scan: %v %s", enabled, url)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestLdapSQL_GetUserForSyncRow(t *testing.T) {
	db, mock := newLdapMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM users WHERE email = \$1`).
		WithArgs("a@b.com").
		WillReturnRows(sqlmock.NewRows([]string{"id", "ldap_source", "is_active", "role", "role_override"}).
			AddRow("u1", true, true, "admin", false))
	var id, role string
	var ldapSource, active, override bool
	if err := NewLdapSQL(db).GetUserForSyncRow(context.Background(), "a@b.com").Scan(&id, &ldapSource, &active, &role, &override); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != "u1" || role != "admin" {
		t.Errorf("unexpected scan: %s %s", id, role)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- user write branches --------------------------------------------------

func TestLdapSQL_UpdateLDAPUser(t *testing.T) {
	db, mock := newLdapMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE users SET first_name = \$1, last_name = \$2, role = \$3`).
		WithArgs("First", "Last", "user", "dc=x", "u1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewLdapSQL(db).UpdateLDAPUser(context.Background(), "First", "Last", "user", "dc=x", "u1"); err != nil {
		t.Fatalf("UpdateLDAPUser: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestLdapSQL_UpdateLDAPUser_Error(t *testing.T) {
	db, mock := newLdapMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE users SET first_name`).
		WithArgs("First", "Last", "user", "dc=x", "u1").
		WillReturnError(errLdapBoom)
	if err := NewLdapSQL(db).UpdateLDAPUser(context.Background(), "First", "Last", "user", "dc=x", "u1"); !errors.Is(err, errLdapBoom) {
		t.Fatalf("expected errLdapBoom, got %v", err)
	}
}

func TestLdapSQL_AddLDAPAuthToUser(t *testing.T) {
	db, mock := newLdapMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE users SET ldap_source = true, ldap_dn = \$1`).
		WithArgs("dc=x", "u1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewLdapSQL(db).AddLDAPAuthToUser(context.Background(), "dc=x", "u1"); err != nil {
		t.Fatalf("AddLDAPAuthToUser: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestLdapSQL_UpdateSyncStatus(t *testing.T) {
	db, mock := newLdapMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ldap_configurations\s+SET last_sync_at = NOW\(\), last_sync_result = \$1, last_sync_error = \$2`).
		WithArgs("ok", "").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewLdapSQL(db).UpdateSyncStatus(context.Background(), "ok", ""); err != nil {
		t.Fatalf("UpdateSyncStatus: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- schema bootstrap ALTERs ----------------------------------------------

func TestLdapSQL_AddUserLDAPSourceColumn(t *testing.T) {
	db, mock := newLdapMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`ALTER TABLE users ADD COLUMN IF NOT EXISTS ldap_source BOOLEAN`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := NewLdapSQL(db).AddUserLDAPSourceColumn(context.Background()); err != nil {
		t.Fatalf("AddUserLDAPSourceColumn: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestLdapSQL_AddUserLDAPDNColumn(t *testing.T) {
	db, mock := newLdapMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`ALTER TABLE users ADD COLUMN IF NOT EXISTS ldap_dn TEXT`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := NewLdapSQL(db).AddUserLDAPDNColumn(context.Background()); err != nil {
		t.Fatalf("AddUserLDAPDNColumn: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
