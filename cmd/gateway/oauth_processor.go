package main

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"net/http"
	"strings"
	"time"
)

// processOAuthAuthentication handles OAuth authentication flow and user creation/login
func (g *Gateway) processOAuthAuthentication(provider *OAuthProvider, userInfo *OAuthUserInfo, tokenResponse map[string]interface{}, ipAddress, userAgent string) (string, *User, error) {
	db := g.connectionPool.GetDB()

	// Check if user exists by email
	var user User
	var userExists bool
	err := db.QueryRowContext(context.Background(), `
		SELECT id, email, first_name, last_name, role, is_active, created_at, last_login_at
		FROM users WHERE email = $1
	`, userInfo.Email).Scan(
		&user.ID, &user.Email, &user.FirstName, &user.LastName, &user.Role, &user.IsActive,
		&user.CreatedAt, &user.LastLoginAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			userExists = false
		} else {
			return "", nil, fmt.Errorf("failed to check existing user: %w", err)
		}
	} else {
		userExists = true
	}

	// Handle user registration or login
	var userID string
	if !userExists {
		// Create new user from OAuth (self-registration)
		userID = generateID()

		// Use proper name parsing: FirstName and LastName if available, otherwise split Name
		var firstName, lastName string
		if userInfo.FirstName != "" {
			firstName = userInfo.FirstName
			lastName = userInfo.LastName // may be empty, that's ok
		} else if userInfo.Name != "" {
			// Split full name intelligently
			parts := strings.Fields(strings.TrimSpace(userInfo.Name))
			if len(parts) >= 2 {
				firstName = parts[0]
				lastName = strings.Join(parts[1:], " ") // join remaining parts as last name
			} else if len(parts) == 1 {
				firstName = parts[0]
				lastName = ""
			} else {
				firstName = userInfo.Email // fallback
				lastName = ""
			}
		} else {
			firstName = userInfo.Email // ultimate fallback
			lastName = ""
		}

		// Self-registered OAuth users are created as inactive (admin must activate)
		_, err = db.ExecContext(context.Background(), `
			INSERT INTO users (id, email, first_name, last_name, role, is_active, created_at, last_login_at)
			VALUES ($1, $2, $3, $4, 'user', false, NOW(), NOW())
		`, userID, userInfo.Email, firstName, lastName)

		if err != nil {
			return "", nil, fmt.Errorf("failed to create user: %w", err)
		}

		// User created but inactive - admin must activate
		logger.Info("New OAuth user %s created (inactive - requires admin activation)", userInfo.Email)

		// Return error to prevent login until activated
		return "", nil, fmt.Errorf("user account is pending approval")
	} else {
		// Check if user is active
		if !user.IsActive {
			// Existing user but not yet activated - same as new user pending approval
			return "", nil, fmt.Errorf("user account is pending approval")
		}

		// Update user's name from OAuth data if needed (same logic as new user creation)
		var firstName, lastName string
		if userInfo.FirstName != "" {
			firstName = userInfo.FirstName
			lastName = userInfo.LastName // may be empty, that's ok
		} else if userInfo.Name != "" {
			// Split full name intelligently
			parts := strings.Fields(strings.TrimSpace(userInfo.Name))
			if len(parts) >= 2 {
				firstName = parts[0]
				lastName = strings.Join(parts[1:], " ") // join remaining parts as last name
			} else if len(parts) == 1 {
				firstName = parts[0]
				lastName = ""
			} else {
				firstName = userInfo.Email // fallback
				lastName = ""
			}
		} else {
			firstName = userInfo.Email // ultimate fallback
			lastName = ""
		}

		// Update user's name and last login
		_, err = db.ExecContext(context.Background(), `UPDATE users SET first_name = $2, last_name = $3, last_login_at = NOW() WHERE id = $1`,
			user.ID, firstName, lastName)
		if err != nil {
			logger.Warning("Failed to update user info for user %s: %v", user.ID, err)
		}

		// Update the user struct with new data
		user.FirstName = firstName
		user.LastName = lastName

		userID = user.ID
	}

	// Check if OAuth account already linked
	var accountExists bool
	err = db.QueryRowContext(context.Background(), `
		SELECT EXISTS(SELECT 1 FROM user_oauth_accounts
		WHERE user_id = $1 AND provider_id = $2 AND provider_user_id = $3)
	`, userID, provider.ID, userInfo.ID).Scan(&accountExists)

	if err != nil {
		logger.Warning("Failed to check existing OAuth account: %v", err)
	}

	// Link OAuth account if not already linked
	if !accountExists {
		// Extract additional token information
		refreshToken, _ := tokenResponse["refresh_token"].(string)
		accessToken, _ := tokenResponse["access_token"].(string)
		expiresIn, _ := tokenResponse["expires_in"].(float64)

		var expiresAt *time.Time
		if expiresIn > 0 {
			expiry := time.Now().Add(time.Duration(expiresIn) * time.Second)
			expiresAt = &expiry
		}

		_, err = db.ExecContext(context.Background(), `
			INSERT INTO user_oauth_accounts
			(id, user_id, provider_id, provider_user_id, provider_email, provider_display_name,
			 access_token, refresh_token, token_expires_at, linked_at, last_used_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW(), NOW())
		`, generateID(), userID, provider.ID, userInfo.ID, userInfo.Email, userInfo.Name,
			accessToken, refreshToken, expiresAt)

		if err != nil {
			logger.Warning("Failed to link OAuth account: %v", err)
		}
	} else {
		// Update existing OAuth account with new tokens
		accessToken, _ := tokenResponse["access_token"].(string)
		refreshToken, _ := tokenResponse["refresh_token"].(string)
		expiresIn, _ := tokenResponse["expires_in"].(float64)

		var expiresAt *time.Time
		if expiresIn > 0 {
			expiry := time.Now().Add(time.Duration(expiresIn) * time.Second)
			expiresAt = &expiry
		}

		_, err = db.ExecContext(context.Background(), `
			UPDATE user_oauth_accounts
			SET access_token = $1, refresh_token = $2, token_expires_at = $3,
			    last_used_at = NOW(), provider_email = $4, provider_name = $5
			WHERE user_id = $6 AND provider_id = $7 AND provider_user_id = $8
		`, accessToken, refreshToken, expiresAt, userInfo.Email, userInfo.Name,
			userID, provider.ID, userInfo.ID)

		if err != nil {
			logger.Warning("Failed to update OAuth account: %v", err)
		}
	}

	// Get user's session timeout preference from user_settings (no hardcoded defaults)
	var sessionTimeout sql.NullInt32
	err = db.QueryRowContext(context.Background(), `
		SELECT us.session_timeout
		FROM user_settings us
		WHERE us.user_id = $1
	`, userID).Scan(&sessionTimeout)

	// If no settings exist, create them with default 5 minutes for new OAuth users
	if err == sql.ErrNoRows || !sessionTimeout.Valid {
		// Create default settings for OAuth user if they don't exist
		_, err := db.ExecContext(context.Background(), `
			INSERT INTO user_settings (user_id, session_timeout)
			VALUES ($1, $2)
			ON CONFLICT (user_id) DO UPDATE SET session_timeout = EXCLUDED.session_timeout
			WHERE user_settings.session_timeout IS NULL
		`, userID, 5)
		if err != nil {
			logger.Warning("Failed to create default settings for OAuth user %s: %v", userID, err)
		}
		sessionTimeout = sql.NullInt32{Int32: 5, Valid: true}
	} else if err != nil {
		logger.Info("Error: Failed to get session timeout for user %s: %v", userID, err)
		// Use a minimal timeout for safety if database error
		sessionTimeout = sql.NullInt32{Int32: 5, Valid: true}
	}

	// Extract the actual timeout value
	sessionTimeoutMinutes := int(sessionTimeout.Int32)

	// Generate JWT token with user's session timeout
	tokenDuration := time.Duration(sessionTimeoutMinutes) * time.Minute
	token, err := g.jwtManager.GenerateToken(userID, user.Email, user.Role, tokenDuration)
	if err != nil {
		return "", nil, fmt.Errorf("failed to generate JWT token: %w", err)
	}

	// Extract session ID from token claims
	sessionID := ""
	if g.jwtManager != nil {
		claims, err := g.jwtManager.ValidateToken(token)
		if err == nil && claims != nil {
			sessionID = claims.SessionID
		}
	}

	// Log user login event for activity tracking
	clientIP := parseIPAddress("")
	g.LogUserLogin(user.ID, user.Email, clientIP, sessionID, true)

	// Log successful OAuth authentication
	logger.Info("OAuth authentication successful for user %s via provider %s", user.Email, provider.Name)

	return token, &user, nil
}

// getUserOAuthAccounts retrieves user's linked OAuth accounts
func (g *Gateway) getUserOAuthAccounts(userID string) ([]map[string]interface{}, error) {
	db := g.connectionPool.GetDB()

	rows, err := db.QueryContext(context.Background(), `
		SELECT
			uoa.id,
			uoa.provider_id,
			op.name as provider_name,
			op.provider_type,
			op.icon_url,
			uoa.provider_email,
			uoa.provider_name,
			uoa.linked_at,
			uoa.last_used_at
		FROM user_oauth_accounts uoa
		JOIN oauth_providers op ON uoa.provider_id = op.id
		WHERE uoa.user_id = $1
		ORDER BY uoa.linked_at DESC
	`, userID)

	if err != nil {
		return nil, fmt.Errorf("failed to query OAuth accounts: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var accounts []map[string]interface{}
	for rows.Next() {
		var account struct {
			ID            string
			ProviderID    string
			ProviderName  string
			ProviderType  string
			IconURL       *string
			ProviderEmail string
			UserName      string
			LinkedAt      time.Time
			LastUsedAt    time.Time
		}

		err := rows.Scan(
			&account.ID, &account.ProviderID, &account.ProviderName,
			&account.ProviderType, &account.IconURL, &account.ProviderEmail,
			&account.UserName, &account.LinkedAt, &account.LastUsedAt,
		)
		if err != nil {
			logger.Warning("Failed to scan OAuth account: %v", err)
			continue
		}

		accountMap := map[string]interface{}{
			"id":             account.ID,
			"provider_id":    account.ProviderID,
			"provider_name":  account.ProviderName,
			"provider_type":  account.ProviderType,
			"provider_email": account.ProviderEmail,
			"user_name":      account.UserName,
			"linked_at":      account.LinkedAt,
			"last_used_at":   account.LastUsedAt,
		}

		if account.IconURL != nil {
			accountMap["icon_url"] = *account.IconURL
		}

		accounts = append(accounts, accountMap)
	}

	return accounts, nil
}

// unlinkOAuthAccount unlinks an OAuth account from a user
func (g *Gateway) unlinkOAuthAccount(userID, accountID string) error {
	db := g.connectionPool.GetDB()

	// Check if account exists and belongs to user
	var exists bool
	err := db.QueryRowContext(context.Background(), `
		SELECT EXISTS(SELECT 1 FROM user_oauth_accounts
		WHERE id = $1 AND user_id = $2)
	`, accountID, userID).Scan(&exists)

	if err != nil {
		return fmt.Errorf("failed to check OAuth account: %w", err)
	}

	if !exists {
		return fmt.Errorf("OAuth account not found")
	}

	// Check if user has other authentication methods
	var hasPassword bool
	var otherOAuthCount int

	err = db.QueryRowContext(context.Background(), `SELECT password_hash IS NOT NULL FROM users WHERE id = $1`, userID).Scan(&hasPassword)
	if err != nil {
		return fmt.Errorf("failed to check user password: %w", err)
	}

	err = db.QueryRowContext(context.Background(), `
		SELECT COUNT(*) FROM user_oauth_accounts
		WHERE user_id = $1 AND id != $2
	`, userID, accountID).Scan(&otherOAuthCount)
	if err != nil {
		return fmt.Errorf("failed to check other OAuth accounts: %w", err)
	}

	// Prevent unlinking if it's the only authentication method
	if !hasPassword && otherOAuthCount == 0 {
		return fmt.Errorf("cannot unlink: this is your only authentication method")
	}

	// Delete OAuth account
	result, err := db.ExecContext(context.Background(), `
		DELETE FROM user_oauth_accounts
		WHERE id = $1 AND user_id = $2
	`, accountID, userID)

	if err != nil {
		return fmt.Errorf("failed to unlink OAuth account: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("OAuth account not found")
	}

	logger.Info("OAuth account %s unlinked from user %s", accountID, userID)
	return nil
}

// validateJWTFromRequest extracts and validates JWT token from HTTP request
func (g *Gateway) validateJWTFromRequest(r *http.Request) (*JWTClaims, error) {
	// Try to get token from Authorization header first
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		if strings.HasPrefix(authHeader, "Bearer ") {
			token := strings.TrimPrefix(authHeader, "Bearer ")
			if token != "" {
				return g.ValidateAuthToken(r.Context(), token)
			}
		}
	}

	// Try to get token from cookie as fallback
	cookie, err := r.Cookie("auth-token")
	if err == nil && cookie.Value != "" {
		return g.ValidateAuthToken(r.Context(), cookie.Value)
	}

	return nil, fmt.Errorf("no valid authentication token found")
}
