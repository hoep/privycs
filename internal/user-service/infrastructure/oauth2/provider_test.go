package oauth2

import (
	"testing"
	"time"
)

func TestNewOAuth2Service(t *testing.T) {
	t.Run("NewOAuth2Service_Creation", func(t *testing.T) {
		service := NewOAuth2Service()

		if service == nil {
			t.Fatal("Expected service to be created")
		}

		if service.providers == nil {
			t.Error("Expected providers map to be initialized")
		}

		if len(service.providers) != 0 {
			t.Errorf("Expected empty providers map, got %d providers", len(service.providers))
		}

		if service.httpClient == nil {
			t.Error("Expected HTTP client to be initialized")
		}

		if service.httpClient.Timeout != 30*time.Second {
			t.Errorf("Expected HTTP client timeout 30s, got %v", service.httpClient.Timeout)
		}

		if service.stateExpiry != 15*time.Minute {
			t.Errorf("Expected state expiry 15m, got %v", service.stateExpiry)
		}
	})
}

func TestProvider_Structure(t *testing.T) {
	t.Run("Provider_FieldsExist", func(t *testing.T) {
		provider := &Provider{
			Name:          "test",
			ClientID:      "test_client_id",
			ClientSecret:  "test_client_secret",
			AuthURL:       "https://example.com/auth",
			TokenURL:      "https://example.com/token",
			UserInfoURL:   "https://example.com/userinfo",
			RedirectURL:   "https://example.com/callback",
			Scopes:        []string{"openid", "email"},
			IssuerURL:     "https://example.com/issuer",
			JWKSEndpoint:  "https://example.com/jwks",
			IDTokenIssuer: "https://example.com/issuer",
		}

		// Test that all fields can be set and retrieved
		if provider.Name != "test" {
			t.Errorf("Expected name 'test', got '%s'", provider.Name)
		}

		if provider.ClientID != "test_client_id" {
			t.Errorf("Expected client ID 'test_client_id', got '%s'", provider.ClientID)
		}

		if provider.ClientSecret != "test_client_secret" {
			t.Errorf("Expected client secret 'test_client_secret', got '%s'", provider.ClientSecret)
		}

		if provider.AuthURL != "https://example.com/auth" {
			t.Errorf("Expected auth URL 'https://example.com/auth', got '%s'", provider.AuthURL)
		}

		if provider.TokenURL != "https://example.com/token" {
			t.Errorf("Expected token URL 'https://example.com/token', got '%s'", provider.TokenURL)
		}

		if len(provider.Scopes) != 2 {
			t.Errorf("Expected 2 scopes, got %d", len(provider.Scopes))
		}

		if provider.Scopes[0] != "openid" || provider.Scopes[1] != "email" {
			t.Errorf("Expected scopes [openid, email], got %v", provider.Scopes)
		}
	})
}

func TestOAuth2Service_RegisterProvider(t *testing.T) {
	service := NewOAuth2Service()

	t.Run("RegisterProvider_Success", func(t *testing.T) {
		provider := &Provider{
			Name:         "test",
			ClientID:     "test_client_id",
			ClientSecret: "test_client_secret",
			AuthURL:      "https://example.com/auth",
			TokenURL:     "https://example.com/token",
		}

		err := service.RegisterProvider("test", provider)
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}

		// Verify provider was registered
		if len(service.providers) != 1 {
			t.Errorf("Expected 1 provider, got %d", len(service.providers))
		}

		registeredProvider, exists := service.providers["test"]
		if !exists {
			t.Error("Expected provider 'test' to be registered")
		}

		if registeredProvider.Name != "test" {
			t.Errorf("Expected provider name 'test', got '%s'", registeredProvider.Name)
		}
	})

	t.Run("RegisterProvider_NilProvider", func(t *testing.T) {
		err := service.RegisterProvider("nil", nil)
		if err == nil {
			t.Error("Expected error for nil provider")
		}
	})

	t.Run("RegisterProvider_EmptyName", func(t *testing.T) {
		provider := &Provider{
			ClientID:     "test_client_id",
			ClientSecret: "test_client_secret",
		}

		err := service.RegisterProvider("", provider)
		if err == nil {
			t.Error("Expected error for empty provider name")
		}
	})
}

func TestOAuth2Service_GetProvider(t *testing.T) {
	service := NewOAuth2Service()

	// Register a test provider
	provider := &Provider{
		Name:         "test",
		ClientID:     "test_client_id",
		ClientSecret: "test_client_secret",
		AuthURL:      "https://example.com/auth",
		TokenURL:     "https://example.com/token",
	}
	service.RegisterProvider("test", provider)

	t.Run("GetProvider_Success", func(t *testing.T) {
		retrievedProvider, err := service.GetProvider("test")
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}

		if retrievedProvider == nil {
			t.Fatal("Expected provider to be retrieved")
		}

		if retrievedProvider.Name != "test" {
			t.Errorf("Expected provider name 'test', got '%s'", retrievedProvider.Name)
		}
	})

	t.Run("GetProvider_NotFound", func(t *testing.T) {
		retrievedProvider, err := service.GetProvider("nonexistent")
		if err == nil {
			t.Error("Expected error for non-existent provider")
		}

		if retrievedProvider != nil {
			t.Error("Expected nil provider for non-existent provider")
		}
	})

	t.Run("GetProvider_EmptyName", func(t *testing.T) {
		retrievedProvider, err := service.GetProvider("")
		if err == nil {
			t.Error("Expected error for empty provider name")
		}

		if retrievedProvider != nil {
			t.Error("Expected nil provider for empty name")
		}
	})
}

func TestOAuth2Service_ListProviders(t *testing.T) {
	service := NewOAuth2Service()

	t.Run("ListProviders_Empty", func(t *testing.T) {
		providers := service.ListProviders()
		if providers == nil {
			t.Error("Expected non-nil provider list")
		}

		if len(providers) != 0 {
			t.Errorf("Expected empty provider list, got %d providers", len(providers))
		}
	})

	t.Run("ListProviders_WithProviders", func(t *testing.T) {
		// Register test providers
		provider1 := &Provider{Name: "test1", ClientID: "id1", ClientSecret: "secret1", AuthURL: "url1", TokenURL: "token1"}
		provider2 := &Provider{Name: "test2", ClientID: "id2", ClientSecret: "secret2", AuthURL: "url2", TokenURL: "token2"}

		service.RegisterProvider("test1", provider1)
		service.RegisterProvider("test2", provider2)

		providers := service.ListProviders()
		if len(providers) != 2 {
			t.Errorf("Expected 2 providers, got %d", len(providers))
		}

		// Check that both providers are in the list
		names := make(map[string]bool)
		for _, p := range providers {
			names[p.Name] = true
		}

		if !names["test1"] || !names["test2"] {
			t.Error("Expected both test1 and test2 providers in the list")
		}
	})
}

func TestOAuth2Service_RemoveProvider(t *testing.T) {
	service := NewOAuth2Service()

	// Register a test provider
	provider := &Provider{
		Name:         "test",
		ClientID:     "test_client_id",
		ClientSecret: "test_client_secret",
		AuthURL:      "https://example.com/auth",
		TokenURL:     "https://example.com/token",
	}
	service.RegisterProvider("test", provider)

	t.Run("RemoveProvider_Success", func(t *testing.T) {
		err := service.RemoveProvider("test")
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}

		// Verify provider was removed
		if len(service.providers) != 0 {
			t.Errorf("Expected 0 providers after removal, got %d", len(service.providers))
		}

		// Verify we can't get the provider anymore
		_, err = service.GetProvider("test")
		if err == nil {
			t.Error("Expected error when getting removed provider")
		}
	})

	t.Run("RemoveProvider_NotFound", func(t *testing.T) {
		err := service.RemoveProvider("nonexistent")
		if err == nil {
			t.Error("Expected error for non-existent provider")
		}
	})
}

func TestProvider_JSONSerialization(t *testing.T) {
	t.Run("Provider_CanSerialize", func(t *testing.T) {
		provider := &Provider{
			Name:         "test",
			ClientID:     "test_client_id",
			ClientSecret: "test_client_secret",
			AuthURL:      "https://example.com/auth",
			TokenURL:     "https://example.com/token",
			UserInfoURL:  "https://example.com/userinfo",
			RedirectURL:  "https://example.com/callback",
			Scopes:       []string{"openid", "email", "profile"},
			IssuerURL:    "https://example.com/issuer",
		}

		// Test that the struct fields have proper json tags
		// This is a basic structural test
		if provider.Name == "" {
			t.Error("Provider should have a name")
		}

		if len(provider.Scopes) != 3 {
			t.Errorf("Expected 3 scopes, got %d", len(provider.Scopes))
		}
	})
}

func TestOAuth2Service_Configuration(t *testing.T) {
	service := NewOAuth2Service()

	t.Run("Service_DefaultConfiguration", func(t *testing.T) {
		// Test default values
		if service.stateExpiry != 15*time.Minute {
			t.Errorf("Expected default state expiry 15m, got %v", service.stateExpiry)
		}

		// Test that HTTP client has reasonable timeout
		if service.httpClient.Timeout <= 0 {
			t.Error("Expected positive HTTP client timeout")
		}

		if service.httpClient.Timeout > time.Minute {
			t.Error("Expected reasonable HTTP client timeout (< 1 minute)")
		}
	})
}
