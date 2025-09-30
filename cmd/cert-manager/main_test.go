package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hoep/privycs/pkg/certmanager"
	pb "github.com/hoep/privycs/pkg/certmanager/proto"
)

func TestParseDNSProvider(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected pb.DNSProvider
	}{
		{
			name:     "cloudflare lowercase",
			input:    "cloudflare",
			expected: pb.DNSProvider_DNS_CLOUDFLARE,
		},
		{
			name:     "cloudflare uppercase",
			input:    "CLOUDFLARE",
			expected: pb.DNSProvider_DNS_CLOUDFLARE,
		},
		{
			name:     "route53 lowercase",
			input:    "route53",
			expected: pb.DNSProvider_DNS_ROUTE53,
		},
		{
			name:     "digitalocean lowercase",
			input:    "digitalocean",
			expected: pb.DNSProvider_DNS_DIGITALOCEAN,
		},
		{
			name:     "manual lowercase",
			input:    "manual",
			expected: pb.DNSProvider_DNS_MANUAL,
		},
		{
			name:     "unknown provider defaults to cloudflare",
			input:    "unknown",
			expected: pb.DNSProvider_DNS_CLOUDFLARE,
		},
		{
			name:     "empty string defaults to cloudflare",
			input:    "",
			expected: pb.DNSProvider_DNS_CLOUDFLARE,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseDNSProvider(tt.input)
			if result != tt.expected {
				t.Errorf("parseDNSProvider(%s) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestLoadDNSConfiguration(t *testing.T) {
	// Save original environment
	originalVars := map[string]string{
		"CLOUDFLARE_API_TOKEN":  os.Getenv("CLOUDFLARE_API_TOKEN"),
		"AWS_ACCESS_KEY_ID":     os.Getenv("AWS_ACCESS_KEY_ID"),
		"AWS_SECRET_ACCESS_KEY": os.Getenv("AWS_SECRET_ACCESS_KEY"),
		"AWS_DEFAULT_REGION":    os.Getenv("AWS_DEFAULT_REGION"),
		"DIGITALOCEAN_TOKEN":    os.Getenv("DIGITALOCEAN_TOKEN"),
	}

	// Cleanup after test
	defer func() {
		for key, value := range originalVars {
			if value == "" {
				os.Unsetenv(key)
			} else {
				os.Setenv(key, value)
			}
		}
	}()

	tests := []struct {
		name     string
		envVars  map[string]string
		expected map[string]string
	}{
		{
			name: "cloudflare configuration",
			envVars: map[string]string{
				"CLOUDFLARE_API_TOKEN": "test-cloudflare-token",
			},
			expected: map[string]string{
				"cloudflare_api_token": "test-cloudflare-token",
			},
		},
		{
			name: "aws configuration",
			envVars: map[string]string{
				"AWS_ACCESS_KEY_ID":     "test-access-key",
				"AWS_SECRET_ACCESS_KEY": "test-secret-key",
				"AWS_DEFAULT_REGION":    "us-east-1",
			},
			expected: map[string]string{
				"aws_access_key_id":     "test-access-key",
				"aws_secret_access_key": "test-secret-key",
				"aws_region":            "us-east-1",
			},
		},
		{
			name: "digitalocean configuration",
			envVars: map[string]string{
				"DIGITALOCEAN_TOKEN": "test-do-token",
			},
			expected: map[string]string{
				"digitalocean_token": "test-do-token",
			},
		},
		{
			name:     "empty configuration",
			envVars:  map[string]string{},
			expected: map[string]string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear all environment variables
			for key := range originalVars {
				os.Unsetenv(key)
			}

			// Set test environment variables
			for key, value := range tt.envVars {
				os.Setenv(key, value)
			}

			result := loadDNSConfiguration()

			// Check that all expected keys are present
			for key, expectedValue := range tt.expected {
				if result[key] != expectedValue {
					t.Errorf("loadDNSConfiguration()[%s] = %s, want %s", key, result[key], expectedValue)
				}
			}

			// Check that no unexpected keys are present
			for key := range result {
				if _, expected := tt.expected[key]; !expected {
					t.Errorf("loadDNSConfiguration() contains unexpected key: %s", key)
				}
			}
		})
	}
}

func TestValidateConfig(t *testing.T) {
	// Create temporary directories for testing
	tempDir := t.TempDir()
	sslDir := filepath.Join(tempDir, "ssl")
	backupDir := filepath.Join(tempDir, "backup")

	tests := []struct {
		name      string
		config    *certmanager.Config
		wantError bool
		errorMsg  string
	}{
		{
			name: "valid configuration",
			config: &certmanager.Config{
				Domain:              "example.com",
				Email:               "admin@example.com",
				DNSProvider:         pb.DNSProvider_DNS_CLOUDFLARE,
				SSLDirectory:        sslDir,
				BackupDirectory:     backupDir,
				RenewalWarningDays:  14,
				RenewalCriticalDays: 7,
			},
			wantError: false,
		},
		{
			name: "missing domain",
			config: &certmanager.Config{
				Email:               "admin@example.com",
				DNSProvider:         pb.DNSProvider_DNS_CLOUDFLARE,
				SSLDirectory:        sslDir,
				BackupDirectory:     backupDir,
				RenewalWarningDays:  14,
				RenewalCriticalDays: 7,
			},
			wantError: true,
			errorMsg:  "domain is required",
		},
		{
			name: "missing email",
			config: &certmanager.Config{
				Domain:              "example.com",
				DNSProvider:         pb.DNSProvider_DNS_CLOUDFLARE,
				SSLDirectory:        sslDir,
				BackupDirectory:     backupDir,
				RenewalWarningDays:  14,
				RenewalCriticalDays: 7,
			},
			wantError: true,
			errorMsg:  "email is required",
		},
		{
			name: "invalid threshold configuration",
			config: &certmanager.Config{
				Domain:              "example.com",
				Email:               "admin@example.com",
				DNSProvider:         pb.DNSProvider_DNS_CLOUDFLARE,
				SSLDirectory:        sslDir,
				BackupDirectory:     backupDir,
				RenewalWarningDays:  7,  // Warning should be greater than critical
				RenewalCriticalDays: 14, // Critical should be less than warning
			},
			wantError: true,
			errorMsg:  "critical days (14) must be less than warning days (7)",
		},
		{
			name: "equal thresholds should fail",
			config: &certmanager.Config{
				Domain:              "example.com",
				Email:               "admin@example.com",
				DNSProvider:         pb.DNSProvider_DNS_CLOUDFLARE,
				SSLDirectory:        sslDir,
				BackupDirectory:     backupDir,
				RenewalWarningDays:  7,
				RenewalCriticalDays: 7,
			},
			wantError: true,
			errorMsg:  "critical days (7) must be less than warning days (7)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateConfig(tt.config)

			if tt.wantError {
				if err == nil {
					t.Errorf("validateConfig() expected error but got none")
				} else if err.Error() != tt.errorMsg {
					t.Errorf("validateConfig() error = %v, want %v", err.Error(), tt.errorMsg)
				}
			} else {
				if err != nil {
					t.Errorf("validateConfig() unexpected error = %v", err)
				}

				// Verify directories were created
				if _, err := os.Stat(tt.config.SSLDirectory); os.IsNotExist(err) {
					t.Errorf("SSL directory was not created: %s", tt.config.SSLDirectory)
				}
				if _, err := os.Stat(tt.config.BackupDirectory); os.IsNotExist(err) {
					t.Errorf("Backup directory was not created: %s", tt.config.BackupDirectory)
				}
			}
		})
	}
}

func TestGetEnv(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue string
		envValue     string
		expected     string
	}{
		{
			name:         "environment variable exists",
			key:          "TEST_ENV_VAR",
			defaultValue: "default",
			envValue:     "custom_value",
			expected:     "custom_value",
		},
		{
			name:         "environment variable does not exist",
			key:          "NON_EXISTENT_VAR",
			defaultValue: "default_value",
			envValue:     "",
			expected:     "default_value",
		},
		{
			name:         "environment variable is empty",
			key:          "EMPTY_ENV_VAR",
			defaultValue: "default",
			envValue:     "",
			expected:     "default",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Save original value
			originalValue := os.Getenv(tt.key)
			defer func() {
				if originalValue == "" {
					os.Unsetenv(tt.key)
				} else {
					os.Setenv(tt.key, originalValue)
				}
			}()

			// Set test environment
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
			} else {
				os.Unsetenv(tt.key)
			}

			result := getEnv(tt.key, tt.defaultValue)
			if result != tt.expected {
				t.Errorf("getEnv(%s, %s) = %s, want %s", tt.key, tt.defaultValue, result, tt.expected)
			}
		})
	}
}

func TestGetEnvInt(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue int
		envValue     string
		expected     int
	}{
		{
			name:         "valid integer environment variable",
			key:          "TEST_INT_VAR",
			defaultValue: 10,
			envValue:     "42",
			expected:     42,
		},
		{
			name:         "invalid integer environment variable",
			key:          "TEST_INT_VAR_INVALID",
			defaultValue: 10,
			envValue:     "not_a_number",
			expected:     10,
		},
		{
			name:         "empty environment variable",
			key:          "TEST_INT_VAR_EMPTY",
			defaultValue: 5,
			envValue:     "",
			expected:     5,
		},
		{
			name:         "zero value",
			key:          "TEST_INT_VAR_ZERO",
			defaultValue: 10,
			envValue:     "0",
			expected:     0,
		},
		{
			name:         "negative value",
			key:          "TEST_INT_VAR_NEGATIVE",
			defaultValue: 10,
			envValue:     "-5",
			expected:     -5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Save original value
			originalValue := os.Getenv(tt.key)
			defer func() {
				if originalValue == "" {
					os.Unsetenv(tt.key)
				} else {
					os.Setenv(tt.key, originalValue)
				}
			}()

			// Set test environment
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
			} else {
				os.Unsetenv(tt.key)
			}

			result := getEnvInt(tt.key, tt.defaultValue)
			if result != tt.expected {
				t.Errorf("getEnvInt(%s, %d) = %d, want %d", tt.key, tt.defaultValue, result, tt.expected)
			}
		})
	}
}

func TestGetEnvBool(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue bool
		envValue     string
		expected     bool
	}{
		{
			name:         "true string",
			key:          "TEST_BOOL_VAR",
			defaultValue: false,
			envValue:     "true",
			expected:     true,
		},
		{
			name:         "false string",
			key:          "TEST_BOOL_VAR",
			defaultValue: true,
			envValue:     "false",
			expected:     false,
		},
		{
			name:         "1 as true",
			key:          "TEST_BOOL_VAR",
			defaultValue: false,
			envValue:     "1",
			expected:     true,
		},
		{
			name:         "0 as false",
			key:          "TEST_BOOL_VAR",
			defaultValue: true,
			envValue:     "0",
			expected:     false,
		},
		{
			name:         "invalid boolean defaults",
			key:          "TEST_BOOL_VAR_INVALID",
			defaultValue: true,
			envValue:     "maybe",
			expected:     true,
		},
		{
			name:         "empty environment variable",
			key:          "TEST_BOOL_VAR_EMPTY",
			defaultValue: false,
			envValue:     "",
			expected:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Save original value
			originalValue := os.Getenv(tt.key)
			defer func() {
				if originalValue == "" {
					os.Unsetenv(tt.key)
				} else {
					os.Setenv(tt.key, originalValue)
				}
			}()

			// Set test environment
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
			} else {
				os.Unsetenv(tt.key)
			}

			result := getEnvBool(tt.key, tt.defaultValue)
			if result != tt.expected {
				t.Errorf("getEnvBool(%s, %v) = %v, want %v", tt.key, tt.defaultValue, result, tt.expected)
			}
		})
	}
}

// Mock service for testing certificate monitoring functions
type mockCertService struct {
	status *pb.GetCertificateStatusResponse
	err    error
}

func (m *mockCertService) GetCertificateStatus(ctx context.Context, req *pb.GetCertificateStatusRequest) (*pb.GetCertificateStatusResponse, error) {
	return m.status, m.err
}

func (m *mockCertService) RenewCertificate(ctx context.Context, req *pb.RenewCertificateRequest) (*pb.RenewCertificateResponse, error) {
	return &pb.RenewCertificateResponse{
		Success: true,
		Message: "Renewal successful",
	}, nil
}

func (m *mockCertService) DeployCertificate(ctx context.Context, req *pb.DeployCertificateRequest) (*pb.DeployCertificateResponse, error) {
	return &pb.DeployCertificateResponse{
		Success: true,
		Message: "Deployment successful",
	}, nil
}

func (m *mockCertService) GetConfig(ctx context.Context, req *pb.Empty) (*pb.GetConfigResponse, error) {
	return &pb.GetConfigResponse{
		AutoDeploymentEnabled: true,
	}, nil
}

func TestMonitoringFunctionsBehavior(t *testing.T) {
	t.Run("certificate monitoring context cancellation", func(t *testing.T) {
		mockService := &mockCertService{
			status: &pb.GetCertificateStatusResponse{
				Domain:          "test.com",
				IsValid:         true,
				DaysUntilExpiry: 30,
			},
		}

		// Create context that cancels quickly
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()

		// This should return quickly when context is cancelled
		done := make(chan bool)
		go func() {
			startCertificateMonitoring(ctx, &certmanager.Service{})
			done <- true
		}()

		select {
		case <-done:
			// Function should exit when context is cancelled
		case <-time.After(200 * time.Millisecond):
			t.Error("Certificate monitoring did not respect context cancellation")
		}
	})

	t.Run("auto renewal context cancellation", func(t *testing.T) {
		mockService := &mockCertService{
			status: &pb.GetCertificateStatusResponse{
				Domain:          "test.com",
				IsValid:         true,
				DaysUntilExpiry: 30,
			},
		}

		// Create context that cancels quickly
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()

		// This should return quickly when context is cancelled
		done := make(chan bool)
		go func() {
			startAutoRenewal(ctx, &certmanager.Service{})
			done <- true
		}()

		select {
		case <-done:
			// Function should exit when context is cancelled
		case <-time.After(200 * time.Millisecond):
			t.Error("Auto-renewal monitoring did not respect context cancellation")
		}
	})
}

// Integration test for configuration validation and directory creation
func TestConfigIntegration(t *testing.T) {
	tempDir := t.TempDir()

	config := &certmanager.Config{
		Domain:                "integration-test.com",
		Email:                 "test@integration-test.com",
		DNSProvider:           pb.DNSProvider_DNS_CLOUDFLARE,
		SSLDirectory:          filepath.Join(tempDir, "ssl"),
		BackupDirectory:       filepath.Join(tempDir, "backup"),
		RenewalWarningDays:    14,
		RenewalCriticalDays:   7,
		AutoRenewalEnabled:    true,
		AutoDeploymentEnabled: true,
		NotificationWebhooks:  []string{"https://webhook1.example.com", "https://webhook2.example.com"},
		DNSConfiguration: map[string]string{
			"cloudflare_api_token": "test-token",
		},
	}

	// Validate configuration
	err := validateConfig(config)
	if err != nil {
		t.Fatalf("Configuration validation failed: %v", err)
	}

	// Verify directories were created
	if _, err := os.Stat(config.SSLDirectory); os.IsNotExist(err) {
		t.Errorf("SSL directory was not created: %s", config.SSLDirectory)
	}
	if _, err := os.Stat(config.BackupDirectory); os.IsNotExist(err) {
		t.Errorf("Backup directory was not created: %s", config.BackupDirectory)
	}

	// Verify directory permissions
	info, err := os.Stat(config.SSLDirectory)
	if err != nil {
		t.Fatalf("Failed to get SSL directory info: %v", err)
	}
	if info.Mode().Perm() != 0755 {
		t.Errorf("SSL directory has incorrect permissions: %v", info.Mode().Perm())
	}
}
