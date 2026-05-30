package main

// Coverage tests for system_agent_manager.go (Phase F-131).
//
// Covers the agent-detection state machine:
//   NewSystemAgentManager      -- trivial constructor
//   findLocalAgent             -- hostname/location matching
//   markAsSystemAgent          -- flips flags + side-effect broadcast
//   createVirtualSystemAgent   -- registers the "privycs-system" stub
//   IsSystemAgent              -- map lookup + flag read
//   IsLocalAgent               -- IsSystemAgent OR deployment-mode check
//   GetSystemAgentID           -- iterates map for the system agent

import (
	"sync"
	"testing"
)

// newSAMGateway returns a Gateway with the minimum fields the manager
// touches (agents map + mutex + broadcast plumbing safe with nil maps).
// dbManager stays nil because broadcastServerCount guards on
// g.dbManager != nil before touching the DB.
func newSAMGateway() *Gateway {
	return &Gateway{
		agents:         map[string]*AgentConnection{},
		agentsMutex:    sync.RWMutex{},
		browserClients: map[*BrowserClient]bool{},
	}
}

// ============================================================================
// NewSystemAgentManager
// ============================================================================

func TestNewSystemAgentManager_Construction(t *testing.T) {
	t.Parallel()
	g := newSAMGateway()
	sam := NewSystemAgentManager(g)
	if sam == nil {
		t.Fatal("manager must not be nil")
	}
	if sam.gateway != g {
		t.Error("gateway dependency lost")
	}
}

// ============================================================================
// findLocalAgent
// ============================================================================

// CONTRACT PIN: matches by EITHER Hostname OR Location. Earlier
// agents only carried Location (legacy); newer agents carry both.
// Both must be tried so a fleet straddling both representations
// works.
func TestFindLocalAgent_MatchesByLocation(t *testing.T) {
	t.Parallel()
	g := newSAMGateway()
	g.agents["a-1"] = &AgentConnection{ID: "a-1", Location: "host-1", Hostname: ""}
	sam := NewSystemAgentManager(g)

	got := sam.findLocalAgent("host-1")
	if got == nil || got.ID != "a-1" {
		t.Errorf("expected to find a-1, got %+v", got)
	}
}

func TestFindLocalAgent_MatchesByHostname(t *testing.T) {
	t.Parallel()
	g := newSAMGateway()
	g.agents["a-1"] = &AgentConnection{ID: "a-1", Location: "", Hostname: "host-1"}
	sam := NewSystemAgentManager(g)

	if got := sam.findLocalAgent("host-1"); got == nil {
		t.Error("expected to find agent by Hostname")
	}
}

func TestFindLocalAgent_NoMatchReturnsNil(t *testing.T) {
	t.Parallel()
	g := newSAMGateway()
	g.agents["a-1"] = &AgentConnection{ID: "a-1", Location: "other", Hostname: "elsewhere"}
	sam := NewSystemAgentManager(g)

	if got := sam.findLocalAgent("host-1"); got != nil {
		t.Errorf("expected nil for non-matching hostname, got %+v", got)
	}
}

// ============================================================================
// markAsSystemAgent
// ============================================================================

// CONTRACT PIN: marks IsSystemAgent=true AND sets DeploymentMode to
// "hybrid". The downstream IsLocalAgent check treats "hybrid" as a
// trigger for local-execution paths; without this assignment, every
// post-discovery call would still route through the remote-WS code
// path even when the agent runs on the gateway host.
func TestMarkAsSystemAgent_FlipsFlagsAndMode(t *testing.T) {
	t.Parallel()
	g := newSAMGateway()
	agent := &AgentConnection{ID: "a-1", Location: "host-1"}
	g.agents["a-1"] = agent
	sam := NewSystemAgentManager(g)

	sam.markAsSystemAgent(agent)

	if !agent.IsSystemAgent {
		t.Error("IsSystemAgent must be true after marking")
	}
	if agent.DeploymentMode != "hybrid" {
		t.Errorf("DeploymentMode: got %q want hybrid", agent.DeploymentMode)
	}
	if agent.Hostname != "host-1" {
		t.Errorf("Hostname: got %q want host-1 (copied from Location)", agent.Hostname)
	}
}

// ============================================================================
// createVirtualSystemAgent
// ============================================================================

// CONTRACT PIN: creates an agent with the magic ID "privycs-system".
// Several downstream paths look this string up directly (it's a
// public contract with the agent-discovery code); a rename would
// silently break local-execution dispatch.
func TestCreateVirtualSystemAgent_RegistersWithMagicID(t *testing.T) {
	t.Parallel()
	g := newSAMGateway()
	sam := NewSystemAgentManager(g)

	if err := sam.createVirtualSystemAgent("local-host"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}

	got, ok := g.agents["privycs-system"]
	if !ok {
		t.Fatal("virtual agent must be registered under the 'privycs-system' ID")
	}
	if !got.IsSystemAgent {
		t.Error("virtual agent must be flagged IsSystemAgent=true")
	}
	if got.DeploymentMode != "local" {
		t.Errorf("DeploymentMode: got %q want local", got.DeploymentMode)
	}
	if !got.Authenticated {
		t.Error("virtual agent must be pre-authenticated (no WS handshake)")
	}
	if got.Hostname != "local-host" {
		t.Errorf("Hostname: got %q want local-host", got.Hostname)
	}
}

// ============================================================================
// IsSystemAgent / IsLocalAgent / GetSystemAgentID
// ============================================================================

func TestIsSystemAgent_MissingAgentReturnsFalse(t *testing.T) {
	t.Parallel()
	g := newSAMGateway()
	sam := NewSystemAgentManager(g)
	if sam.IsSystemAgent("ghost") {
		t.Error("missing agent must return false")
	}
}

func TestIsSystemAgent_FlaggedAgentReturnsTrue(t *testing.T) {
	t.Parallel()
	g := newSAMGateway()
	g.agents["a-1"] = &AgentConnection{ID: "a-1", IsSystemAgent: true}
	g.agents["a-2"] = &AgentConnection{ID: "a-2", IsSystemAgent: false}
	sam := NewSystemAgentManager(g)
	if !sam.IsSystemAgent("a-1") {
		t.Error("a-1 should be system")
	}
	if sam.IsSystemAgent("a-2") {
		t.Error("a-2 should NOT be system")
	}
}

// CONTRACT PIN: IsLocalAgent is true when ANY of three conditions
// hold (IsSystemAgent flag, deployment "local", deployment "hybrid").
// All three paths must remain wired up; dropping any one would
// route operations to a remote WS code path that doesn't exist for
// gateway-side agents.
func TestIsLocalAgent_AllThreeTriggers(t *testing.T) {
	t.Parallel()
	g := newSAMGateway()
	g.agents["sys"] = &AgentConnection{ID: "sys", IsSystemAgent: true}
	g.agents["local"] = &AgentConnection{ID: "local", DeploymentMode: "local"}
	g.agents["hybrid"] = &AgentConnection{ID: "hybrid", DeploymentMode: "hybrid"}
	g.agents["remote"] = &AgentConnection{ID: "remote", DeploymentMode: "remote"}
	sam := NewSystemAgentManager(g)

	for _, id := range []string{"sys", "local", "hybrid"} {
		if !sam.IsLocalAgent(id) {
			t.Errorf("%s should be local", id)
		}
	}
	if sam.IsLocalAgent("remote") {
		t.Error("remote should NOT be local")
	}
	if sam.IsLocalAgent("missing") {
		t.Error("missing agent must be NOT local (else nil-deref)")
	}
}

func TestGetSystemAgentID_FindsSystemAgent(t *testing.T) {
	t.Parallel()
	g := newSAMGateway()
	g.agents["a-1"] = &AgentConnection{ID: "a-1"}
	g.agents["sys"] = &AgentConnection{ID: "sys", IsSystemAgent: true}
	g.agents["a-2"] = &AgentConnection{ID: "a-2"}
	sam := NewSystemAgentManager(g)

	if got := sam.GetSystemAgentID(); got != "sys" {
		t.Errorf("want sys, got %q", got)
	}
}

func TestGetSystemAgentID_NoSystemAgentReturnsEmpty(t *testing.T) {
	t.Parallel()
	g := newSAMGateway()
	g.agents["a-1"] = &AgentConnection{ID: "a-1"}
	sam := NewSystemAgentManager(g)

	if got := sam.GetSystemAgentID(); got != "" {
		t.Errorf("want empty string, got %q", got)
	}
}
