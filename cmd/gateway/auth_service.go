package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

// AuthService handles all authentication operations
type AuthService struct {
	getDB        func() *sql.DB // Function to get database connection from pool
	jwtSecret    []byte
	config       *AuthConfig
	ldapAuthFunc func(email, password string) error // Optional LDAP authentication callback
	// secretMu guards jwtSecret and config.JWTSecret: a rotation replaces them
	// while requests sign and check tokens.
	secretMu sync.RWMutex
	// onAuthEvent is told every authentication event before it is stored.
	onAuthEvent func(ctx context.Context, event authEvent)
}

// signingKey returns the secret login tokens are signed and checked with.
func (as *AuthService) signingKey() []byte {
	as.secretMu.RLock()
	defer as.secretMu.RUnlock()
	return []byte(as.config.JWTSecret)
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

	// sessionRefreshToken renews the session an SSO sign-in has just created.
	sessionRefreshToken string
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
	Locked           bool     `json:"locked,omitempty"` // true when the failure is an account lockout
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
		logger.Error("bcrypt hash generation failed: %v", err)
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
		mins := int(time.Until(*user.LockedUntil).Round(time.Minute).Minutes())
		msg := "Account temporarily locked due to too many failed login attempts. Please try again shortly."
		if mins >= 1 {
			msg = fmt.Sprintf("Account temporarily locked due to too many failed login attempts. Try again in about %d minute(s).", mins)
		}
		as.LogAuthEvent(ctx, user.ID, user.Email, "failed_login", ipAddress, userAgent, false, "Account locked")
		return &LoginResponse{
			Success: false,
			Locked:  true,
			Message: msg,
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

	// Authentication -- check each configured method in turn (LDAP bind, then a
	// local bcrypt password). A failed login counts toward the lockout counter
	// ONLY when it is a genuine wrong-password; an LDAP outage or account-state
	// error (server down, TLS, disabled, expired, must-change) must NOT lock the
	// account, otherwise a directory hiccup would lock out every LDAP user at once.
	authenticated := false
	var ldapErr error
	hasLocalPassword := strings.TrimSpace(user.PasswordHash) != ""
	localPasswordWrong := false

	// Method 1: LDAP bind (LDAP-sourced users with the callback wired).
	if user.LDAPSource && as.ldapAuthFunc != nil {
		if ldapErr = as.ldapAuthFunc(req.Email, req.Password); ldapErr == nil {
			authenticated = true
		} else {
			// Previously discarded -- surfacing it distinguishes a wrong password
			// from a disabled/expired/must-change account or a TLS/connect failure.
			logger.Warning("LDAP authentication failed for %s: %v", req.Email, ldapErr)
		}
	}

	// Method 2: local bcrypt password -- only when a hash actually exists.
	// Running bcrypt against an empty hash can only fail and would needlessly
	// burn a lockout attempt against an LDAP-only user whose bind just failed.
	if !authenticated && hasLocalPassword {
		if err := as.VerifyPassword(user.PasswordHash, req.Password); err == nil {
			authenticated = true
		} else {
			localPasswordWrong = true
		}
	}

	if !authenticated {
		// Only genuine credential rejections increment the lockout counter.
		ldapBadCredentials := ldapErr != nil && errors.Is(ldapErr, errLDAPInvalidCredentials)
		countAttempt := localPasswordWrong || ldapBadCredentials || (!user.LDAPSource && !hasLocalPassword)

		if countAttempt {
			if incErr := as.IncrementFailedAttempts(ctx, user.ID); incErr != nil {
				logger.Warning("Failed to increment failed attempts for user %s: %v", user.ID, incErr)
			}
		} else if user.LDAPSource && ldapErr != nil {
			logger.Warning("LDAP non-credential failure for %s (not counted toward lockout): %v", req.Email, ldapErr)
		}

		// Record the real reason in the audit trail; the user-facing message
		// stays generic for security.
		failReason := "Invalid credentials"
		if user.LDAPSource && ldapErr != nil {
			failReason = fmt.Sprintf("LDAP auth failed: %v", ldapErr)
		} else if !hasLocalPassword && !user.LDAPSource {
			failReason = "No password or LDAP authentication method available"
		}
		as.LogAuthEvent(ctx, user.ID, user.Email, "failed_login", ipAddress, userAgent, false, failReason)
		return &LoginResponse{
			Success: false,
			Message: "Invalid credentials",
		}, nil
	}

	// Authenticated via some method -- clear the failure counter.
	if err := as.ResetFailedAttempts(ctx, user.ID); err != nil {
		logger.Warning("Failed to reset failed attempts for user %s: %v", user.ID, err)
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
		logger.Warning("Failed to update last login time: %v", err)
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

	sessionTimeoutMinutes := as.sessionTimeoutMinutes(ctx, user.ID, user.Role)

	// Use user's session timeout for token expiry
	tokenExpiry := time.Duration(sessionTimeoutMinutes) * time.Minute
	if sessionTimeoutMinutes == sessionTimeoutNever {
		tokenExpiry = as.config.TokenExpiry // the open console renews it
	}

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
	tokenString, err := token.SignedString(as.signingKey())
	if err != nil {
		logger.Error("JWT token signing failed: %v", err)
		return "", "", "", err
	}

	// Generate refresh token
	refreshToken, err := as.GenerateSecureToken(32)
	if err != nil {
		return "", "", "", err
	}

	// Store session in database
	err = as.CreateSession(ctx, user.ID, tokenString, refreshToken, ipAddress, userAgent, tokenExpiry)
	if err != nil {
		logger.Error("Failed to create session in database: %v", err)
		return "", "", "", err
	}

	// Update last login time and increment login count
	err = as.UpdateLastLogin(ctx, user.ID)
	if err != nil {
		logger.Warning("Failed to update last login for user %s: %v", user.ID, err)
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
	return token.SignedString(as.signingKey())
}

// ValidateToken validates and parses a JWT token
func (as *AuthService) ValidateToken(ctx context.Context, tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		// CRITICAL FIX: Always use current config secret, not stale jwtSecret field
		return as.signingKey(), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		// Validate session if this is a full-session token (intermediate/MFA
		// tokens carry no SessionID and skip this check). The session is keyed
		// in user_sessions by session_token (the JWT string) -- see CreateSession,
		// which persists the token, not the vestigial random SessionID claim. So
		// look the session up by the token itself, consistent with how
		// RefreshSession/RevokeSession key sessions (id::text OR session_token).
		if claims.SessionID != "" {
			if !as.IsSessionValid(ctx, tokenString) {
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

	// Update password in database. Reuses UserSQL.UpdatePasswordHash; its NOW()
	// is identical to this site's CURRENT_TIMESTAMP in PostgreSQL.
	if err := repository.NewUserSQL(as.getDB()).UpdatePasswordHash(ctx, hashedPassword, userID); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	// Revoke all existing sessions for this user (force re-login)
	if err := as.RevokeAllUserSessions(ctx, userID); err != nil {
		logger.Error("Failed to revoke sessions after password change for user %s: %v", userID, err)
	}

	as.LogAuthEvent(ctx, userID, user.Email, "password_change", ipAddress, userAgent, true, "Password changed successfully")
	return nil
}

// Logout revokes a user's session
func (as *AuthService) Logout(ctx context.Context, sessionID, userID, email, ipAddress, userAgent string) error {
	// Revoke the session. Reuses AuthSQL.RevokeSession; its WHERE clause matches
	// the same two columns (the OR operands are commutative).
	if err := repository.NewAuthSQL(as.getDB()).RevokeSession(ctx, sessionID); err != nil {
		return fmt.Errorf("failed to revoke session: %w", err)
	}

	as.LogAuthEvent(ctx, userID, email, "logout", ipAddress, userAgent, true, "User logged out")
	return nil
}

// sessionTimeoutNever is the stored session timeout of a user who chose never
// to be signed out for inactivity.
const sessionTimeoutNever = 0

// sessionTimeoutMinutes returns after how many minutes without activity the user
// is signed out: what they chose (0: never), else the default of their role.
func (as *AuthService) sessionTimeoutMinutes(ctx context.Context, userID, role string) int {
	var chosen sql.NullInt32
	var isCustom sql.NullBool
	fallback := int(getSessionTimeoutForRole(role))
	repo := repository.NewAuthSQL(as.getDB())
	err := repo.GetSessionTimeoutWithCustomRow(ctx, userID).Scan(&chosen, &isCustom)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if err := repo.SetUserSettingsTimeoutCustom(ctx, userID, fallback); err != nil {
			logger.Warning("Failed to create default settings for user %s: %v", userID, err)
		}
	case err != nil:
		logger.Error("Failed to get session timeout for user %s: %v", userID, err)
	case chosen.Valid && isCustom.Bool:
		return int(chosen.Int32)
	}
	// Not chosen: whatever an earlier default left in the row does not count.
	return fallback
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
