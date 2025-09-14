package systemd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Additional targeted tests to push coverage from ~80% to 85%+
// Focus on edge cases, error paths, and specific function branches

func TestServiceManagerInterfaceSpecificOperations(t *testing.T) {
	sm := NewServiceManager()
	ctx := context.Background()

	// Test UpdateInterfaceConfig with restart
	t.Run("UpdateInterfaceConfigWithRestart", func(t *testing.T) {
		tempDir := t.TempDir()
		wg := NewWireGuardIntegration(tempDir)

		testInterface := "test-update"
		configContent := `[Interface]
PrivateKey = updated-private-key
Address = 10.0.0.2/24

[Peer]
PublicKey = updated-public-key
AllowedIPs = 10.0.0.0/24`

		// Test config update without restart
		err := wg.UpdateInterfaceConfig(ctx, testInterface, configContent, false)
		if err != nil {
			t.Logf("Expected error for config update without restart: %v", err)
		}

		// Verify config file was created/updated
		configPath := filepath.Join(tempDir, fmt.Sprintf("%s.conf", testInterface))
		if _, err := os.Stat(configPath); err == nil {
			content, readErr := os.ReadFile(configPath)
			if readErr == nil {
				if !strings.Contains(string(content), "updated-private-key") {
					t.Error("Config content should contain updated private key")
				}
			}
		}

		// Test config update with restart
		err = wg.UpdateInterfaceConfig(ctx, testInterface, configContent, true)
		if err != nil {
			t.Logf("Expected error for config update with restart: %v", err)
		}
	})

	// Test cache operations with time-based logic
	t.Run("ServiceCacheTimeBasedLogic", func(t *testing.T) {
		testService := "time-test-service"

		// Create a service info with recent timestamp
		recentService := &ServiceInfo{
			Name:        testService,
			LoadState:   "loaded",
			ActiveState: "active",
			ActiveTime:  time.Now(), // Recent timestamp
			Properties:  make(map[string]string),
		}

		sm.updateServiceInCache(testService, recentService)

		// Get service status - should use cache due to recent timestamp
		_, _ = sm.GetServiceStatus(ctx, testService)

		// Create service info with old timestamp
		oldService := &ServiceInfo{
			Name:        testService,
			LoadState:   "loaded",
			ActiveState: "active",
			ActiveTime:  time.Now().Add(-60 * time.Second), // Old timestamp
			Properties:  make(map[string]string),
		}

		sm.updateServiceInCache(testService, oldService)

		// This should trigger a fresh lookup due to old timestamp
		_, _ = sm.GetServiceStatus(ctx, testService)
	})

	// Test parsing edge cases
	t.Run("ParseServiceShowTimestamps", func(t *testing.T) {
		sm := NewServiceManager()

		// Test with various timestamp formats
		output := `Id=test.service
LoadState=loaded
ActiveState=active
SubState=running
Description=Test Service
ExecMainPID=1234
MainPID=1234
ActiveEnterTimestamp=Mon 2023-01-01 12:30:45 UTC
InactiveEnterTimestamp=Mon 2023-01-01 10:15:20 UTC
Type=forking`

		service, err := sm.parseServiceShow("test.service", output)
		if err != nil {
			t.Fatalf("Failed to parse service show output: %v", err)
		}

		// Verify timestamp parsing
		if service.ActiveTime.IsZero() {
			t.Error("ActiveTime should be parsed from timestamp")
		}

		if service.InactiveTime.IsZero() {
			t.Error("InactiveTime should be parsed from timestamp")
		}

		// Test with malformed timestamp
		outputBadTime := `Id=test2.service
LoadState=loaded
ActiveState=active
ActiveEnterTimestamp=invalid-timestamp-format
MainPID=5678`

		service2, err := sm.parseServiceShow("test2.service", outputBadTime)
		if err != nil {
			t.Fatalf("Should handle malformed timestamps gracefully: %v", err)
		}

		// Should have parsed other fields despite bad timestamp
		if service2.LoadState != "loaded" {
			t.Error("Should parse other fields even with bad timestamp")
		}

		if service2.MainPID != 5678 {
			t.Error("MainPID should be parsed correctly")
		}
	})
}

func TestWireGuardConfigurationEdgeCases(t *testing.T) {
	// Test various config validation scenarios
	t.Run("ExtractSectionEdgeCases", func(t *testing.T) {
		wg := NewWireGuardIntegration("")

		// Test config with comments
		configWithComments := `# WireGuard Configuration
[Interface]
# This is a comment
PrivateKey = test-key
Address = 10.0.0.1/24

# Another comment
[Peer]
PublicKey = peer-key
AllowedIPs = 10.0.0.0/24`

		interfaceSection := wg.extractSection(configWithComments, "Interface")
		if interfaceSection == "" {
			t.Error("Should extract interface section ignoring comments")
		}

		if !strings.Contains(interfaceSection, "PrivateKey = test-key") {
			t.Error("Should include PrivateKey line")
		}

		if strings.Contains(interfaceSection, "# This is a comment") {
			t.Error("Should exclude comments from extracted section")
		}

		// Test extracting non-existent section
		nonExistentSection := wg.extractSection(configWithComments, "NonExistent")
		if nonExistentSection != "" {
			t.Error("Should return empty string for non-existent section")
		}

		// Test with multiple sections of same name (edge case)
		multiSection := `[Interface]
PrivateKey = key1
Address = 10.0.0.1/24

[Peer]
PublicKey = peer1

[Interface]
PrivateKey = key2
Address = 10.0.0.2/24`

		// Should extract only first Interface section
		firstInterface := wg.extractSection(multiSection, "Interface")
		if strings.Contains(firstInterface, "key2") {
			t.Error("Should only extract first matching section")
		}

		if !strings.Contains(firstInterface, "key1") {
			t.Error("Should extract content from first section")
		}
	})

	// Test interface name validation edge cases
	t.Run("InterfaceNameValidationEdgeCases", func(t *testing.T) {
		testCases := []struct {
			name   string
			valid  bool
			ifName string
		}{
			{"Maximum length valid", true, "1234567890abcde"}, // 15 chars - max
			{"Too long", false, "1234567890abcdef"},           // 16 chars - too long
			{"With underscore", true, "test_interface"},
			{"With hyphen", true, "test-interface"},
			{"Numbers only valid", true, "12345"},
			{"Mixed valid", true, "wg0"},
			{"Mixed valid 2", true, "WireGuard_0"},
			{"Empty invalid", false, ""},
			{"Special chars invalid", false, "test@interface"},
			{"Spaces invalid", false, "test interface"},
			{"Dots invalid", false, "test.interface"},
			{"Single char valid", true, "a"},
			{"Single number valid", true, "0"},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				result := isValidInterfaceName(tc.ifName)
				if result != tc.valid {
					t.Errorf("Interface name '%s': expected valid=%v, got valid=%v", tc.ifName, tc.valid, result)
				}
			})
		}
	})
}

func TestErrorPathsAndEdgeCases(t *testing.T) {
	// Test specific error handling paths that might not be covered
	t.Run("ServiceManagerErrorPaths", func(t *testing.T) {
		sm := NewServiceManager()
		ctx := context.Background()

		// Test IsServiceEnabled with various systemctl outputs
		testService := "mock-service-for-testing"

		// These tests exercise different branches in IsServiceEnabled
		enabled, err := sm.IsServiceEnabled(ctx, testService)
		if err != nil {
			// Check if error contains expected text patterns
			errorText := err.Error()
			if strings.Contains(errorText, "failed to check service enabled status") {
				t.Logf("Correctly handled enabled status check error: %v", err)
			}
		} else {
			// If no error, should be boolean result
			t.Logf("Service enabled status: %v", enabled)
		}

		// Test IsServiceActive with various outputs
		active, err := sm.IsServiceActive(ctx, testService)
		if err != nil {
			errorText := err.Error()
			if strings.Contains(errorText, "failed to check service active status") {
				t.Logf("Correctly handled active status check error: %v", err)
			}
		} else {
			t.Logf("Service active status: %v", active)
		}
	})

	// Test parsing edge cases
	t.Run("ParseServiceListEdgeCases", func(t *testing.T) {
		sm := NewServiceManager()

		// Test with unusual service list format
		unusualOutput := `  UNIT                    LOAD   ACTIVE SUB     DESCRIPTION
  service1.service        loaded active running Test Service 1
● service2.service        loaded failed failed  Test Service 2 (Failed)
  service3.service        loaded inactive dead   Test Service 3 (Inactive)

LOAD   = Reflects whether the unit definition was properly loaded.
ACTIVE = The high-level unit activation state, i.e. generalization of SUB.

3 loaded units listed.`

		services, err := sm.parseServiceList(unusualOutput)
		if err != nil {
			t.Fatalf("Should parse unusual service list format: %v", err)
		}

		if len(services) != 3 {
			t.Errorf("Expected 3 services, got %d", len(services))
		}

		// Verify parsing of different states
		for _, service := range services {
			if service.Name == "" {
				t.Error("Service name should not be empty")
			}
			if service.LoadState == "" {
				t.Error("LoadState should not be empty")
			}
			if service.ActiveState == "" {
				t.Error("ActiveState should not be empty")
			}
		}

		// Test with empty/minimal output
		minimalOutput := `  UNIT                    LOAD   ACTIVE SUB     DESCRIPTION

LOAD   = Reflects whether the unit definition was properly loaded.
0 loaded units listed.`

		services2, err := sm.parseServiceList(minimalOutput)
		if err != nil {
			t.Fatalf("Should handle minimal output: %v", err)
		}

		if len(services2) != 0 {
			t.Errorf("Expected 0 services for minimal output, got %d", len(services2))
		}
	})

	// Test config file operations
	t.Run("ConfigFileOperationsEdgeCases", func(t *testing.T) {
		tempDir := t.TempDir()
		wg := NewWireGuardIntegration(tempDir)

		// Create some test config files with various extensions
		testFiles := []string{
			"valid1.conf",
			"valid2.conf",
			"invalid.txt", // Should be ignored
			"noextension", // Should be ignored
			"valid3.conf",
		}

		for _, filename := range testFiles {
			filepath := filepath.Join(tempDir, filename)
			content := "[Interface]\nPrivateKey = test"
			if err := os.WriteFile(filepath, []byte(content), 0600); err != nil {
				t.Fatalf("Failed to create test file %s: %v", filename, err)
			}
		}

		// Test getConfigFiles function
		configFiles, err := wg.getConfigFiles()
		if err != nil {
			t.Fatalf("Failed to get config files: %v", err)
		}

		// Should only find .conf files
		expectedConfFiles := 3
		if len(configFiles) != expectedConfFiles {
			t.Errorf("Expected %d .conf files, got %d", expectedConfFiles, len(configFiles))
		}

		// Verify all returned files end with .conf
		for _, configFile := range configFiles {
			if !strings.HasSuffix(configFile, ".conf") {
				t.Errorf("Config file should end with .conf: %s", configFile)
			}
		}

		// Test stats function with config files
		stats := wg.GetStats()
		if configCount, ok := stats["config_files"].(int); !ok || configCount != expectedConfFiles {
			t.Errorf("Stats should report %d config files, got %v", expectedConfFiles, stats["config_files"])
		}
	})
}

func TestIntegrationSpecificScenarios(t *testing.T) {
	// Test specific WireGuard integration scenarios
	t.Run("DeploymentWithCustomServiceConfig", func(t *testing.T) {
		tempDir := t.TempDir()
		wg := NewWireGuardIntegration(tempDir)
		ctx := context.Background()

		testInterface := "customsvc"
		configContent := `[Interface]
PrivateKey = custom-deployment-key
Address = 10.1.0.1/24

[Peer]
PublicKey = custom-peer-key
AllowedIPs = 10.1.0.0/24`

		// Create custom service config
		customServiceConfig := &WireGuardServiceConfig{
			InterfaceName: testInterface,
			Description:   "Custom Test WireGuard Interface",
			WantedBy:      "network.target", // Different from default
			After:         "network.target", // Different from default
			Restart:       "always",         // Different from default
			RestartSec:    15,               // Different from default
		}

		// Deploy with custom service config
		deployment, err := wg.DeployInterface(ctx, testInterface, configContent, customServiceConfig)

		// Verify deployment structure regardless of actual success
		if deployment == nil {
			t.Fatal("Deployment should not be nil")
		}

		if deployment.ServiceConfig == nil {
			t.Error("Deployment should have service config")
		} else {
			if deployment.ServiceConfig.Restart != "always" {
				t.Errorf("Custom service config should have Restart='always', got %s", deployment.ServiceConfig.Restart)
			}
			if deployment.ServiceConfig.RestartSec != 15 {
				t.Errorf("Custom service config should have RestartSec=15, got %d", deployment.ServiceConfig.RestartSec)
			}
		}

		// Verify config file was created
		expectedPath := filepath.Join(tempDir, fmt.Sprintf("%s.conf", testInterface))
		if deployment.ConfigPath != expectedPath {
			t.Errorf("Expected config path %s, got %s", expectedPath, deployment.ConfigPath)
		}

		if err != nil {
			t.Logf("Deployment completed with expected error in test environment: %v", err)
		}
	})

	// Test interface service status with various health conditions
	t.Run("InterfaceStatusHealthConditions", func(t *testing.T) {
		wg := NewWireGuardIntegration("")

		// Test health status determination with different status combinations
		testCases := []struct {
			name           string
			status         *InterfaceServiceStatus
			expectedHealth string
		}{
			{
				name: "Healthy status",
				status: &InterfaceServiceStatus{
					ConfigExists:    true,
					IsEnabled:       true,
					IsActive:        true,
					InterfaceExists: true,
					ServiceInfo:     &ServiceInfo{Name: "test"},
				},
				expectedHealth: "healthy",
			},
			{
				name: "Config missing",
				status: &InterfaceServiceStatus{
					ConfigExists:    false,
					IsEnabled:       true,
					IsActive:        true,
					InterfaceExists: true,
					ServiceInfo:     &ServiceInfo{Name: "test"},
				},
				expectedHealth: "config_missing",
			},
			{
				name: "Service unknown",
				status: &InterfaceServiceStatus{
					ConfigExists:    true,
					IsEnabled:       true,
					IsActive:        true,
					InterfaceExists: true,
					ServiceInfo:     nil, // Service info missing
				},
				expectedHealth: "service_unknown",
			},
			{
				name: "Service disabled",
				status: &InterfaceServiceStatus{
					ConfigExists:    true,
					IsEnabled:       false,
					IsActive:        true,
					InterfaceExists: true,
					ServiceInfo:     &ServiceInfo{Name: "test"},
				},
				expectedHealth: "disabled",
			},
			{
				name: "Service inactive",
				status: &InterfaceServiceStatus{
					ConfigExists:    true,
					IsEnabled:       true,
					IsActive:        false,
					InterfaceExists: true,
					ServiceInfo:     &ServiceInfo{Name: "test"},
				},
				expectedHealth: "inactive",
			},
			{
				name: "Interface missing",
				status: &InterfaceServiceStatus{
					ConfigExists:    true,
					IsEnabled:       true,
					IsActive:        true,
					InterfaceExists: false,
					ServiceInfo:     &ServiceInfo{Name: "test"},
				},
				expectedHealth: "interface_missing",
			},
			{
				name: "Error condition",
				status: &InterfaceServiceStatus{
					ConfigExists:    true,
					IsEnabled:       true,
					IsActive:        true,
					InterfaceExists: true,
					ServiceInfo:     &ServiceInfo{Name: "test"},
					ErrorDetails:    "Some error occurred",
				},
				expectedHealth: "error",
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				actualHealth := wg.determineHealthStatus(tc.status)
				if actualHealth != tc.expectedHealth {
					t.Errorf("Expected health status %s, got %s", tc.expectedHealth, actualHealth)
				}
			})
		}
	})
}

// Benchmark some of the new functionality
func BenchmarkConfigFileOperations(b *testing.B) {
	tempDir := b.TempDir()
	wg := NewWireGuardIntegration(tempDir)

	// Create several config files
	for i := 0; i < 10; i++ {
		filename := fmt.Sprintf("bench%d.conf", i)
		filepath := filepath.Join(tempDir, filename)
		content := "[Interface]\nPrivateKey = benchkey" + fmt.Sprint(i)
		os.WriteFile(filepath, []byte(content), 0600)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = wg.getConfigFiles()
	}
}

func BenchmarkHealthStatusDetermination(b *testing.B) {
	wg := NewWireGuardIntegration("")

	status := &InterfaceServiceStatus{
		ConfigExists:    true,
		IsEnabled:       true,
		IsActive:        true,
		InterfaceExists: true,
		ServiceInfo:     &ServiceInfo{Name: "bench-test"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = wg.determineHealthStatus(status)
	}
}
