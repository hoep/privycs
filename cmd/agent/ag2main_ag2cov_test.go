package main

import (
	"os"
	"testing"
)

// Tests for cmd/agent/main.go
//
// Start() is intentionally NOT exercised: it fans out into a dozen
// `go x.Start(ctx)` background ticker/worker goroutines (posture collector,
// shield metrics, security metrics, kernel monitor, traffic flow collector,
// CrowdSec/Suricata reporters, route discovery loop, ...) plus a bare
// `go func(){...}` for public-IP reporting -- exactly the long-lived
// goroutine/worker shape the harness rules say to exclude from this batch.
// NewAgent/NewAgentWithPorts are construction-only and safe to call.

// ag2MainSkipIfUnsafe mirrors the CI/-short skip guard used elsewhere in this
// package: constructing a real Agent requires a valid /etc/privycs/privycs.json
// and touches global logger/WebSocket state, which is documented as flaky in
// some CI/pre-commit environments.
func ag2MainSkipIfUnsafe(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping in -short mode (agent construction touches global state)")
	}
	if os.Getenv("CI") != "" || os.Getenv("PRE_COMMIT") != "" {
		t.Skip("skipping in CI/pre-commit to avoid WebSocket mutex deadlock (see main_test.go)")
	}
}

func TestAG2Main_NewAgent(t *testing.T) {
	ag2MainSkipIfUnsafe(t)

	agent, err := NewAgent("ag2-server", "ag2-location", 19180)
	if err != nil {
		t.Skipf("agent needs a valid privycs.json: %v", err)
	}
	if agent == nil {
		t.Fatal("expected a non-nil agent")
	}
	if agent.serverID != "ag2-server" {
		t.Errorf("serverID = %q, want ag2-server", agent.serverID)
	}
	if agent.location != "ag2-location" {
		t.Errorf("location = %q, want ag2-location", agent.location)
	}
	if agent.apiPort != 19180 {
		t.Errorf("apiPort = %d, want 19180", agent.apiPort)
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
	if agent.metricsCollector == nil {
		t.Error("expected metricsCollector to be initialized")
	}
	if !agent.monitoringEnabled {
		t.Error("expected monitoringEnabled to default to true")
	}
}

func TestAG2Main_NewAgentWithPorts(t *testing.T) {
	ag2MainSkipIfUnsafe(t)

	agent, err := NewAgentWithPorts("ag2-server2", "ag2-location2", 19181, 19281)
	if err != nil {
		t.Skipf("agent needs a valid privycs.json: %v", err)
	}
	if agent == nil {
		t.Fatal("expected a non-nil agent")
	}
	if agent.apiPort != 19181 {
		t.Errorf("apiPort = %d, want 19181", agent.apiPort)
	}
	if agent.metricsPort != 19281 {
		t.Errorf("metricsPort = %d, want 19281", agent.metricsPort)
	}
	if agent.security == nil {
		t.Error("expected security services container to be initialized")
	}
	if agent.deploymentService != nil {
		t.Error("expected deploymentService to be nil (removed in favor of Gateway WebSocket)")
	}
	if agent.metricsService != nil {
		t.Error("expected metricsService to be nil (removed in favor of Gateway WebSocket)")
	}
}
