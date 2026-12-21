package main

import (
	"context"
	"net/http"
)

// API key scopes (owner decision 2026-12-21). A key never has more rights
// than its owner's role; the scope narrows them further:
//
//	read  -- only reading requests (GET, HEAD)
//	write -- any method, but no admin-only route
//	admin -- everything the owner's role allows
//
// A key without a recognised scope counts as read. The 'tv' scope is handled
// separately in RequireAuthentication (config pull only).
const (
	apiKeyScopeRead  = "read"
	apiKeyScopeWrite = "write"
	apiKeyScopeAdmin = "admin"
)

// apiKeyScopeAllowsMethod reports whether a key with these scopes may send a
// request with this method.
func apiKeyScopeAllowsMethod(scopes []string, method string) bool {
	if method == http.MethodGet || method == http.MethodHead {
		return true
	}
	return hasScope(scopes, apiKeyScopeWrite) || hasScope(scopes, apiKeyScopeAdmin)
}

// apiKeyScopeAllowsRoles reports whether a key with these scopes may use a
// route open to allowedRoles. A route that neither the user nor the api role
// may use is an admin route and needs the admin scope.
func apiKeyScopeAllowsRoles(scopes []string, allowedRoles []string) bool {
	for _, role := range allowedRoles {
		if role == "user" || role == "api" {
			return true
		}
	}
	return hasScope(scopes, apiKeyScopeAdmin)
}

// apiKeyScopesFromContext returns the scopes of the API key that
// authenticated the request, and whether the request used an API key at all.
func apiKeyScopesFromContext(ctx context.Context) ([]string, bool) {
	scopes, ok := ctx.Value(ctxKeyAPIKeyScopes).([]string)
	return scopes, ok
}

func hasScope(scopes []string, want string) bool {
	for _, s := range scopes {
		if s == want {
			return true
		}
	}
	return false
}
