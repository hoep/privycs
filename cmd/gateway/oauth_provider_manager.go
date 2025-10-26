package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// parseProviderRow parses a single provider row from database
func parseProviderRow(rows *sql.Rows) (*OAuthProvider, error) {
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

	return &provider, nil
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
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var providers []*OAuthProvider
	for rows.Next() {
		provider, err := parseProviderRow(rows)
		if err != nil {
			return nil, err
		}
		providers = append(providers, provider)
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

// validateAndSetProviderID validates frontend UUID or generates new one
func validateAndSetProviderID(provider *OAuthProvider) {
	if provider.ID != "" {
		if _, err := uuid.Parse(provider.ID); err != nil {
			log.Printf("Warning: Invalid UUID provided by frontend (%s), generating new one", provider.ID)
			provider.ID = uuid.New().String()
		} else {
			log.Printf("Using frontend-provided UUID for OAuth provider: %s", provider.ID)
		}
	} else {
		provider.ID = uuid.New().String()
	}
}

// setProviderDefaults sets default values for optional fields
func setProviderDefaults(provider *OAuthProvider) {
	if provider.ButtonText == "" {
		provider.ButtonText = fmt.Sprintf("Sign in with %s", provider.Name)
	}
	if provider.ButtonColor == "" {
		provider.ButtonColor = "#000000"
	}
}

// marshalProviderJSON marshals provider JSON fields
func marshalProviderJSON(provider *OAuthProvider) (scopesJSON, additionalParamsJSON []byte, err error) {
	scopesJSON, err = json.Marshal(provider.Scopes)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to marshal scopes: %w", err)
	}

	if provider.AdditionalParams != nil {
		additionalParamsJSON, err = json.Marshal(provider.AdditionalParams)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to marshal additional params: %w", err)
		}
	}

	return scopesJSON, additionalParamsJSON, nil
}

// CreateProvider creates a new OAuth provider
func (s *OAuthProviderService) CreateProvider(provider *OAuthProvider, createdByUserID string) error {
	if provider.Name == "" || provider.ProviderType == "" || provider.ClientID == "" {
		return fmt.Errorf("name, provider_type, and client_id are required")
	}

	encryptedSecret := provider.ClientSecret
	keyID := "default-key"

	validateAndSetProviderID(provider)
	provider.CreatedAt = time.Now()
	provider.UpdatedAt = time.Now()
	provider.CreatedBy = createdByUserID

	setProviderDefaults(provider)

	scopesJSON, additionalParamsJSON, err := marshalProviderJSON(provider)
	if err != nil {
		return err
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

// buildUpdateQuery builds SQL query and args for provider update
func buildUpdateQuery(providerID string, updates *OAuthProvider, encryptedSecret, keyID string,
	scopesJSON, additionalParamsJSON []byte, updatedByUserID string) (string, []interface{}) {

	if encryptedSecret != "" {
		query := `
			UPDATE oauth_providers SET
				name = $2, provider_type = $3, client_id = $4, client_secret_encrypted = $5,
				encryption_key_id = $6, auth_url = $7, token_url = $8, user_info_url = $9,
				scopes = $10, additional_params = $11, button_text = $12, button_color = $13,
				icon_url = $14, display_order = $15, enabled = $16, allow_registration = $17,
				auto_link_accounts = $18, require_email_verification = $19, pkce_enabled = $20,
				state_verification = $21, updated_at = $22, updated_by = $23
			WHERE id = $1
		`
		args := []interface{}{
			providerID, updates.Name, updates.ProviderType, updates.ClientID,
			encryptedSecret, keyID, updates.AuthURL, updates.TokenURL, updates.UserInfoURL,
			string(scopesJSON), string(additionalParamsJSON), updates.ButtonText, updates.ButtonColor,
			updates.IconURL, updates.DisplayOrder, updates.Enabled, updates.AllowRegistration,
			updates.AutoLinkAccounts, updates.RequireEmailVerification, updates.PKCEEnabled,
			updates.StateVerification, time.Now(), updatedByUserID,
		}
		return query, args
	}

	query := `
		UPDATE oauth_providers SET
			name = $2, provider_type = $3, client_id = $4, auth_url = $5, token_url = $6,
			user_info_url = $7, scopes = $8, additional_params = $9, button_text = $10,
			button_color = $11, icon_url = $12, display_order = $13, enabled = $14,
			allow_registration = $15, auto_link_accounts = $16, require_email_verification = $17,
			pkce_enabled = $18, state_verification = $19, updated_at = $20, updated_by = $21
		WHERE id = $1
	`
	args := []interface{}{
		providerID, updates.Name, updates.ProviderType, updates.ClientID,
		updates.AuthURL, updates.TokenURL, updates.UserInfoURL,
		string(scopesJSON), string(additionalParamsJSON), updates.ButtonText, updates.ButtonColor,
		updates.IconURL, updates.DisplayOrder, updates.Enabled, updates.AllowRegistration,
		updates.AutoLinkAccounts, updates.RequireEmailVerification, updates.PKCEEnabled,
		updates.StateVerification, time.Now(), updatedByUserID,
	}
	return query, args
}

// UpdateProvider updates an existing OAuth provider
func (s *OAuthProviderService) UpdateProvider(providerID string, updates *OAuthProvider, updatedByUserID string) error {
	existing, err := s.GetProvider(providerID)
	if err != nil {
		return fmt.Errorf("failed to get existing provider: %w", err)
	}

	var encryptedSecret, keyID string
	if updates.ClientSecret != "" && updates.ClientSecret != existing.ClientSecret {
		encryptedSecret = updates.ClientSecret
		keyID = "default-key"
	}

	scopesJSON, additionalParamsJSON, err := marshalProviderJSON(updates)
	if err != nil {
		return err
	}

	db := s.connectionPool.GetDB()
	query, args := buildUpdateQuery(providerID, updates, encryptedSecret, keyID,
		scopesJSON, additionalParamsJSON, updatedByUserID)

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
