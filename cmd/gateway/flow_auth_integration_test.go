//go:build integration

package main

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

// TestFlowAuth drives the user-authentication critical flow end-to-end against a
// REAL PostgreSQL container (no sqlmock):
//
//  1. SEED USER  -- AuthService.CreateUser hashes the password with the real
//     bcrypt cost and INSERTs a row into the users table exactly the way the
//     production code expects (RETURNING created_at, updated_at).
//  2. LOGIN      -- AuthService.Login looks the user up by email, verifies the
//     bcrypt password, issues a signed HS256 JWT + opaque refresh token, and
//     writes a real user_sessions row + a success row to auth_audit_log.
//  3. VALIDATE   -- the issued access token is checked two ways against the real
//     DB: (a) it parses + verifies cryptographically with the real config secret
//     (HS256 signature, issuer, claims), and (b) the live session-validity check
//     (IsSessionValid -> user_sessions) accepts it. NOTE: production persists the
//     JWT itself in user_sessions.session_token (GenerateTokens passes the signed
//     token, not the random JWTClaims.SessionID, into CreateSession), and
//     IsSessionValidRow matches on `session_token = $1`. So the DB-backed session
//     check is exercised by handing it the JWT. See the comment at step 3b.
//  4. REFRESH    -- AuthService.RefreshSession exchanges the refresh token for a
//     fresh access token, revoking the old session and creating a new one; the
//     new access token must itself validate.
//  5. NEGATIVE   -- a wrong password is rejected (Success=false), the failed
//     attempt is recorded in auth_audit_log, and no extra session is written.
//
// Everything below the harness is the real handler/service/repository code; the
// only mock-free external dependency is the container DB wired by
// newIntegrationGateway.
func TestFlowAuth(t *testing.T) {
	g, db := newIntegrationGateway(t)
	ctx := context.Background()

	// AuthService reaches the database solely through getDB(); wire it to the
	// live container handle. A 32+ char secret keeps HS256 signing realistic.
	cfg := &AuthConfig{
		JWTSecret:          "integration-flow-auth-secret-key-0123456789",
		TokenExpiry:        24 * time.Hour,
		RefreshTokenExpiry: 7 * 24 * time.Hour,
		BcryptCost:         10, // production default is 12; 10 keeps the test fast, still real bcrypt
		MaxFailedAttempts:  5,
		LockoutDuration:    30 * time.Minute,
		PasswordMinLength:  8,
	}
	as := NewAuthService(g.dbManager.GetDB, cfg)

	const (
		email     = "flow-auth@integration.test"
		password  = "Sup3rSecret!pw"
		ipAddress = "203.0.113.7"
		userAgent = "flow-auth-integration/1.0"
	)

	// ---- Step 1: seed a real user (real bcrypt hash, real INSERT) ------------
	seeded, err := as.CreateUser(ctx, email, password, "admin", "Flow", "Auth")
	if err != nil {
		t.Fatalf("CreateUser (seed): %v", err)
	}
	if seeded.ID == "" {
		t.Fatalf("seeded user missing id: %+v", seeded)
	}

	// Sanity: the row really landed and the stored hash is a bcrypt hash that
	// verifies the plaintext (i.e. it is NOT the plaintext).
	var dbHash string
	var dbActive bool
	if err := db.QueryRowContext(ctx,
		`SELECT password_hash, is_active FROM users WHERE id = $1`, seeded.ID,
	).Scan(&dbHash, &dbActive); err != nil {
		t.Fatalf("read seeded user from DB: %v", err)
	}
	if dbHash == password {
		t.Fatal("password stored in plaintext -- bcrypt hashing did not happen")
	}
	if !dbActive {
		t.Fatal("seeded user should be active")
	}
	if err := as.VerifyPassword(dbHash, password); err != nil {
		t.Fatalf("stored hash does not verify the seed password: %v", err)
	}

	// ---- Step 2: real Login -> issue JWT + refresh token + session row ------
	loginResp, err := as.Login(ctx, LoginRequest{Email: email, Password: password}, ipAddress, userAgent)
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if !loginResp.Success {
		t.Fatalf("Login should succeed for valid credentials: %+v", loginResp)
	}
	if loginResp.Token == "" || loginResp.RefreshToken == "" {
		t.Fatalf("Login response missing token/refresh_token: %+v", loginResp)
	}
	if loginResp.RequiresMFA {
		t.Fatal("seeded user has no MFA; Login should not require MFA")
	}

	// A real, unrevoked session row was written for this user.
	var sessionCount int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM user_sessions WHERE user_id = $1 AND revoked = false`, seeded.ID,
	).Scan(&sessionCount); err != nil {
		t.Fatalf("count sessions after login: %v", err)
	}
	if sessionCount != 1 {
		t.Fatalf("expected exactly 1 active session after login, got %d", sessionCount)
	}

	// A success audit row was written for the login.
	if got := countAuditRows(t, db, seeded.ID, "login", true); got != 1 {
		t.Fatalf("expected 1 successful 'login' audit row, got %d", got)
	}

	// ---- Step 3a: the issued JWT verifies cryptographically -----------------
	// Parse with the real config secret -- same code ValidateToken runs before
	// the session check -- and assert the signed claims round-trip from login.
	claims, err := parseLoginJWT(t, as, loginResp.Token)
	if err != nil {
		t.Fatalf("parse issued JWT with real secret: %v", err)
	}
	if claims.UserID != seeded.ID {
		t.Fatalf("token UserID: expected %q, got %q", seeded.ID, claims.UserID)
	}
	if claims.Email != email {
		t.Fatalf("token Email: expected %q, got %q", email, claims.Email)
	}
	if claims.Role != "admin" {
		t.Fatalf("token Role: expected %q, got %q", "admin", claims.Role)
	}
	if claims.SessionID == "" {
		t.Fatal("token SessionID empty -- session binding is missing")
	}

	// ---- Step 3b: the live DB-backed session check accepts the issued token -
	// IsSessionValid runs `... WHERE (id::text = $1 OR session_token = $1) AND
	// revoked = false AND expires_at > NOW()` against the real user_sessions row
	// written during login. Production stores the JWT itself as session_token
	// (GenerateTokens -> CreateSession(..., tokenString, ...)), so the issued
	// access token is the value that matches.
	if !as.IsSessionValid(ctx, loginResp.Token) {
		t.Fatal("IsSessionValid rejected the freshly issued access token against the real session row")
	}
	// A random/unknown identifier is correctly rejected by the same real query.
	if as.IsSessionValid(ctx, "not-a-real-session-token") {
		t.Fatal("IsSessionValid accepted an unknown session identifier")
	}

	// ---- Step 3c: the full production ValidateToken accepts its own freshly
	// issued token against the real DB. Regression guard for the fix: ValidateToken
	// used to look the session up by the never-persisted random claims.SessionID
	// instead of the token string, so it rejected every freshly minted token with
	// "session is invalid or expired" against a real DB (sqlmock hid it). It now
	// validates by the token, consistent with how the session is keyed. ----
	vtClaims, err := as.ValidateToken(ctx, loginResp.Token)
	if err != nil {
		t.Fatalf("ValidateToken rejected its own freshly issued token: %v", err)
	}
	if vtClaims.UserID != seeded.ID || vtClaims.Email != email {
		t.Fatalf("ValidateToken claims mismatch: got user=%q email=%q", vtClaims.UserID, vtClaims.Email)
	}

	// ---- Step 4: refresh -> new access token, old session revoked -----------
	refreshResp, err := as.RefreshSession(ctx, loginResp.RefreshToken, ipAddress, userAgent)
	if err != nil {
		t.Fatalf("RefreshSession: %v", err)
	}
	if !refreshResp.Success {
		t.Fatalf("RefreshSession should succeed: %+v", refreshResp)
	}
	if refreshResp.Token == "" || refreshResp.RefreshToken == "" {
		t.Fatalf("refresh response missing token/refresh_token: %+v", refreshResp)
	}
	if refreshResp.Token == loginResp.Token {
		t.Fatal("refresh should mint a NEW access token, got the same one")
	}
	if refreshResp.RefreshToken == loginResp.RefreshToken {
		t.Fatal("refresh should rotate the refresh token, got the same one")
	}

	// The freshly minted access token must itself verify and be backed by a live
	// session row (the new session created by RefreshSession -> GenerateTokens).
	newClaims, err := parseLoginJWT(t, as, refreshResp.Token)
	if err != nil {
		t.Fatalf("parse refreshed JWT with real secret: %v", err)
	}
	if newClaims.UserID != seeded.ID {
		t.Fatalf("refreshed token UserID: expected %q, got %q", seeded.ID, newClaims.UserID)
	}
	if !as.IsSessionValid(ctx, refreshResp.Token) {
		t.Fatal("IsSessionValid rejected the refreshed access token against its new session row")
	}
	// The old access token's session was revoked by the refresh, so the live
	// session check must now reject it.
	if as.IsSessionValid(ctx, loginResp.Token) {
		t.Fatal("old access-token session should be revoked after refresh, but IsSessionValid still accepts it")
	}

	// The old refresh token was consumed: re-using it must now fail.
	reuseResp, err := as.RefreshSession(ctx, loginResp.RefreshToken, ipAddress, userAgent)
	if err != nil {
		t.Fatalf("RefreshSession (reuse) returned a hard error: %v", err)
	}
	if reuseResp.Success {
		t.Fatal("re-using a rotated refresh token should fail, but it succeeded")
	}
	// A token_refresh success audit row was written by the (one) good refresh.
	if got := countAuditRows(t, db, seeded.ID, "token_refresh", true); got != 1 {
		t.Fatalf("expected 1 successful 'token_refresh' audit row, got %d", got)
	}

	// ---- Step 5: negative -- wrong password is rejected ---------------------
	auditBefore := countAuditRows(t, db, seeded.ID, "failed_login", false)
	sessionsBefore := countActiveSessions(t, db, seeded.ID)

	badResp, err := as.Login(ctx, LoginRequest{Email: email, Password: "wrong-password"}, ipAddress, userAgent)
	if err != nil {
		t.Fatalf("Login (wrong password) returned a hard error: %v", err)
	}
	if badResp.Success {
		t.Fatal("Login with a wrong password must be rejected, but it succeeded")
	}
	if badResp.Token != "" || badResp.RefreshToken != "" {
		t.Fatalf("rejected login must not issue tokens: %+v", badResp)
	}

	// The rejection was recorded in the audit trail...
	if got := countAuditRows(t, db, seeded.ID, "failed_login", false); got != auditBefore+1 {
		t.Fatalf("expected one more 'failed_login' audit row (was %d), got %d", auditBefore, got)
	}
	// ...and no new session was created by the failed attempt.
	if got := countActiveSessions(t, db, seeded.ID); got != sessionsBefore {
		t.Fatalf("failed login must not create a session: had %d, now %d", sessionsBefore, got)
	}
}

// countAuditRows returns the number of auth_audit_log rows for the given user,
// action and success flag.
func countAuditRows(t *testing.T, db *sql.DB, userID, action string, success bool) int {
	t.Helper()
	var n int
	if err := db.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM auth_audit_log WHERE user_id = $1 AND action = $2 AND success = $3`,
		userID, action, success,
	).Scan(&n); err != nil {
		t.Fatalf("count audit rows (action=%q success=%v): %v", action, success, err)
	}
	return n
}

// parseLoginJWT verifies an issued access token's HS256 signature with the
// service's real config secret and returns the parsed claims. This is the
// cryptographic half of ValidateToken (without its session re-check), so it
// proves the token GenerateTokens minted is genuinely signed by the gateway.
func parseLoginJWT(t *testing.T, as *AuthService, tokenString string) (*JWTClaims, error) {
	t.Helper()
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(tok *jwt.Token) (interface{}, error) {
		if _, ok := tok.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", tok.Header["alg"])
		}
		return []byte(as.config.JWTSecret), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*JWTClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("token did not produce valid JWTClaims")
	}
	return claims, nil
}

// countActiveSessions returns the number of non-revoked user_sessions rows.
func countActiveSessions(t *testing.T, db *sql.DB, userID string) int {
	t.Helper()
	var n int
	if err := db.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM user_sessions WHERE user_id = $1 AND revoked = false`, userID,
	).Scan(&n); err != nil {
		t.Fatalf("count active sessions: %v", err)
	}
	return n
}
