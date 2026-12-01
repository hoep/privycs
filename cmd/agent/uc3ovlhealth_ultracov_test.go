package main

import (
	"os/exec"
	"strings"
	"testing"
	"time"
)

// ============================================================================
// Coverage for cmd/agent/overlay_health_recovery.go
//
// OverlayHealthRecovery drives the self-healing of per-peer overlay VPN exit
// namespaces. Almost every side-effecting step shells out through the swappable
// package-level `execCommand` var, so these tests swap that var to steer the
// namespace/WireGuard/veth probes down deterministic branches without any real
// kernel, netns, NSChecker subprocess, or WebSocket.
//
// Deliberately covered (no live state required):
//   - constructor / getInterval / UpdateInterval (change + no-change)
//   - Start / Stop / recoveryLoop stop path
//   - syncHealthStatusToGateway nil-guards
//   - identifyUnhealthyNamespaces: autostart-skip, disconnected(ping_failed),
//     ns_missing, wg_down, backoff-skip, backoff-cap, backoff-reset, proceed
//   - checkAndRecoverNamespaces: empty state + all-healthy sync path
//   - recoverUnhealthyNamespaces empty list
//   - repairVethPairIfNeeded: PeerID==0, both-up, recreate(+delete remnant),
//     create-fail, move-fail
//
// Deliberately SKIPPED: recoverNamespace / checkConnectivity /
// updateHealthyNamespaceStatus ping path -- they hit the NSChecker singleton and
// fixed multi-second sleeps, which need real netns state to be meaningful.
//
// All identifiers are prefixed Uc3OvlHealth. NO test uses t.Parallel() because
// they mutate the process-global execCommand var; every swap is restored via
// t.Cleanup.
// ============================================================================

// uc3OvlHealthOK returns a Cmd that exits 0 with no output.
func uc3OvlHealthOK() *exec.Cmd { return exec.Command("true") }

// uc3OvlHealthFail returns a Cmd that exits non-zero.
func uc3OvlHealthFail() *exec.Cmd { return exec.Command("false") }

// uc3OvlHealthOut returns a Cmd whose stdout is exactly s (exit 0).
func uc3OvlHealthOut(s string) *exec.Cmd { return exec.Command("printf", "%s", s) }

// uc3OvlHealthSwapExec installs a fake execCommand that routes on the joined
// command string, restoring the original on cleanup.
func uc3OvlHealthSwapExec(t *testing.T, decide func(joined string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		joined := strings.TrimSpace(name + " " + strings.Join(args, " "))
		return decide(joined)
	}
}

// ---------------------------------------------------------------------------
// Constructor + interval accessors
// ---------------------------------------------------------------------------

func TestUc3OvlHealthNewAndGetInterval(t *testing.T) {
	st := NewOverlayState("uc3-agent")
	r := NewOverlayHealthRecovery(st, nil, 90*time.Second)
	if r == nil {
		t.Fatal("constructor returned nil")
	}
	if got := r.getInterval(); got != 90*time.Second {
		t.Fatalf("getInterval = %v, want 90s", got)
	}
	if r.stopCh == nil || r.restartCh == nil {
		t.Fatal("channels not initialized")
	}
	if cap(r.restartCh) != 1 {
		t.Fatalf("restartCh cap = %d, want 1", cap(r.restartCh))
	}
}

func TestUc3OvlHealthUpdateIntervalChange(t *testing.T) {
	r := NewOverlayHealthRecovery(NewOverlayState("a"), nil, time.Minute)
	r.UpdateInterval(5 * time.Minute)
	if got := r.getInterval(); got != 5*time.Minute {
		t.Fatalf("interval after change = %v, want 5m", got)
	}
	// A change must have signalled the (buffered) restart channel.
	select {
	case <-r.restartCh:
	default:
		t.Fatal("expected restart signal after interval change")
	}
}

func TestUc3OvlHealthUpdateIntervalNoChange(t *testing.T) {
	r := NewOverlayHealthRecovery(NewOverlayState("a"), nil, time.Minute)
	r.UpdateInterval(time.Minute) // same value -> no signal
	if got := r.getInterval(); got != time.Minute {
		t.Fatalf("interval = %v, want 1m", got)
	}
	select {
	case <-r.restartCh:
		t.Fatal("did not expect restart signal when interval unchanged")
	default:
	}
}

// ---------------------------------------------------------------------------
// Start / Stop lifecycle (recoveryLoop stop path)
// ---------------------------------------------------------------------------

func TestUc3OvlHealthStartStop(t *testing.T) {
	r := NewOverlayHealthRecovery(NewOverlayState("a"), nil, time.Hour) // long tick: never fires
	r.Start()
	// Double Start must be a no-op (already running).
	r.Start()

	r.mu.Lock()
	running := r.running
	r.mu.Unlock()
	if !running {
		t.Fatal("expected running=true after Start")
	}

	r.Stop()
	// Double Stop must be a no-op (guarded) and must not panic by closing twice.
	r.Stop()

	r.mu.Lock()
	running = r.running
	r.mu.Unlock()
	if running {
		t.Fatal("expected running=false after Stop")
	}
	// Give the loop goroutine a moment to observe the closed stopCh and return.
	time.Sleep(20 * time.Millisecond)
}

// ---------------------------------------------------------------------------
// syncHealthStatusToGateway nil-guards
// ---------------------------------------------------------------------------

func TestUc3OvlHealthSyncNilStartup(t *testing.T) {
	r := NewOverlayHealthRecovery(NewOverlayState("a"), nil, time.Minute)
	// startup == nil -> early Debug return, no panic.
	r.syncHealthStatusToGateway()
}

func TestUc3OvlHealthSyncNilAgent(t *testing.T) {
	st := NewOverlayState("a")
	startup := &OverlayStartupManager{state: st} // agent stays nil
	r := NewOverlayHealthRecovery(st, startup, time.Minute)
	// startup.agent == nil -> early Debug return, no panic.
	r.syncHealthStatusToGateway()
}

// ---------------------------------------------------------------------------
// identifyUnhealthyNamespaces: every classification + backoff branch
// ---------------------------------------------------------------------------

func TestUc3OvlHealthIdentifyUnhealthy(t *testing.T) {
	// Namespace list: only "ns-uc3present" exists; WireGuard reported DOWN for all.
	uc3OvlHealthSwapExec(t, func(joined string) *exec.Cmd {
		switch {
		case strings.Contains(joined, "netns list"):
			return uc3OvlHealthOut("ns-uc3present\n")
		case strings.Contains(joined, "wg show"): // matches both "wg show" and "awg show"
			return uc3OvlHealthFail()
		default:
			return uc3OvlHealthOK()
		}
	})

	now := time.Now()
	namespaces := []*OverlayNamespaceEntry{
		{PeerName: "uc3auto0", Autostart: false},                                                        // skipped (autostart=false)
		{PeerName: "uc3disc", Autostart: true, Status: "disconnected"},                                  // ping_failed
		{PeerName: "uc3missing", Autostart: true, Status: ""},                                           // ns_missing
		{PeerName: "uc3present", Autostart: true, Status: ""},                                           // wg_down
		{PeerName: "uc3backoff", Autostart: true, RetryCount: 6, LastStart: now.Add(-time.Minute)},      // backoff skip
		{PeerName: "uc3cap", Autostart: true, RetryCount: 15, LastStart: now.Add(-time.Minute)},         // backoff cap skip
		{PeerName: "uc3reset", Autostart: true, RetryCount: 5, LastStart: now.Add(-3 * time.Hour)},      // reset -> ns_missing
		{PeerName: "uc3proceed", Autostart: true, RetryCount: 3, LastStart: now.Add(-20 * time.Minute)}, // proceed -> ns_missing
	}

	r := NewOverlayHealthRecovery(NewOverlayState("a"), nil, time.Minute)
	list, stats := r.identifyUnhealthyNamespaces(namespaces)

	if stats.pingFailed != 1 {
		t.Errorf("pingFailed = %d, want 1", stats.pingFailed)
	}
	if stats.wgDown != 1 {
		t.Errorf("wgDown = %d, want 1", stats.wgDown)
	}
	// uc3missing + uc3reset + uc3proceed = 3
	if stats.nsMissing != 3 {
		t.Errorf("nsMissing = %d, want 3", stats.nsMissing)
	}
	if len(list) != 5 {
		t.Errorf("unhealthy list len = %d, want 5", len(list))
	}
	// The reset branch must have zeroed the retry counter.
	for _, e := range namespaces {
		if e.PeerName == "uc3reset" && e.RetryCount != 0 {
			t.Errorf("uc3reset RetryCount = %d, want 0 (reset after backoff duration)", e.RetryCount)
		}
	}
}

// ---------------------------------------------------------------------------
// checkAndRecoverNamespaces: safe paths (no NSChecker, no recovery)
// ---------------------------------------------------------------------------

func TestUc3OvlHealthCheckAndRecoverEmpty(t *testing.T) {
	r := NewOverlayHealthRecovery(NewOverlayState("a"), nil, time.Minute)
	// No namespaces -> early return before any probing.
	r.checkAndRecoverNamespaces()
}

func TestUc3OvlHealthCheckAndRecoverAllHealthy(t *testing.T) {
	// All entries have Autostart=false: updateHealthyNamespaceStatus skips them
	// (no ping / no NSChecker), identify returns empty, and the "all healthy"
	// branch calls syncHealthStatusToGateway (nil startup -> Debug return).
	st := NewOverlayState("a")
	st.Namespaces["p1"] = &OverlayNamespaceEntry{PeerName: "p1", Autostart: false}
	st.Namespaces["p2"] = &OverlayNamespaceEntry{PeerName: "p2", Autostart: false}

	// Even though nothing should be executed, install a benign fake so an
	// unexpected shell-out cannot touch the host.
	uc3OvlHealthSwapExec(t, func(joined string) *exec.Cmd { return uc3OvlHealthOK() })

	r := NewOverlayHealthRecovery(st, nil, time.Minute)
	// Prevent the 30-min force-recovery loop body from running against fields.
	r.lastForceRecovery = time.Now()
	r.checkAndRecoverNamespaces()
}

// ---------------------------------------------------------------------------
// recoverUnhealthyNamespaces empty list
// ---------------------------------------------------------------------------

func TestUc3OvlHealthRecoverEmptyList(t *testing.T) {
	r := NewOverlayHealthRecovery(NewOverlayState("a"), nil, time.Minute)
	if got := r.recoverUnhealthyNamespaces(nil); got != 0 {
		t.Fatalf("recoverUnhealthyNamespaces(nil) = %d, want 0", got)
	}
}

// ---------------------------------------------------------------------------
// repairVethPairIfNeeded: every branch reachable via execCommand
// ---------------------------------------------------------------------------

func TestUc3OvlHealthRepairVethNoPeerID(t *testing.T) {
	// PeerID == 0 -> immediate return, execCommand must never be invoked.
	uc3OvlHealthSwapExec(t, func(joined string) *exec.Cmd {
		t.Fatalf("execCommand should not be called for PeerID==0, got: %s", joined)
		return uc3OvlHealthOK()
	})
	r := NewOverlayHealthRecovery(NewOverlayState("a"), nil, time.Minute)
	r.repairVethPairIfNeeded(&OverlayNamespaceEntry{PeerName: "z", PeerID: 0})
}

func TestUc3OvlHealthRepairVethBothUp(t *testing.T) {
	// Both host and namespace veth links exist -> just bring them up and return.
	uc3OvlHealthSwapExec(t, func(joined string) *exec.Cmd { return uc3OvlHealthOK() })
	r := NewOverlayHealthRecovery(NewOverlayState("a"), nil, time.Minute)
	r.repairVethPairIfNeeded(&OverlayNamespaceEntry{
		PeerName: "uc3vp", PeerID: 5, VethSubnet: "10.156.248.0/28",
	})
}

func TestUc3OvlHealthRepairVethRecreateWithRemnant(t *testing.T) {
	// Host veth exists but namespace veth is missing -> delete remnant + full
	// recreate. VethSubnet empty forces the CalculateVethSubnet fallback path.
	uc3OvlHealthSwapExec(t, func(joined string) *exec.Cmd {
		switch {
		case strings.Contains(joined, "netns list"):
			return exec.Command("printf", "%s", "ns-uc3vp (id: 0)\n")
		case strings.Contains(joined, "link show v0-"):
			return uc3OvlHealthOK() // host side present
		case strings.Contains(joined, "link show v1-"):
			return uc3OvlHealthFail() // ns side missing
		default:
			return uc3OvlHealthOK() // delete/create/move/mtu/addr/route/nat all succeed
		}
	})
	r := NewOverlayHealthRecovery(NewOverlayState("a"), nil, time.Minute)
	r.repairVethPairIfNeeded(&OverlayNamespaceEntry{PeerName: "uc3vp", PeerID: 7, VethSubnet: "10.156.248.0/28"})
}

func TestUc3OvlHealthRepairVethCreateFails(t *testing.T) {
	// Both sides missing, and `ip link add` fails -> warning + early return.
	uc3OvlHealthSwapExec(t, func(joined string) *exec.Cmd {
		switch {
		case strings.Contains(joined, "netns list"):
			return exec.Command("printf", "%s", "ns-uc3vp (id: 0)\n")
		case strings.Contains(joined, "link show v"):
			return uc3OvlHealthFail() // neither side exists
		case strings.Contains(joined, "link add"):
			return uc3OvlHealthFail() // creation fails
		default:
			return uc3OvlHealthOK()
		}
	})
	r := NewOverlayHealthRecovery(NewOverlayState("a"), nil, time.Minute)
	r.repairVethPairIfNeeded(&OverlayNamespaceEntry{
		PeerName: "uc3vp", PeerID: 9, VethSubnet: "10.156.248.0/28",
	})
}

func TestUc3OvlHealthRepairVethMoveFails(t *testing.T) {
	// Both sides missing, create succeeds, but moving the ns veth into the
	// namespace fails -> warning + early return.
	uc3OvlHealthSwapExec(t, func(joined string) *exec.Cmd {
		switch {
		case strings.Contains(joined, "netns list"):
			return exec.Command("printf", "%s", "ns-uc3vp (id: 0)\n")
		case strings.Contains(joined, "link show v"):
			return uc3OvlHealthFail() // neither side exists
		case strings.Contains(joined, "link set v1-") && strings.Contains(joined, "netns ns-"):
			return uc3OvlHealthFail() // move into namespace fails
		default:
			return uc3OvlHealthOK() // create succeeds
		}
	})
	r := NewOverlayHealthRecovery(NewOverlayState("a"), nil, time.Minute)
	r.repairVethPairIfNeeded(&OverlayNamespaceEntry{
		PeerName: "uc3vp", PeerID: 11, VethSubnet: "10.156.248.0/28",
	})
}
