package main

import (
	"context"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// p4ldapsyncservNewGateway builds a Gateway whose dbManager/connectionPool
// resolve to the same mocked *sql.DB. With no expectations registered, any
// query issued against it returns an error, exercising the "config load
// failed" branches of the functions under test without any real LDAP or
// database traffic.
func p4ldapsyncservNewGateway(t *testing.T) *Gateway {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	return &Gateway{
		dbManager:      &DatabaseManager{connectionPool: pool},
		connectionPool: pool,
		agents:         map[string]*AgentConnection{},
	}
}

// TestP4LdapSyncServConnectLDAPMissingURL verifies connectLDAP (via dialLDAP)
// fails fast without touching the network when ServerURL is unset.
func TestP4LdapSyncServConnectLDAPMissingURL(t *testing.T) {
	cfg := &LDAPConfig{}
	conn, err := connectLDAP(cfg)
	if err == nil {
		if conn != nil {
			_ = conn.Close()
		}
		t.Fatalf("expected error for missing ServerURL")
	}
	if !strings.Contains(err.Error(), "not configured") {
		t.Errorf("expected 'not configured' in error, got: %v", err)
	}
}

// TestP4LdapSyncServConnectLDAPDialFailure verifies connectLDAP surfaces a
// wrapped dial error when the plain ldap:// target refuses the connection.
func TestP4LdapSyncServConnectLDAPDialFailure(t *testing.T) {
	cfg := &LDAPConfig{ServerURL: "ldap://127.0.0.1:1"}
	conn, err := connectLDAP(cfg)
	if err == nil {
		if conn != nil {
			_ = conn.Close()
		}
		t.Fatalf("expected dial error connecting to closed port")
	}
	if !strings.Contains(err.Error(), "failed to connect to LDAP") {
		t.Errorf("expected 'failed to connect to LDAP' in error, got: %v", err)
	}
}

// TestP4LdapSyncServConnectLDAPSDialFailure verifies connectLDAP surfaces a
// wrapped dial error for the ldaps:// scheme too.
func TestP4LdapSyncServConnectLDAPSDialFailure(t *testing.T) {
	cfg := &LDAPConfig{ServerURL: "ldaps://127.0.0.1:1"}
	conn, err := connectLDAP(cfg)
	if err == nil {
		if conn != nil {
			_ = conn.Close()
		}
		t.Fatalf("expected dial error connecting to closed port")
	}
	if !strings.Contains(err.Error(), "failed to connect to LDAPS") {
		t.Errorf("expected 'failed to connect to LDAPS' in error, got: %v", err)
	}
}

// TestP4LdapSyncServTestLDAPConnectionConfigLoadError verifies testLDAPConnection
// returns an error (and does not panic) when the LDAP config cannot be loaded
// from the database.
func TestP4LdapSyncServTestLDAPConnectionConfigLoadError(t *testing.T) {
	g := p4ldapsyncservNewGateway(t)
	n, err := testLDAPConnection(context.Background(), g)
	if err == nil {
		t.Fatalf("expected error when LDAP config cannot be loaded")
	}
	if n != 0 {
		t.Errorf("expected 0 users on error, got %d", n)
	}
}

// TestP4LdapSyncServAuthenticateViaLDAPConfigLoadError verifies
// authenticateViaLDAP returns an error (and does not panic) when the LDAP
// config cannot be loaded from the database.
func TestP4LdapSyncServAuthenticateViaLDAPConfigLoadError(t *testing.T) {
	g := p4ldapsyncservNewGateway(t)
	err := authenticateViaLDAP(context.Background(), g, "user@example.com", "somepassword")
	if err == nil {
		t.Fatalf("expected error when LDAP config cannot be loaded")
	}
	if !strings.Contains(err.Error(), "failed to load LDAP config") {
		t.Errorf("expected 'failed to load LDAP config' in error, got: %v", err)
	}
}

// TestP4LdapSyncServRunScheduledLDAPSyncNoPanic verifies runScheduledLDAPSync
// handles a config-load failure gracefully (log + return) without panicking.
func TestP4LdapSyncServRunScheduledLDAPSyncNoPanic(t *testing.T) {
	g := p4ldapsyncservNewGateway(t)
	runScheduledLDAPSync(g)
	// Reaching here without panicking is the assertion.
}
