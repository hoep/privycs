package main

import (
	"os/exec"
	"testing"
	"time"
)

// This file lifts coverage for cmd/agent/ipsec_overlay_health_recovery.go.
//
// It exercises the pure constructor / interval plumbing plus the
// exec-backed check/identify/sync methods by swapping the package-level
// execCommand var (defined in exec_helper.go) so the IPSecNamespaceManager
// methods those methods delegate to observe canned stdout / exit codes
// instead of touching the real system.
//
// CRITICAL: none of these tests call .Start() / recoveryLoop / recoverExit,
// which would leak a background goroutine and/or run real 2s+10s sleeps and
// spawn the ns-checker subprocess. Only the collect/identify/sync methods are
// called directly. checkConnectivity / measureLatency are never reached
// because every scenario keeps the IPSec tunnel INACTIVE (so the outer
// `NamespaceExists && IsIPSecTunnelActive` guard and the connectivity switch
// case stay short-circuited, never invoking GetNSChecker).
//
// NONE of these tests may call t.Parallel(): they mutate a shared global.
// Every swap is restored via t.Cleanup. All top-level identifiers are prefixed
// with Uc7IpsecHealth for collision-free merge with sibling *_ultracov_test.go.

// Uc7IpsecHealthSwapExec swaps execCommand for the test and restores it.
func Uc7IpsecHealthSwapExec(t *testing.T, fn func(string, ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// Uc7IpsecHealthEmptyExec makes every command succeed with empty stdout, so
// `ip netns list` never contains any namespace => NamespaceExists == false.
func Uc7IpsecHealthEmptyExec() func(string, ...string) *exec.Cmd {
	return func(_ string, _ ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "")
	}
}

// Uc7IpsecHealthOutExec makes every command emit the given stdout with exit 0.
func Uc7IpsecHealthOutExec(stdout string) func(string, ...string) *exec.Cmd {
	return func(_ string, _ ...string) *exec.Cmd {
		return exec.Command("printf", "%s", stdout)
	}
}

// Uc7IpsecHealthNewRecovery builds a recovery service without starting it.
func Uc7IpsecHealthNewRecovery(state *IPSecOverlayState, agent *WebSocketAgent, interval time.Duration) *IPSecOverlayHealthRecovery {
	return NewIPSecOverlayHealthRecovery(state, agent, interval)
}

// ---------------------------------------------------------------------------
// Constructor + interval accessors
// ---------------------------------------------------------------------------

func TestUc7IpsecHealthConstructor(t *testing.T) {
	state := NewIPSecOverlayState("agent-uc7")
	r := Uc7IpsecHealthNewRecovery(state, nil, 90*time.Second)

	if r == nil {
		t.Fatal("constructor returned nil")
	}
	if r.state != state {
		t.Error("state not wired")
	}
	if r.agent != nil {
		t.Error("agent should be nil")
	}
	if got := r.getInterval(); got != 90*time.Second {
		t.Errorf("getInterval = %v, want 90s", got)
	}
	if r.stopCh == nil || r.restartCh == nil {
		t.Error("channels not initialized")
	}
	if cap(r.restartCh) != 1 {
		t.Errorf("restartCh cap = %d, want 1", cap(r.restartCh))
	}
	if r.running {
		t.Error("running must be false before Start")
	}
}

func TestUc7IpsecHealthUpdateIntervalNoOp(t *testing.T) {
	r := Uc7IpsecHealthNewRecovery(NewIPSecOverlayState("a"), nil, 60*time.Second)

	// Same interval -> no change, restartCh stays empty.
	r.UpdateInterval(60 * time.Second)

	if got := r.getInterval(); got != 60*time.Second {
		t.Errorf("interval changed unexpectedly: %v", got)
	}
	select {
	case <-r.restartCh:
		t.Error("no-op UpdateInterval must not signal restartCh")
	default:
	}
}

func TestUc7IpsecHealthUpdateIntervalChanged(t *testing.T) {
	r := Uc7IpsecHealthNewRecovery(NewIPSecOverlayState("a"), nil, 60*time.Second)

	r.UpdateInterval(120 * time.Second)

	if got := r.getInterval(); got != 120*time.Second {
		t.Errorf("getInterval = %v, want 120s", got)
	}
	select {
	case <-r.restartCh:
		// expected: a restart signal was queued
	default:
		t.Error("changed UpdateInterval must signal restartCh")
	}
}

func TestUc7IpsecHealthUpdateIntervalChannelFull(t *testing.T) {
	r := Uc7IpsecHealthNewRecovery(NewIPSecOverlayState("a"), nil, 60*time.Second)

	// First change fills the 1-slot restartCh (nobody drains it since the loop
	// is never started).
	r.UpdateInterval(30 * time.Second)
	// Second change hits the `default:` branch because restartCh is full.
	r.UpdateInterval(15 * time.Second)

	if got := r.getInterval(); got != 15*time.Second {
		t.Errorf("getInterval = %v, want 15s", got)
	}
	// Exactly one queued signal.
	select {
	case <-r.restartCh:
	default:
		t.Error("expected one queued restart signal")
	}
	select {
	case <-r.restartCh:
		t.Error("restartCh should only hold one signal")
	default:
	}
}

// ---------------------------------------------------------------------------
// syncHealthStatusToGateway
// ---------------------------------------------------------------------------

func TestUc7IpsecHealthSyncNilAgent(t *testing.T) {
	r := Uc7IpsecHealthNewRecovery(NewIPSecOverlayState("a"), nil, time.Minute)
	// agent == nil -> early return, no panic, no exec.
	r.syncHealthStatusToGateway()
}

func TestUc7IpsecHealthSyncUnauthenticatedAgent(t *testing.T) {
	// Namespace lookups return empty -> NamespaceExists false in ToSyncMessage,
	// so CheckNamespaceHealth returns quickly without a ping.
	Uc7IpsecHealthSwapExec(t, Uc7IpsecHealthEmptyExec())

	state := NewIPSecOverlayState("agent-uc7")
	state.SetExit(&IPSecOverlayExitEntry{
		ExitName:  "uc7sync",
		ExitID:    7,
		Autostart: true,
		Status:    "", // forces the actualStatus switch in ToSyncMessage
	})

	// Zero-value agent is unauthenticated -> SendMessage returns an error, which
	// drives the Warning branch of syncHealthStatusToGateway.
	r := Uc7IpsecHealthNewRecovery(state, &WebSocketAgent{}, time.Minute)
	r.syncHealthStatusToGateway()
}

// ---------------------------------------------------------------------------
// checkAndRecoverExits (safe paths only)
// ---------------------------------------------------------------------------

func TestUc7IpsecHealthCheckAndRecoverEmptyState(t *testing.T) {
	r := Uc7IpsecHealthNewRecovery(NewIPSecOverlayState("a"), nil, time.Minute)
	// No exits -> early return before any manager/exec work.
	r.checkAndRecoverExits()
}

func TestUc7IpsecHealthCheckAndRecoverAutostartFalse(t *testing.T) {
	// Namespace lookups empty -> NamespaceExists false everywhere. All exits have
	// Autostart=false so identifyUnhealthyExits returns empty and no recovery
	// goroutine is spawned. This still exercises updateHealthyExitStatus, the
	// force-recovery block, identifyUnhealthyExits and syncHealthStatusToGateway.
	Uc7IpsecHealthSwapExec(t, Uc7IpsecHealthEmptyExec())

	state := NewIPSecOverlayState("agent-uc7")
	state.SetExit(&IPSecOverlayExitEntry{ExitName: "uc7a", ExitID: 1, Autostart: false})
	state.SetExit(&IPSecOverlayExitEntry{ExitName: "uc7b", ExitID: 2, Autostart: false})

	r := Uc7IpsecHealthNewRecovery(state, nil, time.Minute)
	r.checkAndRecoverExits()

	// Autostart=false exits are never touched by recovery; LatencyMs reset to 0.
	for _, e := range state.GetAllExits() {
		if e.LatencyMs != 0 {
			t.Errorf("exit %s LatencyMs = %d, want 0", e.ExitName, e.LatencyMs)
		}
	}
}

// ---------------------------------------------------------------------------
// updateHealthyExitStatus
// ---------------------------------------------------------------------------

func TestUc7IpsecHealthUpdateHealthyNoNamespace(t *testing.T) {
	Uc7IpsecHealthSwapExec(t, Uc7IpsecHealthEmptyExec())

	entry := &IPSecOverlayExitEntry{ExitName: "uc7nn", ExitID: 3, LatencyMs: 42}
	r := Uc7IpsecHealthNewRecovery(NewIPSecOverlayState("a"), nil, time.Minute)

	r.updateHealthyExitStatus([]*IPSecOverlayExitEntry{entry})

	if entry.LatencyMs != 0 {
		t.Errorf("LatencyMs = %d, want 0 (namespace missing)", entry.LatencyMs)
	}
}

func TestUc7IpsecHealthUpdateHealthyTunnelInactive(t *testing.T) {
	// `ip netns list` output contains the namespace (=> NamespaceExists true),
	// but swanctl --list-sas output lacks ESTABLISHED/INSTALLED (=> tunnel
	// inactive). The outer guard is therefore false and checkConnectivity is not
	// reached, so GetNSChecker is never triggered.
	ns := IPSecNamespacePrefix + "uc7ti"
	Uc7IpsecHealthSwapExec(t, Uc7IpsecHealthOutExec(ns+"\nno-sas-here\n"))

	entry := &IPSecOverlayExitEntry{ExitName: "uc7ti", ExitID: 4, LatencyMs: 99}
	r := Uc7IpsecHealthNewRecovery(NewIPSecOverlayState("a"), nil, time.Minute)

	r.updateHealthyExitStatus([]*IPSecOverlayExitEntry{entry})

	if entry.LatencyMs != 0 {
		t.Errorf("LatencyMs = %d, want 0 (tunnel inactive)", entry.LatencyMs)
	}
}

// ---------------------------------------------------------------------------
// identifyUnhealthyExits
// ---------------------------------------------------------------------------

func TestUc7IpsecHealthIdentifyAutostartFalseSkipped(t *testing.T) {
	Uc7IpsecHealthSwapExec(t, Uc7IpsecHealthEmptyExec())

	r := Uc7IpsecHealthNewRecovery(NewIPSecOverlayState("a"), nil, time.Minute)
	exits := []*IPSecOverlayExitEntry{
		{ExitName: "uc7x", ExitID: 1, Autostart: false},
	}

	if got := r.identifyUnhealthyExits(exits); len(got) != 0 {
		t.Errorf("autostart=false must be skipped, got %d unhealthy", len(got))
	}
}

func TestUc7IpsecHealthIdentifyBackoffSkip(t *testing.T) {
	// RetryCount >= 3 with a recent LastStart -> exponential backoff skip; the
	// entry is dropped via `continue` before NamespaceExists is consulted.
	Uc7IpsecHealthSwapExec(t, Uc7IpsecHealthEmptyExec())

	r := Uc7IpsecHealthNewRecovery(NewIPSecOverlayState("a"), nil, time.Minute)
	exits := []*IPSecOverlayExitEntry{
		{
			ExitName:   "uc7bo",
			ExitID:     2,
			Autostart:  true,
			RetryCount: 6, // backoff window = (6/3)*15 = 30min
			LastStart:  time.Now(),
		},
	}

	if got := r.identifyUnhealthyExits(exits); len(got) != 0 {
		t.Errorf("backoff must skip the exit, got %d unhealthy", len(got))
	}
}

func TestUc7IpsecHealthIdentifyBackoffTwoHourReset(t *testing.T) {
	// RetryCount >= 3 but LastStart older than 2h -> retry counter resets to 0 and
	// the health check proceeds. NamespaceExists is false -> "namespace not
	// running".
	Uc7IpsecHealthSwapExec(t, Uc7IpsecHealthEmptyExec())

	entry := &IPSecOverlayExitEntry{
		ExitName:   "uc7reset",
		ExitID:     3,
		Autostart:  true,
		RetryCount: 9,
		LastStart:  time.Now().Add(-3 * time.Hour),
	}
	r := Uc7IpsecHealthNewRecovery(NewIPSecOverlayState("a"), nil, time.Minute)

	got := r.identifyUnhealthyExits([]*IPSecOverlayExitEntry{entry})

	if entry.RetryCount != 0 {
		t.Errorf("RetryCount = %d, want 0 after 2h reset", entry.RetryCount)
	}
	if len(got) != 1 || got[0].reason != "namespace not running" {
		t.Fatalf("want 1 unhealthy (namespace not running), got %#v", got)
	}
}

func TestUc7IpsecHealthIdentifyNamespaceNotRunning(t *testing.T) {
	Uc7IpsecHealthSwapExec(t, Uc7IpsecHealthEmptyExec())

	entry := &IPSecOverlayExitEntry{ExitName: "uc7ns", ExitID: 4, Autostart: true}
	r := Uc7IpsecHealthNewRecovery(NewIPSecOverlayState("a"), nil, time.Minute)

	got := r.identifyUnhealthyExits([]*IPSecOverlayExitEntry{entry})

	if len(got) != 1 || got[0].reason != "namespace not running" {
		t.Fatalf("want 1 unhealthy (namespace not running), got %#v", got)
	}
	if got[0].entry != entry {
		t.Error("unhealthy entry pointer mismatch")
	}
}

func TestUc7IpsecHealthIdentifyTunnelNotActive(t *testing.T) {
	// Namespace present (netns list contains it) but no established SA -> the
	// second switch case ("ipsec tunnel not active"). The connectivity case is
	// never reached, so GetNSChecker stays untouched.
	ns := IPSecNamespacePrefix + "uc7tna"
	Uc7IpsecHealthSwapExec(t, Uc7IpsecHealthOutExec(ns+"\nsome-other-ns\n"))

	entry := &IPSecOverlayExitEntry{ExitName: "uc7tna", ExitID: 5, Autostart: true}
	r := Uc7IpsecHealthNewRecovery(NewIPSecOverlayState("a"), nil, time.Minute)

	got := r.identifyUnhealthyExits([]*IPSecOverlayExitEntry{entry})

	if len(got) != 1 || got[0].reason != "ipsec tunnel not active" {
		t.Fatalf("want 1 unhealthy (ipsec tunnel not active), got %#v", got)
	}
}
