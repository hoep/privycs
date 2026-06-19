package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// oauthAPITestGateway builds a *Gateway whose oauthService is backed by an
// sqlmock connection pool. Both oauthService and connectionPool are same-package
// fields, so we can wire them directly without a live database or full
// constructor. The returned mock drives every SQL expectation.
func oauthAPITestGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	svc, mock := newOAuthServiceWithMock(t)
	// CreateOAuthState reads config.StateExpiry; ensure a sane non-zero value so
	// freshly-minted states are not already expired.
	svc.config.StateExpiry = 10 * time.Minute
	return &Gateway{oauthService: svc}, mock
}

// providerRow returns a single-provider SELECT result for GetProvider, matching
// the 28-column order in providerSelectColumns(). enabled controls the Enabled
// flag; pkce=false avoids the extra PKCE branch.
func providerRow(id, ptype string, enabled bool) *sqlmock.Rows {
	now := time.Now()
	return sqlmock.NewRows(providerSelectColumns()).AddRow(
		id, "Test "+ptype, ptype, "client-"+id,
		"the-real-secret", "default-key",
		"https://idp.example.com/authorize",
		"https://idp.example.com/token",
		"https://idp.example.com/userinfo",
		`["openid","email"]`, "",
		"Sign in", "#000000", 100, nil, nil,
		nil, nil, 0, enabled, true, true, true, false /*pkce*/, true,
		now, now, "admin",
	)
}

const providerSelectRe = `SELECT id, name, provider_type, client_id, client_secret_encrypted`

// hasAuthCookie reports whether the response set an auth-token session cookie
// with a non-empty value. The central security invariant of every failure path
// below is that NO session cookie is issued.
func hasAuthCookie(rr *httptest.ResponseRecorder) bool {
	for _, c := range rr.Result().Cookies() {
		if c.Name == "auth-token" && c.Value != "" {
			return true
		}
	}
	return false
}

func newCallbackRequest(t *testing.T, provider string, q url.Values) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/oauth/callback/"+provider+"?"+q.Encode(), nil)
	return mux.SetURLVars(req, map[string]string{"provider": provider})
}

// --------------------------------------------------------------------------
// StartOAuthHandler — authorize/redirect initiation
// --------------------------------------------------------------------------

// SECURITY: the authorize handler must build a redirect to the provider's real
// auth_url carrying the expected OAuth params (client_id, redirect_uri, state,
// response_type=code). A correct authorize request is the anchor for the whole
// CSRF-protected flow.
func TestStartOAuthHandlerBuildsProviderRedirect(t *testing.T) {
	g, mock := oauthAPITestGateway(t)

	// StartOAuthHandler -> GetProvider (1), then CreateOAuthState -> GetProvider
	// (2, for PKCE check) + InsertOAuthState.
	mock.ExpectQuery(providerSelectRe).WithArgs("p1").WillReturnRows(providerRow("p1", "google", true))
	mock.ExpectQuery(providerSelectRe).WithArgs("p1").WillReturnRows(providerRow("p1", "google", true))
	mock.ExpectExec(`INSERT INTO oauth_states`).WillReturnResult(sqlmock.NewResult(1, 1))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/oauth/start/p1", nil)
	req = mux.SetURLVars(req, map[string]string{"provider": "p1"})
	rr := httptest.NewRecorder()

	g.StartOAuthHandler(rr, req)

	if rr.Code != http.StatusTemporaryRedirect {
		t.Fatalf("expected 307 redirect, got %d (body=%s)", rr.Code, rr.Body.String())
	}
	loc := rr.Header().Get("Location")
	if loc == "" {
		t.Fatalf("no Location header set")
	}
	u, err := url.Parse(loc)
	if err != nil {
		t.Fatalf("Location not a valid URL: %v", err)
	}
	if !strings.HasPrefix(loc, "https://idp.example.com/authorize?") {
		t.Fatalf("redirect not to provider auth_url: %s", loc)
	}
	qp := u.Query()
	if qp.Get("client_id") != "client-p1" {
		t.Fatalf("client_id missing/wrong: %q", qp.Get("client_id"))
	}
	if qp.Get("response_type") != "code" {
		t.Fatalf("response_type not 'code': %q", qp.Get("response_type"))
	}
	if qp.Get("state") == "" {
		t.Fatalf("state param missing — CSRF token not bound into authorize URL")
	}
	if !strings.Contains(qp.Get("redirect_uri"), "/api/v1/oauth/callback/p1") {
		t.Fatalf("redirect_uri wrong: %q", qp.Get("redirect_uri"))
	}
	// A successful authorize must NOT itself mint a session.
	if hasAuthCookie(rr) {
		t.Fatalf("authorize step issued a session cookie — it must not")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// SECURITY: a disabled provider must not start a login flow (403, no redirect to
// an IdP, no state minted).
func TestStartOAuthHandlerRejectsDisabledProvider(t *testing.T) {
	g, mock := oauthAPITestGateway(t)

	mock.ExpectQuery(providerSelectRe).WithArgs("p1").WillReturnRows(providerRow("p1", "google", false))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/oauth/start/p1", nil)
	req = mux.SetURLVars(req, map[string]string{"provider": "p1"})
	rr := httptest.NewRecorder()

	g.StartOAuthHandler(rr, req)

	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for disabled provider, got %d", rr.Code)
	}
	if rr.Header().Get("Location") != "" {
		t.Fatalf("disabled provider must not redirect to an IdP, got %q", rr.Header().Get("Location"))
	}
	if hasAuthCookie(rr) {
		t.Fatalf("disabled provider issued a session cookie")
	}
}

// SECURITY: an unknown provider id must 404, never start a flow.
func TestStartOAuthHandlerRejectsUnknownProvider(t *testing.T) {
	g, mock := oauthAPITestGateway(t)

	mock.ExpectQuery(providerSelectRe).WithArgs("ghost").
		WillReturnRows(sqlmock.NewRows(providerSelectColumns())) // ErrNoRows -> "not found"

	req := httptest.NewRequest(http.MethodGet, "/api/v1/oauth/start/ghost", nil)
	req = mux.SetURLVars(req, map[string]string{"provider": "ghost"})
	rr := httptest.NewRecorder()

	g.StartOAuthHandler(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown provider, got %d", rr.Code)
	}
	if hasAuthCookie(rr) {
		t.Fatalf("unknown provider issued a session cookie")
	}
}

// --------------------------------------------------------------------------
// OAuthCallbackHandler — CSRF / state validation & failure paths
// --------------------------------------------------------------------------

// SECURITY (CSRF): a callback with a code but NO state token must be rejected
// (login-CSRF protection). No session cookie may be issued.
func TestOAuthCallbackRejectsMissingState(t *testing.T) {
	g, _ := oauthAPITestGateway(t)

	q := url.Values{}
	q.Set("code", "auth-code-123")
	// deliberately omit "state"
	rr := httptest.NewRecorder()
	g.OAuthCallbackHandler(rr, newCallbackRequest(t, "p1", q))

	if rr.Code != http.StatusTemporaryRedirect {
		t.Fatalf("expected redirect, got %d", rr.Code)
	}
	if !strings.Contains(rr.Header().Get("Location"), "missing_state") {
		t.Fatalf("expected missing_state error redirect, got %q", rr.Header().Get("Location"))
	}
	if hasAuthCookie(rr) {
		t.Fatalf("CSRF FAILURE: session cookie issued for callback with no state token")
	}
}

// SECURITY (CSRF): a state token that does not resolve to a stored, unused,
// unexpired state row must be rejected. An attacker forging a callback with an
// arbitrary state value must not obtain a session.
func TestOAuthCallbackRejectsMismatchedState(t *testing.T) {
	g, mock := oauthAPITestGateway(t)

	// ValidateAndConsumeOAuthState looks the token up; no row -> invalid.
	mock.ExpectQuery(`FROM oauth_states\s+WHERE state_token = \$1`).
		WithArgs("attacker-supplied-state").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "state_token", "provider_id", "code_verifier", "code_challenge",
			"code_challenge_method", "original_url", "user_agent", "ip_address",
			"created_at", "expires_at", "used_at",
		})) // zero rows -> sql.ErrNoRows -> invalid state

	q := url.Values{}
	q.Set("code", "auth-code-123")
	q.Set("state", "attacker-supplied-state")
	rr := httptest.NewRecorder()
	g.OAuthCallbackHandler(rr, newCallbackRequest(t, "p1", q))

	if !strings.Contains(rr.Header().Get("Location"), "invalid_state") {
		t.Fatalf("expected invalid_state redirect, got %q", rr.Header().Get("Location"))
	}
	if hasAuthCookie(rr) {
		t.Fatalf("CSRF FAILURE: session cookie issued for callback with an unrecognised state token")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// SECURITY (CSRF / replay): an already-consumed state token (used_at set) must
// be rejected — protects against replay of a captured callback.
func TestOAuthCallbackRejectsAlreadyUsedState(t *testing.T) {
	g, mock := oauthAPITestGateway(t)

	now := time.Now()
	cols := []string{
		"id", "state_token", "provider_id", "code_verifier", "code_challenge",
		"code_challenge_method", "original_url", "user_agent", "ip_address",
		"created_at", "expires_at", "used_at",
	}
	mock.ExpectQuery(`FROM oauth_states\s+WHERE state_token = \$1`).
		WithArgs("used-token").
		WillReturnRows(sqlmock.NewRows(cols).AddRow(
			"st-1", "used-token", "p1", "", "", "", "/dashboard",
			"ua", "1.2.3.4", now.Add(-time.Minute), now.Add(time.Minute),
			now.Add(-30*time.Second), // used_at is non-NULL -> already used
		))

	q := url.Values{}
	q.Set("code", "auth-code-123")
	q.Set("state", "used-token")
	rr := httptest.NewRecorder()
	g.OAuthCallbackHandler(rr, newCallbackRequest(t, "p1", q))

	if !strings.Contains(rr.Header().Get("Location"), "invalid_state") {
		t.Fatalf("expected invalid_state redirect for replayed state, got %q", rr.Header().Get("Location"))
	}
	if hasAuthCookie(rr) {
		t.Fatalf("REPLAY FAILURE: session cookie issued for an already-used state token")
	}
}

// A callback with state but NO authorization code must be rejected before any
// token exchange. No session.
func TestOAuthCallbackRejectsMissingCode(t *testing.T) {
	g, _ := oauthAPITestGateway(t)

	q := url.Values{}
	q.Set("state", "some-state")
	// no "code"
	rr := httptest.NewRecorder()
	g.OAuthCallbackHandler(rr, newCallbackRequest(t, "p1", q))

	if !strings.Contains(rr.Header().Get("Location"), "missing_code") {
		t.Fatalf("expected missing_code redirect, got %q", rr.Header().Get("Location"))
	}
	if hasAuthCookie(rr) {
		t.Fatalf("session cookie issued for callback with no authorization code")
	}
}

// An explicit OAuth error param from the IdP (e.g. user denied consent) must be
// surfaced as a login error with no session.
func TestOAuthCallbackHandlesProviderError(t *testing.T) {
	g, _ := oauthAPITestGateway(t)

	q := url.Values{}
	q.Set("error", "access_denied")
	q.Set("error_description", "user denied")
	rr := httptest.NewRecorder()
	g.OAuthCallbackHandler(rr, newCallbackRequest(t, "p1", q))

	loc := rr.Header().Get("Location")
	if !strings.Contains(loc, "oauth_error") || !strings.Contains(loc, "access_denied") {
		t.Fatalf("expected oauth_error/access_denied redirect, got %q", loc)
	}
	if hasAuthCookie(rr) {
		t.Fatalf("session cookie issued despite provider returning an error")
	}
}

// SECURITY: when state validates but the provider was deleted/disappeared
// between authorize and callback, the flow must abort with no session — and
// crucially must NOT reach the live token exchange. We assert no cookie; the
// provider_not_found redirect proves it stopped before ExchangeCodeForToken.
func TestOAuthCallbackProviderGoneAfterValidState(t *testing.T) {
	g, mock := oauthAPITestGateway(t)

	now := time.Now()
	cols := []string{
		"id", "state_token", "provider_id", "code_verifier", "code_challenge",
		"code_challenge_method", "original_url", "user_agent", "ip_address",
		"created_at", "expires_at", "used_at",
	}
	// Valid, unused, unexpired state.
	mock.ExpectQuery(`FROM oauth_states\s+WHERE state_token = \$1`).
		WithArgs("good-token").
		WillReturnRows(sqlmock.NewRows(cols).AddRow(
			"st-9", "good-token", "p1", "", "", "", "/dashboard",
			"ua", "1.2.3.4", now.Add(-time.Minute), now.Add(time.Minute), nil,
		))
	// MarkOAuthStateUsed (consume).
	mock.ExpectExec(`UPDATE oauth_states SET used_at`).WillReturnResult(sqlmock.NewResult(0, 1))
	// GetProvider during callback -> not found.
	mock.ExpectQuery(providerSelectRe).WithArgs("p1").
		WillReturnRows(sqlmock.NewRows(providerSelectColumns()))

	q := url.Values{}
	q.Set("code", "auth-code-123")
	q.Set("state", "good-token")
	rr := httptest.NewRecorder()
	g.OAuthCallbackHandler(rr, newCallbackRequest(t, "p1", q))

	if !strings.Contains(rr.Header().Get("Location"), "provider_not_found") {
		t.Fatalf("expected provider_not_found redirect, got %q", rr.Header().Get("Location"))
	}
	if hasAuthCookie(rr) {
		t.Fatalf("session cookie issued although provider no longer exists")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// --------------------------------------------------------------------------
// Provider list/get endpoints — secret-leak protection
// --------------------------------------------------------------------------

// SECURITY: the public providers list must never expose client_secret (or any
// secret-bearing field) — it is served unauthenticated to the login page.
func TestGetOAuthProvidersHandlerPublicHidesSecret(t *testing.T) {
	g, mock := oauthAPITestGateway(t)

	now := time.Now()
	rows := sqlmock.NewRows(listSelectColumns()).AddRow(
		"p1", "Google", "google", "client-abc",
		"https://a/auth", "https://a/token", "https://a/userinfo",
		`["openid"]`, nil,
		"Sign in", "#111", 100, nil, nil, nil, nil, 0, true, true, true, true, false, true,
		now, now, nil,
	)
	mock.ExpectQuery(`FROM oauth_providers\s+WHERE enabled = true`).WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/oauth/providers?enabled_only=true", nil)
	rr := httptest.NewRecorder()
	g.GetOAuthProvidersHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	if strings.Contains(body, "client_secret") || strings.Contains(body, "the-real-secret") {
		t.Fatalf("PUBLIC LEAK: providers list exposed client secret material: %s", body)
	}
	// Sanity: it still returns the provider for the login page.
	if !strings.Contains(body, `"provider_type":"google"`) {
		t.Fatalf("expected provider in public list, got %s", body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// SECURITY: the admin single-provider GET must strip ClientSecret from the
// response even though GetProvider surfaces it internally.
func TestGetOAuthProviderHandlerStripsSecret(t *testing.T) {
	g, mock := oauthAPITestGateway(t)

	mock.ExpectQuery(providerSelectRe).WithArgs("p1").WillReturnRows(providerRow("p1", "google", true))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/oauth/providers/p1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "p1"})
	rr := httptest.NewRecorder()
	g.GetOAuthProviderHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", rr.Code, rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), "the-real-secret") {
		t.Fatalf("ADMIN LEAK: single-provider response exposed client secret: %s", rr.Body.String())
	}
}

func TestGetOAuthProviderHandlerNotFound(t *testing.T) {
	g, mock := oauthAPITestGateway(t)

	mock.ExpectQuery(providerSelectRe).WithArgs("ghost").
		WillReturnRows(sqlmock.NewRows(providerSelectColumns())) // ErrNoRows -> not found

	req := httptest.NewRequest(http.MethodGet, "/api/v1/oauth/providers/ghost", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "ghost"})
	rr := httptest.NewRecorder()
	g.GetOAuthProviderHandler(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown provider, got %d", rr.Code)
	}
}
