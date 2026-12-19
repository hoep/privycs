package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestWithAuthenticatedUser: the plain user keys handlers read for
// attribution are derived from the verified claims.
func TestWithAuthenticatedUser(t *testing.T) {
	ctx := withAuthenticatedUser(context.Background(), &JWTClaims{UserID: "admin", Email: "ops@example.test"})
	if v, _ := ctx.Value(ctxKeyUserClaims).(*JWTClaims); v == nil || v.UserID != "admin" {
		t.Fatalf("claims not stored: %+v", v)
	}
	for key, want := range map[contextKey]string{
		ctxKeyUserID: "admin", ctxKeyUserEmail: "ops@example.test",
		ctxKeyUsername: "ops@example.test", ctxKeyUser: "ops@example.test",
	} {
		if got, _ := ctx.Value(key).(string); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}

	empty := withAuthenticatedUser(context.Background(), &JWTClaims{})
	if _, ok := empty.Value(ctxKeyUserID).(string); ok {
		t.Error("empty claims must not set user_id")
	}
	if _, ok := withAuthenticatedUser(context.Background(), nil).Value(ctxKeyUserID).(string); ok {
		t.Error("nil claims must not set user_id")
	}
}

// TestUUIDAttributionUserID: only a UUID user id reaches a uuid column;
// ids such as "admin" would fail the insert.
func TestUUIDAttributionUserID(t *testing.T) {
	req := func(id string) *http.Request {
		r := httptest.NewRequest(http.MethodGet, "/x", nil)
		return r.WithContext(withAuthenticatedUser(r.Context(), &JWTClaims{UserID: id}))
	}
	if got := uuidAttributionUserID(httptest.NewRequest(http.MethodGet, "/x", nil)); got != nil {
		t.Fatalf("no user: got %v, want nil", *got)
	}
	if got := uuidAttributionUserID(req("admin")); got != nil {
		t.Fatalf("non-uuid id: got %v, want nil", *got)
	}
	const id = "3f2b8c1e-9d4a-4e6b-8a7c-1b2d3e4f5a6b"
	if got := uuidAttributionUserID(req(id)); got == nil || *got != id {
		t.Fatalf("uuid id: got %v, want %s", got, id)
	}
}
