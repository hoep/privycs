package main

import (
	"testing"
)

// Tests for cmd/agent/peer_health_reporter.go

func TestAG1PeerHealRepoStopWhenRunning(t *testing.T) {
	t.Parallel()
	r := &PeerHealthReporter{
		stopCh:    make(chan struct{}),
		restartCh: make(chan struct{}, 1),
		running:   true,
	}
	r.Stop()

	if r.running {
		t.Errorf("expected running=false after Stop")
	}
	select {
	case _, ok := <-r.stopCh:
		if ok {
			t.Errorf("expected stopCh to be closed")
		}
	default:
		t.Errorf("expected stopCh to be closed (receive should not block)")
	}
}

func TestAG1PeerHealRepoStopWhenNotRunning(t *testing.T) {
	t.Parallel()
	r := &PeerHealthReporter{
		stopCh:    make(chan struct{}),
		restartCh: make(chan struct{}, 1),
		running:   false,
	}
	// Should be a no-op and must not panic or close stopCh.
	r.Stop()

	select {
	case <-r.stopCh:
		t.Errorf("stopCh should not be closed when Stop is called while not running")
	default:
	}
}

func TestAG1PeerHealRepoCollectAndReportNoOverlayStates(t *testing.T) {
	t.Parallel()
	r := &PeerHealthReporter{
		agent:     &WebSocketAgent{},
		stopCh:    make(chan struct{}),
		restartCh: make(chan struct{}, 1),
	}
	// All overlay states are nil -> no entries collected -> early return, no
	// SendMessage call, so this must not panic even without a live connection.
	r.collectAndReport()
}

func TestAG1PeerHealRepoCheckWireGuardNamespaceOffline(t *testing.T) {
	t.Parallel()
	r := &PeerHealthReporter{
		agent:     &WebSocketAgent{},
		stopCh:    make(chan struct{}),
		restartCh: make(chan struct{}, 1),
	}

	entry := r.checkWireGuardNamespace("peer-offline", 5, 10)

	if entry.PeerName != "peer-offline" {
		t.Errorf("expected PeerName 'peer-offline', got %s", entry.PeerName)
	}
	if entry.PeerID != 5 {
		t.Errorf("expected PeerID 5, got %d", entry.PeerID)
	}
	if entry.InterfaceID != 10 {
		t.Errorf("expected InterfaceID 10, got %d", entry.InterfaceID)
	}
	if entry.ExitType != "wireguard" {
		t.Errorf("expected ExitType 'wireguard', got %s", entry.ExitType)
	}
	if entry.Namespace != "ns-peer-offline" {
		t.Errorf("expected Namespace 'ns-peer-offline', got %s", entry.Namespace)
	}
	// Since the namespace is not actually running in the test environment,
	// health status should be reported as offline.
	if entry.HealthStatus != "offline" {
		t.Errorf("expected HealthStatus 'offline', got %s", entry.HealthStatus)
	}
	if entry.IsConnected {
		t.Errorf("expected IsConnected=false for offline namespace")
	}
}

func TestAG1PeerHealRepoDiscoverWireGuardNamespaces(t *testing.T) {
	t.Parallel()
	// This exercises the real (unmocked) "ip netns list" invocation with a
	// bounded 5s context timeout; on any host it must return without panicking
	// and without hanging past the timeout.
	result := discoverWireGuardNamespaces()
	// Result may be nil or populated depending on host state; just verify the
	// call completes and returns a []string (implicit via compilation) and
	// every returned entry (if any) looks like a namespace-derived peer name.
	for _, name := range result {
		if name == "" {
			t.Errorf("discoverWireGuardNamespaces returned an empty peer name")
		}
	}
}
