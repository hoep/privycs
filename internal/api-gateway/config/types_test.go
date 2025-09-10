package config

import (
	"testing"
	"time"
)

func TestConfig_GetDatabaseURL(t *testing.T) {
	tests := []struct {
		name     string
		config   Config
		expected string
	}{
		{
			name: "with password",
			config: Config{
				Database: DatabaseConfig{
					Username: "testuser",
					Password: "testpass",
					Host:     "localhost",
					Port:     5432,
					Database: "testdb",
					SSLMode:  "disable",
				},
			},
			expected: "postgres://testuser:testpass@localhost:5432/testdb?sslmode=disable",
		},
		{
			name: "without password",
			config: Config{
				Database: DatabaseConfig{
					Username: "testuser",
					Password: "",
					Host:     "localhost",
					Port:     5432,
					Database: "testdb",
					SSLMode:  "require",
				},
			},
			expected: "postgres://testuser@localhost:5432/testdb?sslmode=require",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := tt.config.GetDatabaseURL()
			if actual != tt.expected {
				t.Errorf("GetDatabaseURL() = %q, expected %q", actual, tt.expected)
			}
		})
	}
}

func TestConfig_GetCacheURL(t *testing.T) {
	tests := []struct {
		name     string
		config   Config
		expected string
	}{
		{
			name: "with password",
			config: Config{
				Cache: CacheConfig{
					Password: "cachepass",
					Host:     "redis-host",
					Port:     6379,
					Database: 1,
				},
			},
			expected: "redis://:cachepass@redis-host:6379/1",
		},
		{
			name: "without password",
			config: Config{
				Cache: CacheConfig{
					Password: "",
					Host:     "redis-host",
					Port:     6379,
					Database: 0,
				},
			},
			expected: "redis://redis-host:6379/0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := tt.config.GetCacheURL()
			if actual != tt.expected {
				t.Errorf("GetCacheURL() = %q, expected %q", actual, tt.expected)
			}
		})
	}
}

func TestConfig_IsProduction(t *testing.T) {
	tests := []struct {
		name        string
		environment string
		expected    bool
	}{
		{"production environment", "production", true},
		{"development environment", "development", false},
		{"staging environment", "staging", false},
		{"testing environment", "testing", false},
		{"empty environment", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := Config{Environment: tt.environment}
			actual := config.IsProduction()
			if actual != tt.expected {
				t.Errorf("IsProduction() = %t, expected %t", actual, tt.expected)
			}
		})
	}
}

func TestConfig_IsDevelopment(t *testing.T) {
	tests := []struct {
		name        string
		environment string
		expected    bool
	}{
		{"development environment", "development", true},
		{"production environment", "production", false},
		{"staging environment", "staging", false},
		{"testing environment", "testing", false},
		{"empty environment", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := Config{Environment: tt.environment}
			actual := config.IsDevelopment()
			if actual != tt.expected {
				t.Errorf("IsDevelopment() = %t, expected %t", actual, tt.expected)
			}
		})
	}
}

func TestConfig_GetListenAddress(t *testing.T) {
	tests := []struct {
		name     string
		config   Config
		expected string
	}{
		{
			name: "with listen address set",
			config: Config{
				Server: ServerConfig{
					ListenAddress: "192.168.1.100:9000",
					Port:          8080,
				},
			},
			expected: "192.168.1.100:9000",
		},
		{
			name: "without listen address - uses port",
			config: Config{
				Server: ServerConfig{
					ListenAddress: "",
					Port:          8080,
				},
			},
			expected: ":8080",
		},
		{
			name: "empty listen address - uses port",
			config: Config{
				Server: ServerConfig{
					ListenAddress: "",
					Port:          9090,
				},
			},
			expected: ":9090",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := tt.config.GetListenAddress()
			if actual != tt.expected {
				t.Errorf("GetListenAddress() = %q, expected %q", actual, tt.expected)
			}
		})
	}
}

func TestCircuitBreakerState(t *testing.T) {
	tests := []struct {
		state    CircuitBreakerState
		expected string
	}{
		{StateClosed, "StateClosed"},
		{StateHalfOpen, "StateHalfOpen"},
		{StateOpen, "StateOpen"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			// Test that the constants are properly defined
			if int(tt.state) < 0 {
				t.Errorf("CircuitBreakerState %s should be non-negative", tt.expected)
			}
		})
	}
}

func TestConfigStructValidation(t *testing.T) {
	// Test that Config struct can be instantiated with all nested structs
	config := Config{
		Environment: "testing",
		Server: ServerConfig{
			ListenAddress:     "0.0.0.0:8080",
			Port:              8080,
			TLSEnabled:        false,
			ReadTimeout:       30 * time.Second,
			WriteTimeout:      30 * time.Second,
			ShutdownTimeout:   5 * time.Second,
			MaxHeaderBytes:    1 << 20,
			EnableCompression: true,
			CORSEnabled:       true,
			CORSOrigins:       []string{"*"},
		},
		Security: SecurityConfig{
			JWT: JWTConfig{
				Secret:             "test-secret",
				TokenExpiry:        15 * time.Minute,
				RefreshTokenExpiry: 24 * time.Hour,
				SessionTimeout:     30 * time.Minute,
			},
			PasswordPolicy: PasswordPolicyConfig{
				MinLength:     12,
				RequireUpper:  true,
				RequireLower:  true,
				RequireDigit:  true,
				RequireSymbol: true,
			},
			Authentication: AuthenticationConfig{
				MFARequired:      true,
				MaxLoginAttempts: 5,
				LockoutDuration:  15 * time.Minute,
				MaxTokensPerUser: 10,
			},
			HTTPSecurity: HTTPSecurityConfig{
				Headers:        map[string]string{"X-Frame-Options": "DENY"},
				TrustedProxies: []string{"127.0.0.1"},
				CSRFEnabled:    true,
				CSRFSecret:     "csrf-secret",
			},
		},
		RateLimit: RateLimitConfig{
			Enabled:         true,
			GlobalLimit:     10000,
			GlobalWindow:    time.Minute,
			PerUserLimit:    100,
			PerUserWindow:   time.Minute,
			PerIPLimit:      50,
			PerIPWindow:     time.Minute,
			Strategy:        "token_bucket",
			BurstSize:       200,
			CleanupInterval: 5 * time.Minute,
			BlockDuration:   15 * time.Minute,
		},
		Database: DatabaseConfig{
			Host:              "localhost",
			Port:              5432,
			Database:          "privycs",
			Username:          "privycs",
			Password:          "password",
			SSLMode:           "disable",
			MaxConnections:    25,
			MaxIdleConns:      5,
			ConnMaxLifetime:   time.Hour,
			ConnMaxIdleTime:   30 * time.Minute,
			Timeout:           30 * time.Second,
			MigrationsPath:    "./migrations",
			EncryptionKeyPath: "/etc/privycs/keys/field_encryption.key",
		},
		Cache: CacheConfig{
			Enabled:         true,
			Type:            "redis",
			Host:            "localhost",
			Port:            6379,
			Password:        "",
			Database:        0,
			PoolSize:        10,
			DefaultExpiry:   10 * time.Minute,
			CleanupInterval: 5 * time.Minute,
			MaxEntries:      10000,
			EvictionPolicy:  "lru",
		},
		Monitoring: MonitoringConfig{
			Enabled:         true,
			PrometheusPath:  "/metrics",
			MetricsPort:     9090,
			HealthPath:      "/health",
			ReadinessPath:   "/ready",
			LivenessPath:    "/alive",
			TracingEnabled:  false,
			TracingRatio:    0.1,
			ProfilerEnabled: false,
			ProfilerPath:    "/debug/pprof",
		},
		Logging: LoggingConfig{
			Level:            "info",
			Format:           "json",
			Output:           "stdout",
			MaxSize:          100,
			MaxBackups:       3,
			MaxAge:           7,
			Compress:         true,
			EnableCaller:     true,
			EnableStacktrace: false,
			SamplingEnabled:  false,
			SamplingRate:     100,
		},
		Services: ServicesConfig{
			UserService: ServiceEndpoint{
				URL:        "http://localhost:8081",
				Timeout:    30 * time.Second,
				MaxRetries: 3,
				RetryDelay: time.Second,
				CircuitBreaker: CircuitBreakerConfig{
					Enabled:          true,
					MaxRequests:      100,
					Interval:         30 * time.Second,
					Timeout:          60 * time.Second,
					FailureThreshold: 5,
					RecoveryTimeout:  30 * time.Second,
				},
				HealthCheckPath: "/health",
				TLSEnabled:      false,
				TLSSkipVerify:   false,
			},
		},
	}

	// Test that all fields are accessible
	if config.Environment != "testing" {
		t.Errorf("Environment field not accessible")
	}
	if config.Server.Port != 8080 {
		t.Errorf("Server.Port field not accessible")
	}
	if config.Security.JWT.Secret != "test-secret" {
		t.Errorf("Security.JWT.Secret field not accessible")
	}
	if config.Database.Host != "localhost" {
		t.Errorf("Database.Host field not accessible")
	}
}
