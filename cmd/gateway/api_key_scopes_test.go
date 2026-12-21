package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAPIKeyScopeAllowsMethod(t *testing.T) {
	cases := []struct {
		scopes []string
		method string
		want   bool
	}{
		{[]string{"read"}, http.MethodGet, true},
		{[]string{"read"}, http.MethodHead, true},
		{[]string{"read"}, http.MethodPost, false},
		{[]string{"read"}, http.MethodPut, false},
		{[]string{"read"}, http.MethodDelete, false},
		{nil, http.MethodPost, false}, // no scope counts as read
		{[]string{"unknown"}, http.MethodPatch, false},
		{[]string{"write"}, http.MethodPost, true},
		{[]string{"read", "write"}, http.MethodDelete, true},
		{[]string{"admin"}, http.MethodPut, true},
	}
	for _, c := range cases {
		if got := apiKeyScopeAllowsMethod(c.scopes, c.method); got != c.want {
			t.Errorf("scopes %v %s: got %v, want %v", c.scopes, c.method, got, c.want)
		}
	}
}

func TestAPIKeyScopeAllowsRoles(t *testing.T) {
	adminOnly := []string{"admin"}
	systemOrAdmin := []string{"admin", "system"}
	selfService := []string{"admin", "user"}
	apiAccess := []string{"admin", "api"}

	if apiKeyScopeAllowsRoles([]string{"write"}, adminOnly) {
		t.Error("a write key must not reach an admin-only route")
	}
	if apiKeyScopeAllowsRoles([]string{"read"}, systemOrAdmin) {
		t.Error("a read key must not reach an admin/system route")
	}
	if !apiKeyScopeAllowsRoles([]string{"admin"}, adminOnly) {
		t.Error("an admin key must reach an admin-only route")
	}
	if !apiKeyScopeAllowsRoles([]string{"read"}, selfService) {
		t.Error("a read key must reach a route the user role may use")
	}
	if !apiKeyScopeAllowsRoles([]string{"read"}, apiAccess) {
		t.Error("a read key must reach a route the api role may use")
	}
}

// enforceRole refuses an admin-only route to an admin's key without the admin
// scope, and lets the same route through for a session or an admin key.
func TestEnforceRole_APIKeyNeedsAdminScopeForAdminRoutes(t *testing.T) {
	am := &AuthMiddleware{}
	adminClaims := &JWTClaims{UserID: "admin-1", Role: "admin", SecurityLevel: "api_key"}

	run := func(scopes []string, isKey bool) int {
		ctx := withAuthenticatedUser(context.Background(), adminClaims)
		if isKey {
			ctx = context.WithValue(ctx, ctxKeyAPIKeyScopes, scopes)
		}
		r := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil).WithContext(ctx)
		w := httptest.NewRecorder()
		am.enforceRole(w, r, []string{"admin"}, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
		return w.Code
	}

	if got := run([]string{"read"}, true); got != http.StatusForbidden {
		t.Errorf("admin's read key on admin route: got %d, want 403", got)
	}
	if got := run([]string{"write"}, true); got != http.StatusForbidden {
		t.Errorf("admin's write key on admin route: got %d, want 403", got)
	}
	if got := run([]string{"admin"}, true); got != http.StatusOK {
		t.Errorf("admin key on admin route: got %d, want 200", got)
	}
	if got := run(nil, false); got != http.StatusOK {
		t.Errorf("admin session on admin route: got %d, want 200", got)
	}
}

// A key must not mint keys: a leaked read key could otherwise create an
// admin key that never expires.
func TestHandleCreateAPIKey_RefusedForAPIKeyCaller(t *testing.T) {
	g := &Gateway{}
	ctx := withAuthenticatedUser(context.Background(),
		&JWTClaims{UserID: "admin-1", Role: "admin", SecurityLevel: "api_key"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/api-keys",
		bytes.NewBufferString(`{"name":"escalate","scopes":["admin"]}`)).WithContext(ctx)
	w := httptest.NewRecorder()
	g.HandleCreateAPIKey(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("got %d, want 403: %s", w.Code, w.Body.String())
	}
}
