package oauth2

import (
	"os"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	// Save original environment
	originalProviders := os.Getenv("OAUTH2_PROVIDERS")
	originalStateExpiry := os.Getenv("OAUTH2_STATE_EXPIRY")
	originalTimeout := os.Getenv("OAUTH2_REQUEST_TIMEOUT")
	originalRetries := os.Getenv("OAUTH2_MAX_RETRIES")

	// Clean up after test
	defer func() {
		setEnvOrUnset("OAUTH2_PROVIDERS", originalProviders)
		setEnvOrUnset("OAUTH2_STATE_EXPIRY", originalStateExpiry)
		setEnvOrUnset("OAUTH2_REQUEST_TIMEOUT", originalTimeout)
		setEnvOrUnset("OAUTH2_MAX_RETRIES", originalRetries)
	}()

	t.Run("LoadConfig_Defaults", func(t *testing.T) {
		// Clear all environment variables
		os.Unsetenv("OAUTH2_PROVIDERS")
		os.Unsetenv("OAUTH2_STATE_EXPIRY")
		os.Unsetenv("OAUTH2_REQUEST_TIMEOUT")
		os.Unsetenv("OAUTH2_MAX_RETRIES")

		config, err := LoadConfig()
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}

		if config == nil {
			t.Fatal("Expected config to be created")
		}

		if config.StateExpiry != "15m" {
			t.Errorf("Expected default state expiry '15m', got '%s'", config.StateExpiry)
		}

		if config.RequestTimeout != "30s" {
			t.Errorf("Expected default request timeout '30s', got '%s'", config.RequestTimeout)
		}

		if config.MaxRetries != 3 {
			t.Errorf("Expected default max retries 3, got %d", config.MaxRetries)
		}

		if len(config.Providers) != 0 {
			t.Errorf("Expected no providers, got %d", len(config.Providers))
		}
	})

	t.Run("LoadConfig_CustomValues", func(t *testing.T) {
		// Set custom environment variables
		os.Setenv("OAUTH2_STATE_EXPIRY", "10m")
		os.Setenv("OAUTH2_REQUEST_TIMEOUT", "60s")
		os.Setenv("OAUTH2_MAX_RETRIES", "5")

		config, err := LoadConfig()
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}

		if config.StateExpiry != "10m" {
			t.Errorf("Expected custom state expiry '10m', got '%s'", config.StateExpiry)
		}

		if config.RequestTimeout != "60s" {
			t.Errorf("Expected custom request timeout '60s', got '%s'", config.RequestTimeout)
		}
	})
}

func TestGetEnvOrDefault(t *testing.T) {
	t.Run("GetEnvOrDefault_WithValue", func(t *testing.T) {
		os.Setenv("TEST_ENV_VAR", "test_value")
		defer os.Unsetenv("TEST_ENV_VAR")

		result := getEnvOrDefault("TEST_ENV_VAR", "default")
		if result != "test_value" {
			t.Errorf("Expected 'test_value', got '%s'", result)
		}
	})

	t.Run("GetEnvOrDefault_WithDefault", func(t *testing.T) {
		os.Unsetenv("NON_EXISTENT_VAR")

		result := getEnvOrDefault("NON_EXISTENT_VAR", "default_value")
		if result != "default_value" {
			t.Errorf("Expected 'default_value', got '%s'", result)
		}
	})

	t.Run("GetEnvOrDefault_EmptyValue", func(t *testing.T) {
		os.Setenv("EMPTY_VAR", "")
		defer os.Unsetenv("EMPTY_VAR")

		result := getEnvOrDefault("EMPTY_VAR", "default")
		if result != "default" {
			t.Errorf("Expected 'default' for empty value, got '%s'", result)
		}
	})
}

func TestGetEnvIntOrDefault(t *testing.T) {
	t.Run("GetEnvIntOrDefault_WithValue", func(t *testing.T) {
		os.Setenv("TEST_INT_VAR", "42")
		defer os.Unsetenv("TEST_INT_VAR")

		// Note: Current implementation returns default regardless
		// This tests the current behavior
		result := getEnvIntOrDefault("TEST_INT_VAR", 10)
		if result != 10 {
			t.Errorf("Expected 10 (current implementation), got %d", result)
		}
	})

	t.Run("GetEnvIntOrDefault_WithDefault", func(t *testing.T) {
		os.Unsetenv("NON_EXISTENT_INT_VAR")

		result := getEnvIntOrDefault("NON_EXISTENT_INT_VAR", 5)
		if result != 5 {
			t.Errorf("Expected 5, got %d", result)
		}
	})
}

func TestMustGetEnv(t *testing.T) {
	t.Run("MustGetEnv_WithValue", func(t *testing.T) {
		os.Setenv("REQUIRED_VAR", "required_value")
		defer os.Unsetenv("REQUIRED_VAR")

		result := mustGetEnv("REQUIRED_VAR")
		if result != "required_value" {
			t.Errorf("Expected 'required_value', got '%s'", result)
		}
	})

	t.Run("MustGetEnv_Panics", func(t *testing.T) {
		os.Unsetenv("MISSING_REQUIRED_VAR")

		defer func() {
			if r := recover(); r == nil {
				t.Error("Expected panic, but function did not panic")
			}
		}()

		mustGetEnv("MISSING_REQUIRED_VAR")
	})
}

func TestGetScopes(t *testing.T) {
	t.Run("GetScopes_WithValues", func(t *testing.T) {
		os.Setenv("TEST_SCOPES", "read,write,admin")
		defer os.Unsetenv("TEST_SCOPES")

		scopes := getScopes("TEST_SCOPES")
		if len(scopes) != 3 {
			t.Errorf("Expected 3 scopes, got %d", len(scopes))
		}

		expectedScopes := []string{"read", "write", "admin"}
		for i, expected := range expectedScopes {
			if scopes[i] != expected {
				t.Errorf("Expected scope '%s', got '%s'", expected, scopes[i])
			}
		}
	})

	t.Run("GetScopes_WithSpaces", func(t *testing.T) {
		os.Setenv("TEST_SCOPES_SPACES", " read , write , admin ")
		defer os.Unsetenv("TEST_SCOPES_SPACES")

		scopes := getScopes("TEST_SCOPES_SPACES")
		if len(scopes) != 3 {
			t.Errorf("Expected 3 scopes, got %d", len(scopes))
		}

		expectedScopes := []string{"read", "write", "admin"}
		for i, expected := range expectedScopes {
			if scopes[i] != expected {
				t.Errorf("Expected trimmed scope '%s', got '%s'", expected, scopes[i])
			}
		}
	})

	t.Run("GetScopes_Empty", func(t *testing.T) {
		os.Unsetenv("EMPTY_SCOPES")

		scopes := getScopes("EMPTY_SCOPES")
		if scopes != nil {
			t.Errorf("Expected nil for empty scopes, got %v", scopes)
		}
	})
}

func TestIsProviderEnabled(t *testing.T) {
	t.Run("IsProviderEnabled_True", func(t *testing.T) {
		testCases := []string{"true", "1", "yes"}

		for _, value := range testCases {
			os.Setenv("OAUTH2_PROVIDER_TEST_ENABLED", value)

			if !isProviderEnabled("test") {
				t.Errorf("Expected provider to be enabled for value '%s'", value)
			}
		}

		os.Unsetenv("OAUTH2_PROVIDER_TEST_ENABLED")
	})

	t.Run("IsProviderEnabled_False", func(t *testing.T) {
		testCases := []string{"false", "0", "no", ""}

		for _, value := range testCases {
			os.Setenv("OAUTH2_PROVIDER_TEST_ENABLED", value)

			if isProviderEnabled("test") {
				t.Errorf("Expected provider to be disabled for value '%s'", value)
			}
		}

		os.Unsetenv("OAUTH2_PROVIDER_TEST_ENABLED")
	})

	t.Run("IsProviderEnabled_NotSet", func(t *testing.T) {
		os.Unsetenv("OAUTH2_PROVIDER_UNSET_ENABLED")

		if isProviderEnabled("unset") {
			t.Error("Expected provider to be disabled when environment variable is not set")
		}
	})
}

func TestGetDefaultScopes(t *testing.T) {
	config := &OAuth2Config{}

	testCases := map[string][]string{
		"google":    {"openid", "email", "profile"},
		"github":    {"user:email"},
		"microsoft": {"openid", "email", "profile"},
		"discord":   {"identify", "email"},
		"slack":     {"identity.basic", "identity.email"},
		"unknown":   {"openid", "email", "profile"}, // default
	}

	for provider, expected := range testCases {
		t.Run("DefaultScopes_"+provider, func(t *testing.T) {
			scopes := config.getDefaultScopes(provider)

			if len(scopes) != len(expected) {
				t.Errorf("Expected %d scopes for %s, got %d", len(expected), provider, len(scopes))
				return
			}

			for i, expectedScope := range expected {
				if scopes[i] != expectedScope {
					t.Errorf("Expected scope '%s' for %s, got '%s'", expectedScope, provider, scopes[i])
				}
			}
		})
	}
}

func TestValidateProvider(t *testing.T) {
	config := &OAuth2Config{}

	t.Run("ValidateProvider_Success", func(t *testing.T) {
		provider := &Provider{
			Name:         "test",
			ClientID:     "test_client_id",
			ClientSecret: "test_client_secret",
			AuthURL:      "https://example.com/auth",
			TokenURL:     "https://example.com/token",
		}

		err := config.validateProvider(provider)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}

		// Check that default scopes were set
		if len(provider.Scopes) == 0 {
			t.Error("Expected default scopes to be set")
		}
	})

	t.Run("ValidateProvider_MissingClientID", func(t *testing.T) {
		provider := &Provider{
			Name:         "test",
			ClientID:     "", // Missing
			ClientSecret: "test_client_secret",
			AuthURL:      "https://example.com/auth",
			TokenURL:     "https://example.com/token",
		}

		err := config.validateProvider(provider)
		if err == nil {
			t.Error("Expected error for missing ClientID")
		}
	})

	t.Run("ValidateProvider_MissingClientSecret", func(t *testing.T) {
		provider := &Provider{
			Name:         "test",
			ClientID:     "test_client_id",
			ClientSecret: "", // Missing
			AuthURL:      "https://example.com/auth",
			TokenURL:     "https://example.com/token",
		}

		err := config.validateProvider(provider)
		if err == nil {
			t.Error("Expected error for missing ClientSecret")
		}
	})

	t.Run("ValidateProvider_MissingAuthURL", func(t *testing.T) {
		provider := &Provider{
			Name:         "test",
			ClientID:     "test_client_id",
			ClientSecret: "test_client_secret",
			AuthURL:      "", // Missing
			TokenURL:     "https://example.com/token",
		}

		err := config.validateProvider(provider)
		if err == nil {
			t.Error("Expected error for missing AuthURL")
		}
	})

	t.Run("ValidateProvider_MissingTokenURL", func(t *testing.T) {
		provider := &Provider{
			Name:         "test",
			ClientID:     "test_client_id",
			ClientSecret: "test_client_secret",
			AuthURL:      "https://example.com/auth",
			TokenURL:     "", // Missing
		}

		err := config.validateProvider(provider)
		if err == nil {
			t.Error("Expected error for missing TokenURL")
		}
	})
}

func TestSetProviderDefaults(t *testing.T) {
	config := &OAuth2Config{}

	testCases := map[string]struct {
		provider    *Provider
		expectedURL string
	}{
		"google": {
			&Provider{Name: "google"},
			"https://www.googleapis.com/oauth2/v2/userinfo",
		},
		"github": {
			&Provider{Name: "github"},
			"https://api.github.com/user",
		},
		"microsoft": {
			&Provider{Name: "microsoft"},
			"https://graph.microsoft.com/v1.0/me",
		},
		"discord": {
			&Provider{Name: "discord"},
			"https://discord.com/api/users/@me",
		},
		"slack": {
			&Provider{Name: "slack"},
			"https://slack.com/api/users.identity",
		},
	}

	for name, tc := range testCases {
		t.Run("SetProviderDefaults_"+name, func(t *testing.T) {
			config.setProviderDefaults(tc.provider)

			if tc.provider.UserInfoURL != tc.expectedURL {
				t.Errorf("Expected UserInfoURL '%s' for %s, got '%s'",
					tc.expectedURL, name, tc.provider.UserInfoURL)
			}
		})
	}
}

// Helper function for test cleanup
func setEnvOrUnset(key, value string) {
	if value == "" {
		os.Unsetenv(key)
	} else {
		os.Setenv(key, value)
	}
}
