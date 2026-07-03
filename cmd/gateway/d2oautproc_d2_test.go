package main

import (
	"testing"
)

// D2OautProc_newGateway builds a *Gateway whose connection pool is backed by
// a sqlmock DB with no expectations registered, so the first query issued by
// any DB-backed method under test fails and the documented error-handling
// path executes.
func D2OautProc_newGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{connectionPool: &ConnectionPoolManager{currentDB: newSQLMockDBManager(t).GetDB()}}
}

func TestD2OautProc_ProcessOAuthAuthentication_DBError(t *testing.T) {
	g := D2OautProc_newGateway(t)
	provider := &OAuthProvider{ID: "provider-1", Name: "Test Provider"}
	userInfo := &OAuthUserInfo{ID: "ext-1", Email: "user@example.com", Name: "Test User"}
	tokenResponse := map[string]interface{}{"access_token": "tok", "refresh_token": "rtok"}

	token, user, err := g.processOAuthAuthentication(provider, userInfo, tokenResponse, "203.0.113.1", "test-agent")
	if err == nil {
		t.Fatal("expected error when the user-lookup query fails against the unmocked DB")
	}
	if token != "" || user != nil {
		t.Fatalf("expected empty token and nil user on error, got token=%q user=%v", token, user)
	}
}

func TestD2OautProc_GetUserOAuthAccounts_DBError(t *testing.T) {
	g := D2OautProc_newGateway(t)

	accounts, err := g.getUserOAuthAccounts("user-1")
	if err == nil {
		t.Fatal("expected error when the OAuth accounts query fails against the unmocked DB")
	}
	if accounts != nil {
		t.Fatalf("expected nil accounts, got %v", accounts)
	}
}

func TestD2OautProc_UnlinkOAuthAccount_DBError(t *testing.T) {
	g := D2OautProc_newGateway(t)

	err := g.unlinkOAuthAccount("user-1", "account-1")
	if err == nil {
		t.Fatal("expected error when the OAuth account existence check fails against the unmocked DB")
	}
}
