package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestLdapSQL_CreateLDAPConfigTable verifies the singleton-table bootstrap DDL.
func TestLdapSQL_CreateLDAPConfigTable(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`CREATE TABLE IF NOT EXISTS ldap_configurations`).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := NewLdapSQL(db).CreateLDAPConfigTable(context.Background()); err != nil {
		t.Fatalf("CreateLDAPConfigTable: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestLdapSQL_SeedLDAPConfigRow verifies the singleton seed insert.
func TestLdapSQL_SeedLDAPConfigRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO ldap_configurations \(id\) VALUES \(1\) ON CONFLICT DO NOTHING`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewLdapSQL(db).SeedLDAPConfigRow(context.Background()); err != nil {
		t.Fatalf("SeedLDAPConfigRow: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestLdapSQL_AddUserRoleOverrideColumn verifies the idempotent ALTER.
func TestLdapSQL_AddUserRoleOverrideColumn(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`ALTER TABLE users ADD COLUMN IF NOT EXISTS role_override BOOLEAN DEFAULT false`).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := NewLdapSQL(db).AddUserRoleOverrideColumn(context.Background()); err != nil {
		t.Fatalf("AddUserRoleOverrideColumn: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
