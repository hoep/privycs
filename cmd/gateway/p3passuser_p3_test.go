package main

import (
	"bytes"
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/go-webauthn/webauthn/webauthn"
)

// p3PassUserService builds a PasskeyService backed by a sqlmock *sql.DB via
// gateway.connectionPool, mirroring the pattern used by the sibling
// passkey_credentials_coverage_test.go (pkcCovService).
func p3PassUserService(t *testing.T) (*PasskeyService, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	g := &Gateway{
		dbManager:      &DatabaseManager{connectionPool: pool},
		connectionPool: pool,
	}
	webAuthn, err := webauthn.New(&webauthn.Config{
		RPDisplayName: "Test App",
		RPID:          "localhost",
		RPOrigins:     []string{"http://localhost:8080"},
	})
	if err != nil {
		t.Fatalf("webauthn.New: %v", err)
	}
	return &PasskeyService{gateway: g, webAuthn: webAuthn}, mock
}

var p3PassUserRows = []string{"credential_id", "public_key", "aaguid", "sign_count"}

// BeginUsernamelessLogin: dummy user has zero stored credentials, so
// webAuthn.BeginLogin must fail with "Found no credentials for user" --
// exercising the full happy path up to that point (CreateWebAuthnUser,
// GetUserCredentials query).
func TestP3PassUserBeginUsernamelessLogin_NoCredentialsErrors(t *testing.T) {
	ps, mock := p3PassUserService(t)
	mock.ExpectQuery(`FROM user_passkeys`).
		WithArgs("usernameless-dummy").
		WillReturnRows(sqlmock.NewRows(p3PassUserRows))

	assertion, sessionID, err := ps.BeginUsernamelessLogin(context.Background())
	if err == nil {
		t.Fatal("expected error when dummy user has no credentials")
	}
	if assertion != nil {
		t.Errorf("expected nil assertion on error, got %+v", assertion)
	}
	if sessionID != "" {
		t.Errorf("expected empty session id on error, got %q", sessionID)
	}
}

// BeginUsernamelessLogin: DB query failure while fetching the dummy user's
// credentials must surface wrapped in "failed to create dummy WebAuthn user".
func TestP3PassUserBeginUsernamelessLogin_CredentialQueryError(t *testing.T) {
	ps, mock := p3PassUserService(t)
	mock.ExpectQuery(`FROM user_passkeys`).
		WithArgs("usernameless-dummy").
		WillReturnError(sqlmock.ErrCancelled)

	_, _, err := ps.BeginUsernamelessLogin(context.Background())
	if err == nil {
		t.Fatal("expected error on credential query failure")
	}
	if !strings.Contains(err.Error(), "failed to create dummy WebAuthn user") {
		t.Errorf("unexpected error: %v", err)
	}
}

// FinishUsernamelessLogin: an unparsable request body must fail fast at the
// protocol.ParseCredentialRequestResponseBody step, before any DB access.
func TestP3PassUserFinishUsernamelessLogin_ParseError(t *testing.T) {
	ps := &PasskeyService{}
	req := httptest.NewRequest("POST", "/api/v1/auth/passkey/usernameless/finish",
		bytes.NewBufferString("not-json"))

	user, err := ps.FinishUsernamelessLogin(context.Background(), "some-session", req)
	if err == nil {
		t.Fatal("expected error for unparsable credential body")
	}
	if user != nil {
		t.Errorf("expected nil user on error, got %+v", user)
	}
	if !strings.Contains(err.Error(), "failed to parse credential response") {
		t.Errorf("unexpected error: %v", err)
	}
}

// FinishUsernamelessLoginWithCredential: an unknown session id must fail at
// getUsernamelessSessionData before any DB/webauthn interaction.
func TestP3PassUserFinishUsernamelessLoginWithCredential_SessionNotFound(t *testing.T) {
	ps := &PasskeyService{}

	user, err := ps.FinishUsernamelessLoginWithCredential(context.Background(),
		"p3passuser-nonexistent-session-id", map[string]interface{}{})
	if err == nil {
		t.Fatal("expected error for unknown session id")
	}
	if user != nil {
		t.Errorf("expected nil user on error, got %+v", user)
	}
	if !strings.Contains(err.Error(), "failed to get usernameless session") {
		t.Errorf("unexpected error: %v", err)
	}
}
