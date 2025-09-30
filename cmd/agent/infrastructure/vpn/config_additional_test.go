package vpn

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadNetworkConstants(t *testing.T) {
	// Create temporary directory for test
	tempDir := t.TempDir()
	originalWd, _ := os.Getwd()
	defer os.Chdir(originalWd)

	// Change to temp directory to control file lookup
	os.Chdir(tempDir)

	t.Run("load from network-constants.json", func(t *testing.T) {
		// Create config directory and file
		configDir := "config"
		os.MkdirAll(configDir, 0755)

		networkConfig := NetworkConstants{
			LatencyGateways: []string{"192.168.1.1", "10.0.0.1", "172.16.0.1"},
		}

		data, _ := json.Marshal(networkConfig)
		configFile := filepath.Join(configDir, "network-constants.json")
		os.WriteFile(configFile, data, 0644)

		gateways, err := loadNetworkConstants()
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		expectedGateways := []string{"192.168.1.1", "10.0.0.1", "172.16.0.1"}
		if len(gateways) != len(expectedGateways) {
			t.Fatalf("Expected %d gateways, got %d", len(expectedGateways), len(gateways))
		}

		for i, expected := range expectedGateways {
			if gateways[i] != expected {
				t.Errorf("Expected gateway[%d] = %s, got %s", i, expected, gateways[i])
			}
		}

		// Cleanup
		os.RemoveAll(configDir)
	})

	t.Run("fallback to fallback_targets.json when network-constants.json missing", func(t *testing.T) {
		// Create fallback config
		configDir := "config"
		os.MkdirAll(configDir, 0755)

		fallbackConfig := FallbackTargets{
			LatencyGateways: []string{"fallback1.example.com", "fallback2.example.com"},
			DNSServers:      []string{"8.8.8.8", "1.1.1.1"},
			Description:     "Test fallback configuration",
		}

		data, _ := json.Marshal(fallbackConfig)
		fallbackFile := filepath.Join(configDir, "fallback_targets.json")
		os.WriteFile(fallbackFile, data, 0644)

		gateways, err := loadNetworkConstants()
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		expected := []string{"fallback1.example.com", "fallback2.example.com"}
		if len(gateways) != len(expected) {
			t.Fatalf("Expected %d gateways, got %d", len(expected), len(gateways))
		}

		for i, expectedGW := range expected {
			if gateways[i] != expectedGW {
				t.Errorf("Expected gateway[%d] = %s, got %s", i, expectedGW, gateways[i])
			}
		}

		// Cleanup
		os.RemoveAll(configDir)
	})

	t.Run("emergency fallback when no config files exist", func(t *testing.T) {
		// Ensure no config files exist
		os.RemoveAll("config")
		os.RemoveAll("../config")
		os.RemoveAll("../../config")
		os.RemoveAll("../../../config")

		gateways, err := loadNetworkConstants()
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		// Should get emergency fallback
		expected := []string{"8.8.8.8", "1.1.1.1"}
		if len(gateways) != len(expected) {
			t.Fatalf("Expected %d gateways, got %d", len(expected), len(gateways))
		}

		for i, expectedGW := range expected {
			if gateways[i] != expectedGW {
				t.Errorf("Expected gateway[%d] = %s, got %s", i, expectedGW, gateways[i])
			}
		}
	})

	t.Run("fallback on invalid JSON in network-constants.json", func(t *testing.T) {
		configDir := "config"
		os.MkdirAll(configDir, 0755)

		// Create invalid JSON file
		configFile := filepath.Join(configDir, "network-constants.json")
		os.WriteFile(configFile, []byte("invalid json content"), 0644)

		// Create valid fallback file
		fallbackConfig := FallbackTargets{
			LatencyGateways: []string{"fallback.test.com"},
		}
		data, _ := json.Marshal(fallbackConfig)
		fallbackFile := filepath.Join(configDir, "fallback_targets.json")
		os.WriteFile(fallbackFile, data, 0644)

		gateways, err := loadNetworkConstants()
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		// Should get fallback gateways
		if len(gateways) != 1 || gateways[0] != "fallback.test.com" {
			t.Errorf("Expected fallback gateways, got %v", gateways)
		}

		// Cleanup
		os.RemoveAll(configDir)
	})

	t.Run("fallback on empty latency gateways", func(t *testing.T) {
		configDir := "config"
		os.MkdirAll(configDir, 0755)

		// Create network config with empty gateways
		networkConfig := NetworkConstants{
			LatencyGateways: []string{}, // Empty array
		}

		data, _ := json.Marshal(networkConfig)
		configFile := filepath.Join(configDir, "network-constants.json")
		os.WriteFile(configFile, data, 0644)

		gateways, err := loadNetworkConstants()
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		// Should get emergency fallback
		expected := []string{"8.8.8.8", "1.1.1.1"}
		if len(gateways) != len(expected) {
			t.Fatalf("Expected %d gateways, got %d", len(expected), len(gateways))
		}

		for i, expectedGW := range expected {
			if gateways[i] != expectedGW {
				t.Errorf("Expected gateway[%d] = %s, got %s", i, expectedGW, gateways[i])
			}
		}

		// Cleanup
		os.RemoveAll(configDir)
	})
}

func TestLoadFallbackGateways(t *testing.T) {
	tempDir := t.TempDir()
	originalWd, _ := os.Getwd()
	defer os.Chdir(originalWd)

	os.Chdir(tempDir)

	t.Run("load from fallback_targets.json", func(t *testing.T) {
		configDir := "config"
		os.MkdirAll(configDir, 0755)

		fallbackConfig := FallbackTargets{
			LatencyGateways: []string{"gw1.test.com", "gw2.test.com"},
			DNSServers:      []string{"ns1.test.com", "ns2.test.com"},
			Description:     "Test configuration",
		}

		data, _ := json.Marshal(fallbackConfig)
		fallbackFile := filepath.Join(configDir, "fallback_targets.json")
		os.WriteFile(fallbackFile, data, 0644)

		gateways := loadFallbackGateways()

		expected := []string{"gw1.test.com", "gw2.test.com"}
		if len(gateways) != len(expected) {
			t.Fatalf("Expected %d gateways, got %d", len(expected), len(gateways))
		}

		for i, expectedGW := range expected {
			if gateways[i] != expectedGW {
				t.Errorf("Expected gateway[%d] = %s, got %s", i, expectedGW, gateways[i])
			}
		}

		// Cleanup
		os.RemoveAll(configDir)
	})

	t.Run("emergency fallback when file not found", func(t *testing.T) {
		// Ensure no fallback files exist
		os.RemoveAll("config")
		os.RemoveAll("../config")
		os.RemoveAll("../../config")
		os.RemoveAll("../../../config")

		gateways := loadFallbackGateways()

		expected := []string{"8.8.8.8", "1.1.1.1"}
		if len(gateways) != len(expected) {
			t.Fatalf("Expected %d gateways, got %d", len(expected), len(gateways))
		}

		for i, expectedGW := range expected {
			if gateways[i] != expectedGW {
				t.Errorf("Expected gateway[%d] = %s, got %s", i, expectedGW, gateways[i])
			}
		}
	})

	t.Run("emergency fallback on invalid JSON", func(t *testing.T) {
		configDir := "config"
		os.MkdirAll(configDir, 0755)

		fallbackFile := filepath.Join(configDir, "fallback_targets.json")
		os.WriteFile(fallbackFile, []byte("invalid json"), 0644)

		gateways := loadFallbackGateways()

		expected := []string{"8.8.8.8", "1.1.1.1"}
		if len(gateways) != len(expected) {
			t.Fatalf("Expected %d gateways, got %d", len(expected), len(gateways))
		}

		// Cleanup
		os.RemoveAll(configDir)
	})

	t.Run("emergency fallback on empty latency gateways", func(t *testing.T) {
		configDir := "config"
		os.MkdirAll(configDir, 0755)

		fallbackConfig := FallbackTargets{
			LatencyGateways: []string{}, // Empty
			DNSServers:      []string{"ns1.test.com"},
		}

		data, _ := json.Marshal(fallbackConfig)
		fallbackFile := filepath.Join(configDir, "fallback_targets.json")
		os.WriteFile(fallbackFile, data, 0644)

		gateways := loadFallbackGateways()

		expected := []string{"8.8.8.8", "1.1.1.1"}
		if len(gateways) != len(expected) {
			t.Fatalf("Expected %d gateways, got %d", len(expected), len(gateways))
		}

		// Cleanup
		os.RemoveAll(configDir)
	})
}

func TestConfigLoader(t *testing.T) {
	tempDir := t.TempDir()

	t.Run("NewConfigLoader", func(t *testing.T) {
		loader := NewConfigLoader()
		if loader == nil {
			t.Fatal("Expected loader to be created")
		}
		if loader.configPath != "config" {
			t.Errorf("Expected config path 'config', got '%s'", loader.configPath)
		}
	})

	t.Run("LoadFallbackTargets success", func(t *testing.T) {
		loader := &ConfigLoader{configPath: tempDir}

		fallbackConfig := FallbackTargets{
			DNSServers:      []string{"dns1.test.com", "dns2.test.com"},
			LatencyGateways: []string{"gw1.test.com"},
			Description:     "Test fallback",
		}

		data, _ := json.Marshal(fallbackConfig)
		fallbackFile := filepath.Join(tempDir, "fallback_targets.json")
		os.WriteFile(fallbackFile, data, 0644)

		dnsServers, err := loader.LoadFallbackTargets()
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		expected := []string{"dns1.test.com", "dns2.test.com"}
		if len(dnsServers) != len(expected) {
			t.Fatalf("Expected %d DNS servers, got %d", len(expected), len(dnsServers))
		}

		for i, expectedDNS := range expected {
			if dnsServers[i] != expectedDNS {
				t.Errorf("Expected DNS[%d] = %s, got %s", i, expectedDNS, dnsServers[i])
			}
		}
	})

	t.Run("LoadFallbackTargets file not found", func(t *testing.T) {
		loader := &ConfigLoader{configPath: filepath.Join(tempDir, "nonexistent")}

		dnsServers, err := loader.LoadFallbackTargets()
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		expected := []string{"8.8.8.8", "1.1.1.1"}
		if len(dnsServers) != len(expected) {
			t.Fatalf("Expected %d DNS servers, got %d", len(expected), len(dnsServers))
		}
	})

	t.Run("LoadFallbackTargets invalid JSON", func(t *testing.T) {
		loader := &ConfigLoader{configPath: tempDir}

		fallbackFile := filepath.Join(tempDir, "fallback_targets.json")
		os.WriteFile(fallbackFile, []byte("invalid json content"), 0644)

		dnsServers, err := loader.LoadFallbackTargets()
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		expected := []string{"8.8.8.8", "1.1.1.1"}
		if len(dnsServers) != len(expected) {
			t.Fatalf("Expected %d DNS servers, got %d", len(expected), len(dnsServers))
		}
	})

	t.Run("LoadGatewayConfig success", func(t *testing.T) {
		loader := &ConfigLoader{configPath: tempDir}

		gatewayConfig := GatewayConfig{}
		gatewayConfig.GatewayCandidates.StandardIPs = []string{".1", ".254"}
		gatewayConfig.GatewayCandidates.TimeoutSeconds = 5
		gatewayConfig.GatewayCandidates.CacheIntervalMins = 10
		gatewayConfig.PingConfig.Count = 3
		gatewayConfig.PingConfig.TimeoutSeconds = 3
		gatewayConfig.PingConfig.Command = "ping"

		data, _ := json.Marshal(gatewayConfig)
		configFile := filepath.Join(tempDir, "gateway_config.json")
		os.WriteFile(configFile, data, 0644)

		config, err := loader.LoadGatewayConfig()
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		if config.GatewayCandidates.TimeoutSeconds != 5 {
			t.Errorf("Expected timeout 5, got %d", config.GatewayCandidates.TimeoutSeconds)
		}
		if config.PingConfig.Count != 3 {
			t.Errorf("Expected ping count 3, got %d", config.PingConfig.Count)
		}
	})

	t.Run("LoadGatewayConfig file not found", func(t *testing.T) {
		loader := &ConfigLoader{configPath: filepath.Join(tempDir, "nonexistent")}

		config, err := loader.LoadGatewayConfig()
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		// Should get default configuration
		if config.GatewayCandidates.TimeoutSeconds != 2 {
			t.Errorf("Expected default timeout 2, got %d", config.GatewayCandidates.TimeoutSeconds)
		}
		if config.PingConfig.Count != 1 {
			t.Errorf("Expected default ping count 1, got %d", config.PingConfig.Count)
		}
	})

	t.Run("LoadGatewayConfig invalid JSON", func(t *testing.T) {
		loader := &ConfigLoader{configPath: tempDir}

		configFile := filepath.Join(tempDir, "gateway_config.json")
		os.WriteFile(configFile, []byte("invalid json"), 0644)

		config, err := loader.LoadGatewayConfig()
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		// Should get default configuration
		if config.GatewayCandidates.TimeoutSeconds != 2 {
			t.Errorf("Expected default timeout 2, got %d", config.GatewayCandidates.TimeoutSeconds)
		}
	})
}

func TestGatewayConfigMethods(t *testing.T) {
	t.Run("GetCacheInterval", func(t *testing.T) {
		config := &GatewayConfig{}
		config.GatewayCandidates.CacheIntervalMins = 15

		interval := config.GetCacheInterval()
		expected := 15 * time.Minute

		if interval != expected {
			t.Errorf("Expected cache interval %v, got %v", expected, interval)
		}
	})

	t.Run("GetCacheInterval zero value", func(t *testing.T) {
		config := &GatewayConfig{}
		config.GatewayCandidates.CacheIntervalMins = 0

		interval := config.GetCacheInterval()
		expected := 0 * time.Minute

		if interval != expected {
			t.Errorf("Expected cache interval %v, got %v", expected, interval)
		}
	})
}

func TestFallbackTargetsStructure(t *testing.T) {
	t.Run("FallbackTargets JSON marshaling", func(t *testing.T) {
		config := FallbackTargets{
			DNSServers:      []string{"dns1.example.com", "dns2.example.com"},
			LatencyGateways: []string{"gw1.example.com", "gw2.example.com"},
			Description:     "Test configuration for marshaling",
		}

		data, err := json.Marshal(config)
		if err != nil {
			t.Fatalf("Failed to marshal FallbackTargets: %v", err)
		}

		var unmarshaled FallbackTargets
		err = json.Unmarshal(data, &unmarshaled)
		if err != nil {
			t.Fatalf("Failed to unmarshal FallbackTargets: %v", err)
		}

		if len(unmarshaled.DNSServers) != 2 {
			t.Errorf("Expected 2 DNS servers, got %d", len(unmarshaled.DNSServers))
		}
		if len(unmarshaled.LatencyGateways) != 2 {
			t.Errorf("Expected 2 latency gateways, got %d", len(unmarshaled.LatencyGateways))
		}
		if unmarshaled.Description != config.Description {
			t.Errorf("Expected description '%s', got '%s'", config.Description, unmarshaled.Description)
		}
	})
}
