package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestAPIKeySQL_ValidateAPIKeyByHashRow verifies validation binds the hash
// (never the plaintext) and returns the identity columns.
func TestAPIKeySQL_ValidateAPIKeyByHashRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM api_keys ak\s+JOIN users u`).
		WithArgs("HASHED").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "scopes", "email", "role"}).
			AddRow("k1", "u1", "{read}", "a@b.c", "admin"))

	var id, userID, scopes, email, role string
	err = NewAPIKeySQL(db).ValidateAPIKeyByHashRow(context.Background(), "HASHED").
		Scan(&id, &userID, &scopes, &email, &role)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != "k1" || role != "admin" {
		t.Errorf("got id=%s role=%s", id, role)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAPIKeySQL_UpdateAPIKeyUsage verifies the async usage bump.
func TestAPIKeySQL_UpdateAPIKeyUsage(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE api_keys\s+SET last_used_at = NOW\(\), request_count = request_count \+ 1`).
		WithArgs("k1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewAPIKeySQL(db).UpdateAPIKeyUsage(context.Background(), "k1"); err != nil {
		t.Fatalf("UpdateAPIKeyUsage: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAPIKeySQL_RevokeAPIKeyAsOwner verifies the owner-scoped revoke guards
// on user_id.
func TestAPIKeySQL_RevokeAPIKeyAsOwner(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE api_keys SET revoked_at = NOW.*WHERE id = \$1 AND user_id = \$2`).
		WithArgs("k1", "u1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	res, err := NewAPIKeySQL(db).RevokeAPIKeyAsOwner(context.Background(), "k1", "u1")
	if err != nil {
		t.Fatalf("RevokeAPIKeyAsOwner: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Errorf("rows affected = %d, want 1", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
