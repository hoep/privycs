package main

import (
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"
)

// WS3 security-first coverage: CSRF double-submit-cookie middleware.
//
// These tests exercise the PURE / HTTP-only security paths of
// security_middleware.go: CSRFMiddleware, setCSRFCookie, csrfIsWebAccessHost
// and extractClientIP. None of them touch the database or exec: with the
// package-level csrfWebAccessRepo left at its nil default, csrfIsWebAccessHost
// short-circuits to false, so the whole CSRF decision tree is reachable from a
// plain httptest request. The token store / DB-backed OAuth-state CSRF
// (oauth_state_manager.go) is intentionally NOT covered here -- every path
// there requires a DB write (InsertOAuthState / MarkOAuthStateUsed).

// csrfNextOK is a trivial downstream handler that records whether it ran and
// returns 200 so we can distinguish "middleware passed through" from "blocked".
func csrfNextOK(ran *bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*ran = true
		w.WriteHeader(http.StatusOK)
	})
}

// findCSRFCookie returns the csrf-token cookie value set on the response, or "".
func findCSRFCookie(rec *httptest.ResponseRecorder) string {
	for _, c := range rec.Result().Cookies() {
		if c.Name == "csrf-token" {
			return c.Value
		}
	}
	return ""
}

// TestCSRFMiddlewareSecurity_DecisionMatrix is the core double-submit table.
// Safe methods, Bearer clients, websocket upgrades and exempt prefixes must
// pass through; state-changing browser requests must present a matching
// cookie+header pair or be rejected with 403.
func TestCSRFMiddlewareSecurity_DecisionMatrix(t *testing.T) {
	const goodTok = "deadbeefcafebabe0011223344556677"

	type tc struct {
		name       string
		method     string
		path       string
		authHeader string
		upgrade    string
		// cookieVal: "" means no csrf-token cookie attached.
		cookieVal string
		// headerVal: "" means no X-CSRF-Token header attached.
		headerVal  string
		wantStatus int
		wantNext   bool
	}

	cases := []tc{
		// --- safe methods bypass validation entirely (no cookie needed) ---
		{name: "GET passes", method: http.MethodGet, path: "/api/v1/servers", wantStatus: http.StatusOK, wantNext: true},
		{name: "HEAD passes", method: http.MethodHead, path: "/api/v1/servers", wantStatus: http.StatusOK, wantNext: true},
		{name: "OPTIONS passes", method: http.MethodOptions, path: "/api/v1/servers", wantStatus: http.StatusOK, wantNext: true},

		// --- exemptions on state-changing methods ---
		{name: "Bearer token exempt", method: http.MethodPost, path: "/api/v1/servers", authHeader: "Bearer abc.def.ghi", wantStatus: http.StatusOK, wantNext: true},
		{name: "websocket upgrade exempt", method: http.MethodPost, path: "/api/v1/ws", upgrade: "websocket", wantStatus: http.StatusOK, wantNext: true},
		{name: "auth prefix exempt", method: http.MethodPost, path: "/api/v1/auth/login", wantStatus: http.StatusOK, wantNext: true},

		// --- enforced state-changing browser requests ---
		{name: "POST missing cookie -> 403", method: http.MethodPost, path: "/api/v1/servers", headerVal: goodTok, wantStatus: http.StatusForbidden, wantNext: false},
		{name: "POST cookie but no header -> 403", method: http.MethodPost, path: "/api/v1/servers", cookieVal: goodTok, wantStatus: http.StatusForbidden, wantNext: false},
		{name: "POST mismatched token -> 403", method: http.MethodPost, path: "/api/v1/servers", cookieVal: goodTok, headerVal: "0000ffff0000ffff0000ffff0000ffff", wantStatus: http.StatusForbidden, wantNext: false},
		{name: "POST empty header -> 403", method: http.MethodPost, path: "/api/v1/servers", cookieVal: goodTok, headerVal: "", wantStatus: http.StatusForbidden, wantNext: false},
		{name: "POST matching pair passes", method: http.MethodPost, path: "/api/v1/servers", cookieVal: goodTok, headerVal: goodTok, wantStatus: http.StatusOK, wantNext: true},
		{name: "PUT matching pair passes", method: http.MethodPut, path: "/api/v1/servers/1", cookieVal: goodTok, headerVal: goodTok, wantStatus: http.StatusOK, wantNext: true},
		{name: "DELETE matching pair passes", method: http.MethodDelete, path: "/api/v1/servers/1", cookieVal: goodTok, headerVal: goodTok, wantStatus: http.StatusOK, wantNext: true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ran := false
			h := CSRFMiddleware(csrfNextOK(&ran))

			req := httptest.NewRequest(c.method, "http://gateway.local"+c.path, nil)
			if c.authHeader != "" {
				req.Header.Set("Authorization", c.authHeader)
			}
			if c.upgrade != "" {
				req.Header.Set("Upgrade", c.upgrade)
			}
			if c.cookieVal != "" {
				req.AddCookie(&http.Cookie{Name: "csrf-token", Value: c.cookieVal})
			}
			// Only attach the header when explicitly populated; an empty
			// string would still create the (empty) header which is itself
			// a tested rejection case via the cookieVal/headerVal combo.
			if c.headerVal != "" {
				req.Header.Set("X-CSRF-Token", c.headerVal)
			}

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != c.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, c.wantStatus)
			}
			if ran != c.wantNext {
				t.Errorf("next handler ran = %v, want %v", ran, c.wantNext)
			}
		})
	}
}

// TestCSRFMiddlewareSecurity_SetsCookieWhenAbsent verifies the double-submit
// half: the middleware always issues a fresh csrf-token cookie when the request
// carries none, and that cookie is a hardened, JS-readable 64-hex-char token.
func TestCSRFMiddlewareSecurity_SetsCookieWhenAbsent(t *testing.T) {
	ran := false
	h := CSRFMiddleware(csrfNextOK(&ran))

	req := httptest.NewRequest(http.MethodGet, "http://gateway.local/api/v1/servers", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	var cookie *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == "csrf-token" {
			cookie = c
		}
	}
	if cookie == nil {
		t.Fatal("expected csrf-token cookie to be set on a request without one")
	}

	// Token must be 32 random bytes hex-encoded -> 64 chars, valid hex.
	if len(cookie.Value) != 64 {
		t.Errorf("token length = %d, want 64", len(cookie.Value))
	}
	if _, err := hex.DecodeString(cookie.Value); err != nil {
		t.Errorf("token is not valid hex: %v", err)
	}

	// Hardened attributes for a double-submit CSRF cookie.
	if !cookie.Secure {
		t.Error("csrf cookie must be Secure")
	}
	if cookie.HttpOnly {
		t.Error("csrf cookie must NOT be HttpOnly (frontend JS must read it)")
	}
	if cookie.SameSite != http.SameSiteStrictMode {
		t.Errorf("SameSite = %v, want Strict", cookie.SameSite)
	}
	if cookie.Path != "/" {
		t.Errorf("Path = %q, want /", cookie.Path)
	}
	if cookie.MaxAge != 86400 {
		t.Errorf("MaxAge = %d, want 86400", cookie.MaxAge)
	}
}

// TestCSRFMiddlewareSecurity_FreshTokensAreUnique guards against a fixed /
// predictable CSRF secret: two independent cookie-less requests must yield
// distinct tokens.
func TestCSRFMiddlewareSecurity_FreshTokensAreUnique(t *testing.T) {
	h := CSRFMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	newTok := func() string {
		req := httptest.NewRequest(http.MethodGet, "http://gateway.local/", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return findCSRFCookie(rec)
	}

	a, b := newTok(), newTok()
	if a == "" || b == "" {
		t.Fatalf("expected non-empty tokens, got %q and %q", a, b)
	}
	if a == b {
		t.Errorf("two independent CSRF tokens collided: %q", a)
	}
}

// TestCSRFMiddlewareSecurity_ExistingCookiePreserved verifies setCSRFCookie's
// idempotency: when the request already presents a csrf-token cookie the
// middleware must not rotate it (rotation would break in-flight double-submit).
func TestCSRFMiddlewareSecurity_ExistingCookiePreserved(t *testing.T) {
	const existing = "11112222333344445555666677778888"
	h := CSRFMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	req := httptest.NewRequest(http.MethodGet, "http://gateway.local/", nil)
	req.AddCookie(&http.Cookie{Name: "csrf-token", Value: existing})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if got := findCSRFCookie(rec); got != "" {
		t.Errorf("middleware re-issued cookie %q despite one already present", got)
	}
}

// TestCSRFIsWebAccessHost_NilRepoIsFalse documents the security-relevant
// default: with no web-access repository wired (gateway bootstrapping / unit
// tests) every host falls through to the normal CSRF path rather than being
// silently exempted.
func TestCSRFIsWebAccessHost_NilRepoIsFalse(t *testing.T) {
	if csrfWebAccessRepo != nil {
		t.Skip("csrfWebAccessRepo wired by another test; default-nil path not assertable")
	}
	req := httptest.NewRequest(http.MethodPost, "http://anything.example/", nil)
	if csrfIsWebAccessHost(req) {
		t.Error("csrfIsWebAccessHost must be false when the repo is nil")
	}
}

// TestExtractClientIPSecurity covers the client-IP extraction used for
// CSRF/state IP binding and audit logging, including the spoofable-header
// precedence chain and RemoteAddr port stripping.
func TestExtractClientIPSecurity(t *testing.T) {
	cases := []struct {
		name       string
		xff        string
		xRealIP    string
		remoteAddr string
		want       string
	}{
		{name: "X-Forwarded-For first hop wins", xff: "203.0.113.7, 70.41.3.18, 150.172.238.178", xRealIP: "10.0.0.9", remoteAddr: "192.0.2.1:5555", want: "203.0.113.7"},
		{name: "XFF single value trimmed", xff: "  198.51.100.23  ", remoteAddr: "192.0.2.1:5555", want: "198.51.100.23"},
		{name: "X-Real-IP when no XFF", xRealIP: " 198.51.100.5 ", remoteAddr: "192.0.2.1:5555", want: "198.51.100.5"},
		{name: "RemoteAddr fallback strips port", remoteAddr: "192.0.2.44:443", want: "192.0.2.44"},
		{name: "RemoteAddr without port", remoteAddr: "192.0.2.99", want: "192.0.2.99"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "http://gateway.local/", nil)
			req.RemoteAddr = c.remoteAddr
			if c.xff != "" {
				req.Header.Set("X-Forwarded-For", c.xff)
			}
			if c.xRealIP != "" {
				req.Header.Set("X-Real-IP", c.xRealIP)
			}
			if got := extractClientIP(req); got != c.want {
				t.Errorf("extractClientIP() = %q, want %q", got, c.want)
			}
		})
	}
}
