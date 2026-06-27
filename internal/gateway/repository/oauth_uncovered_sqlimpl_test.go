package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// TestOAuthSQL_GetUserByEmailRow verifies the existing-user lookup binds email.
func TestOAuthSQL_GetUserByEmailRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)SELECT id, email, first_name, last_name, role, is_active, created_at, last_login_at\s+FROM users WHERE email = \$1`).
		WithArgs("user@example.com").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("u1"))

	var id string
	if err := NewOAuthSQL(db).GetUserByEmailRow(context.Background(), "user@example.com").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != "u1" {
		t.Errorf("got %q, want u1", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOAuthSQL_UpdateUserNameAndLogin covers happy and error paths.
func TestOAuthSQL_UpdateUserNameAndLogin(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`UPDATE users SET first_name = \$2, last_name = \$3, last_login_at = NOW\(\) WHERE id = \$1`).
		WithArgs("u1", "First", "Last").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewOAuthSQL(db).UpdateUserNameAndLogin(context.Background(), "u1", "First", "Last"); err != nil {
		t.Fatalf("UpdateUserNameAndLogin: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOAuthSQL_UpdateUserNameAndLogin_Error(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`UPDATE users SET first_name = \$2`).
		WithArgs("u1", "First", "Last").
		WillReturnError(errors.New("boom"))

	if err := NewOAuthSQL(db).UpdateUserNameAndLogin(context.Background(), "u1", "First", "Last"); err == nil {
		t.Fatal("expected error, got nil")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOAuthSQL_InsertOAuthAccount verifies the link insert binds 9 args.
func TestOAuthSQL_InsertOAuthAccount(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	exp := time.Now()
	mock.ExpectExec(`(?s)INSERT INTO user_oauth_accounts.+VALUES \(\$1, \$2, \$3, \$4, \$5, \$6, \$7, \$8, \$9, NOW\(\), NOW\(\)\)`).
		WithArgs("a1", "u1", "p1", "pu1", "user@example.com", "Display", "atok", "rtok", exp).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewOAuthSQL(db).InsertOAuthAccount(context.Background(), "a1", "u1", "p1", "pu1", "user@example.com", "Display", "atok", "rtok", &exp); err != nil {
		t.Fatalf("InsertOAuthAccount: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOAuthSQL_UpdateOAuthAccountTokens verifies token refresh binds the WHERE
// triple.
func TestOAuthSQL_UpdateOAuthAccountTokens(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	exp := time.Now()
	mock.ExpectExec(`(?s)UPDATE user_oauth_accounts\s+SET access_token = \$1, refresh_token = \$2, token_expires_at = \$3,.+WHERE user_id = \$6 AND provider_id = \$7 AND provider_user_id = \$8`).
		WithArgs("atok", "rtok", exp, "user@example.com", "Name", "u1", "p1", "pu1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewOAuthSQL(db).UpdateOAuthAccountTokens(context.Background(), "atok", "rtok", &exp, "user@example.com", "Name", "u1", "p1", "pu1"); err != nil {
		t.Fatalf("UpdateOAuthAccountTokens: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOAuthSQL_GetUserSessionTimeoutRow verifies the session-timeout read.
func TestOAuthSQL_GetUserSessionTimeoutRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)SELECT us.session_timeout\s+FROM user_settings us\s+WHERE us.user_id = \$1`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"session_timeout"}).AddRow(3600))

	var to int
	if err := NewOAuthSQL(db).GetUserSessionTimeoutRow(context.Background(), "u1").Scan(&to); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if to != 3600 {
		t.Errorf("got %d, want 3600", to)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOAuthSQL_UpsertUserSessionTimeout covers the ON CONFLICT upsert.
func TestOAuthSQL_UpsertUserSessionTimeout(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`(?s)INSERT INTO user_settings \(user_id, session_timeout\)\s+VALUES \(\$1, \$2\)\s+ON CONFLICT \(user_id\) DO UPDATE SET session_timeout = EXCLUDED.session_timeout`).
		WithArgs("u1", 7200).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewOAuthSQL(db).UpsertUserSessionTimeout(context.Background(), "u1", 7200); err != nil {
		t.Fatalf("UpsertUserSessionTimeout: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOAuthSQL_ListUserOAuthAccountsRows verifies the join read binds user id.
func TestOAuthSQL_ListUserOAuthAccountsRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)FROM user_oauth_accounts uoa\s+JOIN oauth_providers op ON uoa.provider_id = op.id\s+WHERE uoa.user_id = \$1\s+ORDER BY uoa.linked_at DESC`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("a1"))

	rows, err := NewOAuthSQL(db).ListUserOAuthAccountsRows(context.Background(), "u1")
	if err != nil {
		t.Fatalf("ListUserOAuthAccountsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOAuthSQL_OAuthAccountExistsByID verifies the ownership existence check.
func TestOAuthSQL_OAuthAccountExistsByID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)SELECT EXISTS\(SELECT 1 FROM user_oauth_accounts\s+WHERE id = \$1 AND user_id = \$2\)`).
		WithArgs("a1", "u1").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

	ok, err := NewOAuthSQL(db).OAuthAccountExistsByID(context.Background(), "a1", "u1")
	if err != nil {
		t.Fatalf("OAuthAccountExistsByID: %v", err)
	}
	if !ok {
		t.Error("expected exists=true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
