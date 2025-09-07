package systemd

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWireGuardIntegrationCreation(t *testing.T) {
	// Test with default config dir
	wg := NewWireGuardIntegration("")
	if wg == nil {
		t.Fatal("WireGuardIntegration should not be nil")
	}

	if wg.configDir != "/etc/wireguard" {
		t.Errorf("Expected default config dir '/etc/wireguard', got %s", wg.configDir)
	}

	if wg.serviceManager == nil {
		t.Error("ServiceManager should not be nil")
	}

	// Test with custom config dir
	customDir := "/tmp/test-wireguard"
	wgCustom := NewWireGuardIntegration(customDir)
	if wgCustom.configDir != customDir {
		t.Errorf("Expected config dir '%s', got %s", customDir, wgCustom.configDir)
	}
}

func TestValidateInterfaceConfig(t *testing.T) {
	wg := NewWireGuardIntegration("/tmp/test-wg")

	testCases := []struct {
		name    string
		config  string
		wantErr bool
		errMsg  string
	}{
		{
			name: "Valid basic config",
			config: `[Interface]
PrivateKey = cOFA+x0hLtLycWG/56X/2pJ8kQ8XLdEQ7K8vXC3qK10=
Address = 10.0.0.1/24
ListenPort = 51820

[Peer]
PublicKey = k6XBpgqzCYv9qJj1lTJGi4nzLyCWQRx1WdSXrNJvN3M=
AllowedIPs = 10.0.0.2/32`,
			wantErr: false,
		},
		{
			name: "Missing Interface section",
			config: `[Peer]
PublicKey = k6XBpgqzCYv9qJj1lTJGi4nzLyCWQRx1WdSXrNJvN3M=
AllowedIPs = 10.0.0.2/32`,
			wantErr: true,
			errMsg:  "configuration missing [Interface] section",
		},
		{
			name: "Missing PrivateKey",
			config: `[Interface]
Address = 10.0.0.1/24
ListenPort = 51820`,
			wantErr: true,
			errMsg:  "configuration missing PrivateKey in [Interface] section",
		},
		{
			name: "Empty Interface section",
			config: `[Interface]

[Peer]
PublicKey = k6XBpgqzCYv9qJj1lTJGi4nzLyCWQRx1WdSXrNJvN3M=`,
			wantErr: true,
			errMsg:  "empty [Interface] section",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := wg.ValidateInterfaceConfig(tc.config)

			if tc.wantErr {
				if err == nil {
					t.Errorf("Expected error but got none")
				} else if !strings.Contains(err.Error(), tc.errMsg) {
					t.Errorf("Expected error containing '%s', got '%s'", tc.errMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
			}
		})
	}
}

func TestIsValidInterfaceName(t *testing.T) {
	testCases := []struct {
		name      string
		ifaceName string
		wantValid bool
	}{
		{"Valid simple name", "wg0", true},
		{"Valid with dash", "wg-test", true},
		{"Valid with underscore", "wg_test", true},
		{"Valid mixed case", "WgTest0", true},
		{"Empty name", "", false},
		{"Too long name", "very-long-interface-name-that-exceeds-limit", false},
		{"Invalid characters", "wg@0", false},
		{"Invalid special chars", "wg.0", false},
		{"Numbers only", "123", true},
		{"Single character", "w", true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			valid := isValidInterfaceName(tc.ifaceName)
			if valid != tc.wantValid {
				t.Errorf("isValidInterfaceName(%s) = %v, want %v", tc.ifaceName, valid, tc.wantValid)
			}
		})
	}
}

func TestExtractSection(t *testing.T) {
	wg := NewWireGuardIntegration("/tmp/test-wg")

	config := `# WireGuard Configuration
[Interface]
PrivateKey = cOFA+x0hLtLycWG/56X/2pJ8kQ8XLdEQ7K8vXC3qK10=
Address = 10.0.0.1/24
ListenPort = 51820

[Peer]
PublicKey = k6XBpgqzCYv9qJj1lTJGi4nzLyCWQRx1WdSXrNJvN3M=
AllowedIPs = 10.0.0.2/32
Endpoint = 198.51.100.1:51820`

	// Test extracting Interface section
	interfaceSection := wg.extractSection(config, "Interface")
	expectedInterface := `PrivateKey = cOFA+x0hLtLycWG/56X/2pJ8kQ8XLdEQ7K8vXC3qK10=
Address = 10.0.0.1/24
ListenPort = 51820`

	if interfaceSection != expectedInterface {
		t.Errorf("Interface section mismatch.\nExpected:\n%s\nGot:\n%s", expectedInterface, interfaceSection)
	}

	// Test extracting Peer section
	peerSection := wg.extractSection(config, "Peer")
	expectedPeer := `PublicKey = k6XBpgqzCYv9qJj1lTJGi4nzLyCWQRx1WdSXrNJvN3M=
AllowedIPs = 10.0.0.2/32
Endpoint = 198.51.100.1:51820`

	if peerSection != expectedPeer {
		t.Errorf("Peer section mismatch.\nExpected:\n%s\nGot:\n%s", expectedPeer, peerSection)
	}

	// Test non-existent section
	nonExistent := wg.extractSection(config, "NonExistent")
	if nonExistent != "" {
		t.Errorf("Expected empty string for non-existent section, got: %s", nonExistent)
	}
}

func TestWireGuardIntegrationConfigOperations(t *testing.T) {
	// Create temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "wg-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	wg := NewWireGuardIntegration(tmpDir)
	ctx := context.Background()

	testInterface := "wg-test0"
	testConfig := `[Interface]
PrivateKey = cOFA+x0hLtLycWG/56X/2pJ8kQ8XLdEQ7K8vXC3qK10=
Address = 10.0.0.1/24
ListenPort = 51820

[Peer]
PublicKey = k6XBpgqzCYv9qJj1lTJGi4nzLyCWQRx1WdSXrNJvN3M=
AllowedIPs = 10.0.0.2/32`

	// Test UpdateInterfaceConfig (without restart since we don't have systemd in tests)
	err = wg.UpdateInterfaceConfig(ctx, testInterface, testConfig, false)
	if err != nil {
		t.Errorf("Failed to update interface config: %v", err)
	}

	// Verify config file was created
	configPath := filepath.Join(tmpDir, testInterface+".conf")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		t.Error("Config file was not created")
	}

	// Read and verify config content
	content, err := os.ReadFile(configPath)
	if err != nil {
		t.Errorf("Failed to read config file: %v", err)
	}

	if string(content) != testConfig {
		t.Errorf("Config content mismatch.\nExpected:\n%s\nGot:\n%s", testConfig, string(content))
	}

	// Test GetInterfaceServiceStatus
	status, err := wg.GetInterfaceServiceStatus(ctx, testInterface)
	if err != nil {
		t.Errorf("Failed to get interface status: %v", err)
	}

	if status.InterfaceName != testInterface {
		t.Errorf("Expected interface name %s, got %s", testInterface, status.InterfaceName)
	}

	if !status.ConfigExists {
		t.Error("Config should exist")
	}

	if status.ConfigPath != configPath {
		t.Errorf("Expected config path %s, got %s", configPath, status.ConfigPath)
	}
}

func TestWireGuardIntegrationStats(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "wg-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	wg := NewWireGuardIntegration(tmpDir)

	stats := wg.GetStats()
	if stats == nil {
		t.Fatal("Stats should not be nil")
	}

	// Check expected keys
	if _, exists := stats["config_directory"]; !exists {
		t.Error("Stats should contain config_directory")
	}

	if _, exists := stats["service_manager"]; !exists {
		t.Error("Stats should contain service_manager")
	}

	if configDir, ok := stats["config_directory"].(string); !ok || configDir != tmpDir {
		t.Errorf("Expected config directory %s, got %v", tmpDir, stats["config_directory"])
	}

	// Initially should have 0 config files
	if configFiles, ok := stats["config_files"].(int); !ok || configFiles != 0 {
		t.Errorf("Expected 0 config files, got %v", stats["config_files"])
	}

	// Create a config file and check stats again
	testConfig := `[Interface]
PrivateKey = test`
	configPath := filepath.Join(tmpDir, "test.conf")
	err = os.WriteFile(configPath, []byte(testConfig), 0600)
	if err != nil {
		t.Fatalf("Failed to create test config: %v", err)
	}

	stats = wg.GetStats()
	if configFiles, ok := stats["config_files"].(int); !ok || configFiles != 1 {
		t.Errorf("Expected 1 config file after creating, got %v", stats["config_files"])
	}
}

func TestDetermineHealthStatus(t *testing.T) {
	wg := NewWireGuardIntegration("/tmp/test-wg")

	testCases := []struct {
		name           string
		status         *InterfaceServiceStatus
		expectedHealth string
	}{
		{
			name: "Error status",
			status: &InterfaceServiceStatus{
				ErrorDetails: "Some error",
			},
			expectedHealth: "error",
		},
		{
			name: "Config missing",
			status: &InterfaceServiceStatus{
				ConfigExists: false,
			},
			expectedHealth: "config_missing",
		},
		{
			name: "Service unknown",
			status: &InterfaceServiceStatus{
				ConfigExists: true,
				ServiceInfo:  nil,
			},
			expectedHealth: "service_unknown",
		},
		{
			name: "Service disabled",
			status: &InterfaceServiceStatus{
				ConfigExists: true,
				ServiceInfo:  &ServiceInfo{},
				IsEnabled:    false,
			},
			expectedHealth: "disabled",
		},
		{
			name: "Service inactive",
			status: &InterfaceServiceStatus{
				ConfigExists: true,
				ServiceInfo:  &ServiceInfo{},
				IsEnabled:    true,
				IsActive:     false,
			},
			expectedHealth: "inactive",
		},
		{
			name: "Interface missing",
			status: &InterfaceServiceStatus{
				ConfigExists:    true,
				ServiceInfo:     &ServiceInfo{},
				IsEnabled:       true,
				IsActive:        true,
				InterfaceExists: false,
			},
			expectedHealth: "interface_missing",
		},
		{
			name: "Healthy",
			status: &InterfaceServiceStatus{
				ConfigExists:    true,
				ServiceInfo:     &ServiceInfo{},
				IsEnabled:       true,
				IsActive:        true,
				InterfaceExists: true,
			},
			expectedHealth: "healthy",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			health := wg.determineHealthStatus(tc.status)
			if health != tc.expectedHealth {
				t.Errorf("Expected health status %s, got %s", tc.expectedHealth, health)
			}
		})
	}
}

func TestWireGuardServiceConfigStruct(t *testing.T) {
	config := &WireGuardServiceConfig{
		InterfaceName: "wg0",
		ConfigPath:    "/etc/wireguard/wg0.conf",
		Description:   "Test WireGuard Interface",
		WantedBy:      "multi-user.target",
		After:         "network-online.target",
		Restart:       "on-failure",
		RestartSec:    5,
	}

	if config.InterfaceName != "wg0" {
		t.Errorf("Expected InterfaceName 'wg0', got %s", config.InterfaceName)
	}

	if config.RestartSec != 5 {
		t.Errorf("Expected RestartSec 5, got %d", config.RestartSec)
	}

	if config.Restart != "on-failure" {
		t.Errorf("Expected Restart 'on-failure', got %s", config.Restart)
	}
}

func TestWireGuardDeployment(t *testing.T) {
	deployment := &WireGuardDeployment{
		InterfaceName: "wg0",
		ConfigPath:    "/etc/wireguard/wg0.conf",
		Operations:    make([]*ServiceOperation, 0),
		StartTime:     time.Now(),
		Success:       true,
	}

	if deployment.InterfaceName != "wg0" {
		t.Errorf("Expected InterfaceName 'wg0', got %s", deployment.InterfaceName)
	}

	if !deployment.Success {
		t.Error("Deployment should be successful")
	}

	if deployment.Operations == nil {
		t.Error("Operations should not be nil")
	}

	// Test adding operations
	op := &ServiceOperation{
		Service:   "wg-quick@wg0",
		Operation: "start",
		Success:   true,
		Duration:  100 * time.Millisecond,
		Timestamp: time.Now(),
	}

	deployment.Operations = append(deployment.Operations, op)

	if len(deployment.Operations) != 1 {
		t.Errorf("Expected 1 operation, got %d", len(deployment.Operations))
	}

	if deployment.Operations[0].Service != "wg-quick@wg0" {
		t.Errorf("Expected operation service 'wg-quick@wg0', got %s", deployment.Operations[0].Service)
	}
}

func TestInterfaceServiceStatus(t *testing.T) {
	status := &InterfaceServiceStatus{
		InterfaceName:    "wg0",
		ServiceName:      "wg-quick@wg0",
		ConfigExists:     true,
		ConfigPath:       "/etc/wireguard/wg0.conf",
		IsEnabled:        true,
		IsActive:         true,
		HealthStatus:     "healthy",
		InterfaceExists:  true,
		NetworkNamespace: "default",
	}

	if status.InterfaceName != "wg0" {
		t.Errorf("Expected InterfaceName 'wg0', got %s", status.InterfaceName)
	}

	if !status.ConfigExists {
		t.Error("Config should exist")
	}

	if !status.IsEnabled {
		t.Error("Service should be enabled")
	}

	if !status.IsActive {
		t.Error("Service should be active")
	}

	if status.HealthStatus != "healthy" {
		t.Errorf("Expected health status 'healthy', got %s", status.HealthStatus)
	}

	if !status.InterfaceExists {
		t.Error("Interface should exist")
	}
}

// Benchmark config validation
func BenchmarkValidateInterfaceConfig(b *testing.B) {
	wg := NewWireGuardIntegration("/tmp/test-wg")

	config := `[Interface]
PrivateKey = cOFA+x0hLtLycWG/56X/2pJ8kQ8XLdEQ7K8vXC3qK10=
Address = 10.0.0.1/24
ListenPort = 51820

[Peer]
PublicKey = k6XBpgqzCYv9qJj1lTJGi4nzLyCWQRx1WdSXrNJvN3M=
AllowedIPs = 10.0.0.2/32
Endpoint = 198.51.100.1:51820

[Peer]
PublicKey = 2S7mA0vEMethttPS0n7xHiQ1JsX5PdkL6Ds8LacLKUw=
AllowedIPs = 10.0.0.3/32
Endpoint = 203.0.113.1:51820`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := wg.ValidateInterfaceConfig(config)
		if err != nil {
			b.Fatalf("Validation error: %v", err)
		}
	}
}
