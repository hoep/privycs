package main

// Coverage for cmd/gateway/ldap_sync_service.go:
//   connectLDAP, searchLDAPUsers, testLDAPConnection, authenticateViaLDAP,
//   runScheduledLDAPSync.
//
// These all either dial real network (connectLDAP/searchLDAPUsers need a live
// LDAP server) or first call loadLDAPConfig(ctx, g), which reads the LDAP
// config row from the database. With a sqlmock DB that has no expectations
// registered, that query fails immediately -- exercising the error-handling
// branch of each function WITHOUT ever touching the network. searchLDAPUsers
// itself requires a real, live *ldap.Conn to call Search() on, which cannot
// be safely constructed offline, so it is exercised only indirectly via
// authenticateViaLDAP/testLDAPConnection's earlier failure paths.

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// p3LdapSyncServNewGateway builds a *Gateway whose connectionPool is backed by
// a sqlmock database with no expectations registered, so any LDAP-config
// query against it errors out before any real LDAP network I/O is attempted.
func p3LdapSyncServNewGateway(t *testing.T) *Gateway {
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

// --- connectLDAP ---

func TestP3LdapSyncServConnectLDAPEmptyServerURL(t *testing.T) {
	// connectLDAP delegates to dialLDAP first; an empty ServerURL returns an
	// error there without ever attempting a Bind or network I/O.
	_, err := connectLDAP(&LDAPConfig{ServerURL: ""})
	if err == nil {
		t.Fatal("expected error for empty ServerURL, got nil")
	}
}

func TestP3LdapSyncServConnectLDAPWhitespaceServerURL(t *testing.T) {
	_, err := connectLDAP(&LDAPConfig{ServerURL: "   "})
	if err == nil {
		t.Fatal("expected error for whitespace-only ServerURL, got nil")
	}
}

// --- testLDAPConnection ---

func TestP3LdapSyncServTestLDAPConnectionConfigLoadDBError(t *testing.T) {
	g := p3LdapSyncServNewGateway(t)
	count, err := testLDAPConnection(context.Background(), g)
	if err == nil {
		t.Fatal("expected error from unmocked DB config load, got nil")
	}
	if count != 0 {
		t.Errorf("count = %d, want 0 on error", count)
	}
}

// --- authenticateViaLDAP ---

func TestP3LdapSyncServAuthenticateViaLDAPConfigLoadDBError(t *testing.T) {
	g := p3LdapSyncServNewGateway(t)
	err := authenticateViaLDAP(context.Background(), g, "user@example.com", "password")
	if err == nil {
		t.Fatal("expected error from unmocked DB config load, got nil")
	}
}

func TestP3LdapSyncServAuthenticateViaLDAPEmptyEmailAndPassword(t *testing.T) {
	g := p3LdapSyncServNewGateway(t)
	err := authenticateViaLDAP(context.Background(), g, "", "")
	if err == nil {
		t.Fatal("expected error from unmocked DB config load even with empty credentials")
	}
}

// --- runScheduledLDAPSync ---

func TestP3LdapSyncServRunScheduledLDAPSyncConfigLoadDBError(t *testing.T) {
	g := p3LdapSyncServNewGateway(t)
	// Must not panic; loadLDAPConfig fails so the function logs and returns
	// without ever dialing LDAP or spawning goroutines.
	runScheduledLDAPSync(g)
}

// --- searchLDAPUsers (indirect coverage note) ---
//
// searchLDAPUsers(conn *ldap.Conn, config *LDAPConfig) requires a live,
// already-bound *ldap.Conn to call Search() on. There is no safe way to
// construct or fake one without a real LDAP server / network dependency, so
// it is intentionally not exercised directly here (would require real
// network I/O, which is unsafe in this shared, sandboxed test run).
