package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// TestP1OautApiGetCookieDomainFromConfig verifies the returned cookie domain
// invariant holds regardless of the host's actual config/privycs.json
// contents: either empty (host-only cookie) or a leading-dot domain.
func TestP1OautApiGetCookieDomainFromConfig(t *testing.T) {
	g := &Gateway{}
	domain := g.getCookieDomainFromConfig()
	if domain != "" && !strings.HasPrefix(domain, ".") {
		t.Fatalf("expected empty or dot-prefixed domain, got %q", domain)
	}
}

// TestP1OautApiGetFrontendURLFromConfig verifies a non-empty URL is always
// returned (either from config or the hostname-derived default).
func TestP1OautApiGetFrontendURLFromConfig(t *testing.T) {
	g := &Gateway{}
	url := g.getFrontendURLFromConfig()
	if url == "" {
		t.Fatal("expected a non-empty frontend URL")
	}
}

// TestP1OautApiOAuthCallbackHandlerErrorParam verifies the OAuth error query
// parameter short-circuits with a redirect before any oauthService call.
func TestP1OautApiOAuthCallbackHandlerErrorParam(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/oauth/callback/google?error=access_denied", nil)
	req = mux.SetURLVars(req, map[string]string{"provider": "google"})
	rec := httptest.NewRecorder()

	g.OAuthCallbackHandler(rec, req)

	if rec.Code != http.StatusTemporaryRedirect {
		t.Fatalf("expected 307, got %d", rec.Code)
	}
}

// TestP1OautApiOAuthCallbackHandlerMissingCode verifies a missing "code" query
// parameter short-circuits with a redirect before any oauthService call.
func TestP1OautApiOAuthCallbackHandlerMissingCode(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/oauth/callback/google?state=abc", nil)
	req = mux.SetURLVars(req, map[string]string{"provider": "google"})
	rec := httptest.NewRecorder()

	g.OAuthCallbackHandler(rec, req)

	if rec.Code != http.StatusTemporaryRedirect {
		t.Fatalf("expected 307, got %d", rec.Code)
	}
	loc := rec.Header().Get("Location")
	if !strings.Contains(loc, "missing_code") {
		t.Fatalf("expected redirect location to mention missing_code, got %q", loc)
	}
}

// TestP1OautApiOAuthCallbackHandlerMissingState verifies a missing "state" query
// parameter short-circuits with a redirect before any oauthService call.
func TestP1OautApiOAuthCallbackHandlerMissingState(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/oauth/callback/google?code=abc", nil)
	req = mux.SetURLVars(req, map[string]string{"provider": "google"})
	rec := httptest.NewRecorder()

	g.OAuthCallbackHandler(rec, req)

	if rec.Code != http.StatusTemporaryRedirect {
		t.Fatalf("expected 307, got %d", rec.Code)
	}
	loc := rec.Header().Get("Location")
	if !strings.Contains(loc, "missing_state") {
		t.Fatalf("expected redirect location to mention missing_state, got %q", loc)
	}
}

// TestP1OautApiGetUserOAuthAccountsHandlerNoClaims verifies missing user claims
// in the request context yield 500 before any DB call.
func TestP1OautApiGetUserOAuthAccountsHandlerNoClaims(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/oauth/accounts", nil)
	rec := httptest.NewRecorder()

	g.GetUserOAuthAccountsHandler(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// TestP1OautApiUnlinkOAuthAccountHandlerNoClaims verifies missing user claims in
// the request context yield 500 before any DB call.
func TestP1OautApiUnlinkOAuthAccountHandlerNoClaims(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/oauth/accounts/acc-1", nil)
	req = mux.SetURLVars(req, map[string]string{"account_id": "acc-1"})
	rec := httptest.NewRecorder()

	g.UnlinkOAuthAccountHandler(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}
