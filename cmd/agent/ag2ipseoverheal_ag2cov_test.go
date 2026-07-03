package main

import (
	"testing"
	"time"
)

// Tests for cmd/agent/ipsec_overlay_health_recovery.go
//
// This batch's target functions are Start, repairVethAndRoutes (PURE) and
// recoverExit (EXEC). All three are intentionally NOT exercised here:
//
//   - Start() spawns a long-lived goroutine (recoveryLoop) that blocks in a
//     `select` over a ticker/stop/restart channel forever -- exactly the
//     ".Start() ticker/worker" shape the harness rules exclude.
//   - repairVethAndRoutes and recoverExit shell out via the unswappable
//     os/exec.Command directly (not the package-level execCommand var) to
//     mutate real host networking state (veth pairs, iptables NAT rules,
//     IPSec namespaces/connections). There is no safe way to intercept those
//     calls, and running them for real would touch live host state from a
//     shared, non-isolated test tree.
//
// In place of the unsafe targets, we cover the remaining pure, side-effect
// free logic in this file: constructor field wiring and the interval
// update/read path (no exec, no goroutines).

func TestAG2IpseOverHeal_NewIPSecOverlayHealthRecovery(t *testing.T) {
	t.Parallel()
	state := &IPSecOverlayState{}
	agent := &WebSocketAgent{}
	r := NewIPSecOverlayHealthRecovery(state, agent, 45*time.Second)

	if r == nil {
		t.Fatal("expected non-nil IPSecOverlayHealthRecovery")
	}
	if r.state != state {
		t.Error("expected state to be wired through")
	}
	if r.agent != agent {
		t.Error("expected agent to be wired through")
	}
	if r.getInterval() != 45*time.Second {
		t.Errorf("interval = %v, want 45s", r.getInterval())
	}
	if r.running {
		t.Error("expected running=false before Start() is called")
	}
}

func TestAG2IpseOverHeal_UpdateInterval(t *testing.T) {
	t.Parallel()
	r := NewIPSecOverlayHealthRecovery(&IPSecOverlayState{}, nil, 10*time.Second)

	r.UpdateInterval(20 * time.Second)
	if got := r.getInterval(); got != 20*time.Second {
		t.Errorf("getInterval() = %v, want 20s", got)
	}

	// restartCh is buffered (size 1); the interval change must have queued a
	// restart signal without blocking.
	select {
	case <-r.restartCh:
		// expected
	default:
		t.Error("expected a restart signal to be queued after an interval change")
	}
}

func TestAG2IpseOverHeal_UpdateInterval_NoChangeNoSignal(t *testing.T) {
	t.Parallel()
	r := NewIPSecOverlayHealthRecovery(&IPSecOverlayState{}, nil, 10*time.Second)

	r.UpdateInterval(10 * time.Second) // same value -> no restart signal
	select {
	case <-r.restartCh:
		t.Error("did not expect a restart signal when the interval is unchanged")
	default:
		// expected
	}
}

// Stop() before Start() must be a safe no-op (it must not close stopCh
// unconditionally, which would panic on a second Stop() call).
func TestAG2IpseOverHeal_Stop_NotRunning(t *testing.T) {
	t.Parallel()
	r := NewIPSecOverlayHealthRecovery(&IPSecOverlayState{}, nil, time.Second)
	r.Stop()
	r.Stop() // idempotent when never started
}
