package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestValidateDeletePeerPayload verifies delete peer payload validation
func TestValidateDeletePeerPayload(t *testing.T) {
	testCases := []struct {
		name        string
		payload     *DeletePeerPayload
		expectError bool
		errorMsg    string
	}{
		{
			name: "Valid payload",
			payload: &DeletePeerPayload{
				InterfaceName: "wg0",
				PublicKey:     "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				PeerID:        123,
			},
			expectError: false,
		},
		{
			name: "Missing interface name",
			payload: &DeletePeerPayload{
				PublicKey: "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				PeerID:    123,
			},
			expectError: true,
			errorMsg:    "interface is required",
		},
		{
			name: "Missing public key",
			payload: &DeletePeerPayload{
				InterfaceName: "wg0",
				PeerID:        123,
			},
			expectError: true,
			errorMsg:    "public_key is required",
		},
		{
			name: "Invalid public key length",
			payload: &DeletePeerPayload{
				InterfaceName: "wg0",
				PublicKey:     "shortkey",
				PeerID:        123,
			},
			expectError: true,
			errorMsg:    "invalid public key length",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateDeletePeerPayload(tc.payload)

			if tc.expectError {
				if err == nil {
					t.Error("Expected error but got nil")
				} else if !strings.Contains(err.Error(), tc.errorMsg) {
					t.Errorf("Expected error containing '%s', got '%s'", tc.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
			}
		})
	}
}

// TestRemovePeerFromConfig verifies peer removal from config content
func TestRemovePeerFromConfig(t *testing.T) {
	testCases := []struct {
		name          string
		configContent string
		publicKey     string
		expectFound   bool
		expectedLines []string // Lines that should be present in result
		excludedLines []string // Lines that should NOT be present in result
	}{
		{
			name: "Remove single peer",
			configContent: `[Interface]
PrivateKey = serverkey123
Address = 10.0.0.1/24

[Peer]
PublicKey = M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=
AllowedIPs = 10.0.0.2/32
Endpoint = 1.2.3.4:51820
`,
			publicKey:   "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
			expectFound: true,
			expectedLines: []string{
				"[Interface]",
				"PrivateKey = serverkey123",
				"Address = 10.0.0.1/24",
			},
			excludedLines: []string{
				"M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				"10.0.0.2/32",
			},
		},
		{
			name: "Remove peer from multiple peers",
			configContent: `[Interface]
PrivateKey = serverkey123
Address = 10.0.0.1/24

[Peer]
PublicKey = PeerKey1xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx=
AllowedIPs = 10.0.0.2/32

[Peer]
PublicKey = M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=
AllowedIPs = 10.0.0.3/32

[Peer]
PublicKey = PeerKey3xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx=
AllowedIPs = 10.0.0.4/32
`,
			publicKey:   "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
			expectFound: true,
			expectedLines: []string{
				"[Interface]",
				"PeerKey1xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx=",
				"10.0.0.2/32",
				"PeerKey3xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx=",
				"10.0.0.4/32",
			},
			excludedLines: []string{
				"M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				"10.0.0.3/32",
			},
		},
		{
			name: "Peer not found",
			configContent: `[Interface]
PrivateKey = serverkey123
Address = 10.0.0.1/24

[Peer]
PublicKey = PeerKey1xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx=
AllowedIPs = 10.0.0.2/32
`,
			publicKey:   "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
			expectFound: false,
			expectedLines: []string{
				"[Interface]",
				"PeerKey1xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx=",
			},
			excludedLines: []string{
				"M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
			},
		},
		{
			name: "Remove peer with preshared key",
			configContent: `[Interface]
PrivateKey = serverkey123

[Peer]
PublicKey = M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=
PresharedKey = K8wFztNQg7L0F5n8Y3xP4+M7gT2vRqZ9eC1fA0HjWzU=
AllowedIPs = 10.0.0.2/32
Endpoint = 1.2.3.4:51820
PersistentKeepalive = 25
`,
			publicKey:   "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
			expectFound: true,
			expectedLines: []string{
				"[Interface]",
				"PrivateKey = serverkey123",
			},
			excludedLines: []string{
				"M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				"K8wFztNQg7L0F5n8Y3xP4+M7gT2vRqZ9eC1fA0HjWzU=",
				"PersistentKeepalive",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, found := removePeerFromConfig(tc.configContent, tc.publicKey)

			if found != tc.expectFound {
				t.Errorf("Expected found=%v, got found=%v", tc.expectFound, found)
			}

			// Check that expected lines are present
			for _, expectedLine := range tc.expectedLines {
				if !strings.Contains(result, expectedLine) {
					t.Errorf("Expected result to contain '%s'\nGot:\n%s", expectedLine, result)
				}
			}

			// Check that excluded lines are NOT present
			for _, excludedLine := range tc.excludedLines {
				if strings.Contains(result, excludedLine) {
					t.Errorf("Expected result NOT to contain '%s'\nGot:\n%s", excludedLine, result)
				}
			}
		})
	}
}

// TestRemovePeerFromConfigEdgeCases tests edge cases in peer removal
func TestRemovePeerFromConfigEdgeCases(t *testing.T) {
	testCases := []struct {
		name          string
		configContent string
		publicKey     string
		expectFound   bool
	}{
		{
			name:          "Empty config",
			configContent: "",
			publicKey:     "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
			expectFound:   false,
		},
		{
			name: "Only Interface section",
			configContent: `[Interface]
PrivateKey = serverkey123
Address = 10.0.0.1/24
`,
			publicKey:   "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
			expectFound: false,
		},
		{
			name: "Peer section without PublicKey field",
			configContent: `[Interface]
PrivateKey = serverkey123

[Peer]
AllowedIPs = 10.0.0.2/32
`,
			publicKey:   "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
			expectFound: false,
		},
		{
			name: "PublicKey with extra whitespace",
			configContent: `[Interface]
PrivateKey = serverkey123

[Peer]
PublicKey =   M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=
AllowedIPs = 10.0.0.2/32
`,
			publicKey:   "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
			expectFound: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, found := removePeerFromConfig(tc.configContent, tc.publicKey)

			if found != tc.expectFound {
				t.Errorf("Expected found=%v, got found=%v", tc.expectFound, found)
			}
		})
	}
}

// TestDeletePeerIntegration tests the complete delete peer workflow
func TestDeletePeerIntegration(t *testing.T) {
	// Create temporary directory for test config
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "wg0.conf")

	// Create test config with multiple peers
	testConfig := `[Interface]
PrivateKey = serverkey123
Address = 10.0.0.1/24

[Peer]
# First peer - should remain
PublicKey = PeerKey1xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx=
AllowedIPs = 10.0.0.2/32

[Peer]
# Second peer - should be deleted
PublicKey = M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=
AllowedIPs = 10.0.0.3/32
Endpoint = 1.2.3.4:51820

[Peer]
# Third peer - should remain
PublicKey = PeerKey3xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx=
AllowedIPs = 10.0.0.4/32
`

	// Write test config
	if err := os.WriteFile(configPath, []byte(testConfig), 0600); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	// Read config
	content, err := readConfigFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read config: %v", err)
	}

	// Remove peer
	newContent, found := removePeerFromConfig(content, "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=")
	if !found {
		t.Fatal("Expected to find peer, but it was not found")
	}

	// Write updated config
	if err := writeConfigFile(configPath, newContent); err != nil {
		t.Fatalf("Failed to write updated config: %v", err)
	}

	// Verify updated config
	updatedContent, err := readConfigFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read updated config: %v", err)
	}

	// Check that deleted peer is gone
	if strings.Contains(updatedContent, "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=") {
		t.Error("Deleted peer still present in config")
	}

	// Check that other peers remain
	if !strings.Contains(updatedContent, "PeerKey1xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx=") {
		t.Error("First peer was incorrectly removed")
	}
	if !strings.Contains(updatedContent, "PeerKey3xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx=") {
		t.Error("Third peer was incorrectly removed")
	}

	// Check that Interface section remains
	if !strings.Contains(updatedContent, "[Interface]") {
		t.Error("Interface section was removed")
	}
	if !strings.Contains(updatedContent, "PrivateKey = serverkey123") {
		t.Error("Interface PrivateKey was removed")
	}
}

// BenchmarkRemovePeerFromConfig benchmarks peer removal performance
func BenchmarkRemovePeerFromConfig(b *testing.B) {
	configContent := `[Interface]
PrivateKey = serverkey123
Address = 10.0.0.1/24

[Peer]
PublicKey = PeerKey1xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx=
AllowedIPs = 10.0.0.2/32

[Peer]
PublicKey = M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=
AllowedIPs = 10.0.0.3/32

[Peer]
PublicKey = PeerKey3xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx=
AllowedIPs = 10.0.0.4/32
`
	publicKey := "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0="

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		removePeerFromConfig(configContent, publicKey)
	}
}
