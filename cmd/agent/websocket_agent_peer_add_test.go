package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestValidatePeerPayload verifies peer payload validation
func TestValidatePeerPayload(t *testing.T) {
	testCases := []struct {
		name        string
		payload     *AddPeerPayload
		expectError bool
		errorMsg    string
	}{
		{
			name: "Valid payload",
			payload: &AddPeerPayload{
				InterfaceName: "wg0",
				PublicKey:     "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				WgInterfaceIP: "10.100.10.50/32",
				AllowedIPs:    []string{"0.0.0.0/0", "::/0"},
			},
			expectError: false,
		},
		{
			name: "Valid payload with optional fields",
			payload: &AddPeerPayload{
				InterfaceName:       "wg1",
				PublicKey:           "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				WgInterfaceIP:       "10.100.10.50/32",
				AllowedIPs:          []string{"192.168.1.0/24"},
				Endpoint:            "192.168.1.100:51820",
				PersistentKeepalive: 25,
				PresharedKey:        "K8wFztNQg7L0F5n8Y3xP4+M7gT2vRqZ9eC1fA0HjWzU=",
			},
			expectError: false,
		},
		{
			name: "Missing interface name",
			payload: &AddPeerPayload{
				PublicKey:     "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				WgInterfaceIP: "10.100.10.50/32",
				AllowedIPs:    []string{"0.0.0.0/0"},
			},
			expectError: true,
			errorMsg:    "interface_name is required",
		},
		{
			name: "Missing public key",
			payload: &AddPeerPayload{
				InterfaceName: "wg0",
				WgInterfaceIP: "10.100.10.50/32",
				AllowedIPs:    []string{"0.0.0.0/0"},
			},
			expectError: true,
			errorMsg:    "public_key is required",
		},
		{
			name: "Invalid public key length",
			payload: &AddPeerPayload{
				InterfaceName: "wg0",
				PublicKey:     "shortkey",
				WgInterfaceIP: "10.100.10.50/32",
				AllowedIPs:    []string{"0.0.0.0/0"},
			},
			expectError: true,
			errorMsg:    "invalid public key length",
		},
		{
			name: "Missing wg_interface_ip",
			payload: &AddPeerPayload{
				InterfaceName: "wg0",
				PublicKey:     "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				AllowedIPs:    []string{"0.0.0.0/0"},
			},
			expectError: true,
			errorMsg:    "wg_interface_ip is required",
		},
		{
			name: "Empty allowed_ips",
			payload: &AddPeerPayload{
				InterfaceName: "wg0",
				PublicKey:     "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				WgInterfaceIP: "10.100.10.50/32",
				AllowedIPs:    []string{},
			},
			expectError: true,
			errorMsg:    "allowed_ips cannot be empty",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := validatePeerPayload(tc.payload)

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

// TestGetWireGuardConfigPath verifies config path generation
func TestGetWireGuardConfigPath(t *testing.T) {
	testCases := []struct {
		interfaceName string
		expected      string
	}{
		{
			interfaceName: "wg0",
			expected:      "/etc/wireguard/wg0.conf",
		},
		{
			interfaceName: "wg1",
			expected:      "/etc/wireguard/wg1.conf",
		},
		{
			interfaceName: "wgMobile",
			expected:      "/etc/wireguard/wgMobile.conf",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.interfaceName, func(t *testing.T) {
			result := getWireGuardConfigPath(tc.interfaceName)
			if result != tc.expected {
				t.Errorf("Expected '%s', got '%s'", tc.expected, result)
			}
		})
	}
}

// TestBuildPeerSection verifies peer configuration section generation
func TestBuildPeerSection(t *testing.T) {
	testCases := []struct {
		name     string
		payload  *AddPeerPayload
		expected []string // strings that must be present
	}{
		{
			name: "Minimal peer section",
			payload: &AddPeerPayload{
				PublicKey:     "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				WgInterfaceIP: "10.100.10.50/32",
				AllowedIPs:    []string{"0.0.0.0/0", "::/0"},
			},
			expected: []string{
				"[Peer]",
				"PublicKey = M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				"AllowedIPs = 0.0.0.0/0, ::/0",
			},
		},
		{
			name: "Full peer section with all fields",
			payload: &AddPeerPayload{
				PublicKey:           "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				WgInterfaceIP:       "10.100.10.50/32",
				AllowedIPs:          []string{"192.168.1.0/24"},
				Endpoint:            "192.168.1.100:51820",
				PersistentKeepalive: 25,
				PresharedKey:        "K8wFztNQg7L0F5n8Y3xP4+M7gT2vRqZ9eC1fA0HjWzU=",
			},
			expected: []string{
				"[Peer]",
				"PublicKey = M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				"PresharedKey = K8wFztNQg7L0F5n8Y3xP4+M7gT2vRqZ9eC1fA0HjWzU=",
				"AllowedIPs = 192.168.1.0/24",
				"Endpoint = 192.168.1.100:51820",
				"PersistentKeepalive = 25",
			},
		},
		{
			name: "Peer section without optional fields",
			payload: &AddPeerPayload{
				PublicKey:     "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				WgInterfaceIP: "10.100.10.50/32",
				AllowedIPs:    []string{"10.0.0.0/8"},
			},
			expected: []string{
				"[Peer]",
				"PublicKey = M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				"AllowedIPs = 10.0.0.0/8",
			},
		},
		{
			name: "Multiple AllowedIPs",
			payload: &AddPeerPayload{
				PublicKey:     "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				WgInterfaceIP: "10.100.10.50/32",
				AllowedIPs:    []string{"192.168.1.0/24", "10.0.0.0/8", "172.16.0.0/12"},
			},
			expected: []string{
				"[Peer]",
				"PublicKey = M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				"AllowedIPs = 192.168.1.0/24, 10.0.0.0/8, 172.16.0.0/12",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := buildPeerSection(tc.payload)

			// Verify all expected strings are present
			for _, expected := range tc.expected {
				if !strings.Contains(result, expected) {
					t.Errorf("Expected peer section to contain '%s'\nGot:\n%s", expected, result)
				}
			}

			// Verify starts with [Peer]
			if !strings.HasPrefix(strings.TrimSpace(result), "[Peer]") {
				t.Error("Peer section should start with [Peer]")
			}

			// Verify ends with newline
			if !strings.HasSuffix(result, "\n") {
				t.Error("Peer section should end with newline")
			}
		})
	}
}

// TestBuildPeerSectionOptionalFields verifies optional field handling
func TestBuildPeerSectionOptionalFields(t *testing.T) {
	// Test with no optional fields
	payload := &AddPeerPayload{
		PublicKey:     "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
		WgInterfaceIP: "10.100.10.50/32",
		AllowedIPs:    []string{"0.0.0.0/0"},
	}

	result := buildPeerSection(payload)

	// Verify optional fields are NOT present
	if strings.Contains(result, "PresharedKey") {
		t.Error("Peer section should not contain PresharedKey when not provided")
	}
	if strings.Contains(result, "Endpoint") {
		t.Error("Peer section should not contain Endpoint when not provided")
	}
	if strings.Contains(result, "PersistentKeepalive") {
		t.Error("Peer section should not contain PersistentKeepalive when zero")
	}
}

// TestReadWriteConfigFile tests config file I/O operations
func TestReadWriteConfigFile(t *testing.T) {
	// Create temporary directory for test files
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.conf")

	// Test write
	testContent := "[Interface]\nPrivateKey = test123\n"
	err := writeConfigFile(testFile, testContent)
	if err != nil {
		t.Fatalf("writeConfigFile failed: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		t.Fatal("Config file was not created")
	}

	// Test read
	content, err := readConfigFile(testFile)
	if err != nil {
		t.Fatalf("readConfigFile failed: %v", err)
	}

	// Verify content matches
	if content != testContent {
		t.Errorf("Expected content '%s', got '%s'", testContent, content)
	}
}

// TestReadConfigFileNonExistent verifies error handling for missing files
func TestReadConfigFileNonExistent(t *testing.T) {
	_, err := readConfigFile("/nonexistent/path/test.conf")
	if err == nil {
		t.Error("Expected error for non-existent file, got nil")
	}
}

// TestWriteConfigFilePermissions verifies file permissions
func TestWriteConfigFilePermissions(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.conf")

	testContent := "[Interface]\nPrivateKey = test123\n"
	err := writeConfigFile(testFile, testContent)
	if err != nil {
		t.Fatalf("writeConfigFile failed: %v", err)
	}

	// Check file permissions (should be 0600)
	info, err := os.Stat(testFile)
	if err != nil {
		t.Fatalf("Failed to stat file: %v", err)
	}

	mode := info.Mode().Perm()
	expected := os.FileMode(0600)
	if mode != expected {
		t.Errorf("Expected file permissions %o, got %o", expected, mode)
	}
}

// BenchmarkValidatePeerPayload benchmarks payload validation
func BenchmarkValidatePeerPayload(b *testing.B) {
	payload := &AddPeerPayload{
		InterfaceName: "wg0",
		PublicKey:     "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
		WgInterfaceIP: "10.100.10.50/32",
		AllowedIPs:    []string{"0.0.0.0/0", "::/0"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		validatePeerPayload(payload)
	}
}

// BenchmarkBuildPeerSection benchmarks peer section generation
func BenchmarkBuildPeerSection(b *testing.B) {
	payload := &AddPeerPayload{
		PublicKey:           "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
		WgInterfaceIP:       "10.100.10.50/32",
		AllowedIPs:          []string{"192.168.1.0/24", "10.0.0.0/8"},
		Endpoint:            "192.168.1.100:51820",
		PersistentKeepalive: 25,
		PresharedKey:        "K8wFztNQg7L0F5n8Y3xP4+M7gT2vRqZ9eC1fA0HjWzU=",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buildPeerSection(payload)
	}
}

// TestValidatePeerPayloadEdgeCases tests edge cases in payload validation
func TestValidatePeerPayloadEdgeCases(t *testing.T) {
	testCases := []struct {
		name        string
		payload     *AddPeerPayload
		expectError bool
		errorMsg    string
	}{
		{
			name: "Public key exactly 44 characters",
			payload: &AddPeerPayload{
				InterfaceName: "wg0",
				PublicKey:     "1234567890123456789012345678901234567890abcd",
				WgInterfaceIP: "10.0.0.1/32",
				AllowedIPs:    []string{"0.0.0.0/0"},
			},
			expectError: false,
		},
		{
			name: "Public key 43 characters (invalid)",
			payload: &AddPeerPayload{
				InterfaceName: "wg0",
				PublicKey:     "123456789012345678901234567890123456789012",
				WgInterfaceIP: "10.0.0.1/32",
				AllowedIPs:    []string{"0.0.0.0/0"},
			},
			expectError: true,
			errorMsg:    "invalid public key length",
		},
		{
			name: "Public key 45 characters (invalid)",
			payload: &AddPeerPayload{
				InterfaceName: "wg0",
				PublicKey:     "1234567890123456789012345678901234567890abcde",
				WgInterfaceIP: "10.0.0.1/32",
				AllowedIPs:    []string{"0.0.0.0/0"},
			},
			expectError: true,
			errorMsg:    "invalid public key length",
		},
		{
			name: "Single AllowedIP",
			payload: &AddPeerPayload{
				InterfaceName: "wg0",
				PublicKey:     "1234567890123456789012345678901234567890abcd",
				WgInterfaceIP: "10.0.0.1/32",
				AllowedIPs:    []string{"192.168.1.0/24"},
			},
			expectError: false,
		},
		{
			name: "Many AllowedIPs",
			payload: &AddPeerPayload{
				InterfaceName: "wg0",
				PublicKey:     "1234567890123456789012345678901234567890abcd",
				WgInterfaceIP: "10.0.0.1/32",
				AllowedIPs: []string{
					"192.168.1.0/24",
					"192.168.2.0/24",
					"192.168.3.0/24",
					"10.0.0.0/8",
					"172.16.0.0/12",
				},
			},
			expectError: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := validatePeerPayload(tc.payload)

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
