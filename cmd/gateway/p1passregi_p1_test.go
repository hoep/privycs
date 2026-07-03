package main

// Coverage tests for passkey_registration.go (Phase P1 batch).
//
// Covered: storeRegistrationSession, getRegistrationSession,
// deleteRegistrationSession -- pure in-memory map operations on the
// package-level registrationSessions map, exercised via a zero-value
// *PasskeyService (none of these three touch ps.gateway or ps.webAuthn).
//
// Skipped: BeginRegistration, FinishRegistration -- both require a fully
// wired ps.gateway.authManager (real DB-backed AuthService) and a
// configured *webauthn.WebAuthn instance to exercise meaningfully; there is
// no safe, panic-free way to construct those from this package alone.

import (
	"testing"

	"github.com/go-webauthn/webauthn/webauthn"
)

func TestP1PassRegi_StoreGetDeleteRegistrationSession(t *testing.T) {
	ps := &PasskeyService{}
	sessionID := "p1passregi-test-session-001"
	sess := &webauthn.SessionData{UserID: []byte("user-1"), Challenge: "chal"}

	if err := ps.storeRegistrationSession(sessionID, sess); err != nil {
		t.Fatalf("storeRegistrationSession: unexpected error: %v", err)
	}

	got, err := ps.getRegistrationSession(sessionID)
	if err != nil {
		t.Fatalf("getRegistrationSession: unexpected error: %v", err)
	}
	if got != sess {
		t.Fatalf("getRegistrationSession: expected the stored session back, got a different pointer")
	}

	ps.deleteRegistrationSession(sessionID)

	if _, err := ps.getRegistrationSession(sessionID); err == nil {
		t.Fatalf("getRegistrationSession: expected error after delete, got nil")
	}
}

func TestP1PassRegi_GetRegistrationSession_NotFound(t *testing.T) {
	ps := &PasskeyService{}
	if _, err := ps.getRegistrationSession("p1passregi-never-stored-session"); err == nil {
		t.Fatalf("expected error for a session ID that was never stored")
	}
}
