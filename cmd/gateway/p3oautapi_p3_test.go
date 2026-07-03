package main

// Coverage for cmd/gateway/oauth_api.go
// Prefix: P3OautApi
//
// Only branches that return before touching g.oauthService are exercised
// here, so a zero-value *Gateway (oauthService == nil) is a safe receiver:
// OAuthCallbackHandler's early error/missing-param redirects, and the
// "missing claims" branches of the account-management handlers.

import (
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func p3oautapiNewGateway() *Gateway {
	return &Gateway{}
}

func TestP3OautApiOAuthCallbackHandlerErrorParam(t *testing.T) {
	g := p3oautapiNewGateway()

	req := httptest.NewRequest("GET", "/api/v1/auth/oauth/test/callback?error=access_denied&error_description=nope", nil)
	req = mux.SetURLVars(req, map[string]string{"provider": "test"})
	rec := httptest.NewRecorder()

	g.OAuthCallbackHandler(rec, req)

	if rec.Code != 307 {
		t.Fatalf("expected 307 redirect for oauth error param, got %d", rec.Code)
	}
}

func TestP3OautApiOAuthCallbackHandlerMissingCode(t *testing.T) {
	g := p3oautapiNewGateway()

	req := httptest.NewRequest("GET", "/api/v1/auth/oauth/test/callback", nil)
	req = mux.SetURLVars(req, map[string]string{"provider": "test"})
	rec := httptest.NewRecorder()

	g.OAuthCallbackHandler(rec, req)

	if rec.Code != 307 {
		t.Fatalf("expected 307 redirect for missing code, got %d", rec.Code)
	}
	loc := rec.Header().Get("Location")
	if loc == "" {
		t.Fatal("expected a Location header for the redirect")
	}
}

func TestP3OautApiOAuthCallbackHandlerMissingState(t *testing.T) {
	g := p3oautapiNewGateway()

	req := httptest.NewRequest("GET", "/api/v1/auth/oauth/test/callback?code=abc123", nil)
	req = mux.SetURLVars(req, map[string]string{"provider": "test"})
	rec := httptest.NewRecorder()

	g.OAuthCallbackHandler(rec, req)

	if rec.Code != 307 {
		t.Fatalf("expected 307 redirect for missing state, got %d", rec.Code)
	}
}

func TestP3OautApiGetUserOAuthAccountsHandlerNoClaims(t *testing.T) {
	g := p3oautapiNewGateway()

	req := httptest.NewRequest("GET", "/api/v1/user/oauth/accounts", nil)
	rec := httptest.NewRecorder()

	g.GetUserOAuthAccountsHandler(rec, req)

	if rec.Code != 500 {
		t.Fatalf("expected 500 for missing claims, got %d", rec.Code)
	}
}

func TestP3OautApiUnlinkOAuthAccountHandlerNoClaims(t *testing.T) {
	g := p3oautapiNewGateway()

	req := httptest.NewRequest("DELETE", "/api/v1/user/oauth/accounts/acc-1", nil)
	req = mux.SetURLVars(req, map[string]string{"account_id": "acc-1"})
	rec := httptest.NewRecorder()

	g.UnlinkOAuthAccountHandler(rec, req)

	if rec.Code != 500 {
		t.Fatalf("expected 500 for missing claims, got %d", rec.Code)
	}
}
