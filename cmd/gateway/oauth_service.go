package main

import (
	"encoding/json"
	"os"
	"time"
)

// OAuthProviderService handles OAuth provider operations
type OAuthProviderService struct {
	connectionPool *ConnectionPoolManager
	config         *OAuthConfig
}

// NewOAuthProviderService creates a new OAuth provider service
func NewOAuthProviderService(connectionPool *ConnectionPoolManager) (*OAuthProviderService, error) {
	// Load BaseURL from config
	baseURL := "https://" + getHostname() // fallback default -- host-derived, not a brand domain
	configData, err := os.ReadFile(privycsConfigPath())
	if err == nil {
		var jsonConfig map[string]interface{}
		if err := json.Unmarshal(configData, &jsonConfig); err == nil {
			if frontend, ok := jsonConfig["frontend"].(map[string]interface{}); ok {
				if apiBaseURL, ok := frontend["api_base_url"].(string); ok {
					baseURL = apiBaseURL
				}
			}
		}
	}

	config := &OAuthConfig{
		BaseURL:         baseURL,
		StateExpiry:     10 * time.Minute,
		CallbackTimeout: 30 * time.Second,
		MaxProviders:    10,
	}

	return &OAuthProviderService{
		connectionPool: connectionPool,
		config:         config,
	}, nil
}
