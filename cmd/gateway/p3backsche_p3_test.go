package main

import (
	"testing"
)

// TestP3BackSche_Stop_ClosesShutdownWhenRunning verifies Stop() closes the
// shutdown channel and flips running to false when the scheduler is marked as
// running. running is set directly (rather than via Start()) so this test
// never spins up the scheduler's internal ticker goroutine.
func TestP3BackSche_Stop_ClosesShutdownWhenRunning(t *testing.T) {
	gw := &Gateway{}
	bs := NewBackupScheduler(gw)
	bs.running = true

	bs.Stop()

	if bs.running {
		t.Error("expected running to be false after Stop()")
	}

	select {
	case _, ok := <-bs.shutdown:
		if ok {
			t.Error("expected shutdown channel to be closed (received value instead)")
		}
	default:
		t.Error("expected shutdown channel to be immediately readable after Stop()")
	}
}

// TestP3BackSche_Stop_NoOpWhenNotRunning verifies Stop() is a no-op (does not
// close the channel, does not panic) when the scheduler was never started.
func TestP3BackSche_Stop_NoOpWhenNotRunning(t *testing.T) {
	gw := &Gateway{}
	bs := NewBackupScheduler(gw)

	bs.Stop()

	select {
	case <-bs.shutdown:
		t.Error("expected shutdown channel to remain open when Stop() is called on a non-running scheduler")
	default:
		// expected: channel not closed, nothing to read
	}
}

// TestP3BackSche_EnforceRemoteAgentRetention_NonPositiveRetention verifies the
// function returns immediately (no agent lookups) when retentionDays <= 0.
func TestP3BackSche_EnforceRemoteAgentRetention_NonPositiveRetention(t *testing.T) {
	gw := &Gateway{}
	bs := NewBackupScheduler(gw)

	bs.enforceRemoteAgentRetention(0)
	bs.enforceRemoteAgentRetention(-5)
}

// TestP3BackSche_EnforceRemoteAgentRetention_NoAgents verifies the function
// completes without panicking when retention is positive but no agents are
// connected (the agents map is empty).
func TestP3BackSche_EnforceRemoteAgentRetention_NoAgents(t *testing.T) {
	gw := &Gateway{}
	bs := NewBackupScheduler(gw)

	bs.enforceRemoteAgentRetention(30)
}
