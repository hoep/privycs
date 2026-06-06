package main

// Coverage tests for pure helpers in system_agent_manager.go
// (Phase F-186).
//
// Bundle:
//   GetDeploymentMode            -- map iteration; "unknown" fallback
//   handleLocalSuricataConfig    -- TODO stub returning nil
//
// escapeYAMLString + generateWhitelistParserYAML moved to
// internal/gateway/services; their contract pins live in
// whitelist_parser_yaml_service_test.go.

import (
	"sync"
	"testing"
)

// ============================================================================
// GetDeploymentMode
// ============================================================================

func TestGetDeploymentMode_NoSystemAgentReturnsUnknown(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
	}
	sam := NewSystemAgentManager(g)
	if got := sam.GetDeploymentMode(); got != "unknown" {
		t.Errorf("want 'unknown', got %q", got)
	}
}

func TestGetDeploymentMode_ReturnsSystemAgentMode(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents: map[string]*AgentConnection{
			"a-1": {ID: "a-1", IsSystemAgent: true, DeploymentMode: "hybrid"},
		},
		agentsMutex: sync.RWMutex{},
	}
	sam := NewSystemAgentManager(g)
	if got := sam.GetDeploymentMode(); got != "hybrid" {
		t.Errorf("got %q want hybrid", got)
	}
}

// ============================================================================
// handleLocalSuricataConfig -- TODO stub
// ============================================================================

// CONTRACT PIN: the stub returns nil. Pin this so when the real
// implementation lands, the pin breaks and forces a test update.
func TestHandleLocalSuricataConfig_StubReturnsNil(t *testing.T) {
	t.Parallel()
	sam := NewSystemAgentManager(&Gateway{})
	if err := sam.handleLocalSuricataConfig("a-1", nil); err != nil {
		t.Errorf("stub must return nil, got %v", err)
	}
}
