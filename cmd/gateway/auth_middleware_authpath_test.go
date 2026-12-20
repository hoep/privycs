package main

// WS3 security-first coverage for auth_middleware.go's JWT-validated request
// paths -- the branches that the existing auth_middleware_test.go deliberately
// deferred because they call gateway.ValidateAuthToken (see that file's header
// note "branches that call gateway.ValidateAuthToken ... are deferred").
//
// These tests wire a REAL AuthService into a Gateway via NewAuthManager and
// drive end-to-end token validation through the middleware. To stay DB-free we
// use GenerateIntermediateToken, which mints a JWT with an EMPTY SessionID:
//   - ValidateToken skips the IsSessionValid DB lookup (auth_service.go only
//     queries when claims.SessionID != ""), and
//   - RequireAuthentication skips the UpdateSessionActivity goroutine for the
//     same reason.
// So every request below validates purely cryptographically with no network or
// database access. The package-global JWTManager / connectionPool stay nil; no
// test here reaches the OAuth-fallback or pvcs_ API-key branches.
//
// Covered (previously low-coverage) functions:
//   RequireAuthentication  -- valid-token success, expired/bad-sig rejection,
//                             role context propagation
//   RequireRole            -- allowed role -> next; disallowed -> 403
//   RequireAdmin / RequireUserOrAdmin / RequireAnyRole wrappers
//   RequireMFA             -- MFAVerified gate (403 mfa_required vs pass)
//   OptionalAuthentication -- valid Bearer / invalid Bearer / valid cookie /
//                             no-auth, all pass through to next

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/golang-jwt/jwt/v4"
)

// authPathSecret is the HMAC secret shared by the test Gateway's AuthService.
const authPathSecret = "ws3-authpath-secret-32-chars-min!!"

// newValidatingMiddleware returns an AuthMiddleware backed by a Gateway with a
// REAL AuthService (so ValidateAuthToken actually verifies JWTs), plus a
// convenience signer for minting tokens against the same secret. connectionPool
// and jwtManager stay nil -- the tests never exercise the API-key or OAuth
// fallback branches.
func newValidatingMiddleware(t *testing.T) (*AuthMiddleware, *AuthService) {
	t.Helper()
	// getDB yields nil: it is never dereferenced because all tokens under test
	// carry an empty SessionID, so ValidateToken skips the session DB lookup.
	am := NewAuthManager(func() *sql.DB { return nil })
	// Pin the secret on BOTH the bytes field and the config string so signing
	// (GenerateIntermediateToken reads config.JWTSecret) and validation
	// (ValidateToken reads config.JWTSecret) agree.
	am.authService.jwtSecret = []byte(authPathSecret)
	am.authService.config.JWTSecret = authPathSecret

	gw := &Gateway{authManager: am}
	return &AuthMiddleware{gateway: gw}, am.authService
}

// authPathUser is the canonical subject for minted intermediate tokens.
func authPathUser(role string) *User {
	return &User{ID: "ws3-user", Email: "ws3@example.com", Role: role}
}

// mintIntermediate produces a no-SessionID JWT for the given role; validation
// of this token never touches the DB.
func mintIntermediate(t *testing.T, as *AuthService, role string) string {
	t.Helper()
	tok, err := as.GenerateIntermediateToken(authPathUser(role), "127.0.0.1", "ws3-agent")
	if err != nil {
		t.Fatalf("mint intermediate token: %v", err)
	}
	return tok
}

// mintSession produces a signed, DB-free token for a signed-in session (no
// SessionID, not intermediate), for tests that only need to get past the
// authentication gate.
func mintSession(t *testing.T, _ *AuthService, role string) string {
	t.Helper()
	return mintMFAVerified(t, role, false)
}

// mintMFAVerified builds a token whose MFAVerified claim is true (intermediate
// tokens are always MFAVerified=false), signed with the same secret. Empty
// SessionID keeps it DB-free.
func mintMFAVerified(t *testing.T, role string, verified bool) string {
	t.Helper()
	claims := &JWTClaims{
		UserID:      "ws3-user",
		Email:       "ws3@example.com",
		Role:        role,
		MFAVerified: verified,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(10 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(authPathSecret))
	if err != nil {
		t.Fatalf("sign MFA token: %v", err)
	}
	return signed
}

// ===== RequireAuthentication: full validated path =====

func TestRequireAuthentication_ValidBearerReachesHandler(t *testing.T) {
	am, as := newValidatingMiddleware(t)
	var seen *JWTClaims
	handler := am.RequireAuthentication(func(w http.ResponseWriter, r *http.Request) {
		seen, _ = GetUserClaims(r)
		w.WriteHeader(http.StatusOK)
	})

	r := httptest.NewRequest("GET", "/api/foo", nil)
	r.Header.Set("Authorization", "Bearer "+mintSession(t, as, "admin"))
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("valid Bearer token should reach handler (200), got %d body=%q", w.Code, w.Body.String())
	}
	if seen == nil {
		t.Fatal("claims were not propagated into the request context")
	}
	if seen.UserID != "ws3-user" || seen.Role != "admin" {
		t.Errorf("propagated claims wrong: %+v", seen)
	}
}

func TestRequireAuthentication_ExpiredBearerRejected(t *testing.T) {
	am, _ := newValidatingMiddleware(t)
	called := false
	handler := am.RequireAuthentication(func(w http.ResponseWriter, r *http.Request) { called = true })

	// Build an already-expired token signed with the right secret.
	claims := &JWTClaims{
		UserID: "ws3-user", Email: "ws3@example.com", Role: "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
		},
	}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(authPathSecret))
	if err != nil {
		t.Fatalf("sign expired token: %v", err)
	}

	r := httptest.NewRequest("GET", "/api/foo", nil)
	r.Header.Set("Authorization", "Bearer "+tok)
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expired token should be 401, got %d", w.Code)
	}
	if called {
		t.Error("handler must not run for an expired token")
	}
}

func TestRequireAuthentication_BadSignatureBearerRejected(t *testing.T) {
	am, _ := newValidatingMiddleware(t)
	called := false
	handler := am.RequireAuthentication(func(w http.ResponseWriter, r *http.Request) { called = true })

	// Sign with a DIFFERENT secret than the Gateway's AuthService validates with.
	claims := &JWTClaims{
		UserID: "ws3-user", Role: "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte("a-totally-different-secret-value"))
	if err != nil {
		t.Fatalf("sign wrong-secret token: %v", err)
	}

	r := httptest.NewRequest("GET", "/api/foo", nil)
	r.Header.Set("Authorization", "Bearer "+tok)
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("bad-signature token should be 401, got %d", w.Code)
	}
	if called {
		t.Error("handler must not run for a bad-signature token")
	}
}

func TestRequireAuthentication_ValidCookieReachesHandler(t *testing.T) {
	// Cookie auth on a GET (no CSRF header needed) with a valid token.
	am, as := newValidatingMiddleware(t)
	called := false
	handler := am.RequireAuthentication(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	r := httptest.NewRequest("GET", "/api/foo", nil)
	r.AddCookie(&http.Cookie{Name: "auth-token", Value: mintSession(t, as, "user")})
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("valid cookie token on GET should reach handler, got %d body=%q", w.Code, w.Body.String())
	}
	if !called {
		t.Error("handler must run for a valid cookie token on GET")
	}
}

func TestRequireAuthentication_ValidCookiePOSTWithCSRFHeader(t *testing.T) {
	// POST with cookie REQUIRES X-Requested-With; supplying it must let a valid
	// token through (exercises the CSRF-satisfied branch, not the reject one).
	am, as := newValidatingMiddleware(t)
	called := false
	handler := am.RequireAuthentication(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	r := httptest.NewRequest("POST", "/api/foo", nil)
	r.AddCookie(&http.Cookie{Name: "auth-token", Value: mintSession(t, as, "user")})
	r.Header.Set("X-Requested-With", "XMLHttpRequest")
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("valid cookie POST with CSRF header should reach handler, got %d body=%q", w.Code, w.Body.String())
	}
	if !called {
		t.Error("handler must run when CSRF header is present and token is valid")
	}
}

// ===== RequireRole / RequireAdmin / wrappers =====

func TestRequireRole_AllowedRolePasses(t *testing.T) {
	am, as := newValidatingMiddleware(t)
	called := false
	handler := am.RequireRole("admin", "api")(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	r := httptest.NewRequest("GET", "/api/foo", nil)
	r.Header.Set("Authorization", "Bearer "+mintSession(t, as, "api"))
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("allowed role should pass, got %d body=%q", w.Code, w.Body.String())
	}
	if !called {
		t.Error("handler must run for an allowed role")
	}
}

func TestRequireRole_DisallowedRoleForbidden(t *testing.T) {
	am, as := newValidatingMiddleware(t)
	called := false
	handler := am.RequireRole("admin")(func(w http.ResponseWriter, r *http.Request) { called = true })

	r := httptest.NewRequest("GET", "/api/foo", nil)
	r.Header.Set("Authorization", "Bearer "+mintSession(t, as, "user")) // not admin
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusForbidden {
		t.Errorf("disallowed role should be 403, got %d", w.Code)
	}
	if called {
		t.Error("handler must not run for a disallowed role")
	}
	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("403 body not JSON: %v", err)
	}
	if body["error"] != "forbidden" {
		t.Errorf("error code = %v, want forbidden", body["error"])
	}
}

func TestRequireAdmin_AdminPassesNonAdminForbidden(t *testing.T) {
	am, as := newValidatingMiddleware(t)

	// admin -> 200
	okCalled := false
	adminHandler := am.RequireAdmin(func(w http.ResponseWriter, r *http.Request) {
		okCalled = true
		w.WriteHeader(http.StatusOK)
	})
	rOK := httptest.NewRequest("GET", "/api/admin", nil)
	rOK.Header.Set("Authorization", "Bearer "+mintSession(t, as, "admin"))
	wOK := httptest.NewRecorder()
	adminHandler(wOK, rOK)
	if wOK.Code != http.StatusOK || !okCalled {
		t.Errorf("admin should reach RequireAdmin handler, got %d called=%v", wOK.Code, okCalled)
	}

	// user -> 403
	rNo := httptest.NewRequest("GET", "/api/admin", nil)
	rNo.Header.Set("Authorization", "Bearer "+mintSession(t, as, "user"))
	wNo := httptest.NewRecorder()
	am.RequireAdmin(func(w http.ResponseWriter, r *http.Request) {
		t.Error("non-admin must not reach RequireAdmin handler")
	})(wNo, rNo)
	if wNo.Code != http.StatusForbidden {
		t.Errorf("non-admin should be 403, got %d", wNo.Code)
	}
}

func TestRequireUserOrAdmin_And_RequireAnyRole(t *testing.T) {
	am, as := newValidatingMiddleware(t)

	// RequireUserOrAdmin: "user" allowed.
	uCalled := false
	am.RequireUserOrAdmin(func(w http.ResponseWriter, r *http.Request) { uCalled = true })(
		recorderRequest(t, as, "user"))
	if !uCalled {
		t.Error("user role should pass RequireUserOrAdmin")
	}

	// RequireAnyRole: "api" allowed.
	aCalled := false
	am.RequireAnyRole(func(w http.ResponseWriter, r *http.Request) { aCalled = true })(
		recorderRequest(t, as, "api"))
	if !aCalled {
		t.Error("api role should pass RequireAnyRole")
	}

	// RequireAPIAccess: "user" NOT allowed (only admin/api).
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/api/data", nil)
	r.Header.Set("Authorization", "Bearer "+mintSession(t, as, "user"))
	am.RequireAPIAccess(func(w http.ResponseWriter, r *http.Request) {
		t.Error("user role must not pass RequireAPIAccess")
	})(w, r)
	if w.Code != http.StatusForbidden {
		t.Errorf("user on RequireAPIAccess should be 403, got %d", w.Code)
	}
}

// recorderRequest builds a (ResponseRecorder, authorized GET request) pair for
// the given role -- a small helper to keep the wrapper tests terse.
func recorderRequest(t *testing.T, as *AuthService, role string) (*httptest.ResponseRecorder, *http.Request) {
	t.Helper()
	r := httptest.NewRequest("GET", "/api/data", nil)
	r.Header.Set("Authorization", "Bearer "+mintSession(t, as, role))
	return httptest.NewRecorder(), r
}

// ===== RequireMFA =====

func TestRequireMFA_VerifiedPasses(t *testing.T) {
	am, _ := newValidatingMiddleware(t)
	called := false
	handler := am.RequireMFA(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	r := httptest.NewRequest("GET", "/api/sensitive", nil)
	r.Header.Set("Authorization", "Bearer "+mintMFAVerified(t, "admin", true))
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("MFA-verified token should pass RequireMFA, got %d body=%q", w.Code, w.Body.String())
	}
	if !called {
		t.Error("handler must run for an MFA-verified token")
	}
}

func TestRequireMFA_UnverifiedBlocked(t *testing.T) {
	am, _ := newValidatingMiddleware(t)
	called := false
	handler := am.RequireMFA(func(w http.ResponseWriter, r *http.Request) { called = true })

	r := httptest.NewRequest("GET", "/api/sensitive", nil)
	r.Header.Set("Authorization", "Bearer "+mintMFAVerified(t, "admin", false))
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusForbidden {
		t.Errorf("unverified MFA should be 403, got %d", w.Code)
	}
	if called {
		t.Error("handler must not run when MFA is unverified")
	}
	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("403 body not JSON: %v", err)
	}
	if body["error"] != "mfa_required" {
		t.Errorf("error code = %v, want mfa_required", body["error"])
	}
}

// ===== OptionalAuthentication =====

func TestOptionalAuthentication_ValidBearerSetsClaims(t *testing.T) {
	am, as := newValidatingMiddleware(t)
	var seen *JWTClaims
	gotClaims := false
	handler := am.OptionalAuthentication(func(w http.ResponseWriter, r *http.Request) {
		seen, gotClaims = GetUserClaims(r)
		w.WriteHeader(http.StatusOK)
	})

	r := httptest.NewRequest("GET", "/api/maybe", nil)
	r.Header.Set("Authorization", "Bearer "+mintSession(t, as, "user"))
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("optional auth with valid token should pass through, got %d", w.Code)
	}
	if !gotClaims || seen == nil || seen.Role != "user" {
		t.Errorf("valid optional Bearer should populate claims, got ok=%v claims=%+v", gotClaims, seen)
	}
}

func TestOptionalAuthentication_InvalidBearerStillPassesNoClaims(t *testing.T) {
	am, _ := newValidatingMiddleware(t)
	gotClaims := false
	called := false
	handler := am.OptionalAuthentication(func(w http.ResponseWriter, r *http.Request) {
		called = true
		_, gotClaims = GetUserClaims(r)
		w.WriteHeader(http.StatusOK)
	})

	r := httptest.NewRequest("GET", "/api/maybe", nil)
	r.Header.Set("Authorization", "Bearer not-a-real-jwt-token")
	w := httptest.NewRecorder()
	handler(w, r)

	if !called {
		t.Fatal("optional auth must always reach the handler, even on invalid token")
	}
	if w.Code != http.StatusOK {
		t.Errorf("optional auth with invalid token should still be 200, got %d", w.Code)
	}
	if gotClaims {
		t.Error("invalid optional token must NOT populate claims")
	}
}

func TestOptionalAuthentication_ValidCookieSetsClaims(t *testing.T) {
	am, as := newValidatingMiddleware(t)
	var seen *JWTClaims
	gotClaims := false
	handler := am.OptionalAuthentication(func(w http.ResponseWriter, r *http.Request) {
		seen, gotClaims = GetUserClaims(r)
		w.WriteHeader(http.StatusOK)
	})

	r := httptest.NewRequest("GET", "/api/maybe", nil)
	r.AddCookie(&http.Cookie{Name: "auth-token", Value: mintSession(t, as, "admin")})
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("optional cookie auth should pass through, got %d", w.Code)
	}
	if !gotClaims || seen == nil || seen.Role != "admin" {
		t.Errorf("valid optional cookie should populate claims, got ok=%v claims=%+v", gotClaims, seen)
	}
}

func TestOptionalAuthentication_NoAuthPassesThrough(t *testing.T) {
	am, _ := newValidatingMiddleware(t)
	called := false
	handler := am.OptionalAuthentication(func(w http.ResponseWriter, r *http.Request) {
		called = true
		if _, ok := GetUserClaims(r); ok {
			t.Error("no auth supplied -- claims must be absent")
		}
		w.WriteHeader(http.StatusOK)
	})

	r := httptest.NewRequest("GET", "/api/maybe", nil)
	w := httptest.NewRecorder()
	handler(w, r)

	if !called {
		t.Error("optional auth with no credentials must still reach the handler")
	}
	if w.Code != http.StatusOK {
		t.Errorf("unauthenticated optional request should be 200, got %d", w.Code)
	}
}

// ===== RequireAuthentication: pvcs_ API-key path =====
//
// The API-key branch reads am.gateway.connectionPool.GetDB(). We inject a
// sqlmock-backed *sql.DB by constructing &ConnectionPoolManager{currentDB: ...}
// (same package, so the unexported field is settable). validateAPIKey runs the
// ValidateAPIKeyByHash projection (id, user_id, scopes[], email, role) and, on
// success, fires an async UpdateAPIKeyUsage exec -- we register that as an
// optional out-of-order expectation so the goroutine never trips the mock.

// apiKeyColumns mirrors validateAPIKey's ValidateAPIKeyByHashRow projection.
func apiKeyColumns() []string {
	return []string{"id", "user_id", "scopes", "email", "role"}
}

// newAPIKeyMiddleware builds an AuthMiddleware whose Gateway has BOTH a real
// AuthService (unused on the API-key path) and a sqlmock-backed connection pool.
func newAPIKeyMiddleware(t *testing.T) (*AuthMiddleware, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	// Out-of-order: the async UpdateAPIKeyUsage exec may land before or after the
	// request returns; we don't want ordering to make the test flaky.
	mock.MatchExpectationsInOrder(false)

	gw := &Gateway{connectionPool: &ConnectionPoolManager{currentDB: db}}
	return &AuthMiddleware{gateway: gw}, mock
}

func TestRequireAuthentication_ValidAPIKeyReachesHandler(t *testing.T) {
	am, mock := newAPIKeyMiddleware(t)
	var seen *JWTClaims
	handler := am.RequireAuthentication(func(w http.ResponseWriter, r *http.Request) {
		seen, _ = GetUserClaims(r)
		w.WriteHeader(http.StatusOK)
	})

	rows := sqlmock.NewRows(apiKeyColumns()).
		AddRow("key-1", "api-user", "{read,write}", "api@example.com", "api")
	mock.ExpectQuery("SELECT (.+) FROM api_keys").WillReturnRows(rows)
	// Async usage bump -- optional so the goroutine's timing can't fail the test.
	mock.ExpectExec("UPDATE api_keys").WillReturnResult(sqlmock.NewResult(1, 1))

	r := httptest.NewRequest("GET", "/api/data", nil)
	r.Header.Set("Authorization", "Bearer pvcs_secretkeybytes")
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("valid API key should reach handler, got %d body=%q", w.Code, w.Body.String())
	}
	if seen == nil || seen.Role != "api" || seen.SecurityLevel != "api_key" {
		t.Errorf("API-key claims wrong: %+v", seen)
	}
}

func TestRequireAuthentication_InvalidAPIKeyRejected(t *testing.T) {
	am, mock := newAPIKeyMiddleware(t)
	called := false
	handler := am.RequireAuthentication(func(w http.ResponseWriter, r *http.Request) { called = true })

	mock.ExpectQuery("SELECT (.+) FROM api_keys").WillReturnError(sql.ErrNoRows)

	r := httptest.NewRequest("GET", "/api/data", nil)
	r.Header.Set("Authorization", "Bearer pvcs_doesnotexist")
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("invalid API key should be 401, got %d", w.Code)
	}
	if called {
		t.Error("handler must not run for an invalid API key")
	}
}

// CONTRACT PIN: a 'tv' device token is read-only and confined to the connect
// config-pull endpoints. Any other path or non-GET method MUST be forbidden --
// otherwise a TV enrollment token could manage the fleet.
func TestRequireAuthentication_TVScopeForbiddenOffEndpoint(t *testing.T) {
	am, mock := newAPIKeyMiddleware(t)
	called := false
	handler := am.RequireAuthentication(func(w http.ResponseWriter, r *http.Request) { called = true })

	rows := sqlmock.NewRows(apiKeyColumns()).
		AddRow("tv-key", "tv-user", "{tv}", "tv@example.com", "user")
	mock.ExpectQuery("SELECT (.+) FROM api_keys").WillReturnRows(rows)
	mock.ExpectExec("UPDATE api_keys").WillReturnResult(sqlmock.NewResult(1, 1))

	// Wrong path for a tv-scoped token -> 403.
	r := httptest.NewRequest("GET", "/api/v1/servers", nil)
	r.Header.Set("Authorization", "Bearer pvcs_tvdevicetoken")
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusForbidden {
		t.Errorf("tv token off its allowed endpoint should be 403, got %d", w.Code)
	}
	if called {
		t.Error("tv token must not reach a non-config endpoint handler")
	}
}

func TestRequireAuthentication_TVScopeAllowedOnConfigEndpoint(t *testing.T) {
	am, mock := newAPIKeyMiddleware(t)
	called := false
	handler := am.RequireAuthentication(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	rows := sqlmock.NewRows(apiKeyColumns()).
		AddRow("tv-key", "tv-user", "{tv}", "tv@example.com", "user")
	mock.ExpectQuery("SELECT (.+) FROM api_keys").WillReturnRows(rows)
	mock.ExpectExec("UPDATE api_keys").WillReturnResult(sqlmock.NewResult(1, 1))

	// Correct GET path -> allowed.
	r := httptest.NewRequest("GET", "/api/v1/connect/my-configs", nil)
	r.Header.Set("Authorization", "Bearer pvcs_tvdevicetoken")
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("tv token on its config endpoint should pass, got %d body=%q", w.Code, w.Body.String())
	}
	if !called {
		t.Error("tv token must reach the config-pull handler")
	}
}

// ===== ValidateAuthToken: legacy agent-token rejection (P0-2) =====

// CONTRACT PIN: the removed "agent-token-" shortcut MUST now hard-reject. A
// regression here would re-open the documented HTTP-API auth bypass.
func TestValidateAuthToken_LegacyAgentTokenRejected(t *testing.T) {
	_, as := newValidatingMiddleware(t)
	gw := &Gateway{authManager: &AuthManager{authService: as}}

	claims, err := gw.ValidateAuthToken(context.Background(), "agent-token-anything-here")
	if err == nil {
		t.Fatal("legacy agent-token- prefix must be rejected")
	}
	if claims != nil {
		t.Errorf("rejected token must yield nil claims, got %+v", claims)
	}
}
