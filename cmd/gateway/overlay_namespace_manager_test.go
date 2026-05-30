package main

// Coverage tests for overlay_namespace_manager.go (Phase F-159).
//
// Covers:
//   NewOverlayNamespaceManager -- constructor wires four sub-services
//   sendAgentCommand           -- the "gateway not initialized" guard
//
// The sub-service constructors (NewWireGuardConfigGenerator,
// NewPolicyRoutingManager, NewOverlaySubnetAllocator) are each
// trivial stores-by-reference and pass-through their getDB callback.
// We rely on them not invoking the callback at construction.

import (
	"context"
	"database/sql"
	"strings"
	"testing"
)

func TestNewOverlayNamespaceManager_WiresAllSubservices(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	called := false
	getDB := func() *sql.DB {
		called = true
		return nil
	}
	m := NewOverlayNamespaceManager(getDB, g)
	if m == nil {
		t.Fatal("manager must not be nil")
	}
	if m.gateway != g {
		t.Error("gateway dependency lost")
	}
	if m.configGenerator == nil {
		t.Error("configGenerator not constructed")
	}
	if m.policyRouter == nil {
		t.Error("policyRouter not constructed")
	}
	if m.subnetAllocator == nil {
		t.Error("subnetAllocator not constructed")
	}
	// CONTRACT PIN: none of the sub-constructors may invoke getDB
	// eagerly. They store the callback for lazy-dial behaviour --
	// otherwise the manager couldn't be wired before the connection
	// pool finishes its rotation handshake.
	if called {
		t.Error("getDB callback was invoked at construction time")
	}
}

// CONTRACT PIN: sendAgentCommand returns a clear "gateway not
// initialized" error when called before the manager is wired into
// a real Gateway. This is a bootstrap-order safeguard so the error
// message points to the misconfiguration rather than a nil deref.
func TestSendAgentCommand_NoGatewayReturnsClearError(t *testing.T) {
	t.Parallel()
	// Construct with a nil gateway to hit the guard.
	m := &OverlayNamespaceManager{gateway: nil}
	got, err := m.sendAgentCommand(context.Background(), "agent-1", "noop", nil)
	if got != nil {
		t.Errorf("result must be nil on error, got %+v", got)
	}
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "gateway not initialized") {
		t.Errorf("error wording is part of contract, got %q", err.Error())
	}
}
