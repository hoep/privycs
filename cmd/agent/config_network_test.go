package main

import (
	"encoding/json"
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"
	"time"
)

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
