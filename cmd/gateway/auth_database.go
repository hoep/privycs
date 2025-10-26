package main

import (
	"database/sql"
	"fmt"
	"log"
	"net"
	"time"
)

// GetUserByEmail retrieves a user by email address
func (as *AuthService) GetUserByEmail(email string) (*User, error) {
	user := &User{}

	query := `
		SELECT id, email, password_hash, role, first_name, last_name, avatar, is_active,
		       mfa_enabled, totp_enabled, passkey_enabled, last_login_at, failed_attempts,
		       locked_until, password_changed_at, created_at, updated_at
		FROM users
		WHERE email = $1
	`

	var lastLogin, lockedUntil, passwordChangedAt sql.NullTime
	var passwordHash, avatar sql.NullString

	err := as.getDB().QueryRow(query, email).Scan(
		&user.ID, &user.Email, &passwordHash, &user.Role,
		&user.FirstName, &user.LastName, &avatar, &user.IsActive,
		&user.MFAEnabled, &user.TOTPEnabled, &user.PasskeyEnabled,
		&lastLogin, &user.FailedAttempts, &lockedUntil, &passwordChangedAt,
		&user.CreatedAt, &user.UpdatedAt,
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
func (as *AuthService) GetUserByID(userID string) (*User, error) {
	user := &User{}

	query := `
		SELECT id, email, password_hash, role, first_name, last_name, avatar, is_active,
		       mfa_enabled, totp_enabled, passkey_enabled, last_login_at, failed_attempts,
		       locked_until, password_changed_at, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	var lastLogin, lockedUntil, passwordChangedAt sql.NullTime
	var passwordHash, avatar sql.NullString

	err := as.getDB().QueryRow(query, userID).Scan(
		&user.ID, &user.Email, &passwordHash, &user.Role,
		&user.FirstName, &user.LastName, &avatar, &user.IsActive,
		&user.MFAEnabled, &user.TOTPEnabled, &user.PasskeyEnabled,
		&lastLogin, &user.FailedAttempts, &lockedUntil, &passwordChangedAt,
		&user.CreatedAt, &user.UpdatedAt,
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
func (as *AuthService) CreateUser(email, password, role, firstName, lastName string) (*User, error) {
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

	query := `
		INSERT INTO users (id, email, password_hash, role, first_name, last_name,
		                   is_active, password_changed_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		RETURNING created_at, updated_at
	`

	user := &User{
		ID:           userID,
		Email:        email,
		PasswordHash: hashedPassword,
		Role:         role,
		FirstName:    firstName,
		LastName:     lastName,
		IsActive:     true,
	}

	err = as.getDB().QueryRow(query, userID, email, hashedPassword, role, firstName, lastName).Scan(
		&user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

// IncrementFailedAttempts increments the failed login attempts for a user
func (as *AuthService) IncrementFailedAttempts(userID string) error {
	query := `
		UPDATE users
		SET failed_attempts = failed_attempts + 1,
		    locked_until = CASE
		        WHEN failed_attempts + 1 >= $1 THEN CURRENT_TIMESTAMP + INTERVAL '%d minutes'
		        ELSE locked_until
		    END,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`

	lockoutMinutes := int(as.config.LockoutDuration.Minutes())
	formattedQuery := fmt.Sprintf(query, lockoutMinutes)

	_, err := as.getDB().Exec(formattedQuery, as.config.MaxFailedAttempts, userID)
	if err != nil {
		return fmt.Errorf("failed to increment failed attempts: %w", err)
	}

	return nil
}

// ResetFailedAttempts resets the failed login attempts for a user
func (as *AuthService) ResetFailedAttempts(userID string) error {
	query := `
		UPDATE users
		SET failed_attempts = 0, locked_until = NULL, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`

	_, err := as.getDB().Exec(query, userID)
	if err != nil {
		return fmt.Errorf("failed to reset failed attempts: %w", err)
	}

	return nil
}

// UpdateLastLogin updates the last login timestamp for a user
func (as *AuthService) UpdateLastLogin(userID string) error {
	query := `
		UPDATE users
		SET last_login_at = CURRENT_TIMESTAMP,
		    login_count = COALESCE(login_count, 0) + 1,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`

	_, err := as.getDB().Exec(query, userID)
	if err != nil {
		return fmt.Errorf("failed to update last login: %w", err)
	}

	return nil
}

// CreateSession creates a new user session in the database
func (as *AuthService) CreateSession(userID, sessionID, sessionToken, refreshToken, ipAddress, userAgent string) error {
	query := `
		INSERT INTO user_sessions (user_id, session_token, refresh_token, ip_address, user_agent,
		                          expires_at, refresh_expires_at, created_at, last_activity)
		VALUES ($1, $2, $3, $4, $5, $6, $7, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`

	// Get user's session timeout preference from user_settings (no hardcoded defaults)
	var sessionTimeout sql.NullInt32
	timeoutErr := as.getDB().QueryRow(`
		SELECT us.session_timeout
		FROM user_settings us
		WHERE us.user_id = $1
	`, userID).Scan(&sessionTimeout)

	// If no settings exist, create them
	if timeoutErr == sql.ErrNoRows || !sessionTimeout.Valid {
		// Create default settings for user if they don't exist
		_, err := as.getDB().Exec(`
			INSERT INTO user_settings (user_id, session_timeout)
			VALUES ($1, $2)
			ON CONFLICT (user_id) DO UPDATE SET session_timeout = EXCLUDED.session_timeout
			WHERE user_settings.session_timeout IS NULL
		`, userID, 30)
		if err != nil {
			log.Printf("Warning: Failed to create default settings for user %s: %v", userID, err)
		}
		sessionTimeout = sql.NullInt32{Int32: 30, Valid: true}
	} else if timeoutErr != nil {
		log.Printf("Error: Failed to get session timeout for user %s: %v", userID, timeoutErr)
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

	_, err := as.getDB().Exec(query, userID, sessionToken, refreshToken, cleanIPAddress, userAgent, expiresAt, refreshExpiresAt)
	if err != nil {
		return fmt.Errorf("failed to create session: %w", err)
	}

	return nil
}

// IsSessionValid checks if a session is valid and not expired
func (as *AuthService) IsSessionValid(sessionID string) bool {
	query := `
		SELECT COUNT(*)
		FROM user_sessions
		WHERE (id::text = $1 OR session_token = $1)
		  AND revoked = false
		  AND expires_at > CURRENT_TIMESTAMP
	`

	var count int
	err := as.getDB().QueryRow(query, sessionID).Scan(&count)
	if err != nil {
		return false
	}

	return count > 0
}

// RevokeSession revokes a specific session
func (as *AuthService) RevokeSession(sessionID string) error {
	query := `
		UPDATE user_sessions
		SET revoked = true, revoked_at = CURRENT_TIMESTAMP
		WHERE id::text = $1 OR session_token = $1
	`

	_, err := as.getDB().Exec(query, sessionID)
	if err != nil {
		return fmt.Errorf("failed to revoke session: %w", err)
	}

	return nil
}

// RevokeAllUserSessions revokes all sessions for a user
func (as *AuthService) RevokeAllUserSessions(userID string) error {
	query := `
		UPDATE user_sessions
		SET revoked = true, revoked_at = CURRENT_TIMESTAMP
		WHERE user_id = $1 AND revoked = false
	`

	_, err := as.getDB().Exec(query, userID)
	if err != nil {
		return fmt.Errorf("failed to revoke all user sessions: %w", err)
	}

	return nil
}

// RefreshSession creates a new token using a refresh token
func (as *AuthService) RefreshSession(refreshToken, ipAddress, userAgent string) (*LoginResponse, error) {
	// Get session by refresh token
	query := `
		SELECT s.user_id, s.session_token, u.email, u.role, u.first_name, u.last_name,
		       u.mfa_enabled, u.totp_enabled, u.passkey_enabled
		FROM user_sessions s
		JOIN users u ON s.user_id = u.id
		WHERE s.refresh_token = $1
		  AND s.revoked = false
		  AND s.refresh_expires_at > CURRENT_TIMESTAMP
		  AND u.is_active = true
	`

	var userID, sessionToken, email, role, firstName, lastName string
	var mfaEnabled, totpEnabled, passkeyEnabled bool

	err := as.getDB().QueryRow(query, refreshToken).Scan(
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
	if err := as.RevokeSession(sessionToken); err != nil {
		log.Printf("Warning: Failed to revoke old session: %v", err)
	}

	// Generate new tokens
	newToken, newRefreshToken, _, err := as.GenerateTokens(user, ipAddress, userAgent, mfaEnabled, []string{}, false)
	if err != nil {
		return &LoginResponse{
			Success: false,
			Message: "Failed to generate new tokens",
		}, nil
	}

	// Log refresh event
	as.LogAuthEvent(userID, email, "token_refresh", ipAddress, userAgent, true, "Token refreshed successfully")

	return &LoginResponse{
		Success:      true,
		Token:        newToken,
		RefreshToken: newRefreshToken,
		User:         user,
		Message:      "Token refreshed successfully",
	}, nil
}

// LogAuthEvent logs an authentication event to the audit log
func (as *AuthService) LogAuthEvent(userID, email, action, ipAddress, userAgent string, success bool, message string) {
	query := `
		INSERT INTO auth_audit_log (user_id, email, action, ip_address, user_agent, success, error_message)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	// Store IP address as string to avoid PostgreSQL encoding issues
	var cleanIPAddress string
	if ip := net.ParseIP(ipAddress); ip != nil {
		cleanIPAddress = ip.String()
	} else {
		cleanIPAddress = ipAddress
	}

	errorMessage := ""
	if !success {
		errorMessage = message
	}

	_, err := as.getDB().Exec(query, userID, email, action, cleanIPAddress, userAgent, success, errorMessage)
	if err != nil {
		// Log error but don't fail the operation
		fmt.Printf("Failed to log auth event: %v\n", err)
	}
}

// CleanupExpiredSessions removes expired sessions from the database
func (as *AuthService) CleanupExpiredSessions() error {
	query := `
		DELETE FROM user_sessions
		WHERE expires_at < CURRENT_TIMESTAMP
		   OR refresh_expires_at < CURRENT_TIMESTAMP
	`

	result, err := as.getDB().Exec(query)
	if err != nil {
		return fmt.Errorf("failed to cleanup expired sessions: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected > 0 {
		fmt.Printf("Cleaned up %d expired sessions\n", rowsAffected)
	}

	return nil
}

// GetUserSessions retrieves active sessions for a user
func (as *AuthService) GetUserSessions(userID string) ([]map[string]interface{}, error) {
	query := `
		SELECT id, ip_address, user_agent, created_at, last_activity, expires_at
		FROM user_sessions
		WHERE user_id = $1 AND revoked = false AND expires_at > CURRENT_TIMESTAMP
		ORDER BY last_activity DESC
	`

	rows, err := as.getDB().Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user sessions: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var sessions []map[string]interface{}

	for rows.Next() {
		var sessionID string
		var ipAddress sql.NullString
		var userAgent sql.NullString
		var createdAt, lastActivity, expiresAt time.Time

		err := rows.Scan(&sessionID, &ipAddress, &userAgent, &createdAt, &lastActivity, &expiresAt)
		if err != nil {
			continue
		}

		session := map[string]interface{}{
			"id":            sessionID,
			"ip_address":    ipAddress.String,
			"user_agent":    userAgent.String,
			"created_at":    createdAt,
			"last_activity": lastActivity,
			"expires_at":    expiresAt,
		}

		sessions = append(sessions, session)
	}

	return sessions, nil
}

// UpdateSessionActivity updates the last_activity timestamp for a session
func (as *AuthService) UpdateSessionActivity(sessionID string) error {
	query := `
		UPDATE user_sessions
		SET last_activity = CURRENT_TIMESTAMP
		WHERE (id::text = $1 OR session_token = $1) AND expires_at > CURRENT_TIMESTAMP
	`

	result, err := as.getDB().Exec(query, sessionID)
	if err != nil {
		return fmt.Errorf("failed to update session activity: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}

	if rowsAffected == 0 {
		// Session not found or expired
		return nil // Don't error, just silently fail
	}

	return nil
}
