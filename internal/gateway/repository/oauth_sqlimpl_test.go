package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestOAuthSQL_OAuthAccountExists verifies the link-check EXISTS read.
func TestOAuthSQL_OAuthAccountExists(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM user_oauth_accounts`).
		WithArgs("u1", "p1", "puid1").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

	ok, err := NewOAuthSQL(db).OAuthAccountExists(context.Background(), "u1", "p1", "puid1")
	if err != nil {
		t.Fatalf("OAuthAccountExists: %v", err)
	}
	if !ok {
		t.Error("expected exists=true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOAuthSQL_InsertOAuthUser verifies the inactive self-registration
// insert binds the four user fields.
func TestOAuthSQL_InsertOAuthUser(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO users`).
		WithArgs("id1", "a@b.c", "First", "Last").
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := NewOAuthSQL(db).InsertOAuthUser(context.Background(), "id1", "a@b.c", "First", "Last"); err != nil {
		t.Fatalf("InsertOAuthUser: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOAuthSQL_UserHasPassword verifies the password-presence projection.
func TestOAuthSQL_UserHasPassword(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT password_hash IS NOT NULL FROM users WHERE id = \$1`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"has"}).AddRow(false))

	has, err := NewOAuthSQL(db).UserHasPassword(context.Background(), "u1")
	if err != nil {
		t.Fatalf("UserHasPassword: %v", err)
	}
	if has {
		t.Error("expected has_password=false")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOAuthSQL_CountOtherOAuthAccounts verifies the last-auth-method
// guard count excludes the account being unlinked.
func TestOAuthSQL_CountOtherOAuthAccounts(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM user_oauth_accounts\s+WHERE user_id = \$1 AND id != \$2`).
		WithArgs("u1", "acc1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))

	n, err := NewOAuthSQL(db).CountOtherOAuthAccounts(context.Background(), "u1", "acc1")
	if err != nil {
		t.Fatalf("CountOtherOAuthAccounts: %v", err)
	}
	if n != 2 {
		t.Errorf("got %d, want 2", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOAuthSQL_DeleteOAuthAccount verifies the delete returns the rows
// affected the handler uses for its not-found check.
func TestOAuthSQL_DeleteOAuthAccount(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`DELETE FROM user_oauth_accounts\s+WHERE id = \$1 AND user_id = \$2`).
		WithArgs("acc1", "u1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	n, err := NewOAuthSQL(db).DeleteOAuthAccount(context.Background(), "acc1", "u1")
	if err != nil {
		t.Fatalf("DeleteOAuthAccount: %v", err)
	}
	if n != 1 {
		t.Errorf("got rowsAffected %d, want 1", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
