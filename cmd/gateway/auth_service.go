package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

// AuthService handles all authentication operations
type AuthService struct {
	getDB        func() *sql.DB // Function to get database connection from pool
	jwtSecret    []byte
	config       *AuthConfig
	ldapAuthFunc func(email, password string) error // Optional LDAP authentication callback
}

// AuthConfig contains authentication configuration
type AuthConfig struct {
	JWTSecret          string
	TokenExpiry        time.Duration
	RefreshTokenExpiry time.Duration
	BcryptCost         int
	MaxFailedAttempts  int
	LockoutDuration    time.Duration
	PasswordMinLength  int
}

// JWTClaims represents the JWT token claims structure
type JWTClaims struct {
	UserID    string `json:"user_id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	SessionID string `json:"session_id"`

	// Multi-Factor Authentication claims
	MFAVerified   bool     `json:"mfa_verified"`
	MFAMethods    []string `json:"mfa_methods"`
	PasskeyUsed   bool     `json:"passkey_used"`
	SecurityLevel string   `json:"security_level"`

	// Security metadata
	IPAddress string `json:"ip_address"`
	UserAgent string `json:"user_agent"`

	jwt.RegisteredClaims
}

// User represents a user in the system
type User struct {
	ID                string     `json:"id"`
	Email             string     `json:"email"`
	PasswordHash      string     `json:"-"`
	Role              string     `json:"role"`
	FirstName         string     `json:"first_name"`
	LastName          string     `json:"last_name"`
	Avatar            string     `json:"avatar,omitempty"`
	IsActive          bool       `json:"is_active"`
	MFAEnabled        bool       `json:"mfa_enabled"`
	TOTPEnabled       bool       `json:"totp_enabled"`
	PasskeyEnabled    bool       `json:"passkey_enabled"`
	LastLoginAt       *time.Time `json:"last_login_at"`
	FailedAttempts    int        `json:"failed_attempts"`
	LockedUntil       *time.Time `json:"locked_until"`
	PasswordChangedAt *time.Time `json:"password_changed_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	LDAPSource        bool       `json:"ldap_source"`
	LDAPDN            string     `json:"ldap_dn,omitempty"`
}

// LoginRequest represents a login request
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginResponse represents a login response
type LoginResponse struct {
	Success          bool     `json:"success"`
	Token            string   `json:"token,omitempty"`
	RefreshToken     string   `json:"refresh_token,omitempty"`
	User             *User    `json:"user,omitempty"`
	RequiresMFA      bool     `json:"requires_mfa,omitempty"`
	AvailableMethods []string `json:"available_methods,omitempty"`
	PreferredMethod  string   `json:"preferred_method,omitempty"`
	Message          string   `json:"message"`
}

// PasswordChangeRequest represents a password change request
type PasswordChangeRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

// NewAuthService creates a new authentication service
func NewAuthService(getDB func() *sql.DB, config *AuthConfig) *AuthService {
	return &AuthService{
		getDB:     getDB,
		jwtSecret: []byte(config.JWTSecret),
		config:    config,
	}
}

// DefaultAuthConfig returns default authentication configuration
func DefaultAuthConfig() *AuthConfig {
	return &AuthConfig{
		JWTSecret:          "", // Must be set from configuration
		TokenExpiry:        24 * time.Hour,
		RefreshTokenExpiry: 7 * 24 * time.Hour,
		BcryptCost:         12,
		MaxFailedAttempts:  5,
		LockoutDuration:    30 * time.Minute,
		PasswordMinLength:  8,
	}
}

// HashPassword creates a bcrypt hash of the given password
func (as *AuthService) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), as.config.BcryptCost)
	if err != nil {
		log.Printf("ERROR: bcrypt hash generation failed: %v", err)
		return "", fmt.Errorf("internal error during password processing")
	}
	return string(hash), nil
}

// VerifyPassword verifies a password against its hash
func (as *AuthService) VerifyPassword(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

// GenerateSecureToken generates a cryptographically secure random token
func (as *AuthService) GenerateSecureToken(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// Login authenticates a user and returns tokens
func (as *AuthService) Login(ctx context.Context, req LoginRequest, ipAddress, userAgent string) (*LoginResponse, error) {
	// Get user from database
	user, err := as.GetUserByEmail(ctx, req.Email)
	if err != nil {
		as.LogAuthEvent(ctx, "", req.Email, "failed_login", ipAddress, userAgent, false, "User not found")
		return &LoginResponse{
			Success: false,
			Message: "Invalid credentials",
		}, nil
	}

	// Check if account is locked
	if user.LockedUntil != nil && time.Now().Before(*user.LockedUntil) {
		as.LogAuthEvent(ctx, user.ID, user.Email, "failed_login", ipAddress, userAgent, false, "Account locked")
		return &LoginResponse{
			Success: false,
			Message: "Account is temporarily locked",
		}, nil
	}

	// Check if account is active
	if !user.IsActive {
		as.LogAuthEvent(ctx, user.ID, user.Email, "failed_login", ipAddress, userAgent, false, "Account inactive")
		return &LoginResponse{
			Success: false,
			Message: "Account is disabled",
		}, nil
	}

	// LDAP authentication: if user is LDAP-sourced, authenticate via LDAP bind
	// Authentication: try LDAP first if available, fallback to bcrypt
	authenticated := false

	if user.LDAPSource && as.ldapAuthFunc != nil {
		if err := as.ldapAuthFunc(req.Email, req.Password); err == nil {
			// LDAP auth succeeded
			authenticated = true
			if err := as.ResetFailedAttempts(ctx, user.ID); err != nil {
				log.Printf("[WARNING] Failed to reset failed attempts after LDAP auth for user %s: %v", user.ID, err)
			}
		}
		// LDAP failed -- fall through to bcrypt as fallback
	}

	if !authenticated {
		// Standard password verification via bcrypt (also serves as fallback for LDAP users)
		if err := as.VerifyPassword(user.PasswordHash, req.Password); err != nil {
			if incErr := as.IncrementFailedAttempts(ctx, user.ID); incErr != nil {
				log.Printf("[WARNING] Failed to increment failed attempts for user %s: %v", user.ID, incErr)
			}
			as.LogAuthEvent(ctx, user.ID, user.Email, "failed_login", ipAddress, userAgent, false, "Invalid credentials")
			return &LoginResponse{
				Success: false,
				Message: "Invalid credentials",
			}, nil
		}

		// Reset failed attempts on successful password verification
		if err := as.ResetFailedAttempts(ctx, user.ID); err != nil {
			log.Printf("[WARNING] Failed to reset failed attempts for user %s: %v", user.ID, err)
		}
	}

	// Check if any MFA method is enabled - Intelligent Authentication Hierarchy
	if user.TOTPEnabled || user.PasskeyEnabled {
		// Generate intermediate token for MFA challenge
		intermediateToken, err := as.GenerateIntermediateToken(user, ipAddress, userAgent)
		if err != nil {
			return &LoginResponse{
				Success: false,
				Message: "Failed to generate authentication token",
			}, nil
		}

		// Intelligent method priority: Passkey > TOTP
		availableMethods := []string{}
		preferredMethod := ""

		if user.PasskeyEnabled {
			availableMethods = append(availableMethods, "passkey")
			preferredMethod = "passkey" // Passkey is preferred for higher security
		}
		if user.TOTPEnabled {
			availableMethods = append(availableMethods, "totp")
			if preferredMethod == "" {
				preferredMethod = "totp"
			}
		}

		return &LoginResponse{
			Success:          true,
			Token:            intermediateToken,
			RequiresMFA:      true,
			AvailableMethods: availableMethods,
			PreferredMethod:  preferredMethod,
			Message:          "MFA verification required",
		}, nil
	}

	// Generate full access tokens
	token, refreshToken, _, err := as.GenerateTokens(ctx, user, ipAddress, userAgent, false, []string{}, false)
	if err != nil {
		return &LoginResponse{
			Success: false,
			Message: "Failed to generate authentication tokens",
		}, nil
	}

	// Update last login time
	if err := as.UpdateLastLogin(ctx, user.ID); err != nil {
		log.Printf("Warning: Failed to update last login time: %v", err)
	}
	as.LogAuthEvent(ctx, user.ID, user.Email, "login", ipAddress, userAgent, true, "Successful login")

	return &LoginResponse{
		Success:      true,
		Token:        token,
		RefreshToken: refreshToken,
		User:         user,
		Message:      "Login successful",
	}, nil
}

// GenerateTokens creates JWT and refresh tokens for a user
func (as *AuthService) GenerateTokens(ctx context.Context, user *User, ipAddress, userAgent string, mfaVerified bool, mfaMethods []string, passkeyUsed bool) (string, string, string, error) {
	sessionID, err := as.GenerateSecureToken(32)
	if err != nil {
		return "", "", "", err
	}

	// Determine security level - Enhanced Hierarchy
	securityLevel := "basic"
	if mfaVerified {
		if passkeyUsed {
			// Passkey authentication - highest security level
			securityLevel = "maximum"
		} else {
			// TOTP or other MFA methods - enhanced security level
			securityLevel = "enhanced"
		}
	}

	// Get user's session timeout preference from user_settings
	var sessionTimeout sql.NullInt32
	var isCustom sql.NullBool
	timeoutErr := as.getDB().QueryRowContext(ctx, `
		SELECT us.session_timeout, COALESCE(us.session_timeout_is_custom, false)
		FROM user_settings us
		WHERE us.user_id = $1
	`, user.ID).Scan(&sessionTimeout, &isCustom)

	// If no settings exist, create them with role-based default
	if timeoutErr == sql.ErrNoRows || !sessionTimeout.Valid {
		// Get role-based default timeout
		defaultTimeout := getSessionTimeoutForRole(user.Role)

		// Create default settings for user
		_, err := as.getDB().ExecContext(ctx, `
			INSERT INTO user_settings (user_id, session_timeout, session_timeout_is_custom)
			VALUES ($1, $2, false)
			ON CONFLICT (user_id) DO UPDATE SET
				session_timeout = EXCLUDED.session_timeout,
				session_timeout_is_custom = EXCLUDED.session_timeout_is_custom
			WHERE user_settings.session_timeout IS NULL
		`, user.ID, defaultTimeout)
		if err != nil {
			log.Printf("Warning: Failed to create default settings for user %s: %v", user.ID, err)
		}
		sessionTimeout = sql.NullInt32{Int32: defaultTimeout, Valid: true}
		isCustom = sql.NullBool{Bool: false, Valid: true}
	} else if timeoutErr != nil {
		log.Printf("Error: Failed to get session timeout for user %s: %v", user.ID, timeoutErr)
		// Use role-based default for safety if database error
		defaultTimeout := getSessionTimeoutForRole(user.Role)
		sessionTimeout = sql.NullInt32{Int32: defaultTimeout, Valid: true}
	}

	// Extract the actual timeout value
	sessionTimeoutMinutes := int(sessionTimeout.Int32)

	// Use user's session timeout for token expiry
	tokenExpiry := time.Duration(sessionTimeoutMinutes) * time.Minute

	// Create JWT claims
	claims := &JWTClaims{
		UserID:        user.ID,
		Email:         user.Email,
		Role:          user.Role,
		SessionID:     sessionID,
		MFAVerified:   mfaVerified,
		MFAMethods:    mfaMethods,
		PasskeyUsed:   passkeyUsed,
		SecurityLevel: securityLevel,
		IPAddress:     ipAddress,
		UserAgent:     userAgent,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(tokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "privycs-gateway",
			Subject:   user.ID,
		},
	}

	// Generate JWT token
	// CRITICAL FIX: Use current config secret, consistent with ValidateToken
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(as.config.JWTSecret))
	if err != nil {
		log.Printf("ERROR: JWT token signing failed: %v", err)
		return "", "", "", err
	}

	// Generate refresh token
	refreshToken, err := as.GenerateSecureToken(32)
	if err != nil {
		return "", "", "", err
	}

	// Store session in database
	err = as.CreateSession(ctx, user.ID, sessionID, tokenString, refreshToken, ipAddress, userAgent)
	if err != nil {
		log.Printf("ERROR: Failed to create session in database: %v", err)
		return "", "", "", err
	}

	// Update last login time and increment login count
	err = as.UpdateLastLogin(ctx, user.ID)
	if err != nil {
		log.Printf("WARNING: Failed to update last login for user %s: %v", user.ID, err)
	}

	return tokenString, refreshToken, sessionID, nil
}

// GenerateIntermediateToken creates a limited token for MFA challenge
func (as *AuthService) GenerateIntermediateToken(user *User, ipAddress, userAgent string) (string, error) {
	claims := &JWTClaims{
		UserID:        user.ID,
		Email:         user.Email,
		Role:          user.Role,
		MFAVerified:   false,
		SecurityLevel: "intermediate",
		IPAddress:     ipAddress,
		UserAgent:     userAgent,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)), // Short expiry for MFA
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "privycs-gateway",
			Subject:   user.ID,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	// CRITICAL FIX: Use current config secret, consistent with ValidateToken
	return token.SignedString([]byte(as.config.JWTSecret))
}

// ValidateToken validates and parses a JWT token
func (as *AuthService) ValidateToken(ctx context.Context, tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		// CRITICAL FIX: Always use current config secret, not stale jwtSecret field
		return []byte(as.config.JWTSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		// Validate session if SessionID is present
		if claims.SessionID != "" {
			if !as.IsSessionValid(ctx, claims.SessionID) {
				return nil, fmt.Errorf("session is invalid or expired")
			}
		}
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

// ChangePassword changes a user's password
func (as *AuthService) ChangePassword(ctx context.Context, userID string, req PasswordChangeRequest, ipAddress, userAgent string) error {
	// Get current user
	user, err := as.GetUserByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user not found")
	}

	// Verify current password
	if err := as.VerifyPassword(user.PasswordHash, req.CurrentPassword); err != nil {
		as.LogAuthEvent(ctx, userID, user.Email, "password_change", ipAddress, userAgent, false, "Invalid current password")
		return fmt.Errorf("current password is incorrect")
	}

	// Validate new password
	if len(req.NewPassword) < as.config.PasswordMinLength {
		return fmt.Errorf("new password must be at least %d characters long", as.config.PasswordMinLength)
	}

	// Hash new password
	hashedPassword, err := as.HashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("failed to hash new password")
	}

	// Update password in database
	query := `
		UPDATE users
		SET password_hash = $1, password_changed_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`

	if _, err := as.getDB().ExecContext(ctx, query, hashedPassword, userID); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	// Revoke all existing sessions for this user (force re-login)
	if err := as.RevokeAllUserSessions(ctx, userID); err != nil {
		log.Printf("[ERROR] Failed to revoke sessions after password change for user %s: %v", userID, err)
	}

	as.LogAuthEvent(ctx, userID, user.Email, "password_change", ipAddress, userAgent, true, "Password changed successfully")
	return nil
}

// Logout revokes a user's session
func (as *AuthService) Logout(ctx context.Context, sessionID, userID, email, ipAddress, userAgent string) error {
	// Revoke the session
	query := `
		UPDATE user_sessions
		SET revoked = true, revoked_at = CURRENT_TIMESTAMP
		WHERE session_token = $1 OR id::text = $1
	`

	if _, err := as.getDB().ExecContext(ctx, query, sessionID); err != nil {
		return fmt.Errorf("failed to revoke session: %w", err)
	}

	as.LogAuthEvent(ctx, userID, email, "logout", ipAddress, userAgent, true, "User logged out")
	return nil
}

// getSessionTimeoutForRole returns the default session timeout in minutes for a given role
// Roles: admin (full dashboard), user (self-service portal), api (API-only, long-lived tokens)
func getSessionTimeoutForRole(role string) int32 {
	switch role {
	case "admin":
		return 720 // 12 hours
	case "user":
		return 480 // 8 hours
	case "api":
		return 43200 // 30 days
	default:
		return 30 // 30 minutes for unknown roles
	}
}

// Helper methods for database operations will continue in the next part...
