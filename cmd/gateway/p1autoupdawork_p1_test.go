package main

import (
	"sync"
	"testing"
	"time"
)

func p1AutoUpdaWorkmkGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager:   newSQLMockDBManager(t),
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
	}
}

func TestP1AutoUpdaWorkNewAutoUpdateWorker(t *testing.T) {
	g := p1AutoUpdaWorkmkGateway(t)
	w := NewAutoUpdateWorker(g)
	if w == nil {
		t.Fatal("expected non-nil worker")
	}
	if w.gateway != g {
		t.Error("expected worker.gateway to reference the passed gateway")
	}
	if w.rolloutActive {
		t.Error("expected rolloutActive to be false initially")
	}
}

func TestP1AutoUpdaWorkCurrentIntervalSeconds(t *testing.T) {
	g := p1AutoUpdaWorkmkGateway(t)
	w := NewAutoUpdateWorker(g)

	// DB query will error (sqlmock has no expectations) -> falls back to default.
	interval := w.currentIntervalSeconds()
	if interval != 300 {
		t.Errorf("expected default interval 300, got %d", interval)
	}
}

func TestP1AutoUpdaWorkRunRolloutIfEnabled(t *testing.T) {
	g := p1AutoUpdaWorkmkGateway(t)
	w := NewAutoUpdateWorker(g)

	w.runRolloutIfEnabled("test-trigger")
	if w.rolloutActive {
		t.Error("expected rolloutActive to be reset to false after completion")
	}
}

func TestP1AutoUpdaWorkRunRolloutAlreadyActive(t *testing.T) {
	g := p1AutoUpdaWorkmkGateway(t)
	w := NewAutoUpdateWorker(g)
	w.mu.Lock()
	w.rolloutActive = true
	w.mu.Unlock()

	// Should log a debug message and return immediately without touching DB.
	w.runRolloutIfEnabled("second-trigger")

	w.mu.Lock()
	stillActive := w.rolloutActive
	w.mu.Unlock()
	if !stillActive {
		t.Error("expected rolloutActive to remain true since we set it manually and the call was a no-op")
	}
}

func TestP1AutoUpdaWorkClassifyEligibilitySameVersion(t *testing.T) {
	agent := &AgentConnection{ID: "p1autoupd-agent-same", Version: "1.2.3", BuildNumber: "10"}
	reason := classifyEligibility(agent, "1.2.3", "10", "pubkey-abc")
	if reason != "already at target version" {
		t.Errorf("expected 'already at target version', got %q", reason)
	}
}

func TestP1AutoUpdaWorkClassifyEligibilityNoPinnedPubkey(t *testing.T) {
	agent := &AgentConnection{ID: "p1autoupd-agent-nopin", Version: "1.0.0", BuildNumber: "1"}
	reason := classifyEligibility(agent, "2.0.0", "2", "pubkey-abc")
	if reason == "" {
		t.Fatal("expected a skip reason for missing pinned pubkey")
	}
}

func TestP1AutoUpdaWorkClassifyEligibilityPubkeyDrift(t *testing.T) {
	agent := &AgentConnection{
		ID:                          "p1autoupd-agent-drift",
		Version:                     "1.0.0",
		BuildNumber:                 "1",
		PinnedAgentSigningPubKeyHex: "old-pubkey",
	}
	reason := classifyEligibility(agent, "2.0.0", "2", "new-pubkey")
	if reason == "" {
		t.Fatal("expected a skip reason for pubkey drift")
	}
}

func TestP1AutoUpdaWorkClassifyEligibilityEligible(t *testing.T) {
	agent := &AgentConnection{
		ID:                          "p1autoupd-agent-eligible",
		Version:                     "1.0.0",
		BuildNumber:                 "1",
		PinnedAgentSigningPubKeyHex: "same-pubkey",
	}
	reason := classifyEligibility(agent, "2.0.0", "2", "same-pubkey")
	if reason != "" {
		t.Errorf("expected empty reason (eligible), got %q", reason)
	}
}

func TestP1AutoUpdaWorkClassifyEligibilityInFlight(t *testing.T) {
	agentID := "p1autoupd-agent-inflight"
	binaryUpdateStatesMu.Lock()
	binaryUpdateStates[agentID] = &agentBinaryUpdateState{
		AgentID:   agentID,
		State:     "downloading",
		StartedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	binaryUpdateStatesMu.Unlock()
	t.Cleanup(func() {
		binaryUpdateStatesMu.Lock()
		delete(binaryUpdateStates, agentID)
		binaryUpdateStatesMu.Unlock()
	})

	agent := &AgentConnection{
		ID:                          agentID,
		Version:                     "1.0.0",
		BuildNumber:                 "1",
		PinnedAgentSigningPubKeyHex: "pubkey",
	}
	reason := classifyEligibility(agent, "2.0.0", "2", "pubkey")
	if reason == "" {
		t.Fatal("expected an in-flight skip reason")
	}
}

func TestP1AutoUpdaWorkLastStateOfUnknown(t *testing.T) {
	state := lastStateOf("p1autoupd-agent-does-not-exist")
	if state != "<no-state>" {
		t.Errorf("expected '<no-state>' for unknown agent, got %q", state)
	}
}

func TestP1AutoUpdaWorkLastStateOfKnown(t *testing.T) {
	agentID := "p1autoupd-agent-known"
	binaryUpdateStatesMu.Lock()
	binaryUpdateStates[agentID] = &agentBinaryUpdateState{AgentID: agentID, State: "complete"}
	binaryUpdateStatesMu.Unlock()
	t.Cleanup(func() {
		binaryUpdateStatesMu.Lock()
		delete(binaryUpdateStates, agentID)
		binaryUpdateStatesMu.Unlock()
	})

	state := lastStateOf(agentID)
	if state != "complete" {
		t.Errorf("expected 'complete', got %q", state)
	}
}
