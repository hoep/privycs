package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// processOAuthAuthentication handles OAuth authentication flow and user creation/login
func (g *Gateway) processOAuthAuthentication(provider *OAuthProvider, userInfo *OAuthUserInfo, tokenResponse map[string]interface{}, ipAddress, userAgent string) (string, *User, error) {
	o := repository.NewOAuthSQL(g.connectionPool.GetDB())

	// Check if user exists by email
	var user User
	var userExists bool
	err := o.GetUserByEmailRow(context.Background(), userInfo.Email).Scan(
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
		// The provider's switches decide whether it may create users at all,
		// and whether only confirmed email addresses are accepted.
		if !provider.AllowRegistration {
			return "", nil, errOAuthRegistrationNotAllowed
		}
		if provider.RequireEmailVerification && !userInfo.Verified {
			return "", nil, errOAuthEmailNotVerified
		}
		// Create new user from OAuth (self-registration)
		userID = generateID()

		// Use proper name parsing: FirstName and LastName if available, otherwise split Name
		var firstName, lastName string
		switch {
		case userInfo.FirstName != "":
			firstName = userInfo.FirstName
			lastName = userInfo.LastName // may be empty, that's ok
		case userInfo.Name != "":
			// Split full name intelligently
			parts := strings.Fields(strings.TrimSpace(userInfo.Name))
			switch {
			case len(parts) >= 2:
				firstName = parts[0]
				lastName = strings.Join(parts[1:], " ") // join remaining parts as last name
			case len(parts) == 1:
				firstName = parts[0]
				lastName = ""
			default:
				firstName = userInfo.Email // fallback
				lastName = ""
			}
		default:
			firstName = userInfo.Email // ultimate fallback
			lastName = ""
		}

		// Self-registered OAuth users are created as inactive (admin must activate)
		err = o.InsertOAuthUser(context.Background(), userID, userInfo.Email, firstName, lastName)

		if err != nil {
			return "", nil, fmt.Errorf("failed to create user: %w", err)
		}

		// User created but inactive - admin must activate
		logger.Info("New OAuth user %s created (inactive - requires admin activation)", userInfo.Email)

		// The account was created from this provider identity, so link it now:
		// the sign-in after the activation is then a sign-in of a linked
		// account and needs no auto-linking.
		accessToken, _ := tokenResponse["access_token"].(string)
		refreshToken, _ := tokenResponse["refresh_token"].(string)
		if err := o.InsertOAuthAccount(context.Background(), generateID(), userID, provider.ID, userInfo.ID,
			userInfo.Email, userInfo.Name, accessToken, refreshToken, nil); err != nil {
			logger.Warning("Failed to link OAuth account of new user %s: %v", userInfo.Email, err)
		}

		// Tell the admins. The login below is refused, but the row stays in
		// /users and nothing used to surface it.
		g.notifyUserSelfRegistered(
			fmt.Sprintf("OAuth (%s)", provider.Name),
			userInfo.Email, userID, ipAddress)

		// Return error to prevent login until activated
		return "", nil, fmt.Errorf("user account is pending approval")
	} else {
		// An existing user is signed in only through a provider identity that
		// is linked to it. Linking an identity merely because its email matches
		// would hand the account -- an administrator's too -- to whoever holds
		// that address at the provider; it happens only when the provider
		// allows auto-linking, and with a confirmed address when it asks so.
		linked, lerr := o.OAuthAccountExists(context.Background(), user.ID, provider.ID, userInfo.ID)
		if lerr != nil {
			return "", nil, fmt.Errorf("failed to check linked OAuth account: %w", lerr)
		}
		if !linked {
			if !provider.AutoLinkAccounts {
				logger.Warning("OAuth sign-in refused: %s exists and is not linked to provider %s", userInfo.Email, provider.Name)
				return "", nil, errOAuthAccountNotLinked
			}
			if provider.RequireEmailVerification && !userInfo.Verified {
				return "", nil, errOAuthEmailNotVerified
			}
		}

		// Check if user is active
		if !user.IsActive {
			// Existing user but not yet activated - same as new user pending approval
			return "", nil, fmt.Errorf("user account is pending approval")
		}

		// Update user's name from OAuth data if needed (same logic as new user creation)
		var firstName, lastName string
		switch {
		case userInfo.FirstName != "":
			firstName = userInfo.FirstName
			lastName = userInfo.LastName // may be empty, that's ok
		case userInfo.Name != "":
			// Split full name intelligently
			parts := strings.Fields(strings.TrimSpace(userInfo.Name))
			switch {
			case len(parts) >= 2:
				firstName = parts[0]
				lastName = strings.Join(parts[1:], " ") // join remaining parts as last name
			case len(parts) == 1:
				firstName = parts[0]
				lastName = ""
			default:
				firstName = userInfo.Email // fallback
				lastName = ""
			}
		default:
			firstName = userInfo.Email // ultimate fallback
			lastName = ""
		}

		// Update user's name and last login
		err = o.UpdateUserNameAndLogin(context.Background(), user.ID, firstName, lastName)
		if err != nil {
			logger.Warning("Failed to update user info for user %s: %v", user.ID, err)
		}

		// Update the user struct with new data
		user.FirstName = firstName
		user.LastName = lastName

		userID = user.ID
	}

	// Check if OAuth account already linked
	accountExists, err := o.OAuthAccountExists(context.Background(), userID, provider.ID, userInfo.ID)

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

		err = o.InsertOAuthAccount(context.Background(), generateID(), userID, provider.ID, userInfo.ID,
			userInfo.Email, userInfo.Name, accessToken, refreshToken, expiresAt)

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

		err = o.UpdateOAuthAccountTokens(context.Background(), accessToken, refreshToken, expiresAt,
			userInfo.Email, userInfo.Name, userID, provider.ID, userInfo.ID)

		if err != nil {
			logger.Warning("Failed to update OAuth account: %v", err)
		}
	}

	// A session like after any other sign-in: listed, revocable and renewable.
	if g.authManager != nil && g.authManager.GetAuthService() != nil {
		token, refresh, sessionID, err := g.authManager.GetAuthService().GenerateTokens(context.Background(),
			&user, ipAddress, userAgent, false, nil, false)
		if err != nil {
			return "", nil, fmt.Errorf("failed to create a session: %w", err)
		}
		user.sessionRefreshToken = refresh
		g.LogUserLogin(user.ID, user.Email, services.ParseIPAddress(ipAddress), sessionID, true)
		logger.Info("OAuth authentication successful for user %s via provider %s", user.Email, provider.Name)
		return token, &user, nil
	}

	// Get user's session timeout preference from user_settings (no hardcoded defaults)
	var sessionTimeout sql.NullInt32
	err = o.GetUserSessionTimeoutRow(context.Background(), userID).Scan(&sessionTimeout)

	// If no settings exist, create them with default 5 minutes for new OAuth users
	if err == sql.ErrNoRows || !sessionTimeout.Valid {
		// Create default settings for OAuth user if they don't exist
		err := o.UpsertUserSessionTimeout(context.Background(), userID, 5)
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
	clientIP := services.ParseIPAddress("")
	g.LogUserLogin(user.ID, user.Email, clientIP, sessionID, true)

	// Log successful OAuth authentication
	logger.Info("OAuth authentication successful for user %s via provider %s", user.Email, provider.Name)

	return token, &user, nil
}

// getUserOAuthAccounts retrieves user's linked OAuth accounts
func (g *Gateway) getUserOAuthAccounts(userID string) ([]map[string]interface{}, error) {
	rows, err := repository.NewOAuthSQL(g.connectionPool.GetDB()).ListUserOAuthAccountsRows(context.Background(), userID)

	if err != nil {
		return nil, fmt.Errorf("failed to query OAuth accounts: %w", err)
	}
	defer func() {
		_ = rows.Close()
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
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to query OAuth accounts: %w", err)
	}

	return accounts, nil
}

// unlinkOAuthAccount unlinks an OAuth account from a user
func (g *Gateway) unlinkOAuthAccount(userID, accountID string) error {
	o := repository.NewOAuthSQL(g.connectionPool.GetDB())

	// Check if account exists and belongs to user
	exists, err := o.OAuthAccountExistsByID(context.Background(), accountID, userID)
	if err != nil {
		return fmt.Errorf("failed to check OAuth account: %w", err)
	}

	if !exists {
		return fmt.Errorf("OAuth account not found")
	}

	// Check if user has other authentication methods
	hasPassword, err := o.UserHasPassword(context.Background(), userID)
	if err != nil {
		return fmt.Errorf("failed to check user password: %w", err)
	}

	otherOAuthCount, err := o.CountOtherOAuthAccounts(context.Background(), userID, accountID)
	if err != nil {
		return fmt.Errorf("failed to check other OAuth accounts: %w", err)
	}

	// Prevent unlinking if it's the only authentication method
	if !hasPassword && otherOAuthCount == 0 {
		return fmt.Errorf("cannot unlink: this is your only authentication method")
	}

	// Delete OAuth account
	rowsAffected, err := o.DeleteOAuthAccount(context.Background(), accountID, userID)
	if err != nil {
		return fmt.Errorf("failed to unlink OAuth account: %w", err)
	}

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
				return g.ValidateSessionToken(r.Context(), token)
			}
		}
	}

	// Try to get token from cookie as fallback
	cookie, err := r.Cookie("auth-token")
	if err == nil && cookie.Value != "" {
		return g.ValidateSessionToken(r.Context(), cookie.Value)
	}

	return nil, fmt.Errorf("no valid authentication token found")
}

// Sign-ins refused by the provider's switches. The callback handler turns
// each into a message on the login page.
var (
	errOAuthRegistrationNotAllowed = errors.New("user registration not allowed")
	errOAuthEmailNotVerified       = errors.New("email verification required")
	errOAuthAccountNotLinked       = errors.New("oauth account not linked")
)
