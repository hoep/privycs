package main

// Coverage tests for cmd/gateway/auth_endpoints.go (Phase P3 batch).
// Prefix: P3AuthEndp
//
// Covers:
//   - getCookieDomainFromRequest: pure host -> cookie-domain derivation
//   - sendInternalError: thin wrapper around sendErrorResponse
//   - HandleChangePassword: validation branches that return before the
//     gateway.AuthChangePassword call (bad JSON and missing-fields, both
//     reached only once user claims are present in the request context --
//     the method-not-allowed and missing-auth-context branches are already
//     covered by auth_endpoints_validation_test.go)

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ============================================================================
// getCookieDomainFromRequest -- pure
// ============================================================================

func TestP3AuthEndp_GetCookieDomainFromRequest_ThreeLabelHost(t *testing.T) {
	t.Parallel()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Host = "app.vpn.privycs.com"
	got := getCookieDomainFromRequest(r)
	if got != ".vpn.privycs.com" {
		t.Errorf("expected '.vpn.privycs.com', got %q", got)
	}
}

func TestP3AuthEndp_GetCookieDomainFromRequest_TwoLabelHost(t *testing.T) {
	t.Parallel()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Host = "privycs.com"
	got := getCookieDomainFromRequest(r)
	if got != ".privycs.com" {
		t.Errorf("expected '.privycs.com', got %q", got)
	}
}

func TestP3AuthEndp_GetCookieDomainFromRequest_SingleLabelHost_NoPrefix(t *testing.T) {
	t.Parallel()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Host = "localhost"
	got := getCookieDomainFromRequest(r)
	if got != "" {
		t.Errorf("expected empty string for single-label host, got %q", got)
	}
}

func TestP3AuthEndp_GetCookieDomainFromRequest_StripsPort(t *testing.T) {
	t.Parallel()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Host = "app.privycs.com:8443"
	got := getCookieDomainFromRequest(r)
	if got != ".privycs.com" {
		t.Errorf("expected '.privycs.com' (port stripped), got %q", got)
	}
}

func TestP3AuthEndp_GetCookieDomainFromRequest_LocalhostWithPort_NoPrefix(t *testing.T) {
	t.Parallel()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Host = "localhost:3000"
	got := getCookieDomainFromRequest(r)
	if got != "" {
		t.Errorf("expected empty string for localhost:port, got %q", got)
	}
}

// ============================================================================
// sendInternalError
// ============================================================================

func TestP3AuthEndp_SendInternalError_Returns500WithMessage(t *testing.T) {
	t.Parallel()
	ae := NewAuthEndpoints(&Gateway{})
	w := httptest.NewRecorder()
	ae.sendInternalError(w, "boom happened")
	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "boom happened") {
		t.Errorf("expected body to contain the message, got %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"success":false`) {
		t.Errorf("expected success=false in body, got %s", w.Body.String())
	}
}

// ============================================================================
// HandleChangePassword -- validation branches reached only with auth context
// ============================================================================

func p3AuthEndpRequestWithClaims(method, body string) *http.Request {
	req := httptest.NewRequest(method, "/api/v1/auth/change-password", bytes.NewBufferString(body))
	claims := &JWTClaims{UserID: "user-1", Email: "user1@example.com"}
	ctx := context.WithValue(req.Context(), ctxKeyUserClaims, claims)
	return req.WithContext(ctx)
}

func TestP3AuthEndp_HandleChangePassword_BadJSONWithAuthContext_400(t *testing.T) {
	t.Parallel()
	ae := NewAuthEndpoints(&Gateway{})
	req := p3AuthEndpRequestWithClaims(http.MethodPost, "{not-json")
	w := httptest.NewRecorder()
	ae.HandleChangePassword(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestP3AuthEndp_HandleChangePassword_MissingCurrentPassword_400(t *testing.T) {
	t.Parallel()
	ae := NewAuthEndpoints(&Gateway{})
	req := p3AuthEndpRequestWithClaims(http.MethodPost, `{"new_password":"newpass123"}`)
	w := httptest.NewRecorder()
	ae.HandleChangePassword(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "required") {
		t.Errorf("expected 'required' in body, got %s", w.Body.String())
	}
}

func TestP3AuthEndp_HandleChangePassword_MissingNewPassword_400(t *testing.T) {
	t.Parallel()
	ae := NewAuthEndpoints(&Gateway{})
	req := p3AuthEndpRequestWithClaims(http.MethodPost, `{"current_password":"oldpass123"}`)
	w := httptest.NewRecorder()
	ae.HandleChangePassword(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestP3AuthEndp_HandleChangePassword_BothEmpty_400(t *testing.T) {
	t.Parallel()
	ae := NewAuthEndpoints(&Gateway{})
	req := p3AuthEndpRequestWithClaims(http.MethodPost, `{"current_password":"","new_password":""}`)
	w := httptest.NewRecorder()
	ae.HandleChangePassword(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}
