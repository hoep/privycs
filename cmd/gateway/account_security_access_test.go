package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSessionOnlyRefusesAPIKeys(t *testing.T) {
	am := &AuthMiddleware{}
	call := func(ctx context.Context) int {
		w := httptest.NewRecorder()
		am.SessionOnly(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })(
			w, httptest.NewRequest(http.MethodPost, "/", nil).WithContext(ctx))
		return w.Code
	}
	if got := call(context.Background()); got != http.StatusNoContent {
		t.Errorf("signed-in user: %d", got)
	}
	// Even a key with every right must not change how its owner signs in.
	if got := call(context.WithValue(context.Background(), ctxKeyAPIKeyScopes, []string{"admin"})); got != http.StatusForbidden {
		t.Errorf("API key: %d", got)
	}
}

func TestWrongSecondFactorCodesAreLimited(t *testing.T) {
	var l secondFactorLimiter
	now := time.Now()
	for i := 0; i < maxWrongCodes; i++ {
		if l.blocked("u", now) {
			t.Fatalf("blocked after %d codes", i)
		}
		l.failed("u", now)
	}
	if !l.blocked("u", now) || l.blocked("other", now) {
		t.Fatal("the user must be blocked, and nobody else")
	}
	later := now.Add(wrongCodesWindow)
	if l.blocked("u", later) {
		t.Fatal("still blocked after the window")
	}
	l.failed("u", later)
	if l.blocked("u", later) {
		t.Fatal("old codes counted again")
	}
	l.clear("u")
	if l.users["u"].n != 0 {
		t.Fatal("not cleared")
	}
}

func TestOnlyAdministratorsWatchTheLiveFeed(t *testing.T) {
	for role, want := range map[string]bool{"admin": true, "user": false, "api": false, "": false} {
		if mayWatchLiveFeed(role) != want {
			t.Errorf("role %q", role)
		}
	}
}
