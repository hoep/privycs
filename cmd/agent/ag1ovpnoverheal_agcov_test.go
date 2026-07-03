package main

import (
	"testing"
)

// Tests for cmd/agent/ovpn_overlay_health_recovery.go

// ---------------------------------------------------------------------------
// updateHealthyExitStatus (PURE) - relies on the hermetic TestMain stub,
// which makes `ip netns list` return empty output on every host, so
// IsOvpnOverlayNamespaceRunning is always false and the namespace/pid-file
// check is never reached (no real system state touched).
// ---------------------------------------------------------------------------

func TestAG1OvpnOverHeal_updateHealthyExitStatus_NotRunning(t *testing.T) {
	t.Parallel()
	r := &OvpnOverlayHealthRecovery{}
	entries := []*OvpnOverlayExitEntry{
		{ExitName: "ag1cov-exit-a", ExitID: 1, Autostart: true, LatencyMs: 42},
		{ExitName: "ag1cov-exit-b", ExitID: 2, Autostart: false, LatencyMs: 7},
	}
	r.updateHealthyExitStatus(entries)

	for _, e := range entries {
		if e.LatencyMs != 0 {
			t.Errorf("exit %s: expected LatencyMs reset to 0 for a namespace that isn't running, got %d", e.ExitName, e.LatencyMs)
		}
	}
}

func TestAG1OvpnOverHeal_updateHealthyExitStatus_EmptyList(t *testing.T) {
	t.Parallel()
	r := &OvpnOverlayHealthRecovery{}
	r.updateHealthyExitStatus(nil)
}

// ---------------------------------------------------------------------------
// syncHealthStatusToGateway (PURE) - guarded early return when startup/agent
// is unavailable, never touches r.state.
// ---------------------------------------------------------------------------

func TestAG1OvpnOverHeal_syncHealthStatusToGateway_NoStartup(t *testing.T) {
	t.Parallel()
	r := &OvpnOverlayHealthRecovery{}
	r.syncHealthStatusToGateway()
}

func TestAG1OvpnOverHeal_syncHealthStatusToGateway_StartupWithNilAgent(t *testing.T) {
	t.Parallel()
	r := &OvpnOverlayHealthRecovery{startup: &OvpnOverlayStartupManager{}}
	r.syncHealthStatusToGateway()
}

// ---------------------------------------------------------------------------
// checkTCPConnectivity / measureLatency (PURE) - use a deliberately invalid
// namespace/exit identifier so the ns-checker fallback's
// validateShellIdentifier check rejects it immediately, short-circuiting
// before any real subprocess (ip netns exec / openssl / sudo) is invoked.
// This keeps the test deterministic on every host, including ones where
// sudo requires a password.
// ---------------------------------------------------------------------------

func TestAG1OvpnOverHeal_checkTCPConnectivity_InvalidNamespace(t *testing.T) {
	t.Parallel()
	r := &OvpnOverlayHealthRecovery{}
	ok := r.checkTCPConnectivity("ag1cov-exit", "bad namespace!")
	if ok {
		t.Fatalf("expected false for an invalid namespace identifier")
	}
}

func TestAG1OvpnOverHeal_measureLatency_InvalidExitName(t *testing.T) {
	t.Parallel()
	r := &OvpnOverlayHealthRecovery{}
	// GetOvpnNamespaceName prefixes "ns-" to whatever we pass; embedding an
	// invalid character here produces an invalid namespace identifier too.
	lat := r.measureLatency("bad!exit")
	if lat != 0 {
		t.Fatalf("expected latency 0 for an invalid namespace identifier, got %d", lat)
	}
}
