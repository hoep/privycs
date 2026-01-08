package main

import (
	"encoding/json"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigLoading(t *testing.T) {
	// Create a temporary config for testing
	tempConfig := &PrivycsConfig{
		Environment: "test",
		SystemConfig: SystemConfig{
			Hostname: "test-host",
			Domain:   "test.local",
		},
		Database: DatabaseConf{
			Host:              "test-db",
			Port:              5432,
			Name:              "test_db",
			Username:          "test_user",
			Password:          "test_pass",
			SSLMode:           "disable",
			MaxConnections:    100,
			ConnectionTimeout: "30s",
		},
		Agent: AgentConfig{
			ServerID:                  "test-server",
			Location:                  "test-location",
			APIPort:                   8080,
			MetricsPort:               9090,
			MonitoringEnabled:         true,
			VPNMonitorInterval:        "10s",
			MetricsCollectionInterval: "5s",
			GatewayURL:                "wss://test-gateway.local/ws",
		},
		Gateway: GatewayConf{
			Host:             "gateway.test.local",
			Port:             443,
			WebSocketEnabled: true,
			TLSEnabled:       true,
			CertFile:         "/etc/ssl/cert.pem",
			KeyFile:          "/etc/ssl/key.pem",
			CORSOrigins:      []string{"https://app.test.local"},
		},
		Frontend: FrontendConf{
			Port:          3000,
			Host:          "frontend.test.local",
			APIBaseURL:    "https://api.test.local",
			WebSocketURL:  "wss://gateway.test.local/ws",
			LatencyAPIURL: "https://api.test.local/latency",
		},
		Logging: LoggingConf{
			Level:       "info",
			Format:      "json",
			EnableDebug: false,
		},
		Security: SecurityConf{
			JWTSecret:   "test-secret-key",
			CSRFEnabled: true,
		},
	}

	t.Run("loadPrivycsConfig_success", func(t *testing.T) {
		// Create temp directory and config file
		tempDir := t.TempDir()
		configPath := filepath.Join(tempDir, "privycs.json")

		configData, err := json.MarshalIndent(tempConfig, "", "  ")
		if err != nil {
			t.Fatalf("Failed to marshal config: %v", err)
		}

		err = ioutil.WriteFile(configPath, configData, 0644)
		if err != nil {
			t.Fatalf("Failed to write config file: %v", err)
		}

		// Set environment variable to point to our test config
		os.Setenv("PRIVYCS_CONFIG_PATH", configPath)
		defer os.Unsetenv("PRIVYCS_CONFIG_PATH")

		// Reset global config for test
		privycsConfig = nil

		config, err := loadPrivycsConfig()
		if err != nil {
			t.Fatalf("Failed to load config: %v", err)
		}

		if config.Environment != "test" {
			t.Errorf("Expected environment 'test', got '%s'", config.Environment)
		}

		if config.Database.Host != "test-db" {
			t.Errorf("Expected database host 'test-db', got '%s'", config.Database.Host)
		}

		if config.Agent.ServerID != "test-server" {
			t.Errorf("Expected server ID 'test-server', got '%s'", config.Agent.ServerID)
		}
	})

	t.Run("loadPrivycsConfig_cached", func(t *testing.T) {
		// Reset global config with test config
		privycsConfig = tempConfig

		config, err := loadPrivycsConfig()
		if err != nil {
			t.Fatalf("Failed to load cached config: %v", err)
		}

		if config != privycsConfig {
			t.Error("Expected cached config to be returned")
		}

		// Reset for other tests
		privycsConfig = nil
	})

	t.Run("loadPrivycsConfig_file_not_found", func(t *testing.T) {
		os.Setenv("PRIVYCS_CONFIG_PATH", "/nonexistent/path/config.json")
		defer os.Unsetenv("PRIVYCS_CONFIG_PATH")

		privycsConfig = nil

		_, err := loadPrivycsConfig()
		if err == nil {
			t.Error("Expected error when config file not found")
		}
	})

	t.Run("loadPrivycsConfig_invalid_json", func(t *testing.T) {
		tempDir := t.TempDir()
		configPath := filepath.Join(tempDir, "invalid.json")

		err := ioutil.WriteFile(configPath, []byte("invalid json content"), 0644)
		if err != nil {
			t.Fatalf("Failed to write invalid config file: %v", err)
		}

		os.Setenv("PRIVYCS_CONFIG_PATH", configPath)
		defer os.Unsetenv("PRIVYCS_CONFIG_PATH")

		privycsConfig = nil

		_, err = loadPrivycsConfig()
		if err == nil {
			t.Error("Expected error when parsing invalid JSON")
		}
	})
}

func TestGetConfigPath(t *testing.T) {
	t.Run("with_environment_variable", func(t *testing.T) {
		testPath := "/custom/config/path.json"
		os.Setenv("PRIVYCS_CONFIG_PATH", testPath)
		defer os.Unsetenv("PRIVYCS_CONFIG_PATH")

		path := getConfigPath()
		if path != testPath {
			t.Errorf("Expected %s, got %s", testPath, path)
		}
	})

	t.Run("without_environment_variable", func(t *testing.T) {
		os.Unsetenv("PRIVYCS_CONFIG_PATH")

		path := getConfigPath()

		// Check if path ends with the expected relative path since getConfigPath may return absolute path
		expectedSuffix := "config/privycs.json"
		if !strings.HasSuffix(path, expectedSuffix) {
			t.Errorf("Expected path to end with %s, got %s", expectedSuffix, path)
		}
	})

	t.Run("with_existing_candidate", func(t *testing.T) {
		os.Unsetenv("PRIVYCS_CONFIG_PATH")

		// Create a temporary config file in the current directory
		tempDir := t.TempDir()
		configDir := filepath.Join(tempDir, "config")
		err := os.MkdirAll(configDir, 0755)
		if err != nil {
			t.Fatalf("Failed to create config directory: %v", err)
		}

		configPath := filepath.Join(configDir, "privycs.json")
		err = ioutil.WriteFile(configPath, []byte("{}"), 0644)
		if err != nil {
			t.Fatalf("Failed to create config file: %v", err)
		}

		// Change to temp directory
		oldWd, _ := os.Getwd()
		defer os.Chdir(oldWd)
		os.Chdir(tempDir)

		path := getConfigPath()
		absPath, _ := filepath.Abs("config/privycs.json")

		if path != absPath {
			t.Errorf("Expected absolute path %s, got %s", absPath, path)
		}
	})
}

func TestGetDatabaseConnectionStringFromConfig(t *testing.T) {
	t.Run("with_valid_config", func(t *testing.T) {
		// Create temp config
		tempDir := t.TempDir()
		configPath := filepath.Join(tempDir, "privycs.json")

		config := &PrivycsConfig{
			Database: DatabaseConf{
				Host:     "config-host",
				Port:     5433,
				Name:     "config_db",
				Username: "config_user",
				Password: "config_pass",
				SSLMode:  "require",
			},
		}

		configData, _ := json.MarshalIndent(config, "", "  ")
		ioutil.WriteFile(configPath, configData, 0644)

		os.Setenv("PRIVYCS_CONFIG_PATH", configPath)
		defer os.Unsetenv("PRIVYCS_CONFIG_PATH")

		privycsConfig = nil

		connString := getDatabaseConnectionStringFromConfig()
		expected := "postgres://config_user:config_pass@config-host:5433/config_db?sslmode=require"

		if connString != expected {
			t.Errorf("Expected %s, got %s", expected, connString)
		}
	})

	t.Run("with_config_load_error", func(t *testing.T) {
		os.Setenv("PRIVYCS_CONFIG_PATH", "/nonexistent/config.json")
		defer os.Unsetenv("PRIVYCS_CONFIG_PATH")

		privycsConfig = nil

		// Should fallback to getDatabaseConnectionString()
		connString := getDatabaseConnectionStringFromConfig()
		if connString == "" {
			t.Error("Expected fallback connection string")
		}
	})
}

func TestGetAgentConfigFromJSON(t *testing.T) {
	t.Run("with_valid_config", func(t *testing.T) {
		tempDir := t.TempDir()
		configPath := filepath.Join(tempDir, "privycs.json")

		config := &PrivycsConfig{
			Agent: AgentConfig{
				ServerID: "json-server",
				Location: "json-location",
				APIPort:  9999,
			},
		}

		configData, _ := json.MarshalIndent(config, "", "  ")
		ioutil.WriteFile(configPath, configData, 0644)

		os.Setenv("PRIVYCS_CONFIG_PATH", configPath)
		defer os.Unsetenv("PRIVYCS_CONFIG_PATH")

		privycsConfig = nil

		serverID, location, apiPort := getAgentConfigFromJSON()

		if serverID != "json-server" {
			t.Errorf("Expected server ID 'json-server', got '%s'", serverID)
		}
		if location != "json-location" {
			t.Errorf("Expected location 'json-location', got '%s'", location)
		}
		if apiPort != 9999 {
			t.Errorf("Expected API port 9999, got %d", apiPort)
		}
	})

	t.Run("with_config_load_error", func(t *testing.T) {
		os.Setenv("PRIVYCS_CONFIG_PATH", "/nonexistent/config.json")
		defer os.Unsetenv("PRIVYCS_CONFIG_PATH")

		privycsConfig = nil

		// Should fallback to getAgentConfiguration()
		serverID, location, apiPort := getAgentConfigFromJSON()

		if serverID == "" || location == "" || apiPort == 0 {
			t.Error("Expected fallback agent configuration values")
		}
	})
}
