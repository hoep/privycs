package main

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// Coverage tests for cmd/gateway/db_maintenance_scheduler.go DB-backed
// functions. Strategy: sqlmock-backed *sql.DB with NO expectations
// registered, so DB calls error and we exercise the error-handling path
// deterministically. We build ScheduledMaintenanceWorker directly (not via
// the package-level singleton GetScheduledMaintenanceWorker) to keep tests
// isolated.

func d1DbMainScheNewWorker(t *testing.T) *ScheduledMaintenanceWorker {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &ScheduledMaintenanceWorker{
		db: db,
		config: ScheduledMaintenanceConfig{
			Enabled:       false,
			IntervalHours: 24,
		},
	}
}

func TestD1DbMainSche_loadConfig_DBError(t *testing.T) {
	w := d1DbMainScheNewWorker(t)

	// No return value: SELECT fails, then the fallback CREATE TABLE /
	// INSERT default-config statements also fail (all unmatched against
	// the mock). Verify no panic.
	w.loadConfig()
}

func TestD1DbMainSche_saveConfig_DBError(t *testing.T) {
	w := d1DbMainScheNewWorker(t)

	err := w.saveConfig()
	if err == nil {
		t.Error("expected error on DB failure")
	}
}

func TestD1DbMainSche_saveRunResult_DBError(t *testing.T) {
	w := d1DbMainScheNewWorker(t)

	// No return value: verify no panic when the UPDATE fails.
	w.saveRunResult("failed", "test message", 123)
}
