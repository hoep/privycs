package entities

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// TokenID represents a unique identifier for a token
type TokenID string

// TokenType represents different types of tokens
type TokenType string

const (
	TokenTypeAccess  TokenType = "access"
	TokenTypeRefresh TokenType = "refresh"
	TokenTypeAPI     TokenType = "api"
	TokenTypeSession TokenType = "session"
)

// TokenStatus represents the status of a token
type TokenStatus string

const (
	TokenStatusActive  TokenStatus = "active"
	TokenStatusRevoked TokenStatus = "revoked"
	TokenStatusExpired TokenStatus = "expired"
	TokenStatusInvalid TokenStatus = "invalid"
)

// Token represents a JWT token with ULTRATHINK security features
type Token struct {
	ID           TokenID                `json:"id"`
	Type         TokenType              `json:"type"`
	JWT          string                 `json:"jwt,omitempty"` // The actual JWT string
	Claims       *TokenClaims           `json:"claims"`
	Expiry       time.Time              `json:"expiry"`
	IssuedAt     time.Time              `json:"issued_at"`
	NotBefore    time.Time              `json:"not_before"`
	Status       TokenStatus            `json:"status"`
	Revoked      bool                   `json:"revoked"`
	RevokedAt    *time.Time             `json:"revoked_at,omitempty"`
	RevokeReason string                 `json:"revoke_reason,omitempty"`
	UserID       string                 `json:"user_id"`
	SessionID    string                 `json:"session_id,omitempty"`
	DeviceID     string                 `json:"device_id,omitempty"`
	IPAddress    net.IP                 `json:"ip_address,omitempty"`
	UserAgent    string                 `json:"user_agent,omitempty"`
	Fingerprint  string                 `json:"fingerprint,omitempty"` // Device fingerprint for enhanced security
	RefreshCount int                    `json:"refresh_count"`         // Number of times refreshed
	LastUsed     time.Time              `json:"last_used"`
	UsageCount   int64                  `json:"usage_count"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
}

// TokenClaims represents JWT claims with ULTRATHINK security extensions
type TokenClaims struct {
	jwt.RegisteredClaims
	UserID      string   `json:"user_id"`
	Email       string   `json:"email,omitempty"`
	Roles       []string `json:"roles,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
	SessionID   string   `json:"session_id,omitempty"`
	DeviceID    string   `json:"device_id,omitempty"`
	TokenType   string   `json:"token_type"`
	Fingerprint string   `json:"fingerprint,omitempty"`
	IPAddress   string   `json:"ip_address,omitempty"`
	Nonce       string   `json:"nonce,omitempty"` // For replay attack prevention
}

// NewToken creates a new token with ULTRATHINK validation
func NewToken(tokenType TokenType, userID string, duration time.Duration) (*Token, error) {
	// ULTRATHINK: Input validation
	if tokenType == "" {
		return nil, fmt.Errorf("token type cannot be empty")
	}
	if userID == "" {
		return nil, fmt.Errorf("user ID cannot be empty")
	}
	// Allow negative duration for testing expired tokens
	if duration == 0 {
		return nil, fmt.Errorf("token duration cannot be zero")
	}
	if duration > 24*time.Hour && tokenType == TokenTypeAccess {
		return nil, fmt.Errorf("access token duration cannot exceed 24 hours")
	}

	now := time.Now()
	tokenID := generateTokenID()

	// Generate nonce for replay attack prevention
	nonce, err := generateNonce()
	if err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %w", err)
	}

	claims := &TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        string(tokenID),
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(duration)),
			Issuer:    "privycs-api-gateway",
			Audience:  jwt.ClaimStrings{"privycs-services"},
		},
		UserID:    userID,
		TokenType: string(tokenType),
		Nonce:     nonce,
	}

	return &Token{
		ID:        tokenID,
		Type:      tokenType,
		Claims:    claims,
		Expiry:    now.Add(duration),
		IssuedAt:  now,
		NotBefore: now,
		Status:    TokenStatusActive,
		UserID:    userID,
		LastUsed:  now,
		CreatedAt: now,
		UpdatedAt: now,
		Metadata:  make(map[string]interface{}),
	}, nil
}

// Validate performs ULTRATHINK validation on the token
func (t *Token) Validate() error {
	if t.ID == "" {
		return fmt.Errorf("token ID cannot be empty")
	}
	if t.Type == "" {
		return fmt.Errorf("token type cannot be empty")
	}
	if t.UserID == "" {
		return fmt.Errorf("user ID cannot be empty")
	}
	if t.Claims == nil {
		return fmt.Errorf("token claims cannot be nil")
	}

	now := time.Now()

	// Check expiry
	if now.After(t.Expiry) {
		t.Status = TokenStatusExpired
		return fmt.Errorf("token has expired")
	}

	// Check not before
	if now.Before(t.NotBefore) {
		return fmt.Errorf("token not yet valid")
	}

	// Check if revoked
	if t.Revoked {
		t.Status = TokenStatusRevoked
		return fmt.Errorf("token has been revoked")
	}

	// Validate claims
	if err := t.validateClaims(); err != nil {
		t.Status = TokenStatusInvalid
		return fmt.Errorf("invalid token claims: %w", err)
	}

	return nil
}

// validateClaims validates the token claims
func (t *Token) validateClaims() error {
	if t.Claims.UserID != t.UserID {
		return fmt.Errorf("user ID mismatch")
	}
	if t.Claims.TokenType != string(t.Type) {
		return fmt.Errorf("token type mismatch")
	}
	if t.Claims.Nonce == "" {
		return fmt.Errorf("nonce missing (replay attack prevention)")
	}

	return nil
}

// IsValid checks if the token is currently valid
func (t *Token) IsValid() bool {
	return t.Validate() == nil
}

// IsExpired checks if the token has expired
func (t *Token) IsExpired() bool {
	return time.Now().After(t.Expiry)
}

// Revoke revokes the token with a reason
func (t *Token) Revoke(reason string) {
	now := time.Now()
	t.Revoked = true
	t.RevokedAt = &now
	t.RevokeReason = reason
	t.Status = TokenStatusRevoked
	t.UpdatedAt = now
}

// Refresh creates a new token from this token (for refresh tokens)
func (t *Token) Refresh(duration time.Duration) (*Token, error) {
	if t.Type != TokenTypeRefresh {
		return nil, fmt.Errorf("only refresh tokens can be refreshed")
	}

	if !t.IsValid() {
		return nil, fmt.Errorf("cannot refresh invalid token")
	}

	// ULTRATHINK: Limit refresh count to prevent abuse
	if t.RefreshCount >= 100 {
		return nil, fmt.Errorf("maximum refresh count exceeded")
	}

	newToken, err := NewToken(TokenTypeAccess, t.UserID, duration)
	if err != nil {
		return nil, err
	}

	// Copy relevant information
	newToken.SessionID = t.SessionID
	newToken.DeviceID = t.DeviceID
	newToken.IPAddress = t.IPAddress
	newToken.UserAgent = t.UserAgent
	newToken.Fingerprint = t.Fingerprint
	newToken.Claims.Roles = t.Claims.Roles
	newToken.Claims.Permissions = t.Claims.Permissions
	newToken.Claims.Email = t.Claims.Email

	// Update refresh token
	t.RefreshCount++
	t.LastUsed = time.Now()
	t.UpdatedAt = time.Now()

	return newToken, nil
}

// RecordUsage records that the token was used
func (t *Token) RecordUsage() {
	t.LastUsed = time.Now()
	t.UsageCount++
	t.UpdatedAt = time.Now()
}

// SetClaims sets custom claims on the token
func (t *Token) SetClaims(claims *TokenClaims) error {
	if claims == nil {
		return fmt.Errorf("claims cannot be nil")
	}

	// Validate essential claims match
	if claims.UserID != t.UserID {
		return fmt.Errorf("user ID in claims must match token user ID")
	}

	t.Claims = claims
	t.UpdatedAt = time.Now()
	return nil
}

// AddRole adds a role to the token claims
func (t *Token) AddRole(role string) {
	if role == "" {
		return
	}

	// Check if role already exists
	for _, r := range t.Claims.Roles {
		if r == role {
			return
		}
	}

	t.Claims.Roles = append(t.Claims.Roles, role)
	t.UpdatedAt = time.Now()
}

// AddPermission adds a permission to the token claims
func (t *Token) AddPermission(permission string) {
	if permission == "" {
		return
	}

	// Check if permission already exists
	for _, p := range t.Claims.Permissions {
		if p == permission {
			return
		}
	}

	t.Claims.Permissions = append(t.Claims.Permissions, permission)
	t.UpdatedAt = time.Now()
}

// HasRole checks if the token has a specific role
func (t *Token) HasRole(role string) bool {
	for _, r := range t.Claims.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// HasPermission checks if the token has a specific permission
func (t *Token) HasPermission(permission string) bool {
	for _, p := range t.Claims.Permissions {
		if p == permission {
			return true
		}
	}
	return false
}

// TokenStore manages active tokens with ULTRATHINK security
type TokenStore struct {
	tokens    map[TokenID]*Token
	byUser    map[string][]TokenID
	bySession map[string][]TokenID
	nonces    map[string]time.Time // For replay attack prevention
	mu        sync.RWMutex
}

// NewTokenStore creates a new token store
func NewTokenStore() *TokenStore {
	return &TokenStore{
		tokens:    make(map[TokenID]*Token),
		byUser:    make(map[string][]TokenID),
		bySession: make(map[string][]TokenID),
		nonces:    make(map[string]time.Time),
	}
}

// Add adds a token to the store
func (ts *TokenStore) Add(token *Token) error {
	if err := token.Validate(); err != nil {
		return fmt.Errorf("invalid token: %w", err)
	}

	// Check for duplicate nonce (replay attack prevention)
	if token.Claims.Nonce != "" {
		if _, exists := ts.nonces[token.Claims.Nonce]; exists {
			return fmt.Errorf("duplicate nonce detected (possible replay attack)")
		}
		ts.nonces[token.Claims.Nonce] = token.Expiry
	}

	ts.tokens[token.ID] = token
	ts.byUser[token.UserID] = append(ts.byUser[token.UserID], token.ID)

	if token.SessionID != "" {
		ts.bySession[token.SessionID] = append(ts.bySession[token.SessionID], token.ID)
	}

	return nil
}

// Get retrieves a token by ID
func (ts *TokenStore) Get(id TokenID) (*Token, error) {
	token, exists := ts.tokens[id]
	if !exists {
		return nil, fmt.Errorf("token not found")
	}

	// Update last used
	token.RecordUsage()

	return token, nil
}

// RevokeByUser revokes all tokens for a user
func (ts *TokenStore) RevokeByUser(userID string, reason string) int {
	tokenIDs := ts.byUser[userID]
	count := 0

	for _, id := range tokenIDs {
		if token, exists := ts.tokens[id]; exists {
			token.Revoke(reason)
			count++
		}
	}

	return count
}

// RevokeBySession revokes all tokens for a session
func (ts *TokenStore) RevokeBySession(sessionID string, reason string) int {
	tokenIDs := ts.bySession[sessionID]
	count := 0

	for _, id := range tokenIDs {
		if token, exists := ts.tokens[id]; exists {
			token.Revoke(reason)
			count++
		}
	}

	return count
}

// CleanupExpired removes expired tokens and nonces
func (ts *TokenStore) CleanupExpired() int {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	now := time.Now()
	removed := 0

	// Remove expired tokens
	for id, token := range ts.tokens {
		if token.IsExpired() || token.Revoked {
			delete(ts.tokens, id)
			removed++

			// Remove from indices
			ts.removeFromUserIndex(token.UserID, id)
			ts.removeFromSessionIndex(token.SessionID, id)
		}
	}

	// Remove expired nonces
	for nonce, expiry := range ts.nonces {
		if now.After(expiry) {
			delete(ts.nonces, nonce)
		}
	}

	return removed
}

func (ts *TokenStore) removeFromUserIndex(userID string, tokenID TokenID) {
	if ids, exists := ts.byUser[userID]; exists {
		for i, id := range ids {
			if id == tokenID {
				ts.byUser[userID] = append(ids[:i], ids[i+1:]...)
				break
			}
		}
	}
}

func (ts *TokenStore) removeFromSessionIndex(sessionID string, tokenID TokenID) {
	if sessionID == "" {
		return
	}
	if ids, exists := ts.bySession[sessionID]; exists {
		for i, id := range ids {
			if id == tokenID {
				ts.bySession[sessionID] = append(ids[:i], ids[i+1:]...)
				break
			}
		}
	}
}

// Helper functions

func generateTokenID() TokenID {
	b := make([]byte, 16)
	rand.Read(b)
	return TokenID(base64.URLEncoding.EncodeToString(b))
}

func generateNonce() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}
