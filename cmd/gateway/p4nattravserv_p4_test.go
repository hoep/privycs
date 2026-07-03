package main

import (
	"testing"
)

// TestP4NatTravServPionLoggerNoop verifies the no-op pionLogger methods never panic.
func TestP4NatTravServPionLoggerNoop(t *testing.T) {
	l := &pionLogger{scope: "test"}
	l.Trace("hello")
	l.Tracef("hello %s", "world")
	l.Debug("hello")
	l.Debugf("hello %s", "world")
	// If we reach here without panicking, the no-op methods behaved as expected.
}

// TestP4NatTravServStartBothDisabled verifies Start() short-circuits and returns nil
// when both STUN and TURN are disabled, without opening any listeners.
func TestP4NatTravServStartBothDisabled(t *testing.T) {
	cfg := NATTraversalConfig{}
	cfg.STUNEnabled = false
	cfg.TURNEnabled = false

	s := NewNATTraversalServer(cfg, nil)
	if err := s.Start(); err != nil {
		t.Fatalf("expected nil error when both STUN/TURN disabled, got %v", err)
	}
	if s.IsRunning() {
		t.Fatalf("expected server not running after no-op start")
	}
}

// TestP4NatTravServStopWhenNotRunning verifies Stop() is a safe no-op when the
// server was never started.
func TestP4NatTravServStopWhenNotRunning(t *testing.T) {
	cfg := NATTraversalConfig{}
	s := NewNATTraversalServer(cfg, nil)
	if err := s.Stop(); err != nil {
		t.Fatalf("expected nil error stopping a non-running server, got %v", err)
	}
	if s.IsRunning() {
		t.Fatalf("expected IsRunning() false")
	}
}

// TestP4NatTravServDoubleStartBothDisabled verifies calling Start() twice with
// both disabled is idempotent (still not running, no error).
func TestP4NatTravServDoubleStartBothDisabled(t *testing.T) {
	cfg := NATTraversalConfig{}
	s := NewNATTraversalServer(cfg, nil)
	if err := s.Start(); err != nil {
		t.Fatalf("first Start() failed: %v", err)
	}
	if err := s.Start(); err != nil {
		t.Fatalf("second Start() failed: %v", err)
	}
	if s.IsRunning() {
		t.Fatalf("server should not be marked running since both STUN/TURN disabled")
	}
}
