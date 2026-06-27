package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func newAuthMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock
}

// TestAuthSQL_GetUserByIDFullRow verifies the by-id projection reads a row.
func TestAuthSQL_GetUserByIDFullRow(t *testing.T) {
	db, mock := newAuthMock(t)
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM users\s+WHERE id = \$1`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("user-1"))

	var id string
	if err := NewAuthSQL(db).GetUserByIDFullRow(context.Background(), "user-1").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != "user-1" {
		t.Errorf("id = %q, want user-1", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAuthSQL_CreateUserRow verifies the insert returns timestamps.
func TestAuthSQL_CreateUserRow(t *testing.T) {
	db, mock := newAuthMock(t)
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`INSERT INTO users`).
		WillReturnRows(sqlmock.NewRows([]string{"created_at", "updated_at"}).AddRow("t1", "t2"))

	var c, u string
	args := []interface{}{"id", "e@x", "hash", "admin", "F", "L"}
	if err := NewAuthSQL(db).CreateUserRow(context.Background(), args...).Scan(&c, &u); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAuthSQL_ResetFailedAttempts covers happy path and exec error.
func TestAuthSQL_ResetFailedAttempts(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newAuthMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE users\s+SET failed_attempts = 0`).
			WithArgs("user-1").
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewAuthSQL(db).ResetFailedAttempts(context.Background(), "user-1"); err != nil {
			t.Fatalf("ResetFailedAttempts: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newAuthMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE users`).
			WithArgs("user-1").
			WillReturnError(errors.New("boom"))

		if err := NewAuthSQL(db).ResetFailedAttempts(context.Background(), "user-1"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestAuthSQL_UpdateLastLogin covers happy path and exec error.
func TestAuthSQL_UpdateLastLogin(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newAuthMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE users\s+SET last_login_at`).
			WithArgs("user-1").
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewAuthSQL(db).UpdateLastLogin(context.Background(), "user-1"); err != nil {
			t.Fatalf("UpdateLastLogin: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newAuthMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE users`).
			WithArgs("user-1").
			WillReturnError(errors.New("boom"))

		if err := NewAuthSQL(db).UpdateLastLogin(context.Background(), "user-1"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestAuthSQL_GetSessionTimeoutRow verifies the user_settings timeout read.
func TestAuthSQL_GetSessionTimeoutRow(t *testing.T) {
	db, mock := newAuthMock(t)
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM user_settings us\s+WHERE us.user_id = \$1`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{"session_timeout"}).AddRow(3600))

	var timeout int
	if err := NewAuthSQL(db).GetSessionTimeoutRow(context.Background(), "user-1").Scan(&timeout); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if timeout != 3600 {
		t.Errorf("timeout = %d, want 3600", timeout)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAuthSQL_EnsureUserSettingsTimeout covers happy path and exec error.
func TestAuthSQL_EnsureUserSettingsTimeout(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newAuthMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`INSERT INTO user_settings`).
			WithArgs("user-1", 3600).
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewAuthSQL(db).EnsureUserSettingsTimeout(context.Background(), "user-1", 3600); err != nil {
			t.Fatalf("EnsureUserSettingsTimeout: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newAuthMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`INSERT INTO user_settings`).
			WithArgs("user-1", 3600).
			WillReturnError(errors.New("boom"))

		if err := NewAuthSQL(db).EnsureUserSettingsTimeout(context.Background(), "user-1", 3600); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestAuthSQL_CreateSession covers happy path and exec error.
func TestAuthSQL_CreateSession(t *testing.T) {
	args := []interface{}{"user-1", "stok", "rtok", "1.2.3.4", "ua", "exp", "rexp"}

	t.Run("happy", func(t *testing.T) {
		db, mock := newAuthMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`INSERT INTO user_sessions`).
			WillReturnResult(sqlmock.NewResult(1, 1))

		if err := NewAuthSQL(db).CreateSession(context.Background(), args...); err != nil {
			t.Fatalf("CreateSession: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newAuthMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`INSERT INTO user_sessions`).
			WillReturnError(errors.New("boom"))

		if err := NewAuthSQL(db).CreateSession(context.Background(), args...); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestAuthSQL_RevokeSession covers happy path and exec error.
func TestAuthSQL_RevokeSession(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newAuthMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE user_sessions\s+SET revoked = true`).
			WithArgs("sess-1").
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewAuthSQL(db).RevokeSession(context.Background(), "sess-1"); err != nil {
			t.Fatalf("RevokeSession: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newAuthMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE user_sessions`).
			WithArgs("sess-1").
			WillReturnError(errors.New("boom"))

		if err := NewAuthSQL(db).RevokeSession(context.Background(), "sess-1"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestAuthSQL_GetSessionByRefreshTokenRow verifies the refresh-token join read.
func TestAuthSQL_GetSessionByRefreshTokenRow(t *testing.T) {
	db, mock := newAuthMock(t)
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM user_sessions s\s+JOIN users u`).
		WithArgs("rtok").
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "session_token"}).AddRow("user-1", "stok"))

	var uid, stok string
	if err := NewAuthSQL(db).GetSessionByRefreshTokenRow(context.Background(), "rtok").Scan(&uid, &stok); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if uid != "user-1" {
		t.Errorf("user_id = %q, want user-1", uid)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
