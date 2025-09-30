package config

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestServiceConfig_GetHealthCheckURL(t *testing.T) {
	tests := []struct {
		name   string
		config *ServiceConfig
		want   string
	}{
		{
			name: "standard configuration",
			config: &ServiceConfig{
				Host:       "localhost",
				Port:       8080,
				HealthPath: "/health",
			},
			want: "http://localhost:8080/health",
		},
		{
			name: "custom health path",
			config: &ServiceConfig{
				Host:       "api.example.com",
				Port:       9090,
				HealthPath: "/api/v1/health",
			},
			want: "http://api.example.com:9090/api/v1/health",
		},
		{
			name: "IP address host",
			config: &ServiceConfig{
				Host:       "192.168.1.100",
				Port:       3000,
				HealthPath: "/health",
			},
			want: "http://192.168.1.100:3000/health",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.config.GetHealthCheckURL()
			if got != tt.want {
				t.Errorf("ServiceConfig.GetHealthCheckURL() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestServiceConfig_GetListenAddress(t *testing.T) {
	tests := []struct {
		name   string
		config *ServiceConfig
		want   string
	}{
		{
			name: "standard port",
			config: &ServiceConfig{
				Port: 8080,
			},
			want: ":8080",
		},
		{
			name: "custom port",
			config: &ServiceConfig{
				Port: 9090,
			},
			want: ":9090",
		},
		{
			name: "low port",
			config: &ServiceConfig{
				Port: 80,
			},
			want: ":80",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.config.GetListenAddress()
			if got != tt.want {
				t.Errorf("ServiceConfig.GetListenAddress() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestServiceConfig_GetServiceInfo(t *testing.T) {
	config := &ServiceConfig{
		ServiceName: "test-service",
		Host:        "localhost",
		Port:        8080,
		HealthPath:  "/health",
		Version:     "1.0.0",
		Environment: "test",
	}

	info := config.GetServiceInfo()

	// Verify required fields
	expectedFields := []string{"service", "version", "host", "port", "environment", "health_url", "started_at"}
	for _, field := range expectedFields {
		if _, exists := info[field]; !exists {
			t.Errorf("ServiceInfo missing field: %s", field)
		}
	}

	// Verify specific values
	if info["service"] != "test-service" {
		t.Errorf("Expected service = test-service, got %v", info["service"])
	}
	if info["version"] != "1.0.0" {
		t.Errorf("Expected version = 1.0.0, got %v", info["version"])
	}
	if info["host"] != "localhost" {
		t.Errorf("Expected host = localhost, got %v", info["host"])
	}
	if info["port"] != 8080 {
		t.Errorf("Expected port = 8080, got %v", info["port"])
	}
	if info["environment"] != "test" {
		t.Errorf("Expected environment = test, got %v", info["environment"])
	}
	if info["health_url"] != "http://localhost:8080/health" {
		t.Errorf("Expected health_url = http://localhost:8080/health, got %v", info["health_url"])
	}

	// Verify started_at is a valid timestamp
	startedAt, ok := info["started_at"].(string)
	if !ok {
		t.Errorf("Expected started_at to be string, got %T", info["started_at"])
	}
	if _, err := time.Parse(time.RFC3339, startedAt); err != nil {
		t.Errorf("Invalid started_at timestamp format: %v", err)
	}
}

func TestGetVersionFromEnv(t *testing.T) {
	tests := []struct {
		name     string
		envVars  map[string]string
		expected string
	}{
		{
			name: "VERSION environment variable",
			envVars: map[string]string{
				"VERSION": "2.1.0",
			},
			expected: "2.1.0",
		},
		{
			name: "APP_VERSION environment variable",
			envVars: map[string]string{
				"APP_VERSION": "1.5.3",
			},
			expected: "1.5.3",
		},
		{
			name: "SERVICE_VERSION environment variable",
			envVars: map[string]string{
				"SERVICE_VERSION": "3.0.0-beta",
			},
			expected: "3.0.0-beta",
		},
		{
			name: "VERSION takes precedence",
			envVars: map[string]string{
				"VERSION":         "priority",
				"APP_VERSION":     "secondary",
				"SERVICE_VERSION": "tertiary",
			},
			expected: "priority",
		},
		{
			name:     "no environment variables",
			envVars:  map[string]string{},
			expected: "dev",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear environment
			os.Unsetenv("VERSION")
			os.Unsetenv("APP_VERSION")
			os.Unsetenv("SERVICE_VERSION")

			// Set test environment variables
			for key, value := range tt.envVars {
				os.Setenv(key, value)
			}

			got := getVersionFromEnv()
			if got != tt.expected {
				t.Errorf("getVersionFromEnv() = %v, want %v", got, tt.expected)
			}

			// Clean up
			for key := range tt.envVars {
				os.Unsetenv(key)
			}
		})
	}
}

func TestGetEnvironmentFromEnv(t *testing.T) {
	tests := []struct {
		name     string
		envVars  map[string]string
		expected string
	}{
		{
			name: "ENVIRONMENT variable",
			envVars: map[string]string{
				"ENVIRONMENT": "production",
			},
			expected: "production",
		},
		{
			name: "ENV variable",
			envVars: map[string]string{
				"ENV": "staging",
			},
			expected: "staging",
		},
		{
			name: "NODE_ENV variable",
			envVars: map[string]string{
				"NODE_ENV": "test",
			},
			expected: "test",
		},
		{
			name: "ENVIRONMENT takes precedence",
			envVars: map[string]string{
				"ENVIRONMENT": "prod",
				"ENV":         "stage",
				"NODE_ENV":    "dev",
			},
			expected: "prod",
		},
		{
			name:     "no environment variables",
			envVars:  map[string]string{},
			expected: "development",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear environment
			os.Unsetenv("ENVIRONMENT")
			os.Unsetenv("ENV")
			os.Unsetenv("NODE_ENV")

			// Set test environment variables
			for key, value := range tt.envVars {
				os.Setenv(key, value)
			}

			got := getEnvironmentFromEnv()
			if got != tt.expected {
				t.Errorf("getEnvironmentFromEnv() = %v, want %v", got, tt.expected)
			}

			// Clean up
			for key := range tt.envVars {
				os.Unsetenv(key)
			}
		})
	}
}

func TestValidateHost(t *testing.T) {
	tests := []struct {
		name    string
		host    string
		want    string
		wantErr bool
	}{
		{
			name: "valid hostname",
			host: "example.com",
			want: "example.com",
		},
		{
			name: "valid IP address",
			host: "192.168.1.100",
			want: "192.168.1.100",
		},
		{
			name: "localhost",
			host: "localhost",
			want: "localhost",
		},
		{
			name: "FQDN",
			host: "api.privycs.internal.com",
			want: "api.privycs.internal.com",
		},
		{
			name:    "empty host",
			host:    "",
			wantErr: true,
		},
		{
			name:    "host with spaces",
			host:    "invalid host",
			wantErr: true,
		},
		{
			name:    "host with multiple spaces",
			host:    "host with spaces",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validateHost(tt.host)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateHost() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("validateHost() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetPortWithFallbacks(t *testing.T) {
	tests := []struct {
		name         string
		serviceName  string
		defaultPort  int
		envVars      map[string]string
		expectedPort int
	}{
		{
			name:         "use default port when no env vars",
			serviceName:  "api-gateway",
			defaultPort:  8080,
			envVars:      map[string]string{},
			expectedPort: 8080,
		},
		{
			name:        "use service-specific port",
			serviceName: "api-gateway",
			defaultPort: 8080,
			envVars: map[string]string{
				"API_GATEWAY_PORT": "9090",
			},
			expectedPort: 9090,
		},
		{
			name:        "use generic PORT env var",
			serviceName: "test-service",
			defaultPort: 8080,
			envVars: map[string]string{
				"PORT": "3000",
			},
			expectedPort: 3000,
		},
		{
			name:        "use SERVICE_* env var",
			serviceName: "user-service",
			defaultPort: 8081,
			envVars: map[string]string{
				"SERVICE_USER_SERVICE_PORT": "8085",
			},
			expectedPort: 8085,
		},
		{
			name:        "service-specific takes precedence over generic",
			serviceName: "api-gateway",
			defaultPort: 8080,
			envVars: map[string]string{
				"API_GATEWAY_PORT": "9090",
				"PORT":             "3000",
			},
			expectedPort: 9090,
		},
		{
			name:        "invalid port falls back to default",
			serviceName: "test-service",
			defaultPort: 8080,
			envVars: map[string]string{
				"PORT": "invalid",
			},
			expectedPort: 8080,
		},
		{
			name:        "port out of range falls back to default",
			serviceName: "test-service",
			defaultPort: 8080,
			envVars: map[string]string{
				"PORT": "70000", // > 65535
			},
			expectedPort: 8080,
		},
		{
			name:        "negative port falls back to default",
			serviceName: "test-service",
			defaultPort: 8080,
			envVars: map[string]string{
				"PORT": "-1",
			},
			expectedPort: 8080,
		},
		{
			name:        "zero port falls back to default",
			serviceName: "test-service",
			defaultPort: 8080,
			envVars: map[string]string{
				"PORT": "0",
			},
			expectedPort: 8080,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear environment
			os.Unsetenv("API_GATEWAY_PORT")
			os.Unsetenv("PORT")
			os.Unsetenv("SERVICE_USER_SERVICE_PORT")

			// Set test environment variables
			for key, value := range tt.envVars {
				os.Setenv(key, value)
			}

			got := getPortWithFallbacks(tt.serviceName, tt.defaultPort)
			if got != tt.expectedPort {
				t.Errorf("getPortWithFallbacks() = %v, want %v", got, tt.expectedPort)
			}

			// Clean up
			for key := range tt.envVars {
				os.Unsetenv(key)
			}
		})
	}
}

func TestGetDefaultServicePorts(t *testing.T) {
	ports := GetDefaultServicePorts()

	// Verify all expected services are present
	expectedServices := []string{
		"api-gateway",
		"user-service",
		"security-service",
		"orchestrator-service",
		"monitoring-service",
		"analytics-service",
		"notification-service",
		"worker-service",
		"agent-registry",
	}

	for _, service := range expectedServices {
		if _, exists := ports[service]; !exists {
			t.Errorf("Expected service port mapping for %s", service)
		}
	}

	// Verify port values are reasonable (1024-65535)
	for service, port := range ports {
		if port < 1024 || port > 65535 {
			t.Errorf("Invalid port %d for service %s", port, service)
		}
	}

	// Verify specific default ports (from fallback configuration)
	expectedPorts := map[string]int{
		"api-gateway":    8090,
		"user-service":   8081,
		"agent-registry": 8080,
	}

	for service, expectedPort := range expectedPorts {
		if ports[service] != expectedPort {
			t.Errorf("Expected port %d for %s, got %d", expectedPort, service, ports[service])
		}
	}
}

func TestGetServiceConfig(t *testing.T) {
	tests := []struct {
		name        string
		serviceName string
		defaultPort int
		envVars     map[string]string
		wantErr     bool
		checkFields func(*ServiceConfig) error
	}{
		{
			name:        "basic service configuration",
			serviceName: "test-service",
			defaultPort: 8080,
			envVars: map[string]string{
				"ENVIRONMENT": "test",
				"VERSION":     "1.0.0",
			},
			checkFields: func(sc *ServiceConfig) error {
				if sc.ServiceName != "test-service" {
					return os.ErrInvalid
				}
				if sc.Port != 8080 {
					return os.ErrInvalid
				}
				if sc.HealthPath != "/health" {
					return os.ErrInvalid
				}
				if sc.Version != "1.0.0" {
					return os.ErrInvalid
				}
				if sc.Environment != "test" {
					return os.ErrInvalid
				}
				return nil
			},
		},
		{
			name:        "service with custom port",
			serviceName: "api-gateway",
			defaultPort: 8080,
			envVars: map[string]string{
				"API_GATEWAY_PORT": "9090",
			},
			checkFields: func(sc *ServiceConfig) error {
				if sc.Port != 9090 {
					return os.ErrInvalid
				}
				return nil
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear environment
			for _, env := range []string{"ENVIRONMENT", "VERSION", "API_GATEWAY_PORT", "SERVICE_HOST", "HOSTNAME"} {
				os.Unsetenv(env)
			}

			// Set test environment variables
			for key, value := range tt.envVars {
				os.Setenv(key, value)
			}

			got, err := GetServiceConfig(tt.serviceName, tt.defaultPort)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetServiceConfig() error = %v, wantErr %v", err, tt.wantErr)
				// Clean up
				for key := range tt.envVars {
					os.Unsetenv(key)
				}
				return
			}

			if !tt.wantErr && tt.checkFields != nil {
				if err := tt.checkFields(got); err != nil {
					t.Errorf("Service config validation failed: %v", err)
				}
			}

			// Clean up
			for key := range tt.envVars {
				os.Unsetenv(key)
			}
		})
	}
}

func TestDiscoverServiceEndpoints(t *testing.T) {
	// Set development environment to ensure fallback to localhost works
	os.Setenv("ENVIRONMENT", "development")
	defer os.Unsetenv("ENVIRONMENT")

	endpoints, err := DiscoverServiceEndpoints()
	if err != nil {
		t.Errorf("DiscoverServiceEndpoints() error = %v", err)
		return
	}

	// Verify we get endpoints for expected services
	expectedServices := []string{
		"api-gateway",
		"user-service",
		"security-service",
		"agent-registry",
	}

	for _, service := range expectedServices {
		if endpoint, exists := endpoints[service]; !exists {
			t.Errorf("Expected endpoint for service %s", service)
		} else {
			// Verify endpoint format
			if len(endpoint) == 0 {
				t.Errorf("Empty endpoint for service %s", service)
			}
			// Check if it's a valid HTTP URL format
			if !strings.Contains(endpoint, "http://") {
				t.Errorf("Invalid endpoint format for %s: %s", service, endpoint)
			}
		}
	}
}

// Helper function for testing contains functionality
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
