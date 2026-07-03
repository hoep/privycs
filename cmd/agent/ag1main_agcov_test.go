package main

import (
	"os"
	"testing"
)

// ---------------------------------------------------------------------------
// NewAgent / NewAgentWithPorts -- construction only (no agent.Start() call).
//
// These mirror the CI/-short skip guard already established in
// TestNewAgent/TestAgent_Start (main_test.go): constructing (and especially
// starting) a real Agent has a documented deadlock risk against the global
// logger / WebSocket mutex in some environments, and requires a valid
// /etc/privycs/privycs.json to succeed at all. We keep the same guard here
// rather than relaxing it.
//
// Start() itself is intentionally NOT exercised in this file: it fans out
// into a dozen `go x.Start(ctx)` background ticker/worker goroutines
// (posture collector, shield metrics, security metrics, kernel monitor,
// traffic flow collector, ...), which is exactly the ".Start() ticker/worker"
// shape the harness rules say to exclude from this batch.
// ---------------------------------------------------------------------------

func ag1MainSkipIfUnsafe(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A; deadlocks on global logger / WS mutex")
	}
	if os.Getenv("CI") != "" || os.Getenv("PRE_COMMIT") != "" {
		t.Skip("skipping in CI/pre-commit to avoid WebSocket mutex deadlock (see main_test.go)")
	}
}

func TestAG1MainNewAgent(t *testing.T) {
	ag1MainSkipIfUnsafe(t)

	agent, err := NewAgent("ag1-server", "ag1-location", 18180)
	if err != nil {
		t.Skipf("agent needs a valid privycs.json: %v", err)
	}
	if agent == nil {
		t.Fatal("expected a non-nil agent")
	}
	if agent.serverID != "ag1-server" {
		t.Errorf("serverID = %q, want ag1-server", agent.serverID)
	}
	if agent.location != "ag1-location" {
		t.Errorf("location = %q, want ag1-location", agent.location)
	}
	if agent.apiPort != 18180 {
		t.Errorf("apiPort = %d, want 18180", agent.apiPort)
	}
	if agent.metricsPort != 8081 {
		t.Errorf("metricsPort = %d, want default 8081", agent.metricsPort)
	}
	if agent.wsAgent == nil {
		t.Error("expected wsAgent to be initialized")
	}
	if agent.vpnManager == nil {
		t.Error("expected vpnManager to be initialized")
	}
}

func TestAG1MainNewAgentWithPorts(t *testing.T) {
	ag1MainSkipIfUnsafe(t)

	agent, err := NewAgentWithPorts("ag1-server2", "ag1-location2", 18181, 18281)
	if err != nil {
		t.Skipf("agent needs a valid privycs.json: %v", err)
	}
	if agent == nil {
		t.Fatal("expected a non-nil agent")
	}
	if agent.apiPort != 18181 {
		t.Errorf("apiPort = %d, want 18181", agent.apiPort)
	}
	if agent.metricsPort != 18281 {
		t.Errorf("metricsPort = %d, want 18281", agent.metricsPort)
	}
	if !agent.monitoringEnabled {
		t.Error("expected monitoringEnabled to default to true")
	}
	if agent.security == nil {
		t.Error("expected security services container to be initialized")
	}
}
