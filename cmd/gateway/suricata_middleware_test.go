package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// ============================================================================
// suricata_middleware.go tests
//
// IMPORTANT SCOPE NOTE: The task brief described this file as IP-ban /
// blocklist / whitelist middleware. It is NOT. cmd/gateway/suricata_middleware.go
// implements four security middlewares for the Suricata HTTP API:
//   - SuricataAuthMiddleware.AuthenticateAdmin (JWT Bearer + admin RBAC)
//   - ValidateRequest                          (Content-Type + query sanitization)
//   - RateLimiter.RateLimitMiddleware          (token bucket, per-user)
//   - CORSMiddleware                           (strict origin allowlist)
//
// These tests assert the REAL security properties of that code: that an
// unauthenticated / non-admin request is BLOCKED (never reaches the next
// handler) and that an authenticated admin passes through. No DB is touched;
// tokens are minted with a real JWTManager so the jwtManager fallback path in
// Gateway.ValidateAuthToken exercises genuine signature verification.
// ============================================================================

// newSuricataTestGatewayWithRole builds a Gateway whose jwtManager mints and
// validates real JWTs, plus a signed token for the given role. SessionID is
// intentionally empty so AuthenticateAdmin's session-activity branch (which
// would touch the nil authManager) is skipped.
func newSuricataTestGatewayWithRole(t *testing.T, role string) (*Gateway, string) {
	t.Helper()
	jm := NewJWTManager("test-secret-at-least-32-characters-long!!", 15*time.Minute)
	token, err := jm.GenerateToken("user-1", "admin@example.com", role, 15*time.Minute)
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}
	// authManager left nil on purpose: ValidateAuthToken falls through to jwtManager.
	g := &Gateway{jwtManager: jm}
	return g, token
}

// passThroughHandler records whether the next handler in the chain was reached.
func passThroughHandler(reached *bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*reached = true
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
}

// ---------------------------------------------------------------------------
// AuthenticateAdmin
// ---------------------------------------------------------------------------

func TestSuricataMW_AuthenticateAdmin_MissingHeader_Blocked(t *testing.T) {
	g, _ := newSuricataTestGatewayWithRole(t, "admin")
	mw := NewSuricataAuthMiddleware(g)

	reached := false
	h := mw.AuthenticateAdmin(passThroughHandler(&reached))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/suricata/rules", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if reached {
		t.Fatalf("SECURITY: request with no Authorization header reached the protected handler")
	}
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for missing auth header, got %d", rec.Code)
	}
}

func TestSuricataMW_AuthenticateAdmin_NonBearer_Blocked(t *testing.T) {
	g, _ := newSuricataTestGatewayWithRole(t, "admin")
	mw := NewSuricataAuthMiddleware(g)

	reached := false
	h := mw.AuthenticateAdmin(passThroughHandler(&reached))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/suricata/rules", nil)
	req.Header.Set("Authorization", "Basic abc123") // wrong scheme
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if reached {
		t.Fatalf("SECURITY: non-Bearer auth reached the protected handler")
	}
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for non-Bearer scheme, got %d", rec.Code)
	}
}

func TestSuricataMW_AuthenticateAdmin_EmptyBearer_Blocked(t *testing.T) {
	g, _ := newSuricataTestGatewayWithRole(t, "admin")
	mw := NewSuricataAuthMiddleware(g)

	reached := false
	h := mw.AuthenticateAdmin(passThroughHandler(&reached))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/suricata/rules", nil)
	req.Header.Set("Authorization", "Bearer ")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if reached {
		t.Fatalf("SECURITY: empty Bearer token reached the protected handler")
	}
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for empty Bearer token, got %d", rec.Code)
	}
}

func TestSuricataMW_AuthenticateAdmin_InvalidToken_Blocked_FailsClosed(t *testing.T) {
	g, _ := newSuricataTestGatewayWithRole(t, "admin")
	mw := NewSuricataAuthMiddleware(g)

	reached := false
	h := mw.AuthenticateAdmin(passThroughHandler(&reached))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/suricata/rules", nil)
	// A garbage token that will not verify against the JWT secret.
	req.Header.Set("Authorization", "Bearer not.a.real.jwt")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	// Fails CLOSED: token validation error -> 401, handler not reached.
	if reached {
		t.Fatalf("SECURITY: forged/invalid token reached the protected handler (fail-OPEN!)")
	}
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for invalid token, got %d", rec.Code)
	}
}

func TestSuricataMW_AuthenticateAdmin_LegacyAgentToken_Rejected(t *testing.T) {
	g, _ := newSuricataTestGatewayWithRole(t, "admin")
	mw := NewSuricataAuthMiddleware(g)

	reached := false
	h := mw.AuthenticateAdmin(passThroughHandler(&reached))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/suricata/rules", nil)
	// P0-2 regression guard: the "agent-token-" bypass must stay closed.
	req.Header.Set("Authorization", "Bearer agent-token-anythinggoeshere")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if reached {
		t.Fatalf("SECURITY: legacy agent-token- prefix authenticated (auth bypass!)")
	}
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for legacy agent-token-, got %d", rec.Code)
	}
}

func TestSuricataMW_AuthenticateAdmin_NonAdminRole_Forbidden(t *testing.T) {
	g, token := newSuricataTestGatewayWithRole(t, "user") // valid token, wrong role
	mw := NewSuricataAuthMiddleware(g)

	reached := false
	h := mw.AuthenticateAdmin(passThroughHandler(&reached))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/suricata/rules", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if reached {
		t.Fatalf("SECURITY: non-admin (valid) token reached the admin handler (RBAC bypass!)")
	}
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin role, got %d", rec.Code)
	}
}

func TestSuricataMW_AuthenticateAdmin_ValidAdmin_PassesThrough(t *testing.T) {
	g, token := newSuricataTestGatewayWithRole(t, "admin")
	mw := NewSuricataAuthMiddleware(g)

	reached := false
	var gotClaims *JWTClaims
	h := mw.AuthenticateAdmin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
		if c, ok := r.Context().Value(ctxKeyUserClaims).(*JWTClaims); ok {
			gotClaims = c
		}
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/suricata/rules", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if !reached {
		t.Fatalf("valid admin token did NOT reach the handler (got %d)", rec.Code)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid admin, got %d", rec.Code)
	}
	if gotClaims == nil || gotClaims.Role != "admin" {
		t.Fatalf("admin claims not injected into request context: %+v", gotClaims)
	}
}

// ---------------------------------------------------------------------------
// ValidateRequest
// ---------------------------------------------------------------------------

func TestSuricataMW_ValidateRequest_BadContentType_Rejected(t *testing.T) {
	reached := false
	h := ValidateRequest(passThroughHandler(&reached))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/suricata/rules",
		strings.NewReader("<xml/>"))
	req.Header.Set("Content-Type", "application/xml")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if reached {
		t.Fatalf("POST with non-JSON Content-Type reached the handler")
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for non-JSON Content-Type, got %d", rec.Code)
	}
}

func TestSuricataMW_ValidateRequest_ValidJSON_PassesThrough(t *testing.T) {
	reached := false
	h := ValidateRequest(passThroughHandler(&reached))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/suricata/rules",
		strings.NewReader(`{"a":1}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if !reached {
		t.Fatalf("valid JSON POST did not reach the handler (got %d)", rec.Code)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestSuricataMW_ValidateRequest_GetAlwaysPasses(t *testing.T) {
	// GET requests are not Content-Type validated.
	reached := false
	h := ValidateRequest(passThroughHandler(&reached))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/suricata/rules?q=foo", nil)
	req.Header.Set("Content-Type", "application/xml") // ignored for GET
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if !reached {
		t.Fatalf("GET request was blocked by ValidateRequest")
	}
}

func TestSuricataMW_ValidateRequest_SanitizesScriptInQuery(t *testing.T) {
	var seenQuery string
	h := ValidateRequest(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenQuery = r.URL.Query().Get("name")
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/suricata/rules?name=%3Cscript%3Ealert(1)%3C/script%3E", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if strings.Contains(seenQuery, "<script>") || strings.Contains(seenQuery, "</script>") {
		t.Fatalf("query sanitization failed to strip <script> tags: %q", seenQuery)
	}
}

// ---------------------------------------------------------------------------
// RateLimitMiddleware (token bucket)
// ---------------------------------------------------------------------------

func TestSuricataMW_RateLimit_AllowsThenBlocks(t *testing.T) {
	// globalLimit of 2 -> bucket starts with 2 tokens. The 3rd request in the
	// same minute must be rejected with 429.
	rl := NewRateLimiter(2, time.Minute)
	defer rl.Stop()

	reachCount := 0
	h := rl.RateLimitMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reachCount++
		w.WriteHeader(http.StatusOK)
	}))

	// Share a single bucket key by injecting identical user_claims each time.
	doReq := func() int {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/suricata/rules", nil)
		ctx := context.WithValue(req.Context(), ctxKeyUserClaims, &JWTClaims{UserID: "rate-user"})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req.WithContext(ctx))
		return rec.Code
	}

	if c := doReq(); c != http.StatusOK {
		t.Fatalf("req 1 expected 200, got %d", c)
	}
	if c := doReq(); c != http.StatusOK {
		t.Fatalf("req 2 expected 200, got %d", c)
	}
	if c := doReq(); c != http.StatusTooManyRequests {
		t.Fatalf("req 3 expected 429 (rate limit), got %d", c)
	}
	if reachCount != 2 {
		t.Fatalf("expected exactly 2 requests to reach handler, got %d", reachCount)
	}
}

// ---------------------------------------------------------------------------
// CORSMiddleware
// ---------------------------------------------------------------------------

func TestSuricataMW_CORS_DisallowedOrigin_NoACAOHeader(t *testing.T) {
	allowedWSOrigins = []string{"https://app.privycs.com"}
	reached := false
	h := CORSMiddleware(passThroughHandler(&reached))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/suricata/rules", nil)
	req.Header.Set("Origin", "https://evil.example.com")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("SECURITY: disallowed origin echoed in ACAO header: %q (no wildcard fallback expected)", got)
	}
	if !reached {
		t.Fatalf("non-OPTIONS request should still pass through to handler")
	}
}

func TestSuricataMW_CORS_AllowedOrigin_EchoesHeader(t *testing.T) {
	allowedWSOrigins = []string{"https://app.privycs.com"}
	reached := false
	h := CORSMiddleware(passThroughHandler(&reached))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/suricata/rules", nil)
	req.Header.Set("Origin", "https://app.privycs.com")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://app.privycs.com" {
		t.Fatalf("allowed origin not echoed in ACAO header, got %q", got)
	}
	if rec.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Fatalf("expected credentials header set")
	}
}

func TestSuricataMW_CORS_Preflight_204_NoNext(t *testing.T) {
	allowedWSOrigins = []string{"https://app.privycs.com"}
	reached := false
	h := CORSMiddleware(passThroughHandler(&reached))

	req := httptest.NewRequest(http.MethodOptions, "/api/v1/suricata/rules", nil)
	req.Header.Set("Origin", "https://app.privycs.com")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if reached {
		t.Fatalf("OPTIONS preflight should NOT reach the next handler")
	}
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 for OPTIONS preflight, got %d", rec.Code)
	}
}

// ---------------------------------------------------------------------------
// Error-response shape sanity (sendUnauthorized envelope)
// ---------------------------------------------------------------------------

func TestSuricataMW_ErrorResponseShape(t *testing.T) {
	g, _ := newSuricataTestGatewayWithRole(t, "admin")
	mw := NewSuricataAuthMiddleware(g)
	h := mw.AuthenticateAdmin(passThroughHandler(new(bool)))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/suricata/rules", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("expected JSON content type on error, got %q", ct)
	}
	var er ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &er); err != nil {
		t.Fatalf("error body not valid JSON: %v", err)
	}
	if er.Status != "error" || er.Code != "UNAUTHORIZED" {
		t.Fatalf("unexpected error envelope: %+v", er)
	}
}
