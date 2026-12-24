package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/google/uuid"
)

// parseProviderRow parses a single provider row from database
func parseProviderRow(rows *sql.Rows) (*OAuthProvider, error) {
	var provider OAuthProvider
	var scopesJSON string
	var additionalParamsJSON, iconURL, iconDarkURL, createdBy sql.NullString
	var buttonTextColor, buttonTextColorDark sql.NullString

	err := rows.Scan(
		&provider.ID, &provider.Name, &provider.ProviderType, &provider.ClientID,
		&provider.AuthURL, &provider.TokenURL, &provider.UserInfoURL,
		&scopesJSON, &additionalParamsJSON, &provider.ButtonText, &provider.ButtonColor,
		&provider.ButtonOpacity, &buttonTextColor, &buttonTextColorDark,
		&iconURL, &iconDarkURL, &provider.DisplayOrder, &provider.Enabled,
		&provider.AllowRegistration, &provider.AutoLinkAccounts,
		&provider.RequireEmailVerification, &provider.PKCEEnabled, &provider.StateVerification,
		&provider.CreatedAt, &provider.UpdatedAt, &createdBy,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to scan OAuth provider: %w", err)
	}

	// Handle NULL text colors with defaults
	if buttonTextColor.Valid {
		provider.ButtonTextColor = buttonTextColor.String
	} else {
		provider.ButtonTextColor = "#000000"
	}

	if buttonTextColorDark.Valid {
		provider.ButtonTextColorDark = buttonTextColorDark.String
	} else {
		provider.ButtonTextColorDark = "#FFFFFF"
	}

	if err := json.Unmarshal([]byte(scopesJSON), &provider.Scopes); err != nil {
		logger.Warning("failed to parse scopes for provider %s: %v", provider.ID, err)
		provider.Scopes = []string{}
	}

	if additionalParamsJSON.Valid && additionalParamsJSON.String != "" {
		if err := json.Unmarshal([]byte(additionalParamsJSON.String), &provider.AdditionalParams); err != nil {
			logger.Warning("failed to parse additional params for provider %s: %v", provider.ID, err)
		}
	}

	if iconURL.Valid {
		provider.IconURL = iconURL.String
	}

	if iconDarkURL.Valid {
		provider.IconDarkURL = iconDarkURL.String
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
		       scopes, additional_params, button_text, button_color, button_opacity,
		       button_text_color, button_text_color_dark,
		       icon_url, icon_dark_url, display_order, enabled, allow_registration,
		       auto_link_accounts, require_email_verification, pkce_enabled,
		       state_verification, created_at, updated_at, created_by
		FROM oauth_providers
	`

	args := []interface{}{}
	if enabledOnly {
		query += " WHERE enabled = true"
	}
	query += " ORDER BY display_order, name"

	rows, err := db.QueryContext(context.Background(), query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query OAuth providers: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	var providers []*OAuthProvider
	for rows.Next() {
		provider, err := parseProviderRow(rows)
		if err != nil {
			return nil, err
		}
		providers = append(providers, provider)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to query OAuth providers: %w", err)
	}

	return providers, nil
}

// GetProvider retrieves a specific OAuth provider by ID
func (s *OAuthProviderService) GetProvider(providerID string) (*OAuthProvider, error) {
	db := s.connectionPool.GetDB()

	query := `
		SELECT id, name, provider_type, client_id, client_secret_encrypted, encryption_key_id,
		       auth_url, token_url, user_info_url, scopes, additional_params,
		       button_text, button_color, button_opacity, button_text_color, button_text_color_dark,
		       icon_url, icon_dark_url, display_order, enabled, allow_registration, auto_link_accounts,
		       require_email_verification, pkce_enabled, state_verification,
		       created_at, updated_at, created_by
		FROM oauth_providers
		WHERE id = $1
	`

	var provider OAuthProvider
	var clientSecretEncrypted EncryptedString
	var encryptionKeyID, scopesJSON, additionalParamsJSON string
	var iconURL, iconDarkURL, createdBy sql.NullString
	var buttonTextColor, buttonTextColorDark sql.NullString

	err := db.QueryRowContext(context.Background(), query, providerID).Scan(
		&provider.ID, &provider.Name, &provider.ProviderType, &provider.ClientID,
		&clientSecretEncrypted, &encryptionKeyID, &provider.AuthURL, &provider.TokenURL,
		&provider.UserInfoURL, &scopesJSON, &additionalParamsJSON,
		&provider.ButtonText, &provider.ButtonColor, &provider.ButtonOpacity,
		&buttonTextColor, &buttonTextColorDark,
		&iconURL, &iconDarkURL, &provider.DisplayOrder, &provider.Enabled,
		&provider.AllowRegistration, &provider.AutoLinkAccounts,
		&provider.RequireEmailVerification, &provider.PKCEEnabled, &provider.StateVerification,
		&provider.CreatedAt, &provider.UpdatedAt, &createdBy,
	)

	// Handle NULL text colors with defaults
	if buttonTextColor.Valid {
		provider.ButtonTextColor = buttonTextColor.String
	} else {
		provider.ButtonTextColor = "#000000"
	}

	if buttonTextColorDark.Valid {
		provider.ButtonTextColorDark = buttonTextColorDark.String
	} else {
		provider.ButtonTextColorDark = "#FFFFFF"
	}

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("OAuth provider not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get OAuth provider: %w", err)
	}

	// client_secret_encrypted decrypted transparently (tolerant of legacy plaintext)
	if cs := clientSecretEncrypted.String(); cs != "ENCRYPTED_PLACEHOLDER" && cs != "" {
		provider.ClientSecret = cs
	}

	// Parse JSON fields
	if err := json.Unmarshal([]byte(scopesJSON), &provider.Scopes); err != nil {
		logger.Warning("failed to parse scopes for provider %s: %v", provider.ID, err)
		provider.Scopes = []string{}
	}

	if additionalParamsJSON != "" {
		if err := json.Unmarshal([]byte(additionalParamsJSON), &provider.AdditionalParams); err != nil {
			logger.Warning("failed to parse additional params for provider %s: %v", provider.ID, err)
		}
	}

	if iconURL.Valid {
		provider.IconURL = iconURL.String
	}

	if iconDarkURL.Valid {
		provider.IconDarkURL = iconDarkURL.String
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
			logger.Warning("Invalid UUID provided by frontend (%s), generating new one", provider.ID)
			provider.ID = uuid.New().String()
		} else {
			logger.Info("Using frontend-provided UUID for OAuth provider: %s", provider.ID)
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
	if provider.ButtonOpacity == 0 {
		provider.ButtonOpacity = 100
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
			button_text, button_color, button_opacity, button_text_color, button_text_color_dark,
			icon_url, icon_dark_url, display_order, enabled, allow_registration, auto_link_accounts,
			require_email_verification, pkce_enabled, state_verification,
			created_at, updated_at, created_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25, $26, $27, $28
		)
	`

	_, err = db.ExecContext(context.Background(), query,
		provider.ID, provider.Name, provider.ProviderType, provider.ClientID,
		EncryptedString(encryptedSecret), keyID, provider.AuthURL, provider.TokenURL, provider.UserInfoURL,
		string(scopesJSON), string(additionalParamsJSON),
		provider.ButtonText, provider.ButtonColor, provider.ButtonOpacity,
		provider.ButtonTextColor, provider.ButtonTextColorDark,
		provider.IconURL, provider.IconDarkURL, provider.DisplayOrder,
		provider.Enabled, provider.AllowRegistration, provider.AutoLinkAccounts,
		provider.RequireEmailVerification, provider.PKCEEnabled, provider.StateVerification,
		provider.CreatedAt, provider.UpdatedAt, provider.CreatedBy,
	)

	if err != nil {
		return fmt.Errorf("failed to create OAuth provider: %w", err)
	}

	logger.Info("Created OAuth provider: %s (%s)", provider.Name, provider.ID)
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
				button_opacity = $14, button_text_color = $15, button_text_color_dark = $16,
				icon_url = $17, icon_dark_url = $18, display_order = $19,
				enabled = $20, allow_registration = $21, auto_link_accounts = $22,
				require_email_verification = $23, pkce_enabled = $24, state_verification = $25,
				updated_at = $26, updated_by = $27
			WHERE id = $1
		`
		args := []interface{}{
			providerID, updates.Name, updates.ProviderType, updates.ClientID,
			EncryptedString(encryptedSecret), keyID, updates.AuthURL, updates.TokenURL, updates.UserInfoURL,
			string(scopesJSON), string(additionalParamsJSON), updates.ButtonText, updates.ButtonColor,
			updates.ButtonOpacity, updates.ButtonTextColor, updates.ButtonTextColorDark,
			updates.IconURL, updates.IconDarkURL, updates.DisplayOrder,
			updates.Enabled, updates.AllowRegistration, updates.AutoLinkAccounts,
			updates.RequireEmailVerification, updates.PKCEEnabled, updates.StateVerification,
			time.Now(), updatedByUserID,
		}
		return query, args
	}

	query := `
		UPDATE oauth_providers SET
			name = $2, provider_type = $3, client_id = $4, auth_url = $5, token_url = $6,
			user_info_url = $7, scopes = $8, additional_params = $9, button_text = $10,
			button_color = $11, button_opacity = $12, button_text_color = $13, button_text_color_dark = $14,
			icon_url = $15, icon_dark_url = $16, display_order = $17, enabled = $18,
			allow_registration = $19, auto_link_accounts = $20,
			require_email_verification = $21, pkce_enabled = $22, state_verification = $23,
			updated_at = $24, updated_by = $25
		WHERE id = $1
	`
	args := []interface{}{
		providerID, updates.Name, updates.ProviderType, updates.ClientID,
		updates.AuthURL, updates.TokenURL, updates.UserInfoURL,
		string(scopesJSON), string(additionalParamsJSON), updates.ButtonText, updates.ButtonColor,
		updates.ButtonOpacity, updates.ButtonTextColor, updates.ButtonTextColorDark,
		updates.IconURL, updates.IconDarkURL, updates.DisplayOrder,
		updates.Enabled, updates.AllowRegistration, updates.AutoLinkAccounts,
		updates.RequireEmailVerification, updates.PKCEEnabled, updates.StateVerification,
		time.Now(), updatedByUserID,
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

	result, err := db.ExecContext(context.Background(), query, args...)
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

	logger.Info("Updated OAuth provider: %s (%s)", updates.Name, providerID)
	return nil
}

// DeleteProvider deletes an OAuth provider
func (s *OAuthProviderService) DeleteProvider(providerID string) error {
	db := s.connectionPool.GetDB()

	// Check if provider is in use
	var accountCount int
	err := db.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM user_oauth_accounts WHERE provider_id = $1", providerID).Scan(&accountCount)
	if err != nil {
		return fmt.Errorf("failed to check provider usage: %w", err)
	}

	if accountCount > 0 {
		return errOAuthProviderInUse{linked: accountCount}
	}

	// Delete provider
	result, err := db.ExecContext(context.Background(), "DELETE FROM oauth_providers WHERE id = $1", providerID)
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

	logger.Info("Deleted OAuth provider: %s", providerID)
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
		_ = resp.Body.Close()
	}

	return nil
}

// errOAuthProviderInUse refuses deleting a provider that user accounts are
// still linked to; the handler answers 409 with the number.
type errOAuthProviderInUse struct{ linked int }

func (e errOAuthProviderInUse) Error() string {
	return fmt.Sprintf("cannot delete provider: %d user accounts are linked to this provider", e.linked)
}
