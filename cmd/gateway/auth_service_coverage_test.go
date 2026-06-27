package main

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

// This file adds -short-runnable coverage for the security-critical (WS3)
// methods of auth_service.go whose existing tests skip under `go test -short`
// (Login, ChangePassword, GenerateTokens default-timeout/error branches and
// getSessionTimeoutForRole). All DB access is driven through sqlmock; no real
// database or network is touched, so the tests are safe under -race.

// covAuthUserColumns mirrors the 19-column projection returned by the
// authUserProjection query (GetUserByEmailFullRow / GetUserByIDFullRow).
func covAuthUserColumns() []string {
	return []string{
		"id", "email", "password_hash", "role", "first_name", "last_name", "avatar",
		"is_active", "mfa_enabled", "totp_enabled", "passkey_enabled", "last_login_at",
		"failed_attempts", "locked_until", "password_changed_at", "created_at", "updated_at",
		"ldap_source", "ldap_dn",
	}
}

// covAuthUserRow builds a single result row for the user projection.
func covAuthUserRow(u *User) *sqlmock.Rows {
	return sqlmock.NewRows(covAuthUserColumns()).AddRow(
		u.ID, u.Email, u.PasswordHash, u.Role, u.FirstName, u.LastName, u.Avatar,
		u.IsActive, u.MFAEnabled, u.TOTPEnabled, u.PasskeyEnabled, u.LastLoginAt,
		u.FailedAttempts, u.LockedUntil, u.PasswordChangedAt, u.CreatedAt, u.UpdatedAt,
		u.LDAPSource, u.LDAPDN,
	)
}

// covNewAuthService spins up an AuthService backed by a fresh sqlmock DB. It
// uses a low bcrypt cost so the verify/hash paths run quickly under -race.
func covNewAuthService(t *testing.T) (*AuthService, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	config := &AuthConfig{
		JWTSecret:          "cov-secret-key-32-characters-long!",
		TokenExpiry:        24 * time.Hour,
		RefreshTokenExpiry: 7 * 24 * time.Hour,
		BcryptCost:         bcrypt.MinCost,
		MaxFailedAttempts:  5,
		LockoutDuration:    30 * time.Minute,
		PasswordMinLength:  8,
	}
	getDB := func() *sql.DB { return db }
	return NewAuthService(getDB, config), mock
}

func covBaseUser() *User {
	now := time.Now()
	return &User{
		ID:        "cov_user_1",
		Email:     "cov@example.com",
		Role:      "user",
		FirstName: "Cov",
		LastName:  "User",
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// TestCovLoginNoMFASuccess drives the full happy-path Login: GetUserByEmail ->
// local bcrypt verify -> ResetFailedAttempts -> GenerateTokens (default-timeout
// settings branch incl. SetUserSettingsTimeoutCustom) -> session insert ->
// UpdateLastLogin x2 -> LogAuthEvent.
func TestCovLoginNoMFASuccess(t *testing.T) {
	as, mock := covNewAuthService(t)

	user := covBaseUser()
	password := "CorrectHorse9!"
	hash, err := as.HashPassword(password)
	require.NoError(t, err)
	user.PasswordHash = hash

	mock.ExpectQuery("SELECT (.+) FROM users WHERE email").
		WithArgs(user.Email).
		WillReturnRows(covAuthUserRow(user))

	// ResetFailedAttempts after successful auth.
	mock.ExpectExec("UPDATE users").
		WithArgs(user.ID).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// GenerateTokens: no user_settings row -> default-timeout creation branch.
	mock.ExpectQuery("SELECT us.session_timeout").
		WithArgs(user.ID).
		WillReturnError(sql.ErrNoRows)
	mock.ExpectExec("INSERT INTO user_settings").
		WillReturnResult(sqlmock.NewResult(1, 1))

	// CreateSession + the two UpdateLastLogin calls (GenerateTokens + Login).
	mock.ExpectExec("INSERT INTO user_sessions").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE users SET last_login_at").
		WithArgs(user.ID).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE users SET last_login_at").
		WithArgs(user.ID).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Successful-login audit event.
	mock.ExpectExec("INSERT INTO auth_audit_log").
		WillReturnResult(sqlmock.NewResult(1, 1))

	resp, err := as.Login(context.Background(),
		LoginRequest{Email: user.Email, Password: password}, "127.0.0.1", "cov-agent")

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.True(t, resp.Success)
	assert.False(t, resp.RequiresMFA)
	assert.NotEmpty(t, resp.Token)
	assert.NotEmpty(t, resp.RefreshToken)
	assert.Equal(t, "Login successful", resp.Message)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestCovLoginMFARequired exercises the TOTP/passkey branch: an MFA-enabled user
// gets an intermediate token and RequiresMFA, no full session is created.
func TestCovLoginMFARequired(t *testing.T) {
	as, mock := covNewAuthService(t)

	user := covBaseUser()
	user.TOTPEnabled = true
	user.PasskeyEnabled = true
	password := "MfaPass77!"
	hash, err := as.HashPassword(password)
	require.NoError(t, err)
	user.PasswordHash = hash

	mock.ExpectQuery("SELECT (.+) FROM users WHERE email").
		WithArgs(user.Email).
		WillReturnRows(covAuthUserRow(user))
	mock.ExpectExec("UPDATE users").
		WithArgs(user.ID).
		WillReturnResult(sqlmock.NewResult(1, 1))

	resp, err := as.Login(context.Background(),
		LoginRequest{Email: user.Email, Password: password}, "127.0.0.1", "cov-agent")

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.True(t, resp.Success)
	assert.True(t, resp.RequiresMFA)
	assert.NotEmpty(t, resp.Token)
	assert.Empty(t, resp.RefreshToken)
	// Passkey is preferred over TOTP and both methods are offered.
	assert.Equal(t, "passkey", resp.PreferredMethod)
	assert.Contains(t, resp.AvailableMethods, "passkey")
	assert.Contains(t, resp.AvailableMethods, "totp")
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestCovLoginUserNotFound covers the GetUserByEmail-error branch.
func TestCovLoginUserNotFound(t *testing.T) {
	as, mock := covNewAuthService(t)

	mock.ExpectQuery("SELECT (.+) FROM users WHERE email").
		WithArgs("missing@example.com").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectExec("INSERT INTO auth_audit_log").
		WillReturnResult(sqlmock.NewResult(1, 1))

	resp, err := as.Login(context.Background(),
		LoginRequest{Email: "missing@example.com", Password: "whatever1!"}, "127.0.0.1", "cov-agent")

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.False(t, resp.Success)
	assert.Equal(t, "Invalid credentials", resp.Message)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestCovLoginAccountLocked covers the locked-account early return (incl. the
// minute-formatted message branch).
func TestCovLoginAccountLocked(t *testing.T) {
	as, mock := covNewAuthService(t)

	user := covBaseUser()
	locked := time.Now().Add(20 * time.Minute)
	user.LockedUntil = &locked

	mock.ExpectQuery("SELECT (.+) FROM users WHERE email").
		WithArgs(user.Email).
		WillReturnRows(covAuthUserRow(user))
	mock.ExpectExec("INSERT INTO auth_audit_log").
		WillReturnResult(sqlmock.NewResult(1, 1))

	resp, err := as.Login(context.Background(),
		LoginRequest{Email: user.Email, Password: "doesntmatter"}, "127.0.0.1", "cov-agent")

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.False(t, resp.Success)
	assert.True(t, resp.Locked)
	assert.Contains(t, resp.Message, "temporarily locked")
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestCovLoginAccountInactive covers the !IsActive early return.
func TestCovLoginAccountInactive(t *testing.T) {
	as, mock := covNewAuthService(t)

	user := covBaseUser()
	user.IsActive = false

	mock.ExpectQuery("SELECT (.+) FROM users WHERE email").
		WithArgs(user.Email).
		WillReturnRows(covAuthUserRow(user))
	mock.ExpectExec("INSERT INTO auth_audit_log").
		WillReturnResult(sqlmock.NewResult(1, 1))

	resp, err := as.Login(context.Background(),
		LoginRequest{Email: user.Email, Password: "doesntmatter"}, "127.0.0.1", "cov-agent")

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.False(t, resp.Success)
	assert.Equal(t, "Account is disabled", resp.Message)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestCovLoginWrongLocalPassword covers the wrong-password path: bcrypt verify
// fails, IncrementFailedAttempts is called, audit logged, generic message.
func TestCovLoginWrongLocalPassword(t *testing.T) {
	as, mock := covNewAuthService(t)

	user := covBaseUser()
	hash, err := as.HashPassword("TheRealPass1!")
	require.NoError(t, err)
	user.PasswordHash = hash

	mock.ExpectQuery("SELECT (.+) FROM users WHERE email").
		WithArgs(user.Email).
		WillReturnRows(covAuthUserRow(user))
	// IncrementFailedAttempts: binds MaxFailedAttempts then userID.
	mock.ExpectExec("UPDATE users").
		WithArgs(sqlmock.AnyArg(), user.ID).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT INTO auth_audit_log").
		WillReturnResult(sqlmock.NewResult(1, 1))

	resp, err := as.Login(context.Background(),
		LoginRequest{Email: user.Email, Password: "WrongPass9!"}, "127.0.0.1", "cov-agent")

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.False(t, resp.Success)
	assert.Equal(t, "Invalid credentials", resp.Message)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestCovChangePasswordSuccess drives the full ChangePassword happy path:
// GetUserByID -> bcrypt verify old -> length check -> hash new ->
// UpdatePasswordHash -> RevokeAllUserSessions -> audit.
func TestCovChangePasswordSuccess(t *testing.T) {
	as, mock := covNewAuthService(t)

	user := covBaseUser()
	oldPassword := "OldSecret123!"
	hash, err := as.HashPassword(oldPassword)
	require.NoError(t, err)
	user.PasswordHash = hash

	mock.ExpectQuery("SELECT (.+) FROM users WHERE id").
		WithArgs(user.ID).
		WillReturnRows(covAuthUserRow(user))
	mock.ExpectExec("UPDATE users SET password_hash").
		WithArgs(sqlmock.AnyArg(), user.ID).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE user_sessions").
		WithArgs(user.ID).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT INTO auth_audit_log").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = as.ChangePassword(context.Background(), user.ID,
		PasswordChangeRequest{CurrentPassword: oldPassword, NewPassword: "BrandNewSecret456!"},
		"127.0.0.1", "cov-agent")

	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestCovChangePasswordWrongCurrent covers the wrong-current-password branch.
func TestCovChangePasswordWrongCurrent(t *testing.T) {
	as, mock := covNewAuthService(t)

	user := covBaseUser()
	hash, err := as.HashPassword("ActualPass1!")
	require.NoError(t, err)
	user.PasswordHash = hash

	mock.ExpectQuery("SELECT (.+) FROM users WHERE id").
		WithArgs(user.ID).
		WillReturnRows(covAuthUserRow(user))
	mock.ExpectExec("INSERT INTO auth_audit_log").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = as.ChangePassword(context.Background(), user.ID,
		PasswordChangeRequest{CurrentPassword: "WrongOldPass!", NewPassword: "BrandNewSecret456!"},
		"127.0.0.1", "cov-agent")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "current password is incorrect")
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestCovChangePasswordTooShort covers the new-password-length validation branch
// (no UPDATE issued).
func TestCovChangePasswordTooShort(t *testing.T) {
	as, mock := covNewAuthService(t)

	user := covBaseUser()
	oldPassword := "ValidOld123!"
	hash, err := as.HashPassword(oldPassword)
	require.NoError(t, err)
	user.PasswordHash = hash

	mock.ExpectQuery("SELECT (.+) FROM users WHERE id").
		WithArgs(user.ID).
		WillReturnRows(covAuthUserRow(user))

	err = as.ChangePassword(context.Background(), user.ID,
		PasswordChangeRequest{CurrentPassword: oldPassword, NewPassword: "short"},
		"127.0.0.1", "cov-agent")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "at least 8 characters long")
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestCovChangePasswordUserNotFound covers the GetUserByID-error branch.
func TestCovChangePasswordUserNotFound(t *testing.T) {
	as, mock := covNewAuthService(t)

	mock.ExpectQuery("SELECT (.+) FROM users WHERE id").
		WithArgs("ghost").
		WillReturnError(sql.ErrNoRows)

	err := as.ChangePassword(context.Background(), "ghost",
		PasswordChangeRequest{CurrentPassword: "x", NewPassword: "longenough12!"},
		"127.0.0.1", "cov-agent")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "user not found")
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestCovGetSessionTimeoutForRole verifies the per-role lookup and default
// fallback values read verbatim from auth_service.go.
func TestCovGetSessionTimeoutForRole(t *testing.T) {
	cases := []struct {
		role string
		want int32
	}{
		{"admin", 720},
		{"user", 480},
		{"api", 43200},
		{"unknown", 30},
		{"", 30},
		{"super_admin", 30}, // not special-cased -> default
	}
	for _, tc := range cases {
		t.Run(tc.role, func(t *testing.T) {
			assert.Equal(t, tc.want, getSessionTimeoutForRole(tc.role))
		})
	}
}

// TestCovGenerateTokensCustomTimeout exercises GenerateTokens when a custom
// user_settings timeout row already exists (skips the default-creation branch).
func TestCovGenerateTokensCustomTimeout(t *testing.T) {
	as, mock := covNewAuthService(t)

	user := covBaseUser()
	user.Role = "admin"

	mock.ExpectQuery("SELECT us.session_timeout").
		WithArgs(user.ID).
		WillReturnRows(sqlmock.NewRows([]string{"session_timeout", "is_custom"}).AddRow(int32(120), true))
	mock.ExpectExec("INSERT INTO user_sessions").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE users SET last_login_at").
		WithArgs(user.ID).
		WillReturnResult(sqlmock.NewResult(1, 1))

	token, refresh, sessionID, err := as.GenerateTokens(context.Background(),
		user, "127.0.0.1", "cov-agent", true, []string{"totp"}, false)

	require.NoError(t, err)
	assert.NotEmpty(t, token)
	assert.NotEmpty(t, refresh)
	assert.NotEmpty(t, sessionID)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestCovGenerateTokensQueryError exercises the non-ErrNoRows query-error branch
// (falls back to role-based default, still succeeds).
func TestCovGenerateTokensQueryError(t *testing.T) {
	as, mock := covNewAuthService(t)

	user := covBaseUser()

	mock.ExpectQuery("SELECT us.session_timeout").
		WithArgs(user.ID).
		WillReturnError(sql.ErrConnDone)
	mock.ExpectExec("INSERT INTO user_sessions").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE users SET last_login_at").
		WithArgs(user.ID).
		WillReturnResult(sqlmock.NewResult(1, 1))

	token, _, _, err := as.GenerateTokens(context.Background(),
		user, "127.0.0.1", "cov-agent", false, nil, false)

	require.NoError(t, err)
	assert.NotEmpty(t, token)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestCovLogout covers the session-revoke + audit Logout path.
func TestCovLogout(t *testing.T) {
	as, mock := covNewAuthService(t)

	mock.ExpectExec("UPDATE user_sessions").
		WithArgs("cov-session").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT INTO auth_audit_log").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err := as.Logout(context.Background(), "cov-session", "cov_user_1", "cov@example.com", "127.0.0.1", "cov-agent")
	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}
