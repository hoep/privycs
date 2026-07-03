package main

// Coverage for cmd/gateway/main.go
// Prefix: P1Main
//
// Only setupSignalHandler is safe to exercise here: main, loadAndInitialize
// and createGateway read real config / dial a real database and can call
// os.Exit(1) on failure, and performGracefulShutdown / stopAllWorkers require
// already-started worker goroutines (their Stop() methods close channels
// that a paired Start() goroutine drains) which we must not spin up in this
// shared, non-isolated test tree.

import (
	"os"
	"testing"
)

func TestP1MainSetupSignalHandlerReturnsBufferedChannel(t *testing.T) {
	sigChan := setupSignalHandler()
	if sigChan == nil {
		t.Fatal("expected a non-nil signal channel")
	}
	if cap(sigChan) != 1 {
		t.Errorf("expected buffered channel with capacity 1, got %d", cap(sigChan))
	}

	// Verify it behaves like a normal os.Signal channel: sending/receiving a
	// value on it (rather than relying on the OS to deliver a real signal)
	// confirms the returned channel is usable without invoking signal.Notify
	// side effects a second time.
	select {
	case sigChan <- os.Interrupt:
	default:
		t.Error("expected to be able to enqueue a signal without blocking")
	}
	select {
	case <-sigChan:
	default:
		t.Error("expected to be able to receive the enqueued signal")
	}
}
