package main

// Coverage tests for overlay_routing_state_cache.go (batch P2).
//
// All three methods are pure in-memory map operations guarded by a mutex --
// no DB, no exec, no goroutines. Tested directly against a fresh instance
// (not the process-wide globalOverlayAppliedState singleton, to avoid
// cross-test pollution).

import "testing"

func TestP2OverRoutStatMatchesAndApply_FirstCallStoresAndReturnsFalse(t *testing.T) {
	c := newOverlayAppliedState()
	decision := appliedRoutingDecision{
		AgentID:      "agent-1",
		ExitProtocol: "wireguard",
		ExitID:       7,
		VIPv4:        "10.100.10.5",
	}

	if got := c.matchesAndApply("wg:peer-1", decision); got != false {
		t.Errorf("expected false on first call (nothing cached yet), got %v", got)
	}
}

func TestP2OverRoutStatMatchesAndApply_SameDecisionReturnsTrue(t *testing.T) {
	c := newOverlayAppliedState()
	decision := appliedRoutingDecision{
		AgentID:      "agent-1",
		ExitProtocol: "wireguard",
		ExitID:       7,
		VIPv4:        "10.100.10.5",
	}

	c.matchesAndApply("wg:peer-1", decision)
	if got := c.matchesAndApply("wg:peer-1", decision); got != true {
		t.Errorf("expected true when the same decision is re-applied, got %v", got)
	}
}

func TestP2OverRoutStatMatchesAndApply_DifferentDecisionReturnsFalseAndUpdates(t *testing.T) {
	c := newOverlayAppliedState()
	first := appliedRoutingDecision{AgentID: "agent-1", ExitProtocol: "wireguard", ExitID: 7, VIPv4: "10.100.10.5"}
	second := appliedRoutingDecision{AgentID: "agent-1", ExitProtocol: "wireguard", ExitID: 8, VIPv4: "10.100.10.5"}

	c.matchesAndApply("wg:peer-1", first)
	if got := c.matchesAndApply("wg:peer-1", second); got != false {
		t.Errorf("expected false when the decision changed (different ExitID), got %v", got)
	}
	// The new decision must now be the cached one.
	if got := c.matchesAndApply("wg:peer-1", second); got != true {
		t.Errorf("expected true when re-applying the updated decision, got %v", got)
	}
}

func TestP2OverRoutStatInvalidate_ClearsEntry(t *testing.T) {
	c := newOverlayAppliedState()
	decision := appliedRoutingDecision{AgentID: "agent-1", ExitProtocol: "wireguard", ExitID: 7}

	c.matchesAndApply("wg:peer-1", decision)
	c.invalidate("wg:peer-1")

	// After invalidation, the same decision must be treated as new again.
	if got := c.matchesAndApply("wg:peer-1", decision); got != false {
		t.Errorf("expected false after invalidate cleared the cache entry, got %v", got)
	}
}

func TestP2OverRoutStatInvalidate_UnknownKeyIsNoOp(t *testing.T) {
	c := newOverlayAppliedState()
	// Deleting a key that was never stored must not panic.
	c.invalidate("wg:does-not-exist")
}

func TestP2OverRoutStatInvalidateForAgent_EmptyAgentIDReturnsZero(t *testing.T) {
	c := newOverlayAppliedState()
	if got := c.InvalidateForAgent(""); got != 0 {
		t.Errorf("expected 0 dropped for empty agentID, got %d", got)
	}
}

func TestP2OverRoutStatInvalidateForAgent_DropsMatchingEntriesOnly(t *testing.T) {
	c := newOverlayAppliedState()
	c.matchesAndApply("wg:peer-1", appliedRoutingDecision{AgentID: "agent-1", ExitProtocol: "wireguard", ExitID: 1})
	c.matchesAndApply("wg:peer-2", appliedRoutingDecision{AgentID: "agent-2", ExitProtocol: "wireguard", ExitID: 2})
	c.matchesAndApply("wg:peer-3", appliedRoutingDecision{AgentID: "agent-1", ExitProtocol: "wireguard", ExitID: 3})

	dropped := c.InvalidateForAgent("agent-1")
	if dropped != 2 {
		t.Errorf("expected 2 entries dropped for agent-1, got %d", dropped)
	}

	// agent-1 entries must now re-apply as new (false); agent-2's entry is untouched (true).
	if got := c.matchesAndApply("wg:peer-1", appliedRoutingDecision{AgentID: "agent-1", ExitProtocol: "wireguard", ExitID: 1}); got != false {
		t.Errorf("expected wg:peer-1 to have been invalidated, got matchesAndApply=%v", got)
	}
	if got := c.matchesAndApply("wg:peer-2", appliedRoutingDecision{AgentID: "agent-2", ExitProtocol: "wireguard", ExitID: 2}); got != true {
		t.Errorf("expected wg:peer-2 (different agent) to remain cached, got matchesAndApply=%v", got)
	}
}

func TestP2OverRoutStatInvalidateForAgent_LeavesLegacyEmptyAgentIDEntries(t *testing.T) {
	c := newOverlayAppliedState()
	// Legacy entry with no AgentID (pre-feature dispatch).
	c.matchesAndApply("wg:legacy", appliedRoutingDecision{ExitProtocol: "wireguard", ExitID: 1})

	dropped := c.InvalidateForAgent("agent-1")
	if dropped != 0 {
		t.Errorf("expected legacy (empty AgentID) entries to be left alone, got %d dropped", dropped)
	}

	// Still cached as before.
	if got := c.matchesAndApply("wg:legacy", appliedRoutingDecision{ExitProtocol: "wireguard", ExitID: 1}); got != true {
		t.Errorf("expected legacy entry to remain cached (unaffected by InvalidateForAgent), got %v", got)
	}
}
