package main

// Coverage for cmd/gateway/passkey_login.go
// Prefix: P1PassLogi
//
// BeginLogin and FinishLogin reach deep into ps.gateway.authManager (real
// AuthService + DB) and the go-webauthn library's session machinery, so they
// are not safely constructible here; only the pure in-memory session
// store/retrieve/delete helpers (which operate on the package-level
// loginSessions map) are covered.

import (
	"testing"

	"github.com/go-webauthn/webauthn/webauthn"
)

func TestP1PassLogiStoreAndGetLoginSession(t *testing.T) {
	ps := &PasskeyService{}
	sessionID := "p1-passlogi-session-1"
	session := &webauthn.SessionData{UserID: []byte("user-1")}

	if err := ps.storeLoginSession(sessionID, session); err != nil {
		t.Fatalf("unexpected error storing session: %v", err)
	}

	got, err := ps.getLoginSession(sessionID)
	if err != nil {
		t.Fatalf("unexpected error retrieving session: %v", err)
	}
	if got != session {
		t.Errorf("expected to retrieve the exact stored session pointer")
	}

	ps.deleteLoginSession(sessionID)

	if _, err := ps.getLoginSession(sessionID); err == nil {
		t.Error("expected error after session deletion")
	}
}

func TestP1PassLogiGetLoginSessionNotFound(t *testing.T) {
	ps := &PasskeyService{}
	_, err := ps.getLoginSession("p1-passlogi-does-not-exist")
	if err == nil {
		t.Fatal("expected error for missing session")
	}
}

func TestP1PassLogiDeleteLoginSessionIdempotent(t *testing.T) {
	ps := &PasskeyService{}
	// Deleting a session that was never stored must not panic.
	ps.deleteLoginSession("p1-passlogi-never-existed")
}
