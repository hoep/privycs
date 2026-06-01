package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestLdapSQL_UpdateConfigField_RejectsUnknownColumn verifies the
// allowlist guard: a column not in ldapUpdatableColumns must error out
// WITHOUT issuing any SQL (the whole point of bounding the interpolated
// identifier).
func TestLdapSQL_UpdateConfigField_RejectsUnknownColumn(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	r := NewLdapSQL(db)
	// A SQL-injection-flavoured column name must be rejected.
	if err := r.UpdateConfigField(context.Background(), "enabled = true; DROP TABLE users; --", "x"); err == nil {
		t.Fatal("expected error for non-allowlisted column, got nil")
	}
	// No Exec should have been registered/run.
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expected no DB interaction for rejected column: %v", err)
	}
}

// TestLdapSQL_UpdateConfigField_AcceptsAllowlistedColumn verifies an
// allowlisted column issues the bound UPDATE.
func TestLdapSQL_UpdateConfigField_AcceptsAllowlistedColumn(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE ldap_configurations SET server_url = \$1, updated_at = NOW\(\) WHERE id = 1`).
		WithArgs("ldap://10.0.0.1:389").
		WillReturnResult(sqlmock.NewResult(0, 1))

	r := NewLdapSQL(db)
	if err := r.UpdateConfigField(context.Background(), "server_url", "ldap://10.0.0.1:389"); err != nil {
		t.Fatalf("UpdateConfigField: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestLdapSQL_UpdateConfigField_AllAllowlistedColumnsAccepted guards
// against the allowlist drifting from the columns the handler passes.
func TestLdapSQL_UpdateConfigField_AllAllowlistedColumnsAccepted(t *testing.T) {
	for col := range ldapUpdatableColumns {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New: %v", err)
		}
		mock.ExpectExec(`UPDATE ldap_configurations SET ` + col).
			WithArgs("v").
			WillReturnResult(sqlmock.NewResult(0, 1))
		if err := NewLdapSQL(db).UpdateConfigField(context.Background(), col, "v"); err != nil {
			t.Errorf("column %q rejected unexpectedly: %v", col, err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("column %q: %v", col, err)
		}
		_ = db.Close()
	}
}

// TestLdapSQL_SetSyncRunning verifies the flag write is parameterised.
func TestLdapSQL_SetSyncRunning(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE ldap_configurations SET sync_running = \$1, updated_at = NOW\(\) WHERE id = 1`).
		WithArgs(true).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewLdapSQL(db).SetSyncRunning(context.Background(), true); err != nil {
		t.Fatalf("SetSyncRunning: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestLdapSQL_DeactivateLDAPUsersNotIn verifies the dynamic NOT IN
// builder emits one $N placeholder per email and binds each value.
func TestLdapSQL_DeactivateLDAPUsersNotIn(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE users SET is_active = false, updated_at = NOW\(\) WHERE ldap_source = true AND is_active = true AND email NOT IN \(\$1,\$2\)`).
		WithArgs("a@x", "b@x").
		WillReturnResult(sqlmock.NewResult(0, 3))

	n, err := NewLdapSQL(db).DeactivateLDAPUsersNotIn(context.Background(), []string{"a@x", "b@x"})
	if err != nil {
		t.Fatalf("DeactivateLDAPUsersNotIn: %v", err)
	}
	if n != 3 {
		t.Errorf("got rowsAffected %d, want 3", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestLdapSQL_DeactivateAllLDAPUsers verifies the no-args deactivate-all
// returns rows affected.
func TestLdapSQL_DeactivateAllLDAPUsers(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE users SET is_active = false, updated_at = NOW\(\) WHERE ldap_source = true AND is_active = true`).
		WillReturnResult(sqlmock.NewResult(0, 5))

	n, err := NewLdapSQL(db).DeactivateAllLDAPUsers(context.Background())
	if err != nil {
		t.Fatalf("DeactivateAllLDAPUsers: %v", err)
	}
	if n != 5 {
		t.Errorf("got %d, want 5", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestLdapSQL_InsertLDAPUser verifies the new-user insert binds its 7
// values.
func TestLdapSQL_InsertLDAPUser(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO users`).
		WithArgs("id1", "a@x", "hash", "user", "First", "Last", "cn=a").
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := NewLdapSQL(db).InsertLDAPUser(context.Background(), "id1", "a@x", "hash", "user", "First", "Last", "cn=a"); err != nil {
		t.Fatalf("InsertLDAPUser: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestLdapSQL_GetSyncRunning verifies the guard read.
func TestLdapSQL_GetSyncRunning(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT sync_running FROM ldap_configurations WHERE id = 1`).
		WillReturnRows(sqlmock.NewRows([]string{"sync_running"}).AddRow(true))

	running, err := NewLdapSQL(db).GetSyncRunning(context.Background())
	if err != nil {
		t.Fatalf("GetSyncRunning: %v", err)
	}
	if !running {
		t.Error("expected sync_running=true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
