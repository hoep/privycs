package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestAuthSQL_RevokeAllSessions verifies the global session-revoke UPDATE and
// its RowsAffected result.
func TestAuthSQL_RevokeAllSessions(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE user_sessions\s+SET revoked = true, revoked_at = CURRENT_TIMESTAMP\s+WHERE revoked = false`).
		WillReturnResult(sqlmock.NewResult(0, 5))

	res, err := NewAuthSQL(db).RevokeAllSessions(context.Background())
	if err != nil {
		t.Fatalf("RevokeAllSessions: %v", err)
	}
	n, _ := res.RowsAffected()
	if n != 5 {
		t.Errorf("got %d rows, want 5", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
