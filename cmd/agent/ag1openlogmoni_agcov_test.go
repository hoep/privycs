package main

import (
	"os/exec"
	"testing"
	"time"
)

// Tests for cmd/agent/openvpn_log_monitor.go
//
// NOTE: Start() is intentionally NOT tested here: it spawns background
// goroutines (syncExistingConnections, periodicStatusSync, monitorJournal/
// monitorLogFile), which this batch excludes on purpose.

func AG1OpenLogMoniNewMonitor() *OpenVPNLogMonitor {
	return &OpenVPNLogMonitor{
		agent:              &WebSocketAgent{},
		logFile:            "",
		stopCh:             make(chan struct{}),
		useJournal:         true,
		pendingDisconnects: make(map[string]time.Time),
		knownClients:       make(map[string]OpenVPNClientInfo),
	}
}

func TestAG1OpenLogMoniStopClosesChannel(t *testing.T) {
	m := AG1OpenLogMoniNewMonitor()

	m.Stop()

	select {
	case _, ok := <-m.stopCh:
		if ok {
			t.Errorf("expected stopCh to be closed")
		}
	default:
		t.Errorf("expected stopCh receive to not block after Stop")
	}
}

func TestAG1OpenLogMoniStopWithNilTailCmdProcess(t *testing.T) {
	m := AG1OpenLogMoniNewMonitor()
	// tailCmd set but never Start()-ed, so Process is nil; Stop must not panic.
	m.tailCmd = exec.Command("true")

	m.Stop()
}

func TestAG1OpenLogMoniSendFullStatusUpdateUnauthenticated(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	// Force every exec-backed helper (e.g. collectOpenVPNInterfaceNetworkInfos)
	// to fail fast and deterministically regardless of host state.
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}

	m := AG1OpenLogMoniNewMonitor()
	// agent is unauthenticated (zero-value WebSocketAgent), so SendMessage
	// returns an error internally which sendFullStatusUpdate merely logs;
	// this call must complete without panicking.
	m.sendFullStatusUpdate()
}

func TestAG1OpenLogMoniSyncExistingConnections(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}

	m := AG1OpenLogMoniNewMonitor()

	// syncExistingConnections sleeps 5s internally before scanning status
	// files (none of which exist on a bare test host), then returns. Called
	// synchronously and directly: it is bounded (a single 5s sleep, no
	// internal loop) so this is safe to wait out inline.
	start := time.Now()
	m.syncExistingConnections()
	if elapsed := time.Since(start); elapsed < 5*time.Second {
		t.Errorf("expected syncExistingConnections to wait at least 5s, only waited %v", elapsed)
	}
}
