package main

// Coverage tests for agent_manager.go (Phase F-202).
//
// Covers the early-return branches:
//   UnregisterAgent on missing ID -- map lookup fails, no-op.
//   SendCommandToAgent on missing ID -- returns ErrAgentNotFound.

import (
	"errors"
	"sync"
	"testing"
)

// CONTRACT PIN: UnregisterAgent on an unknown ID is a silent no-op.
// The function uses `if agent, exists := g.agents[...]` so missing
// keys take the false branch. Pin no-panic.
func TestUnregisterAgent_MissingIDNoOp(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
	}
	g.UnregisterAgent("never-registered") // must not panic
	if len(g.agents) != 0 {
		t.Errorf("map should stay empty, got %d entries", len(g.agents))
	}
}

// CONTRACT PIN: SendCommandToAgent returns ErrAgentNotFound when
// the target isn't in the agents map. The error is a named
// sentinel; callers compare via errors.Is.
func TestSendCommandToAgent_MissingIDReturnsErrAgentNotFound(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
	}
	err := g.SendCommandToAgent("ghost", map[string]interface{}{})
	if err == nil {
		t.Fatal("expected ErrAgentNotFound")
	}
	if !errors.Is(err, ErrAgentNotFound) {
		t.Errorf("expected sentinel ErrAgentNotFound, got %v", err)
	}
}
