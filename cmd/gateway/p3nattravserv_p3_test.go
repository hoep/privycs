package main

// Coverage tests for nat_traversal_server.go (P3 batch).
//
// Covers:
//   pionLogger.Trace/Tracef/Debug/Debugf -- no-op leveled-log methods
//   NATTraversalServer.Start            -- disabled-config early-return path
//   NATTraversalServer.Stop             -- not-running no-op path
//
// Start()'s full success path opens real UDP/TCP listeners and talks to a
// pion/turn server -- not safe/portable to exercise in a unit test. We only
// exercise the documented "both STUN and TURN disabled" early return (no
// network, no goroutines) and the "already stopped" no-op in Stop().

import (
	"testing"
)

// pionLogger's Trace/Tracef/Debug/Debugf are deliberately no-ops (pion's
// verbose levels are not bridged to our logger). Call them to ensure they
// never panic regardless of arguments.
func TestP3NatTravServPionLoggerNoopMethods(t *testing.T) {
	l := &pionLogger{scope: "test"}
	l.Trace("hello")
	l.Tracef("hello %s", "world")
	l.Debug("hello")
	l.Debugf("hello %s", "world")
	// No assertions possible (no-ops); reaching this line without a panic
	// is the pass condition.
}

// CONTRACT PIN: when both STUN and TURN are disabled in config, Start()
// must return nil without opening any listener or touching credSvc (which
// may be nil in that case, as it is here).
func TestP3NatTravServStartBothDisabledNoop(t *testing.T) {
	srv := NewNATTraversalServer(NATTraversalConfig{}, nil)
	if err := srv.Start(); err != nil {
		t.Fatalf("Start() with both STUN and TURN disabled should be a no-op, got err: %v", err)
	}
	if srv.IsRunning() {
		t.Error("server should not be marked running when both STUN and TURN are disabled")
	}
}

// CONTRACT PIN: Stop() on a server that was never started must be a no-op
// returning nil (no nil-pointer panic on the never-initialized turnServer).
func TestP3NatTravServStopWhenNotRunningNoop(t *testing.T) {
	srv := NewNATTraversalServer(NATTraversalConfig{}, nil)
	if err := srv.Stop(); err != nil {
		t.Fatalf("Stop() on a never-started server should be a no-op, got err: %v", err)
	}
}

// Calling Start() twice with the disabled config should behave the same way
// both times (idempotent no-op), since s.running never flips to true.
func TestP3NatTravServStartDisabledTwiceIdempotent(t *testing.T) {
	srv := NewNATTraversalServer(NATTraversalConfig{}, nil)
	if err := srv.Start(); err != nil {
		t.Fatalf("first Start() failed: %v", err)
	}
	if err := srv.Start(); err != nil {
		t.Fatalf("second Start() failed: %v", err)
	}
}
