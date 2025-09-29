package main

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
)

// OAuthProviderService handles OAuth provider operations
type OAuthProviderService struct {
	connectionPool *ConnectionPoolManager
	config         *OAuthConfig
}

// OAuthConfig contains OAuth service configuration
type OAuthConfig struct {
	BaseURL          string
	StateExpiry      time.Duration
	CallbackTimeout  time.Duration
	MaxProviders     int
	AllowedRedirects []string
}

// OAuthProvider represents an OAuth provider configuration
type OAuthProvider struct {
	ID                       string                 `json:"id"`
	Name                     string                 `json:"name"`
	ProviderType             string                 `json:"provider_type"`
	ClientID                 string                 `json:"client_id"`
	ClientSecret             string                 `json:"client_secret,omitempty"` // Use proper JSON mapping
	AuthURL                  string                 `json:"auth_url"`
	TokenURL                 string                 `json:"token_url"`
	UserInfoURL              string                 `json:"user_info_url"`
	Scopes                   []string               `json:"scopes"`
	AdditionalParams         map[string]interface{} `json:"additional_params,omitempty"`
	ButtonText               string                 `json:"button_text"`
	ButtonColor              string                 `json:"button_color"`
	IconURL                  string                 `json:"icon_url,omitempty"`
	DisplayOrder             int                    `json:"display_order"`
	Enabled                  bool                   `json:"enabled"`
	AllowRegistration        bool                   `json:"allow_registration"`
	AutoLinkAccounts         bool                   `json:"auto_link_accounts"`
	RequireEmailVerification bool                   `json:"require_email_verification"`
	PKCEEnabled              bool                   `json:"pkce_enabled"`
	StateVerification        bool                   `json:"state_verification"`
	CreatedAt                time.Time              `json:"created_at"`
	UpdatedAt                time.Time              `json:"updated_at"`
	CreatedBy                string                 `json:"created_by,omitempty"`
}

// OAuthUserAccount represents a user's linked OAuth account
type OAuthUserAccount struct {
	ID                  string                 `json:"id"`
	UserID              string                 `json:"user_id"`
	ProviderID          string                 `json:"provider_id"`
	ProviderUserID      string                 `json:"provider_user_id"`
	ProviderUsername    string                 `json:"provider_username,omitempty"`
	ProviderEmail       string                 `json:"provider_email,omitempty"`
	ProviderDisplayName string                 `json:"provider_display_name,omitempty"`
	ProviderAvatarURL   string                 `json:"provider_avatar_url,omitempty"`
	ProviderData        map[string]interface{} `json:"provider_data,omitempty"`
	AccountStatus       string                 `json:"account_status"`
	LastLoginAt         *time.Time             `json:"last_login_at,omitempty"`
	LoginCount          int                    `json:"login_count"`
	LinkedAt            time.Time              `json:"linked_at"`
	UpdatedAt           time.Time              `json:"updated_at"`
}

// OAuthState represents temporary OAuth state for CSRF protection
type OAuthState struct {
	ID                  string    `json:"id"`
	StateToken          string    `json:"state_token"`
	ProviderID          string    `json:"provider_id"`
	CodeVerifier        string    `json:"code_verifier,omitempty"`
	CodeChallenge       string    `json:"code_challenge,omitempty"`
	CodeChallengeMethod string    `json:"code_challenge_method,omitempty"`
	OriginalURL         string    `json:"original_url,omitempty"`
	UserAgent           string    `json:"user_agent,omitempty"`
	IPAddress           string    `json:"ip_address,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
	ExpiresAt           time.Time `json:"expires_at"`
}

// OAuthUserInfo represents user information from OAuth provider
type OAuthUserInfo struct {
	ID        string                 `json:"id"`
	Email     string                 `json:"email"`
	Username  string                 `json:"username,omitempty"`
	Name      string                 `json:"name,omitempty"`
	FirstName string                 `json:"first_name,omitempty"`
	LastName  string                 `json:"last_name,omitempty"`
	AvatarURL string                 `json:"avatar_url,omitempty"`
	Verified  bool                   `json:"verified"`
	RawData   map[string]interface{} `json:"raw_data,omitempty"`
}

// NewOAuthProviderService creates a new OAuth provider service
func NewOAuthProviderService(connectionPool *ConnectionPoolManager) (*OAuthProviderService, error) {
	// Load BaseURL from config
	baseURL := "https://app.privycs.com" // fallback default
	configData, err := os.ReadFile("config/privycs.json")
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

// GetProviders retrieves all OAuth providers
func (s *OAuthProviderService) GetProviders(enabledOnly bool) ([]*OAuthProvider, error) {
	db := s.connectionPool.GetDB()

	query := `
		SELECT id, name, provider_type, client_id, auth_url, token_url, user_info_url,
		       scopes, additional_params, button_text, button_color, icon_url, 
		       display_order, enabled, allow_registration, auto_link_accounts,
		       require_email_verification, pkce_enabled, state_verification,
		       created_at, updated_at, created_by
		FROM oauth_providers
	`

	args := []interface{}{}
	if enabledOnly {
		query += " WHERE enabled = true"
	}
	query += " ORDER BY display_order, name"

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query OAuth providers: %w", err)
	}
	defer rows.Close()

	var providers []*OAuthProvider
	for rows.Next() {
		var provider OAuthProvider
		var scopesJSON string
		var additionalParamsJSON, iconURL, createdBy sql.NullString

		err := rows.Scan(
			&provider.ID, &provider.Name, &provider.ProviderType, &provider.ClientID,
			&provider.AuthURL, &provider.TokenURL, &provider.UserInfoURL,
			&scopesJSON, &additionalParamsJSON, &provider.ButtonText, &provider.ButtonColor,
			&iconURL, &provider.DisplayOrder, &provider.Enabled,
			&provider.AllowRegistration, &provider.AutoLinkAccounts,
			&provider.RequireEmailVerification, &provider.PKCEEnabled, &provider.StateVerification,
			&provider.CreatedAt, &provider.UpdatedAt, &createdBy,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan OAuth provider: %w", err)
		}

		// Parse JSON fields
		if err := json.Unmarshal([]byte(scopesJSON), &provider.Scopes); err != nil {
			log.Printf("Warning: failed to parse scopes for provider %s: %v", provider.ID, err)
			provider.Scopes = []string{}
		}

		if additionalParamsJSON.Valid && additionalParamsJSON.String != "" {
			if err := json.Unmarshal([]byte(additionalParamsJSON.String), &provider.AdditionalParams); err != nil {
				log.Printf("Warning: failed to parse additional params for provider %s: %v", provider.ID, err)
			}
		}

		if iconURL.Valid {
			provider.IconURL = iconURL.String
		}

		if createdBy.Valid {
			provider.CreatedBy = createdBy.String
		}

		providers = append(providers, &provider)
	}

	return providers, nil
}

// GetProvider retrieves a specific OAuth provider by ID
func (s *OAuthProviderService) GetProvider(providerID string) (*OAuthProvider, error) {
	db := s.connectionPool.GetDB()

	query := `
		SELECT id, name, provider_type, client_id, client_secret_encrypted, encryption_key_id,
		       auth_url, token_url, user_info_url, scopes, additional_params,
		       button_text, button_color, icon_url, display_order, enabled,
		       allow_registration, auto_link_accounts, require_email_verification,
		       pkce_enabled, state_verification, created_at, updated_at, created_by
		FROM oauth_providers
		WHERE id = $1
	`

	var provider OAuthProvider
	var clientSecretEncrypted, encryptionKeyID, scopesJSON, additionalParamsJSON string
	var createdBy sql.NullString

	err := db.QueryRow(query, providerID).Scan(
		&provider.ID, &provider.Name, &provider.ProviderType, &provider.ClientID,
		&clientSecretEncrypted, &encryptionKeyID, &provider.AuthURL, &provider.TokenURL,
		&provider.UserInfoURL, &scopesJSON, &additionalParamsJSON,
		&provider.ButtonText, &provider.ButtonColor, &provider.IconURL,
		&provider.DisplayOrder, &provider.Enabled, &provider.AllowRegistration,
		&provider.AutoLinkAccounts, &provider.RequireEmailVerification,
		&provider.PKCEEnabled, &provider.StateVerification,
		&provider.CreatedAt, &provider.UpdatedAt, &createdBy,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("OAuth provider not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get OAuth provider: %w", err)
	}

	// For now, use client secret as stored (TODO: implement proper encryption)
	if clientSecretEncrypted != "ENCRYPTED_PLACEHOLDER" && clientSecretEncrypted != "" {
		provider.ClientSecret = clientSecretEncrypted
	}

	// Parse JSON fields
	if err := json.Unmarshal([]byte(scopesJSON), &provider.Scopes); err != nil {
		log.Printf("Warning: failed to parse scopes for provider %s: %v", provider.ID, err)
		provider.Scopes = []string{}
	}

	if additionalParamsJSON != "" {
		if err := json.Unmarshal([]byte(additionalParamsJSON), &provider.AdditionalParams); err != nil {
			log.Printf("Warning: failed to parse additional params for provider %s: %v", provider.ID, err)
		}
	}

	if createdBy.Valid {
		provider.CreatedBy = createdBy.String
	}

	return &provider, nil
}

// CreateProvider creates a new OAuth provider
func (s *OAuthProviderService) CreateProvider(provider *OAuthProvider, createdByUserID string) error {
	if provider.Name == "" || provider.ProviderType == "" || provider.ClientID == "" {
		return fmt.Errorf("name, provider_type, and client_id are required")
	}

	// For now, store client secret as plain text (TODO: implement proper encryption)
	encryptedSecret := provider.ClientSecret
	keyID := "default-key"

	// Generate ID
	provider.ID = uuid.New().String()
	provider.CreatedAt = time.Now()
	provider.UpdatedAt = time.Now()
	provider.CreatedBy = createdByUserID

	// Default values
	if provider.ButtonText == "" {
		provider.ButtonText = fmt.Sprintf("Sign in with %s", provider.Name)
	}
	if provider.ButtonColor == "" {
		provider.ButtonColor = "#000000"
	}

	// Serialize JSON fields
	scopesJSON, err := json.Marshal(provider.Scopes)
	if err != nil {
		return fmt.Errorf("failed to marshal scopes: %w", err)
	}

	var additionalParamsJSON []byte
	if provider.AdditionalParams != nil {
		additionalParamsJSON, err = json.Marshal(provider.AdditionalParams)
		if err != nil {
			return fmt.Errorf("failed to marshal additional params: %w", err)
		}
	}

	db := s.connectionPool.GetDB()
	query := `
		INSERT INTO oauth_providers (
			id, name, provider_type, client_id, client_secret_encrypted, encryption_key_id,
			auth_url, token_url, user_info_url, scopes, additional_params,
			button_text, button_color, icon_url, display_order, enabled,
			allow_registration, auto_link_accounts, require_email_verification,
			pkce_enabled, state_verification, created_at, updated_at, created_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24
		)
	`

	_, err = db.Exec(query,
		provider.ID, provider.Name, provider.ProviderType, provider.ClientID,
		encryptedSecret, keyID, provider.AuthURL, provider.TokenURL, provider.UserInfoURL,
		string(scopesJSON), string(additionalParamsJSON),
		provider.ButtonText, provider.ButtonColor, provider.IconURL, provider.DisplayOrder,
		provider.Enabled, provider.AllowRegistration, provider.AutoLinkAccounts,
		provider.RequireEmailVerification, provider.PKCEEnabled, provider.StateVerification,
		provider.CreatedAt, provider.UpdatedAt, provider.CreatedBy,
	)

	if err != nil {
		return fmt.Errorf("failed to create OAuth provider: %w", err)
	}

	log.Printf("Created OAuth provider: %s (%s)", provider.Name, provider.ID)
	return nil
}

// UpdateProvider updates an existing OAuth provider
func (s *OAuthProviderService) UpdateProvider(providerID string, updates *OAuthProvider, updatedByUserID string) error {
	// Get existing provider
	existing, err := s.GetProvider(providerID)
	if err != nil {
		return fmt.Errorf("failed to get existing provider: %w", err)
	}

	// For now, store client secret as plain text (TODO: implement proper encryption)
	var encryptedSecret, keyID string
	if updates.ClientSecret != "" && updates.ClientSecret != existing.ClientSecret {
		encryptedSecret = updates.ClientSecret
		keyID = "default-key"
	}

	// Serialize JSON fields
	scopesJSON, err := json.Marshal(updates.Scopes)
	if err != nil {
		return fmt.Errorf("failed to marshal scopes: %w", err)
	}

	var additionalParamsJSON []byte
	if updates.AdditionalParams != nil {
		additionalParamsJSON, err = json.Marshal(updates.AdditionalParams)
		if err != nil {
			return fmt.Errorf("failed to marshal additional params: %w", err)
		}
	}

	db := s.connectionPool.GetDB()

	var query string
	var args []interface{}

	if encryptedSecret != "" {
		// Update with new client secret
		query = `
			UPDATE oauth_providers SET
				name = $2, provider_type = $3, client_id = $4, client_secret_encrypted = $5,
				encryption_key_id = $6, auth_url = $7, token_url = $8, user_info_url = $9,
				scopes = $10, additional_params = $11, button_text = $12, button_color = $13,
				icon_url = $14, display_order = $15, enabled = $16, allow_registration = $17,
				auto_link_accounts = $18, require_email_verification = $19, pkce_enabled = $20,
				state_verification = $21, updated_at = $22, updated_by = $23
			WHERE id = $1
		`
		args = []interface{}{
			providerID, updates.Name, updates.ProviderType, updates.ClientID,
			encryptedSecret, keyID, updates.AuthURL, updates.TokenURL, updates.UserInfoURL,
			string(scopesJSON), string(additionalParamsJSON), updates.ButtonText, updates.ButtonColor,
			updates.IconURL, updates.DisplayOrder, updates.Enabled, updates.AllowRegistration,
			updates.AutoLinkAccounts, updates.RequireEmailVerification, updates.PKCEEnabled,
			updates.StateVerification, time.Now(), updatedByUserID,
		}
	} else {
		// Update without changing client secret
		query = `
			UPDATE oauth_providers SET
				name = $2, provider_type = $3, client_id = $4, auth_url = $5, token_url = $6,
				user_info_url = $7, scopes = $8, additional_params = $9, button_text = $10,
				button_color = $11, icon_url = $12, display_order = $13, enabled = $14,
				allow_registration = $15, auto_link_accounts = $16, require_email_verification = $17,
				pkce_enabled = $18, state_verification = $19, updated_at = $20, updated_by = $21
			WHERE id = $1
		`
		args = []interface{}{
			providerID, updates.Name, updates.ProviderType, updates.ClientID,
			updates.AuthURL, updates.TokenURL, updates.UserInfoURL,
			string(scopesJSON), string(additionalParamsJSON), updates.ButtonText, updates.ButtonColor,
			updates.IconURL, updates.DisplayOrder, updates.Enabled, updates.AllowRegistration,
			updates.AutoLinkAccounts, updates.RequireEmailVerification, updates.PKCEEnabled,
			updates.StateVerification, time.Now(), updatedByUserID,
		}
	}

	result, err := db.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("failed to update OAuth provider: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("OAuth provider not found")
	}

	log.Printf("Updated OAuth provider: %s (%s)", updates.Name, providerID)
	return nil
}

// DeleteProvider deletes an OAuth provider
func (s *OAuthProviderService) DeleteProvider(providerID string) error {
	db := s.connectionPool.GetDB()

	// Check if provider is in use
	var accountCount int
	err := db.QueryRow("SELECT COUNT(*) FROM user_oauth_accounts WHERE provider_id = $1", providerID).Scan(&accountCount)
	if err != nil {
		return fmt.Errorf("failed to check provider usage: %w", err)
	}

	if accountCount > 0 {
		return fmt.Errorf("cannot delete provider: %d user accounts are linked to this provider", accountCount)
	}

	// Delete provider
	result, err := db.Exec("DELETE FROM oauth_providers WHERE id = $1", providerID)
	if err != nil {
		return fmt.Errorf("failed to delete OAuth provider: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("OAuth provider not found")
	}

	log.Printf("Deleted OAuth provider: %s", providerID)
	return nil
}

// CreateOAuthState creates a new OAuth state for CSRF protection
func (s *OAuthProviderService) CreateOAuthState(providerID, originalURL, userAgent, ipAddress string) (*OAuthState, error) {
	// Generate secure random state token
	stateBytes := make([]byte, 32)
	if _, err := rand.Read(stateBytes); err != nil {
		return nil, fmt.Errorf("failed to generate state token: %w", err)
	}

	state := &OAuthState{
		ID:          uuid.New().String(),
		StateToken:  base64.URLEncoding.EncodeToString(stateBytes),
		ProviderID:  providerID,
		OriginalURL: originalURL,
		UserAgent:   userAgent,
		IPAddress:   ipAddress,
		CreatedAt:   time.Now(),
		ExpiresAt:   time.Now().Add(s.config.StateExpiry),
	}

	// Generate PKCE parameters if provider supports it
	provider, err := s.GetProvider(providerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get provider: %w", err)
	}

	if provider.PKCEEnabled {
		// Generate code verifier (43-128 characters)
		verifierBytes := make([]byte, 32)
		if _, err := rand.Read(verifierBytes); err != nil {
			return nil, fmt.Errorf("failed to generate code verifier: %w", err)
		}
		state.CodeVerifier = base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(verifierBytes)

		// Generate code challenge (SHA256 of verifier)
		hash := sha256.Sum256([]byte(state.CodeVerifier))
		state.CodeChallenge = base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(hash[:])
		state.CodeChallengeMethod = "S256"
	}

	// Store state in database
	db := s.connectionPool.GetDB()
	query := `
		INSERT INTO oauth_states (
			id, state_token, provider_id, code_verifier, code_challenge,
			code_challenge_method, original_url, user_agent, ip_address,
			created_at, expires_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	_, err = db.Exec(query,
		state.ID, state.StateToken, state.ProviderID, state.CodeVerifier,
		state.CodeChallenge, state.CodeChallengeMethod, state.OriginalURL,
		state.UserAgent, state.IPAddress, state.CreatedAt, state.ExpiresAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to store OAuth state: %w", err)
	}

	return state, nil
}

// ValidateAndConsumeOAuthState validates and consumes an OAuth state
func (s *OAuthProviderService) ValidateAndConsumeOAuthState(stateToken, userAgent, ipAddress string) (*OAuthState, error) {
	db := s.connectionPool.GetDB()

	// Get and validate state
	query := `
		SELECT id, state_token, provider_id, code_verifier, code_challenge,
		       code_challenge_method, original_url, user_agent, ip_address,
		       created_at, expires_at, used_at
		FROM oauth_states
		WHERE state_token = $1
	`

	var state OAuthState
	var usedAt sql.NullTime

	err := db.QueryRow(query, stateToken).Scan(
		&state.ID, &state.StateToken, &state.ProviderID, &state.CodeVerifier,
		&state.CodeChallenge, &state.CodeChallengeMethod, &state.OriginalURL,
		&state.UserAgent, &state.IPAddress, &state.CreatedAt, &state.ExpiresAt, &usedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("invalid OAuth state token")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to validate OAuth state: %w", err)
	}

	// Check if already used
	if usedAt.Valid {
		return nil, fmt.Errorf("OAuth state token already used")
	}

	// Check expiration
	if time.Now().After(state.ExpiresAt) {
		return nil, fmt.Errorf("OAuth state token expired")
	}

	// Security checks (optional, can be made configurable)
	if state.UserAgent != userAgent {
		log.Printf("Warning: OAuth state user agent mismatch for state %s", state.ID)
	}
	if state.IPAddress != ipAddress {
		log.Printf("Warning: OAuth state IP address mismatch for state %s", state.ID)
	}

	// Mark state as used
	_, err = db.Exec("UPDATE oauth_states SET used_at = $1 WHERE id = $2", time.Now(), state.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to mark OAuth state as used: %w", err)
	}

	return &state, nil
}

// CleanupExpiredStates removes expired OAuth states
func (s *OAuthProviderService) CleanupExpiredStates() (int, error) {
	db := s.connectionPool.GetDB()

	result, err := db.Exec("DELETE FROM oauth_states WHERE expires_at < NOW() AND used_at IS NULL")
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup expired OAuth states: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected > 0 {
		log.Printf("Cleaned up %d expired OAuth states", rowsAffected)
	}

	return int(rowsAffected), nil
}

// BuildAuthURL builds the OAuth authorization URL
func (s *OAuthProviderService) BuildAuthURL(provider *OAuthProvider, state *OAuthState) string {
	params := url.Values{}
	params.Set("response_type", "code")
	params.Set("client_id", provider.ClientID)
	params.Set("redirect_uri", fmt.Sprintf("%s/api/v1/oauth/callback/%s", s.config.BaseURL, provider.ID))
	params.Set("scope", strings.Join(provider.Scopes, " "))
	params.Set("state", state.StateToken)

	// Add PKCE parameters
	if state.CodeChallenge != "" {
		params.Set("code_challenge", state.CodeChallenge)
		params.Set("code_challenge_method", state.CodeChallengeMethod)
	}

	// Add additional provider-specific parameters
	if provider.AdditionalParams != nil {
		for key, value := range provider.AdditionalParams {
			if strValue, ok := value.(string); ok {
				params.Set(key, strValue)
			}
		}
	}

	return provider.AuthURL + "?" + params.Encode()
}

// ExchangeCodeForToken exchanges authorization code for access token
func (s *OAuthProviderService) ExchangeCodeForToken(provider *OAuthProvider, code string, state *OAuthState) (map[string]interface{}, error) {
	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("client_id", provider.ClientID)
	data.Set("client_secret", provider.ClientSecret)
	data.Set("code", code)
	data.Set("redirect_uri", fmt.Sprintf("%s/api/v1/oauth/callback/%s", s.config.BaseURL, provider.ID))

	// Add PKCE verifier
	if state.CodeVerifier != "" {
		data.Set("code_verifier", state.CodeVerifier)
	}

	req, err := http.NewRequest("POST", provider.TokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create token request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Privycs-OAuth-Client/1.0")

	client := &http.Client{Timeout: s.config.CallbackTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code for token: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read token response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token exchange failed with status %d: %s", resp.StatusCode, string(body))
	}

	var tokenResponse map[string]interface{}
	if err := json.Unmarshal(body, &tokenResponse); err != nil {
		return nil, fmt.Errorf("failed to parse token response: %w", err)
	}

	return tokenResponse, nil
}

// GetUserInfo retrieves user information from OAuth provider
func (s *OAuthProviderService) GetUserInfo(provider *OAuthProvider, accessToken string) (*OAuthUserInfo, error) {
	req, err := http.NewRequest("GET", provider.UserInfoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create user info request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Privycs-OAuth-Client/1.0")

	client := &http.Client{Timeout: s.config.CallbackTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read user info response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("user info request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var rawUserInfo map[string]interface{}
	if err := json.Unmarshal(body, &rawUserInfo); err != nil {
		return nil, fmt.Errorf("failed to parse user info response: %w", err)
	}

	// For GitHub, also fetch email addresses if not present
	if provider.ProviderType == "github" {
		if email, ok := rawUserInfo["email"]; !ok || email == nil || email.(string) == "" {
			emails, err := s.getGitHubUserEmails(accessToken)
			if err == nil && len(emails) > 0 {
				// Use primary email or first verified email
				for _, emailInfo := range emails {
					if primary, ok := emailInfo["primary"].(bool); ok && primary {
						if email, ok := emailInfo["email"].(string); ok {
							rawUserInfo["email"] = email
							break
						}
					}
				}
				// Fallback to first verified email if no primary found
				if rawUserInfo["email"] == nil || rawUserInfo["email"].(string) == "" {
					for _, emailInfo := range emails {
						if verified, ok := emailInfo["verified"].(bool); ok && verified {
							if email, ok := emailInfo["email"].(string); ok {
								rawUserInfo["email"] = email
								break
							}
						}
					}
				}
			}
		}
	}

	// Normalize user info based on provider type
	userInfo := s.normalizeUserInfo(provider, rawUserInfo)
	userInfo.RawData = rawUserInfo

	return userInfo, nil
}

// getGitHubUserEmails fetches user email addresses from GitHub API
func (s *OAuthProviderService) getGitHubUserEmails(accessToken string) ([]map[string]interface{}, error) {
	req, err := http.NewRequest("GET", "https://api.github.com/user/emails", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create GitHub emails request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("User-Agent", "Privycs-OAuth-Client/1.0")

	client := &http.Client{Timeout: s.config.CallbackTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get GitHub emails: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read GitHub emails response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub emails request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var emails []map[string]interface{}
	if err := json.Unmarshal(body, &emails); err != nil {
		return nil, fmt.Errorf("failed to parse GitHub emails response: %w", err)
	}

	return emails, nil
}

// normalizeUserInfo normalizes user info from different providers
func (s *OAuthProviderService) normalizeUserInfo(provider *OAuthProvider, data map[string]interface{}) *OAuthUserInfo {
	userInfo := &OAuthUserInfo{}

	switch provider.ProviderType {
	case "google":
		if id, ok := data["sub"].(string); ok {
			userInfo.ID = id
		}
		if email, ok := data["email"].(string); ok {
			userInfo.Email = email
		}
		if name, ok := data["name"].(string); ok {
			userInfo.Name = name
		}
		if firstName, ok := data["given_name"].(string); ok {
			userInfo.FirstName = firstName
		}
		if lastName, ok := data["family_name"].(string); ok {
			userInfo.LastName = lastName
		}
		if picture, ok := data["picture"].(string); ok {
			userInfo.AvatarURL = picture
		}
		if verified, ok := data["email_verified"].(bool); ok {
			userInfo.Verified = verified
		}

	case "microsoft":
		if id, ok := data["id"].(string); ok {
			userInfo.ID = id
		}
		if email, ok := data["mail"].(string); ok {
			userInfo.Email = email
		} else if email, ok := data["userPrincipalName"].(string); ok {
			userInfo.Email = email
		}
		if name, ok := data["displayName"].(string); ok {
			userInfo.Name = name
		}
		if firstName, ok := data["givenName"].(string); ok {
			userInfo.FirstName = firstName
		}
		if lastName, ok := data["surname"].(string); ok {
			userInfo.LastName = lastName
		}
		userInfo.Verified = true // Microsoft emails are typically verified

	case "github":
		if id, ok := data["id"].(float64); ok {
			userInfo.ID = fmt.Sprintf("%.0f", id)
		}
		if email, ok := data["email"].(string); ok && email != "" {
			userInfo.Email = email
		}
		if login, ok := data["login"].(string); ok {
			userInfo.Username = login
		}
		if name, ok := data["name"].(string); ok {
			userInfo.Name = name
		}
		if avatar, ok := data["avatar_url"].(string); ok {
			userInfo.AvatarURL = avatar
		}
		userInfo.Verified = true // GitHub accounts are verified

	case "gitlab":
		if id, ok := data["id"].(float64); ok {
			userInfo.ID = fmt.Sprintf("%.0f", id)
		}
		if email, ok := data["email"].(string); ok {
			userInfo.Email = email
		}
		if username, ok := data["username"].(string); ok {
			userInfo.Username = username
		}
		if name, ok := data["name"].(string); ok {
			userInfo.Name = name
		}
		if avatar, ok := data["avatar_url"].(string); ok {
			userInfo.AvatarURL = avatar
		}
		userInfo.Verified = true

	case "discord":
		if id, ok := data["id"].(string); ok {
			userInfo.ID = id
		}
		if email, ok := data["email"].(string); ok {
			userInfo.Email = email
		}
		if username, ok := data["username"].(string); ok {
			userInfo.Username = username
		}
		if globalName, ok := data["global_name"].(string); ok {
			userInfo.Name = globalName
		}
		if avatar, ok := data["avatar"].(string); ok && avatar != "" {
			userInfo.AvatarURL = fmt.Sprintf("https://cdn.discordapp.com/avatars/%s/%s.png", userInfo.ID, avatar)
		}
		if verified, ok := data["verified"].(bool); ok {
			userInfo.Verified = verified
		}

	default:
		// Generic normalization for custom providers
		if id, ok := data["id"].(string); ok {
			userInfo.ID = id
		} else if id, ok := data["sub"].(string); ok {
			userInfo.ID = id
		}
		if email, ok := data["email"].(string); ok {
			userInfo.Email = email
		}
		if name, ok := data["name"].(string); ok {
			userInfo.Name = name
		}
		if username, ok := data["username"].(string); ok {
			userInfo.Username = username
		}
		if avatar, ok := data["avatar_url"].(string); ok {
			userInfo.AvatarURL = avatar
		} else if avatar, ok := data["picture"].(string); ok {
			userInfo.AvatarURL = avatar
		}
		userInfo.Verified = true // Assume verified for custom providers
	}

	return userInfo
}

// TestProvider tests OAuth provider configuration
func (s *OAuthProviderService) TestProvider(providerID string) error {
	provider, err := s.GetProvider(providerID)
	if err != nil {
		return fmt.Errorf("failed to get provider: %w", err)
	}

	if provider.ClientID == "" || provider.ClientSecret == "" {
		return fmt.Errorf("client credentials not configured")
	}

	// Test endpoints accessibility
	endpoints := []string{provider.AuthURL, provider.TokenURL, provider.UserInfoURL}
	client := &http.Client{Timeout: 10 * time.Second}

	for _, endpoint := range endpoints {
		if endpoint == "" {
			continue
		}

		req, err := http.NewRequest("GET", endpoint, nil)
		if err != nil {
			return fmt.Errorf("invalid endpoint URL %s: %w", endpoint, err)
		}

		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("endpoint %s is not accessible: %w", endpoint, err)
		}
		resp.Body.Close()
	}

	return nil
}

// MigrateBrandCompliantProviders updates existing providers with brand-compliant icons and colors
func (s *OAuthProviderService) MigrateBrandCompliantProviders() error {
	// Brand-compliant provider data
	brandProviders := map[string]map[string]string{
		"google": {
			"icon_url":     "data:image/svg+xml;base64,PHN2ZyB3aWR0aD0iMTgiIGhlaWdodD0iMTgiIHZpZXdCb3g9IjAgMCAxOCAxOCIgeG1sbnM9Imh0dHA6Ly93d3cudzMub3JnLzIwMDAvc3ZnIj48ZyBmaWxsPSJub25lIiBmaWxsLXJ1bGU9ImV2ZW5vZGQiPjxwYXRoIGQ9Ik0xNy42NCA5LjIwNWMwLS42MzktLjA1Ny0xLjI1Mi0uMTY0LTEuODQxSDl2My40ODFoNC44NDRjLS4yMDkgMS4xMjUtLjg0MyAyLjA3OC0xLjc5NiAyLjcxN3YyLjI1OWgzLjkzMmMxLjcwNC0xLjU2OCAyLjY4NC00LjA4MSAyLjY4NC02LjY5NnoiIGZpbGw9IiM0Mjg1RjQiLz48cGF0aCBkPSJNOSAxOGMzLjI0IDAgNS45NTUtMS4wNzUgNy45NC0yLjkwNWwtMy45MzItMi4yNTljLTEuMDkzLjczMy0yLjQ4OCAxLjE2Ni00LjAwOCAxLjE2Ni0zLjA3OCAwLTUuNjgtMi4wNzgtNi42MDgtNS4xMjdIMy44NzN2Mi4zMzJDNS44NTQgMTYuMTQzIDcuMjc5IDE4IDkgMTh6IiBmaWxsPSIjMzRBODUzIi8+PHBhdGggZD0iTTIuMzkyIDEwLjQ3NEEzNi40MzYgMTAuNTgzIDEwLjczOCAzLjY1MyAxMC4zODIgMTAuNDc0SDMuODczdjIuMzMyQzMuODczIDEyLjc5IDMuODczIDEyLjc5MSAzLjg3NCAxMi43MTNMMTI5MjAgMTAuNDc0eiIgZmlsbD0iI0ZCQkMwNSIvPjxwYXRoIGQ9Ik05IDcuMjVjLjM3IDAgLjcxNS4xMjYgMS4wODguMzc1bC0uMDEzLjAxM0M5Ljk3NSA3LjU3NSAxMCA3Ljc1IDEwIDhsMS40NDQtMS40NDRDMTAuNjQyIDUuNzU2IDkuODY1IDUuMjUgOSA1LjI1Yy0xLjQzNSAwLTIuNzE2LjczMi0zLjQ1OCAyLjAzNGwzLjA1OCAwYzEuMDkzLS40MzQgMi4zMDktLjMzNCAzLjQzNCAyLjAzNHoiIGZpbGw9IiNFQTQzMzUiLz48L2c+PC9zdmc+",
			"button_color": "#FFFFFF",
		},
		"github": {
			"icon_url":     "data:image/svg+xml;base64,PHN2ZyB3aWR0aD0iMjQiIGhlaWdodD0iMjQiIHZpZXdCb3g9IjAgMCAyNCAyNCIgZmlsbD0ibm9uZSIgeG1sbnM9Imh0dHA6Ly93d3cudzMub3JnLzIwMDAvc3ZnIj48cGF0aCBkPSJNMTIgMEMxOC43NTUgMCAyNCA1LjM3NSAyNCAxMmMwIDUuMzAzLTMuNDQxIDkuODI0LTguMjA3IDExLjM4NS0uNi0uMTEtLjgyMy0uMjYxLS44MjMtLjU3NyAwLS4zOTYuMDE0LTEuNDQzLjAxNC0yLjgyNCAwLTEuNTE5LS41MjItMi41LS45ODYtMyAzLjQxMy0uMzc4IDcuMDA2LTEuNjc0IDcuMDA2LTcuNTY3IDAtMS42NzQtLjU5NS0zLjA0Mi0xLjU3NC00LjEwOC4xNTgtLjM4NC43MDEtMS45NDUtLjE1LTQuMDUzIDAtLjAxNy0xLjI4NS0uNDE3LTQuMjEgMS41Ny0xLjIyMy0uMzQxLTIuNTM2LS41MTItMy44MzgtLjUxOEMxNi43OCA3LjI3IDE2LjA3IDcuNzk2IDE0LjkyIDguMThDMTEuNjk0IDYuMTk2IDEwLjQxIDguMiAxMS4yNyA5LjE0OSAxNi4yNyA5LjY3OSAxNS44NCA5Ljk1OCAxNC42NyAxMS4wMTFjMCA0Ljg2NSAzLjU5MiA2LjAwNyA3LjAwNiA2LjM4NS0uNDQzLjM4NC0uODQzIDEuMDU3LS45ODYgMi4wNDctLjg4NC0uNCAxLjkyLS4xNyAyLjE5Ny0zLjU0IDAtLjEwNy0xLjQzMy0yLjI4LTMuMzQyLTIuMjYtLjQyNS0uMDE1LTEuNzIuMTgyLTEuODYgMS4yMjMtLjEyOS45NjctLjE4NSAzLjYwNC0uMTg1IDQuOTQgMCAuMjk4LS4yMjIuNDI5LS44MjMuNTc3QzMuNDQgMjEuODI0IDAgMTcuMzA0IDAgMTJDMCA1LjM3NSA1LjM3MyAwIDEyIDB6IiBmaWxsPSIjMjQyOTJlIi8+PC9zdmc+",
			"button_color": "#24292e",
		},
		"microsoft": {
			"icon_url":     "data:image/svg+xml;base64,PHN2ZyB3aWR0aD0iMjEiIGhlaWdodD0iMjEiIHZpZXdCb3g9IjAgMCAyMSAyMSIgeG1sbnM9Imh0dHA6Ly93d3cudzMub3JnLzIwMDAvc3ZnIj48ZyBmaWxsPSJub25lIiBmaWxsLXJ1bGU9ImV2ZW5vZGQiPjxwYXRoIGZpbGw9IiNGMjUwMjIiIGQ9Ik0xIDFoOXY5SDF6Ii8+PHBhdGggZmlsbD0iIzdGQkEwMCIgZD0iTTExIDFoOXY5aC05eiIvPjxwYXRoIGZpbGw9IiMwMEE0RUYiIGQ9Ik0xIDExaDl2OWgtOXoiLz48cGF0aCBmaWxsPSIjRkZCOTAwIiBkPSJNMTEgMTFoOXY5aC05eiIvPjwvZz48L3N2Zz4=",
			"button_color": "#FFFFFF",
		},
	}

	// Get all providers
	db := s.connectionPool.GetDB()
	query := `SELECT id, provider_type, icon_url, button_color FROM oauth_providers WHERE provider_type IN ('google', 'github', 'microsoft')`
	rows, err := db.Query(query)
	if err != nil {
		return fmt.Errorf("failed to query providers: %w", err)
	}
	defer rows.Close()

	var updates []struct {
		id           string
		providerType string
		currentIcon  string
		currentColor string
	}

	for rows.Next() {
		var id, providerType, iconURL, buttonColor string
		if err := rows.Scan(&id, &providerType, &iconURL, &buttonColor); err != nil {
			log.Printf("Failed to scan provider row: %v", err)
			continue
		}
		updates = append(updates, struct {
			id           string
			providerType string
			currentIcon  string
			currentColor string
		}{id, providerType, iconURL, buttonColor})
	}

	// Update providers with brand-compliant data
	updateCount := 0
	for _, provider := range updates {
		brandData, exists := brandProviders[provider.providerType]
		if !exists {
			continue
		}

		// Only update if current data doesn't match brand-compliant data
		needsUpdate := false
		if provider.currentIcon != brandData["icon_url"] || provider.currentColor != brandData["button_color"] {
			needsUpdate = true
		}

		if needsUpdate {
			updateQuery := `UPDATE oauth_providers SET icon_url = $1, button_color = $2 WHERE id = $3`
			_, err := db.Exec(updateQuery, brandData["icon_url"], brandData["button_color"], provider.id)
			if err != nil {
				log.Printf("Failed to update provider %s (%s): %v", provider.id, provider.providerType, err)
				continue
			}
			updateCount++
			log.Printf("Updated %s provider %s with brand-compliant icons and colors", provider.providerType, provider.id)
		}
	}

	if updateCount > 0 {
		log.Printf("Successfully migrated %d OAuth providers to brand-compliant styling", updateCount)
	} else {
		log.Printf("No OAuth providers needed brand-compliance migration")
	}

	return nil
}
