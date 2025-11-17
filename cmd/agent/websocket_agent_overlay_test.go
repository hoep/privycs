package main

import (
	"testing"
)

// ============================================================================
// INTEGRATION TESTS FOR OVERLAY WEBSOCKET COMMANDS
// ============================================================================
//
// These tests verify the overlay command handlers functionality.
// Note: These are integration tests that test command parsing and
// response generation, but mock actual system calls.

// TestOverlayConfigureCommand tests overlay_configure command parsing
func TestOverlayConfigureCommand(t *testing.T) {
	tests := []struct {
		name        string
		args        map[string]interface{}
		expectError bool
		errorMsg    string
	}{
		{
			name: "Valid overlay configuration",
			args: map[string]interface{}{
				"interface_name": "wg-overlay",
				"interface_config": map[string]interface{}{
					"address": "10.8.0.1/24",
					"dns":     "1.1.1.1",
					"mtu":     float64(1420),
				},
				"providers": []interface{}{
					map[string]interface{}{
						"provider_id":          "provider-1",
						"public_key":           "test-public-key",
						"endpoint":             "vpn.example.com:51820",
						"allowed_ips":          "0.0.0.0/0",
						"persistent_keepalive": float64(25),
					},
				},
				"active_provider_id": "provider-1",
			},
			expectError: false,
		},
		{
			name: "Missing interface_name",
			args: map[string]interface{}{
				"interface_config": map[string]interface{}{},
				"providers":        []interface{}{},
			},
			expectError: true,
			errorMsg:    "interface_name is required",
		},
		{
			name: "Missing interface_config",
			args: map[string]interface{}{
				"interface_name": "wg-overlay",
				"providers":      []interface{}{},
			},
			expectError: true,
			errorMsg:    "interface_config is required",
		},
		{
			name: "Missing providers array",
			args: map[string]interface{}{
				"interface_name":   "wg-overlay",
				"interface_config": map[string]interface{}{},
			},
			expectError: true,
			errorMsg:    "providers array is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			agent := &WebSocketAgent{}

			// Test argument parsing
			_, _, _, _, err := agent.parseOverlayConfigArgs(tt.args)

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

// TestOverlaySwitchEndpointCommand tests overlay_switch_endpoint parsing
func TestOverlaySwitchEndpointCommand(t *testing.T) {
	tests := []struct {
		name        string
		args        map[string]interface{}
		expectError bool
		errorMsg    string
	}{
		{
			name: "Valid provider switch",
			args: map[string]interface{}{
				"interface_name": "wg-overlay",
				"provider_id":    "provider-2",
				"provider": map[string]interface{}{
					"public_key":           "new-public-key",
					"endpoint":             "vpn2.example.com:51820",
					"allowed_ips":          "0.0.0.0/0",
					"persistent_keepalive": float64(25),
				},
			},
			expectError: false,
		},
		{
			name: "Missing interface_name",
			args: map[string]interface{}{
				"provider_id": "provider-2",
				"provider":    map[string]interface{}{},
			},
			expectError: true,
			errorMsg:    "interface_name is required",
		},
		{
			name: "Missing provider_id",
			args: map[string]interface{}{
				"interface_name": "wg-overlay",
				"provider":       map[string]interface{}{},
			},
			expectError: true,
			errorMsg:    "provider_id is required",
		},
		{
			name: "Missing provider config",
			args: map[string]interface{}{
				"interface_name": "wg-overlay",
				"provider_id":    "provider-2",
			},
			expectError: true,
			errorMsg:    "provider configuration is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			agent := &WebSocketAgent{}

			// Test argument parsing
			_, _, _, err := agent.parseSwitchEndpointArgs(tt.args)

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

// TestGenerateOverlayConfig tests WireGuard configuration generation
func TestGenerateOverlayConfig(t *testing.T) {
	agent := &WebSocketAgent{}

	interfaceConfig := map[string]interface{}{
		"address":     "10.8.0.1/24",
		"dns":         "1.1.1.1",
		"mtu":         float64(1420),
		"private_key": "test-private-key-base64==",
	}

	providers := []interface{}{
		map[string]interface{}{
			"provider_id":          "provider-1",
			"public_key":           "public-key-1",
			"endpoint":             "vpn1.example.com:51820",
			"allowed_ips":          "0.0.0.0/0",
			"persistent_keepalive": float64(25),
		},
		map[string]interface{}{
			"provider_id":          "provider-2",
			"public_key":           "public-key-2",
			"endpoint":             "vpn2.example.com:51820",
			"allowed_ips":          "0.0.0.0/0",
			"persistent_keepalive": float64(25),
		},
	}

	activeProviderID := "provider-1"

	config, err := agent.generateOverlayConfig(interfaceConfig, providers, activeProviderID)
	if err != nil {
		t.Fatalf("Failed to generate config: %v", err)
	}

	// Verify [Interface] section exists
	if !overlayContains(config, "[Interface]") {
		t.Error("Config missing [Interface] section")
	}

	// Verify private key is present
	if !overlayContains(config, "PrivateKey = test-private-key-base64==") {
		t.Error("Config missing PrivateKey")
	}

	// Verify address is present
	if !overlayContains(config, "Address = 10.8.0.1/24") {
		t.Error("Config missing Address")
	}

	// Verify active peer is uncommented
	if !overlayContains(config, "PublicKey = public-key-1") {
		t.Error("Config missing active peer public key")
	}

	// Verify inactive peer is commented
	if !overlayContains(config, "# PublicKey = public-key-2") {
		t.Error("Config should comment out inactive peer")
	}
}

// TestCommentOutExistingPeers tests peer commenting functionality
func TestCommentOutExistingPeers(t *testing.T) {
	agent := &WebSocketAgent{}

	config := `[Interface]
PrivateKey = test-key

[Peer]
PublicKey = peer1-key
Endpoint = vpn1.example.com:51820
AllowedIPs = 0.0.0.0/0

[Peer]
PublicKey = peer2-key
Endpoint = vpn2.example.com:51820
AllowedIPs = 0.0.0.0/0
`

	result := agent.commentOutExistingPeers(config)

	// Verify [Interface] section is not commented
	foundInterface := false
	for _, line := range result {
		if line == "[Interface]" {
			foundInterface = true
			break
		}
	}
	if !foundInterface {
		t.Error("Interface section should not be commented")
	}

	// Verify [Peer] sections are commented
	foundCommentedPeer := false
	for _, line := range result {
		if line == "# [Peer]" {
			foundCommentedPeer = true
			break
		}
	}
	if !foundCommentedPeer {
		t.Error("Peer sections should be commented")
	}
}

// TestAppendNewPeer tests new peer appending functionality
func TestAppendNewPeer(t *testing.T) {
	agent := &WebSocketAgent{}

	existingLines := []string{"[Interface]", "PrivateKey = test"}

	provider := map[string]interface{}{
		"public_key":           "new-peer-key",
		"endpoint":             "vpn.example.com:51820",
		"allowed_ips":          "0.0.0.0/0",
		"persistent_keepalive": float64(25),
	}

	result := agent.appendNewPeer(existingLines, provider)

	// Verify new peer section added
	foundPeerSection := false
	foundPublicKey := false
	for _, line := range result {
		if line == "[Peer]" {
			foundPeerSection = true
		}
		if overlayContains(line, "PublicKey = new-peer-key") {
			foundPublicKey = true
		}
	}

	if !foundPeerSection {
		t.Error("New peer section not added")
	}
	if !foundPublicKey {
		t.Error("New peer public key not added")
	}
}

// Helper function to check if string contains substring
func overlayContains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) &&
		(s[:len(substr)] == substr || overlayContains(s[1:], substr)))
}
