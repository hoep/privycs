package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestPasskeySQL_ListUserPasskeyDetailsRows verifies the management-view reader.
func TestPasskeySQL_ListUserPasskeyDetailsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT id, user_id, credential_id, name, aaguid, sign_count, created_at::timestamptz, last_used::timestamptz\s+FROM user_passkeys`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id"}).AddRow("k1", "u1"))

	rows, err := NewPasskeySQL(db).ListUserPasskeyDetailsRows(context.Background(), "u1")
	if err != nil {
		t.Fatalf("ListUserPasskeyDetailsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPasskeySQL_DeletePasskey verifies the owner-scoped delete returns a
// result.
func TestPasskeySQL_DeletePasskey(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`DELETE FROM user_passkeys WHERE id = \$1 AND user_id = \$2`).
		WithArgs("k1", "u1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	res, err := NewPasskeySQL(db).DeletePasskey(context.Background(), "k1", "u1")
	if err != nil {
		t.Fatalf("DeletePasskey: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Errorf("rows affected = %d, want 1", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPasskeySQL_SetUserPasskeyEnabled verifies the flag toggle.
func TestPasskeySQL_SetUserPasskeyEnabled(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE users SET passkey_enabled = \$1, updated_at = CURRENT_TIMESTAMP WHERE id = \$2`).
		WithArgs(false, "u1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewPasskeySQL(db).SetUserPasskeyEnabled(context.Background(), false, "u1"); err != nil {
		t.Fatalf("SetUserPasskeyEnabled: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
