package main

// Coverage tests for twin_backstop_worker.go.
//
// Strategy: NewTwinBackstopWorker is a trivial constructor. runOnce is
// exercised directly against Gateways with nil/mocked DB state -- every
// path it can take (disabled, nil dbManager, nil db, list-query error)
// returns without spawning a goroutine or blocking. Stop() is exercised
// without ever calling Start(): we simulate "the worker loop already
// exited" by closing doneChan ourselves first so Stop()'s blocking
// receive returns immediately, instead of running the real Start() loop
// (which sleeps on a 60s timer and is out of scope for this test).

import (
	"testing"
)

// ---------------------------------------------------------------------
// NewTwinBackstopWorker
// ---------------------------------------------------------------------

func TestP2TwinBackWorkNewTwinBackstopWorker_InitializesChannelsAndGateway(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	w := NewTwinBackstopWorker(gw)
	if w.gateway != gw {
		t.Error("expected gateway to be wired")
	}
	if w.stopChan == nil || w.doneChan == nil {
		t.Error("expected stopChan and doneChan to be initialized")
	}
}

// ---------------------------------------------------------------------
// Stop
// ---------------------------------------------------------------------

func TestP2TwinBackWorkStop_ReturnsWhenDoneChanAlreadyClosed(t *testing.T) {
	t.Parallel()
	w := NewTwinBackstopWorker(&Gateway{})
	// Simulate the worker loop having already exited (as if Start() had
	// returned) so Stop()'s <-w.doneChan does not block.
	close(w.doneChan)
	w.Stop()
	// Reaching here without deadlocking is the assertion; also verify
	// stopChan was actually closed by Stop().
	select {
	case _, open := <-w.stopChan:
		if open {
			t.Error("expected stopChan to be closed")
		}
	default:
		t.Error("expected stopChan to be immediately readable (closed)")
	}
}

// ---------------------------------------------------------------------
// runOnce
// ---------------------------------------------------------------------

func TestP2TwinBackWorkRunOnce_NilDBManagerReturnsWithoutPanic(t *testing.T) {
	t.Parallel()
	w := NewTwinBackstopWorker(&Gateway{})
	w.runOnce()
}

func TestP2TwinBackWorkRunOnce_MockedDBReturnsWithoutPanic(t *testing.T) {
	t.Parallel()
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	w := NewTwinBackstopWorker(gw)
	// Whatever the (possibly cached) autosync settings say, this must
	// complete synchronously without panicking: either backstop is
	// disabled (early return), or it's enabled and the twin-listing
	// query fails against the mock DB (also a clean early return).
	w.runOnce()
}
