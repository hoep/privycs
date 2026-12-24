package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestAuthSQL_DeleteExpiredSessions(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)DELETE FROM user_sessions\s+WHERE expires_at < CURRENT_TIMESTAMP\s+OR refresh_expires_at < CURRENT_TIMESTAMP`).
		WillReturnResult(sqlmock.NewResult(0, 3))

	res, err := NewAuthSQL(db).DeleteExpiredSessions(context.Background())
	if err != nil {
		t.Fatalf("DeleteExpiredSessions: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 3 {
		t.Errorf("got %d rows", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestAuthSQL_ListUserSessionsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)SELECT id, ip_address, user_agent, created_at, last_activity, expires_at\s+FROM user_sessions\s+WHERE user_id = \$1 AND revoked = false`).
		WithArgs("u-1").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("s1"))

	rows, err := NewAuthSQL(db).ListUserSessionsRows(context.Background(), "u-1")
	if err != nil {
		t.Fatalf("ListUserSessionsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestAuthSQL_TouchSessionActivity(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)UPDATE user_sessions\s+SET last_activity = CURRENT_TIMESTAMP\s+WHERE session_token = \$1`).
		WithArgs("sess-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	res, err := NewAuthSQL(db).TouchSessionActivity(context.Background(), "sess-1")
	if err != nil {
		t.Fatalf("TouchSessionActivity: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Errorf("got %d rows", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestAuthSQL_RetireAndRevokeOtherSessions(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`(?s)UPDATE user_sessions.*LEAST\(expires_at.*LEAST\(refresh_expires_at.*WHERE session_token = \$1`).
		WithArgs("old").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`(?s)UPDATE user_sessions.*WHERE user_id = \$1 AND revoked = false AND session_token <> \$2`).
		WithArgs("u1", "keep").WillReturnResult(sqlmock.NewResult(0, 2))
	r := NewAuthSQL(db)
	if err := r.RetireSession(context.Background(), "old"); err != nil {
		t.Errorf("RetireSession: %v", err)
	}
	if err := r.RevokeOtherUserSessions(context.Background(), "u1", "keep"); err != nil {
		t.Errorf("RevokeOtherUserSessions: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}
