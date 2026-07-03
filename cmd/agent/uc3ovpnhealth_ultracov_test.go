package main

import (
	"context"
	"os/exec"
	"testing"
	"time"
)

// ============================================================================
// Coverage for cmd/agent/ovpn_overlay_health_recovery.go
//
// These tests exercise the OpenVPN overlay health-recovery logic by swapping
// the package-level shell-out vars (execCommand / execCommandContext) so the
// code walks real success/failure branches without touching the host. Because
// the swaps mutate process-global state, NONE of these tests use
// t.Parallel(); each restores the original via t.Cleanup.
//
// Every top-level identifier is prefixed "Uc3OvpnHealth" to avoid clashing
// with the many other *_ultracov_test.go files in this package.
// ============================================================================

// Uc3OvpnHealthSwapExec swaps execCommand for the duration of the test.
func Uc3OvpnHealthSwapExec(t *testing.T, fn func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// Uc3OvpnHealthSwapExecCtx swaps execCommandContext for the duration of the test.
func Uc3OvpnHealthSwapExecCtx(t *testing.T, fn func(ctx context.Context, name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = fn
}

// Uc3OvpnHealthTrue returns a *exec.Cmd that exits 0 with no output.
func Uc3OvpnHealthTrue() *exec.Cmd { return exec.Command("true") }

// Uc3OvpnHealthFalse returns a *exec.Cmd that exits 1 with no output.
func Uc3OvpnHealthFalse() *exec.Cmd { return exec.Command("false") }

// Uc3OvpnHealthPrintf returns a *exec.Cmd whose stdout is exactly out (so
// .Output()/.CombinedOutput() yields it verbatim, including newlines).
func Uc3OvpnHealthPrintf(out string) *exec.Cmd {
	return exec.Command("printf", "%s", out)
}

// Uc3OvpnHealthArgsContain reports whether every needle appears in args.
func Uc3OvpnHealthArgsContain(args []string, needles ...string) bool {
	for _, needle := range needles {
		found := false
		for _, a := range args {
			if a == needle {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------------------
// parseFloat
// ---------------------------------------------------------------------------

func TestUc3OvpnHealthParseFloat(t *testing.T) {
	f, err := parseFloat("42.5")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if f != 42.5 {
		t.Fatalf("expected 42.5, got %v", f)
	}

	if _, err := parseFloat("not-a-number"); err == nil {
		t.Fatalf("expected error for non-numeric input")
	}
}

// ---------------------------------------------------------------------------
// constructor + interval accessors
// ---------------------------------------------------------------------------

func TestUc3OvpnHealthNewAndInterval(t *testing.T) {
	state := NewOvpnOverlayState("agent-x")
	startup := &OvpnOverlayStartupManager{state: state}
	r := NewOvpnOverlayHealthRecovery(state, startup, 5*time.Minute)

	if r.state != state || r.startup != startup {
		t.Fatalf("constructor did not wire dependencies")
	}
	if r.getInterval() != 5*time.Minute {
		t.Fatalf("expected 5m interval, got %v", r.getInterval())
	}
	if r.stopCh == nil || r.restartCh == nil {
		t.Fatalf("channels not initialized")
	}
}

func TestUc3OvpnHealthUpdateInterval(t *testing.T) {
	r := NewOvpnOverlayHealthRecovery(NewOvpnOverlayState("a"), &OvpnOverlayStartupManager{}, time.Minute)

	// Changing the interval must both update the value and signal restartCh.
	r.UpdateInterval(2 * time.Minute)
	if r.getInterval() != 2*time.Minute {
		t.Fatalf("interval not updated, got %v", r.getInterval())
	}
	select {
	case <-r.restartCh:
		// expected signal
	default:
		t.Fatalf("expected restart signal after interval change")
	}

	// Setting the same interval must NOT signal a restart.
	r.UpdateInterval(2 * time.Minute)
	select {
	case <-r.restartCh:
		t.Fatalf("unexpected restart signal for unchanged interval")
	default:
	}
}

// ---------------------------------------------------------------------------
// Start / Stop / recoveryLoop lifecycle
// ---------------------------------------------------------------------------

func TestUc3OvpnHealthStartStop(t *testing.T) {
	// Long interval so the ticker never fires during the test.
	r := NewOvpnOverlayHealthRecovery(NewOvpnOverlayState("a"), &OvpnOverlayStartupManager{}, time.Hour)

	r.Start()
	// Second Start must be a no-op (already running).
	r.Start()

	// Give the loop goroutine a moment to begin selecting.
	time.Sleep(20 * time.Millisecond)

	r.Stop()
	// Second Stop must be a no-op (already stopped, avoids double-close panic).
	r.Stop()

	r.mu.Lock()
	running := r.running
	r.mu.Unlock()
	if running {
		t.Fatalf("expected recovery to be stopped")
	}
}

// ---------------------------------------------------------------------------
// syncHealthStatusToGateway - nil-agent early returns
// ---------------------------------------------------------------------------

func TestUc3OvpnHealthSyncNilStartup(t *testing.T) {
	r := NewOvpnOverlayHealthRecovery(NewOvpnOverlayState("a"), nil, time.Minute)
	// startup == nil -> early return, no panic.
	r.syncHealthStatusToGateway()
}

func TestUc3OvpnHealthSyncNilAgent(t *testing.T) {
	state := NewOvpnOverlayState("a")
	// startup != nil but agent == nil -> early return.
	r := NewOvpnOverlayHealthRecovery(state, &OvpnOverlayStartupManager{state: state}, time.Minute)
	r.syncHealthStatusToGateway()
}

// ---------------------------------------------------------------------------
// checkConnectivity - tun-check gate
// ---------------------------------------------------------------------------

func TestUc3OvpnHealthCheckConnectivityTunMissing(t *testing.T) {
	r := NewOvpnOverlayHealthRecovery(NewOvpnOverlayState("a"), &OvpnOverlayStartupManager{}, time.Minute)

	// Every context command fails -> tun0 check fails -> connectivity false.
	Uc3OvpnHealthSwapExecCtx(t, func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return Uc3OvpnHealthFalse()
	})

	if r.checkConnectivity("exit1") {
		t.Fatalf("expected connectivity false when tun0 missing")
	}
}

func TestUc3OvpnHealthCheckConnectivityPingOK(t *testing.T) {
	r := NewOvpnOverlayHealthRecovery(NewOvpnOverlayState("a"), &OvpnOverlayStartupManager{}, time.Minute)

	// tun0 check AND ping both succeed -> connectivity true (no TCP fallback).
	Uc3OvpnHealthSwapExecCtx(t, func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return Uc3OvpnHealthTrue()
	})

	if !r.checkConnectivity("exit1") {
		t.Fatalf("expected connectivity true when tun0 present and ping succeeds")
	}
}

// ---------------------------------------------------------------------------
// collectTrafficStats - error branch (fake veth has no /sys statistics)
// ---------------------------------------------------------------------------

func TestUc3OvpnHealthCollectTrafficStatsError(t *testing.T) {
	r := NewOvpnOverlayHealthRecovery(NewOvpnOverlayState("a"), &OvpnOverlayStartupManager{}, time.Minute)
	entry := &OvpnOverlayExitEntry{ExitName: "exit1", ExitID: 999999}

	// GetOvpnOverlayTrafficStats reads /sys/class/net/<veth>/statistics/* which
	// does not exist for this fake exit -> error branch: counters untouched.
	r.collectTrafficStats(entry)
	if entry.BytesReceived != 0 || entry.BytesSent != 0 {
		t.Fatalf("expected traffic counters unchanged on error, got rx=%d tx=%d",
			entry.BytesReceived, entry.BytesSent)
	}
}

// ---------------------------------------------------------------------------
// updateHealthyExitStatus - not-running branch
// ---------------------------------------------------------------------------

func TestUc3OvpnHealthUpdateHealthyExitStatusNotRunning(t *testing.T) {
	r := NewOvpnOverlayHealthRecovery(NewOvpnOverlayState("a"), &OvpnOverlayStartupManager{}, time.Minute)

	// `ip netns list` yields empty output -> namespace not found ->
	// IsOvpnOverlayNamespaceRunning false -> else branch clears latency.
	Uc3OvpnHealthSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc3OvpnHealthPrintf("")
	})

	entry := &OvpnOverlayExitEntry{ExitName: "exit1", ExitID: 1, LatencyMs: 123}
	r.updateHealthyExitStatus([]*OvpnOverlayExitEntry{entry})
	if entry.LatencyMs != 0 {
		t.Fatalf("expected latency cleared for not-running exit, got %d", entry.LatencyMs)
	}
}

// ---------------------------------------------------------------------------
// identifyUnhealthyExits - backoff / grace / reset / switch branches
// ---------------------------------------------------------------------------

func TestUc3OvpnHealthIdentifyUnhealthyBranches(t *testing.T) {
	r := NewOvpnOverlayHealthRecovery(NewOvpnOverlayState("a"), &OvpnOverlayStartupManager{}, time.Minute)

	// Empty namespace list -> IsOvpnOverlayNamespaceRunning false for entries
	// that reach the switch -> "namespace not running".
	Uc3OvpnHealthSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc3OvpnHealthPrintf("")
	})

	now := time.Now()
	entries := []*OvpnOverlayExitEntry{
		// Not autostart -> skipped entirely.
		{ExitName: "noauto", Autostart: false},
		// RetryCount>=3, recent LastStart -> exponential backoff skip.
		{ExitName: "backoff", Autostart: true, RetryCount: 5, LastStart: now},
		// RetryCount>=3, old LastStart -> counter reset, then flows to switch.
		{ExitName: "reset", Autostart: true, RetryCount: 5, LastStart: now.Add(-3 * time.Hour)},
		// Recent start (<45s) -> grace-period skip.
		{ExitName: "grace", Autostart: true, LastStart: now},
		// Fresh entry (zero LastStart) -> reaches switch -> unhealthy.
		{ExitName: "fresh", Autostart: true},
	}

	unhealthy := r.identifyUnhealthyExits(entries)

	// "reset" and "fresh" both reach the switch and get flagged unhealthy.
	if len(unhealthy) != 2 {
		t.Fatalf("expected 2 unhealthy exits, got %d", len(unhealthy))
	}
	// The backoff-reset must have zeroed the retry counter.
	for _, e := range entries {
		if e.ExitName == "reset" && e.RetryCount != 0 {
			t.Fatalf("expected reset exit RetryCount==0, got %d", e.RetryCount)
		}
	}
	for _, u := range unhealthy {
		if u.reason != "namespace not running" {
			t.Fatalf("expected 'namespace not running', got %q", u.reason)
		}
	}
}

func TestUc3OvpnHealthIdentifyOpenVPNNotRunning(t *testing.T) {
	r := NewOvpnOverlayHealthRecovery(NewOvpnOverlayState("a"), &OvpnOverlayStartupManager{}, time.Minute)

	// `ip netns list` reports the namespace as present, so
	// IsOvpnOverlayNamespaceRunning returns true; IsOpenVPNRunningInNamespace
	// reads a (non-existent) PID file and returns false -> "openvpn not running".
	Uc3OvpnHealthSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if Uc3OvpnHealthArgsContain(args, "netns", "list") {
			return Uc3OvpnHealthPrintf("ns-openvpntest\n")
		}
		return Uc3OvpnHealthTrue()
	})

	entries := []*OvpnOverlayExitEntry{
		{ExitName: "openvpntest", Autostart: true},
	}
	unhealthy := r.identifyUnhealthyExits(entries)
	if len(unhealthy) != 1 {
		t.Fatalf("expected 1 unhealthy exit, got %d", len(unhealthy))
	}
	if unhealthy[0].reason != "openvpn not running" {
		t.Fatalf("expected 'openvpn not running', got %q", unhealthy[0].reason)
	}
}

// ---------------------------------------------------------------------------
// recoverUnhealthyExits - empty list fast path
// ---------------------------------------------------------------------------

func TestUc3OvpnHealthRecoverUnhealthyEmpty(t *testing.T) {
	r := NewOvpnOverlayHealthRecovery(NewOvpnOverlayState("a"), &OvpnOverlayStartupManager{}, time.Minute)
	if got := r.recoverUnhealthyExits(nil); got != 0 {
		t.Fatalf("expected 0 recovered for empty list, got %d", got)
	}
}

// ---------------------------------------------------------------------------
// checkAndRecoverExits - orchestration without triggering recoverExit
// ---------------------------------------------------------------------------

func TestUc3OvpnHealthCheckAndRecoverNoExits(t *testing.T) {
	r := NewOvpnOverlayHealthRecovery(NewOvpnOverlayState("a"), &OvpnOverlayStartupManager{}, time.Minute)
	// Empty state -> "no exits to check" early return.
	r.checkAndRecoverExits()
}

func TestUc3OvpnHealthCheckAndRecoverAllHealthy(t *testing.T) {
	state := NewOvpnOverlayState("a")
	// All exits are non-autostart, so identifyUnhealthyExits returns none and
	// checkAndRecoverExits takes the "all healthy" branch (sync + return),
	// never reaching the slow recoverExit path.
	state.SetExit(&OvpnOverlayExitEntry{ExitName: "e1", ExitID: 1, Autostart: false, Status: "active"})
	state.SetExit(&OvpnOverlayExitEntry{ExitName: "e2", ExitID: 2, Autostart: false, Status: "inactive"})

	// startup nil -> syncHealthStatusToGateway returns early.
	r := NewOvpnOverlayHealthRecovery(state, nil, time.Minute)

	// Empty namespace listing keeps updateHealthyExitStatus in its not-running
	// branch; no privileged mutation occurs.
	Uc3OvpnHealthSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc3OvpnHealthPrintf("")
	})

	r.checkAndRecoverExits()
}

// ---------------------------------------------------------------------------
// cleanupStaleTunInterfaces - parser + delete loop
// ---------------------------------------------------------------------------

func TestUc3OvpnHealthCleanupStaleTunInterfaces(t *testing.T) {
	linkOutput := "1: lo: <LOOPBACK,UP,LOWER_UP> mtu 65536 qdisc noqueue\n" +
		"75: tun0: <NO-CARRIER,POINTOPOINT,NOARP,UP> mtu 1500 qdisc fq_codel\n" +
		"76: tun1: <POINTOPOINT,MULTICAST,NOARP,UP> mtu 1500 qdisc fq_codel\n" +
		"20: v1-ovpn-5: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500\n"

	Uc3OvpnHealthSwapExec(t, func(name string, args ...string) *exec.Cmd {
		// First call lists interfaces (`ip -o link show`).
		if Uc3OvpnHealthArgsContain(args, "-o", "link", "show") {
			return Uc3OvpnHealthPrintf(linkOutput)
		}
		// Delete/flush/iptables commands all succeed.
		return Uc3OvpnHealthTrue()
	})

	// Should not panic; deletes tun0 + tun1 and runs the route/NAT cleanup.
	cleanupStaleTunInterfaces("exit1", "ns-exit1")
}

func TestUc3OvpnHealthCleanupStaleTunInterfacesListError(t *testing.T) {
	// Interface listing fails -> early return after warning.
	Uc3OvpnHealthSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc3OvpnHealthFalse()
	})
	cleanupStaleTunInterfaces("exit1", "ns-exit1")
}

// ---------------------------------------------------------------------------
// stopOpenVPN - pgrep + kill loops
// ---------------------------------------------------------------------------

func TestUc3OvpnHealthStopOpenVPN(t *testing.T) {
	r := NewOvpnOverlayHealthRecovery(NewOvpnOverlayState("a"), &OvpnOverlayStartupManager{}, time.Minute)

	Uc3OvpnHealthSwapExec(t, func(name string, args ...string) *exec.Cmd {
		// pgrep returns two PIDs so both the graceful and force kill loops run.
		if name == "pgrep" {
			return Uc3OvpnHealthPrintf("111\n222\n")
		}
		// kill / pkill etc. all succeed.
		return Uc3OvpnHealthTrue()
	})

	// PID file path does not exist (os.ReadFile fails), so only the pgrep-based
	// strategies run. Must complete without panic.
	r.stopOpenVPN("exit1", GetOvpnPidPath("exit1"))
}
