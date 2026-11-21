package main

// Tests for the guard on the read-only agent metrics routes.
//
// Background: a read-only consumer (a home-automation status tile) authenticates
// with an API key whose user carries role "api". RequireAdmin checks the USER
// ROLE, not the key's permission, so every metrics route answered 403. A display
// tile should not need admin rights over the VPN platform, so the read-only GET
// routes moved to RequireAPIAccess (admin + api).
//
// The dangerous half of that change is the write side: role "api" must gain
// read access WITHOUT gaining anything else. These tests pin both directions,
// plus the admin regression -- an existing admin must be unaffected.

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

// readOnlyMetricsRoutes are the routes RegisterAgentMetricsRoutes registers.
// All are GET; none mutates anything.
var readOnlyMetricsRoutes = []string{
	"/api/v1/agents/summary",
	"/api/v1/agents/status",
	"/api/v1/agents/vpn/aggregated",
	"/api/v1/agents/bandwidth/current",
	"/api/v1/agents/bandwidth/history",
	"/api/v1/agents/connected-clients/history/{range}",
	"/api/v1/agents/{agentId}/system/history",
	"/api/v1/agents/{agentId}/network/history",
	"/api/v1/agents/{agentId}/clients/breakdown",
	"/api/v1/agents/{agentId}/clients/history",
	"/api/v1/agents/{agentId}/peers/bandwidth",
	"/api/v1/metrics/server/history",
	"/api/v1/metrics/vpn/history",
	"/api/v1/dashboard/server/history",
	"/api/v1/dashboard/vpn/history",
}

// registerAgentMetricsRoutesSource returns the body of RegisterAgentMetricsRoutes.
func registerAgentMetricsRoutesSource(t *testing.T) string {
	t.Helper()
	src, err := os.ReadFile("agent_metrics_api.go")
	if err != nil {
		t.Fatalf("read source: %v", err)
	}
	s := string(src)
	start := strings.Index(s, "RegisterAgentMetricsRoutes")
	if start < 0 {
		t.Fatal("RegisterAgentMetricsRoutes not found")
	}
	body := s[start:]
	if end := strings.Index(body, "\n}\n"); end > 0 {
		body = body[:end]
	}
	return body
}

// Every read-only metrics route must be registered, and every one of them must
// be guarded by RequireAPIAccess -- not RequireAdmin, which locks out the very
// consumer this change is for.
func TestAgentMetricsRoutes_ReadOnlyRoutesUseRequireAPIAccess(t *testing.T) {
	body := registerAgentMetricsRoutesSource(t)

	for _, route := range readOnlyMetricsRoutes {
		if !strings.Contains(body, `"`+route+`"`) {
			t.Errorf("route %s is not registered", route)
		}
	}
	if n := strings.Count(body, "authMiddleware.RequireAdmin("); n != 0 {
		t.Errorf("%d read-only metrics route(s) still on RequireAdmin -- the api role stays locked out", n)
	}
	if got, want := strings.Count(body, "authMiddleware.RequireAPIAccess("), len(readOnlyMetricsRoutes); got != want {
		t.Errorf("RequireAPIAccess guards %d routes, want %d", got, want)
	}
}

// Guard against scope creep: this registration function must never grow a
// mutating route, because everything in it is reachable with role "api".
func TestAgentMetricsRoutes_RegistrationContainsNoWriteMethods(t *testing.T) {
	body := registerAgentMetricsRoutesSource(t)
	for _, verb := range []string{"POST", "PUT", "DELETE", "PATCH"} {
		if strings.Contains(body, `"`+verb+`"`) {
			t.Errorf("RegisterAgentMetricsRoutes registers a %s route -- role api would gain write access", verb)
		}
	}
	methods := regexp.MustCompile(`\.Methods\(([^)]*)\)`).FindAllStringSubmatch(body, -1)
	if len(methods) != len(readOnlyMetricsRoutes) {
		t.Errorf("found %d .Methods() calls, want %d", len(methods), len(readOnlyMetricsRoutes))
	}
}

// Role "api" reaches a read-only endpoint.
func TestRequireAPIAccess_APIRoleMayRead(t *testing.T) {
	am, as := newValidatingMiddleware(t)

	called := false
	am.RequireAPIAccess(func(w http.ResponseWriter, r *http.Request) { called = true })(
		recorderRequest(t, as, "api"))
	if !called {
		t.Error("role api must pass RequireAPIAccess -- this is the whole point of the change")
	}
}

// Role "api" must NOT reach anything guarded by RequireAdmin. This is the
// safety property of task B: read access was granted, write access was not.
func TestRequireAdmin_APIRoleMayNotWrite(t *testing.T) {
	am, as := newValidatingMiddleware(t)

	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/api/v1/interfaces/1/peers", nil)
	r.Header.Set("Authorization", "Bearer "+mintIntermediate(t, as, "api"))
	am.RequireAdmin(func(w http.ResponseWriter, r *http.Request) {
		t.Error("role api must NOT pass RequireAdmin -- a read-only consumer would gain write access")
	})(w, r)
	if w.Code != http.StatusForbidden {
		t.Errorf("api role on a write route should be 403, got %d", w.Code)
	}
}

// REGRESSION: an existing admin must be unaffected by the switch -- both on the
// relaxed read routes and on the unchanged write routes.
func TestRequireAPIAccess_AdminUnaffected(t *testing.T) {
	am, as := newValidatingMiddleware(t)

	readCalled := false
	am.RequireAPIAccess(func(w http.ResponseWriter, r *http.Request) { readCalled = true })(
		recorderRequest(t, as, "admin"))
	if !readCalled {
		t.Error("admin must still pass the relaxed read routes")
	}

	writeCalled := false
	am.RequireAdmin(func(w http.ResponseWriter, r *http.Request) { writeCalled = true })(
		recorderRequest(t, as, "admin"))
	if !writeCalled {
		t.Error("admin must still pass RequireAdmin on write routes")
	}
}

// Relaxing to RequireAPIAccess must not open the routes to ordinary users or to
// unauthenticated callers.
func TestRequireAPIAccess_UserAndAnonymousStillRejected(t *testing.T) {
	am, as := newValidatingMiddleware(t)

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/api/v1/agents/status", nil)
	r.Header.Set("Authorization", "Bearer "+mintIntermediate(t, as, "user"))
	am.RequireAPIAccess(func(w http.ResponseWriter, r *http.Request) {
		t.Error("role user must not pass RequireAPIAccess")
	})(w, r)
	if w.Code != http.StatusForbidden {
		t.Errorf("user should be 403, got %d", w.Code)
	}

	wAnon := httptest.NewRecorder()
	rAnon := httptest.NewRequest("GET", "/api/v1/agents/status", nil)
	am.RequireAPIAccess(func(w http.ResponseWriter, r *http.Request) {
		t.Error("an unauthenticated caller must not pass RequireAPIAccess")
	})(wAnon, rAnon)
	if wAnon.Code != http.StatusUnauthorized && wAnon.Code != http.StatusForbidden {
		t.Errorf("anonymous should be 401/403, got %d", wAnon.Code)
	}
}

// The role must actually be assignable, or RequireAPIAccess is decorative.
func TestUserManagement_APIRoleIsAssignable(t *testing.T) {
	s := &UserManagementService{}
	if !s.isValidRole("api") {
		t.Fatal("role api is rejected by isValidRole -- RequireAPIAccess could never match any user")
	}
	for _, r := range []string{"admin", "user"} {
		if !s.isValidRole(r) {
			t.Errorf("role %q must stay valid", r)
		}
	}
	if s.isValidRole("superuser") {
		t.Error("isValidRole accepts an unknown role")
	}
}
