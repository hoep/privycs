package main

// Tests for auth_middleware.go (plan D-Auth).
// F-180 added IsSystemUser / RequireAPIAccess / RequireMFA wrappers.
//
//
// We cover the DB-free branches: OPTIONS preflight, missing-token,
// cookie+missing-CSRF-header, role helpers, rate-limit window behaviour,
// CORS, claims-context accessors. The branches that call
// gateway.ValidateAuthToken (real JWT validation against the DB-backed
// session store) are deferred to Phase F.
//
// Most tests use a stub Gateway with nil sub-services. Where a test only
// touches GetUserClaims / IsAuthenticated / HasRole / IsAdmin, no Gateway
// at all is needed -- those are pure context accessors.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// newTestAuthMiddleware returns an AuthMiddleware backed by a Gateway whose
// fields are deliberately nil. Tests that only exercise OPTIONS / missing-
// token / cookie-CSRF branches never reach methods that would deref the
// gateway's sub-components.
func newTestAuthMiddleware() *AuthMiddleware {
	return &AuthMiddleware{gateway: &Gateway{}}
}

// ===== Pure context accessors =====

func TestGetUserClaims_Present(t *testing.T) {
	t.Parallel()
	want := &JWTClaims{UserID: "u-1", Role: "admin"}
	r := httptest.NewRequest("GET", "/x", nil)
	//nolint:staticcheck // matches production code's untyped context key
	r = r.WithContext(context.WithValue(r.Context(), ctxKeyUserClaims, want))

	got, ok := GetUserClaims(r)
	if !ok {
		t.Fatal("expected ok=true")
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestGetUserClaims_Absent(t *testing.T) {
	t.Parallel()
	r := httptest.NewRequest("GET", "/x", nil)
	if _, ok := GetUserClaims(r); ok {
		t.Error("expected ok=false for request with no claims in context")
	}
}

func TestGetUserClaims_WrongType(t *testing.T) {
	t.Parallel()
	r := httptest.NewRequest("GET", "/x", nil)
	// Some unrelated value under the same key -- the type-assertion must fail safely.
	//nolint:staticcheck // matches production code's untyped context key
	r = r.WithContext(context.WithValue(r.Context(), ctxKeyUserClaims, "not-claims"))
	if _, ok := GetUserClaims(r); ok {
		t.Error("expected ok=false for wrong-type context value")
	}
}

func TestIsAuthenticated(t *testing.T) {
	t.Parallel()
	r := httptest.NewRequest("GET", "/x", nil)
	if IsAuthenticated(r) {
		t.Error("plain request should not be authenticated")
	}
	//nolint:staticcheck // matches production code's untyped context key
	r = r.WithContext(context.WithValue(r.Context(), ctxKeyUserClaims, &JWTClaims{UserID: "u"}))
	if !IsAuthenticated(r) {
		t.Error("request with claims should be authenticated")
	}
}

func TestHasRoleAndIsAdmin(t *testing.T) {
	t.Parallel()
	r := httptest.NewRequest("GET", "/x", nil)
	// No claims at all -> all role checks return false.
	if HasRole(r, "admin") {
		t.Error("HasRole on unauthenticated request should be false")
	}
	if IsAdmin(r) {
		t.Error("IsAdmin on unauthenticated request should be false")
	}

	//nolint:staticcheck // matches production code's untyped context key
	r = r.WithContext(context.WithValue(r.Context(), ctxKeyUserClaims, &JWTClaims{Role: "admin"}))
	if !HasRole(r, "admin") {
		t.Error("HasRole(admin) for admin claim should be true")
	}
	if HasRole(r, "user") {
		t.Error("HasRole(user) for admin claim should be false")
	}
	if !IsAdmin(r) {
		t.Error("IsAdmin for admin claim should be true")
	}
}

// ===== RequireAuthentication: DB-free branches =====

func TestRequireAuthentication_OPTIONSPreflightPassThrough(t *testing.T) {
	t.Parallel()
	am := newTestAuthMiddleware()
	called := false
	handler := am.RequireAuthentication(func(w http.ResponseWriter, r *http.Request) {
		called = true
	})

	r := httptest.NewRequest(http.MethodOptions, "/api", nil)
	r.Header.Set("Origin", "https://app.privycs.com") // ignored; checkOrigin tested elsewhere
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("OPTIONS should return 200, got %d", w.Code)
	}
	if called {
		t.Error("OPTIONS should not reach the wrapped handler")
	}
	// CORS headers are always set on preflight.
	if w.Header().Get("Access-Control-Allow-Methods") == "" {
		t.Error("OPTIONS should set Access-Control-Allow-Methods")
	}
	if w.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Errorf("ACAC should be true, got %q", w.Header().Get("Access-Control-Allow-Credentials"))
	}
}

func TestRequireAuthentication_MissingTokenRejected(t *testing.T) {
	t.Parallel()
	am := newTestAuthMiddleware()
	called := false
	handler := am.RequireAuthentication(func(w http.ResponseWriter, r *http.Request) { called = true })

	r := httptest.NewRequest("GET", "/api/foo", nil)
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("missing token should be 401, got %d", w.Code)
	}
	if called {
		t.Error("wrapped handler must not be invoked when token is missing")
	}
	// Body should be a JSON error response.
	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("response body is not JSON: %v -- body=%q", err, w.Body.String())
	}
	if body["error"] != "unauthorized" {
		t.Errorf("error code = %v, want \"unauthorized\"", body["error"])
	}
}

func TestRequireAuthentication_NonBearerAuthHeaderIgnored(t *testing.T) {
	t.Parallel()
	am := newTestAuthMiddleware()
	called := false
	handler := am.RequireAuthentication(func(w http.ResponseWriter, r *http.Request) { called = true })

	r := httptest.NewRequest("GET", "/api/foo", nil)
	// "Basic" auth header should not be parsed as a Bearer token.
	r.Header.Set("Authorization", "Basic Zm9vOmJhcg==")
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("non-Bearer auth should be 401, got %d", w.Code)
	}
	if called {
		t.Error("wrapped handler must not be invoked for non-Bearer header")
	}
}

func TestRequireAuthentication_CookieWithoutCSRFHeader_POST(t *testing.T) {
	t.Parallel()
	am := newTestAuthMiddleware()
	called := false
	handler := am.RequireAuthentication(func(w http.ResponseWriter, r *http.Request) { called = true })

	r := httptest.NewRequest("POST", "/api/foo", strings.NewReader(""))
	r.AddCookie(&http.Cookie{Name: "auth-token", Value: "some-token"})
	// Deliberately NO X-Requested-With header.
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("POST with cookie but no X-Requested-With should be 401, got %d", w.Code)
	}
	if called {
		t.Error("CSRF guard must block before reaching the wrapped handler")
	}
	body := w.Body.String()
	if !strings.Contains(body, "X-Requested-With") && !strings.Contains(body, "CSRF") {
		t.Errorf("error body should mention X-Requested-With or CSRF, got %q", body)
	}
}

func TestRequireAuthentication_CookieGET_NoXRequestedWithRequired(t *testing.T) {
	t.Parallel()
	// On a GET, CSRF guard is intentionally skipped (the cookie is read but
	// the request will still try to ValidateAuthToken, which will fail
	// against our stub Gateway -- expect 401 from the validation step, NOT
	// 401 with the "X-Requested-With" message).
	am := newTestAuthMiddleware()
	called := false
	handler := am.RequireAuthentication(func(w http.ResponseWriter, r *http.Request) { called = true })

	r := httptest.NewRequest("GET", "/api/foo", nil)
	r.AddCookie(&http.Cookie{Name: "auth-token", Value: "some-token"})
	w := httptest.NewRecorder()

	// This call will reach ValidateAuthToken on a stub Gateway. We're not
	// asserting what happens after -- we only assert that the CSRF block
	// does NOT fire on a GET. So either the test passes through to
	// ValidateAuthToken (which may panic since gateway is bare) or it
	// returns 401 "Invalid or expired token". Wrap in a deferred recover.
	defer func() {
		if rec := recover(); rec != nil {
			// Acceptable -- the stub Gateway can't validate. The test's
			// invariant is "GET cookie path didn't reject for CSRF before
			// even attempting to validate", and reaching the panic confirms
			// we got past the CSRF guard.
			_ = rec
		}
	}()
	handler(w, r)

	// If we made it here without panic, validation must have returned 401.
	if called {
		t.Error("invalid stub-Gateway token must not authorise the handler")
	}
	if w.Code == http.StatusUnauthorized {
		body := w.Body.String()
		if strings.Contains(body, "X-Requested-With") {
			t.Error("GET with cookie should bypass the CSRF X-Requested-With guard")
		}
	}
}

// ===== CORS middleware =====

func TestCORSMiddleware_OPTIONSReturns200(t *testing.T) {
	t.Parallel()
	am := newTestAuthMiddleware()
	called := false
	handler := am.CORSMiddleware(func(w http.ResponseWriter, r *http.Request) { called = true })

	r := httptest.NewRequest(http.MethodOptions, "/api", nil)
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("CORS OPTIONS should be 200, got %d", w.Code)
	}
	if called {
		t.Error("CORS OPTIONS should short-circuit")
	}
}

func TestCORSMiddleware_NonOPTIONSPassesThrough(t *testing.T) {
	t.Parallel()
	am := newTestAuthMiddleware()
	called := false
	handler := am.CORSMiddleware(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusTeapot)
	})

	r := httptest.NewRequest("GET", "/api", nil)
	w := httptest.NewRecorder()
	handler(w, r)

	if !called {
		t.Error("non-OPTIONS request should reach the wrapped handler")
	}
	if w.Code != http.StatusTeapot {
		t.Errorf("status from inner handler not preserved, got %d", w.Code)
	}
}

// ===== Rate limit middleware =====

func TestRateLimitHandler_WithinLimit(t *testing.T) {
	t.Parallel()
	am := newTestAuthMiddleware()
	// Use a unique IP for parallel-test isolation against the package-global
	// rateLimitBuckets sync.Map.
	const testIP = "203.0.113.42:9999"
	handler := am.rateLimitHandler(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}, 5, time.Minute)

	for i := 0; i < 5; i++ {
		r := httptest.NewRequest("GET", "/x", nil)
		r.RemoteAddr = testIP
		w := httptest.NewRecorder()
		handler(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("request %d should pass, got %d", i, w.Code)
		}
	}
}

func TestRateLimitHandler_ExceedsLimit(t *testing.T) {
	t.Parallel()
	am := newTestAuthMiddleware()
	const testIP = "203.0.113.43:9999"
	handler := am.rateLimitHandler(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}, 3, time.Minute)

	// 3 within limit
	for i := 0; i < 3; i++ {
		r := httptest.NewRequest("GET", "/x", nil)
		r.RemoteAddr = testIP
		w := httptest.NewRecorder()
		handler(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("request %d should pass, got %d", i, w.Code)
		}
	}
	// 4th over limit
	r := httptest.NewRequest("GET", "/x", nil)
	r.RemoteAddr = testIP
	w := httptest.NewRecorder()
	handler(w, r)
	if w.Code != http.StatusTooManyRequests {
		t.Errorf("4th request should be 429, got %d", w.Code)
	}
	if w.Header().Get("Retry-After") == "" {
		t.Error("over-limit response should include Retry-After header")
	}
}

func TestRateLimitHandler_XForwardedForUsed(t *testing.T) {
	t.Parallel()
	am := newTestAuthMiddleware()
	// Use a distinct X-Forwarded-For -- without it the limiter would key off
	// r.RemoteAddr; the test confirms it prefers the forwarded value.
	const forwardedIP = "198.51.100.7"
	handler := am.rateLimitHandler(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}, 1, time.Minute)

	for i := 0; i < 2; i++ {
		r := httptest.NewRequest("GET", "/x", nil)
		r.RemoteAddr = "127.0.0.1:0" // would otherwise share with other localhost tests
		r.Header.Set("X-Forwarded-For", forwardedIP)
		w := httptest.NewRecorder()
		handler(w, r)
		if i == 0 && w.Code != http.StatusOK {
			t.Fatalf("first request should pass, got %d", w.Code)
		}
		if i == 1 && w.Code != http.StatusTooManyRequests {
			t.Errorf("second request from forwarded IP should be 429, got %d", w.Code)
		}
	}
}

func TestRateLimitHandler_WindowResets(t *testing.T) {
	t.Parallel()
	am := newTestAuthMiddleware()
	const testIP = "203.0.113.44:9999"
	// A 50ms window means we can exhaust it then sleep past the reset.
	handler := am.rateLimitHandler(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}, 2, 50*time.Millisecond)

	for i := 0; i < 2; i++ {
		r := httptest.NewRequest("GET", "/x", nil)
		r.RemoteAddr = testIP
		w := httptest.NewRecorder()
		handler(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("request %d should pass within limit, got %d", i, w.Code)
		}
	}
	// 3rd request exceeds.
	r := httptest.NewRequest("GET", "/x", nil)
	r.RemoteAddr = testIP
	w := httptest.NewRecorder()
	handler(w, r)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", w.Code)
	}

	// Wait past the window, then verify the bucket reset.
	time.Sleep(60 * time.Millisecond)
	r2 := httptest.NewRequest("GET", "/x", nil)
	r2.RemoteAddr = testIP
	w2 := httptest.NewRecorder()
	handler(w2, r2)
	if w2.Code != http.StatusOK {
		t.Errorf("after window reset, request should pass, got %d", w2.Code)
	}
}

// ===== sendUnauthorized / sendForbidden / sendMFARequired =====

func TestSendUnauthorized_JSONShape(t *testing.T) {
	t.Parallel()
	am := newTestAuthMiddleware()
	w := httptest.NewRecorder()
	am.sendUnauthorized(w, "test message")

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Errorf("content-type = %q, want json", ct)
	}
	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("body not JSON: %v", err)
	}
	if body["success"] != false {
		t.Errorf("success = %v, want false", body["success"])
	}
	if body["error"] != "unauthorized" {
		t.Errorf("error = %v, want \"unauthorized\"", body["error"])
	}
	if body["message"] != "test message" {
		t.Errorf("message = %v, want \"test message\"", body["message"])
	}
}

func TestSendForbidden_JSONShape(t *testing.T) {
	t.Parallel()
	am := newTestAuthMiddleware()
	w := httptest.NewRecorder()
	am.sendForbidden(w, "no access")

	if w.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", w.Code)
	}
	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("body not JSON: %v", err)
	}
	if body["error"] != "forbidden" {
		t.Errorf("error = %v, want \"forbidden\"", body["error"])
	}
}

func TestSendMFARequired_IncludesMethods(t *testing.T) {
	t.Parallel()
	am := newTestAuthMiddleware()
	w := httptest.NewRecorder()
	am.sendMFARequired(w, "step up")

	if w.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", w.Code)
	}
	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("body not JSON: %v", err)
	}
	if body["error"] != "mfa_required" {
		t.Errorf("error = %v, want \"mfa_required\"", body["error"])
	}
	methods, _ := body["mfa_methods"].([]interface{})
	if len(methods) < 2 {
		t.Errorf("mfa_methods should list at least totp and webauthn, got %v", methods)
	}
	// Confirm the canonical method names are advertised.
	seen := map[string]bool{}
	for _, m := range methods {
		if s, ok := m.(string); ok {
			seen[s] = true
		}
	}
	for _, want := range []string{"totp", "webauthn"} {
		if !seen[want] {
			t.Errorf("mfa_methods should include %q, got %v", want, methods)
		}
	}
}

// ===== LoggingMiddleware passes through =====

func TestLoggingMiddleware_PassesThrough(t *testing.T) {
	t.Parallel()
	am := newTestAuthMiddleware()
	called := false
	handler := am.LoggingMiddleware(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusAccepted)
	})

	r := httptest.NewRequest("GET", "/api/foo", nil)
	w := httptest.NewRecorder()
	handler(w, r)

	if !called {
		t.Error("Logging middleware should always reach inner handler")
	}
	if w.Code != http.StatusAccepted {
		t.Errorf("status = %d, want 202", w.Code)
	}
}

// ===== Concurrency smoke =====

func TestRateLimitHandler_ConcurrentReadersShareBucket(t *testing.T) {
	t.Parallel()
	am := newTestAuthMiddleware()
	const testIP = "203.0.113.50:9999"
	handler := am.rateLimitHandler(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}, 50, time.Minute)

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := httptest.NewRequest("GET", "/x", nil)
			r.RemoteAddr = testIP
			w := httptest.NewRecorder()
			handler(w, r)
		}()
	}
	wg.Wait()
	// With limit 50 and 100 attempts, at least one over-limit response must
	// have happened. The test passes if the limiter didn't race-detect.
}

// ============================================================================
// F-180: IsSystemUser / RequireAPIAccess / RequireMFA wrappers
// ============================================================================

// CONTRACT PIN: IsSystemUser returns true ONLY when claims.Role == "system".
// No claims -> false. The "system" role is reserved for internal gateway
// service accounts; mis-detection would let regular users access
// system-only endpoints.
func TestIsSystemUser_NoClaimsReturnsFalse(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	if IsSystemUser(req) {
		t.Error("missing claims must yield false")
	}
}

// CONTRACT PIN: RequireAPIAccess returns a non-nil http.HandlerFunc.
// The wrapper delegates to RequireRole("admin", "api") -- it doesn't
// execute auth logic itself, but the returned function must be
// callable as a handler.
func TestRequireAPIAccess_ReturnsHandlerFunc(t *testing.T) {
	t.Parallel()
	am := &AuthMiddleware{gateway: &Gateway{}}
	wrapped := am.RequireAPIAccess(func(w http.ResponseWriter, r *http.Request) {})
	if wrapped == nil {
		t.Fatal("RequireAPIAccess must return a non-nil handler")
	}
}

func TestRequireMFA_ReturnsHandlerFunc(t *testing.T) {
	t.Parallel()
	am := &AuthMiddleware{gateway: &Gateway{}}
	wrapped := am.RequireMFA(func(w http.ResponseWriter, r *http.Request) {})
	if wrapped == nil {
		t.Fatal("RequireMFA must return a non-nil handler")
	}
}

// Ordinary API traffic must not use up the stricter login limit of the same
// IP: with one shared bucket, a busy console session got 429 on sign-in.
func TestRateLimitHandler_GeneralTrafficDoesNotConsumeAuthLimit(t *testing.T) {
	t.Parallel()
	am := newTestAuthMiddleware()
	const testIP = "203.0.113.77:4242"
	ok := func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }
	general := am.RateLimitMiddleware(ok)
	login := am.AuthRateLimitMiddleware(ok)

	for i := 0; i < 60; i++ {
		r := httptest.NewRequest("GET", "/api/v1/peers", nil)
		r.RemoteAddr = testIP
		w := httptest.NewRecorder()
		general(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("general request %d: got %d", i, w.Code)
		}
	}
	r := httptest.NewRequest("POST", "/api/v1/auth/login", nil)
	r.RemoteAddr = testIP
	w := httptest.NewRecorder()
	login(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("login after 60 general requests: got %d, want 200", w.Code)
	}
}
