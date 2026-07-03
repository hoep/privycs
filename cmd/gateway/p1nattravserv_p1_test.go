package main

// Coverage tests for nat_traversal_server.go (Phase P1 batch).
//
// Covered: pionLogger.Trace/Tracef/Debug/Debugf (no-op bridges to
// pion/logging), and NATTraversalServer.Start/Stop on their safe,
// no-real-network branches (both STUN and TURN disabled -> Start no-ops;
// not-yet-running -> Stop no-ops). Actually binding UDP/TCP listeners and
// spinning up the pion/turn server is deliberately out of scope here: it
// opens real sockets and requires a working shared-secret credential
// service, which isn't safe to exercise from a shared, non-isolated test
// tree.

import "testing"

func TestP1NatTravServ_PionLoggerNoops(t *testing.T) {
	l := &pionLogger{scope: "p1-test"}
	l.Trace("trace message")
	l.Tracef("trace message %d", 1)
	l.Debug("debug message")
	l.Debugf("debug message %d", 1)
}

func TestP1NatTravServ_Start_BothDisabled_Noop(t *testing.T) {
	s := &NATTraversalServer{config: NATTraversalConfig{}}
	if err := s.Start(); err != nil {
		t.Fatalf("expected nil error when STUN/TURN disabled, got %v", err)
	}
	if s.IsRunning() {
		t.Fatalf("expected server to remain stopped")
	}
}

func TestP1NatTravServ_Stop_NotRunning_Noop(t *testing.T) {
	s := &NATTraversalServer{}
	if err := s.Stop(); err != nil {
		t.Fatalf("expected nil error when server was never started, got %v", err)
	}
}
