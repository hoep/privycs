package main

// Sqlmock unit tests for auth_database.go (+ auth_database_sessions.go), the
// security-critical credential / session persistence layer of the gateway
// AuthService.
//
// Every mocked column list and WithArgs() below mirrors the EXACT SQL in
// internal/gateway/repository/auth_sqlimpl.go (the projection order, the bind
// args, the scanned destinations). The intent is to pin auth semantics:
//   - user-not-found maps to the right sentinel, NOT a populated/authenticated
//     user
//   - nullable password hash / avatar / timestamps unwrap correctly
//   - session validity is COUNT-gated on revoked=false AND not-expired
//   - lockout counter is scoped per-user (WHERE id = $userID)
//   - refresh-token lookup honours revoked / expiry / is_active guards
//
// Test prefix: TestAuthDB_

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// newAuthServiceForDBTest builds an AuthService wired to a regexp-matching
// sqlmock DB. Config uses cheap bcrypt cost and deterministic lockout values.
func newAuthServiceForDBTest(t *testing.T) (*AuthService, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	config := &AuthConfig{
		JWTSecret:          "test-secret-key-32-characters-long!!",
		TokenExpiry:        24 * time.Hour,
		RefreshTokenExpiry: 7 * 24 * time.Hour,
		BcryptCost:         4,
		MaxFailedAttempts:  5,
		LockoutDuration:    30 * time.Minute,
		PasswordMinLength:  8,
	}
	getDB := func() *sql.DB { return db }
	return NewAuthService(getDB, config), mock
}

// authUserColumns matches authUserProjection in auth_sqlimpl.go verbatim:
// id, email, password_hash, role, first_name, last_name, avatar, is_active,
// mfa_enabled, totp_enabled, passkey_enabled, last_login_at, failed_attempts,
// locked_until, password_changed_at, created_at, updated_at,
// ldap_source, ldap_dn  -- 19 columns, scanned in this order.
var authUserColumns = []string{
	"id", "email", "password_hash", "role", "first_name", "last_name",
	"avatar", "is_active", "mfa_enabled", "totp_enabled", "passkey_enabled",
	"last_login_at", "failed_attempts", "locked_until", "password_changed_at",
	"created_at", "updated_at", "ldap_source", "ldap_dn",
}

// ===== GetUserByEmail =====

func TestAuthDB_GetUserByEmail_Happy(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	now := time.Now().Truncate(time.Second)
	last := now.Add(-time.Hour)
	mock.ExpectQuery(`FROM users\s+WHERE email = \$1`).
		WithArgs("user@example.com").
		WillReturnRows(sqlmock.NewRows(authUserColumns).AddRow(
			"u-1", "user@example.com", "$2a$04$hashhashhash", "admin",
			"Jane", "Doe", "avatar.png", true,
			true, false, true,
			last, 2, nil, now,
			now, now, false, "",
		))

	u, err := as.GetUserByEmail(context.Background(), "user@example.com")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if u.ID != "u-1" || u.Email != "user@example.com" {
		t.Errorf("identity wrong: %+v", u)
	}
	// Security: the real password hash must be returned for later compare.
	if u.PasswordHash != "$2a$04$hashhashhash" {
		t.Errorf("password hash not unwrapped, got %q", u.PasswordHash)
	}
	if u.Role != "admin" || !u.IsActive || u.FailedAttempts != 2 {
		t.Errorf("auth-relevant flags wrong: role=%q active=%v failed=%d", u.Role, u.IsActive, u.FailedAttempts)
	}
	if u.LastLoginAt == nil || !u.LastLoginAt.Equal(last) {
		t.Errorf("nullable last_login not unwrapped: %v", u.LastLoginAt)
	}
	// locked_until was NULL -> must stay nil (account NOT locked).
	if u.LockedUntil != nil {
		t.Errorf("locked_until should be nil for unlocked account, got %v", u.LockedUntil)
	}
	if u.Avatar != "avatar.png" {
		t.Errorf("avatar not unwrapped: %q", u.Avatar)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestAuthDB_GetUserByEmail_NotFound(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	mock.ExpectQuery(`FROM users\s+WHERE email = \$1`).
		WithArgs("ghost@example.com").
		WillReturnError(sql.ErrNoRows)

	u, err := as.GetUserByEmail(context.Background(), "ghost@example.com")
	// Security: not-found MUST be an error with no user, never a populated
	// (and thus implicitly "authenticatable") object.
	if err == nil {
		t.Fatal("expected error for missing user, got nil")
	}
	if u != nil {
		t.Errorf("expected nil user on not-found, got %+v", u)
	}
	if err.Error() != "user not found" {
		t.Errorf("expected 'user not found', got %q", err.Error())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestAuthDB_GetUserByEmail_NullPasswordHash_OAuthUser(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM users\s+WHERE email = \$1`).
		WithArgs("oauth@example.com").
		WillReturnRows(sqlmock.NewRows(authUserColumns).AddRow(
			"u-2", "oauth@example.com", nil, "user",
			"O", "Auth", nil, true,
			false, false, false,
			nil, 0, nil, nil,
			now, now, false, "",
		))

	u, err := as.GetUserByEmail(context.Background(), "oauth@example.com")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	// Security: OAuth users have NULL password_hash; it must come back empty,
	// not panic and not be some leaked default.
	if u.PasswordHash != "" {
		t.Errorf("expected empty password hash for OAuth user, got %q", u.PasswordHash)
	}
	if u.LastLoginAt != nil || u.LockedUntil != nil || u.PasswordChangedAt != nil {
		t.Error("nil timestamps should stay nil")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestAuthDB_GetUserByEmail_LockedAccount(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	now := time.Now().Truncate(time.Second)
	lockedUntil := now.Add(20 * time.Minute)
	mock.ExpectQuery(`FROM users\s+WHERE email = \$1`).
		WithArgs("locked@example.com").
		WillReturnRows(sqlmock.NewRows(authUserColumns).AddRow(
			"u-3", "locked@example.com", "$2a$04$x", "user",
			"L", "Locked", nil, true,
			false, false, false,
			now, 5, lockedUntil, now,
			now, now, false, "",
		))

	u, err := as.GetUserByEmail(context.Background(), "locked@example.com")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	// Security: a locked account must surface LockedUntil + failed count so
	// the caller can refuse login. We only verify the row is faithfully
	// reflected; the lock-enforcement decision lives in the login handler.
	if u.LockedUntil == nil || !u.LockedUntil.Equal(lockedUntil) {
		t.Errorf("locked_until not unwrapped: %v", u.LockedUntil)
	}
	if u.FailedAttempts != 5 {
		t.Errorf("failed_attempts = %d, want 5", u.FailedAttempts)
	}
}

// ===== GetUserByID =====

func TestAuthDB_GetUserByID_Happy(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM users\s+WHERE id = \$1`).
		WithArgs("u-9").
		WillReturnRows(sqlmock.NewRows(authUserColumns).AddRow(
			"u-9", "byid@example.com", "$2a$04$h", "user",
			"By", "Id", nil, true,
			false, false, false,
			nil, 0, nil, nil,
			now, now, true, "cn=byid,dc=example,dc=com",
		))

	u, err := as.GetUserByID(context.Background(), "u-9")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if u.ID != "u-9" || u.Email != "byid@example.com" {
		t.Errorf("wrong user: %+v", u)
	}
	// LDAP-sourced identity flags.
	if !u.LDAPSource || u.LDAPDN != "cn=byid,dc=example,dc=com" {
		t.Errorf("ldap fields wrong: source=%v dn=%q", u.LDAPSource, u.LDAPDN)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestAuthDB_GetUserByID_NotFound(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	mock.ExpectQuery(`FROM users\s+WHERE id = \$1`).
		WithArgs("nope").
		WillReturnError(sql.ErrNoRows)

	u, err := as.GetUserByID(context.Background(), "nope")
	if err == nil || u != nil {
		t.Fatalf("expected (nil, error) on not-found, got user=%v err=%v", u, err)
	}
	if err.Error() != "user not found" {
		t.Errorf("expected 'user not found', got %q", err.Error())
	}
}

func TestAuthDB_GetUserByID_DBError(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	mock.ExpectQuery(`FROM users\s+WHERE id = \$1`).
		WithArgs("u-err").
		WillReturnError(errors.New("connection reset"))

	u, err := as.GetUserByID(context.Background(), "u-err")
	if err == nil || u != nil {
		t.Fatalf("expected (nil, error) on db error, got user=%v err=%v", u, err)
	}
	// A generic DB error must NOT be flattened to "user not found".
	if err.Error() == "user not found" {
		t.Error("db error was misreported as not-found (could hide outages)")
	}
}

// ===== CreateUser =====

func TestAuthDB_CreateUser_Happy(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	now := time.Now().Truncate(time.Second)
	// The INSERT ... RETURNING created_at, updated_at. id/hash are generated
	// inside CreateUser, so we match on the static positional args we know.
	mock.ExpectQuery(`INSERT INTO users`).
		WithArgs(
			sqlmock.AnyArg(),  // generated user id
			"new@example.com", // email
			sqlmock.AnyArg(),  // bcrypt hash
			"admin",           // role
			"New",             // first
			"User",            // last
		).
		WillReturnRows(sqlmock.NewRows([]string{"created_at", "updated_at"}).AddRow(now, now))

	u, err := as.CreateUser(context.Background(), "new@example.com", "Sup3rSecret!", "admin", "New", "User")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if u.Email != "new@example.com" || u.Role != "admin" {
		t.Errorf("wrong user echoed back: %+v", u)
	}
	if u.ID == "" {
		t.Error("user id should be generated")
	}
	// Security: the stored hash must NOT equal the plaintext password.
	if u.PasswordHash == "Sup3rSecret!" || u.PasswordHash == "" {
		t.Errorf("password must be hashed, got %q", u.PasswordHash)
	}
	if !u.IsActive {
		t.Error("created user should be active")
	}
	if !u.CreatedAt.Equal(now) {
		t.Errorf("created_at not returned: %v", u.CreatedAt)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestAuthDB_CreateUser_InsertError(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	mock.ExpectQuery(`INSERT INTO users`).
		WillReturnError(errors.New("duplicate key value violates unique constraint"))

	u, err := as.CreateUser(context.Background(), "dup@example.com", "Sup3rSecret!", "user", "Dup", "User")
	if err == nil || u != nil {
		t.Fatalf("expected (nil, error) on insert failure, got user=%v err=%v", u, err)
	}
}

// ===== IncrementFailedAttempts =====

func TestAuthDB_IncrementFailedAttempts_PerUserScoped(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	// SQL: UPDATE users SET failed_attempts = failed_attempts + 1 ...
	//      WHERE id = $2 ; binds ($1=maxFailedAttempts, $2=userID).
	// Security assertion: the lockout/increment is scoped to the SINGLE user
	// id; $2 must be that user. The INTERVAL minutes is Sprintf-interpolated
	// (server config, not user input) so it appears in the query text.
	mock.ExpectExec(`UPDATE users\s+SET failed_attempts = failed_attempts \+ 1.*WHERE id = \$2`).
		WithArgs(5, "u-victim"). // maxFailedAttempts, userID
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := as.IncrementFailedAttempts(context.Background(), "u-victim"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestAuthDB_IncrementFailedAttempts_DBError(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	mock.ExpectExec(`UPDATE users\s+SET failed_attempts`).
		WithArgs(5, "u-x").
		WillReturnError(errors.New("deadlock detected"))

	if err := as.IncrementFailedAttempts(context.Background(), "u-x"); err == nil {
		t.Fatal("expected error to propagate on db failure")
	}
}

// ===== ResetFailedAttempts =====

func TestAuthDB_ResetFailedAttempts(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	// SQL: SET failed_attempts = 0, locked_until = NULL ... WHERE id = $1.
	// Security: a successful login must clear BOTH the counter and the lock.
	mock.ExpectExec(`UPDATE users\s+SET failed_attempts = 0, locked_until = NULL.*WHERE id = \$1`).
		WithArgs("u-ok").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := as.ResetFailedAttempts(context.Background(), "u-ok"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// ===== UpdateLastLogin =====

func TestAuthDB_UpdateLastLogin(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	mock.ExpectExec(`UPDATE users\s+SET last_login_at = CURRENT_TIMESTAMP.*WHERE id = \$1`).
		WithArgs("u-ll").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := as.UpdateLastLogin(context.Background(), "u-ll"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// ===== CreateSession =====

func TestAuthDB_CreateSession_ExistingTimeout(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	// 1) read user_settings.session_timeout (exists -> 60)
	mock.ExpectQuery(`SELECT us\.session_timeout\s+FROM user_settings us\s+WHERE us\.user_id = \$1`).
		WithArgs("u-s").
		WillReturnRows(sqlmock.NewRows([]string{"session_timeout"}).AddRow(int32(60)))
	// 2) INSERT INTO user_sessions (7 binds). IP is normalized via net.ParseIP.
	mock.ExpectExec(`INSERT INTO user_sessions`).
		WithArgs(
			"u-s",           // user_id
			"sess-tok",      // session_token
			"refresh-tok",   // refresh_token
			"203.0.113.7",   // ip_address (parsed+stringified)
			"Go-Test-Agent", // user_agent
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err := as.CreateSession(context.Background(), "u-s", "sess-id", "sess-tok",
		"refresh-tok", "203.0.113.7", "Go-Test-Agent")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestAuthDB_CreateSession_NoSettings_CreatesDefault(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	// 1) timeout lookup -> ErrNoRows triggers the default-settings creation.
	mock.ExpectQuery(`SELECT us\.session_timeout\s+FROM user_settings us\s+WHERE us\.user_id = \$1`).
		WithArgs("u-new").
		WillReturnError(sql.ErrNoRows)
	// 2) EnsureUserSettingsTimeout INSERT ... ON CONFLICT (default 30).
	mock.ExpectExec(`INSERT INTO user_settings`).
		WithArgs("u-new", 30).
		WillReturnResult(sqlmock.NewResult(1, 1))
	// 3) session insert. Bad IP string passes through unparsed.
	mock.ExpectExec(`INSERT INTO user_sessions`).
		WithArgs("u-new", "tok", "rtok", "not-an-ip", "UA", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err := as.CreateSession(context.Background(), "u-new", "sid", "tok", "rtok", "not-an-ip", "UA")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// ===== IsSessionValid =====

func TestAuthDB_IsSessionValid_Valid(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	// SQL guards: revoked = false AND expires_at > CURRENT_TIMESTAMP.
	mock.ExpectQuery(`SELECT COUNT\(\*\)\s+FROM user_sessions\s+WHERE \(id::text = \$1 OR session_token = \$1\)`).
		WithArgs("sess-1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	if !as.IsSessionValid(context.Background(), "sess-1") {
		t.Error("expected valid session to return true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestAuthDB_IsSessionValid_RevokedOrExpired_CountZero(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	// Revoked/expired rows are excluded by the WHERE -> COUNT = 0 -> invalid.
	mock.ExpectQuery(`SELECT COUNT\(\*\)\s+FROM user_sessions`).
		WithArgs("sess-dead").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	if as.IsSessionValid(context.Background(), "sess-dead") {
		t.Error("expected revoked/expired session (count 0) to be invalid")
	}
}

func TestAuthDB_IsSessionValid_DBError_FailsClosed(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)\s+FROM user_sessions`).
		WithArgs("sess-x").
		WillReturnError(errors.New("query timeout"))

	// Security: on DB error the function must fail CLOSED (return false),
	// never default to "valid".
	if as.IsSessionValid(context.Background(), "sess-x") {
		t.Error("DB error must fail closed (invalid), got valid")
	}
}

// ===== RevokeSession =====

func TestAuthDB_RevokeSession(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	// Must set revoked=true and be scoped to the id/token (has a WHERE).
	mock.ExpectExec(`UPDATE user_sessions\s+SET revoked = true.*WHERE id::text = \$1 OR session_token = \$1`).
		WithArgs("sess-r").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := as.RevokeSession(context.Background(), "sess-r"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// ===== RevokeAllUserSessions =====

func TestAuthDB_RevokeAllUserSessions(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	// Scoped WHERE user_id = $1 AND revoked = false (per-user, not global).
	mock.ExpectExec(`UPDATE user_sessions\s+SET revoked = true.*WHERE user_id = \$1 AND revoked = false`).
		WithArgs("u-all").
		WillReturnResult(sqlmock.NewResult(0, 3))

	if err := as.RevokeAllUserSessions(context.Background(), "u-all"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// ===== RefreshSession (invalid / expired refresh token) =====

func TestAuthDB_RefreshSession_InvalidToken(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	// Lookup honours revoked=false AND refresh_expires_at>now AND u.is_active.
	// A non-matching token -> ErrNoRows -> graceful failure response (NOT a
	// Go error, and crucially NOT Success=true).
	mock.ExpectQuery(`FROM user_sessions s\s+JOIN users u ON s\.user_id = u\.id\s+WHERE s\.refresh_token = \$1`).
		WithArgs("bad-refresh").
		WillReturnError(sql.ErrNoRows)

	resp, err := as.RefreshSession(context.Background(), "bad-refresh", "203.0.113.7", "UA")
	if err != nil {
		t.Fatalf("invalid refresh token should not return a Go error, got %v", err)
	}
	if resp == nil || resp.Success {
		t.Fatalf("expected unsuccessful response, got %+v", resp)
	}
	if resp.Token != "" || resp.RefreshToken != "" {
		t.Error("no tokens should be issued for an invalid refresh token")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestAuthDB_RefreshSession_DBError(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	mock.ExpectQuery(`FROM user_sessions s\s+JOIN users u`).
		WithArgs("rt").
		WillReturnError(errors.New("connection refused"))

	resp, err := as.RefreshSession(context.Background(), "rt", "203.0.113.7", "UA")
	// A genuine DB error (not ErrNoRows) propagates as a Go error.
	if err == nil {
		t.Fatal("expected db error to propagate")
	}
	if resp != nil {
		t.Errorf("expected nil response on db error, got %+v", resp)
	}
}

// ===== LogAuthEvent =====

func TestAuthDB_LogAuthEvent_FailureRecordsMessage(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	// On failure, the message is stored as error_message (success=false).
	mock.ExpectExec(`INSERT INTO auth_audit_log`).
		WithArgs("u-1", "u@example.com", "login", "203.0.113.7", "UA", false, "bad password").
		WillReturnResult(sqlmock.NewResult(1, 1))

	// LogAuthEvent swallows errors by design; we only assert the SQL shape.
	as.LogAuthEvent(context.Background(), "u-1", "u@example.com", "login",
		"203.0.113.7", "UA", false, "bad password")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestAuthDB_LogAuthEvent_SuccessEmptiesErrorMessage(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	// On success the error_message column is "" (the message is not leaked).
	mock.ExpectExec(`INSERT INTO auth_audit_log`).
		WithArgs("u-1", "u@example.com", "login", "203.0.113.7", "UA", true, "").
		WillReturnResult(sqlmock.NewResult(1, 1))

	as.LogAuthEvent(context.Background(), "u-1", "u@example.com", "login",
		"203.0.113.7", "UA", true, "Login OK")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// ===== CleanupExpiredSessions (auth_database_sessions.go) =====

func TestAuthDB_CleanupExpiredSessions(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	mock.ExpectExec(`DELETE FROM user_sessions\s+WHERE expires_at < CURRENT_TIMESTAMP`).
		WillReturnResult(sqlmock.NewResult(0, 4))

	if err := as.CleanupExpiredSessions(context.Background()); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestAuthDB_CleanupExpiredSessions_DBError(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	mock.ExpectExec(`DELETE FROM user_sessions`).
		WillReturnError(errors.New("table locked"))

	if err := as.CleanupExpiredSessions(context.Background()); err == nil {
		t.Fatal("expected error to propagate")
	}
}

// ===== GetUserSessions (auth_database_sessions.go) =====

func TestAuthDB_GetUserSessions(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	now := time.Now().Truncate(time.Second)
	cols := []string{"id", "ip_address", "user_agent", "created_at", "last_activity", "expires_at"}
	mock.ExpectQuery(`SELECT id, ip_address, user_agent, created_at, last_activity, expires_at\s+FROM user_sessions\s+WHERE user_id = \$1 AND revoked = false`).
		WithArgs("u-list").
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow("s1", "203.0.113.7", "UA1", now, now, now.Add(time.Hour)).
			AddRow("s2", nil, nil, now, now, now.Add(time.Hour)))

	sessions, err := as.GetUserSessions(context.Background(), "u-list")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(sessions) != 2 {
		t.Fatalf("expected 2 sessions, got %d", len(sessions))
	}
	if sessions[0]["id"] != "s1" || sessions[0]["ip_address"] != "203.0.113.7" {
		t.Errorf("first session wrong: %+v", sessions[0])
	}
	// NULL ip/user_agent must come back as empty strings, not panic.
	if sessions[1]["ip_address"] != "" || sessions[1]["user_agent"] != "" {
		t.Errorf("null fields should unwrap to empty: %+v", sessions[1])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestAuthDB_GetUserSessions_QueryError(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	mock.ExpectQuery(`FROM user_sessions\s+WHERE user_id = \$1`).
		WithArgs("u-err").
		WillReturnError(errors.New("boom"))

	sessions, err := as.GetUserSessions(context.Background(), "u-err")
	if err == nil || sessions != nil {
		t.Fatalf("expected (nil, error), got sessions=%v err=%v", sessions, err)
	}
}

// ===== UpdateSessionActivity (auth_database_sessions.go) =====

func TestAuthDB_UpdateSessionActivity_Touched(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	// Guards: only touch non-expired sessions (expires_at > CURRENT_TIMESTAMP).
	mock.ExpectExec(`UPDATE user_sessions\s+SET last_activity = CURRENT_TIMESTAMP\s+WHERE \(id::text = \$1 OR session_token = \$1\) AND expires_at > CURRENT_TIMESTAMP`).
		WithArgs("s-touch").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := as.UpdateSessionActivity(context.Background(), "s-touch"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestAuthDB_UpdateSessionActivity_NoRows_NotAnError(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	// Session missing/expired -> 0 rows -> silently succeeds (by design).
	mock.ExpectExec(`UPDATE user_sessions\s+SET last_activity`).
		WithArgs("s-gone").
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := as.UpdateSessionActivity(context.Background(), "s-gone"); err != nil {
		t.Errorf("0 rows affected should not be an error, got %v", err)
	}
}

func TestAuthDB_UpdateSessionActivity_DBError(t *testing.T) {
	t.Parallel()
	as, mock := newAuthServiceForDBTest(t)
	mock.ExpectExec(`UPDATE user_sessions\s+SET last_activity`).
		WithArgs("s-x").
		WillReturnError(errors.New("write fail"))

	if err := as.UpdateSessionActivity(context.Background(), "s-x"); err == nil {
		t.Fatal("expected db error to propagate")
	}
}
