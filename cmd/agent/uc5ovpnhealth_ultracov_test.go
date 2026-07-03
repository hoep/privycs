package main

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// ============================================================================
// Coverage tests for cmd/agent/ovpn_overlay_health_recovery.go
//
// These tests exercise the OpenVPN overlay health-recovery logic by swapping
// the package-level shell-out primitives (execCommand / execCommandContext).
// All swaps are process-global, so these tests MUST NOT run in parallel and
// MUST restore the originals via t.Cleanup (verified under -race).
// ============================================================================

// uc5OvpnHealthOK returns a *exec.Cmd that exits 0 with no output.
func uc5OvpnHealthOK() *exec.Cmd { return exec.Command("true") }

// uc5OvpnHealthFail returns a *exec.Cmd that exits non-zero (error branch).
func uc5OvpnHealthFail() *exec.Cmd { return exec.Command("false") }

// uc5OvpnHealthEcho returns a *exec.Cmd whose Output()/CombinedOutput() yields
// the given stdout byte-exact and exits 0.
func uc5OvpnHealthEcho(stdout string) *exec.Cmd {
	return exec.Command("printf", "%s", stdout)
}

// uc5OvpnHealthHas reports whether args contains the exact token s.
func uc5OvpnHealthHas(args []string, s string) bool {
	for _, a := range args {
		if a == s {
			return true
		}
	}
	return false
}

// uc5OvpnHealthSwapExec swaps the package-level execCommand var for the test.
func uc5OvpnHealthSwapExec(t *testing.T, fn func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// uc5OvpnHealthSwapExecCtx swaps the package-level execCommandContext var.
func uc5OvpnHealthSwapExecCtx(t *testing.T, fn func(ctx context.Context, name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = fn
}

// TestUc5OvpnHealthParseFloat exercises the parseFloat helper's success and
// error branches.
func TestUc5OvpnHealthParseFloat(t *testing.T) {
	f, err := parseFloat("3.5")
	if err != nil {
		t.Fatalf("parseFloat(3.5) unexpected error: %v", err)
	}
	if f < 3.49 || f > 3.51 {
		t.Fatalf("parseFloat(3.5) = %v, want ~3.5", f)
	}

	if _, err := parseFloat("not-a-number"); err == nil {
		t.Fatalf("parseFloat(not-a-number) expected error, got nil")
	}
}

// TestUc5OvpnHealthNewAndInterval verifies construction plus the interval
// getter/setter and the restart-signal semantics.
func TestUc5OvpnHealthNewAndInterval(t *testing.T) {
	state := NewOvpnOverlayState("agent-uc5")
	r := NewOvpnOverlayHealthRecovery(state, nil, 5*time.Minute)

	if r.getInterval() != 5*time.Minute {
		t.Fatalf("getInterval = %v, want 5m", r.getInterval())
	}
	if r.stopCh == nil || r.restartCh == nil {
		t.Fatalf("channels must be initialized")
	}

	// Changing the interval signals a ticker restart.
	r.UpdateInterval(10 * time.Minute)
	if r.getInterval() != 10*time.Minute {
		t.Fatalf("getInterval after update = %v, want 10m", r.getInterval())
	}
	select {
	case <-r.restartCh:
		// expected: a restart signal was queued
	default:
		t.Fatalf("expected restart signal after interval change")
	}

	// Updating to the SAME value must NOT queue a signal.
	r.UpdateInterval(10 * time.Minute)
	select {
	case <-r.restartCh:
		t.Fatalf("no restart signal expected for unchanged interval")
	default:
	}
}

// TestUc5OvpnHealthStartStop drives Start/Stop lifecycle and the recoveryLoop's
// restart branch using a large interval so the ticker never fires (no exec).
func TestUc5OvpnHealthStartStop(t *testing.T) {
	state := NewOvpnOverlayState("agent-uc5")
	r := NewOvpnOverlayHealthRecovery(state, nil, time.Hour)

	r.Start()
	// Second Start is a no-op (already running).
	r.Start()

	// Push a restart signal so the loop exercises its restartCh case.
	r.UpdateInterval(2 * time.Hour)
	time.Sleep(60 * time.Millisecond)

	r.Stop()
	// Second Stop is a no-op (already stopped).
	r.Stop()

	// Give the goroutine a moment to observe the closed stopCh and return.
	time.Sleep(30 * time.Millisecond)

	r.mu.Lock()
	running := r.running
	r.mu.Unlock()
	if running {
		t.Fatalf("expected running=false after Stop")
	}
}

// TestUc5OvpnHealthCheckAndRecoverEmpty covers the early-return path when the
// state contains no exits (no shell-outs are performed).
func TestUc5OvpnHealthCheckAndRecoverEmpty(t *testing.T) {
	state := NewOvpnOverlayState("agent-uc5")
	r := NewOvpnOverlayHealthRecovery(state, nil, time.Hour)
	// Should return immediately without touching exec primitives.
	r.checkAndRecoverExits()
}

// TestUc5OvpnHealthCheckAndRecoverAllHealthy drives checkAndRecoverExits with
// exits that are all in the startup grace period, so no recovery (and no sleep)
// is triggered. This covers updateHealthyExitStatus, the force-recovery reset
// block, and the "all healthy" sync branch.
func TestUc5OvpnHealthCheckAndRecoverAllHealthy(t *testing.T) {
	// Namespaces reported absent => updateHealthyExitStatus takes the not-running
	// branch and identifyUnhealthyExits skips everything via the grace check.
	uc5OvpnHealthSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5OvpnHealthEcho("")
	})

	state := NewOvpnOverlayState("agent-uc5")
	// Grace-period entry with a stale retry counter to exercise force-recovery reset.
	state.SetExit(&OvpnOverlayExitEntry{
		ExitName:   "uc5health1",
		Autostart:  true,
		RetryCount: 2,
		Status:     "disconnected",
		LastStart:  time.Now(),
	})
	state.SetExit(&OvpnOverlayExitEntry{
		ExitName:  "uc5health2",
		Autostart: true,
		LastStart: time.Now(),
	})

	// startup nil => syncHealthStatusToGateway is a no-op.
	r := NewOvpnOverlayHealthRecovery(state, nil, time.Hour)
	r.checkAndRecoverExits()

	// Force-recovery must have reset the stale counter.
	if e, ok := state.GetExit("uc5health1"); !ok || e.RetryCount != 0 {
		t.Fatalf("expected force-recovery to reset RetryCount to 0, got %+v", e)
	}
}

// TestUc5OvpnHealthCheckConnectivity covers both clean branches of
// checkConnectivity: tun0 missing (false) and ping success (true).
func TestUc5OvpnHealthCheckConnectivity(t *testing.T) {
	r := &OvpnOverlayHealthRecovery{}

	// tun0 check fails => immediate false, never reaching the ns-checker.
	uc5OvpnHealthSwapExecCtx(t, func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return uc5OvpnHealthFail()
	})
	if r.checkConnectivity("uc5conn") {
		t.Fatalf("expected false when tun0 check fails")
	}

	// tun0 present + ping success => true (TCP fallback not reached).
	uc5OvpnHealthSwapExecCtx(t, func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return uc5OvpnHealthOK()
	})
	if !r.checkConnectivity("uc5conn") {
		t.Fatalf("expected true when tun0 + ping succeed")
	}
}

// TestUc5OvpnHealthIdentifyUnhealthyExits drives identifyUnhealthyExits through
// its skip (autostart/grace/backoff), backoff-reset, and unhealthy branches.
func TestUc5OvpnHealthIdentifyUnhealthyExits(t *testing.T) {
	now := time.Now()

	// Namespace presence is controlled via the "ip netns list" output: only the
	// namespace for "uc5idpresent" is listed, so its openvpn-down state yields an
	// "openvpn not running" finding; the missing-namespace exit yields a
	// "namespace not running" finding.
	uc5OvpnHealthSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "ip" && uc5OvpnHealthHas(args, "netns") && uc5OvpnHealthHas(args, "list") {
			return uc5OvpnHealthEcho("ns-uc5idpresent\n")
		}
		return uc5OvpnHealthOK()
	})

	exits := []*OvpnOverlayExitEntry{
		// Not autostart => skipped.
		{ExitName: "uc5idnoauto", Autostart: false},
		// Grace period (recent start) => skipped.
		{ExitName: "uc5idgrace", Autostart: true, LastStart: now},
		// Backoff active (RetryCount>=3, recent attempt) => skipped.
		{ExitName: "uc5idbackoff", Autostart: true, RetryCount: 3, LastStart: now.Add(-1 * time.Minute)},
		// Beyond grace, namespace missing => unhealthy "namespace not running".
		{ExitName: "uc5idmissing", Autostart: true, RetryCount: 0, LastStart: now.Add(-5 * time.Minute)},
		// RetryCount>=3 but last attempt older than reset duration => counter reset,
		// then evaluated: namespace present + openvpn down => "openvpn not running".
		{ExitName: "uc5idpresent", Autostart: true, RetryCount: 6, LastStart: now.Add(-3 * time.Hour)},
	}

	unhealthy := (&OvpnOverlayHealthRecovery{}).identifyUnhealthyExits(exits)
	if len(unhealthy) != 2 {
		t.Fatalf("expected 2 unhealthy exits, got %d", len(unhealthy))
	}

	reasons := map[string]string{}
	for _, u := range unhealthy {
		reasons[u.entry.ExitName] = u.reason
	}
	if reasons["uc5idmissing"] != "namespace not running" {
		t.Fatalf("uc5idmissing reason = %q", reasons["uc5idmissing"])
	}
	if reasons["uc5idpresent"] != "openvpn not running" {
		t.Fatalf("uc5idpresent reason = %q", reasons["uc5idpresent"])
	}

	// The backoff-reset entry must have had its retry counter cleared.
	for _, e := range exits {
		if e.ExitName == "uc5idpresent" && e.RetryCount != 0 {
			t.Fatalf("expected RetryCount reset to 0, got %d", e.RetryCount)
		}
	}
}

// TestUc5OvpnHealthCollectTrafficStatsError covers the error branch of
// collectTrafficStats when the sysfs veth counters do not exist.
func TestUc5OvpnHealthCollectTrafficStatsError(t *testing.T) {
	r := &OvpnOverlayHealthRecovery{}
	entry := &OvpnOverlayExitEntry{ExitName: "uc5traffic", ExitID: 999999}
	r.collectTrafficStats(entry)
	if !entry.LastTrafficAt.IsZero() {
		t.Fatalf("expected LastTrafficAt untouched on stats error")
	}
	if entry.BytesReceived != 0 || entry.BytesSent != 0 {
		t.Fatalf("expected byte counters untouched on stats error")
	}
}

// TestUc5OvpnHealthSyncStatusNilAgent covers both no-op branches of
// syncHealthStatusToGateway (startup nil, and startup with nil agent).
func TestUc5OvpnHealthSyncStatusNilAgent(t *testing.T) {
	state := NewOvpnOverlayState("agent-uc5")

	// startup == nil
	(&OvpnOverlayHealthRecovery{state: state, startup: nil}).syncHealthStatusToGateway()

	// startup != nil but agent == nil
	(&OvpnOverlayHealthRecovery{
		state:   state,
		startup: &OvpnOverlayStartupManager{agent: nil},
	}).syncHealthStatusToGateway()
}

// TestUc5OvpnHealthStopOpenVPN drives stopOpenVPN's pgrep/kill loops using a
// fake pgrep that returns PIDs to kill.
func TestUc5OvpnHealthStopOpenVPN(t *testing.T) {
	uc5OvpnHealthSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "pgrep" {
			return uc5OvpnHealthEcho("111\n222\n")
		}
		return uc5OvpnHealthOK()
	})

	r := &OvpnOverlayHealthRecovery{}
	// PID path does not exist => strategy 1 skipped; strategy 2 (pgrep) drives kills.
	r.stopOpenVPN("uc5stop", GetOvpnPidPath("uc5stop"))
}

// TestUc5OvpnHealthCleanupStaleTun covers both the list-error branch and the
// success branch (parsing tun interfaces and deleting them) of
// cleanupStaleTunInterfaces.
func TestUc5OvpnHealthCleanupStaleTun(t *testing.T) {
	namespace := GetOvpnNamespaceName("uc5clean")

	// Error branch: the interface-list command fails.
	uc5OvpnHealthSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc5OvpnHealthHas(args, "-o") {
			return uc5OvpnHealthFail()
		}
		return uc5OvpnHealthOK()
	})
	cleanupStaleTunInterfaces("uc5clean", namespace)

	// Success branch: list returns two tun devices which then get deleted.
	uc5OvpnHealthSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc5OvpnHealthHas(args, "-o") {
			return uc5OvpnHealthEcho("1: lo: <LOOPBACK,UP>\n75: tun0: <POINTOPOINT,UP>\n76: tun1: <POINTOPOINT,UP>\n")
		}
		return uc5OvpnHealthOK()
	})
	cleanupStaleTunInterfaces("uc5clean", namespace)
}

// TestUc5OvpnHealthRecoverExitStartFailure drives recoverExit through the full
// infrastructure-repair path (namespace recreate, veth recreate, NAT/DNS rule
// additions) and fails at the OpenVPN start step, verifying the retry counter
// increments. Fails early (before the connection wait) to keep the test fast.
func TestUc5OvpnHealthRecoverExitStartFailure(t *testing.T) {
	uc5OvpnHealthSwapExec(t, func(name string, args ...string) *exec.Cmd {
		joined := strings.Join(args, " ")
		switch {
		// Namespace absent => triggers recreate branch.
		case name == "ip" && uc5OvpnHealthHas(args, "netns") && uc5OvpnHealthHas(args, "list"):
			return uc5OvpnHealthEcho("")
		// Cleanup interface list => no tun devices.
		case name == "ip" && uc5OvpnHealthHas(args, "-o"):
			return uc5OvpnHealthEcho("")
		// Host veth link-show fails => triggers veth-pair recreate branch.
		case name == "ip" && len(args) >= 3 && args[0] == "link" && args[1] == "show" && strings.HasPrefix(args[2], "v0-ovpn"):
			return uc5OvpnHealthFail()
		// iptables/ip6tables existence checks fail => rule-add branches run.
		case (name == "iptables" || name == "ip6tables") && uc5OvpnHealthHas(args, "-C"):
			return uc5OvpnHealthFail()
		// OpenVPN start fails => recoverExit returns an error.
		case strings.Contains(joined, "--config"):
			return uc5OvpnHealthFail()
		default:
			return uc5OvpnHealthOK()
		}
	})

	r := &OvpnOverlayHealthRecovery{}
	entry := &OvpnOverlayExitEntry{ExitName: "uc5recfail", ExitID: 42, Autostart: true}
	err := r.recoverExit(entry)
	if err == nil {
		t.Fatalf("expected recoverExit to fail at openvpn start")
	}
	if entry.RetryCount != 1 {
		t.Fatalf("expected RetryCount=1 after start failure, got %d", entry.RetryCount)
	}
}

// TestUc5OvpnHealthRecoverExitSuccess drives recoverExit's happy path: every
// command succeeds and connectivity verification passes, yielding an active
// exit with a reset retry counter. This path includes the connection-wait
// sleep so it is intentionally slow.
func TestUc5OvpnHealthRecoverExitSuccess(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping slow recoverExit success path in -short mode")
	}

	uc5OvpnHealthSwapExec(t, func(name string, args ...string) *exec.Cmd {
		// Namespace present so recreate is skipped; everything else succeeds.
		if name == "ip" && uc5OvpnHealthHas(args, "netns") && uc5OvpnHealthHas(args, "list") {
			return uc5OvpnHealthEcho("ns-uc5recok\n")
		}
		return uc5OvpnHealthOK()
	})
	// checkConnectivity (tun0 + ping) succeeds.
	uc5OvpnHealthSwapExecCtx(t, func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return uc5OvpnHealthOK()
	})

	r := &OvpnOverlayHealthRecovery{}
	entry := &OvpnOverlayExitEntry{ExitName: "uc5recok", ExitID: 43, Autostart: true, RetryCount: 4}
	if err := r.recoverExit(entry); err != nil {
		t.Fatalf("expected recoverExit success, got %v", err)
	}
	if entry.Status != "active" {
		t.Fatalf("expected status active, got %q", entry.Status)
	}
	if entry.RetryCount != 0 {
		t.Fatalf("expected RetryCount reset to 0 on success, got %d", entry.RetryCount)
	}
	if entry.LastStart.IsZero() {
		t.Fatalf("expected LastStart to be set on success")
	}
}
