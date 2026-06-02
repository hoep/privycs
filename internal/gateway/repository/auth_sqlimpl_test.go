package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestAuthSQL_IncrementFailedAttempts verifies the lockout-minutes int is
// interpolated and (maxAttempts, userID) bind in order.
func TestAuthSQL_IncrementFailedAttempts(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`CURRENT_TIMESTAMP \+ INTERVAL '15 minutes'`).
		WithArgs(5, "u1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewAuthSQL(db).IncrementFailedAttempts(context.Background(), 15, 5, "u1"); err != nil {
		t.Fatalf("IncrementFailedAttempts: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAuthSQL_GetUserByEmailFullRow verifies the email projection binds
// email and returns the row.
func TestAuthSQL_GetUserByEmailFullRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM users\s+WHERE email = \$1`).
		WithArgs("a@b.c").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("u1"))

	var id string
	if err := NewAuthSQL(db).GetUserByEmailFullRow(context.Background(), "a@b.c").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != "u1" {
		t.Errorf("got %q, want u1", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAuthSQL_IsSessionValidRow verifies the validity count projection.
func TestAuthSQL_IsSessionValidRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT COUNT\(\*\)\s+FROM user_sessions\s+WHERE \(id::text = \$1 OR session_token = \$1\)`).
		WithArgs("sess1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	var n int
	if err := NewAuthSQL(db).IsSessionValidRow(context.Background(), "sess1").Scan(&n); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if n != 1 {
		t.Errorf("got %d, want 1", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAuthSQL_RevokeAllUserSessions verifies the revoke-all write.
func TestAuthSQL_RevokeAllUserSessions(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE user_sessions\s+SET revoked = true, revoked_at = CURRENT_TIMESTAMP\s+WHERE user_id = \$1 AND revoked = false`).
		WithArgs("u1").
		WillReturnResult(sqlmock.NewResult(0, 3))

	if err := NewAuthSQL(db).RevokeAllUserSessions(context.Background(), "u1"); err != nil {
		t.Fatalf("RevokeAllUserSessions: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAuthSQL_LogAuthEvent verifies the 7-arg audit insert.
func TestAuthSQL_LogAuthEvent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO auth_audit_log`).
		WithArgs("u1", "a@b.c", "login", "1.2.3.4", "UA", true, "").
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := NewAuthSQL(db).LogAuthEvent(context.Background(), "u1", "a@b.c", "login", "1.2.3.4", "UA", true, ""); err != nil {
		t.Fatalf("LogAuthEvent: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAuthSQL_CountUsersByEmail verifies the duplicate-email guard binds email.
func TestAuthSQL_CountUsersByEmail(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM users WHERE email = \$1`).
		WithArgs("a@b.c").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))

	n, err := NewAuthSQL(db).CountUsersByEmail(context.Background(), "a@b.c")
	if err != nil {
		t.Fatalf("CountUsersByEmail: %v", err)
	}
	if n != 2 {
		t.Errorf("count = %d, want 2", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAuthSQL_RegisterInactiveUser verifies the self-registration insert binds
// the 5 values into the inactive-user statement.
func TestAuthSQL_RegisterInactiveUser(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)INSERT INTO users \(id, email, password_hash, first_name, last_name, role, is_active`).
		WithArgs("u1", "a@b.c", "HASH", "First", "Last").
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := NewAuthSQL(db).RegisterInactiveUser(context.Background(), "u1", "a@b.c", "HASH", "First", "Last"); err != nil {
		t.Fatalf("RegisterInactiveUser: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
