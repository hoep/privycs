package main

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// p2LdapSyncServNewGateway builds a *Gateway whose connectionPool is backed by
// a sqlmock database with no expectations registered, so any LDAP-config
// query against it errors out before any real LDAP network I/O is attempted.
func p2LdapSyncServNewGateway(t *testing.T) *Gateway {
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

// --- dialLDAP ---

func TestP2LdapSyncServDialLDAP_EmptyServerURL(t *testing.T) {
	_, err := dialLDAP(&LDAPConfig{ServerURL: ""})
	if err == nil {
		t.Fatalf("expected error for empty ServerURL, got nil")
	}
}

func TestP2LdapSyncServDialLDAP_WhitespaceServerURL(t *testing.T) {
	// TrimSpace collapses this to empty before the scheme switch runs, so
	// this still short-circuits with an error and never touches the network.
	_, err := dialLDAP(&LDAPConfig{ServerURL: "   "})
	if err == nil {
		t.Fatalf("expected error for whitespace-only ServerURL, got nil")
	}
}

// --- connectLDAP ---

func TestP2LdapSyncServConnectLDAP_EmptyServerURL(t *testing.T) {
	// connectLDAP delegates to dialLDAP first; an empty ServerURL returns an
	// error there without ever attempting a Bind or network I/O.
	_, err := connectLDAP(&LDAPConfig{ServerURL: ""})
	if err == nil {
		t.Fatalf("expected error for empty ServerURL, got nil")
	}
}

// --- testLDAPConnection ---

func TestP2LdapSyncServTestLDAPConnection_ConfigLoadDBError(t *testing.T) {
	g := p2LdapSyncServNewGateway(t)
	count, err := testLDAPConnection(context.Background(), g)
	if err == nil {
		t.Fatalf("expected error from unmocked DB config load, got nil")
	}
	if count != 0 {
		t.Errorf("expected count 0 on error, got %d", count)
	}
}

// --- authenticateViaLDAP ---

func TestP2LdapSyncServAuthenticateViaLDAP_ConfigLoadDBError(t *testing.T) {
	g := p2LdapSyncServNewGateway(t)
	err := authenticateViaLDAP(context.Background(), g, "user@example.com", "password")
	if err == nil {
		t.Fatalf("expected error from unmocked DB config load, got nil")
	}
}

func TestP2LdapSyncServAuthenticateViaLDAP_EmptyEmail(t *testing.T) {
	g := p2LdapSyncServNewGateway(t)
	err := authenticateViaLDAP(context.Background(), g, "", "password")
	if err == nil {
		t.Fatalf("expected error (config load fails before reaching the search step), got nil")
	}
}

// --- runScheduledLDAPSync ---

func TestP2LdapSyncServRunScheduledLDAPSync_ConfigLoadDBError(t *testing.T) {
	g := p2LdapSyncServNewGateway(t)
	// loadLDAPConfig fails against the mock DB; the function should log and
	// return without panicking (no return value to assert).
	runScheduledLDAPSync(g)
}
