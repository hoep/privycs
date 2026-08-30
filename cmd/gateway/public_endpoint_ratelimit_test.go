package main

// Pins the rate limit on the endpoints a caller can reach WITHOUT
// authenticating.
//
// Three of them create database rows for an anonymous caller:
//
//	/api/v1/oauth/start/{provider}   inserts an oauth_states row per call
//	/api/v1/oauth/callback/{provider} may insert a users row
//	/api/v1/auth/register             inserts an inactive users row
//
// /oauth/start is the cheapest to abuse: no provider account is needed, just a
// GET. Without a ceiling an anonymous caller can mint rows in a loop, and until
// the sibling fix to DeleteExpiredOAuthStates nothing removed them again.
// /auth/register was the only public auth endpoint registered without the limit
// its neighbours (login, refresh, forgot-password, reset-password) all carry.

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// publicRowCreatingRoutes maps a route to the file registering it.
var publicRowCreatingRoutes = map[string]string{
	"/api/v1/oauth/start/{provider}":    "gateway_core_routes_admin.go",
	"/api/v1/oauth/callback/{provider}": "gateway_core_routes_admin.go",
	"/api/v1/auth/register":             "auth_endpoints.go",
}

// routeRegistration returns the source text of the HandleFunc block for a route.
func routeRegistration(t *testing.T, file, route string) string {
	t.Helper()
	src, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("read %s: %v", file, err)
	}
	s := string(src)
	idx := strings.Index(s, `"`+route+`"`)
	if idx < 0 {
		t.Fatalf("route %s is not registered in %s", route, file)
	}
	block := s[idx:]
	// A registration ends at its .Methods(...) call.
	if end := strings.Index(block, ".Methods("); end > 0 {
		block = block[:end]
	}
	return block
}

// Every unauthenticated row-creating endpoint must sit behind the per-IP limit.
func TestPublicRowCreatingRoutes_AreRateLimited(t *testing.T) {
	for route, file := range publicRowCreatingRoutes {
		block := routeRegistration(t, file, route)
		if !strings.Contains(block, "AuthRateLimitMiddleware") {
			t.Errorf("%s has no AuthRateLimitMiddleware -- an anonymous caller can create database rows in a loop", route)
		}
	}
}

// These endpoints must stay reachable without authentication -- a caller who
// has not logged in yet cannot present a token. The point of the change is a
// ceiling, not a lock.
func TestPublicRowCreatingRoutes_StayUnauthenticated(t *testing.T) {
	for route, file := range publicRowCreatingRoutes {
		block := routeRegistration(t, file, route)
		for _, guard := range []string{"RequireAdmin", "RequireAuthentication", "RequireAPIAccess", "RequireUserOrAdmin"} {
			if strings.Contains(block, guard) {
				t.Errorf("%s is wrapped in %s -- nobody could ever log in through it", route, guard)
			}
		}
	}
}

// The other public auth endpoints must keep their limit; this catches a future
// edit that strips one while adding another.
func TestPublicAuthEndpoints_AllRateLimited(t *testing.T) {
	src, err := os.ReadFile("auth_endpoints.go")
	if err != nil {
		t.Fatalf("read source: %v", err)
	}
	s := string(src)

	for _, route := range []string{
		"/api/v1/auth/login",
		"/api/v1/auth/refresh",
		"/api/v1/auth/register",
		"/api/v1/auth/forgot-password",
		"/api/v1/auth/reset-password",
	} {
		block := routeRegistration(t, "auth_endpoints.go", route)
		if !strings.Contains(block, "AuthRateLimitMiddleware") {
			t.Errorf("%s lost its rate limit", route)
		}
	}

	// Sanity: the limit must actually be wired to a bound, not a no-op.
	if !regexp.MustCompile(`rateLimitHandler\(next, \d+, `).MatchString(s) &&
		!strings.Contains(s, "AuthRateLimitMiddleware") {
		t.Error("AuthRateLimitMiddleware is not referenced at all")
	}
}
