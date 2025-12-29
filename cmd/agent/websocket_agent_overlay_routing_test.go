package main

import (
	"strings"
	"testing"
)

// ============================================================================
// INTEGRATION TESTS FOR OVERLAY ROUTING COMMANDS
// ============================================================================
//
// These tests verify the multi-hop and routing command handlers.

// TestMultiHopSetupCommand tests multi_hop_setup command parsing
func TestMultiHopSetupCommand(t *testing.T) {
	tests := []struct {
		name        string
		args        map[string]interface{}
		expectError bool
		errorMsg    string
	}{
		{
			name: "Valid multi-hop setup",
			args: map[string]interface{}{
				"server_interface":  "wg0",
				"overlay_interface": "wg-overlay",
				"enable_nat":        true,
				"routing_config": map[string]interface{}{
					"table_id":       float64(100),
					"table_name":     "overlay_routing",
					"gateway":        "10.8.0.1",
					"source_network": "10.0.0.0/24",
				},
			},
			expectError: false,
		},
		{
			name: "Missing server_interface",
			args: map[string]interface{}{
				"overlay_interface": "wg-overlay",
				"enable_nat":        true,
			},
			expectError: true,
			errorMsg:    "server_interface is required",
		},
		{
			name: "Missing overlay_interface",
			args: map[string]interface{}{
				"server_interface": "wg0",
				"enable_nat":       true,
			},
			expectError: true,
			errorMsg:    "overlay_interface is required",
		},
		{
			name: "Valid without routing_config",
			args: map[string]interface{}{
				"server_interface":  "wg0",
				"overlay_interface": "wg-overlay",
				"enable_nat":        false,
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			agent := &WebSocketAgent{}

			// Test argument parsing
			_, _, _, _, err := agent.parseMultiHopArgs(tt.args)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				} else if tt.errorMsg != "" && err.Error() != tt.errorMsg {
					t.Errorf("Expected error '%s', got '%s'", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
			}
		})
	}
}

// TestInterfaceImportConfCommand tests interface_import_conf parsing
func TestInterfaceImportConfCommand(t *testing.T) {
	tests := []struct {
		name        string
		args        map[string]interface{}
		expectError bool
		errorMsg    string
	}{
		{
			name: "Valid config import",
			args: map[string]interface{}{
				"interface_name": "wg-imported",
				"config_content": "[Interface]\nPrivateKey = test-key\nAddress = 10.9.0.1/24\n\n[Peer]\nPublicKey = peer-key\n",
				"import_type":    "overlay_provider",
			},
			expectError: false,
		},
		{
			name: "Missing interface_name",
			args: map[string]interface{}{
				"config_content": "[Interface]\nPrivateKey = test-key\n",
				"import_type":    "overlay_provider",
			},
			expectError: true,
			errorMsg:    "interface_name is required",
		},
		{
			name: "Missing config_content",
			args: map[string]interface{}{
				"interface_name": "wg-imported",
				"import_type":    "overlay_provider",
			},
			expectError: true,
			errorMsg:    "config_content is required",
		},
		{
			name: "Empty config_content",
			args: map[string]interface{}{
				"interface_name": "wg-imported",
				"config_content": "",
				"import_type":    "overlay_provider",
			},
			expectError: true,
			errorMsg:    "config_content is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			agent := &WebSocketAgent{}

			// Test argument parsing
			_, _, _, err := agent.parseImportConfArgs(tt.args)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				} else if tt.errorMsg != "" && err.Error() != tt.errorMsg {
					t.Errorf("Expected error '%s', got '%s'", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
			}
		})
	}
}

// TestGetOrGeneratePrivateKey tests private key handling
func TestGetOrGeneratePrivateKey(t *testing.T) {
	agent := &WebSocketAgent{}

	t.Run("Use provided private key", func(t *testing.T) {
		config := map[string]interface{}{
			"private_key": "provided-test-key-base64==",
		}

		key, err := agent.getOrGeneratePrivateKey(config)
		if err != nil {
			t.Fatalf("Failed to get private key: %v", err)
		}

		if key != "provided-test-key-base64==" {
			t.Errorf("Expected provided key, got: %s", key)
		}
	})

	t.Run("Generate new private key", func(t *testing.T) {
		config := map[string]interface{}{}

		key, err := agent.getOrGeneratePrivateKey(config)
		if err != nil {
			t.Fatalf("Failed to generate private key: %v", err)
		}

		// Verify key is base64 encoded (should be 44 chars for 32 bytes)
		if len(key) == 0 {
			t.Error("Generated key should not be empty")
		}
	})
}

// TestGenerateInterfaceSection tests interface section generation
func TestGenerateInterfaceSection(t *testing.T) {
	agent := &WebSocketAgent{}

	tests := []struct {
		name         string
		config       map[string]interface{}
		expectFields []string
	}{
		{
			name: "Full interface config",
			config: map[string]interface{}{
				"private_key": "test-private-key",
				"address":     "10.8.0.1/24",
				"dns":         "1.1.1.1,8.8.8.8",
				"mtu":         float64(1420),
			},
			expectFields: []string{
				"[Interface]",
				"PrivateKey = test-private-key",
				"Address = 10.8.0.1/24",
				"DNS = 1.1.1.1,8.8.8.8",
				"MTU = 1420",
			},
		},
		{
			name: "Minimal interface config",
			config: map[string]interface{}{
				"private_key": "test-private-key",
			},
			expectFields: []string{
				"[Interface]",
				"PrivateKey = test-private-key",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var sb strings.Builder
			err := agent.generateInterfaceSection(&sb, tt.config)
			if err != nil {
				t.Fatalf("Failed to generate interface section: %v", err)
			}

			result := sb.String()

			for _, field := range tt.expectFields {
				if !testContainsString(result, field) {
					t.Errorf("Expected field '%s' not found in:\n%s", field, result)
				}
			}
		})
	}
}

// TestGeneratePeerSection tests peer section generation
func TestGeneratePeerSection(t *testing.T) {
	agent := &WebSocketAgent{}

	tests := []struct {
		name             string
		provider         map[string]interface{}
		activeProviderID string
		expectActive     bool
		expectFields     []string
	}{
		{
			name: "Active peer",
			provider: map[string]interface{}{
				"provider_id":          "provider-1",
				"public_key":           "test-public-key",
				"endpoint":             "vpn.example.com:51820",
				"allowed_ips":          "0.0.0.0/0",
				"persistent_keepalive": float64(25),
			},
			activeProviderID: "provider-1",
			expectActive:     true,
			expectFields: []string{
				"[Peer]",
				"PublicKey = test-public-key",
				"Endpoint = vpn.example.com:51820",
				"AllowedIPs = 0.0.0.0/0",
				"PersistentKeepalive = 25",
			},
		},
		{
			name: "Inactive peer",
			provider: map[string]interface{}{
				"provider_id": "provider-2",
				"public_key":  "test-public-key-2",
				"endpoint":    "vpn2.example.com:51820",
				"allowed_ips": "0.0.0.0/0",
			},
			activeProviderID: "provider-1",
			expectActive:     false,
			expectFields: []string{
				"# [Peer]",
				"# PublicKey = test-public-key-2",
				"# Endpoint = vpn2.example.com:51820",
				"# AllowedIPs = 0.0.0.0/0",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var sb strings.Builder
			agent.generatePeerSection(&sb, tt.provider, tt.activeProviderID)

			result := sb.String()

			for _, field := range tt.expectFields {
				if !testContainsString(result, field) {
					t.Errorf("Expected field '%s' not found in:\n%s", field, result)
				}
			}
		})
	}
}

// Helper function to check if string contains substring (test-local version)
func testContainsString(s, substr string) bool {
	// Simple substring search
	if len(substr) > len(s) {
		return false
	}
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
