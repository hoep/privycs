package main

// Tests for database_operations.go -- targets the testable funcs that
// have nil-checks at the entry, plus the trivial constructor-nil case.
// Heavy DB-dependent funcs (WriteNetworkMetrics, GetAgentSummary, etc.)
// are thin delegations to other modules and out of scope here.
//
// All 21 funcs were at 0%%. After this file, ~11 are covered on their
// nil/empty fast paths.

import (
	"testing"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// ============================================================================
// NewDatabaseManager -- only the nil-pool branch is unit-testable
// (the success path needs a real Postgres for db.Ping)
// ============================================================================

func TestNewDatabaseManager_NilPoolReturnsError(t *testing.T) {
	t.Parallel()
	dm, err := NewDatabaseManager(nil)
	if err == nil {
		t.Fatal("nil connection pool must return error")
	}
	if dm != nil {
		t.Errorf("constructor must return nil DM on error, got %+v", dm)
	}
}

// ============================================================================
// HealthCheck + GetDB -- nil-pool branches
// ============================================================================

// CONTRACT PIN: HealthCheck on a half-constructed DM (no connection
// pool) returns false. A regression that panicked would crash the
// /api/v1/health endpoint and break every external health probe.
func TestDatabaseManager_HealthCheck_NilPoolReturnsFalse(t *testing.T) {
	t.Parallel()
	dm := &DatabaseManager{connectionPool: nil}
	if dm.HealthCheck() {
		t.Error("nil connection pool must report unhealthy")
	}
}

func TestDatabaseManager_HealthCheck_NilDBFromPoolReturnsFalse(t *testing.T) {
	t.Parallel()
	// connectionPool is non-nil but GetDB returns nil. We construct a
	// fresh ConnectionPoolManager with no currentDB.
	dm := &DatabaseManager{connectionPool: &ConnectionPoolManager{}}
	if dm.HealthCheck() {
		t.Error("nil DB from pool must report unhealthy")
	}
}

// CONTRACT PIN: GetDB on a nil-pool DM returns nil, NEVER panics.
// Every caller does `if dm.GetDB() == nil` -- a panic here would
// crash dozens of upstream handlers.
func TestDatabaseManager_GetDB_NilPoolReturnsNil(t *testing.T) {
	t.Parallel()
	dm := &DatabaseManager{connectionPool: nil}
	if got := dm.GetDB(); got != nil {
		t.Errorf("nil-pool GetDB must return nil, got %+v", got)
	}
}

// ============================================================================
// Close -- nil-pool no-op
// ============================================================================

func TestDatabaseManager_Close_NilPoolReturnsNil(t *testing.T) {
	t.Parallel()
	dm := &DatabaseManager{connectionPool: nil}
	if err := dm.Close(); err != nil {
		t.Errorf("nil-pool Close should be no-op, got: %v", err)
	}
}

// ============================================================================
// SetExitHealthChangeCallback / SetFragStatsCallback / SetPeerStatusManager
// -- all are nil-writer no-ops
// ============================================================================

// CONTRACT PIN: ALL THREE setters must be no-ops when metricsWriter
// is nil. The Gateway initialisation code wires these BEFORE checking
// dm is fully ready; a panic on any of them would crash startup.
func TestDatabaseManager_SetCallbacks_NoOpOnNilWriter(t *testing.T) {
	t.Parallel()
	dm := &DatabaseManager{metricsWriter: nil}
	// Each call must NOT panic.
	dm.SetExitHealthChangeCallback(nil)
	dm.SetFragStatsCallback(nil)
	dm.SetPeerStatusManager(nil)
}

// ============================================================================
// WriteServerMetrics -- nil-repo error + empty-slice no-op
// ============================================================================

func TestDatabaseManager_WriteServerMetrics_NilRepoReturnsError(t *testing.T) {
	t.Parallel()
	dm := &DatabaseManager{serverMetricsRepository: nil}
	err := dm.WriteServerMetrics([]*repository.ServerMetric{{}})
	if err == nil {
		t.Fatal("nil repo must return error")
	}
}

// (The empty-slice short-circuit of WriteServerMetrics would need a
// non-nil repository.ServerMetricsRepository constructed with a sql.DB getter --
// covered by the same testutil.NewSQLMock pattern used elsewhere. The
// nil-repo branch above hits the function regardless.)

// ============================================================================
// GetServerMetricsHistory / GetLatestServerMetric / GetServerMetricTimeSeries
// -- nil-repo branches
// ============================================================================

func TestDatabaseManager_GetServerMetricsHistory_NilRepoReturnsError(t *testing.T) {
	t.Parallel()
	dm := &DatabaseManager{serverMetricsRepository: nil}
	cpu, mem, err := dm.GetServerMetricsHistory("agent-1", time.Hour)
	if err == nil {
		t.Fatal("nil repo must return error")
	}
	if cpu != nil || mem != nil {
		t.Errorf("nil-repo path must return nil slices, got cpu=%v mem=%v", cpu, mem)
	}
}

func TestDatabaseManager_GetLatestServerMetric_NilRepoReturnsError(t *testing.T) {
	t.Parallel()
	dm := &DatabaseManager{serverMetricsRepository: nil}
	got, err := dm.GetLatestServerMetric("agent-1")
	if err == nil {
		t.Fatal("nil repo must return error")
	}
	if got != nil {
		t.Errorf("nil-repo path must return nil metric, got %+v", got)
	}
}

func TestDatabaseManager_GetServerMetricTimeSeries_NilRepoReturnsError(t *testing.T) {
	t.Parallel()
	dm := &DatabaseManager{serverMetricsRepository: nil}
	start := time.Now().Add(-time.Hour)
	end := time.Now()
	got, err := dm.GetServerMetricTimeSeries("agent-1", "cpu_usage", start, end)
	if err == nil {
		t.Fatal("nil repo must return error")
	}
	if got != nil {
		t.Errorf("nil-repo path must return nil series, got %+v", got)
	}
}
