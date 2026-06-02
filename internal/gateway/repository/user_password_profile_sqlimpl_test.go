package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestUserSQL_GetPasswordHash verifies the hash read binds the user id and
// hands back the opaque hash.
func TestUserSQL_GetPasswordHash(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT password_hash FROM users WHERE id = \$1`).
		WithArgs("u-1").
		WillReturnRows(sqlmock.NewRows([]string{"password_hash"}).AddRow("$2a$10$abc"))

	got, err := NewUserSQL(db).GetPasswordHash(context.Background(), "u-1")
	if err != nil {
		t.Fatalf("GetPasswordHash: %v", err)
	}
	if got != "$2a$10$abc" {
		t.Errorf("got %q", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUserSQL_UpdatePasswordHash verifies the hash UPDATE binds hash and id.
func TestUserSQL_UpdatePasswordHash(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE users\s+SET password_hash = \$1, password_changed_at = NOW\(\), updated_at = NOW\(\)\s+WHERE id = \$2`).
		WithArgs("$2a$10$new", "u-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewUserSQL(db).UpdatePasswordHash(context.Background(), "$2a$10$new", "u-1"); err != nil {
		t.Fatalf("UpdatePasswordHash: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUserSQL_GetUserProfileRow verifies the profile projection binds the id.
func TestUserSQL_GetUserProfileRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)SELECT u.id, u.email, u.first_name, u.last_name, u.avatar.*FROM users u\s+WHERE u.id = \$1`).
		WithArgs("u-1").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("u-1"))

	var id string
	// Scan only the first column to keep the test focused on the bind/filter.
	if err := NewUserSQL(db).GetUserProfileRow(context.Background(), "u-1").Scan(&id); err == nil {
		if id != "u-1" {
			t.Errorf("got %q", id)
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUserSQL_UpdateUserProfile verifies the profile UPDATE binds its four
// values.
func TestUserSQL_UpdateUserProfile(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE users\s+SET first_name = \$1, last_name = \$2, email = \$3, updated_at = NOW\(\)\s+WHERE id = \$4`).
		WithArgs("Jane", "Doe", "j@d.c", "u-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewUserSQL(db).UpdateUserProfile(context.Background(), "Jane", "Doe", "j@d.c", "u-1"); err != nil {
		t.Fatalf("UpdateUserProfile: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
