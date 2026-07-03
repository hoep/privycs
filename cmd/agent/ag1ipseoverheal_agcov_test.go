package main

import (
	"testing"
)

// Note: Start() is intentionally NOT exercised here. It spawns a long-lived
// goroutine (recoveryLoop) that runs a blocking select over a ticker, which
// is explicitly excluded from this batch. repairVethAndRoutes and recoverExit
// are also skipped: both shell out via the unswappable os/exec.Command
// directly (not the package-level execCommand var) to mutate real host
// networking state (veth pairs, iptables NAT rules, IPSec namespaces), which
// is unsafe to run against a live host in a shared, non-isolated tree.

// ============================================================================
// Stop (early-return / not-running branch only - safe, no goroutine started)
// ============================================================================

func TestAG1IpseOverHealStopNotRunning(t *testing.T) {
	r := &IPSecOverlayHealthRecovery{
		stopCh: make(chan struct{}),
	}
	// running is false (zero value) - Stop must return immediately without
	// closing stopCh (which would otherwise panic if closed twice).
	r.Stop()
	r.Stop() // idempotent when never started
}

// ============================================================================
// checkConnectivity / measureLatency
// ============================================================================
// These call GetNSChecker().Check(), whose subprocess start is already
// neutralized by the hermetic TestMain (--ns-checker re-exec fails fast via
// exec.Command("false")). The fallback exec path then runs `ip netns exec
// <nonexistent-namespace> ...`, which fails immediately because the
// namespace does not exist - fast, deterministic, and side-effect free.

func TestAG1IpseOverHealCheckConnectivityNoNamespace(t *testing.T) {
	r := &IPSecOverlayHealthRecovery{}
	ok := r.checkConnectivity("nonexistent-test-exit-12345")
	if ok {
		t.Error("expected checkConnectivity to fail for a nonexistent namespace")
	}
}

func TestAG1IpseOverHealMeasureLatencyNoNamespace(t *testing.T) {
	r := &IPSecOverlayHealthRecovery{}
	latency := r.measureLatency("nonexistent-test-exit-12345")
	if latency != 0 {
		t.Errorf("expected 0 latency for unreachable namespace, got %d", latency)
	}
}
