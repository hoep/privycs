package main

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// ============================================================================
// Coverage tests for cmd/agent/overlay_health_recovery.go
//
// These tests reach the exec/file paths of OverlayHealthRecovery by swapping
// the package-level shell-out primitives (execCommand / execCommandContext).
// Because those vars are process-global, NONE of these tests may run in
// parallel, and every swap is restored via t.Cleanup.
// ============================================================================

// uc5OvlHealthOK returns a command that exits 0 with empty stdout.
func uc5OvlHealthOK() *exec.Cmd { return exec.Command("true") }

// uc5OvlHealthFail returns a command that exits non-zero.
func uc5OvlHealthFail() *exec.Cmd { return exec.Command("false") }

// uc5OvlHealthPrintf returns a command whose stdout is exactly s.
func uc5OvlHealthPrintf(s string) *exec.Cmd { return exec.Command("printf", "%s", s) }

// uc5OvlHealthSwapExec installs an execCommand routing closure and restores it.
func uc5OvlHealthSwapExec(t *testing.T, route func(joined, name string, args []string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		joined := strings.Join(append([]string{name}, args...), " ")
		return route(joined, name, args)
	}
}

// uc5OvlHealthSwapExecCtx installs an execCommandContext routing closure.
func uc5OvlHealthSwapExecCtx(t *testing.T, route func(joined string) *exec.Cmd) {
	t.Helper()
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = func(_ context.Context, name string, args ...string) *exec.Cmd {
		joined := strings.Join(append([]string{name}, args...), " ")
		return route(joined)
	}
}

// ----------------------------------------------------------------------------
// Constructor / interval accessors
// ----------------------------------------------------------------------------

func TestUc5OvlHealthNewAndInterval(t *testing.T) {
	st := NewOverlayState("agent-uc5")
	r := NewOverlayHealthRecovery(st, nil, 3*time.Minute)
	if r == nil {
		t.Fatal("expected non-nil recovery")
	}
	if r.getInterval() != 3*time.Minute {
		t.Fatalf("interval = %v, want 3m", r.getInterval())
	}
	if r.stopCh == nil || r.restartCh == nil {
		t.Fatal("channels not initialised")
	}

	// Same value: no change, restartCh stays empty.
	r.UpdateInterval(3 * time.Minute)
	if len(r.restartCh) != 0 {
		t.Fatal("same-value UpdateInterval should not signal restart")
	}

	// Different value: interval updated + restart signalled.
	r.UpdateInterval(9 * time.Minute)
	if r.getInterval() != 9*time.Minute {
		t.Fatalf("interval = %v, want 9m", r.getInterval())
	}
	if len(r.restartCh) != 1 {
		t.Fatal("different-value UpdateInterval should signal restart")
	}

	// Second different update while restartCh already full: must not block.
	r.UpdateInterval(11 * time.Minute)
	if r.getInterval() != 11*time.Minute {
		t.Fatalf("interval = %v, want 11m", r.getInterval())
	}
}

// ----------------------------------------------------------------------------
// Start / Stop lifecycle (drives recoveryLoop ticker + restart branches)
// ----------------------------------------------------------------------------

func TestUc5OvlHealthStartStopLifecycle(t *testing.T) {
	// Empty state => checkAndRecoverNamespaces returns immediately, no exec.
	st := NewOverlayState("agent-uc5-life")
	r := NewOverlayHealthRecovery(st, nil, 5*time.Millisecond)

	// Stop before start: early-return path.
	r.Stop()

	r.Start()
	// Double start: running==true early-return path.
	r.Start()

	// Let the ticker fire at least once (empty-state no-op).
	time.Sleep(20 * time.Millisecond)

	// Trigger recoveryLoop restartCh branch via interval change.
	r.UpdateInterval(7 * time.Millisecond)
	time.Sleep(20 * time.Millisecond)

	r.Stop()
	// Double stop: not-running early-return path.
	r.Stop()
}

// ----------------------------------------------------------------------------
// syncHealthStatusToGateway: nil-agent short-circuits
// ----------------------------------------------------------------------------

func TestUc5OvlHealthSyncNilAgent(t *testing.T) {
	st := NewOverlayState("agent-uc5-sync")

	// startup == nil
	r1 := &OverlayHealthRecovery{state: st, startup: nil}
	r1.syncHealthStatusToGateway() // must not panic

	// startup != nil but agent == nil
	r2 := &OverlayHealthRecovery{state: st, startup: &OverlayStartupManager{}}
	r2.syncHealthStatusToGateway() // must not panic
}

// ----------------------------------------------------------------------------
// checkConnectivity: success and failure through the exec fallback
// ----------------------------------------------------------------------------

func TestUc5OvlHealthCheckConnectivity(t *testing.T) {
	// Keep the ns-checker subprocess start() failing fast so Check() falls back
	// to the exec path we control via execCommandContext.
	uc5OvlHealthSwapExec(t, func(_, _ string, _ []string) *exec.Cmd {
		return uc5OvlHealthOK() // "true" -> empty stdout -> handshake fails
	})

	r := &OverlayHealthRecovery{}

	// Failure branch.
	uc5OvlHealthSwapExecCtx(t, func(_ string) *exec.Cmd { return uc5OvlHealthFail() })
	if r.checkConnectivity("peerA") {
		t.Fatal("expected connectivity false")
	}

	// Success branch.
	uc5OvlHealthSwapExecCtx(t, func(_ string) *exec.Cmd { return uc5OvlHealthOK() })
	if !r.checkConnectivity("peerA") {
		t.Fatal("expected connectivity true")
	}
}

// ----------------------------------------------------------------------------
// identifyUnhealthyNamespaces: backoff, reset, disconnected, ns-missing, wg-down
// ----------------------------------------------------------------------------

func TestUc5OvlHealthIdentifyUnhealthy(t *testing.T) {
	// netns list reports ns-wgdown + ns-resetentry as running (NOT ns-nsmissing).
	// Every wg/awg "show" fails => wireguard reported down for running namespaces.
	uc5OvlHealthSwapExec(t, func(joined, _ string, _ []string) *exec.Cmd {
		if strings.Contains(joined, "netns list") {
			return uc5OvlHealthPrintf("ns-wgdown\nns-resetentry\n") // one namespace per line, as `ip netns list` prints
		}
		return uc5OvlHealthFail()
	})

	now := time.Now()
	entries := []*OverlayNamespaceEntry{
		{PeerName: "autooff", Autostart: false},                                                      // skipped (autostart)
		{PeerName: "backoffskip", Autostart: true, RetryCount: 5, LastStart: now},                    // skipped (backoff)
		{PeerName: "resetentry", Autostart: true, RetryCount: 5, LastStart: now.Add(-3 * time.Hour)}, // reset -> wg down
		{PeerName: "disc", Autostart: true, Status: "disconnected"},                                  // ping failed
		{PeerName: "nsmissing", Autostart: true},                                                     // ns missing
		{PeerName: "wgdown", Autostart: true},                                                        // wg down
	}

	r := &OverlayHealthRecovery{}
	list, stats := r.identifyUnhealthyNamespaces(entries)

	if stats.pingFailed != 1 {
		t.Fatalf("pingFailed = %d, want 1", stats.pingFailed)
	}
	if stats.nsMissing != 1 {
		t.Fatalf("nsMissing = %d, want 1", stats.nsMissing)
	}
	if stats.wgDown != 2 {
		t.Fatalf("wgDown = %d, want 2 (resetentry + wgdown)", stats.wgDown)
	}
	if len(list) != 4 {
		t.Fatalf("unhealthy count = %d, want 4", len(list))
	}
	// Backoff reset must have zeroed the counter.
	for _, e := range entries {
		if e.PeerName == "resetentry" && e.RetryCount != 0 {
			t.Fatalf("resetentry RetryCount = %d, want 0", e.RetryCount)
		}
	}
}

// ----------------------------------------------------------------------------
// recoverNamespace: wg-quick up failure branch (fast path)
// ----------------------------------------------------------------------------

func TestUc5OvlHealthRecoverNamespaceUpFails(t *testing.T) {
	uc5OvlHealthSwapExec(t, func(joined, name string, _ []string) *exec.Cmd {
		switch {
		case strings.Contains(joined, "netns list"):
			return uc5OvlHealthPrintf("ns-peerUp\n")
		case name == "cat":
			// Config with no DNS-Endpoint => resolveAndUpdateEndpoint no-ops.
			return uc5OvlHealthPrintf("[Interface]\nAddress = 10.0.0.2/32\n")
		case strings.Contains(joined, "wg-quick up"):
			return uc5OvlHealthFail()
		default:
			return uc5OvlHealthOK()
		}
	})

	r := &OverlayHealthRecovery{startup: &OverlayStartupManager{}}
	entry := &OverlayNamespaceEntry{PeerName: "peerUp", PeerID: 0, Autostart: true}

	err := r.recoverNamespace(entry)
	if err == nil {
		t.Fatal("expected wg-quick up failure error")
	}
	if entry.RetryCount != 1 {
		t.Fatalf("RetryCount = %d, want 1", entry.RetryCount)
	}
}

// ----------------------------------------------------------------------------
// recoverNamespace: up succeeds but connectivity check fails (steps 4-6)
// ----------------------------------------------------------------------------

func TestUc5OvlHealthRecoverNamespaceNoConnectivity(t *testing.T) {
	uc5OvlHealthSwapExec(t, func(joined, name string, _ []string) *exec.Cmd {
		if name == "cat" {
			return uc5OvlHealthPrintf("[Interface]\nAddress = 10.0.0.2/32\n")
		}
		if strings.Contains(joined, "netns list") {
			return uc5OvlHealthPrintf("ns-peerNoConn\n")
		}
		// wg-quick down/up, iptables nat, ns-checker start, etc. all succeed.
		return uc5OvlHealthOK()
	})
	// Connectivity verification always fails.
	uc5OvlHealthSwapExecCtx(t, func(_ string) *exec.Cmd { return uc5OvlHealthFail() })

	r := &OverlayHealthRecovery{startup: &OverlayStartupManager{}}
	entry := &OverlayNamespaceEntry{PeerName: "peerNoConn", PeerID: 0, Autostart: true}

	err := r.recoverNamespace(entry)
	if err == nil {
		t.Fatal("expected no-connectivity error after restart")
	}
	if entry.Status != "disconnected" {
		t.Fatalf("Status = %q, want disconnected", entry.Status)
	}
	if entry.RetryCount != 1 {
		t.Fatalf("RetryCount = %d, want 1", entry.RetryCount)
	}
	if entry.LastStart.IsZero() {
		t.Fatal("LastStart should be recorded for backoff")
	}
}

// ----------------------------------------------------------------------------
// repairVethPairIfNeeded: PeerID==0 early return + full recreate path
// ----------------------------------------------------------------------------

func TestUc5OvlHealthRepairVethPeerIDZero(t *testing.T) {
	// No exec should be needed; a failing mock proves nothing is called past guard.
	uc5OvlHealthSwapExec(t, func(_, _ string, _ []string) *exec.Cmd { return uc5OvlHealthFail() })
	r := &OverlayHealthRecovery{}
	r.repairVethPairIfNeeded(&OverlayNamespaceEntry{PeerName: "noid", PeerID: 0}) // must not panic
}

func TestUc5OvlHealthRepairVethRecreate(t *testing.T) {
	// "ip link show" (veth existence checks) fail => both sides missing =>
	// full recreate path. All creation commands succeed.
	uc5OvlHealthSwapExec(t, func(joined, _ string, _ []string) *exec.Cmd {
		if strings.Contains(joined, "netns list") {
			return exec.Command("printf", "%s", "ns-peerVeth (id: 0)\n")
		}
		if strings.Contains(joined, "link show") {
			return uc5OvlHealthFail()
		}
		return uc5OvlHealthOK()
	})

	r := &OverlayHealthRecovery{}
	entry := &OverlayNamespaceEntry{
		PeerName:   "peerVeth",
		PeerID:     7,
		VethSubnet: "10.156.248.0/28",
	}
	r.repairVethPairIfNeeded(entry) // exercises create/move/mtu/addr/up/route/nat
}

func TestUc5OvlHealthRepairVethAlreadyUp(t *testing.T) {
	// Both veth sides exist => "ensure up" branch, no recreate.
	uc5OvlHealthSwapExec(t, func(_, _ string, _ []string) *exec.Cmd { return uc5OvlHealthOK() })
	r := &OverlayHealthRecovery{}
	entry := &OverlayNamespaceEntry{PeerName: "peerUp2", PeerID: 8} // no VethSubnet -> CalculateVethSubnet
	r.repairVethPairIfNeeded(entry)
}

// ----------------------------------------------------------------------------
// checkAndRecoverNamespaces: full cycle (healthy + unhealthy + force-recovery)
// ----------------------------------------------------------------------------

func TestUc5OvlHealthCheckAndRecoverEmpty(t *testing.T) {
	st := NewOverlayState("agent-uc5-empty")
	r := &OverlayHealthRecovery{state: st, startup: &OverlayStartupManager{}}
	r.checkAndRecoverNamespaces() // no namespaces -> early return
}

func TestUc5OvlHealthCheckAndRecoverCycle(t *testing.T) {
	uc5OvlHealthSwapExec(t, func(joined, name string, _ []string) *exec.Cmd {
		switch {
		case strings.Contains(joined, "netns list"):
			return uc5OvlHealthPrintf("ns-peerActive\nns-peerBad\nns-peerBad2\n")
		case name == "cat":
			return uc5OvlHealthPrintf("[Interface]\nAddress = 10.0.0.2/32\n")
		case strings.Contains(joined, "wg-quick up"):
			return uc5OvlHealthFail() // recovery fails fast
		default:
			return uc5OvlHealthOK()
		}
	})
	// Connectivity true only for peerActive namespace, false otherwise.
	uc5OvlHealthSwapExecCtx(t, func(joined string) *exec.Cmd {
		if strings.Contains(joined, "ns-peerActive") {
			return uc5OvlHealthOK()
		}
		return uc5OvlHealthFail()
	})

	st := NewOverlayState("agent-uc5-cycle")
	st.SetNamespace(&OverlayNamespaceEntry{PeerName: "peerActive", Autostart: true, PeerID: 0})
	st.SetNamespace(&OverlayNamespaceEntry{PeerName: "peerBad", Autostart: true, PeerID: 0})
	st.SetNamespace(&OverlayNamespaceEntry{PeerName: "peerBad2", Autostart: true, PeerID: 0, RetryCount: 2, Status: "disconnected"})
	st.SetNamespace(&OverlayNamespaceEntry{PeerName: "peerOff", Autostart: false})

	r := &OverlayHealthRecovery{state: st, startup: &OverlayStartupManager{}}
	r.checkAndRecoverNamespaces()

	active, _ := st.GetNamespace("peerActive")
	if active.Status != "active" {
		t.Fatalf("peerActive Status = %q, want active", active.Status)
	}
	bad, _ := st.GetNamespace("peerBad")
	if bad.Status != "error" {
		t.Fatalf("peerBad Status = %q, want error (recovery failed)", bad.Status)
	}
}
