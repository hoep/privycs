package main

// Tests for the boot autostart recovery.
//
// Background: StartAutostartInterfaces, GetAutostartInterfaces and
// IsSystemdEnabled were written and tested but called from nowhere in
// production -- the whole boot autostart rested on wg-quick@<iface> succeeding,
// with nothing checking that it had. On 2026-09-03 it did not: on the
// site2site host systemd-networkd-wait-online sat in its 120-second timeout,
// held back network-online.target, and wg-quick@wg0 only ran 121 seconds into
// the boot. For those two minutes there was no tunnel and nothing noticed.
//
// The window is the delicate part. Too short and a slow boot is missed; too
// long -- or absent -- and the agent starts overriding the operator, because
// self-updates restart it several times a day.

import (
	"context"
	"errors"
	"testing"
	"time"
)

// withSystemUptime swaps the uptime source for one test.
func withSystemUptime(t *testing.T, d time.Duration, err error) {
	t.Helper()
	orig := systemUptime
	systemUptime = func() (time.Duration, error) { return d, err }
	t.Cleanup(func() { systemUptime = orig })
}

// The window has to survive the boot that prompted this: wg-quick@wg0 started
// 121 seconds in. A window at or below that would have missed the very case it
// exists for.
func TestBootRecoveryWindow_OutlastsTheObservedSlowBoot(t *testing.T) {
	const observedLateStart = 121 * time.Second
	if bootRecoveryWindow <= observedLateStart {
		t.Fatalf("bootRecoveryWindow is %s, but wg-quick@wg0 was observed starting %s after boot -- the recovery would run before the interface had its chance and then stop watching",
			bootRecoveryWindow, observedLateStart)
	}
	// And it must not stretch into normal operation, where a down interface is
	// far more likely to be the operator's doing than systemd's failure.
	if bootRecoveryWindow > 15*time.Minute {
		t.Errorf("bootRecoveryWindow is %s -- long enough to override an interface the operator took down", bootRecoveryWindow)
	}
}

// Outside the window the agent must keep its hands off. An interface the
// operator stopped, whose unit is still enabled, would otherwise be pulled back
// up on the next self-update.
func TestRunBootAutostartRecovery_LongUptime_DoesNothing(t *testing.T) {
	withSystemUptime(t, 3*time.Hour, nil)

	called := false
	a := &Agent{wsAgent: &WebSocketAgent{}}
	// A nil wsAgent would short-circuit for the wrong reason, so the guard
	// under test is the uptime one; record whether we got past it.
	defer func() {
		if r := recover(); r != nil {
			// Reaching StartAutostartInterfaces on a bare WebSocketAgent may
			// panic; that itself proves the guard did not hold.
			t.Fatalf("recovery ran outside the boot window (panicked in %v)", r)
		}
		if called {
			t.Error("recovery ran although the host has been up for hours")
		}
	}()
	a.runBootAutostartRecovery(context.Background())
}

// A nil WebSocket agent must not panic -- the agent is assembled in stages and
// this runs from a goroutine where a panic would take the process down.
func TestRunBootAutostartRecovery_NilWSAgent_DoesNotPanic(t *testing.T) {
	withSystemUptime(t, 10*time.Second, nil)
	a := &Agent{}
	a.runBootAutostartRecovery(context.Background())
}

// If the uptime cannot be read we cannot tell a boot from a restart. Guessing
// "boot" would override the operator, so the safe answer is to do nothing.
func TestRunBootAutostartRecovery_UptimeUnreadable_DoesNothing(t *testing.T) {
	withSystemUptime(t, 0, errors.New("no /proc/uptime"))

	a := &Agent{wsAgent: &WebSocketAgent{}}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("recovery ran despite an unreadable uptime (panicked in %v)", r)
		}
	}()
	a.runBootAutostartRecovery(context.Background())
}

// The real uptime reader must return something plausible on this host.
func TestSystemUptime_ReadsAPlausibleValue(t *testing.T) {
	d, err := systemUptime()
	if err != nil {
		t.Skipf("/proc/uptime not readable here: %v", err)
	}
	if d <= 0 {
		t.Errorf("uptime = %s, want a positive duration", d)
	}
	if d > 10*365*24*time.Hour {
		t.Errorf("uptime = %s, implausible", d)
	}
}

// The recovery must be wired into the agent's startup. It was the absence of
// exactly this call that made the machinery dead code, and nothing in the
// package would notice if it were removed again.
func TestBootAutostartRecovery_IsCalledFromAgentStart(t *testing.T) {
	assertProductionCaller(t, "main.go", "go a.runBootAutostartRecovery(ctx)",
		"the boot recovery is not started from Agent.Start -- the autostart machinery is dead code again")
	assertProductionCaller(t, "autostart_boot_recovery.go", "StartAutostartInterfaces()",
		"the recovery no longer calls StartAutostartInterfaces")
}

// The settle delay must let systemd finish first. Both the agent and
// wg-quick@ wait on network-online.target, so they reach their start at
// practically the same moment -- on 2026-09-03 in the same second. Checking
// without a pause would let the agent win the race and leave systemd's unit
// failing with "already exists" beside a working tunnel.
func TestBootRecoverySettleDelay_LeavesSystemdItsTurn(t *testing.T) {
	if bootRecoverySettleDelay <= 0 {
		t.Fatal("no settle delay -- the recovery races systemd and recreates the failed-unit state it exists to prevent")
	}
	if bootRecoverySettleDelay >= bootRecoveryWindow {
		t.Fatalf("settle delay %s is not shorter than the boot window %s -- the recovery would never run",
			bootRecoverySettleDelay, bootRecoveryWindow)
	}
}

// A cancelled context must abort the wait instead of holding the goroutine for
// a minute during shutdown.
func TestRunBootAutostartRecovery_CancelledContext_ReturnsPromptly(t *testing.T) {
	withSystemUptime(t, 5*time.Second, nil)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	a := &Agent{wsAgent: &WebSocketAgent{}}
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer func() { _ = recover() }()
		a.runBootAutostartRecovery(ctx)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("recovery ignored the cancelled context and kept waiting")
	}
}
