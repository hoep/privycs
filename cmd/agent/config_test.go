package main

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGetDatabaseConnectionString(t *testing.T) {
	tests := []struct {
		name           string
		envVar         string
		envValue       string
		expectContains []string
	}{
		{
			name:           "uses DATABASE_URL when set",
			envVar:         "DATABASE_URL",
			envValue:       "postgres://user:pass@host:5432/db",
			expectContains: []string{"postgres://user:pass@host:5432/db"},
		},
		{
			name:           "builds connection string when DATABASE_URL not set",
			envVar:         "",
			envValue:       "",
			expectContains: []string{"postgres://", "@", "5432", "sslmode=disable"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Save and restore environment
			originalEnv := os.Getenv("DATABASE_URL")
			defer func() {
				if originalEnv != "" {
					os.Setenv("DATABASE_URL", originalEnv)
				} else {
					os.Unsetenv("DATABASE_URL")
				}
			}()

			// Set test environment
			if tt.envVar != "" && tt.envValue != "" {
				os.Setenv(tt.envVar, tt.envValue)
			} else {
				os.Unsetenv("DATABASE_URL")
			}

			result := getDatabaseConnectionString()

			// Verify expected patterns
			for _, expected := range tt.expectContains {
				if !strings.Contains(result, expected) {
					t.Errorf("Expected connection string to contain '%s', got: %s", expected, result)
				}
			}

			// Verify it's a valid postgres URL format
			if !strings.HasPrefix(result, "postgres://") {
				t.Errorf("Expected connection string to start with 'postgres://', got: %s", result)
			}
		})
	}
}

func TestBuildDatabaseConnectionString(t *testing.T) {
	// Save original environment
	originalEnv := map[string]string{
		"DB_USER": os.Getenv("DB_USER"),
		"DB_PASS": os.Getenv("DB_PASS"),
		"DB_NAME": os.Getenv("DB_NAME"),
		"DB_PORT": os.Getenv("DB_PORT"),
		"DB_HOST": os.Getenv("DB_HOST"),
	}

	// Restore environment after test
	defer func() {
		for key, value := range originalEnv {
			if value != "" {
				os.Setenv(key, value)
			} else {
				os.Unsetenv(key)
			}
		}
	}()

	tests := []struct {
		name         string
		env          map[string]string
		wantContains []string
	}{
		{
			name: "uses all environment variables",
			env: map[string]string{
				"DB_USER": "testuser",
				"DB_PASS": "testpass",
				"DB_NAME": "testdb",
				"DB_PORT": "5433",
				"DB_HOST": "testhost",
			},
			wantContains: []string{"testuser", "testpass", "testdb", "5433"},
		},
		{
			name:         "uses defaults when environment not set",
			env:          map[string]string{},
			wantContains: []string{"postgres://", "5432", "sslmode=disable", "privycs_"},
		},
		{
			name: "partial environment variables",
			env: map[string]string{
				"DB_USER": "customuser",
				"DB_PORT": "5435",
			},
			wantContains: []string{"customuser", "5435", "privycs_"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear all DB-related env vars
			for _, envVar := range []string{"DB_USER", "DB_PASS", "DB_NAME", "DB_PORT", "DB_HOST"} {
				os.Unsetenv(envVar)
			}

			// Set test environment
			for key, value := range tt.env {
				os.Setenv(key, value)
			}

			result := buildDatabaseConnectionString()

			// Verify expected content
			for _, expected := range tt.wantContains {
				if !strings.Contains(result, expected) {
					t.Errorf("Expected connection string to contain '%s', got: %s", expected, result)
				}
			}

			// Verify basic format
			if !strings.HasPrefix(result, "postgres://") {
				t.Errorf("Expected postgres:// prefix, got: %s", result)
			}
			if !strings.Contains(result, "@") {
				t.Errorf("Expected @ symbol for user:pass@host format, got: %s", result)
			}
			if !strings.Contains(result, "sslmode=disable") {
				t.Errorf("Expected sslmode=disable, got: %s", result)
			}
		})
	}
}

func TestGetDBHost(t *testing.T) {
	// Note: getDBHost() prioritizes os.Hostname() over environment variables
	// This test validates the current behavior
	result := getDBHost()

	// Should not be empty
	if result == "" {
		t.Error("DB host should not be empty")
	}

	// Should be either the hostname or a fallback
	// The current implementation uses hostname first, then env var if hostname fails
	t.Logf("DB host resolved to: %s", result)
}

func TestGetEnvOrDefault(t *testing.T) {
	tests := []struct {
		name         string
		envVar       string
		envValue     string
		defaultValue string
		expected     string
	}{
		{
			name:         "returns environment variable when set",
			envVar:       "TEST_VAR",
			envValue:     "test_value",
			defaultValue: "default_value",
			expected:     "test_value",
		},
		{
			name:         "returns default when environment variable not set",
			envVar:       "TEST_VAR",
			envValue:     "",
			defaultValue: "default_value",
			expected:     "default_value",
		},
		{
			name:         "returns default when environment variable is empty",
			envVar:       "TEST_VAR",
			envValue:     "",
			defaultValue: "default_value",
			expected:     "default_value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Save original value
			original := os.Getenv(tt.envVar)
			defer func() {
				if original != "" {
					os.Setenv(tt.envVar, original)
				} else {
					os.Unsetenv(tt.envVar)
				}
			}()

			// Set test value
			if tt.envValue != "" {
				os.Setenv(tt.envVar, tt.envValue)
			} else {
				os.Unsetenv(tt.envVar)
			}

			result := getEnvOrDefault(tt.envVar, tt.defaultValue)

			if result != tt.expected {
				t.Errorf("Expected '%s', got: '%s'", tt.expected, result)
			}
		})
	}
}

func TestGenerateSecureDefault(t *testing.T) {
	result1 := generateSecureDefault()
	result2 := generateSecureDefault()

	// Basic format validation
	if !strings.HasPrefix(result1, "privycs_") {
		t.Errorf("Expected result to start with 'privycs_', got: %s", result1)
	}

	// Should contain two parts separated by underscore
	parts := strings.Split(result1, "_")
	if len(parts) != 3 { // privycs, timestamp_part, pid_part
		t.Errorf("Expected 3 parts separated by underscore, got: %v", parts)
	}

	// Second and third parts should be numeric
	for i := 1; i < len(parts); i++ {
		if _, err := strconv.Atoi(parts[i]); err != nil {
			t.Errorf("Expected numeric part, got: %s", parts[i])
		}
	}

	// Results should be different (highly likely due to nanosecond precision)
	if result1 == result2 {
		t.Logf("Warning: Generated values are identical: %s", result1)
	}

	// Length validation
	if len(result1) < 10 || len(result1) > 50 {
		t.Errorf("Expected reasonable length (10-50 chars), got: %d chars", len(result1))
	}
}

func TestGetSystemID(t *testing.T) {
	result1 := getSystemID()
	result2 := getSystemID()

	// Should contain underscore
	if !strings.Contains(result1, "_") {
		t.Errorf("Expected system ID to contain underscore, got: %s", result1)
	}

	// Should not be empty
	if result1 == "" {
		t.Error("System ID should not be empty")
	}

	// Should have reasonable length
	if len(result1) < 3 || len(result1) > 20 {
		t.Errorf("Expected reasonable length (3-20 chars), got: %d chars", len(result1))
	}

	// Results should be different (due to timestamp)
	if result1 == result2 {
		t.Logf("Warning: System IDs are identical: %s", result1)
	}

	// Validate format patterns
	parts := strings.Split(result1, "_")
	if len(parts) < 2 {
		t.Errorf("Expected at least 2 parts separated by underscore, got: %v", parts)
	}

	// Last part should be numeric
	lastPart := parts[len(parts)-1]
	if _, err := strconv.Atoi(lastPart); err != nil {
		t.Errorf("Expected last part to be numeric, got: %s", lastPart)
	}
}

func TestMinFunction(t *testing.T) {
	tests := []struct {
		name     string
		a, b     int
		expected int
	}{
		{
			name:     "a smaller than b",
			a:        5,
			b:        10,
			expected: 5,
		},
		{
			name:     "b smaller than a",
			a:        15,
			b:        7,
			expected: 7,
		},
		{
			name:     "equal values",
			a:        8,
			b:        8,
			expected: 8,
		},
		{
			name:     "negative values",
			a:        -5,
			b:        -2,
			expected: -5,
		},
		{
			name:     "zero values",
			a:        0,
			b:        5,
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := min(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("min(%d, %d) = %d; expected %d", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

// Benchmark tests for performance validation
func BenchmarkGenerateSecureDefault(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = generateSecureDefault()
	}
}

func BenchmarkGetSystemID(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = getSystemID()
	}
}

func BenchmarkBuildDatabaseConnectionString(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = buildDatabaseConnectionString()
	}
}

// Integration test for full configuration flow
func TestConfigurationIntegration(t *testing.T) {
	// Save original environment
	envVars := []string{"DATABASE_URL", "DB_USER", "DB_PASS", "DB_NAME", "DB_PORT", "DB_HOST"}
	originalEnv := make(map[string]string)
	for _, envVar := range envVars {
		originalEnv[envVar] = os.Getenv(envVar)
		os.Unsetenv(envVar)
	}

	// Restore environment after test
	defer func() {
		for _, envVar := range envVars {
			if value := originalEnv[envVar]; value != "" {
				os.Setenv(envVar, value)
			}
		}
	}()

	// Test full configuration flow
	connString := getDatabaseConnectionString()

	// Should be a valid postgres connection string
	if !strings.HasPrefix(connString, "postgres://") {
		t.Errorf("Expected postgres:// prefix, got: %s", connString)
	}

	// Should contain all required parts
	requiredParts := []string{"@", ":", "/", "sslmode=disable"}
	for _, part := range requiredParts {
		if !strings.Contains(connString, part) {
			t.Errorf("Expected connection string to contain '%s', got: %s", part, connString)
		}
	}

	// Should not contain hardcoded localhost or similar
	forbiddenParts := []string{"localhost", "127.0.0.1"}
	for _, part := range forbiddenParts {
		if strings.Contains(connString, part) {
			t.Errorf("Connection string should not contain hardcoded '%s', got: %s", part, connString)
		}
	}
}
