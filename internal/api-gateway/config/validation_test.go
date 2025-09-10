package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestValidateEnvironment(t *testing.T) {
	tests := []struct {
		name        string
		environment string
		expectError bool
	}{
		{"valid development", "development", false},
		{"valid testing", "testing", false},
		{"valid staging", "staging", false},
		{"valid production", "production", false},
		{"invalid environment", "invalid", true},
		{"empty environment", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateEnvironment(tt.environment)
			if tt.expectError && err == nil {
				t.Errorf("expected error for environment %q", tt.environment)
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error for environment %q: %v", tt.environment, err)
			}
		})
	}
}

func TestValidateServerConfig(t *testing.T) {
	tests := []struct {
		name        string
		server      ServerConfig
		setupFiles  func(t *testing.T) (certFile, keyFile string, cleanup func())
		expectError bool
	}{
		{
			name: "valid server config",
			server: ServerConfig{
				Port:       8080,
				TLSEnabled: false,
			},
			expectError: false,
		},
		{
			name: "invalid port - too low",
			server: ServerConfig{
				Port:       0,
				TLSEnabled: false,
			},
			expectError: true,
		},
		{
			name: "invalid port - too high",
			server: ServerConfig{
				Port:       70000,
				TLSEnabled: false,
			},
			expectError: true,
		},
		{
			name: "TLS enabled without cert file",
			server: ServerConfig{
				Port:       8080,
				TLSEnabled: true,
				CertFile:   "",
				KeyFile:    "",
			},
			expectError: true,
		},
		{
			name: "TLS enabled with valid files",
			server: ServerConfig{
				Port:       8080,
				TLSEnabled: true,
			},
			setupFiles: func(t *testing.T) (string, string, func()) {
				tmpDir, err := os.MkdirTemp("", "tls_test")
				if err != nil {
					t.Fatal(err)
				}

				certFile := filepath.Join(tmpDir, "cert.pem")
				keyFile := filepath.Join(tmpDir, "key.pem")

				if err := os.WriteFile(certFile, []byte("fake cert"), 0644); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(keyFile, []byte("fake key"), 0644); err != nil {
					t.Fatal(err)
				}

				return certFile, keyFile, func() { os.RemoveAll(tmpDir) }
			},
			expectError: false,
		},
		{
			name: "TLS enabled with non-existent files",
			server: ServerConfig{
				Port:       8080,
				TLSEnabled: true,
				CertFile:   "/non/existent/cert.pem",
				KeyFile:    "/non/existent/key.pem",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := tt.server
			var cleanup func()

			if tt.setupFiles != nil {
				certFile, keyFile, cleanupFunc := tt.setupFiles(t)
				server.CertFile = certFile
				server.KeyFile = keyFile
				cleanup = cleanupFunc
			}

			if cleanup != nil {
				defer cleanup()
			}

			err := validateServerConfig(&server)
			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestValidateSecurityConfig(t *testing.T) {
	tests := []struct {
		name        string
		security    SecurityConfig
		environment string
		setupFiles  func(t *testing.T) (keyFile string, cleanup func())
		expectError bool
	}{
		{
			name: "valid security config with secret",
			security: SecurityConfig{
				JWT: JWTConfig{
					Secret:      "valid-secret",
					TokenExpiry: 30 * time.Minute,
				},
			},
			environment: "development",
			expectError: false,
		},
		{
			name: "valid security config with key file",
			security: SecurityConfig{
				JWT: JWTConfig{
					TokenExpiry: 30 * time.Minute,
				},
			},
			environment: "development",
			setupFiles: func(t *testing.T) (string, func()) {
				tmpDir, err := os.MkdirTemp("", "jwt_test")
				if err != nil {
					t.Fatal(err)
				}

				keyFile := filepath.Join(tmpDir, "jwt.key")
				if err := os.WriteFile(keyFile, []byte("jwt key"), 0644); err != nil {
					t.Fatal(err)
				}

				return keyFile, func() { os.RemoveAll(tmpDir) }
			},
			expectError: false,
		},
		{
			name: "no JWT secret or key path",
			security: SecurityConfig{
				JWT: JWTConfig{
					TokenExpiry: 30 * time.Minute,
				},
			},
			environment: "development",
			expectError: true,
		},
		{
			name: "token expiry too short",
			security: SecurityConfig{
				JWT: JWTConfig{
					Secret:      "valid-secret",
					TokenExpiry: 30 * time.Second,
				},
			},
			environment: "development",
			expectError: true,
		},
		{
			name: "token expiry too long",
			security: SecurityConfig{
				JWT: JWTConfig{
					Secret:      "valid-secret",
					TokenExpiry: 25 * time.Hour,
				},
			},
			environment: "development",
			expectError: true,
		},
		{
			name: "production token expiry too long",
			security: SecurityConfig{
				JWT: JWTConfig{
					Secret:      "valid-secret",
					TokenExpiry: 2 * time.Hour,
				},
				HTTPSecurity: HTTPSecurityConfig{
					CSRFSecret: "csrf-secret",
				},
			},
			environment: "production",
			expectError: true,
		},
		{
			name: "production without CSRF secret",
			security: SecurityConfig{
				JWT: JWTConfig{
					Secret:      "valid-secret",
					TokenExpiry: 30 * time.Minute,
				},
			},
			environment: "production",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			security := tt.security
			var cleanup func()

			if tt.setupFiles != nil {
				keyFile, cleanupFunc := tt.setupFiles(t)
				security.JWT.KeyPath = keyFile
				cleanup = cleanupFunc
			}

			if cleanup != nil {
				defer cleanup()
			}

			err := validateSecurityConfig(&security, tt.environment)
			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestValidateRateLimitConfig(t *testing.T) {
	tests := []struct {
		name        string
		rateLimit   RateLimitConfig
		expectError bool
	}{
		{
			name: "disabled rate limiting",
			rateLimit: RateLimitConfig{
				Enabled: false,
			},
			expectError: false,
		},
		{
			name: "valid rate limit config",
			rateLimit: RateLimitConfig{
				Enabled:      true,
				GlobalLimit:  1000,
				PerUserLimit: 100,
				PerIPLimit:   50,
				Strategy:     "token_bucket",
			},
			expectError: false,
		},
		{
			name: "invalid global limit",
			rateLimit: RateLimitConfig{
				Enabled:      true,
				GlobalLimit:  0,
				PerUserLimit: 100,
				PerIPLimit:   50,
				Strategy:     "token_bucket",
			},
			expectError: true,
		},
		{
			name: "invalid per-user limit",
			rateLimit: RateLimitConfig{
				Enabled:      true,
				GlobalLimit:  1000,
				PerUserLimit: 0,
				PerIPLimit:   50,
				Strategy:     "token_bucket",
			},
			expectError: true,
		},
		{
			name: "invalid per-IP limit",
			rateLimit: RateLimitConfig{
				Enabled:      true,
				GlobalLimit:  1000,
				PerUserLimit: 100,
				PerIPLimit:   0,
				Strategy:     "token_bucket",
			},
			expectError: true,
		},
		{
			name: "invalid strategy",
			rateLimit: RateLimitConfig{
				Enabled:      true,
				GlobalLimit:  1000,
				PerUserLimit: 100,
				PerIPLimit:   50,
				Strategy:     "invalid_strategy",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRateLimitConfig(&tt.rateLimit)
			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestValidateDatabaseConfig(t *testing.T) {
	tests := []struct {
		name        string
		database    DatabaseConfig
		expectError bool
	}{
		{
			name: "valid database config",
			database: DatabaseConfig{
				Host:           "localhost",
				Database:       "privycs",
				Username:       "privycs",
				MaxConnections: 25,
			},
			expectError: false,
		},
		{
			name: "missing host",
			database: DatabaseConfig{
				Host:           "",
				Database:       "privycs",
				Username:       "privycs",
				MaxConnections: 25,
			},
			expectError: true,
		},
		{
			name: "missing database",
			database: DatabaseConfig{
				Host:           "localhost",
				Database:       "",
				Username:       "privycs",
				MaxConnections: 25,
			},
			expectError: true,
		},
		{
			name: "missing username",
			database: DatabaseConfig{
				Host:           "localhost",
				Database:       "privycs",
				Username:       "",
				MaxConnections: 25,
			},
			expectError: true,
		},
		{
			name: "invalid max connections",
			database: DatabaseConfig{
				Host:           "localhost",
				Database:       "privycs",
				Username:       "privycs",
				MaxConnections: 0,
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDatabaseConfig(&tt.database)
			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestValidateEncryptionKeyPath(t *testing.T) {
	tests := []struct {
		name        string
		keyPath     string
		expectError bool
	}{
		{
			name:        "empty key path",
			keyPath:     "",
			expectError: false,
		},
		{
			name:        "valid key path",
			keyPath:     "/tmp/test-encryption-key.key",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateEncryptionKeyPath(tt.keyPath)
			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			// Cleanup created directory if test created one
			if tt.keyPath != "" && !tt.expectError {
				os.RemoveAll(filepath.Dir(tt.keyPath))
			}
		})
	}
}

func TestValidateCacheConfig(t *testing.T) {
	tests := []struct {
		name        string
		cache       CacheConfig
		expectError bool
	}{
		{
			name: "disabled cache",
			cache: CacheConfig{
				Enabled: false,
			},
			expectError: false,
		},
		{
			name: "memory cache type",
			cache: CacheConfig{
				Enabled: true,
				Type:    "memory",
			},
			expectError: false,
		},
		{
			name: "valid redis config",
			cache: CacheConfig{
				Enabled: true,
				Type:    "redis",
				Host:    "localhost",
				Port:    6379,
			},
			expectError: false,
		},
		{
			name: "redis without host",
			cache: CacheConfig{
				Enabled: true,
				Type:    "redis",
				Host:    "",
				Port:    6379,
			},
			expectError: true,
		},
		{
			name: "redis with invalid port",
			cache: CacheConfig{
				Enabled: true,
				Type:    "redis",
				Host:    "localhost",
				Port:    0,
			},
			expectError: true,
		},
		{
			name: "redis with port too high",
			cache: CacheConfig{
				Enabled: true,
				Type:    "redis",
				Host:    "localhost",
				Port:    70000,
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateCacheConfig(&tt.cache)
			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestValidateLoggingConfig(t *testing.T) {
	tests := []struct {
		name        string
		logging     LoggingConfig
		expectError bool
	}{
		{
			name: "valid logging config",
			logging: LoggingConfig{
				Level:  "info",
				Format: "json",
			},
			expectError: false,
		},
		{
			name: "invalid log level",
			logging: LoggingConfig{
				Level:  "invalid",
				Format: "json",
			},
			expectError: true,
		},
		{
			name: "invalid log format",
			logging: LoggingConfig{
				Level:  "info",
				Format: "invalid",
			},
			expectError: true,
		},
		{
			name: "valid debug level",
			logging: LoggingConfig{
				Level:  "debug",
				Format: "text",
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateLoggingConfig(&tt.logging)
			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestContains(t *testing.T) {
	slice := []string{"apple", "banana", "cherry"}

	tests := []struct {
		name     string
		item     string
		expected bool
	}{
		{"contains apple", "apple", true},
		{"contains banana", "banana", true},
		{"contains cherry", "cherry", true},
		{"does not contain grape", "grape", false},
		{"does not contain empty string", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := contains(slice, tt.item)
			if result != tt.expected {
				t.Errorf("contains(%v, %q) = %t, expected %t", slice, tt.item, result, tt.expected)
			}
		})
	}
}

func TestFileExists(t *testing.T) {
	// Create a temporary file for testing
	tmpDir, err := os.MkdirTemp("", "file_exists_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	existingFile := filepath.Join(tmpDir, "existing_file.txt")
	if err := os.WriteFile(existingFile, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		path     string
		expected bool
	}{
		{"existing file", existingFile, true},
		{"non-existent file", "/non/existent/path/file.txt", false},
		{"directory instead of file", tmpDir, true}, // os.Stat works for directories too
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := fileExists(tt.path)
			if result != tt.expected {
				t.Errorf("fileExists(%q) = %t, expected %t", tt.path, result, tt.expected)
			}
		})
	}
}

func TestValidateCompleteConfig(t *testing.T) {
	// Test validate function with a complete valid config
	config := &Config{}
	setDefaults(config)
	config.Security.JWT.Secret = "test-secret"

	err := validate(config)
	if err != nil {
		t.Errorf("validate() failed with valid config: %v", err)
	}

	// Test validate function with invalid config
	config.Environment = "invalid-environment"
	err = validate(config)
	if err == nil {
		t.Error("validate() should have failed with invalid environment")
	}
}
