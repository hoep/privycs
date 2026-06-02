package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestUserSQL_InsertSeededUser verifies the 7-param seeded-user insert (the
// password_hash is precomputed by the service).
func TestUserSQL_InsertSeededUser(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO users`).
		WithArgs("id1", "a@b.c", "HASH", "admin", "First", "Last", true).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = NewUserSQL(db).InsertSeededUser(context.Background(),
		"id1", "a@b.c", "HASH", "admin", "First", "Last", true)
	if err != nil {
		t.Fatalf("InsertSeededUser: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUserSQL_UpdateSeededUser verifies the seeded-user update never touches
// the password.
func TestUserSQL_UpdateSeededUser(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE users\s+SET role = \$1, first_name = \$2, last_name = \$3`).
		WithArgs("admin", "First", "Last", true, "id1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = NewUserSQL(db).UpdateSeededUser(context.Background(), "admin", "First", "Last", true, "id1")
	if err != nil {
		t.Fatalf("UpdateSeededUser: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUserSQL_UnlockExpiredAccounts verifies the lockout-reset returns a
// result for the count.
func TestUserSQL_UnlockExpiredAccounts(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE users\s+SET failed_attempts = 0, locked_until = NULL`).
		WillReturnResult(sqlmock.NewResult(0, 3))

	res, err := NewUserSQL(db).UnlockExpiredAccounts(context.Background())
	if err != nil {
		t.Fatalf("UnlockExpiredAccounts: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 3 {
		t.Errorf("rows affected = %d, want 3", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUserSQL_ListUserCountsByRoleRows verifies the role-breakdown reader.
func TestUserSQL_ListUserCountsByRoleRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT role, COUNT\(\*\) as count\s+FROM users\s+WHERE is_active = true`).
		WillReturnRows(sqlmock.NewRows([]string{"role", "count"}).AddRow("admin", 2))

	rows, err := NewUserSQL(db).ListUserCountsByRoleRows(context.Background())
	if err != nil {
		t.Fatalf("ListUserCountsByRoleRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
