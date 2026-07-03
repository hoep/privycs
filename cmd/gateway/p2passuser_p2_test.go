package main

import (
	"bytes"
	"context"
	"net/http"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-webauthn/webauthn/webauthn"
)

// p2PassUserNewService builds a *PasskeyService whose gateway has a
// sqlmock-backed connection pool (queries error out, exercising the
// DB-error branch) without requiring a real database or WebAuthn instance.
func p2PassUserNewService(t *testing.T) *PasskeyService {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	g := &Gateway{
		connectionPool: &ConnectionPoolManager{currentDB: db},
	}
	return &PasskeyService{gateway: g}
}

func TestP2PassUserBeginUsernamelessLogin_DBError(t *testing.T) {
	ps := p2PassUserNewService(t)

	_, _, err := ps.BeginUsernamelessLogin(context.Background())
	if err == nil {
		t.Fatal("expected error when user credential lookup fails, got nil")
	}
}

func TestP2PassUserFinishUsernamelessLogin_InvalidBody(t *testing.T) {
	ps := p2PassUserNewService(t)

	req, err := http.NewRequest("POST", "/passkey/usernameless/finish", bytes.NewBufferString("not-json"))
	if err != nil {
		t.Fatalf("failed to build request: %v", err)
	}

	_, err = ps.FinishUsernamelessLogin(context.Background(), "some-session", req)
	if err == nil {
		t.Fatal("expected error for malformed credential body, got nil")
	}
}

func TestP2PassUserFinishUsernamelessLoginWithCredential_MissingSession(t *testing.T) {
	ps := p2PassUserNewService(t)

	_, err := ps.FinishUsernamelessLoginWithCredential(context.Background(), "no-such-session", map[string]interface{}{})
	if err == nil {
		t.Fatal("expected error for missing usernameless session, got nil")
	}
}

func TestP2PassUserGetUsernamelessSessionData_NotFound(t *testing.T) {
	ps := &PasskeyService{}

	_, err := ps.getUsernamelessSessionData("does-not-exist-session-id")
	if err == nil {
		t.Fatal("expected error for missing session, got nil")
	}
}

func TestP2PassUserGetUsernamelessSessionData_Found(t *testing.T) {
	ps := &PasskeyService{}
	sessionID := "p2-pass-user-test-session"
	want := &webauthn.SessionData{UserID: []byte("user-1")}
	loginSessions[sessionID] = want
	t.Cleanup(func() { delete(loginSessions, sessionID) })

	got, err := ps.getUsernamelessSessionData(sessionID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != want {
		t.Errorf("expected the stored session pointer to be returned")
	}
}
