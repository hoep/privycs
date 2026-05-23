package main

// Tests for connection_pool_manager.go (selected funcs) +
// connection_pool_health_checker.go (full file).
// Skips: NewConnectionPoolManager + RotatePassword + createConnectionPool
// + testConnectionPool (require real Postgres for sql.Open("postgres", ...)),
// the configReloadMonitor goroutine (background timing), and Close
// (touches HealthChecker.Stop + currentDB.Close in tightly-coupled
// sequence).

import (
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/hoep/privycs/pkg/testutil"
)

// ============================================================================
// GetDefaultDatabaseConfig (pure)
// ============================================================================

func TestGetDefaultDatabaseConfig(t *testing.T) {
	t.Parallel()
	cfg := GetDefaultDatabaseConfig()
	if cfg.Host != "localhost" || cfg.Port != 5432 {
		t.Errorf("host/port: %s:%d", cfg.Host, cfg.Port)
	}
	if cfg.Name != "privycs" || cfg.Username != "privycs" {
		t.Errorf("db/user: %s/%s", cfg.Name, cfg.Username)
	}
	if cfg.SSLMode != "disable" {
		t.Errorf("SSLMode = %q", cfg.SSLMode)
	}
	if cfg.MaxOpenConns < 1 {
		t.Errorf("MaxOpenConns = %d", cfg.MaxOpenConns)
	}
	// MaxIdleConns should be ~20%% of MaxOpenConns per the comment.
	if cfg.MaxIdleConns != cfg.MaxOpenConns/5 {
		t.Errorf("MaxIdleConns = %d, want %d (MaxOpenConns/5)",
			cfg.MaxIdleConns, cfg.MaxOpenConns/5)
	}
	if cfg.ConnMaxLifetime != time.Hour {
		t.Errorf("ConnMaxLifetime = %v", cfg.ConnMaxLifetime)
	}
}

func TestGetDefaultDatabaseConfig_HonorsEnvVar(t *testing.T) {
	// Don't run in parallel — uses env var.
	t.Setenv("PRIVYCS_DB_MAX_OPEN_CONNS", "200")
	cfg := GetDefaultDatabaseConfig()
	if cfg.MaxOpenConns != 200 {
		t.Errorf("env var override ignored, MaxOpenConns = %d", cfg.MaxOpenConns)
	}
	if cfg.MaxIdleConns != 40 { // 200/5
		t.Errorf("MaxIdleConns should follow env var override: got %d want 40", cfg.MaxIdleConns)
	}
}

// ============================================================================
// resolveMaxOpenConns (re-verify env-var matrix despite 100%% from indirect tests)
// ============================================================================

func TestResolveMaxOpenConns_NotSet(t *testing.T) {
	// Don't run in parallel — uses env var.
	if err := os.Unsetenv("PRIVYCS_DB_MAX_OPEN_CONNS"); err != nil {
		t.Fatal(err)
	}
	if got := resolveMaxOpenConns(); got != defaultMaxOpenConns {
		t.Errorf("unset env: got %d want %d", got, defaultMaxOpenConns)
	}
}

func TestResolveMaxOpenConns_Valid(t *testing.T) {
	t.Setenv("PRIVYCS_DB_MAX_OPEN_CONNS", "150")
	if got := resolveMaxOpenConns(); got != 150 {
		t.Errorf("got %d want 150", got)
	}
}

func TestResolveMaxOpenConns_NotAnInt(t *testing.T) {
	t.Setenv("PRIVYCS_DB_MAX_OPEN_CONNS", "garbage")
	// Production logs Warning + falls back to default.
	if got := resolveMaxOpenConns(); got != defaultMaxOpenConns {
		t.Errorf("garbage env: got %d want %d", got, defaultMaxOpenConns)
	}
}

func TestResolveMaxOpenConns_NegativeOrZero(t *testing.T) {
	t.Setenv("PRIVYCS_DB_MAX_OPEN_CONNS", "0")
	if got := resolveMaxOpenConns(); got != defaultMaxOpenConns {
		t.Errorf("zero env: got %d want %d", got, defaultMaxOpenConns)
	}
	t.Setenv("PRIVYCS_DB_MAX_OPEN_CONNS", "-5")
	if got := resolveMaxOpenConns(); got != defaultMaxOpenConns {
		t.Errorf("negative env: got %d want %d", got, defaultMaxOpenConns)
	}
}

// ============================================================================
// ConnectionPoolManager.GetConnectionStats
// ============================================================================

func TestConnectionPoolManager_GetConnectionStats(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	cpm := &ConnectionPoolManager{currentDB: db}
	stats := cpm.GetConnectionStats()
	// sqlmock-backed DB has zero stats but the call must not panic.
	if stats.MaxOpenConnections < 0 {
		t.Errorf("MaxOpenConnections = %d", stats.MaxOpenConnections)
	}
}

// ============================================================================
// ConnectionPoolManager.IsHealthy -- nil-checker + delegated path
// ============================================================================

func TestConnectionPoolManager_IsHealthy_NilCheckerReturnsFalse(t *testing.T) {
	t.Parallel()
	cpm := &ConnectionPoolManager{healthChecker: nil}
	if cpm.IsHealthy() {
		t.Error("nil healthChecker must return false (caller-safe default)")
	}
}

func TestConnectionPoolManager_IsHealthy_DelegatesToChecker(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	hc := NewHealthChecker(db, time.Minute, time.Second)
	hc.mu.Lock()
	hc.isHealthy = true
	hc.mu.Unlock()
	cpm := &ConnectionPoolManager{healthChecker: hc}
	if !cpm.IsHealthy() {
		t.Error("delegated path should reflect HealthChecker.IsHealthy()")
	}
}

// ============================================================================
// HealthChecker -- full file (7 funcs, no DB ops on the happy mock path)
// ============================================================================

func TestNewHealthChecker(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	hc := NewHealthChecker(db, 30*time.Second, 5*time.Second)
	if hc == nil || hc.db == nil {
		t.Fatal("constructor did not initialise")
	}
	if hc.isHealthy {
		t.Error("isHealthy must default to false (don't pretend healthy before first check)")
	}
	if hc.stopChan == nil || hc.healthyChan == nil {
		t.Error("channels not initialised")
	}
}

func TestHealthChecker_StartStop(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	// Use a long interval so the goroutine never ticks during the test.
	// performHealthCheck still runs once at start; sqlmock returns an
	// error from Ping which leaves isHealthy=false (the default).
	hc := NewHealthChecker(db, time.Hour, 100*time.Millisecond)
	hc.Start()
	// Tiny sleep to let the initial performHealthCheck run.
	time.Sleep(50 * time.Millisecond)
	hc.Stop()
}

func TestHealthChecker_IsHealthy_Default(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	hc := NewHealthChecker(db, time.Minute, time.Second)
	if hc.IsHealthy() {
		t.Error("default state must be unhealthy")
	}
}

func TestHealthChecker_IsHealthy_AfterSetTrue(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	hc := NewHealthChecker(db, time.Minute, time.Second)
	hc.mu.Lock()
	hc.isHealthy = true
	hc.mu.Unlock()
	if !hc.IsHealthy() {
		t.Error("set isHealthy=true should be reflected")
	}
}

func TestHealthChecker_GetLastCheck(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	hc := NewHealthChecker(db, time.Minute, time.Second)
	if !hc.GetLastCheck().IsZero() {
		t.Error("fresh checker should have zero lastCheck")
	}
	now := time.Now()
	hc.mu.Lock()
	hc.lastCheck = now
	hc.mu.Unlock()
	if !hc.GetLastCheck().Equal(now) {
		t.Error("GetLastCheck should reflect stored time")
	}
}

// performHealthCheck on a sqlmock-backed DB will fail Ping (sqlmock
// requires MonitorPingsOption to handle Ping), which exercises the
// error path. We can't easily test the happy path without real Postgres.
func TestHealthChecker_performHealthCheck_PingFailureMarksUnhealthy(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	hc := NewHealthChecker(db, time.Minute, 100*time.Millisecond)
	// Pre-set healthy=true to verify the failure transitions it to false.
	hc.mu.Lock()
	hc.isHealthy = true
	hc.mu.Unlock()
	hc.performHealthCheck()
	if hc.IsHealthy() {
		t.Error("ping failure should transition healthy -> unhealthy")
	}
	if hc.GetLastCheck().IsZero() {
		t.Error("lastCheck should be set even on failure")
	}
}

// Direct verification: when the underlying db has been closed mid-check,
// performHealthCheck should still complete without panicking.
func TestHealthChecker_performHealthCheck_OnClosedDB(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	hc := NewHealthChecker(db, time.Minute, 100*time.Millisecond)
	// Manually close the underlying mock db.
	_ = db.Close()
	// Should not panic; should mark unhealthy.
	hc.performHealthCheck()
	if hc.IsHealthy() {
		t.Error("closed DB should mark unhealthy")
	}
}

// Unused 'sql' import suppression -- referenced via NewHealthChecker
// parameter type indirectly.
var _ = sql.ErrNoRows
