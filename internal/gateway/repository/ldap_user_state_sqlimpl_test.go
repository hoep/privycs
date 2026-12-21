package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// A sync must not undo an admin's manual deactivation.
func TestLdapSQL_UpdateLDAPUser_LeavesIsActiveAlone(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE users SET first_name = \$1, last_name = \$2, role = \$3,\s+ldap_dn = \$4, updated_at = NOW\(\)\s+WHERE id = \$5`).
		WithArgs("Jo", "Doe", "user", "cn=jo", "u1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewLdapSQL(db).UpdateLDAPUser(context.Background(), "Jo", "Doe", "user", "cn=jo", "u1"); err != nil {
		t.Fatalf("UpdateLDAPUser: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// A local user linked to LDAP keeps the local role (role_override).
func TestLdapSQL_AddLDAPAuthToUser_SetsRoleOverride(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE users SET ldap_source = true, ldap_dn = \$1, role_override = true`).
		WithArgs("cn=admin", "u1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewLdapSQL(db).AddLDAPAuthToUser(context.Background(), "cn=admin", "u1"); err != nil {
		t.Fatalf("AddLDAPAuthToUser: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestLdapSQL_RevokeSessionsOfInactiveUsers(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE user_sessions SET revoked = true.*is_active = false`).
		WillReturnResult(sqlmock.NewResult(0, 3))
	n, err := NewLdapSQL(db).RevokeSessionsOfInactiveUsers(context.Background())
	if err != nil || n != 3 {
		t.Fatalf("got n=%d err=%v, want 3, nil", n, err)
	}

	mock.ExpectExec(`UPDATE user_sessions`).WillReturnError(errors.New("db down"))
	if _, err := NewLdapSQL(db).RevokeSessionsOfInactiveUsers(context.Background()); err == nil {
		t.Fatal("want the error passed through")
	}
}
