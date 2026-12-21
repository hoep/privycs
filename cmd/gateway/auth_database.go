package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// GetUserByEmail retrieves a user by email address
func (as *AuthService) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	user := &User{}

	var lastLogin, lockedUntil, passwordChangedAt sql.NullTime
	var passwordHash, avatar sql.NullString

	err := repository.NewAuthSQL(as.getDB()).GetUserByEmailFullRow(ctx, email).Scan(
		&user.ID, &user.Email, &passwordHash, &user.Role,
		&user.FirstName, &user.LastName, &avatar, &user.IsActive,
		&user.MFAEnabled, &user.TOTPEnabled, &user.PasskeyEnabled,
		&lastLogin, &user.FailedAttempts, &lockedUntil, &passwordChangedAt,
		&user.CreatedAt, &user.UpdatedAt,
		&user.LDAPSource, &user.LDAPDN,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Handle nullable password hash (OAuth users may not have password)
	if passwordHash.Valid {
		user.PasswordHash = passwordHash.String
	}

	// Handle nullable avatar
	if avatar.Valid {
		user.Avatar = avatar.String
	}

	// Handle nullable timestamps
	if lastLogin.Valid {
		user.LastLoginAt = &lastLogin.Time
	}
	if lockedUntil.Valid {
		user.LockedUntil = &lockedUntil.Time
	}
	if passwordChangedAt.Valid {
		user.PasswordChangedAt = &passwordChangedAt.Time
	}

	return user, nil
}

// GetUserByID retrieves a user by ID
func (as *AuthService) GetUserByID(ctx context.Context, userID string) (*User, error) {
	user := &User{}

	var lastLogin, lockedUntil, passwordChangedAt sql.NullTime
	var passwordHash, avatar sql.NullString

	err := repository.NewAuthSQL(as.getDB()).GetUserByIDFullRow(ctx, userID).Scan(
		&user.ID, &user.Email, &passwordHash, &user.Role,
		&user.FirstName, &user.LastName, &avatar, &user.IsActive,
		&user.MFAEnabled, &user.TOTPEnabled, &user.PasskeyEnabled,
		&lastLogin, &user.FailedAttempts, &lockedUntil, &passwordChangedAt,
		&user.CreatedAt, &user.UpdatedAt,
		&user.LDAPSource, &user.LDAPDN,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Handle nullable password hash (OAuth users may not have password)
	if passwordHash.Valid {
		user.PasswordHash = passwordHash.String
	}

	// Handle nullable avatar
	if avatar.Valid {
		user.Avatar = avatar.String
	}

	// Handle nullable timestamps
	if lastLogin.Valid {
		user.LastLoginAt = &lastLogin.Time
	}
	if lockedUntil.Valid {
		user.LockedUntil = &lockedUntil.Time
	}
	if passwordChangedAt.Valid {
		user.PasswordChangedAt = &passwordChangedAt.Time
	}

	return user, nil
}

// CreateUser creates a new user in the database
func (as *AuthService) CreateUser(ctx context.Context, email, password, role, firstName, lastName string) (*User, error) {
	// Hash password
	hashedPassword, err := as.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Generate user ID
	userID, err := as.GenerateSecureToken(16)
	if err != nil {
		return nil, fmt.Errorf("failed to generate user ID: %w", err)
	}

	user := &User{
		ID:           userID,
		Email:        email,
		PasswordHash: hashedPassword,
		Role:         role,
		FirstName:    firstName,
		LastName:     lastName,
		IsActive:     true,
	}

	err = repository.NewAuthSQL(as.getDB()).CreateUserRow(ctx, userID, email, hashedPassword, role, firstName, lastName).Scan(
		&user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

// IncrementFailedAttempts increments the failed login attempts for a user
func (as *AuthService) IncrementFailedAttempts(ctx context.Context, userID string) error {
	lockoutMinutes := int(as.config.LockoutDuration.Minutes())
	err := repository.NewAuthSQL(as.getDB()).IncrementFailedAttempts(ctx, lockoutMinutes, as.config.MaxFailedAttempts, userID)
	if err != nil {
		return fmt.Errorf("failed to increment failed attempts: %w", err)
	}

	return nil
}

// ResetFailedAttempts resets the failed login attempts for a user
func (as *AuthService) ResetFailedAttempts(ctx context.Context, userID string) error {
	err := repository.NewAuthSQL(as.getDB()).ResetFailedAttempts(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to reset failed attempts: %w", err)
	}

	return nil
}

// UpdateLastLogin updates the last login timestamp for a user
func (as *AuthService) UpdateLastLogin(ctx context.Context, userID string) error {
	err := repository.NewAuthSQL(as.getDB()).UpdateLastLogin(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to update last login: %w", err)
	}

	return nil
}

// CreateSession creates a new user session in the database
func (as *AuthService) CreateSession(ctx context.Context, userID, sessionID, sessionToken, refreshToken, ipAddress, userAgent string) error {
	authRepo := repository.NewAuthSQL(as.getDB())

	// Get user's session timeout preference from user_settings (no hardcoded defaults)
	var sessionTimeout sql.NullInt32
	timeoutErr := authRepo.GetSessionTimeoutRow(ctx, userID).Scan(&sessionTimeout)

	// If no settings exist, create them
	if timeoutErr == sql.ErrNoRows || !sessionTimeout.Valid {
		// Create default settings for user if they don't exist
		if err := authRepo.EnsureUserSettingsTimeout(ctx, userID, 30); err != nil {
			logger.Warning("Failed to create default settings for user %s: %v", userID, err)
		}
		sessionTimeout = sql.NullInt32{Int32: 30, Valid: true}
	} else if timeoutErr != nil {
		logger.Info("Error: Failed to get session timeout for user %s: %v", userID, timeoutErr)
		// Use a minimal timeout for safety if database error
		sessionTimeout = sql.NullInt32{Int32: 5, Valid: true}
	}

	// Extract the actual timeout value
	sessionTimeoutMinutes := int(sessionTimeout.Int32)

	expiresAt := time.Now().Add(time.Duration(sessionTimeoutMinutes) * time.Minute)
	refreshExpiresAt := time.Now().Add(as.config.RefreshTokenExpiry)

	// Store IP address as string to avoid PostgreSQL encoding issues
	var cleanIPAddress string
	if ip := net.ParseIP(ipAddress); ip != nil {
		cleanIPAddress = ip.String()
	} else {
		cleanIPAddress = ipAddress
	}

	err := authRepo.CreateSession(ctx, userID, sessionToken, refreshToken, cleanIPAddress, userAgent, expiresAt, refreshExpiresAt)
	if err != nil {
		return fmt.Errorf("failed to create session: %w", err)
	}

	return nil
}

// IsSessionValid checks if a session is valid and not expired
func (as *AuthService) IsSessionValid(ctx context.Context, sessionID string) bool {
	var count int
	err := repository.NewAuthSQL(as.getDB()).IsSessionValidRow(ctx, sessionID).Scan(&count)
	if err != nil {
		return false
	}

	return count > 0
}

// HasSessionRecord reports whether the token was issued as a login session
// (a user_sessions row exists, valid or not).
func (as *AuthService) HasSessionRecord(ctx context.Context, token string) (bool, error) {
	db := as.getDB()
	if db == nil {
		// No session store (narrow tests): nothing can have been issued as a
		// session.
		return false, nil
	}
	var exists bool
	err := repository.NewAuthSQL(db).SessionRecordExistsRow(ctx, token).Scan(&exists)
	return exists, err
}

// RevokeSession revokes a specific session
func (as *AuthService) RevokeSession(ctx context.Context, sessionID string) error {
	err := repository.NewAuthSQL(as.getDB()).RevokeSession(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("failed to revoke session: %w", err)
	}

	return nil
}

// RevokeAllUserSessions revokes all sessions for a user
func (as *AuthService) RevokeAllUserSessions(ctx context.Context, userID string) error {
	err := repository.NewAuthSQL(as.getDB()).RevokeAllUserSessions(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to revoke all user sessions: %w", err)
	}

	return nil
}

// RefreshSession creates a new token using a refresh token
func (as *AuthService) RefreshSession(ctx context.Context, refreshToken, ipAddress, userAgent string) (*LoginResponse, error) {
	// Get session by refresh token
	var userID, sessionToken, email, role, firstName, lastName string
	var mfaEnabled, totpEnabled, passkeyEnabled bool

	err := repository.NewAuthSQL(as.getDB()).GetSessionByRefreshTokenRow(ctx, refreshToken).Scan(
		&userID, &sessionToken, &email, &role, &firstName, &lastName,
		&mfaEnabled, &totpEnabled, &passkeyEnabled,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return &LoginResponse{
				Success: false,
				Message: "Invalid or expired refresh token",
			}, nil
		}
		return nil, fmt.Errorf("failed to validate refresh token: %w", err)
	}

	// Create user object
	user := &User{
		ID:             userID,
		Email:          email,
		Role:           role,
		FirstName:      firstName,
		LastName:       lastName,
		IsActive:       true,
		MFAEnabled:     mfaEnabled,
		TOTPEnabled:    totpEnabled,
		PasskeyEnabled: passkeyEnabled,
	}

	// Revoke old session
	if err := as.RevokeSession(ctx, sessionToken); err != nil {
		logger.Warning("Failed to revoke old session: %v", err)
	}

	// Generate new tokens
	newToken, newRefreshToken, _, err := as.GenerateTokens(ctx, user, ipAddress, userAgent, mfaEnabled, []string{}, false)
	if err != nil {
		return &LoginResponse{
			Success: false,
			Message: "Failed to generate new tokens",
		}, nil
	}

	// Log refresh event
	as.LogAuthEvent(ctx, userID, email, "token_refresh", ipAddress, userAgent, true, "Token refreshed successfully")

	return &LoginResponse{
		Success:      true,
		Token:        newToken,
		RefreshToken: newRefreshToken,
		User:         user,
		Message:      "Token refreshed successfully",
	}, nil
}

// LogAuthEvent logs an authentication event to the audit log
func (as *AuthService) LogAuthEvent(ctx context.Context, userID, email, action, ipAddress, userAgent string, success bool, message string) {
	// ip_address is an inet column: it takes an address or nothing. A caller
	// that hands over something else (an X-Forwarded-For chain used to arrive
	// here whole) would fail the insert, so the value is parsed and anything
	// unparseable becomes NULL rather than an error nobody sees.
	var cleanIPAddress interface{}
	if ip := net.ParseIP(strings.TrimSpace(ipAddress)); ip != nil {
		cleanIPAddress = ip.String()
	} else {
		cleanIPAddress = nil
	}

	errorMessage := ""
	if !success {
		errorMessage = message
	}

	// Both views of the origin, plus whether the claimed one could be checked.
	// ClientIPContextMiddleware puts this on every request context; background
	// work has none, hence the ok guard.
	metadata := "{}"
	if info, ok := clientIPFromContext(ctx); ok {
		entry := map[string]interface{}{
			"peer_ip": info.Peer,
		}
		if info.Claimed != "" {
			entry["claimed_ip"] = info.Claimed
		}
		if info.Unverified {
			// The request carried a forwarded origin from a peer not entitled
			// to assert one. Served as usual, but the address must not be read
			// as fact during an investigation.
			entry["ip_unverified"] = true
			entry["ip_note"] = "claimed_ip came from an untrusted peer and was not believed; peer_ip is the address the packets arrived from"
		}
		if b, err := json.Marshal(entry); err == nil {
			metadata = string(b)
		}
		// Prefer the address we are willing to stand behind.
		if ip := net.ParseIP(info.Trusted); ip != nil {
			cleanIPAddress = ip.String()
		}
	}

	err := repository.NewAuthSQL(as.getDB()).LogAuthEvent(ctx, userID, email, action, cleanIPAddress, userAgent, success, errorMessage, metadata)
	if err != nil {
		// Log error but don't fail the operation
		fmt.Printf("Failed to log auth event: %v\n", err)
	}

	// Mirror the event into the unified audit trail. auth_audit_log above keeps
	// its richer, authentication-specific shape; audit_events records the same
	// facts in the form shared with authorization, configuration and command
	// execution. The address passed on is the one this function decided to stand
	// behind -- see the claimed-vs-trusted handling above. See
	// audit_authentication.go.
	auditIP := ""
	if s, ok := cleanIPAddress.(string); ok {
		auditIP = s
	}
	recordAuthenticationAudit(ctx, as.getDB(), userID, email, action, auditIP,
		userAgent, success, message)
}
