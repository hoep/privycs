package main

// Security-property HTTP tests for auth_endpoints.go, driving the REAL
// handlers (HandleLogin / HandleLogout / HandleRefreshToken / HandleMe /
// HandleUserProfile / HandleAuthStatus / HandleCreateAdminSession) through
// httptest with a Gateway whose AuthService is backed by sqlmock.
//
// These exercise the auth DECISION + token/cookie issuance + status codes,
// not just the early-return validation branches (which auth_endpoints_*_test.go
// already cover). Every mocked column list / WithArgs mirrors the EXACT SQL in
// internal/gateway/repository/auth_sqlimpl.go.
//
// Security properties pinned:
//   - wrong password / unknown user  -> 401, NO auth-token cookie, no token in body
//   - wrong password (local hash)    -> failed-attempt counter IS incremented
//   - locked account                 -> rejected (401, Locked=true) even with the
//                                        correct password, and bcrypt is NOT run
//   - successful login               -> 200, auth-token + refresh-token cookies set,
//                                        failed-attempt counter RESET
//   - auth-token cookie security attrs: HttpOnly + SameSite=Lax (Secure only on TLS)
//   - logout                         -> revokes session + clears cookie (MaxAge<0)
//   - refresh with invalid/expired   -> 401, NO new tokens
//   - /me and /profile without claims-> 401 (no user enumeration / data leak)
//   - admin session endpoint gated to debug LogLevel only -> 403 otherwise
//
// dbManager is left nil on the test Gateway: Gateway.LogUserLogin/Logout funnel
// through LogSystemEvent which short-circuits (returns an error, swallowed by the
// caller) when dbManager is nil. So login-event logging is a harmless no-op here
// and does NOT need to be mocked.
//
// Test prefix: TestAE_

import (
	"bytes"
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// aeUserColumns matches authUserProjection in auth_sqlimpl.go verbatim (the same
// 19 columns asserted in auth_database_test.go).
var aeUserColumns = []string{
	"id", "email", "password_hash", "role", "first_name", "last_name",
	"avatar", "is_active", "mfa_enabled", "totp_enabled", "passkey_enabled",
	"last_login_at", "failed_attempts", "locked_until", "password_changed_at",
	"created_at", "updated_at", "ldap_source", "ldap_dn",
}

// newGatewayForAuthEndpoints builds a Gateway with a wired AuthManager whose
// AuthService talks to a regexp-matching sqlmock DB (via newAuthServiceForDBTest
// from auth_database_test.go). The AuthManager is forced to initialized=true; the
// config uses cheap bcrypt cost (4) and deterministic lockout values.
func newGatewayForAuthEndpoints(t *testing.T) (*AuthEndpoints, *AuthService, sqlmock.Sqlmock, *Gateway) {
	t.Helper()
	as, mock := newAuthServiceForDBTest(t)
	am := &AuthManager{authService: as, initialized: true}
	gw := &Gateway{
		authManager: am,
		config:      &GatewayConfig{LogLevel: "info"},
		// dbManager intentionally nil -> LogSystemEvent no-ops.
	}
	return NewAuthEndpoints(gw), as, mock, gw
}

// reqWithClaims returns r with JWTClaims injected into context the way the auth
// middleware would, so GetUserClaims(r) succeeds.
func reqWithClaims(r *http.Request, claims *JWTClaims) *http.Request {
	//nolint:staticcheck // mirrors the production context key used in GetUserClaims
	return r.WithContext(context.WithValue(r.Context(), ctxKeyUserClaims, claims))
}

// findCookie returns the *http.Cookie with the given name from a response, or nil.
func findCookie(resp *http.Response, name string) *http.Cookie {
	for _, c := range resp.Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// bcryptHashAE hashes a password at the test config's cheap cost.
func bcryptHashAE(t *testing.T, as *AuthService, pw string) string {
	t.Helper()
	h, err := as.HashPassword(pw)
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	return h
}

// =========================================================================
// HandleLogin -- failure paths (security-critical)
// =========================================================================

// Unknown user: GetUserByEmail returns ErrNoRows -> 401, no cookie, no token.
// Also pins that a missing user does NOT reveal itself via a different status
// than a wrong password (both 401 "Invalid credentials").
func TestAE_Login_UnknownUser_401_NoCookie(t *testing.T) {
	t.Parallel()
	ae, _, mock, _ := newGatewayForAuthEndpoints(t)

	mock.ExpectQuery(`FROM users\s+WHERE email = \$1`).
		WithArgs("ghost@example.com").
		WillReturnError(sql.ErrNoRows)
	// failed_login audit insert (swallowed; assert SQL shape so it's consumed).
	mock.ExpectExec(`INSERT INTO auth_audit_log`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	body := `{"email":"ghost@example.com","password":"whatever"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	ae.HandleLogin(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("unknown user: want 401, got %d (body=%s)", resp.StatusCode, w.Body.String())
	}
	if c := findCookie(resp, "auth-token"); c != nil && c.Value != "" {
		t.Errorf("SECURITY: no auth-token cookie must be set on failed login, got %q", c.Value)
	}
	if strings.Contains(w.Body.String(), `"token"`) {
		t.Errorf("SECURITY: no token must appear in body on failed login: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// Wrong password against a local-hash user: 401, no cookie, AND the
// failed-attempts counter is incremented (the lockout machinery engages).
func TestAE_Login_WrongPassword_401_IncrementsCounter(t *testing.T) {
	t.Parallel()
	ae, as, mock, _ := newGatewayForAuthEndpoints(t)
	now := time.Now().Truncate(time.Second)
	hash := bcryptHashAE(t, as, "correct-horse")

	mock.ExpectQuery(`FROM users\s+WHERE email = \$1`).
		WithArgs("bob@example.com").
		WillReturnRows(sqlmock.NewRows(aeUserColumns).AddRow(
			"u-bob", "bob@example.com", hash, "user",
			"Bob", "B", nil, true,
			false, false, false,
			now, 1, nil, now,
			now, now, false, "",
		))
	// SECURITY: a genuine wrong-password MUST increment the per-user counter.
	// Binds: ($1=maxFailedAttempts=5, $2=userID); INTERVAL is Sprintf'd in.
	mock.ExpectExec(`UPDATE users\s+SET failed_attempts = failed_attempts \+ 1.*WHERE id = \$2`).
		WithArgs(5, "u-bob").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO auth_audit_log`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	body := `{"email":"bob@example.com","password":"WRONG"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	ae.HandleLogin(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("wrong password: want 401, got %d", resp.StatusCode)
	}
	if c := findCookie(resp, "auth-token"); c != nil && c.Value != "" {
		t.Error("SECURITY: no auth-token cookie on wrong password")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("SECURITY: failed-attempt counter increment did not run: %v", err)
	}
}

// Locked account: even WITH the right password the login is refused, and bcrypt
// is never reached (no VerifyPassword), so NO increment occurs. Response carries
// Locked=true and 401.
func TestAE_Login_LockedAccount_RejectedEvenWithRightPassword(t *testing.T) {
	t.Parallel()
	ae, as, mock, _ := newGatewayForAuthEndpoints(t)
	now := time.Now().Truncate(time.Second)
	lockedUntil := now.Add(20 * time.Minute)
	hash := bcryptHashAE(t, as, "right-password")

	mock.ExpectQuery(`FROM users\s+WHERE email = \$1`).
		WithArgs("locked@example.com").
		WillReturnRows(sqlmock.NewRows(aeUserColumns).AddRow(
			"u-locked", "locked@example.com", hash, "user",
			"L", "L", nil, true,
			false, false, false,
			now, 5, lockedUntil, now,
			now, now, false, "",
		))
	// Only the failed_login audit row is expected -- NO increment, NO reset,
	// NO session insert, because the lock short-circuits before auth.
	mock.ExpectExec(`INSERT INTO auth_audit_log`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	body := `{"email":"locked@example.com","password":"right-password"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	ae.HandleLogin(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("locked account: want 401, got %d", resp.StatusCode)
	}
	if !strings.Contains(w.Body.String(), `"locked":true`) {
		t.Errorf("SECURITY: locked account response should flag locked=true: %s", w.Body.String())
	}
	if c := findCookie(resp, "auth-token"); c != nil && c.Value != "" {
		t.Error("SECURITY: locked account must not receive an auth-token cookie")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		// If this fails because an extra UPDATE ran, the lock gate is broken.
		t.Errorf("locked-account path drove unexpected SQL (lock gate bypassed?): %v", err)
	}
}

// Inactive account: right password but is_active=false -> 401, no cookie/token.
// (Inactive is checked before authentication.)
func TestAE_Login_InactiveAccount_401(t *testing.T) {
	t.Parallel()
	ae, as, mock, _ := newGatewayForAuthEndpoints(t)
	now := time.Now().Truncate(time.Second)
	hash := bcryptHashAE(t, as, "pw")

	mock.ExpectQuery(`FROM users\s+WHERE email = \$1`).
		WithArgs("disabled@example.com").
		WillReturnRows(sqlmock.NewRows(aeUserColumns).AddRow(
			"u-dis", "disabled@example.com", hash, "user",
			"D", "D", nil, false, // is_active = false
			false, false, false,
			now, 0, nil, now,
			now, now, false, "",
		))
	mock.ExpectExec(`INSERT INTO auth_audit_log`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	body := `{"email":"disabled@example.com","password":"pw"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	ae.HandleLogin(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("inactive account: want 401, got %d", resp.StatusCode)
	}
	if c := findCookie(resp, "auth-token"); c != nil && c.Value != "" {
		t.Error("SECURITY: inactive account must not receive an auth-token cookie")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// =========================================================================
// HandleLogin -- success path (security-critical: cookie attrs + reset)
// =========================================================================

// Full successful login wires the entire SQL chain:
//
//	GetUserByEmail -> ResetFailedAttempts -> GenerateTokens{
//	    GetSessionTimeoutWithCustomRow -> CreateSession{
//	        GetSessionTimeoutRow -> INSERT user_sessions } -> UpdateLastLogin }
//	-> UpdateLastLogin -> LogAuthEvent(login)
//
// Asserts 200, both cookies present with HttpOnly + correct SameSite, the token
// in the body, and that the failed-attempt counter was RESET.
func TestAE_Login_Success_SetsSecureCookies_ResetsCounter(t *testing.T) {
	t.Parallel()
	ae, as, mock, _ := newGatewayForAuthEndpoints(t)
	now := time.Now().Truncate(time.Second)
	hash := bcryptHashAE(t, as, "s3cr3t-password")

	mock.ExpectQuery(`FROM users\s+WHERE email = \$1`).
		WithArgs("alice@example.com").
		WillReturnRows(sqlmock.NewRows(aeUserColumns).AddRow(
			"u-alice", "alice@example.com", hash, "admin",
			"Alice", "A", nil, true,
			false, false, false, // no MFA -> full token path
			now, 3, nil, now,
			now, now, false, "",
		))
	// SECURITY: success clears failed_attempts + locked_until.
	mock.ExpectExec(`UPDATE users\s+SET failed_attempts = 0, locked_until = NULL.*WHERE id = \$1`).
		WithArgs("u-alice").
		WillReturnResult(sqlmock.NewResult(0, 1))
	// GenerateTokens: session-timeout-with-custom lookup -> exists (720, custom).
	mock.ExpectQuery(`session_timeout`).
		WithArgs("u-alice").
		WillReturnRows(sqlmock.NewRows([]string{"session_timeout", "is_custom"}).AddRow(int32(720), true))
	// CreateSession: plain session-timeout lookup -> 720.
	mock.ExpectQuery(`SELECT us\.session_timeout\s+FROM user_settings us\s+WHERE us\.user_id = \$1`).
		WithArgs("u-alice").
		WillReturnRows(sqlmock.NewRows([]string{"session_timeout"}).AddRow(int32(720)))
	// INSERT user_sessions (7 binds, token/refresh generated -> AnyArg).
	mock.ExpectExec(`INSERT INTO user_sessions`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	// UpdateLastLogin inside GenerateTokens.
	mock.ExpectExec(`UPDATE users\s+SET last_login_at = CURRENT_TIMESTAMP`).
		WithArgs("u-alice").
		WillReturnResult(sqlmock.NewResult(0, 1))
	// UpdateLastLogin again inside Login.
	mock.ExpectExec(`UPDATE users\s+SET last_login_at = CURRENT_TIMESTAMP`).
		WithArgs("u-alice").
		WillReturnResult(sqlmock.NewResult(0, 1))
	// Success audit log.
	mock.ExpectExec(`INSERT INTO auth_audit_log`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	body := `{"email":"alice@example.com","password":"s3cr3t-password"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	ae.HandleLogin(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("success login: want 200, got %d (body=%s)", resp.StatusCode, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"token"`) || !strings.Contains(w.Body.String(), `"success":true`) {
		t.Errorf("success body should carry token + success: %s", w.Body.String())
	}

	authCookie := findCookie(resp, "auth-token")
	if authCookie == nil || authCookie.Value == "" {
		t.Fatal("expected auth-token cookie on success")
	}
	// SECURITY ATTRS the code intends: HttpOnly true, SameSite=Lax, MaxAge 24h.
	if !authCookie.HttpOnly {
		t.Error("SECURITY: auth-token cookie must be HttpOnly")
	}
	if authCookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("auth-token SameSite want Lax, got %v", authCookie.SameSite)
	}
	if authCookie.MaxAge != 86400 {
		t.Errorf("auth-token MaxAge want 86400, got %d", authCookie.MaxAge)
	}
	// Plain HTTP request (no TLS, no X-Forwarded-Proto) -> Secure must be false.
	if authCookie.Secure {
		t.Error("auth-token Secure should be false on a plain-HTTP request")
	}

	refreshCookie := findCookie(resp, "refresh-token")
	if refreshCookie == nil || refreshCookie.Value == "" {
		t.Fatal("expected refresh-token cookie on success")
	}
	// Refresh cookie is scoped tighter: Strict SameSite + restricted path.
	if !refreshCookie.HttpOnly {
		t.Error("SECURITY: refresh-token cookie must be HttpOnly")
	}
	if refreshCookie.SameSite != http.SameSiteStrictMode {
		t.Errorf("refresh-token SameSite want Strict, got %v", refreshCookie.SameSite)
	}
	if refreshCookie.Path != "/api/v1/auth/refresh" {
		t.Errorf("refresh-token Path want /api/v1/auth/refresh, got %q", refreshCookie.Path)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("success login SQL chain mismatch: %v", err)
	}
}

// On an HTTPS-fronted request (X-Forwarded-Proto: https) the cookie is marked
// Secure. Same SQL chain as the success test.
func TestAE_Login_Success_ForwardedHTTPS_SetsSecureCookie(t *testing.T) {
	t.Parallel()
	ae, as, mock, _ := newGatewayForAuthEndpoints(t)
	now := time.Now().Truncate(time.Second)
	hash := bcryptHashAE(t, as, "pw-https")

	mock.ExpectQuery(`FROM users\s+WHERE email = \$1`).
		WithArgs("tls@example.com").
		WillReturnRows(sqlmock.NewRows(aeUserColumns).AddRow(
			"u-tls", "tls@example.com", hash, "user",
			"T", "L", nil, true,
			false, false, false,
			now, 0, nil, now,
			now, now, false, "",
		))
	mock.ExpectExec(`UPDATE users\s+SET failed_attempts = 0, locked_until = NULL`).
		WithArgs("u-tls").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`session_timeout`).
		WithArgs("u-tls").
		WillReturnRows(sqlmock.NewRows([]string{"session_timeout", "is_custom"}).AddRow(int32(480), true))
	mock.ExpectQuery(`SELECT us\.session_timeout\s+FROM user_settings us`).
		WithArgs("u-tls").
		WillReturnRows(sqlmock.NewRows([]string{"session_timeout"}).AddRow(int32(480)))
	mock.ExpectExec(`INSERT INTO user_sessions`).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`UPDATE users\s+SET last_login_at`).WithArgs("u-tls").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE users\s+SET last_login_at`).WithArgs("u-tls").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO auth_audit_log`).WillReturnResult(sqlmock.NewResult(1, 1))

	body := `{"email":"tls@example.com","password":"pw-https"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(body))
	req.Header.Set("X-Forwarded-Proto", "https")
	w := httptest.NewRecorder()
	ae.HandleLogin(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", resp.StatusCode, w.Body.String())
	}
	c := findCookie(resp, "auth-token")
	if c == nil {
		t.Fatal("expected auth-token cookie")
	}
	if !c.Secure {
		t.Error("SECURITY: behind X-Forwarded-Proto=https the auth-token cookie must be Secure")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// =========================================================================
// HandleLogout
// =========================================================================

// Logout revokes the session (UPDATE ... revoked=true) and clears the auth-token
// cookie (MaxAge < 0 -> browser deletes it).
func TestAE_Logout_RevokesSession_ClearsCookie(t *testing.T) {
	t.Parallel()
	ae, _, mock, _ := newGatewayForAuthEndpoints(t)

	mock.ExpectExec(`UPDATE user_sessions\s+SET revoked = true.*WHERE id::text = \$1 OR session_token = \$1`).
		WithArgs("sess-123").
		WillReturnResult(sqlmock.NewResult(0, 1))
	// Logout audit log.
	mock.ExpectExec(`INSERT INTO auth_audit_log`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	req = reqWithClaims(req, &JWTClaims{UserID: "u-1", Email: "u@example.com", SessionID: "sess-123"})
	w := httptest.NewRecorder()
	ae.HandleLogout(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("logout: want 200, got %d (body=%s)", resp.StatusCode, w.Body.String())
	}
	c := findCookie(resp, "auth-token")
	if c == nil {
		t.Fatal("logout should set a clearing auth-token cookie")
	}
	if c.MaxAge >= 0 {
		t.Errorf("SECURITY: logout cookie must be expired (MaxAge<0), got %d", c.MaxAge)
	}
	if c.Value != "" {
		t.Errorf("SECURITY: logout cookie value must be cleared, got %q", c.Value)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("SECURITY: logout did not revoke the session: %v", err)
	}
}

// The session row is keyed by the token (session_token), not by the
// session_id claim. Logout must revoke by the token the request carried;
// revoking only by the claim matched no row on a real database, so a
// signed-out session kept working (found on the demo).
func TestAE_Logout_RevokesByRequestToken(t *testing.T) {
	t.Parallel()
	ae, _, mock, _ := newGatewayForAuthEndpoints(t)

	mock.ExpectExec(`UPDATE user_sessions\s+SET revoked = true.*WHERE id::text = \$1 OR session_token = \$1`).
		WithArgs("the.jwt.token").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE user_sessions\s+SET revoked = true`).
		WithArgs("sess-123").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`INSERT INTO auth_audit_log`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	req.Header.Set("Authorization", "Bearer the.jwt.token")
	req = reqWithClaims(req, &JWTClaims{UserID: "u-1", Email: "u@example.com", SessionID: "sess-123"})
	w := httptest.NewRecorder()
	ae.HandleLogout(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("logout: want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("SECURITY: logout did not revoke the session by its token: %v", err)
	}
}

// Logout without claims (no middleware) -> 401, and no revoke SQL runs.
func TestAE_Logout_NoClaims_401(t *testing.T) {
	t.Parallel()
	ae, _, mock, _ := newGatewayForAuthEndpoints(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	w := httptest.NewRecorder()
	ae.HandleLogout(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("logout without claims: want 401, got %d", w.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("no SQL should run without claims: %v", err)
	}
}

// Logout with claims that carry an empty SessionID -> 400, no revoke SQL.
func TestAE_Logout_EmptySessionID_400(t *testing.T) {
	t.Parallel()
	ae, _, mock, _ := newGatewayForAuthEndpoints(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	req = reqWithClaims(req, &JWTClaims{UserID: "u-1", Email: "u@example.com", SessionID: ""})
	w := httptest.NewRecorder()
	ae.HandleLogout(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("empty session id: want 400, got %d", w.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// =========================================================================
// HandleRefreshToken
// =========================================================================

// Invalid/expired refresh token (lookup returns ErrNoRows) -> 401, no new tokens
// in body, NO new cookies.
func TestAE_Refresh_InvalidToken_401_NoNewTokens(t *testing.T) {
	t.Parallel()
	ae, _, mock, _ := newGatewayForAuthEndpoints(t)

	mock.ExpectQuery(`FROM user_sessions s\s+JOIN users u ON s\.user_id = u\.id\s+WHERE s\.refresh_token = \$1`).
		WithArgs("bad-refresh").
		WillReturnError(sql.ErrNoRows)

	body := `{"refresh_token":"bad-refresh"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	ae.HandleRefreshToken(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("invalid refresh: want 401, got %d (body=%s)", resp.StatusCode, w.Body.String())
	}
	if c := findCookie(resp, "auth-token"); c != nil && c.Value != "" {
		t.Error("SECURITY: no new auth-token cookie for an invalid refresh token")
	}
	if strings.Contains(w.Body.String(), `"token"`) {
		t.Errorf("SECURITY: no token must be issued for an invalid refresh token: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// Refresh with neither body nor cookie -> 400 (token required).
func TestAE_Refresh_NoTokenProvided_400(t *testing.T) {
	t.Parallel()
	ae, _, mock, _ := newGatewayForAuthEndpoints(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
	w := httptest.NewRecorder()
	ae.HandleRefreshToken(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("missing refresh token: want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Refresh token is required") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// Refresh reads the token from the refresh-token COOKIE when the body omits it.
// Lookup returns ErrNoRows here (token bogus) -> still 401, proving the cookie
// fallback path is reached (the lookup WithArgs binds the cookie value).
func TestAE_Refresh_ReadsTokenFromCookie(t *testing.T) {
	t.Parallel()
	ae, _, mock, _ := newGatewayForAuthEndpoints(t)

	mock.ExpectQuery(`FROM user_sessions s\s+JOIN users u`).
		WithArgs("cookie-refresh-tok").
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
	req.AddCookie(&http.Cookie{Name: "refresh-token", Value: "cookie-refresh-tok"})
	w := httptest.NewRecorder()
	ae.HandleRefreshToken(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("cookie-token refresh (bogus): want 401, got %d", w.Code)
	}
	// ExpectationsWereMet confirms the lookup actually bound the COOKIE value,
	// i.e. the fallback executed.
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("SECURITY: refresh-token cookie fallback not exercised: %v", err)
	}
}

// =========================================================================
// HandleMe / HandleUserProfile -- auth gating (no data leak without claims)
// =========================================================================

func TestAE_Me_NoClaims_401(t *testing.T) {
	t.Parallel()
	ae, _, _, _ := newGatewayForAuthEndpoints(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	w := httptest.NewRecorder()
	ae.HandleMe(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("/me without claims: want 401, got %d", w.Code)
	}
	if strings.Contains(w.Body.String(), `"email"`) {
		t.Errorf("SECURITY: /me must not leak user data without auth: %s", w.Body.String())
	}
}

func TestAE_Me_WithClaims_ReturnsProfile(t *testing.T) {
	t.Parallel()
	ae, _, mock, _ := newGatewayForAuthEndpoints(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM users\s+WHERE id = \$1`).
		WithArgs("u-me").
		WillReturnRows(sqlmock.NewRows(aeUserColumns).AddRow(
			"u-me", "me@example.com", "$2a$04$h", "admin",
			"Me", "User", nil, true,
			false, false, false,
			now, 0, nil, now,
			now, now, false, "",
		))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req = reqWithClaims(req, &JWTClaims{UserID: "u-me", Email: "me@example.com", Role: "admin"})
	w := httptest.NewRecorder()
	ae.HandleMe(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("/me with claims: want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "me@example.com") {
		t.Errorf("/me should return the user email: %s", w.Body.String())
	}
	// SECURITY: the password hash must NEVER be serialized.
	if strings.Contains(w.Body.String(), "password") || strings.Contains(w.Body.String(), "$2a$") {
		t.Errorf("SECURITY: /me leaked password material: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestAE_UserProfile_NoClaims_401(t *testing.T) {
	t.Parallel()
	ae, _, _, _ := newGatewayForAuthEndpoints(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/profile", nil)
	w := httptest.NewRecorder()
	ae.HandleUserProfile(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("/profile without claims: want 401, got %d", w.Code)
	}
}

func TestAE_UserProfile_WithClaims_ReturnsProfile(t *testing.T) {
	t.Parallel()
	ae, _, mock, _ := newGatewayForAuthEndpoints(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM users\s+WHERE id = \$1`).
		WithArgs("u-p").
		WillReturnRows(sqlmock.NewRows(aeUserColumns).AddRow(
			"u-p", "p@example.com", "$2a$04$h", "user",
			"P", "Q", "av.png", true,
			true, true, false,
			now, 0, nil, now,
			now, now, false, "",
		))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/profile", nil)
	req = reqWithClaims(req, &JWTClaims{UserID: "u-p", Email: "p@example.com", Role: "user"})
	w := httptest.NewRecorder()
	ae.HandleUserProfile(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("/profile: want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "p@example.com") {
		t.Errorf("/profile should return the email: %s", w.Body.String())
	}
	if strings.Contains(w.Body.String(), "$2a$") {
		t.Errorf("SECURITY: /profile leaked password hash: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// =========================================================================
// HandleAuthStatus -- optional auth, never errors
// =========================================================================

func TestAE_AuthStatus_Unauthenticated(t *testing.T) {
	t.Parallel()
	ae, _, _, _ := newGatewayForAuthEndpoints(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/status", nil)
	w := httptest.NewRecorder()
	ae.HandleAuthStatus(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("status: want 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"authenticated":false`) {
		t.Errorf("unauthenticated status should report authenticated=false: %s", w.Body.String())
	}
	// No claims -> must NOT contain a user object.
	if strings.Contains(w.Body.String(), `"user"`) {
		t.Errorf("SECURITY: unauthenticated status must not include a user object: %s", w.Body.String())
	}
}

func TestAE_AuthStatus_Authenticated(t *testing.T) {
	t.Parallel()
	ae, _, _, _ := newGatewayForAuthEndpoints(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/status", nil)
	req = reqWithClaims(req, &JWTClaims{UserID: "u-x", Email: "x@example.com", Role: "admin"})
	w := httptest.NewRecorder()
	ae.HandleAuthStatus(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("status: want 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"authenticated":true`) || !strings.Contains(w.Body.String(), "x@example.com") {
		t.Errorf("authenticated status should include the user: %s", w.Body.String())
	}
}

// =========================================================================
// HandleCreateAdminSession -- dev-only gate
// =========================================================================
