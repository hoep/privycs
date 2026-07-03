package main

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// p1LdapSyncServNewGateway builds a *Gateway whose connectionPool is backed by
// a sqlmock database with no expectations registered, so any LDAP-config
// query against it errors out before any real LDAP network I/O is attempted.
func p1LdapSyncServNewGateway(t *testing.T) *Gateway {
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

func TestP1LdapSyncServDialLDAP_EmptyServerURL(t *testing.T) {
	_, err := dialLDAP(&LDAPConfig{ServerURL: ""})
	if err == nil {
		t.Fatalf("expected error for empty ServerURL, got nil")
	}
}

// --- connectLDAP ---

func TestP1LdapSyncServConnectLDAP_EmptyServerURL(t *testing.T) {
	// connectLDAP delegates to dialLDAP first; an empty ServerURL returns an
	// error there without ever attempting a Bind or network I/O.
	_, err := connectLDAP(&LDAPConfig{ServerURL: ""})
	if err == nil {
		t.Fatalf("expected error for empty ServerURL, got nil")
	}
}

// --- testLDAPConnection ---

func TestP1LdapSyncServTestLDAPConnection_ConfigLoadDBError(t *testing.T) {
	g := p1LdapSyncServNewGateway(t)
	count, err := testLDAPConnection(context.Background(), g)
	if err == nil {
		t.Fatalf("expected error from unmocked DB config load, got nil")
	}
	if count != 0 {
		t.Errorf("expected count 0 on error, got %d", count)
	}
}

// --- authenticateViaLDAP ---

func TestP1LdapSyncServAuthenticateViaLDAP_ConfigLoadDBError(t *testing.T) {
	g := p1LdapSyncServNewGateway(t)
	err := authenticateViaLDAP(context.Background(), g, "user@example.com", "password")
	if err == nil {
		t.Fatalf("expected error from unmocked DB config load, got nil")
	}
}

// --- runScheduledLDAPSync ---

func TestP1LdapSyncServRunScheduledLDAPSync_ConfigLoadDBError(t *testing.T) {
	g := p1LdapSyncServNewGateway(t)
	// loadLDAPConfig fails against the mock DB; the function should log and
	// return without panicking (no return value to assert).
	runScheduledLDAPSync(g)
}
