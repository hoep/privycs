package main

// Coverage for cmd/gateway/db_maintenance_scheduler.go:
//   PURE: GetConfig
//   HTTP: HandleGetScheduledConfig
//
// HandleRunScheduledNow is intentionally SKIPPED: it spawns a background
// goroutine (go worker.runMaintenance()) which would race against the
// per-test sqlmock DB being closed at test cleanup and pollute the
// package-global maintenanceWorker singleton used by other tests.
//
// GetScheduledMaintenanceWorker is a package-level singleton guarded by
// workerMutex; we reset it before/after our HTTP test (mirroring the
// existing db_maintenance_api_scheduler_test.go pattern) so we observe a
// deterministic first-call creation instead of a leftover worker from
// another test in the package.

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// ---------------------------------------------------------------------------
// GetConfig
// ---------------------------------------------------------------------------

func TestP3DbMainScheGetConfig_ReturnsCurrentSnapshot(t *testing.T) {
	t.Parallel()
	now := time.Now()
	w := &ScheduledMaintenanceWorker{
		config: ScheduledMaintenanceConfig{
			Enabled:        true,
			IntervalHours:  6,
			VacuumEnabled:  true,
			AnalyzeEnabled: false,
			ReindexEnabled: true,
			LastRun:        now,
			LastRunStatus:  "success",
		},
	}

	cfg := w.GetConfig()

	if !cfg.Enabled {
		t.Error("expected Enabled=true")
	}
	if cfg.IntervalHours != 6 {
		t.Errorf("IntervalHours = %d, want 6", cfg.IntervalHours)
	}
	if cfg.AnalyzeEnabled {
		t.Error("expected AnalyzeEnabled=false")
	}
	if !cfg.ReindexEnabled {
		t.Error("expected ReindexEnabled=true")
	}
	if cfg.LastRunStatus != "success" {
		t.Errorf("LastRunStatus = %q, want success", cfg.LastRunStatus)
	}
}

// ---------------------------------------------------------------------------
// HandleGetScheduledConfig
// ---------------------------------------------------------------------------

func TestP3DbMainScheHandleGetScheduledConfig_ReturnsDefaults(t *testing.T) {
	// Not parallel: mutates the package-global maintenanceWorker singleton.
	workerMutex.Lock()
	maintenanceWorker = nil
	workerMutex.Unlock()
	defer func() {
		workerMutex.Lock()
		maintenanceWorker = nil
		workerMutex.Unlock()
	}()

	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	h := NewDBMaintenanceAPIHandler(func() *sql.DB { return db })
	req := httptest.NewRequest(http.MethodGet, "/api/v1/db-maintenance/scheduled-config", nil)
	w := httptest.NewRecorder()

	h.HandleGetScheduledConfig(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}

	var cfg ScheduledMaintenanceConfig
	if err := json.Unmarshal(w.Body.Bytes(), &cfg); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	// loadConfig's initial query fails against the no-expectation mock DB,
	// and the fallback CREATE TABLE / INSERT also fail against the mock,
	// so the constructor defaults are left untouched.
	if cfg.IntervalHours != 24 {
		t.Errorf("IntervalHours = %d, want default 24", cfg.IntervalHours)
	}
	if !cfg.VacuumEnabled {
		t.Error("expected default VacuumEnabled=true")
	}
	if cfg.Enabled {
		t.Error("expected default Enabled=false")
	}
}
