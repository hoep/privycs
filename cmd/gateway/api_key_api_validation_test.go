package main

// Coverage tests for api_key_api.go input-validation branches that
// return BEFORE the DB call (Phase F-242).

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// apikeyClaimsCtx mirrors auth_middleware: stash JWTClaims under bare
// untyped string "user_claims". See oauth_api_validation_test.go for
// the rationale on using the untyped string verbatim.
//
//nolint:staticcheck // SA1029: must match auth_middleware untyped key
func apikeyClaimsCtx(parent context.Context, role string) context.Context {
	return context.WithValue(parent, ctxKeyUserClaims, &JWTClaims{
		UserID: "test-user",
		Email:  "t@t.example",
		Role:   role,
	})
}

// ---------------------------------------------------------------------------
// HandleCreateAPIKey
// ---------------------------------------------------------------------------

func TestHandleCreateAPIKey_NoClaims_401(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandleCreateAPIKey(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d", w.Code)
	}
}

func TestHandleCreateAPIKey_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = req.WithContext(apikeyClaimsCtx(req.Context(), "admin"))
	w := httptest.NewRecorder()
	g.HandleCreateAPIKey(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCreateAPIKey_MissingName_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	req = req.WithContext(apikeyClaimsCtx(req.Context(), "admin"))
	w := httptest.NewRecorder()
	g.HandleCreateAPIKey(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "name is required") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// CONTRACT PIN: name must be ≤ 255 chars to fit the DB column. The
// HTTP layer rejects oversized names with a clean 400 instead of
// letting Postgres return an opaque constraint error.
func TestHandleCreateAPIKey_NameTooLong_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	big := strings.Repeat("x", 256)
	body := `{"name":"` + big + `"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	req = req.WithContext(apikeyClaimsCtx(req.Context(), "admin"))
	w := httptest.NewRecorder()
	g.HandleCreateAPIKey(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "255") {
		t.Errorf("wording must reference 255 limit: %s", w.Body.String())
	}
}

// CONTRACT PIN: scope allow-list is {read, write, admin}. Unknown
// scope -> 400 with the allow-list spelled out in the error body --
// the frontend surfaces it verbatim in the scope picker tooltip.
func TestHandleCreateAPIKey_InvalidScope_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"name":"k","scopes":["telepathy"]}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	req = req.WithContext(apikeyClaimsCtx(req.Context(), "admin"))
	w := httptest.NewRecorder()
	g.HandleCreateAPIKey(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "telepathy") ||
		!strings.Contains(w.Body.String(), "read, write, admin") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// CONTRACT PIN: non-admin requesting an admin-scoped key -> 403.
// This is a horizontal-privilege guard before any DB work happens.
func TestHandleCreateAPIKey_NonAdminAskingForAdminScope_403(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"name":"k","scopes":["admin"]}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	req = req.WithContext(apikeyClaimsCtx(req.Context(), "user"))
	w := httptest.NewRecorder()
	g.HandleCreateAPIKey(w, req)
	if w.Code != http.StatusForbidden {
		t.Errorf("want 403, got %d", w.Code)
	}
}

// CONTRACT PIN: non-admin requesting a key for a different user_id
// -> 403, also before DB work.
func TestHandleCreateAPIKey_NonAdminTargetingOtherUser_403(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"name":"k","user_id":"someone-else"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	req = req.WithContext(apikeyClaimsCtx(req.Context(), "user"))
	w := httptest.NewRecorder()
	g.HandleCreateAPIKey(w, req)
	if w.Code != http.StatusForbidden {
		t.Errorf("want 403, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleListAPIKeys
// ---------------------------------------------------------------------------

func TestHandleListAPIKeys_NoClaims_401(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleListAPIKeys(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleRevokeAPIKey
// ---------------------------------------------------------------------------

func TestHandleRevokeAPIKey_NoClaims_401(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleRevokeAPIKey(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d", w.Code)
	}
}

func TestHandleRevokeAPIKey_MissingID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = req.WithContext(apikeyClaimsCtx(req.Context(), "admin"))
	req = mux.SetURLVars(req, map[string]string{"id": ""})
	w := httptest.NewRecorder()
	g.HandleRevokeAPIKey(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
