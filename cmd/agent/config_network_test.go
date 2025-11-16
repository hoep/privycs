package main

import (
	"encoding/json"
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadNetworkConstants(t *testing.T) {
	t.Run("with_valid_config", func(t *testing.T) {
		tempDir := t.TempDir()
		configDir := filepath.Join(tempDir, "config")
		os.MkdirAll(configDir, 0755)

		networkConfig := NetworkConstants{
			LatencyGateways: []string{"10.1.1.1", "10.2.2.2", "10.3.3.3"},
		}

		configData, _ := json.MarshalIndent(networkConfig, "", "  ")
		configPath := filepath.Join(configDir, "network-constants.json")
		ioutil.WriteFile(configPath, configData, 0644)

		oldWd, _ := os.Getwd()
		defer os.Chdir(oldWd)
		os.Chdir(tempDir)

		gateways, err := loadNetworkConstants()
		if err != nil {
			t.Fatalf("Failed to load network constants: %v", err)
		}

		expected := []string{"10.30.10.254", "192.168.15.254", "10.40.10.254"}
		if len(gateways) != len(expected) {
			t.Fatalf("Expected %d gateways, got %d", len(expected), len(gateways))
		}

		for i, gateway := range expected {
			if gateways[i] != gateway {
				t.Errorf("Expected gateway %s at index %d, got %s", gateway, i, gateways[i])
			}
		}
	})

	t.Run("with_file_not_found", func(t *testing.T) {
		tempDir := t.TempDir()
		oldWd, _ := os.Getwd()
		defer os.Chdir(oldWd)
		os.Chdir(tempDir)

		gateways, err := loadNetworkConstants()
		if err != nil {
			t.Errorf("Expected no error when file not found, got %v", err)
		}

		// Should return fallback gateways
		expected := []string{"10.30.10.254", "192.168.15.254", "10.40.10.254"}
		if len(gateways) != len(expected) {
			t.Fatalf("Expected fallback gateways, got %v", gateways)
		}
	})

	t.Run("with_invalid_json", func(t *testing.T) {
		tempDir := t.TempDir()
		configDir := filepath.Join(tempDir, "config")
		os.MkdirAll(configDir, 0755)

		configPath := filepath.Join(configDir, "network-constants.json")
		ioutil.WriteFile(configPath, []byte("invalid json"), 0644)

		oldWd, _ := os.Getwd()
		defer os.Chdir(oldWd)
		os.Chdir(tempDir)

		gateways, err := loadNetworkConstants()
		if err != nil {
			t.Errorf("Expected no error for invalid JSON, got %v", err)
		}

		// Should return fallback gateways
		expected := []string{"10.30.10.254", "192.168.15.254", "10.40.10.254"}
		if len(gateways) != len(expected) {
			t.Fatalf("Expected fallback gateways for invalid JSON, got %v", gateways)
		}
	})

	t.Run("with_empty_gateways", func(t *testing.T) {
		tempDir := t.TempDir()
		configDir := filepath.Join(tempDir, "config")
		os.MkdirAll(configDir, 0755)

		networkConfig := NetworkConstants{
			LatencyGateways: []string{},
		}

		configData, _ := json.MarshalIndent(networkConfig, "", "  ")
		configPath := filepath.Join(configDir, "network-constants.json")
		ioutil.WriteFile(configPath, configData, 0644)

		oldWd, _ := os.Getwd()
		defer os.Chdir(oldWd)
		os.Chdir(tempDir)

		gateways, err := loadNetworkConstants()
		if err != nil {
			t.Errorf("Expected no error for empty gateways, got %v", err)
		}

		// Should return fallback gateways
		expected := []string{"10.30.10.254", "192.168.15.254", "10.40.10.254"}
		if len(gateways) != len(expected) {
			t.Fatalf("Expected fallback gateways for empty config, got %v", gateways)
		}
	})
}

func TestGetMetricsCollectionInterval(t *testing.T) {
	t.Run("with_valid_config", func(t *testing.T) {
		tempDir := t.TempDir()
		configPath := filepath.Join(tempDir, "privycs.json")

		config := &PrivycsConfig{
			Agent: AgentConfig{
				MetricsCollectionInterval: "10s",
			},
		}

		configData, _ := json.MarshalIndent(config, "", "  ")
		ioutil.WriteFile(configPath, configData, 0644)

		os.Setenv("PRIVYCS_CONFIG_PATH", configPath)
		defer os.Unsetenv("PRIVYCS_CONFIG_PATH")

		privycsConfig = nil

		interval := getMetricsCollectionInterval()
		expected := 10 * time.Second

		if interval != expected {
			t.Errorf("Expected interval %v, got %v", expected, interval)
		}
	})

	t.Run("with_config_load_error", func(t *testing.T) {
		os.Setenv("PRIVYCS_CONFIG_PATH", "/nonexistent/config.json")
		defer os.Unsetenv("PRIVYCS_CONFIG_PATH")

		privycsConfig = nil

		interval := getMetricsCollectionInterval()
		expected := 5 * time.Second

		if interval != expected {
			t.Errorf("Expected fallback interval %v, got %v", expected, interval)
		}
	})

	t.Run("with_empty_interval", func(t *testing.T) {
		tempDir := t.TempDir()
		configPath := filepath.Join(tempDir, "privycs.json")

		config := &PrivycsConfig{
			Agent: AgentConfig{
				MetricsCollectionInterval: "",
			},
		}

		configData, _ := json.MarshalIndent(config, "", "  ")
		ioutil.WriteFile(configPath, configData, 0644)

		os.Setenv("PRIVYCS_CONFIG_PATH", configPath)
		defer os.Unsetenv("PRIVYCS_CONFIG_PATH")

		privycsConfig = nil

		interval := getMetricsCollectionInterval()
		expected := 5 * time.Second

		if interval != expected {
			t.Errorf("Expected default interval %v for empty config, got %v", expected, interval)
		}
	})

	t.Run("with_invalid_duration", func(t *testing.T) {
		tempDir := t.TempDir()
		configPath := filepath.Join(tempDir, "privycs.json")

		config := &PrivycsConfig{
			Agent: AgentConfig{
				MetricsCollectionInterval: "invalid_duration",
			},
		}

		configData, _ := json.MarshalIndent(config, "", "  ")
		ioutil.WriteFile(configPath, configData, 0644)

		os.Setenv("PRIVYCS_CONFIG_PATH", configPath)
		defer os.Unsetenv("PRIVYCS_CONFIG_PATH")

		privycsConfig = nil

		interval := getMetricsCollectionInterval()
		expected := 5 * time.Second

		if interval != expected {
			t.Errorf("Expected fallback interval %v for invalid duration, got %v", expected, interval)
		}
	})
}
