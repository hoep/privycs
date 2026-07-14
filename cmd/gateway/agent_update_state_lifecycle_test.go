package main

import (
	"testing"
	"time"
)

// On 2026-07-13 the dev agent self-updated, exited, and -- having no supervisor -- never
// came back. Seven hours later it was restarted, found the unconfirmed update marker,
// concluded the new binary had crashed, and rolled back. It then reported "rollback" once.
//
// That single report stuck. Nothing in production ever removed a binaryUpdateStates entry
// (delete() appeared only in tests), so:
//   - /sites kept showing the agent as "rollback" long after it was back and healthy, and
//   - canUpdate() counted the entry as an update IN FLIGHT, locking that agent out of
//     every future rollout until the gateway was restarted.
//
// The 5-minute stale-state expiry was written to prevent exactly that ("blocks every
// future rollout forever", auto_update_worker.go) -- but "rollback" was excluded from it.

func TestRollbackIsTerminalAndDoesNotBlockFutureUpdates(t *testing.T) {
	if !terminalBinaryUpdateStates["rollback"] {
		t.Fatal("rollback must be terminal: the agent tried the new binary, judged it unhealthy " +
			"and went back. The attempt is OVER. Treating it as in-flight freezes the agent " +
			"out of every future rollout -- a rollback must be a reason to retry, not a reason never to.")
	}
	for _, state := range []string{"complete", "completed_no_health_check", "failed"} {
		if !terminalBinaryUpdateStates[state] {
			t.Errorf("%q must be terminal", state)
		}
	}
	// The in-flight states must NOT be terminal: an agent reconnects in the middle of its
	// own update (it restarts into the new binary) and the awaiting_health handshake
	// depends on that state surviving the reconnect.
	for _, state := range []string{"downloading", "verifying", "replacing", "restarting", "awaiting_health"} {
		if terminalBinaryUpdateStates[state] {
			t.Errorf("%q is in flight and must NOT be treated as terminal: clearing it on the "+
				"agent's mid-update reconnect would strand the update", state)
		}
	}
}

func TestClearTerminalBinaryUpdateStateOnReconnect(t *testing.T) {
	tests := []struct {
		name        string
		state       string
		wantCleared string
		wantEntry   bool
	}{
		{
			name:        "rollback is cleared -- this is the stale badge on /sites",
			state:       "rollback",
			wantCleared: "rollback",
			wantEntry:   false,
		},
		{name: "complete is cleared", state: "complete", wantCleared: "complete", wantEntry: false},
		{name: "failed is cleared", state: "failed", wantCleared: "failed", wantEntry: false},
		{
			name:        "an update in flight SURVIVES the reconnect",
			state:       "awaiting_health",
			wantCleared: "",
			wantEntry:   true,
		},
		{
			name:        "restarting survives -- the agent is reconnecting INTO the new binary",
			state:       "restarting",
			wantCleared: "",
			wantEntry:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			const agentID = "agent-privycs-dev"

			binaryUpdateStatesMu.Lock()
			binaryUpdateStates[agentID] = &agentBinaryUpdateState{
				AgentID:   agentID,
				State:     tt.state,
				UpdatedAt: time.Now(),
			}
			binaryUpdateStatesMu.Unlock()
			t.Cleanup(func() {
				binaryUpdateStatesMu.Lock()
				delete(binaryUpdateStates, agentID)
				binaryUpdateStatesMu.Unlock()
			})

			if got := clearTerminalBinaryUpdateState(agentID); got != tt.wantCleared {
				t.Errorf("clearTerminalBinaryUpdateState() = %q, want %q", got, tt.wantCleared)
			}

			binaryUpdateStatesMu.RLock()
			_, stillThere := binaryUpdateStates[agentID]
			binaryUpdateStatesMu.RUnlock()

			if stillThere != tt.wantEntry {
				t.Errorf("entry present = %v, want %v", stillThere, tt.wantEntry)
			}
		})
	}
}

func TestClearTerminalBinaryUpdateStateOnUnknownAgentIsSafe(t *testing.T) {
	if got := clearTerminalBinaryUpdateState("agent-that-never-updated"); got != "" {
		t.Errorf("clearing an agent with no state must be a no-op, got %q", got)
	}
}
