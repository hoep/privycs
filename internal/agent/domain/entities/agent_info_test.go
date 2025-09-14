package entities

import (
	"os"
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

// This function is replaced by TestAgentInfo_ValidationExtended above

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

	// Test disconnected status
	agent.UpdateStatus(AgentStatusDisconnected)
	if agent.IsHealthy(maxAge) {
		t.Error("Expected agent to be unhealthy with disconnected status")
	}

	// Test old timestamp
	agent.UpdateStatus(AgentStatusConnected)
	agent.LastSeen = time.Now().UTC().Add(-2 * time.Hour)
	if agent.IsHealthy(maxAge) {
		t.Error("Expected agent to be unhealthy with old timestamp")
	}
}

// Test UpdateLastSeen function
func TestAgentInfo_UpdateLastSeen(t *testing.T) {
	agent, _ := NewAgentInfo("1.0.0")
	oldLastSeen := agent.LastSeen

	time.Sleep(time.Millisecond)
	agent.UpdateLastSeen()

	if !agent.LastSeen.After(oldLastSeen) {
		t.Error("Expected LastSeen to be updated")
	}
}

// Test SetMetadata and GetMetadata functions
func TestAgentInfo_MetadataOperations(t *testing.T) {
	agent, _ := NewAgentInfo("1.0.0")
	oldLastSeen := agent.LastSeen

	// Test SetMetadata updates LastSeen
	time.Sleep(time.Millisecond)
	agent.SetMetadata("key1", "value1")

	if !agent.LastSeen.After(oldLastSeen) {
		t.Error("Expected LastSeen to be updated after SetMetadata")
	}

	// Test GetMetadata with existing key
	value, exists := agent.GetMetadata("key1")
	if !exists {
		t.Error("Expected metadata key1 to exist")
	}
	if value != "value1" {
		t.Errorf("Expected metadata value 'value1', got %v", value)
	}

	// Test GetMetadata with non-existing key
	value, exists = agent.GetMetadata("nonexistent")
	if exists {
		t.Error("Expected metadata key 'nonexistent' to not exist")
	}
	if value != nil {
		t.Errorf("Expected nil value for non-existing key, got %v", value)
	}

	// Test SetMetadata with different data types
	agent.SetMetadata("integer", 42)
	agent.SetMetadata("boolean", true)
	agent.SetMetadata("float", 3.14)

	intValue, _ := agent.GetMetadata("integer")
	if intValue != 42 {
		t.Errorf("Expected integer metadata 42, got %v", intValue)
	}

	boolValue, _ := agent.GetMetadata("boolean")
	if boolValue != true {
		t.Errorf("Expected boolean metadata true, got %v", boolValue)
	}

	floatValue, _ := agent.GetMetadata("float")
	if floatValue != 3.14 {
		t.Errorf("Expected float metadata 3.14, got %v", floatValue)
	}
}

// Test SetTag and GetTag functions
func TestAgentInfo_TagOperations(t *testing.T) {
	agent, _ := NewAgentInfo("1.0.0")
	oldLastSeen := agent.LastSeen

	// Test SetTag updates LastSeen
	time.Sleep(time.Millisecond)
	agent.SetTag("environment", "test")

	if !agent.LastSeen.After(oldLastSeen) {
		t.Error("Expected LastSeen to be updated after SetTag")
	}

	// Test GetTag with existing tag
	value, exists := agent.GetTag("environment")
	if !exists {
		t.Error("Expected tag 'environment' to exist")
	}
	if value != "test" {
		t.Errorf("Expected tag value 'test', got %s", value)
	}

	// Test GetTag with non-existing tag
	value, exists = agent.GetTag("nonexistent")
	if exists {
		t.Error("Expected tag 'nonexistent' to not exist")
	}
	if value != "" {
		t.Errorf("Expected empty value for non-existing tag, got %s", value)
	}

	// Test multiple tags
	agent.SetTag("region", "us-east-1")
	agent.SetTag("datacenter", "dc1")

	regionValue, exists := agent.GetTag("region")
	if !exists || regionValue != "us-east-1" {
		t.Errorf("Expected region tag 'us-east-1', got %s (exists: %v)", regionValue, exists)
	}

	dcValue, exists := agent.GetTag("datacenter")
	if !exists || dcValue != "dc1" {
		t.Errorf("Expected datacenter tag 'dc1', got %s (exists: %v)", dcValue, exists)
	}
}

// Test GetUptime function
func TestAgentInfo_GetUptime(t *testing.T) {
	agent, _ := NewAgentInfo("1.0.0")

	// Adjust started time to test uptime calculation
	agent.StartedAt = time.Now().UTC().Add(-5 * time.Minute)

	uptime := agent.GetUptime()
	if uptime < 4*time.Minute || uptime > 6*time.Minute {
		t.Errorf("Expected uptime around 5 minutes, got %v", uptime)
	}

	// Test with very recent start time
	agent.StartedAt = time.Now().UTC().Add(-time.Second)
	uptime = agent.GetUptime()
	if uptime < 0 || uptime > 2*time.Second {
		t.Errorf("Expected uptime around 1 second, got %v", uptime)
	}
}

// Test ToRegistrationPayload function
func TestAgentInfo_ToRegistrationPayload(t *testing.T) {
	agent, _ := NewAgentInfo("1.0.0")

	// Add some metadata and tags for comprehensive testing
	agent.SetMetadata("test_key", "test_value")
	agent.SetTag("environment", "test")

	payload := agent.ToRegistrationPayload()

	// Verify required fields are present
	expectedFields := []string{"id", "hostname", "version", "capabilities", "metadata", "tags", "environment", "started_at"}
	for _, field := range expectedFields {
		if _, exists := payload[field]; !exists {
			t.Errorf("Expected field %s to be present in payload", field)
		}
	}

	// Verify field values
	if payload["id"] != string(agent.ID) {
		t.Errorf("Expected ID %s, got %v", agent.ID, payload["id"])
	}

	if payload["hostname"] != agent.Hostname {
		t.Errorf("Expected hostname %s, got %v", agent.Hostname, payload["hostname"])
	}

	if payload["version"] != agent.Version {
		t.Errorf("Expected version %s, got %v", agent.Version, payload["version"])
	}

	if payload["environment"] != agent.Environment {
		t.Errorf("Expected environment %s, got %v", agent.Environment, payload["environment"])
	}

	// Verify capabilities are included
	caps, ok := payload["capabilities"].([]Capability)
	if !ok {
		t.Error("Expected capabilities to be []Capability type")
	} else if len(caps) != len(agent.Capabilities) {
		t.Errorf("Expected %d capabilities, got %d", len(agent.Capabilities), len(caps))
	}

	// Verify metadata is included
	metadata, ok := payload["metadata"].(map[string]interface{})
	if !ok {
		t.Error("Expected metadata to be map[string]interface{} type")
	} else if len(metadata) != len(agent.Metadata) {
		t.Errorf("Expected %d metadata items, got %d", len(agent.Metadata), len(metadata))
	}

	// Verify tags are included
	tags, ok := payload["tags"].(map[string]string)
	if !ok {
		t.Error("Expected tags to be map[string]string type")
	} else if len(tags) != len(agent.Tags) {
		t.Errorf("Expected %d tags, got %d", len(agent.Tags), len(tags))
	}

	// Verify started_at timestamp
	startedAt, ok := payload["started_at"].(time.Time)
	if !ok {
		t.Error("Expected started_at to be time.Time type")
	} else if !startedAt.Equal(agent.StartedAt) {
		t.Errorf("Expected started_at %v, got %v", agent.StartedAt, startedAt)
	}
}

// Test comprehensive validation scenarios
func TestAgentInfo_ValidationExtended(t *testing.T) {
	agent, _ := NewAgentInfo("1.0.0")

	// Test valid agent
	if err := agent.Validate(); err != nil {
		t.Errorf("Expected validation to pass for valid agent, got error: %v", err)
	}

	// Test empty hostname validation
	agent.Hostname = ""
	if err := agent.Validate(); err == nil {
		t.Error("Expected validation to fail for empty hostname")
	} else if err.Error() != "hostname cannot be empty" {
		t.Errorf("Expected hostname validation error, got: %v", err)
	}

	// Reset and test empty version validation
	agent, _ = NewAgentInfo("1.0.0")
	agent.Version = ""
	if err := agent.Validate(); err == nil {
		t.Error("Expected validation to fail for empty version")
	} else if err.Error() != "version cannot be empty" {
		t.Errorf("Expected version validation error, got: %v", err)
	}
}

// Test AddCapability edge cases
func TestAgentInfo_AddCapabilityEdgeCases(t *testing.T) {
	agent, _ := NewAgentInfo("1.0.0")
	initialCount := len(agent.Capabilities)

	// Test adding new capability
	newCap := Capability{
		Name:        "test-new",
		Version:     "2.0.0",
		Description: "Test new capability",
		Enabled:     true,
	}
	agent.AddCapability(newCap)

	if len(agent.Capabilities) != initialCount+1 {
		t.Errorf("Expected %d capabilities after adding new one, got %d", initialCount+1, len(agent.Capabilities))
	}

	// Verify the new capability is present and enabled
	if !agent.HasCapability("test-new") {
		t.Error("Expected agent to have new test-new capability")
	}

	// Test updating existing capability (should replace, not add)
	updatedCap := Capability{
		Name:        "wireguard", // This already exists
		Version:     "2.0.0",
		Description: "Updated WireGuard capability",
		Enabled:     false, // Disable it
	}
	agent.AddCapability(updatedCap)

	// Should still have same number of capabilities (replacement, not addition)
	if len(agent.Capabilities) != initialCount+1 {
		t.Errorf("Expected %d capabilities after updating existing one, got %d", initialCount+1, len(agent.Capabilities))
	}

	// Should not have wireguard capability anymore since it's disabled
	if agent.HasCapability("wireguard") {
		t.Error("Expected agent to not have wireguard capability after disabling")
	}

	// Verify the updated capability details
	for _, cap := range agent.Capabilities {
		if cap.Name == "wireguard" {
			if cap.Version != "2.0.0" {
				t.Errorf("Expected updated wireguard version 2.0.0, got %s", cap.Version)
			}
			if cap.Description != "Updated WireGuard capability" {
				t.Errorf("Expected updated description, got %s", cap.Description)
			}
			if cap.Enabled != false {
				t.Errorf("Expected wireguard to be disabled, got enabled=%v", cap.Enabled)
			}
			break
		}
	}
}

// Test NewAgentInfo error handling
func TestNewAgentInfo_ErrorHandling(t *testing.T) {
	// This test is tricky because we can't easily force os.Hostname() to fail
	// But we can test the successful case more thoroughly
	agent, err := NewAgentInfo("test-version-123")
	if err != nil {
		t.Fatalf("NewAgentInfo failed: %v", err)
	}

	if agent == nil {
		t.Fatal("Expected non-nil agent")
	}

	// Verify all fields are properly initialized
	if agent.Version != "test-version-123" {
		t.Errorf("Expected version 'test-version-123', got %s", agent.Version)
	}

	if agent.Status != AgentStatusStarting {
		t.Errorf("Expected status %s, got %s", AgentStatusStarting, agent.Status)
	}

	if agent.Environment != "production" {
		t.Errorf("Expected environment 'production', got %s", agent.Environment)
	}

	if agent.Metadata == nil {
		t.Error("Expected metadata map to be initialized")
	}

	if agent.Tags == nil {
		t.Error("Expected tags map to be initialized")
	}

	if len(agent.Capabilities) == 0 {
		t.Error("Expected default capabilities to be set")
	}

	// Verify default capabilities
	expectedCaps := []string{"wireguard", "iptables", "metrics", "systemd"}
	for _, expectedCap := range expectedCaps {
		if !agent.HasCapability(expectedCap) {
			t.Errorf("Expected agent to have default capability: %s", expectedCap)
		}
	}

	// Verify ID matches hostname
	hostname, _ := os.Hostname()
	if string(agent.ID) != hostname {
		t.Errorf("Expected agent ID to match hostname %s, got %s", hostname, agent.ID)
	}

	if agent.Hostname != hostname {
		t.Errorf("Expected agent hostname to match %s, got %s", hostname, agent.Hostname)
	}

	// Verify timestamps are recent and make sense
	now := time.Now().UTC()
	if agent.StartedAt.After(now) {
		t.Error("Expected StartedAt to be in the past or now")
	}

	if agent.LastSeen.After(now) {
		t.Error("Expected LastSeen to be in the past or now")
	}

	if !agent.StartedAt.Equal(agent.LastSeen) {
		t.Error("Expected StartedAt and LastSeen to be equal for new agent")
	}
}

// Test Capability struct edge cases
func TestCapability_EdgeCases(t *testing.T) {
	// Test capability with various states
	cap := Capability{
		Name:        "test-capability",
		Version:     "1.0.0",
		Description: "Test capability for edge case testing",
		Enabled:     false, // Disabled capability
	}

	// Create agent and add disabled capability
	agent, _ := NewAgentInfo("1.0.0")
	agent.AddCapability(cap)

	// Should not have the capability since it's disabled
	if agent.HasCapability("test-capability") {
		t.Error("Expected agent to not have disabled capability")
	}

	// Enable the capability
	cap.Enabled = true
	agent.AddCapability(cap)

	// Should now have the capability
	if !agent.HasCapability("test-capability") {
		t.Error("Expected agent to have enabled capability")
	}

	// Test empty capability name
	emptyCap := Capability{
		Name:        "",
		Version:     "1.0.0",
		Description: "Empty name capability",
		Enabled:     true,
	}
	agent.AddCapability(emptyCap)

	// Should have capability with empty name since it was added and is enabled
	if !agent.HasCapability("") {
		t.Error("Expected agent to have capability with empty name since it's enabled")
	}

	// However, the capability should still be in the list
	found := false
	for _, cap := range agent.Capabilities {
		if cap.Name == "" && cap.Description == "Empty name capability" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected empty-named capability to be stored in capabilities list")
	}
}

// Test AgentStatus constants and type safety
func TestAgentStatus_Constants(t *testing.T) {
	// Verify all status constants are properly defined
	statuses := []AgentStatus{
		AgentStatusStarting,
		AgentStatusConnected,
		AgentStatusDisconnected,
		AgentStatusError,
		AgentStatusStopping,
	}

	expectedValues := []string{"starting", "connected", "disconnected", "error", "stopping"}

	for i, status := range statuses {
		if string(status) != expectedValues[i] {
			t.Errorf("Expected status constant %d to be %s, got %s", i, expectedValues[i], string(status))
		}
	}

	// Test status transitions
	agent, _ := NewAgentInfo("1.0.0")
	for _, status := range statuses {
		agent.UpdateStatus(status)
		if agent.Status != status {
			t.Errorf("Expected status to be updated to %s, got %s", status, agent.Status)
		}
	}
}

// Test AgentID type safety
func TestAgentID_TypeSafety(t *testing.T) {
	// Test AgentID type conversion and usage
	testHostname := "test-host-123"
	agentID := AgentID(testHostname)

	if string(agentID) != testHostname {
		t.Errorf("Expected AgentID string conversion to be %s, got %s", testHostname, string(agentID))
	}

	// Test in agent context
	agent, _ := NewAgentInfo("1.0.0")
	agent.ID = agentID

	if string(agent.ID) != testHostname {
		t.Errorf("Expected agent ID to be %s, got %s", testHostname, string(agent.ID))
	}
}
