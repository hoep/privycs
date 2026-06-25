package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func newUserMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock
}

// TestUserSQL_GetTOTPSecretByVerified covers happy path and query error.
func TestUserSQL_GetTOTPSecretByVerified(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newUserMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM user_totp_secrets WHERE user_id = \$1 AND verified = \$2`).
			WithArgs("user-1", true).
			WillReturnRows(sqlmock.NewRows([]string{"secret_key"}).AddRow("S3CRET"))

		secret, err := NewUserSQL(db).GetTOTPSecretByVerified(context.Background(), "user-1", true)
		if err != nil {
			t.Fatalf("GetTOTPSecretByVerified: %v", err)
		}
		if secret != "S3CRET" {
			t.Errorf("secret = %q, want S3CRET", secret)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newUserMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM user_totp_secrets`).
			WithArgs("user-1", false).
			WillReturnError(sql.ErrNoRows)

		if _, err := NewUserSQL(db).GetTOTPSecretByVerified(context.Background(), "user-1", false); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestUserSQL_GetTOTPStatus covers happy path and query error.
func TestUserSQL_GetTOTPStatus(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newUserMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM users WHERE id = \$1`).
			WithArgs("user-1").
			WillReturnRows(sqlmock.NewRows([]string{"totp_enabled", "mfa_enabled"}).AddRow(true, true))

		totp, mfa, err := NewUserSQL(db).GetTOTPStatus(context.Background(), "user-1")
		if err != nil {
			t.Fatalf("GetTOTPStatus: %v", err)
		}
		if !totp || !mfa {
			t.Errorf("totp=%v mfa=%v, want true true", totp, mfa)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newUserMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM users WHERE id = \$1`).
			WithArgs("user-1").
			WillReturnError(errors.New("boom"))

		if _, _, err := NewUserSQL(db).GetTOTPStatus(context.Background(), "user-1"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestUserSQL_StoreTOTPSecret covers happy path and exec error.
func TestUserSQL_StoreTOTPSecret(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newUserMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`INSERT INTO user_totp_secrets`).
			WithArgs("user-1", "S3CRET", "{a,b}").
			WillReturnResult(sqlmock.NewResult(1, 1))

		if err := NewUserSQL(db).StoreTOTPSecret(context.Background(), "user-1", "S3CRET", "{a,b}"); err != nil {
			t.Fatalf("StoreTOTPSecret: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newUserMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`INSERT INTO user_totp_secrets`).
			WillReturnError(errors.New("boom"))

		if err := NewUserSQL(db).StoreTOTPSecret(context.Background(), "user-1", "S3CRET", "{}"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestUserSQL_ListTOTPBackupCodes covers happy path, query error, and a per-row
// scan error.
func TestUserSQL_ListTOTPBackupCodes(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newUserMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM user_totp_secrets WHERE user_id = \$1`).
			WithArgs("user-1").
			WillReturnRows(sqlmock.NewRows([]string{"unnest"}).AddRow("code1").AddRow("code2"))

		codes, err := NewUserSQL(db).ListTOTPBackupCodes(context.Background(), "user-1")
		if err != nil {
			t.Fatalf("ListTOTPBackupCodes: %v", err)
		}
		if len(codes) != 2 || codes[0] != "code1" {
			t.Errorf("codes = %v, want [code1 code2]", codes)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("query error", func(t *testing.T) {
		db, mock := newUserMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM user_totp_secrets`).
			WithArgs("user-1").
			WillReturnError(errors.New("boom"))

		if _, err := NewUserSQL(db).ListTOTPBackupCodes(context.Background(), "user-1"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("scan error", func(t *testing.T) {
		db, mock := newUserMock(t)
		defer func() { _ = db.Close() }()

		// Two columns where the method scans only one destination forces a
		// per-row Scan error.
		mock.ExpectQuery(`FROM user_totp_secrets`).
			WithArgs("user-1").
			WillReturnRows(sqlmock.NewRows([]string{"a", "b"}).AddRow("x", "y"))

		if _, err := NewUserSQL(db).ListTOTPBackupCodes(context.Background(), "user-1"); err == nil {
			t.Fatal("expected scan error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// countCase drives the simple COUNT(*) helpers through one shared test body.
type userCountCase struct {
	name    string
	pattern string
	call    func(*UserSQL) (int, error)
}

// TestUserSQL_CountHelpers covers the four no-arg COUNT helpers with happy and
// error paths each.
func TestUserSQL_CountHelpers(t *testing.T) {
	cases := []userCountCase{
		{"CountUsers", `FROM users`, func(r *UserSQL) (int, error) { return r.CountUsers(context.Background()) }},
		{"CountActiveUsers", `FROM users WHERE is_active = true`, func(r *UserSQL) (int, error) { return r.CountActiveUsers(context.Background()) }},
		{"CountMFAEnabledUsers", `FROM users WHERE mfa_enabled = true`, func(r *UserSQL) (int, error) { return r.CountMFAEnabledUsers(context.Background()) }},
		{"CountRecentSuccessfulLogins", `FROM auth_audit_log`, func(r *UserSQL) (int, error) { return r.CountRecentSuccessfulLogins(context.Background()) }},
	}

	for _, c := range cases {
		c := c
		t.Run(c.name+"/happy", func(t *testing.T) {
			db, mock := newUserMock(t)
			defer func() { _ = db.Close() }()

			mock.ExpectQuery(c.pattern).
				WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(5))

			n, err := c.call(NewUserSQL(db))
			if err != nil {
				t.Fatalf("%s: %v", c.name, err)
			}
			if n != 5 {
				t.Errorf("n = %d, want 5", n)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("expectations: %v", err)
			}
		})

		t.Run(c.name+"/error", func(t *testing.T) {
			db, mock := newUserMock(t)
			defer func() { _ = db.Close() }()

			mock.ExpectQuery(c.pattern).
				WillReturnError(errors.New("boom"))

			if _, err := c.call(NewUserSQL(db)); err == nil {
				t.Fatalf("%s: expected error, got nil", c.name)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("expectations: %v", err)
			}
		})
	}
}

// TestUserSQL_CountByID covers happy path and query error.
func TestUserSQL_CountByID(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newUserMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM users WHERE id = \$1`).
			WithArgs("user-1").
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

		n, err := NewUserSQL(db).CountByID(context.Background(), "user-1")
		if err != nil {
			t.Fatalf("CountByID: %v", err)
		}
		if n != 1 {
			t.Errorf("n = %d, want 1", n)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newUserMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM users WHERE id = \$1`).
			WithArgs("user-1").
			WillReturnError(errors.New("boom"))

		if _, err := NewUserSQL(db).CountByID(context.Background(), "user-1"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestUserSQL_GetOldestAdminID covers happy path and query error.
func TestUserSQL_GetOldestAdminID(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newUserMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM users WHERE role = 'admin'`).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("admin-1"))

		id, err := NewUserSQL(db).GetOldestAdminID(context.Background())
		if err != nil {
			t.Fatalf("GetOldestAdminID: %v", err)
		}
		if id != "admin-1" {
			t.Errorf("id = %q, want admin-1", id)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newUserMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM users WHERE role = 'admin'`).
			WillReturnError(sql.ErrNoRows)

		if _, err := NewUserSQL(db).GetOldestAdminID(context.Background()); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestUserSQL_DeleteOldAuthAuditLogs covers happy path and exec error.
func TestUserSQL_DeleteOldAuthAuditLogs(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newUserMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`DELETE FROM auth_audit_log`).
			WillReturnResult(sqlmock.NewResult(0, 12))

		res, err := NewUserSQL(db).DeleteOldAuthAuditLogs(context.Background())
		if err != nil {
			t.Fatalf("DeleteOldAuthAuditLogs: %v", err)
		}
		if n, _ := res.RowsAffected(); n != 12 {
			t.Errorf("rows = %d, want 12", n)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newUserMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`DELETE FROM auth_audit_log`).
			WillReturnError(errors.New("boom"))

		if _, err := NewUserSQL(db).DeleteOldAuthAuditLogs(context.Background()); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}
