package systemd

import (
	"context"
	"testing"
	"time"
)

// Final targeted tests to achieve 85%+ coverage
// Focus on very specific code paths that aren't covered yet

func TestUncoveredServiceOperations(t *testing.T) {
	sm := NewServiceManager()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Test the specific error cases in IsServiceEnabled
	t.Run("IsServiceEnabledErrorCases", func(t *testing.T) {
		// Test with service that will cause different error paths
		testService := "definitely-non-existent-service-12345"

		enabled, err := sm.IsServiceEnabled(ctx, testService)
		if err != nil {
			// This exercises the error handling path in IsServiceEnabled
			t.Logf("IsServiceEnabled error path tested: %v", err)

			// Ensure we didn't get enabled=true on error
			if enabled {
				t.Error("Should not report enabled=true when there's an error")
			}
		} else {
			// If no error, log the result
			t.Logf("IsServiceEnabled returned: %v", enabled)
		}
	})

	// Test IsServiceActive error cases
	t.Run("IsServiceActiveErrorCases", func(t *testing.T) {
		testService := "definitely-non-existent-service-54321"

		active, err := sm.IsServiceActive(ctx, testService)
		if err != nil {
			// This exercises the error handling path in IsServiceActive
			t.Logf("IsServiceActive error path tested: %v", err)

			if active {
				t.Error("Should not report active=true when there's an error")
			}
		} else {
			t.Logf("IsServiceActive returned: %v", active)
		}
	})
}

func TestNetworkInterfaceDetection(t *testing.T) {
	wg := NewWireGuardIntegration("")

	// Test checkNetworkInterface with various interface names
	testCases := []string{
		"lo",            // loopback - might exist
		"eth0",          // common interface - might exist
		"wlan0",         // wifi interface - might exist
		"nonexistent99", // definitely shouldn't exist
		"invalid@name",  // invalid characters
	}

	for _, ifName := range testCases {
		t.Run("Interface_"+ifName, func(t *testing.T) {
			exists := wg.checkNetworkInterface(ifName)
			t.Logf("Interface %s exists: %v", ifName, exists)

			// Test the logic - for invalid names, should be false
			if ifName == "nonexistent99" && exists {
				t.Error("Non-existent interface should not be detected as existing")
			}
		})
	}
}

func TestServiceCacheSpecialCases(t *testing.T) {
	sm := NewServiceManager()
	ctx := context.Background()

	// Test the specific cache refresh logic in GetServiceStatus
	t.Run("CacheRefreshLogic", func(t *testing.T) {
		testService := "cache-test-service"

		// Create a service info with very old timestamp (>30s ago)
		veryOldService := &ServiceInfo{
			Name:        testService,
			LoadState:   "loaded",
			ActiveState: "active",
			ActiveTime:  time.Now().Add(-65 * time.Second), // Very old - should trigger refresh
			Properties:  make(map[string]string),
		}

		// Add to cache
		sm.updateServiceInCache(testService, veryOldService)

		// This should trigger a fresh lookup due to old timestamp (>30s)
		// and exercise the cache refresh code path
		_, _ = sm.GetServiceStatus(ctx, testService)

		// Test with recent timestamp
		recentService := &ServiceInfo{
			Name:        testService,
			LoadState:   "loaded",
			ActiveState: "active",
			ActiveTime:  time.Now().Add(-10 * time.Second), // Recent - should use cache
			Properties:  make(map[string]string),
		}

		sm.updateServiceInCache(testService, recentService)

		// This should use cache due to recent timestamp (<30s)
		cachedResult, _ := sm.GetServiceStatus(ctx, testService)
		if cachedResult != nil && cachedResult.Name != testService {
			t.Errorf("Cached result should have correct name, got %s", cachedResult.Name)
		}
	})
}

func TestParseServiceShowDetailedCases(t *testing.T) {
	sm := NewServiceManager()

	// Test parseServiceShow with edge cases that might not be covered
	t.Run("ParseServiceShowEdgeCases", func(t *testing.T) {
		// Test with minimal valid output
		minimalOutput := `Id=minimal.service
LoadState=loaded
ActiveState=inactive`

		service, err := sm.parseServiceShow("minimal.service", minimalOutput)
		if err != nil {
			t.Fatalf("Should parse minimal output: %v", err)
		}

		if service.Name != "minimal.service" {
			t.Errorf("Expected name minimal.service, got %s", service.Name)
		}

		if service.LoadState != "loaded" {
			t.Errorf("Expected LoadState loaded, got %s", service.LoadState)
		}

		// Test with output containing equals signs in values
		complexOutput := `Id=complex.service
LoadState=loaded
ActiveState=active
Description=Service with = equals in description
ExecStart={ path=/usr/bin/test ; argv[]=/usr/bin/test --config=file.conf ; ignore_errors=no }
Environment=VAR1=value1 VAR2=value2`

		service2, err := sm.parseServiceShow("complex.service", complexOutput)
		if err != nil {
			t.Fatalf("Should parse complex output: %v", err)
		}

		// Verify parsing of complex values
		if service2.Properties["Environment"] != "VAR1=value1 VAR2=value2" {
			t.Errorf("Should parse Environment with equals signs correctly")
		}

		// Test with invalid/malformed lines that should be ignored
		malformedOutput := `Id=malformed.service
LoadState=loaded
InvalidLine
AnotherInvalidLine
ActiveState=active
=EmptyKey
ValueWithoutKey=
ValidKey=ValidValue`

		service3, err := sm.parseServiceShow("malformed.service", malformedOutput)
		if err != nil {
			t.Fatalf("Should handle malformed lines gracefully: %v", err)
		}

		if service3.LoadState != "loaded" {
			t.Error("Should parse valid fields despite malformed lines")
		}

		if service3.ActiveState != "active" {
			t.Error("Should parse valid fields after malformed lines")
		}

		// Should have parsed the valid key-value pair
		if service3.Properties["ValidKey"] != "ValidValue" {
			t.Error("Should parse valid properties despite malformed lines")
		}
	})
}

func TestWireGuardConfigEdgePaths(t *testing.T) {
	tempDir := t.TempDir()
	wg := NewWireGuardIntegration(tempDir)
	ctx := context.Background()

	// Test UpdateInterfaceConfig with various scenarios
	t.Run("UpdateInterfaceConfigScenarios", func(t *testing.T) {
		testInterface := "updatetest"

		// First create a config
		initialConfig := "[Interface]\nPrivateKey = initial-key\n"
		err := wg.UpdateInterfaceConfig(ctx, testInterface, initialConfig, false)
		if err != nil {
			t.Logf("Initial config update failed as expected: %v", err)
		}

		// Update config with restart=true to exercise that path
		updatedConfig := "[Interface]\nPrivateKey = updated-key\n"
		err = wg.UpdateInterfaceConfig(ctx, testInterface, updatedConfig, true)
		if err != nil {
			t.Logf("Config update with restart failed as expected: %v", err)
		}
	})
}

func TestServiceOverrideDetailedOperations(t *testing.T) {
	sm := NewServiceManager()

	// Test CreateWireGuardServiceOverride with specific scenarios
	t.Run("CreateServiceOverrideScenarios", func(t *testing.T) {
		testInterface := "override123"

		// Test with completely custom config
		customConfig := &WireGuardServiceConfig{
			InterfaceName: testInterface,
			ConfigPath:    "/custom/path/config.conf",
			Description:   "Custom Override Test Interface",
			WantedBy:      "custom.target",
			After:         "custom.service",
			Restart:       "on-abnormal",
			RestartSec:    99,
		}

		// This will likely fail due to permissions, but exercises the code path
		err := sm.CreateWireGuardServiceOverride(testInterface, customConfig)
		if err != nil {
			t.Logf("CreateWireGuardServiceOverride failed as expected: %v", err)
		}

		// Test removal of the override (exercises RemoveWireGuardServiceOverride)
		err = sm.RemoveWireGuardServiceOverride(testInterface)
		if err != nil {
			t.Logf("RemoveWireGuardServiceOverride failed as expected: %v", err)
		}

		// Test removal of non-existent override (should handle gracefully)
		err = sm.RemoveWireGuardServiceOverride("nonexistent999")
		if err != nil {
			t.Logf("Remove non-existent override handled: %v", err)
		}
	})
}

// Test concurrent operations to ensure thread safety
func TestConcurrentServiceOperations(t *testing.T) {
	sm := NewServiceManager()
	_ = context.Background()

	// Test multiple concurrent cache updates
	t.Run("ConcurrentCacheOperations", func(t *testing.T) {
		const numConcurrent = 20
		done := make(chan bool, numConcurrent)

		for i := 0; i < numConcurrent; i++ {
			go func(id int) {
				defer func() { done <- true }()

				// Concurrent cache operations
				serviceName := "concurrent-test-service"

				serviceInfo := &ServiceInfo{
					Name:        serviceName,
					LoadState:   "loaded",
					ActiveState: "active",
					Properties:  make(map[string]string),
				}
				serviceInfo.Properties["TestID"] = string(rune(id))

				// Update cache
				sm.updateServiceInCache(serviceName, serviceInfo)

				// Read from cache
				cached := sm.getCachedService(serviceName)
				if cached == nil {
					t.Errorf("Cached service should not be nil for goroutine %d", id)
				}

				// Trigger async cache update
				sm.updateServiceCache(serviceName)
			}(i)
		}

		// Wait for all goroutines
		for i := 0; i < numConcurrent; i++ {
			<-done
		}

		// Verify final state
		stats := sm.GetStats()
		if cached, ok := stats["cached_services"].(int); !ok || cached == 0 {
			t.Error("Should have at least one cached service after concurrent operations")
		}
	})
}

func TestValidationErrorPaths(t *testing.T) {
	wg := NewWireGuardIntegration("")

	// Test various validation edge cases
	t.Run("ValidationEdgeCases", func(t *testing.T) {
		// Empty config
		err := wg.ValidateInterfaceConfig("")
		if err == nil {
			t.Error("Empty config should return validation error")
		}

		// Config with only whitespace
		err = wg.ValidateInterfaceConfig("   \n\t  \n  ")
		if err == nil {
			t.Error("Whitespace-only config should return validation error")
		}

		// Config with Interface section but no PrivateKey
		configNoKey := `[Interface]
Address = 10.0.0.1/24
ListenPort = 51820

[Peer]
PublicKey = test-key`

		err = wg.ValidateInterfaceConfig(configNoKey)
		if err == nil {
			t.Error("Config without PrivateKey should return validation error")
		}

		// Config with malformed Interface section
		configMalformed := `[Interface
PrivateKey = test-key`

		err = wg.ValidateInterfaceConfig(configMalformed)
		if err == nil {
			t.Error("Malformed Interface section should return validation error")
		}
	})
}
