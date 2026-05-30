package main

// Validation-branch coverage tests for auth_endpoints.go (Phase F-105).
//
// Hits the method-not-allowed, JSON-decode, and field-required
// branches of the public auth handlers. The actual login/auth logic
// goes through Gateway.AuthLogin etc which we don't mock here --
// the branches reached are strictly the early-return paths.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// =========================================================================
// NewAuthEndpoints -- trivial constructor
// =========================================================================

func TestNewAuthEndpoints_BasicConstruction(t *testing.T) {
	t.Parallel()
	ae := NewAuthEndpoints(&Gateway{})
	if ae == nil {
		t.Fatal("constructor returned nil")
	}
}

// =========================================================================
// HandleLogin
// =========================================================================

func TestHandleLogin_RejectsNonPOST(t *testing.T) {
	t.Parallel()
	ae := NewAuthEndpoints(&Gateway{})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/login", nil)
	w := httptest.NewRecorder()
	ae.HandleLogin(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", w.Code)
	}
}

func TestHandleLogin_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	ae := NewAuthEndpoints(&Gateway{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
		bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	ae.HandleLogin(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid JSON format") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleLogin_MissingCredentialsReturns400(t *testing.T) {
	t.Parallel()
	ae := NewAuthEndpoints(&Gateway{})
	cases := []string{
		`{}`,
		`{"email":"a@b.com"}`,
		`{"password":"x"}`,
		`{"email":"","password":""}`,
	}
	for _, body := range cases {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
			bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		ae.HandleLogin(w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("body=%s expected 400, got %d", body, w.Code)
		}
		if !strings.Contains(w.Body.String(), "Email and password are required") {
			t.Errorf("body=%s unexpected msg: %s", body, w.Body.String())
		}
	}
}

// =========================================================================
// HandleLogout
// =========================================================================

func TestHandleLogout_RejectsNonPOST(t *testing.T) {
	t.Parallel()
	ae := NewAuthEndpoints(&Gateway{})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/logout", nil)
	w := httptest.NewRecorder()
	ae.HandleLogout(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", w.Code)
	}
}

// =========================================================================
// HandleRefreshToken
// =========================================================================

func TestHandleRefreshToken_RejectsNonPOST(t *testing.T) {
	t.Parallel()
	ae := NewAuthEndpoints(&Gateway{})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/refresh", nil)
	w := httptest.NewRecorder()
	ae.HandleRefreshToken(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", w.Code)
	}
}

// =========================================================================
// HandleChangePassword
// =========================================================================

func TestHandleChangePassword_RejectsNonPOST(t *testing.T) {
	t.Parallel()
	ae := NewAuthEndpoints(&Gateway{})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/change-password", nil)
	w := httptest.NewRecorder()
	ae.HandleChangePassword(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", w.Code)
	}
}

// REGRESSION GUARD: HandleChangePassword requires user-claims context,
// returns 401 without it. The middleware sets this; absent middleware,
// changing password requires auth.
func TestHandleChangePassword_MissingAuthContextReturns401(t *testing.T) {
	t.Parallel()
	ae := NewAuthEndpoints(&Gateway{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/change-password",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	ae.HandleChangePassword(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

// =========================================================================
// HandleAuthStatus -- typically GET, no method gate; skip.
// HandleAuthHealthCheck -- similar.
// =========================================================================
