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
	"strings"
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

// REGRESSION GUARD: empty secret MUST be rejected. An empty JWT
// secret would let unsigned tokens validate as legitimate, which
// is a complete auth bypass. The check is the only thing between
// a misconfigured rotation API call and a production breach.
func TestUpdateJWTSecret_RejectsEmpty(t *testing.T) {
	t.Parallel()
	am := NewAuthManager(func() *sql.DB { return nil })
	err := am.UpdateJWTSecret("")
	if err == nil {
		t.Fatal("expected error on empty secret")
	}
	if !strings.Contains(err.Error(), "cannot be empty") {
		t.Errorf("error wording is part of contract: %v", err)
	}
}

// CONTRACT PIN: a valid secret MUST be applied to BOTH
// authService.jwtSecret (the bytes used for HMAC) AND
// authService.config.JWTSecret (the string used for config readback).
// Updating only one would cause a split-brain where signing uses
// the new secret but config reflection shows the old one.
// CONTRACT PIN: a valid secret MUST be applied to BOTH
// authService.jwtSecret (the bytes used for HMAC) AND
// authService.config.JWTSecret (the string used for config readback).
// Updating only one would cause a split-brain where signing uses
// the new secret but config reflection shows the old one. We leave
// initialized=false so invalidateAllSessions early-returns its
// "not initialized" error -- which UpdateJWTSecret then logs as a
// warning and swallows (per the source comment "Don't return
// error -- secret was updated").
func TestUpdateJWTSecret_AppliesToBothFields(t *testing.T) {
	t.Parallel()
	am := NewAuthManager(func() *sql.DB { return nil })
	// initialized stays false: invalidateAllSessions will early-return.

	err := am.UpdateJWTSecret("new-strong-secret-32-bytes-min!")
	if err != nil {
		t.Errorf("update should not propagate session-invalidation error: %v", err)
	}
	if string(am.authService.jwtSecret) != "new-strong-secret-32-bytes-min!" {
		t.Errorf("jwtSecret not updated: %q", string(am.authService.jwtSecret))
	}
	if am.authService.config.JWTSecret != "new-strong-secret-32-bytes-min!" {
		t.Errorf("config.JWTSecret not updated: %q", am.authService.config.JWTSecret)
	}
}

// ============================================================================
// CreateTestAdminSession -- early-return guard
// ============================================================================

// CONTRACT PIN: if the auth system isn't initialized, the test-admin
// helper MUST refuse rather than fall through to the seeder (which
// would panic on uninitialized internal state).
func TestCreateTestAdminSession_RejectsWhenNotInitialized(t *testing.T) {
	t.Parallel()
	am := NewAuthManager(func() *sql.DB { return nil })
	resp, err := am.CreateTestAdminSession()
	if err == nil {
		t.Fatal("expected error on uninitialized manager")
	}
	if resp != nil {
		t.Errorf("response must be nil on error, got %+v", resp)
	}
}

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
