package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// The token a login hands out while MFA is still due must open nothing but
// the MFA challenge. Until v0.9.6.37 it passed every gate: a password alone
// gave full API access, MFA protected nothing (verified on the demo with a
// TOTP-enabled admin: GET /api/v1/users answered 200).
func TestIntermediateToken_RefusedByEveryGate(t *testing.T) {
	am, as := newValidatingMiddleware(t)
	tok := mintIntermediate(t, as, "admin")

	reached := false
	admin := am.RequireAdmin(func(w http.ResponseWriter, r *http.Request) { reached = true })
	for _, via := range []string{"bearer", "cookie"} {
		reached = false
		r := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
		if via == "bearer" {
			r.Header.Set("Authorization", "Bearer "+tok)
		} else {
			r.AddCookie(&http.Cookie{Name: "auth-token", Value: tok})
		}
		w := httptest.NewRecorder()
		admin(w, r)
		if reached || w.Code != http.StatusUnauthorized {
			t.Errorf("%s: intermediate token reached an admin endpoint (status %d)", via, w.Code)
		}
	}

	var seen *JWTClaims
	opt := am.OptionalAuthentication(func(w http.ResponseWriter, r *http.Request) { seen, _ = GetUserClaims(r) })
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer "+tok)
	opt(httptest.NewRecorder(), r)
	if seen != nil {
		t.Error("OptionalAuthentication attached claims of an intermediate token")
	}

	g := am.gateway
	if _, err := g.ValidateSessionToken(r.Context(), tok); err == nil {
		t.Error("ValidateSessionToken accepted an intermediate token")
	}
	sr := httptest.NewRequest(http.MethodGet, "/ws/metrics", nil)
	sr.AddCookie(&http.Cookie{Name: "auth-token", Value: tok})
	if _, err := g.validateStreamAuth(sr); err == nil {
		t.Error("stream auth accepted an intermediate token")
	}
	if _, ok := g.authenticateBrowserFromCookie(sr); ok {
		t.Error("browser WebSocket accepted an intermediate token")
	}
}

// The MFA challenge itself still takes the intermediate token, and a normal
// session token still passes the gates.
func TestIntermediateToken_StillValidForMFAChallengeOnly(t *testing.T) {
	am, as := newValidatingMiddleware(t)
	g := am.gateway
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	claims, err := g.ValidateAuthToken(r.Context(), mintIntermediate(t, as, "user"))
	if err != nil || claims.SecurityLevel != securityLevelIntermediate {
		t.Fatalf("the MFA challenge validation must accept the intermediate token: %v", err)
	}
	if _, err := g.ValidateSessionToken(r.Context(), mintSession(t, as, "user")); err != nil {
		t.Errorf("a session token was refused: %v", err)
	}
}
