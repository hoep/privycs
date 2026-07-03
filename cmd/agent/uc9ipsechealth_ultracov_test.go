package main

import (
	"os/exec"
	"testing"
	"time"
)

// ============================================================================
// Coverage for cmd/agent/ipsec_overlay_health_recovery.go
//
// Strategy: exercise the pure/state-driven methods directly. The exec-backed
// paths are steered by swapping the package-level execCommand var so that
// `ip netns list` / `ip netns add` report "namespace missing" (via `false`,
// which exits non-zero). That keeps every code path away from the live
// ns-checker subprocess and real kernel/netns state.
//
// HARD RULE: no Start()/goroutine spawn on the recovery service (would leak a
// goroutine reading the shared vars and fail -race). Only synchronous methods
// are invoked. No t.Parallel() anywhere (process-global var swaps).
// ============================================================================

// uc9IpsecHealthFailExec returns an exec.Cmd that always exits non-zero, so
// every wrapped system command (ip netns list/add, swanctl, etc.) fails and
// callers treat namespaces as missing.
func uc9IpsecHealthFailExec(_ string, _ ...string) *exec.Cmd {
	return exec.Command("false")
}

// uc9IpsecHealthSwapExecFail installs the failing exec shim for the duration of
// the test and restores the original afterwards.
func uc9IpsecHealthSwapExecFail(t *testing.T) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = uc9IpsecHealthFailExec
}

// uc9IpsecHealthNewState builds an isolated overlay state populated with the
// provided entries.
func uc9IpsecHealthNewState(entries ...*IPSecOverlayExitEntry) *IPSecOverlayState {
	s := NewIPSecOverlayState("uc9-agent")
	for _, e := range entries {
		s.SetExit(e)
	}
	return s
}

func TestUc9IpsecHealthNewConstructor(t *testing.T) {
	state := uc9IpsecHealthNewState()
	r := NewIPSecOverlayHealthRecovery(state, nil, 5*time.Minute)

	if r == nil {
		t.Fatal("expected non-nil recovery service")
	}
	if r.state != state {
		t.Error("state not wired")
	}
	if r.agent != nil {
		t.Error("expected nil agent")
	}
	if r.interval != 5*time.Minute {
		t.Errorf("interval = %v, want 5m", r.interval)
	}
	if r.stopCh == nil {
		t.Error("stopCh must be initialized")
	}
	if r.restartCh == nil {
		t.Error("restartCh must be initialized")
	}
	if cap(r.restartCh) != 1 {
		t.Errorf("restartCh cap = %d, want 1", cap(r.restartCh))
	}
	if r.running {
		t.Error("running must default to false")
	}
}

func TestUc9IpsecHealthGetInterval(t *testing.T) {
	r := NewIPSecOverlayHealthRecovery(uc9IpsecHealthNewState(), nil, 42*time.Second)
	if got := r.getInterval(); got != 42*time.Second {
		t.Errorf("getInterval = %v, want 42s", got)
	}
}

func TestUc9IpsecHealthUpdateIntervalChanged(t *testing.T) {
	r := NewIPSecOverlayHealthRecovery(uc9IpsecHealthNewState(), nil, time.Minute)

	r.UpdateInterval(2 * time.Minute)

	if got := r.getInterval(); got != 2*time.Minute {
		t.Errorf("interval after update = %v, want 2m", got)
	}
	// A changed interval must enqueue exactly one restart signal.
	select {
	case <-r.restartCh:
		// expected
	default:
		t.Error("expected a restart signal on restartCh after interval change")
	}
}

func TestUc9IpsecHealthUpdateIntervalSame(t *testing.T) {
	r := NewIPSecOverlayHealthRecovery(uc9IpsecHealthNewState(), nil, time.Minute)

	r.UpdateInterval(time.Minute)

	if got := r.getInterval(); got != time.Minute {
		t.Errorf("interval = %v, want unchanged 1m", got)
	}
	select {
	case <-r.restartCh:
		t.Error("no restart signal expected when interval is unchanged")
	default:
		// expected
	}
}

func TestUc9IpsecHealthUpdateIntervalChannelFull(t *testing.T) {
	r := NewIPSecOverlayHealthRecovery(uc9IpsecHealthNewState(), nil, time.Minute)

	// First change fills the buffered channel; second change must hit the
	// non-blocking default branch without panicking or blocking.
	r.UpdateInterval(2 * time.Minute)
	r.UpdateInterval(3 * time.Minute)

	if got := r.getInterval(); got != 3*time.Minute {
		t.Errorf("interval = %v, want 3m", got)
	}
	select {
	case <-r.restartCh:
		// exactly one buffered signal
	default:
		t.Error("expected buffered restart signal")
	}
	// Channel must now be empty (cap 1, second send dropped).
	select {
	case <-r.restartCh:
		t.Error("restartCh should hold at most one signal")
	default:
	}
}

func TestUc9IpsecHealthSyncNilAgent(t *testing.T) {
	// agent == nil must short-circuit without dereferencing the agent.
	r := NewIPSecOverlayHealthRecovery(uc9IpsecHealthNewState(), nil, time.Minute)
	r.syncHealthStatusToGateway() // must not panic
}

func TestUc9IpsecHealthCheckAndRecoverNoExits(t *testing.T) {
	// Empty state returns early before touching any exec/ns-checker path.
	r := NewIPSecOverlayHealthRecovery(uc9IpsecHealthNewState(), nil, time.Minute)
	r.checkAndRecoverExits()
}

func TestUc9IpsecHealthIdentifyUnhealthyNonAutostart(t *testing.T) {
	// Non-autostart entries are skipped entirely; no exec is performed.
	entry := &IPSecOverlayExitEntry{ExitName: "exit-noauto", ExitID: 1, Autostart: false}
	r := NewIPSecOverlayHealthRecovery(uc9IpsecHealthNewState(entry), nil, time.Minute)

	got := r.identifyUnhealthyExits([]*IPSecOverlayExitEntry{entry})
	if len(got) != 0 {
		t.Errorf("expected no unhealthy entries for non-autostart, got %d", len(got))
	}
}

func TestUc9IpsecHealthIdentifyUnhealthyBackoffSkip(t *testing.T) {
	// Autostart entry with >=3 retries and a recent LastStart is inside the
	// exponential-backoff window -> skipped via continue, no exec needed.
	entry := &IPSecOverlayExitEntry{
		ExitName:   "exit-backoff",
		ExitID:     2,
		Autostart:  true,
		RetryCount: 3,
		LastStart:  time.Now(), // well within the 15-minute backoff
	}
	r := NewIPSecOverlayHealthRecovery(uc9IpsecHealthNewState(entry), nil, time.Minute)

	got := r.identifyUnhealthyExits([]*IPSecOverlayExitEntry{entry})
	if len(got) != 0 {
		t.Errorf("expected backoff skip (0 unhealthy), got %d", len(got))
	}
}

func TestUc9IpsecHealthIdentifyUnhealthyBackoffResetAfter2h(t *testing.T) {
	// >=3 retries but LastStart older than 2h resets the counter and proceeds
	// to the normal health check (namespace missing under the failing exec).
	uc9IpsecHealthSwapExecFail(t)

	entry := &IPSecOverlayExitEntry{
		ExitName:   "exit-reset",
		ExitID:     3,
		Autostart:  true,
		RetryCount: 6,
		LastStart:  time.Now().Add(-3 * time.Hour),
	}
	r := NewIPSecOverlayHealthRecovery(uc9IpsecHealthNewState(entry), nil, time.Minute)

	got := r.identifyUnhealthyExits([]*IPSecOverlayExitEntry{entry})
	if entry.RetryCount != 0 {
		t.Errorf("retry counter should reset to 0 after 2h, got %d", entry.RetryCount)
	}
	if len(got) != 1 || got[0].reason != "namespace not running" {
		t.Fatalf("expected 1 'namespace not running' entry, got %+v", got)
	}
}

func TestUc9IpsecHealthIdentifyUnhealthyNamespaceMissing(t *testing.T) {
	// Fresh autostart entry: namespace lookup fails -> "namespace not running".
	uc9IpsecHealthSwapExecFail(t)

	entry := &IPSecOverlayExitEntry{
		ExitName:  "exit-missing",
		ExitID:    4,
		Autostart: true,
	}
	r := NewIPSecOverlayHealthRecovery(uc9IpsecHealthNewState(entry), nil, time.Minute)

	got := r.identifyUnhealthyExits([]*IPSecOverlayExitEntry{entry})
	if len(got) != 1 {
		t.Fatalf("expected 1 unhealthy entry, got %d", len(got))
	}
	if got[0].entry != entry {
		t.Error("unhealthy entry pointer mismatch")
	}
	if got[0].reason != "namespace not running" {
		t.Errorf("reason = %q, want 'namespace not running'", got[0].reason)
	}
}

func TestUc9IpsecHealthUpdateHealthyExitStatusNamespaceMissing(t *testing.T) {
	// With the namespace missing, the method must zero latency and leave the
	// status untouched (it never reaches the connectivity/ns-checker branch).
	uc9IpsecHealthSwapExecFail(t)

	entry := &IPSecOverlayExitEntry{
		ExitName:  "exit-latency",
		ExitID:    5,
		Autostart: true,
		Status:    "starting",
		LatencyMs: 99,
	}
	r := NewIPSecOverlayHealthRecovery(uc9IpsecHealthNewState(entry), nil, time.Minute)

	r.updateHealthyExitStatus([]*IPSecOverlayExitEntry{entry})

	if entry.LatencyMs != 0 {
		t.Errorf("LatencyMs = %d, want 0 for missing namespace", entry.LatencyMs)
	}
	if entry.Status != "starting" {
		t.Errorf("Status = %q, want unchanged 'starting'", entry.Status)
	}
}

func TestUc9IpsecHealthCheckAndRecoverForceResetCounters(t *testing.T) {
	// lastForceRecovery is the zero time, so the 30-minute force-recovery
	// window is open: an unhealthy autostart exit with a positive retry count
	// gets reset to 0 before the recovery attempt.
	uc9IpsecHealthSwapExecFail(t)

	entry := &IPSecOverlayExitEntry{
		ExitName:   "exit-force",
		ExitID:     6,
		Autostart:  true,
		Status:     "disconnected",
		RetryCount: 4,
	}
	r := NewIPSecOverlayHealthRecovery(uc9IpsecHealthNewState(entry), nil, time.Minute)

	r.checkAndRecoverExits()

	// Force-recovery zeroed the counter; the failed recovery attempt then
	// bumped it back to 1 (namespace recreate fails under the failing exec).
	if entry.RetryCount != 1 {
		t.Errorf("RetryCount = %d, want 1 (reset to 0 then +1 on failed recovery)", entry.RetryCount)
	}
	if !r.lastForceRecovery.IsZero() && time.Since(r.lastForceRecovery) > time.Minute {
		t.Error("lastForceRecovery should have been updated to ~now")
	}
	if entry.Status != "error" {
		t.Errorf("Status = %q, want 'error' after failed recovery", entry.Status)
	}
	if entry.LastError == "" {
		t.Error("LastError should be populated after failed recovery")
	}
}

func TestUc9IpsecHealthCheckAndRecoverUnhealthyFullCycle(t *testing.T) {
	// End-to-end synchronous cycle: identify -> parallel recovery -> save.
	// recoverExit fails at namespace recreation (failing exec) and marks the
	// exit as errored. Runs recoverUnhealthyExits + recoverExit error path.
	uc9IpsecHealthSwapExecFail(t)

	entry := &IPSecOverlayExitEntry{
		ExitName:       "exit-cycle",
		ExitID:         7,
		Autostart:      true,
		ConnectionName: "", // exercises the "overlay-"+name default branch
	}
	r := NewIPSecOverlayHealthRecovery(uc9IpsecHealthNewState(entry), nil, time.Minute)

	r.checkAndRecoverExits()

	if entry.Status != "error" {
		t.Errorf("Status = %q, want 'error'", entry.Status)
	}
	if entry.RetryCount < 1 {
		t.Errorf("RetryCount = %d, want >=1 after failed recovery", entry.RetryCount)
	}
}
