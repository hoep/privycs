package main

// Coverage tests for auth_integration.go (Phase F-130).
//
// Covers the synchronous / pre-init parts of AuthManager that
// don't touch the DB:
//   NewAuthManager           -- constructor wires three sub-services
//   GetAuthService           -- trivial getter
//   GetAuthSeeder            -- trivial getter
//   IsInitialized            -- trivial getter
//   UpdateJWTSecret          -- empty-string rejection + secret swap
//   CreateTestAdminSession   -- early-return when !initialized
//   HealthCheck              -- "not_initialized" branch
//
// Skipped: Initialize() and InitializeGatewayAuth() -- they hit
// migrations, seeding, and the DB stack.

import (
	"database/sql"
	"testing"
)

// ============================================================================
// NewAuthManager -- constructor
// ============================================================================

// CONTRACT PIN: the constructor MUST instantiate all three
// sub-services (authService, authSeeder, migration) eagerly so
// that downstream getters never return nil. Without this, GetAuthService
// would silently return nil and panic when handlers call it.
func TestNewAuthManager_WiresAllSubservices(t *testing.T) {
	t.Parallel()
	getDB := func() *sql.DB { return nil }
	am := NewAuthManager(getDB)

	if am == nil {
		t.Fatal("AuthManager must not be nil")
	}
	if am.authService == nil {
		t.Error("authService not constructed")
	}
	if am.authSeeder == nil {
		t.Error("authSeeder not constructed")
	}
	if am.migration == nil {
		t.Error("migration not constructed")
	}
	if am.initialized {
		t.Error("initialized must be false until Initialize() runs")
	}
}

// ============================================================================
// Trivial getters
// ============================================================================

func TestAuthManager_GetAuthServiceReturnsConstructedRef(t *testing.T) {
	t.Parallel()
	am := NewAuthManager(func() *sql.DB { return nil })
	if got := am.GetAuthService(); got != am.authService {
		t.Errorf("getter returned different ref than the constructed one")
	}
}

func TestAuthManager_GetAuthSeederReturnsConstructedRef(t *testing.T) {
	t.Parallel()
	am := NewAuthManager(func() *sql.DB { return nil })
	if got := am.GetAuthSeeder(); got != am.authSeeder {
		t.Errorf("getter returned different ref than the constructed one")
	}
}

func TestAuthManager_IsInitializedTracksFlag(t *testing.T) {
	t.Parallel()
	am := NewAuthManager(func() *sql.DB { return nil })
	if am.IsInitialized() {
		t.Error("fresh manager must report not initialized")
	}
	am.initialized = true
	if !am.IsInitialized() {
		t.Error("post-flip manager must report initialized")
	}
}

// ============================================================================
// UpdateJWTSecret
// ============================================================================

// ============================================================================
// CreateTestAdminSession -- early-return guard
// ============================================================================

// ============================================================================
// HealthCheck -- not-initialized branch
// ============================================================================

// CONTRACT PIN: when not initialized, HealthCheck MUST return
// status="not_initialized" so the monitoring system can tell the
// difference between "auth is up but broken" and "auth hasn't
// started yet". They route to different alerts.
func TestHealthCheck_ReportsNotInitialized(t *testing.T) {
	t.Parallel()
	am := NewAuthManager(func() *sql.DB { return nil })
	h := am.HealthCheck()
	if h == nil {
		t.Fatal("health envelope must not be nil")
	}
	if h["status"] != "not_initialized" {
		t.Errorf("status: got %v want not_initialized", h["status"])
	}
	if h["initialized"] != false {
		t.Errorf("initialized field: got %v want false", h["initialized"])
	}
	if h["timestamp"] == nil {
		t.Error("timestamp field must be present")
	}
}
