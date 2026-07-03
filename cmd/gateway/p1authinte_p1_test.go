package main

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// p1AuthInteMockGetDB returns a getDB func backed by a sqlmock database with
// no expectations registered, so any query/exec against it errors instead of
// panicking on a nil *sql.DB.
func p1AuthInteMockGetDB(t *testing.T) func() *sql.DB {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return func() *sql.DB { return db }
}

// --- AuthManager.Initialize ---

func TestP1AuthInteInitialize_AlreadyInitializedIsNoop(t *testing.T) {
	am := &AuthManager{initialized: true}
	if err := am.Initialize(); err != nil {
		t.Fatalf("expected nil error when already initialized, got %v", err)
	}
}

func TestP1AuthInteInitialize_MigrationErrorPropagates(t *testing.T) {
	getDB := p1AuthInteMockGetDB(t)
	am := NewAuthManager(getDB)
	err := am.Initialize()
	if err == nil {
		t.Fatalf("expected error from unmocked DB migration exec, got nil")
	}
	if am.initialized {
		t.Errorf("expected initialized to remain false after failed migration")
	}
}

// --- AuthManager.HealthCheck ---

func TestP1AuthInteHealthCheck_NotInitialized(t *testing.T) {
	am := &AuthManager{initialized: false}
	health := am.HealthCheck()
	if health["status"] != "not_initialized" {
		t.Errorf("expected status 'not_initialized', got %v", health["status"])
	}
}

func TestP1AuthInteHealthCheck_InitializedDBError(t *testing.T) {
	getDB := p1AuthInteMockGetDB(t)
	authConfig := DefaultAuthConfig()
	authService := NewAuthService(getDB, authConfig)
	seeder := NewAuthSeeder(getDB, authService)
	am := &AuthManager{
		authService: authService,
		authSeeder:  seeder,
		initialized: true,
	}
	health := am.HealthCheck()
	if health["status"] != "unhealthy" {
		t.Errorf("expected status 'unhealthy' due to DB error, got %v", health["status"])
	}
	if health["database"] != false {
		t.Errorf("expected database=false, got %v", health["database"])
	}
}

// --- Gateway.InitializeGatewayAuth ---

func TestP1AuthInteInitializeGatewayAuth_NoJWTSecretConfigured(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	g := &Gateway{
		connectionPool: &ConnectionPoolManager{currentDB: db},
		config:         nil,
	}
	err = g.InitializeGatewayAuth()
	if err == nil {
		t.Fatalf("expected error when config is nil (no JWT secret), got nil")
	}
}

func TestP1AuthInteInitializeGatewayAuth_AlreadyInitializedIsNoop(t *testing.T) {
	existing := &AuthManager{initialized: true}
	g := &Gateway{authManager: existing}
	if err := g.InitializeGatewayAuth(); err != nil {
		t.Fatalf("expected nil error when authManager already set, got %v", err)
	}
	if g.authManager != existing {
		t.Errorf("expected existing authManager to be preserved")
	}
}

// --- Gateway.GetAuthManager ---

func TestP1AuthInteGetAuthManager(t *testing.T) {
	g := &Gateway{}
	if g.GetAuthManager() != nil {
		t.Errorf("expected nil authManager on empty Gateway")
	}

	am := &AuthManager{initialized: true}
	g.authManager = am
	if g.GetAuthManager() != am {
		t.Errorf("expected GetAuthManager to return the set authManager")
	}
}

// --- Gateway.AuthChangePassword ---

func TestP1AuthInteAuthChangePassword_NoAuthManager(t *testing.T) {
	g := &Gateway{}
	err := g.AuthChangePassword(context.Background(), "user-1", PasswordChangeRequest{}, "127.0.0.1", "test-agent")
	if err == nil {
		t.Fatalf("expected error when authManager is nil, got nil")
	}
}

func TestP1AuthInteAuthChangePassword_NoAuthService(t *testing.T) {
	g := &Gateway{authManager: &AuthManager{initialized: true}}
	err := g.AuthChangePassword(context.Background(), "user-1", PasswordChangeRequest{}, "127.0.0.1", "test-agent")
	if err == nil {
		t.Fatalf("expected error when authService is nil, got nil")
	}
}
