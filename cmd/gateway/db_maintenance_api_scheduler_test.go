package main

// Coverage tests for ScheduledMaintenanceWorker (Phase F-190).
//
// Covers:
//   Start -- idempotent (no-op if already running)
//   Stop  -- idempotent (no-op if not running)
//
// runScheduler runs a 1-minute ticker so we don't exercise it
// directly; integration tests cover the live path.

import (
	"testing"
)

// CONTRACT PIN: Start on an already-running worker is a no-op
// (early-return). Without idempotence, Start->Start would spawn
// two background goroutines using the same stopChan; only one
// would receive the close signal, leaking the other.
func TestScheduledMaintenanceWorker_StartIdempotent(t *testing.T) {
	t.Parallel()
	w := &ScheduledMaintenanceWorker{}
	w.running = true // pretend already started
	w.Start()        // must early-return
	// Cannot verify "no goroutine spawned" directly; the contract is
	// "no panic, no second goroutine". The early-return path doesn't
	// even touch stopChan, so nothing observable changes.
}

// CONTRACT PIN: Stop on a not-running worker is a no-op (early-
// return BEFORE close(stopChan)). Without idempotence, calling
// Stop twice would panic on double-close.
func TestScheduledMaintenanceWorker_StopWhenNotRunningNoOp(t *testing.T) {
	t.Parallel()
	w := &ScheduledMaintenanceWorker{running: false}
	w.Stop() // must not panic
}

// CONTRACT PIN: Stop on a running worker closes stopChan and
// flips running=false. The Start->Stop happy path.
func TestScheduledMaintenanceWorker_StopFlipsAndCloses(t *testing.T) {
	t.Parallel()
	w := &ScheduledMaintenanceWorker{
		running:  true,
		stopChan: make(chan struct{}),
	}
	w.Stop()
	if w.running {
		t.Error("Stop must clear running flag")
	}
	// stopChan must be closed.
	select {
	case _, ok := <-w.stopChan:
		if ok {
			t.Error("stopChan should be closed, not signaled")
		}
	default:
		t.Error("stopChan should be closed (non-blocking read should not default)")
	}
}

// CONTRACT PIN: GetScheduledMaintenanceWorker returns the same
// singleton across calls. The function is the public accessor for
// the worker; drift to per-call creation would break the start/
// stop lifecycle.
func TestGetScheduledMaintenanceWorker_ReturnsSingleton(t *testing.T) {
	// not parallel: mutates package-global maintenanceWorker
	// Reset singleton so we observe the first-call creation path.
	workerMutex.Lock()
	maintenanceWorker = nil
	workerMutex.Unlock()
	defer func() {
		workerMutex.Lock()
		maintenanceWorker = nil
		workerMutex.Unlock()
	}()

	a := GetScheduledMaintenanceWorker(nil)
	if a == nil {
		t.Fatal("worker must not be nil")
	}
	b := GetScheduledMaintenanceWorker(nil)
	if a != b {
		t.Error("repeated calls must return the same singleton")
	}
}

// CONTRACT PIN: loadConfig is a no-op when db is nil (the
// bootstrap path before the DB is wired). Without this guard, a
// nil deref would crash the GetScheduledMaintenanceWorker call.
func TestScheduledMaintenanceWorker_LoadConfigNilDBNoOp(t *testing.T) {
	t.Parallel()
	w := &ScheduledMaintenanceWorker{db: nil}
	// Must not panic.
	w.loadConfig()
}
