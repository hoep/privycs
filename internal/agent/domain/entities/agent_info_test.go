package entities

import (
	"testing"
	"time"
)

func TestNewAgentInfo(t *testing.T) {
	version := "1.0.0"

	agent, err := NewAgentInfo(version)
	if err != nil {
		t.Fatalf("NewAgentInfo failed: %v", err)
	}

	if agent == nil {
		t.Fatal("NewAgentInfo returned nil")
	}

	if agent.Version != version {
		t.Errorf("Expected version %s, got %s", version, agent.Version)
	}

	if agent.Status != AgentStatusStarting {
		t.Errorf("Expected status %s, got %s", AgentStatusStarting, agent.Status)
	}

	if agent.ID == "" {
		t.Error("Expected agent ID to be set")
	}

	if agent.Hostname == "" {
		t.Error("Expected hostname to be set")
	}
}

func TestAgentInfoUpdateStatus(t *testing.T) {
	agent, _ := NewAgentInfo("1.0.0")
	oldLastSeen := agent.LastSeen

	time.Sleep(time.Millisecond) // Ensure time difference

	agent.UpdateStatus(AgentStatusConnected)

	if agent.Status != AgentStatusConnected {
		t.Errorf("Expected status %s, got %s", AgentStatusConnected, agent.Status)
	}

	if !agent.LastSeen.After(oldLastSeen) {
		t.Error("Expected LastSeen to be updated")
	}
}

func TestAgentInfoCapabilities(t *testing.T) {
	agent, _ := NewAgentInfo("1.0.0")

	// Test HasCapability
	if !agent.HasCapability("wireguard") {
		t.Error("Expected agent to have wireguard capability")
	}

	if agent.HasCapability("nonexistent") {
		t.Error("Expected agent to not have nonexistent capability")
	}

	// Test AddCapability
	newCap := Capability{
		Name:        "test",
		Version:     "1.0.0",
		Description: "Test capability",
		Enabled:     true,
	}
	agent.AddCapability(newCap)

	if !agent.HasCapability("test") {
		t.Error("Expected agent to have test capability after adding")
	}

	// Test RemoveCapability
	agent.RemoveCapability("test")
	if agent.HasCapability("test") {
		t.Error("Expected agent to not have test capability after removal")
	}
}

func TestAgentInfoValidation(t *testing.T) {
	agent, _ := NewAgentInfo("1.0.0")

	if err := agent.Validate(); err != nil {
		t.Errorf("Expected validation to pass, got error: %v", err)
	}

	// Test validation failure
	agent.ID = ""
	if err := agent.Validate(); err == nil {
		t.Error("Expected validation to fail for empty ID")
	}
}

func TestAgentInfoHealthCheck(t *testing.T) {
	agent, _ := NewAgentInfo("1.0.0")
	agent.UpdateStatus(AgentStatusConnected)

	maxAge := 1 * time.Hour
	if !agent.IsHealthy(maxAge) {
		t.Error("Expected agent to be healthy")
	}

	agent.UpdateStatus(AgentStatusError)
	if agent.IsHealthy(maxAge) {
		t.Error("Expected agent to be unhealthy with error status")
	}
}
