package main

import (
	"testing"
)

// TestP2NatTravServPionLoggerNoopMethods exercises the no-op Trace/Debug
// log methods on pionLogger, which simply discard the message. They exist
// to satisfy the pion/logging.LeveledLogger interface; calling them must
// never panic regardless of arguments.
func TestP2NatTravServPionLoggerNoopMethods(t *testing.T) {
	l := &pionLogger{scope: "p2test"}
	l.Trace("hello")
	l.Tracef("hello %s %d", "world", 42)
	l.Debug("")
	l.Debugf("%s", "")
}

// TestP2NatTravServStartBothDisabledIsNoop verifies Start() returns nil and
// leaves the server not-running when both STUN and TURN are disabled in the
// config (the earliest return branch, before any listener is created).
func TestP2NatTravServStartBothDisabledIsNoop(t *testing.T) {
	s := NewNATTraversalServer(NATTraversalConfig{}, nil)
	if err := s.Start(); err != nil {
		t.Fatalf("expected nil error when STUN/TURN disabled, got %v", err)
	}
	if s.IsRunning() {
		t.Fatal("expected server to not be running")
	}
	if s.ListenAddress() != "" {
		t.Fatal("expected empty listen address when not running")
	}
	if s.UptimeSeconds() != 0 {
		t.Fatal("expected zero uptime when not running")
	}
}

// TestP2NatTravServStartInvalidPortErrors verifies Start() surfaces an error
// when the UDP listener cannot bind to the configured (invalid) STUN port,
// without needing a real credential service.
func TestP2NatTravServStartInvalidPortErrors(t *testing.T) {
	cfg := NATTraversalConfig{}
	cfg.STUNEnabled = true
	cfg.STUNPort = -1 // invalid port -> net.ListenPacket must fail

	s := NewNATTraversalServer(cfg, nil)
	if err := s.Start(); err == nil {
		t.Fatal("expected error starting with an invalid STUN port")
	}
	if s.IsRunning() {
		t.Fatal("server must not be marked running after a failed Start")
	}
}

// TestP2NatTravServStopWhenNotRunning verifies Stop() is a safe no-op when
// the server was never started (running == false short-circuit).
func TestP2NatTravServStopWhenNotRunning(t *testing.T) {
	s := NewNATTraversalServer(NATTraversalConfig{}, nil)
	if err := s.Stop(); err != nil {
		t.Fatalf("expected nil error stopping a never-started server, got %v", err)
	}
}
