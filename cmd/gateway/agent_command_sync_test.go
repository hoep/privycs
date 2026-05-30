package main

// Coverage tests for agent_command_sync.go (Phase F-123).
//
// Covers the early-return error paths in:
//   SendCommandAndWait        -- "agent not connected" fast-fail
//   GenerateWireGuardKeypair  -- delegates to SendCommandAndWait,
//                                wraps the error.
//
// The successful WebSocket round-trip path requires a live agent
// connection and is exercised by integration tests.

import (
	"strings"
	"sync"
	"testing"
	"time"
)

// CONTRACT PIN: when no agent matches the requested ID, the function
// MUST return ("agent %s not connected") immediately -- no goroutine
// leak, no panic on a nil agent reference. This is the most common
// transient failure mode (agent restarting / network blip) and the
// caller relies on this exact wording to surface it in the admin UI.
func TestSendCommandAndWait_NoAgentReturnsClearError(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
	}
	got, err := g.SendCommandAndWait("agent-not-here", "noop", nil, 5*time.Second)
	if got != nil {
		t.Errorf("result must be nil on missing agent, got %+v", got)
	}
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "agent agent-not-here not connected") {
		t.Errorf("error wording is part of the contract, got %q", err.Error())
	}
}

// CONTRACT PIN: GenerateWireGuardKeypair must wrap the underlying
// SendCommandAndWait error with the prefix "failed to generate
// keypair:" so the UI can distinguish keygen failures from generic
// agent-command failures.
func TestGenerateWireGuardKeypair_PropagatesUnderlyingError(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
	}
	priv, pub, psk, err := g.GenerateWireGuardKeypair("missing-agent")
	if err == nil {
		t.Fatal("expected an error from missing agent")
	}
	if priv != "" || pub != "" || psk != "" {
		t.Errorf("all return values must be zero on error: priv=%q pub=%q psk=%q",
			priv, pub, psk)
	}
	if !strings.Contains(err.Error(), "failed to generate keypair") {
		t.Errorf("error must be prefixed with 'failed to generate keypair', got %q", err.Error())
	}
}
