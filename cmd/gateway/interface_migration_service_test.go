package main

// Coverage tests for interface_migration_service.go (Phase F-169).
//
// Covers the constructor + pure validation gate:
//   NewMigrationService -- trivial constructor
//   validate            -- pre-execution checks (no DB, no agent
//                          lookup until the final connectivity test)
//
// The previewXxx / migrateXxx methods are large DB-and-WebSocket
// operations; they are exercised by integration tests.

import (
	"strings"
	"sync"
	"testing"
)

func TestNewMigrationService_WiresGateway(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	ms := NewMigrationService(g)
	if ms == nil {
		t.Fatal("service must not be nil")
	}
	if ms.gateway != g {
		t.Error("gateway dependency lost")
	}
}

// ============================================================================
// validate -- 6 branches
// ============================================================================

// CONTRACT PIN: missing source/target ID surfaces a single
// combined error. The handler maps this directly to a 400.
func TestMigrationValidate_RejectsEmptyAgentIDs(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}, agentsMutex: sync.RWMutex{}}
	ms := NewMigrationService(g)

	cases := []MigrationRequest{
		{SourceAgentID: "", TargetAgentID: "tgt", Protocol: "wireguard", Mode: "clone", InterfaceID: 1},
		{SourceAgentID: "src", TargetAgentID: "", Protocol: "wireguard", Mode: "clone", InterfaceID: 1},
	}
	for _, req := range cases {
		err := ms.validate(req)
		if err == nil || !strings.Contains(err.Error(), "are required") {
			t.Errorf("expected 'are required' error for %+v, got %v", req, err)
		}
	}
}

// CONTRACT PIN: source == target is rejected. Migrating an
// interface to itself would corrupt the DB; this is the
// load-bearing safety check.
func TestMigrationValidate_RejectsSourceEqualsTarget(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}, agentsMutex: sync.RWMutex{}}
	ms := NewMigrationService(g)
	err := ms.validate(MigrationRequest{
		SourceAgentID: "same", TargetAgentID: "same",
		Protocol: "wireguard", Mode: "clone", InterfaceID: 1,
	})
	if err == nil || !strings.Contains(err.Error(), "must be different") {
		t.Errorf("expected 'must be different' error, got %v", err)
	}
}

// CONTRACT PIN: only wireguard/openvpn/ipsec are supported. A new
// protocol added to the enum but not wired through everywhere
// would otherwise silently slip through.
func TestMigrationValidate_RejectsUnknownProtocol(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}, agentsMutex: sync.RWMutex{}}
	ms := NewMigrationService(g)
	err := ms.validate(MigrationRequest{
		SourceAgentID: "src", TargetAgentID: "tgt",
		Protocol: "shadowsocks", Mode: "clone", InterfaceID: 1,
	})
	if err == nil || !strings.Contains(err.Error(), "protocol must be") {
		t.Errorf("expected protocol error, got %v", err)
	}
}

func TestMigrationValidate_RejectsUnknownMode(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}, agentsMutex: sync.RWMutex{}}
	ms := NewMigrationService(g)
	err := ms.validate(MigrationRequest{
		SourceAgentID: "src", TargetAgentID: "tgt",
		Protocol: "wireguard", Mode: "delete", InterfaceID: 1,
	})
	if err == nil || !strings.Contains(err.Error(), "mode must be") {
		t.Errorf("expected mode error, got %v", err)
	}
}

func TestMigrationValidate_RejectsZeroInterfaceID(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}, agentsMutex: sync.RWMutex{}}
	ms := NewMigrationService(g)
	err := ms.validate(MigrationRequest{
		SourceAgentID: "src", TargetAgentID: "tgt",
		Protocol: "wireguard", Mode: "clone", InterfaceID: 0,
	})
	if err == nil || !strings.Contains(err.Error(), "interface_id is required") {
		t.Errorf("expected interface_id error, got %v", err)
	}
}

// CONTRACT PIN: validation finishes with a connectivity check on
// the target agent. A target that isn't connected MUST be flagged
// here -- attempting the migration would block waiting for WS
// commands to a non-existent agent.
func TestMigrationValidate_RejectsDisconnectedTarget(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents:      map[string]*AgentConnection{}, // empty: target not connected
		agentsMutex: sync.RWMutex{},
	}
	ms := NewMigrationService(g)
	err := ms.validate(MigrationRequest{
		SourceAgentID: "src", TargetAgentID: "tgt-missing",
		Protocol: "wireguard", Mode: "clone", InterfaceID: 1,
	})
	if err == nil || !strings.Contains(err.Error(), "is not connected") {
		t.Errorf("expected 'not connected' error, got %v", err)
	}
}

func TestMigrationValidate_HappyAllSupportedProtocolsAndModes(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents:      map[string]*AgentConnection{"src": {ID: "src"}, "tgt": {ID: "tgt"}},
		agentsMutex: sync.RWMutex{},
	}
	ms := NewMigrationService(g)
	for _, p := range []string{"wireguard", "openvpn", "ipsec"} {
		for _, m := range []string{"clone", "move"} {
			req := MigrationRequest{
				SourceAgentID: "src", TargetAgentID: "tgt",
				Protocol: p, Mode: m, InterfaceID: 1,
			}
			if err := ms.validate(req); err != nil {
				t.Errorf("protocol=%s mode=%s should pass: %v", p, m, err)
			}
		}
	}
}

// A move has to stop the interface on the source site, a clone does not.
func TestMigrationValidate_MoveNeedsTheSourceSite(t *testing.T) {
	t.Parallel()
	ms := NewMigrationService(&Gateway{agents: map[string]*AgentConnection{"tgt": {ID: "tgt"}}})
	req := MigrationRequest{SourceAgentID: "src", TargetAgentID: "tgt", Protocol: "wireguard", Mode: "move", InterfaceID: 1}
	if err := ms.validate(req); err == nil {
		t.Error("a move from an offline site must be refused")
	}
	req.Mode = "clone"
	if err := ms.validate(req); err != nil {
		t.Errorf("a clone does not need the source site: %v", err)
	}
}
