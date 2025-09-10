package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name           string
		setupEnv       func()
		setupFile      func(t *testing.T) string
		expectError    bool
		expectedConfig func() *Config
	}{
		{
			name: "loads default configuration successfully",
			setupEnv: func() {
				os.Clearenv()
				os.Setenv("PRIVYCS_JWT_SECRET", "default-test-secret")
			},
			setupFile:   nil,
			expectError: false,
			expectedConfig: func() *Config {
				cfg := &Config{}
				setDefaults(cfg)
				cfg.Security.JWT.Secret = "default-test-secret"
				return cfg
			},
		},
		{
			name: "loads configuration from environment variables",
			setupEnv: func() {
				os.Clearenv()
				os.Setenv("PRIVYCS_ENV", "production")
				os.Setenv("PRIVYCS_PORT", "9090")
				os.Setenv("PRIVYCS_DB_HOST", "prod-db")
				os.Setenv("PRIVYCS_JWT_SECRET", "test-secret")
				os.Setenv("PRIVYCS_CSRF_SECRET", "csrf-secret")
			},
			setupFile:   nil,
			expectError: false,
			expectedConfig: func() *Config {
				cfg := &Config{}
				setDefaults(cfg)
				cfg.Environment = "production"
				cfg.Server.Port = 9090
				cfg.Database.Host = "prod-db"
				cfg.Security.JWT.Secret = "test-secret"
				cfg.Security.HTTPSecurity.CSRFSecret = "csrf-secret"
				return cfg
			},
		},
		{
			name: "loads configuration from YAML file",
			setupEnv: func() {
				os.Clearenv()
			},
			setupFile: func(t *testing.T) string {
				tmpDir, err := os.MkdirTemp("", "config_test")
				if err != nil {
					t.Fatal(err)
				}

				configFile := filepath.Join(tmpDir, "config.yaml")
				configContent := `
environment: testing
server:
  port: 8081
  listen_address: "127.0.0.1:8081"
security:
  jwt:
    secret: "file-secret"
    token_expiry: 30m
database:
  host: "test-db"
  port: 5433
`
				if err := os.WriteFile(configFile, []byte(configContent), 0644); err != nil {
					t.Fatal(err)
				}
				return configFile
			},
			expectError: false,
			expectedConfig: func() *Config {
				cfg := &Config{}
				setDefaults(cfg)
				cfg.Environment = "testing"
				cfg.Server.Port = 8081
				cfg.Server.ListenAddress = "127.0.0.1:8081"
				cfg.Security.JWT.Secret = "file-secret"
				cfg.Security.JWT.TokenExpiry = 30 * time.Minute
				cfg.Database.Host = "test-db"
				cfg.Database.Port = 5433
				return cfg
			},
		},
		{
			name: "fails with invalid environment",
			setupEnv: func() {
				os.Clearenv()
				os.Setenv("PRIVYCS_ENV", "invalid-env")
			},
			setupFile:   nil,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup environment
			tt.setupEnv()
			defer os.Clearenv()

			// Setup config file if needed
			if tt.setupFile != nil {
				configFile := tt.setupFile(t)
				defer os.RemoveAll(filepath.Dir(configFile))
				os.Setenv("PRIVYCS_CONFIG_PATH", configFile)
				defer os.Unsetenv("PRIVYCS_CONFIG_PATH")
			}

			// Test Load function
			config, err := Load()

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if tt.expectedConfig != nil {
				expected := tt.expectedConfig()

				// Compare key fields
				if config.Environment != expected.Environment {
					t.Errorf("Environment: expected %q, got %q", expected.Environment, config.Environment)
				}
				if config.Server.Port != expected.Server.Port {
					t.Errorf("Server.Port: expected %d, got %d", expected.Server.Port, config.Server.Port)
				}
				if config.Database.Host != expected.Database.Host {
					t.Errorf("Database.Host: expected %q, got %q", expected.Database.Host, config.Database.Host)
				}
			}
		})
	}
}

func TestLoadFromFile(t *testing.T) {
	tests := []struct {
		name        string
		fileContent string
		expectError bool
	}{
		{
			name: "loads valid YAML file",
			fileContent: `
environment: production
server:
  port: 9000
database:
  host: yaml-db
`,
			expectError: false,
		},
		{
			name:        "fails with invalid YAML",
			fileContent: "invalid: yaml: content: [unclosed",
			expectError: true,
		},
		{
			name:        "handles empty file (EOF expected)",
			fileContent: "",
			expectError: true, // EOF error is expected for empty file during decode
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create temporary file
			tmpDir, err := os.MkdirTemp("", "config_test")
			if err != nil {
				t.Fatal(err)
			}
			defer os.RemoveAll(tmpDir)

			configFile := filepath.Join(tmpDir, "test.yaml")
			if err := os.WriteFile(configFile, []byte(tt.fileContent), 0644); err != nil {
				t.Fatal(err)
			}

			config := &Config{}
			setDefaults(config)
			err = loadFromFile(config, configFile)

			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestLoadFromEnvironment(t *testing.T) {
	tests := []struct {
		name     string
		setupEnv func()
		validate func(*testing.T, *Config)
	}{
		{
			name: "loads all environment variables",
			setupEnv: func() {
				os.Clearenv()
				os.Setenv("PRIVYCS_ENV", "staging")
				os.Setenv("PRIVYCS_LISTEN_ADDRESS", "0.0.0.0:9090")
				os.Setenv("PRIVYCS_PORT", "9090")
				os.Setenv("PRIVYCS_TLS_ENABLED", "true")
				os.Setenv("PRIVYCS_JWT_SECRET", "env-secret")
				os.Setenv("PRIVYCS_DB_HOST", "env-db")
				os.Setenv("PRIVYCS_DB_PORT", "5434")
				os.Setenv("PRIVYCS_CACHE_HOST", "env-redis")
			},
			validate: func(t *testing.T, config *Config) {
				if config.Environment != "staging" {
					t.Errorf("Environment: expected staging, got %s", config.Environment)
				}
				if config.Server.ListenAddress != "0.0.0.0:9090" {
					t.Errorf("ListenAddress: expected 0.0.0.0:9090, got %s", config.Server.ListenAddress)
				}
				if config.Server.Port != 9090 {
					t.Errorf("Port: expected 9090, got %d", config.Server.Port)
				}
				if !config.Server.TLSEnabled {
					t.Errorf("TLSEnabled: expected true, got %t", config.Server.TLSEnabled)
				}
				if config.Security.JWT.Secret != "env-secret" {
					t.Errorf("JWT Secret: expected env-secret, got %s", config.Security.JWT.Secret)
				}
				if config.Database.Host != "env-db" {
					t.Errorf("DB Host: expected env-db, got %s", config.Database.Host)
				}
				if config.Database.Port != 5434 {
					t.Errorf("DB Port: expected 5434, got %d", config.Database.Port)
				}
			},
		},
		{
			name: "handles invalid port number gracefully",
			setupEnv: func() {
				os.Clearenv()
				os.Setenv("PRIVYCS_PORT", "invalid")
			},
			validate: func(t *testing.T, config *Config) {
				// Should retain default port when invalid
				if config.Server.Port == 0 {
					t.Errorf("Port should retain default value when invalid env var provided")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupEnv()
			defer os.Clearenv()

			config := &Config{}
			setDefaults(config)

			err := loadFromEnvironment(config)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			tt.validate(t, config)
		})
	}
}

func TestConfigNotFound(t *testing.T) {
	os.Setenv("PRIVYCS_CONFIG_PATH", "/non/existent/path/config.yaml")
	defer os.Unsetenv("PRIVYCS_CONFIG_PATH")

	_, err := Load()

	if err == nil {
		t.Error("expected error for non-existent config file")
	}
}
