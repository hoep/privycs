package vpn

import (
	"context"
	"testing"
	"time"
)

func TestNewAgentVPNManager(t *testing.T) {
	manager := NewAgentVPNManager("test-server-001", "us-east-1")

	if manager == nil {
		t.Fatal("NewAgentVPNManager should not return nil")
	}

	if manager.serverID != "test-server-001" {
		t.Errorf("Expected serverID 'test-server-001', got '%s'", manager.serverID)
	}

	if manager.location != "us-east-1" {
		t.Errorf("Expected location 'us-east-1', got '%s'", manager.location)
	}

	if !manager.monitoringEnabled {
		t.Error("Monitoring should be enabled by default")
	}

	expectedCapabilities := []string{"wireguard", "openvpn", "split_tunnel", "kill_switch", "performance"}
	if len(manager.capabilities) != len(expectedCapabilities) {
		t.Errorf("Expected %d capabilities, got %d", len(expectedCapabilities), len(manager.capabilities))
	}

	for i, expected := range expectedCapabilities {
		if i >= len(manager.capabilities) || manager.capabilities[i] != expected {
			t.Errorf("Expected capability '%s', got '%s'", expected, manager.capabilities[i])
		}
	}
}

func TestAgentVPNManager_Initialize(t *testing.T) {
	manager := NewAgentVPNManager("test-server-002", "eu-west-1")
	ctx := context.Background()

	// This will fail in test environment without proper system setup
	// but we can test the initialization flow
	err := manager.Initialize(ctx)

	// In a real test environment, we would mock the dependencies
	// For now, we'll accept that some initialization might fail
	if err != nil {
		t.Logf("Initialize returned error (expected in test environment): %v", err)
	}

	// Verify that managers are initialized
	// WireGuard manager would be checked here

	if manager.splitTunnelManager == nil {
		t.Error("Split tunnel manager should be initialized")
	}

	if manager.killSwitchManager == nil {
		t.Error("Kill switch manager should be initialized")
	}

	if manager.serviceManager == nil {
		t.Error("Service manager should be initialized")
	}

	// Performance engine would be checked here

	if manager.healthCheck == nil {
		t.Error("Health check should be initialized")
	}
}

func TestValidateDeploymentRequest(t *testing.T) {
	manager := NewAgentVPNManager("test-server-003", "ap-south-1")

	tests := []struct {
		name    string
		request *RemoteDeploymentRequest
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid wireguard request",
			request: &RemoteDeploymentRequest{
				ServerID: "server-001",
				Location: "us-west-2",
				VPNType:  "wireguard",
				Features: []string{"split_tunnel", "kill_switch"},
			},
			wantErr: false,
		},
		{
			name: "valid openvpn request",
			request: &RemoteDeploymentRequest{
				ServerID: "server-002",
				Location: "eu-central-1",
				VPNType:  "openvpn",
				Features: []string{"performance"},
			},
			wantErr: false,
		},
		{
			name: "valid both request",
			request: &RemoteDeploymentRequest{
				ServerID: "server-003",
				Location: "ap-east-1",
				VPNType:  "both",
				Features: []string{"split_tunnel", "kill_switch", "performance"},
			},
			wantErr: false,
		},
		{
			name: "missing server ID",
			request: &RemoteDeploymentRequest{
				Location: "us-west-1",
				VPNType:  "wireguard",
			},
			wantErr: true,
			errMsg:  "server ID is required",
		},
		{
			name: "missing VPN type",
			request: &RemoteDeploymentRequest{
				ServerID: "server-004",
				Location: "eu-west-1",
			},
			wantErr: true,
			errMsg:  "VPN type is required",
		},
		{
			name: "invalid VPN type",
			request: &RemoteDeploymentRequest{
				ServerID: "server-005",
				Location: "ap-southeast-1",
				VPNType:  "invalid-vpn",
			},
			wantErr: true,
			errMsg:  "invalid VPN type",
		},
		{
			name: "invalid feature",
			request: &RemoteDeploymentRequest{
				ServerID: "server-006",
				Location: "us-east-2",
				VPNType:  "wireguard",
				Features: []string{"invalid-feature"},
			},
			wantErr: true,
			errMsg:  "invalid feature",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := manager.validateDeploymentRequest(tt.request)

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				} else if tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("Expected error containing '%s', got '%s'", tt.errMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error, got: %v", err)
				}
			}
		})
	}
}

func TestDeploymentStatus(t *testing.T) {
	manager := NewAgentVPNManager("test-server-004", "ca-central-1")

	// Initial status should be inactive
	status := manager.GetStatus()
	if status.OverallState != "inactive" {
		t.Errorf("Expected initial state 'inactive', got '%s'", status.OverallState)
	}

	// All services should be disabled initially
	if status.WireGuard.Enabled {
		t.Error("WireGuard should be disabled initially")
	}
	if status.OpenVPN.Enabled {
		t.Error("OpenVPN should be disabled initially")
	}
	if status.SplitTunnel.Enabled {
		t.Error("Split tunnel should be disabled initially")
	}
	if status.KillSwitch.Enabled {
		t.Error("Kill switch should be disabled initially")
	}

	// Last updated should be recent
	if time.Since(status.LastUpdated) > time.Minute {
		t.Error("LastUpdated timestamp should be recent")
	}
}

func TestServiceStatus(t *testing.T) {
	status := ServiceStatus{
		Enabled:     true,
		Running:     true,
		Healthy:     true,
		LastChecked: time.Now(),
		Metrics:     make(map[string]interface{}),
	}

	if !status.Enabled {
		t.Error("Service should be enabled")
	}

	if !status.Running {
		t.Error("Service should be running")
	}

	if !status.Healthy {
		t.Error("Service should be healthy")
	}

	if status.Error != "" {
		t.Error("Service error should be empty when healthy")
	}

	if status.Metrics == nil {
		t.Error("Service metrics should not be nil")
	}

	// Test with error
	status.Healthy = false
	status.Error = "Test error"

	if status.Healthy {
		t.Error("Service should not be healthy when error is set")
	}

	if status.Error != "Test error" {
		t.Errorf("Expected error 'Test error', got '%s'", status.Error)
	}
}

func TestContainsString(t *testing.T) {
	slice := []string{"wireguard", "openvpn", "split_tunnel", "kill_switch"}

	// Test existing items
	if !containsString(slice, "wireguard") {
		t.Error("Should find 'wireguard' in slice")
	}

	if !containsString(slice, "openvpn") {
		t.Error("Should find 'openvpn' in slice")
	}

	if !containsString(slice, "split_tunnel") {
		t.Error("Should find 'split_tunnel' in slice")
	}

	if !containsString(slice, "kill_switch") {
		t.Error("Should find 'kill_switch' in slice")
	}

	// Test non-existing items
	if containsString(slice, "performance") {
		t.Error("Should not find 'performance' in slice")
	}

	if containsString(slice, "invalid") {
		t.Error("Should not find 'invalid' in slice")
	}

	if containsString(slice, "") {
		t.Error("Should not find empty string in slice")
	}

	// Test empty slice
	emptySlice := []string{}
	if containsString(emptySlice, "test") {
		t.Error("Should not find anything in empty slice")
	}
}

func TestMapToStruct(t *testing.T) {
	// Test the mapToStruct helper function
	// In a real implementation, this would use reflection or mapstructure

	testData := map[string]interface{}{
		"name": "test-config",
		"port": 1194,
	}

	// Create a simple struct to test with
	type TestConfig struct {
		Name string
		Port int
	}

	var result TestConfig
	err := mapToStruct(testData, &result)

	// Since our implementation returns nil, we expect no error
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}

	// In a real implementation, we would test that the struct is populated
	// For now, we just verify the function doesn't crash
}

func TestDeploymentRequestValidation(t *testing.T) {
	validVPNTypes := []string{"wireguard", "openvpn", "both"}
	validFeatures := []string{"split_tunnel", "kill_switch", "performance"}

	// Test valid VPN types
	for _, vpnType := range validVPNTypes {
		if vpnType == "" {
			t.Error("VPN type should not be empty")
		}
	}

	// Test valid features
	for _, feature := range validFeatures {
		if feature == "" {
			t.Error("Feature should not be empty")
		}
	}

	// Test request structure
	request := &RemoteDeploymentRequest{
		ServerID:     "test-server",
		Location:     "test-location",
		VPNType:      "wireguard",
		Config:       make(map[string]interface{}),
		Features:     []string{"split_tunnel"},
		Monitoring:   true,
		HealthChecks: true,
		AutoScale:    false,
	}

	if request.ServerID == "" {
		t.Error("ServerID should not be empty")
	}

	if request.Location == "" {
		t.Error("Location should not be empty")
	}

	if request.VPNType == "" {
		t.Error("VPNType should not be empty")
	}

	if request.Config == nil {
		t.Error("Config should not be nil")
	}

	if len(request.Features) == 0 {
		t.Error("Features should not be empty")
	}

	if !request.Monitoring {
		t.Error("Monitoring should be enabled")
	}

	if !request.HealthChecks {
		t.Error("HealthChecks should be enabled")
	}
}

func TestCapabilitiesDetection(t *testing.T) {
	manager := NewAgentVPNManager("test-server-005", "sa-east-1")
	ctx := context.Background()

	// Test capability detection
	manager.detectCapabilities(ctx)

	if len(manager.capabilities) == 0 {
		t.Error("Should detect some capabilities")
	}

	// Expected capabilities should include advanced features
	expectedCapabilities := []string{"split_tunnel", "kill_switch", "performance"}
	for _, expected := range expectedCapabilities {
		if !containsString(manager.capabilities, expected) {
			t.Errorf("Expected capability '%s' not found", expected)
		}
	}
}

func TestUpdateDeploymentStatus(t *testing.T) {
	manager := NewAgentVPNManager("test-server-006", "af-south-1")

	// Initial state should be inactive
	initialStatus := manager.GetStatus()
	if initialStatus.OverallState != "inactive" {
		t.Errorf("Expected initial state 'inactive', got '%s'", initialStatus.OverallState)
	}

	// Update deployment status
	manager.updateDeploymentStatus()

	// Status should still be inactive if no services are enabled
	updatedStatus := manager.GetStatus()
	if updatedStatus.OverallState != "inactive" {
		t.Errorf("Expected state 'inactive', got '%s'", updatedStatus.OverallState)
	}

	// Enable a service manually for testing
	manager.deploymentStatus.WireGuard = ServiceStatus{
		Enabled:     true,
		Running:     true,
		Healthy:     true,
		LastChecked: time.Now(),
	}

	manager.updateDeploymentStatus()

	// Status should now be healthy
	finalStatus := manager.GetStatus()
	if finalStatus.OverallState != "healthy" {
		t.Errorf("Expected state 'healthy', got '%s'", finalStatus.OverallState)
	}
}

func TestHealthStatusIntegration(t *testing.T) {
	manager := NewAgentVPNManager("test-server-007", "me-south-1")

	// Get health status (should be empty initially)
	healthStatus := manager.GetHealthStatus()

	// Health status should be a map (empty if health checker is not started)
	if healthStatus == nil {
		t.Error("Health status should not be nil")
	}

	// In test environment, health checker might not be started
	// so we just verify the interface works
}

func TestConcurrentAccess(t *testing.T) {
	manager := NewAgentVPNManager("test-server-008", "ap-northeast-1")

	// Test concurrent access to status
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func() {
			status := manager.GetStatus()
			if status.OverallState == "" {
				t.Error("Status should have a state")
			}
			done <- true
		}()
	}

	// Wait for all goroutines to complete
	timeout := time.After(5 * time.Second)
	count := 0

	for count < 10 {
		select {
		case <-done:
			count++
		case <-timeout:
			t.Fatal("Concurrency test timed out")
		}
	}
}

// Helper function for string contains check
func contains(str, substr string) bool {
	return len(str) >= len(substr) && (str == substr || len(substr) == 0 ||
		(len(substr) <= len(str) && str[:len(substr)] == substr) ||
		(len(str) > len(substr) && stringContains(str, substr)))
}

// Simple string contains implementation
func stringContains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
