package main

// Coverage tests for oauth_api.go input-validation branches
// (Phase F-239).
//
// CreateOAuthProviderHandler / UpdateOAuthProviderHandler require
// JWTClaims on the request context (the production middleware
// installs them) -- inject them via context.WithValue("user_claims").

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// claimsContext returns a context with a minimal JWTClaims set under
// the "user_claims" key -- mirrors what auth middleware does.
// auth_middleware.GetUserClaims reads context by the bare untyped
// string key "user_claims". A typed wrapper would not satisfy the
// equality compare in (*Context).Value, so we mirror the same bare
// string here (the type-collision risk doesn't apply in a unit test).
//
//nolint:staticcheck // SA1029: must match auth_middleware untyped key
func claimsContext(parent context.Context) context.Context {
	return context.WithValue(parent, ctxKeyUserClaims, &JWTClaims{
		UserID: "test-user",
		Email:  "t@t.example",
		Role:   "admin",
	})
}

// ---------------------------------------------------------------------------
// CreateOAuthProviderHandler
// ---------------------------------------------------------------------------

func TestCreateOAuthProvider_NoClaims_500(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.CreateOAuthProviderHandler(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

func TestCreateOAuthProvider_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = req.WithContext(claimsContext(req.Context()))
	w := httptest.NewRecorder()
	g.CreateOAuthProviderHandler(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestCreateOAuthProvider_MissingName_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	req = req.WithContext(claimsContext(req.Context()))
	w := httptest.NewRecorder()
	g.CreateOAuthProviderHandler(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "name") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestCreateOAuthProvider_MissingProviderType_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{"name":"google"}`))
	req = req.WithContext(claimsContext(req.Context()))
	w := httptest.NewRecorder()
	g.CreateOAuthProviderHandler(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Provider type") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestCreateOAuthProvider_MissingClientID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"name":"google","provider_type":"google"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	req = req.WithContext(claimsContext(req.Context()))
	w := httptest.NewRecorder()
	g.CreateOAuthProviderHandler(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Client ID") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestCreateOAuthProvider_MissingClientSecret_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"name":"google","provider_type":"google","client_id":"cid"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	req = req.WithContext(claimsContext(req.Context()))
	w := httptest.NewRecorder()
	g.CreateOAuthProviderHandler(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestCreateOAuthProvider_MissingAuthURL_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"name":"google","provider_type":"google","client_id":"cid","client_secret":"secret"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	req = req.WithContext(claimsContext(req.Context()))
	w := httptest.NewRecorder()
	g.CreateOAuthProviderHandler(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Authorization URL") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestCreateOAuthProvider_MissingTokenURL_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"name":"google","provider_type":"google","client_id":"cid","client_secret":"secret","auth_url":"https://x"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	req = req.WithContext(claimsContext(req.Context()))
	w := httptest.NewRecorder()
	g.CreateOAuthProviderHandler(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Token URL") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestCreateOAuthProvider_MissingUserInfoURL_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"name":"google","provider_type":"google","client_id":"cid","client_secret":"secret","auth_url":"https://x","token_url":"https://y"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	req = req.WithContext(claimsContext(req.Context()))
	w := httptest.NewRecorder()
	g.CreateOAuthProviderHandler(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "User info URL") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// UpdateOAuthProviderHandler
// ---------------------------------------------------------------------------

func TestUpdateOAuthProvider_NoClaims_500(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.UpdateOAuthProviderHandler(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

func TestUpdateOAuthProvider_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString("not-json"))
	req = req.WithContext(claimsContext(req.Context()))
	w := httptest.NewRecorder()
	g.UpdateOAuthProviderHandler(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
