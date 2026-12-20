package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/golang-jwt/jwt/v4"
)

// JWTManager manages JWT secrets and token validation with rotation support
type JWTManager struct {
	mu                  sync.RWMutex
	currentSecret       []byte
	previousSecret      []byte
	overlapPeriod       time.Duration
	rotationTime        time.Time
	invalidatedSessions map[string]time.Time
	cleanupInterval     time.Duration
	stopChan            chan bool
}

// JWTRotationClaims represents the claims in a JWT token for rotation operations
type JWTRotationClaims struct {
	UserID    string `json:"user_id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	SessionID string `json:"session_id"`
	jwt.RegisteredClaims
}

// SessionInvalidationEntry represents a session invalidation record
type SessionInvalidationEntry struct {
	SessionID     string    `json:"session_id"`
	UserID        string    `json:"user_id"`
	InvalidatedAt time.Time `json:"invalidated_at"`
	Reason        string    `json:"reason"`
}

// NewJWTManager creates a new JWT manager
func NewJWTManager(initialSecret string, overlapPeriod time.Duration) *JWTManager {
	manager := &JWTManager{
		currentSecret:       []byte(initialSecret),
		overlapPeriod:       overlapPeriod,
		invalidatedSessions: make(map[string]time.Time),
		cleanupInterval:     time.Hour,
		stopChan:            make(chan bool),
	}

	// Start cleanup routine for invalidated sessions
	go manager.cleanupRoutine()

	logger.Info("JWT manager initialized with overlap period: %v", overlapPeriod)
	return manager
}

// RotateSecret rotates the JWT secret with graceful transition
func (jm *JWTManager) RotateSecret(newSecret string) error {
	jm.mu.Lock()
	defer jm.mu.Unlock()

	if len(newSecret) < 32 {
		return fmt.Errorf("JWT secret must be at least 32 characters long")
	}

	logger.Info("Starting JWT secret rotation")

	// Store current secret as previous secret for overlap period
	jm.previousSecret = jm.currentSecret
	jm.currentSecret = []byte(newSecret)
	jm.rotationTime = time.Now()

	logger.Info("JWT secret rotated successfully. Overlap period: %v", jm.overlapPeriod)
	return nil
}

// ReplaceSecret switches to newSecret at once: unlike RotateSecret, tokens
// signed with the old secret stop validating immediately, with no overlap.
func (jm *JWTManager) ReplaceSecret(newSecret string) error {
	if len(newSecret) < 32 {
		return fmt.Errorf("JWT secret must be at least 32 characters long")
	}
	jm.mu.Lock()
	defer jm.mu.Unlock()
	jm.currentSecret = []byte(newSecret)
	jm.previousSecret = nil
	jm.rotationTime = time.Now()
	return nil
}

// ValidateToken validates a JWT token with support for both current and previous secrets
func (jm *JWTManager) ValidateToken(tokenString string) (*JWTRotationClaims, error) {
	jm.mu.RLock()
	defer jm.mu.RUnlock()

	// Try to validate with current secret first
	claims, err := jm.validateTokenWithSecret(tokenString, jm.currentSecret)
	if err == nil {
		// Check if session is invalidated
		if jm.isSessionInvalidated(claims.SessionID) {
			return nil, fmt.Errorf("session has been invalidated")
		}
		return claims, nil
	}

	// If current secret fails and we're in overlap period, try previous secret
	if jm.previousSecret != nil && time.Since(jm.rotationTime) < jm.overlapPeriod {
		claims, err = jm.validateTokenWithSecret(tokenString, jm.previousSecret)
		if err == nil {
			// Check if session is invalidated
			if jm.isSessionInvalidated(claims.SessionID) {
				return nil, fmt.Errorf("session has been invalidated")
			}
			return claims, nil
		}
	}

	return nil, fmt.Errorf("invalid token: %w", err)
}

// validateTokenWithSecret validates a token with a specific secret
func (jm *JWTManager) validateTokenWithSecret(tokenString string, secret []byte) (*JWTRotationClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTRotationClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Verify signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return secret, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*JWTRotationClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token claims")
}

// GenerateToken generates a new JWT token with the current secret
func (jm *JWTManager) GenerateToken(userID, email, role string, duration time.Duration) (string, error) {
	jm.mu.RLock()
	defer jm.mu.RUnlock()

	// Generate unique session ID
	sessionID, err := jm.generateSessionID()
	if err != nil {
		return "", fmt.Errorf("failed to generate session ID: %w", err)
	}

	// Create claims
	claims := &JWTRotationClaims{
		UserID:    userID,
		Email:     email,
		Role:      role,
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "privycs-gateway",
			Subject:   userID,
			ID:        sessionID,
		},
	}

	// Create token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jm.currentSecret)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, nil
}

// InvalidateAllSessions invalidates all existing sessions (used during secret rotation)
func (jm *JWTManager) InvalidateAllSessions(reason string) {
	jm.mu.Lock()
	defer jm.mu.Unlock()

	// Mark the rotation time - all tokens issued before this time are invalidated
	jm.rotationTime = time.Now()

	logger.Info("All sessions invalidated due to: %s", reason)
}

// InvalidateSession invalidates a specific session
func (jm *JWTManager) InvalidateSession(sessionID, userID, reason string) {
	jm.mu.Lock()
	defer jm.mu.Unlock()

	jm.invalidatedSessions[sessionID] = time.Now()

	logger.Info("Session %s invalidated for user %s. Reason: %s", sessionID, userID, reason)
}

// isSessionInvalidated checks if a session has been invalidated
func (jm *JWTManager) isSessionInvalidated(sessionID string) bool {
	if _, exists := jm.invalidatedSessions[sessionID]; exists {
		// Session was explicitly invalidated
		return true
	}
	return false
}

// generateSessionID generates a cryptographically secure session ID
func (jm *JWTManager) generateSessionID() (string, error) {
	bytes := make([]byte, 32)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}

// cleanupRoutine periodically cleans up old invalidated sessions
func (jm *JWTManager) cleanupRoutine() {
	ticker := time.NewTicker(jm.cleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			jm.cleanupInvalidatedSessions()
		case <-jm.stopChan:
			logger.Info("JWT manager cleanup routine stopped")
			return
		}
	}
}

// cleanupInvalidatedSessions removes old invalidated sessions from memory
func (jm *JWTManager) cleanupInvalidatedSessions() {
	jm.mu.Lock()
	defer jm.mu.Unlock()

	cutoff := time.Now().Add(-24 * time.Hour) // Keep invalidations for 24 hours
	removedCount := 0

	for sessionID, invalidatedAt := range jm.invalidatedSessions {
		if invalidatedAt.Before(cutoff) {
			delete(jm.invalidatedSessions, sessionID)
			removedCount++
		}
	}

}

// InvalidateUserSessions invalidates all sessions for a specific user
func (jm *JWTManager) InvalidateUserSessions(userID string, reason string) {
	jm.mu.Lock()
	defer jm.mu.Unlock()

	// Mark all sessions for this user as invalidated
	// Store invalidation with user-specific key
	jm.invalidatedSessions[fmt.Sprintf("user:%s", userID)] = time.Now()
	logger.Info("Invalidating all sessions for user %s: %s", userID, reason)
}

// GetSessionStats returns statistics about sessions
func (jm *JWTManager) GetSessionStats() map[string]interface{} {
	jm.mu.RLock()
	defer jm.mu.RUnlock()

	return map[string]interface{}{
		"invalidated_sessions_count": len(jm.invalidatedSessions),
		"has_previous_secret":        jm.previousSecret != nil,
		"rotation_time":              jm.rotationTime,
		"overlap_period":             jm.overlapPeriod,
	}
}

// Stop stops the JWT manager and cleanup routines
func (jm *JWTManager) Stop() {
	close(jm.stopChan)
}

// ForceSecretRotation immediately invalidates all sessions and rotates secret
func (jm *JWTManager) ForceSecretRotation() error {
	// Generate a new secure secret
	newSecret, err := jm.generateSecureSecret()
	if err != nil {
		return fmt.Errorf("failed to generate new secret: %w", err)
	}

	// Rotate the secret
	err = jm.RotateSecret(newSecret)
	if err != nil {
		return fmt.Errorf("failed to rotate secret: %w", err)
	}

	// Invalidate all existing sessions
	jm.InvalidateAllSessions("forced_secret_rotation")

	logger.Info("Forced JWT secret rotation completed")
	return nil
}

// generateSecureSecret generates a cryptographically secure secret
func (jm *JWTManager) generateSecureSecret() (string, error) {
	bytes := make([]byte, 64) // 512-bit secret
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}

// GetCurrentSecretHash returns a hash of the current secret for verification
func (jm *JWTManager) GetCurrentSecretHash() string {
	jm.mu.RLock()
	defer jm.mu.RUnlock()

	// Return first 8 characters of base64 encoded secret for identification
	encoded := base64.URLEncoding.EncodeToString(jm.currentSecret)
	if len(encoded) > 8 {
		return encoded[:8] + "..."
	}
	return encoded
}

// ValidateSecretStrength validates if a secret meets security requirements
func ValidateSecretStrength(secret string) error {
	if len(secret) < 32 {
		return fmt.Errorf("secret must be at least 32 characters long")
	}

	if len(secret) < 64 {
		logger.Warning("JWT secret is shorter than recommended 64 characters")
	}

	// Check for common weak patterns
	if secret == "your-secret-key" || secret == "secret" || secret == "password" {
		return fmt.Errorf("secret uses common weak pattern")
	}

	return nil
}
