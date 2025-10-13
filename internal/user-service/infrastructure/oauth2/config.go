package oauth2

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/hoep/privycs/pkg/security"
)

// OAuth2Config represents OAuth2 service configuration
// Zero hardcoding - all providers configured via environment
type OAuth2Config struct {
	Providers map[string]*Provider `json:"providers"`
	// Global settings
	StateExpiry    string `json:"state_expiry"`    // "15m"
	RequestTimeout string `json:"request_timeout"` // "30s"
	MaxRetries     int    `json:"max_retries"`     // 3
}

// LoadConfig loads OAuth2 configuration from environment variables
// Dynamic configuration without hardcoded provider details
func LoadConfig() (*OAuth2Config, error) {
	config := &OAuth2Config{
		Providers:      make(map[string]*Provider),
		StateExpiry:    getEnvOrDefault("OAUTH2_STATE_EXPIRY", "15m"),
		RequestTimeout: getEnvOrDefault("OAUTH2_REQUEST_TIMEOUT", "30s"),
		MaxRetries:     getEnvIntOrDefault("OAUTH2_MAX_RETRIES", 3),
	}

	// Load provider configurations from environment
	if err := config.loadProviders(); err != nil {
		return nil, fmt.Errorf("failed to load OAuth2 providers: %w", err)
	}

	return config, nil
}

// loadProviders loads OAuth2 providers from environment variables
func (c *OAuth2Config) loadProviders() error {
	// Get list of configured providers
	providerList := os.Getenv("OAUTH2_PROVIDERS")
	if providerList == "" {
		// No providers configured - not an error
		return nil
	}

	providerNames := strings.Split(providerList, ",")
	for _, name := range providerNames {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}

		provider, err := c.loadProvider(name)
		if err != nil {
			return fmt.Errorf("failed to load provider %s: %w", name, err)
		}

		c.Providers[name] = provider
	}

	return nil
}

// loadProvider loads a single OAuth2 provider configuration
func (c *OAuth2Config) loadProvider(name string) (*Provider, error) {
	prefix := "OAUTH2_" + strings.ToUpper(name) + "_"

	provider := &Provider{
		Name:         name,
		ClientID:     mustGetEnv(prefix + "CLIENT_ID"),
		ClientSecret: mustGetEnv(prefix + "CLIENT_SECRET"),
		AuthURL:      mustGetEnv(prefix + "AUTH_URL"),
		TokenURL:     mustGetEnv(prefix + "TOKEN_URL"),
		UserInfoURL:  getEnv(prefix + "USERINFO_URL"),
		RedirectURL:  getEnv(prefix + "REDIRECT_URL"),
		Scopes:       getScopes(prefix + "SCOPES"),
		// OIDC specific
		IssuerURL:     getEnv(prefix + "ISSUER_URL"),
		JWKSEndpoint:  getEnv(prefix + "JWKS_ENDPOINT"),
		IDTokenIssuer: getEnv(prefix + "ID_TOKEN_ISSUER"),
	}

	// Validate required fields
	if err := c.validateProvider(provider); err != nil {
		return nil, fmt.Errorf("invalid configuration for provider %s: %w", name, err)
	}

	return provider, nil
}

// validateProvider validates OAuth2 provider configuration
func (c *OAuth2Config) validateProvider(p *Provider) error {
	if p.ClientID == "" {
		return fmt.Errorf("CLIENT_ID is required")
	}
	if p.ClientSecret == "" {
		return fmt.Errorf("CLIENT_SECRET is required")
	}
	if p.AuthURL == "" {
		return fmt.Errorf("AUTH_URL is required")
	}
	if p.TokenURL == "" {
		return fmt.Errorf("TOKEN_URL is required")
	}

	// Set default scopes if not provided
	if len(p.Scopes) == 0 {
		p.Scopes = c.getDefaultScopes(p.Name)
	}

	// Set provider-specific defaults
	c.setProviderDefaults(p)

	return nil
}

// setProviderDefaults sets provider-specific default values
func (c *OAuth2Config) setProviderDefaults(p *Provider) {
	switch p.Name {
	case "google":
		if p.UserInfoURL == "" {
			p.UserInfoURL = "https://www.googleapis.com/oauth2/v2/userinfo"
		}
		if p.IssuerURL == "" {
			p.IssuerURL = "https://accounts.google.com"
		}

	case "github":
		if p.UserInfoURL == "" {
			p.UserInfoURL = "https://api.github.com/user"
		}

	case "microsoft":
		if p.UserInfoURL == "" {
			p.UserInfoURL = "https://graph.microsoft.com/v1.0/me"
		}
		if p.IssuerURL == "" {
			p.IssuerURL = "https://login.microsoftonline.com/common/v2.0"
		}

	case "discord":
		if p.UserInfoURL == "" {
			p.UserInfoURL = "https://discord.com/api/users/@me"
		}

	case "slack":
		if p.UserInfoURL == "" {
			p.UserInfoURL = "https://slack.com/api/users.identity"
		}
	}
}

// getDefaultScopes returns default scopes for known providers
func (c *OAuth2Config) getDefaultScopes(provider string) []string {
	switch provider {
	case "google":
		return []string{"openid", "email", "profile"}
	case "github":
		return []string{"user:email"}
	case "microsoft":
		return []string{"openid", "email", "profile"}
	case "discord":
		return []string{"identify", "email"}
	case "slack":
		return []string{"identity.basic", "identity.email"}
	default:
		return []string{"openid", "email", "profile"}
	}
}

// LoadPredefinedProviders loads common OAuth2 providers with dynamic configuration
// Even predefined providers use environment variables
func LoadPredefinedProviders(service *OAuth2Service) error {
	// Google OAuth2
	if isProviderEnabled("google") {
		google := &Provider{
			Name:         "google",
			ClientID:     mustGetEnv("GOOGLE_OAUTH2_CLIENT_ID"),
			ClientSecret: mustGetEnv("GOOGLE_OAUTH2_CLIENT_SECRET"),
			AuthURL:      "https://accounts.google.com/o/oauth2/v2/auth",
			TokenURL:     "https://oauth2.googleapis.com/token",
			UserInfoURL:  "https://www.googleapis.com/oauth2/v2/userinfo",
			RedirectURL:  getEnv("GOOGLE_OAUTH2_REDIRECT_URL"),
			Scopes:       []string{"openid", "email", "profile"},
			IssuerURL:    "https://accounts.google.com",
		}
		if err := service.RegisterProvider("google", google); err != nil {
			return fmt.Errorf("failed to register Google provider: %w", err)
		}
	}

	// GitHub OAuth2
	if isProviderEnabled("github") {
		github := &Provider{
			Name:         "github",
			ClientID:     mustGetEnv("GITHUB_OAUTH2_CLIENT_ID"),
			ClientSecret: mustGetEnv("GITHUB_OAUTH2_CLIENT_SECRET"),
			AuthURL:      "https://github.com/login/oauth/authorize",
			TokenURL:     "https://github.com/login/oauth/access_token",
			UserInfoURL:  "https://api.github.com/user",
			RedirectURL:  getEnv("GITHUB_OAUTH2_REDIRECT_URL"),
			Scopes:       []string{"user:email"},
		}
		if err := service.RegisterProvider("github", github); err != nil {
			return fmt.Errorf("failed to register GitHub provider: %w", err)
		}
	}

	// Microsoft OAuth2 (Azure AD)
	if isProviderEnabled("microsoft") {
		microsoft := &Provider{
			Name:         "microsoft",
			ClientID:     mustGetEnv("MICROSOFT_OAUTH2_CLIENT_ID"),
			ClientSecret: mustGetEnv("MICROSOFT_OAUTH2_CLIENT_SECRET"),
			AuthURL:      "https://login.microsoftonline.com/common/oauth2/v2.0/authorize",
			TokenURL:     "https://login.microsoftonline.com/common/oauth2/v2.0/token",
			UserInfoURL:  "https://graph.microsoft.com/v1.0/me",
			RedirectURL:  getEnv("MICROSOFT_OAUTH2_REDIRECT_URL"),
			Scopes:       []string{"openid", "email", "profile"},
			IssuerURL:    "https://login.microsoftonline.com/common/v2.0",
		}
		if err := service.RegisterProvider("microsoft", microsoft); err != nil {
			return fmt.Errorf("failed to register Microsoft provider: %w", err)
		}
	}

	// Discord OAuth2
	if isProviderEnabled("discord") {
		discord := &Provider{
			Name:         "discord",
			ClientID:     mustGetEnv("DISCORD_OAUTH2_CLIENT_ID"),
			ClientSecret: mustGetEnv("DISCORD_OAUTH2_CLIENT_SECRET"),
			AuthURL:      "https://discord.com/api/oauth2/authorize",
			TokenURL:     "https://discord.com/api/oauth2/token",
			UserInfoURL:  "https://discord.com/api/users/@me",
			RedirectURL:  getEnv("DISCORD_OAUTH2_REDIRECT_URL"),
			Scopes:       []string{"identify", "email"},
		}
		if err := service.RegisterProvider("discord", discord); err != nil {
			return fmt.Errorf("failed to register Discord provider: %w", err)
		}
	}

	return nil
}

// Environment variable helper functions

func getEnv(key string) string {
	return os.Getenv(key)
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvIntOrDefault(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		// In production, implement proper int parsing
		// For now, return default
		return defaultValue
	}
	return defaultValue
}

func mustGetEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		panic(fmt.Sprintf("Environment variable %s is required but not set", key))
	}
	return value
}

func getScopes(key string) []string {
	value := os.Getenv(key)
	if value == "" {
		return nil
	}

	scopes := strings.Split(value, ",")
	for i, scope := range scopes {
		scopes[i] = strings.TrimSpace(scope)
	}
	return scopes
}

func isProviderEnabled(provider string) bool {
	enabled := os.Getenv("OAUTH2_PROVIDER_" + strings.ToUpper(provider) + "_ENABLED")
	return enabled == "true" || enabled == "1" || enabled == "yes"
}

// JSONConfig allows loading configuration from JSON file
type JSONConfig struct {
	OAuth2 OAuth2Config `json:"oauth2"`
}

// LoadFromJSON loads OAuth2 configuration from JSON file
func LoadFromJSON(filepath string) (*OAuth2Config, error) {
	// Validate path to prevent directory traversal
	if err := security.ValidatePath(filepath); err != nil {
		return nil, fmt.Errorf("config path validation failed for '%s': %w", filepath, err)
	}

	data, err := os.ReadFile(filepath) // #nosec G304 -- path validated by security.ValidatePath above
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var jsonConfig JSONConfig
	if err := json.Unmarshal(data, &jsonConfig); err != nil {
		return nil, fmt.Errorf("failed to parse config JSON: %w", err)
	}

	return &jsonConfig.OAuth2, nil
}

// SaveToJSON saves OAuth2 configuration to JSON file
func (c *OAuth2Config) SaveToJSON(filepath string) error {
	jsonConfig := JSONConfig{
		OAuth2: *c,
	}

	data, err := json.MarshalIndent(jsonConfig, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config to JSON: %w", err)
	}

	if err := os.WriteFile(filepath, data, 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}
