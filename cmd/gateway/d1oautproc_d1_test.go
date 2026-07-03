package main

// Tests for cmd/gateway/oauth_processor.go
//
// Strategy: construct a *Gateway with connectionPool backed by a fresh
// sqlmock *sql.DB with no expectations registered, so the first query in
// each function errors out and the function returns its documented error.

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func D1OautProc_newGateway(t *testing.T) *Gateway {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		connectionPool: &ConnectionPoolManager{currentDB: db},
	}
}

func TestD1OautProc_ProcessOAuthAuthentication_DBError(t *testing.T) {
	t.Parallel()
	g := D1OautProc_newGateway(t)
	provider := &OAuthProvider{ID: "provider-1", Name: "Test Provider"}
	userInfo := &OAuthUserInfo{ID: "ext-user-1", Email: "user@example.com", Name: "Test User"}
	tokenResponse := map[string]interface{}{}

	// GetUserByEmailRow errors with no expectation registered (not
	// sql.ErrNoRows) -> function returns an error immediately.
	token, user, err := g.processOAuthAuthentication(provider, userInfo, tokenResponse, "1.2.3.4", "test-agent")
	if err == nil {
		t.Fatal("expected error from DB with no expectations registered")
	}
	if token != "" {
		t.Errorf("expected empty token on error, got %q", token)
	}
	if user != nil {
		t.Errorf("expected nil user on error, got %+v", user)
	}
}

func TestD1OautProc_GetUserOAuthAccounts_DBError(t *testing.T) {
	t.Parallel()
	g := D1OautProc_newGateway(t)
	accounts, err := g.getUserOAuthAccounts("user-1")
	if err == nil {
		t.Fatal("expected error from DB with no expectations registered")
	}
	if accounts != nil {
		t.Errorf("expected nil accounts on error, got %+v", accounts)
	}
}

func TestD1OautProc_UnlinkOAuthAccount_DBError(t *testing.T) {
	t.Parallel()
	g := D1OautProc_newGateway(t)
	// OAuthAccountExistsByID errors with no expectation registered ->
	// function returns an error immediately.
	err := g.unlinkOAuthAccount("user-1", "account-1")
	if err == nil {
		t.Fatal("expected error from DB with no expectations registered")
	}
}
