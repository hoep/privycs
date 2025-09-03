package entities

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/google/uuid"
)

// TokenID represents a unique identifier for a token
type TokenID string

// TokenType represents the type of token
type TokenType string

const (
	TokenTypeAccess  TokenType = "access"
	TokenTypeRefresh TokenType = "refresh"
)

// TokenStatus represents the current status of a token
type TokenStatus string

const (
	TokenStatusActive  TokenStatus = "active"
	TokenStatusExpired TokenStatus = "expired"
	TokenStatusRevoked TokenStatus = "revoked"
	TokenStatusInvalid TokenStatus = "invalid"
)

// TokenClaims contains the claims embedded in a JWT token
type TokenClaims struct {
	UserID      string    `json:"user_id"`
	Email       string    `json:"email,omitempty"`
	Roles       []string  `json:"roles,omitempty"`
	Permissions []string  `json:"permissions,omitempty"`
	Nonce       string    `json:"nonce"`
	IssuedAt    time.Time `json:"iat"`
	ExpiresAt   time.Time `json:"exp"`
	NotBefore   time.Time `json:"nbf"`
	Issuer      string    `json:"iss"`
	Subject     string    `json:"sub"`
	Audience    string    `json:"aud"`
}

// Token represents a JWT token with additional metadata
type Token struct {
	// Core fields
	ID          TokenID     `json:"id"`
	Type        TokenType   `json:"type"`
	Status      TokenStatus `json:"status"`
	UserID      string      `json:"user_id"`
	SessionID   string      `json:"session_id,omitempty"`
	DeviceID    string      `json:"device_id,omitempty"`
	IPAddress   net.IP      `json:"ip_address,omitempty"`
	UserAgent   string      `json:"user_agent,omitempty"`
	Fingerprint string      `json:"fingerprint,omitempty"`

	// Token lifecycle
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Expiry    time.Time `json:"expiry"`
	NotBefore time.Time `json:"not_before"`
	LastUsed  time.Time `json:"last_used,omitempty"`

	// Revocation
	Revoked      bool       `json:"revoked"`
	RevokedAt    *time.Time `json:"revoked_at,omitempty"`
	RevokeReason string     `json:"revoke_reason,omitempty"`

	// Usage tracking
	UsageCount   int64 `json:"usage_count"`
	RefreshCount int   `json:"refresh_count"`

	// Claims
	Claims *TokenClaims `json:"claims"`

	// Internal fields
	mutex sync.RWMutex `json:"-"`
}

// NewToken creates a new token with the specified type, user ID, and duration
func NewToken(tokenType TokenType, userID string, duration time.Duration) (*Token, error) {
	if tokenType == "" {
		return nil, fmt.Errorf("token type cannot be empty")
	}

	if userID == "" {
		return nil, fmt.Errorf("user ID cannot be empty")
	}

	if duration <= 0 {
		return nil, fmt.Errorf("token duration cannot be zero")
	}

	// Validate duration for access tokens (max 24 hours)
	if tokenType == TokenTypeAccess && duration > 24*time.Hour {
		return nil, fmt.Errorf("access token duration cannot exceed 24 hours")
	}

	now := time.Now()
	tokenID := TokenID(uuid.New().String())

	// Generate a secure nonce for replay attack prevention
	nonce, err := generateNonce()
	if err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %w", err)
	}

	claims := &TokenClaims{
		UserID:      userID,
		Nonce:       nonce,
		IssuedAt:    now,
		ExpiresAt:   now.Add(duration),
		NotBefore:   now,
		Issuer:      "privycs-api-gateway",
		Subject:     userID,
		Audience:    "privycs",
		Roles:       make([]string, 0),
		Permissions: make([]string, 0),
	}

	token := &Token{
		ID:           tokenID,
		Type:         tokenType,
		Status:       TokenStatusActive,
		UserID:       userID,
		CreatedAt:    now,
		UpdatedAt:    now,
		Expiry:       now.Add(duration),
		NotBefore:    now,
		LastUsed:     now,
		Revoked:      false,
		UsageCount:   0,
		RefreshCount: 0,
		Claims:       claims,
	}

	return token, nil
}

// Validate checks if the token is valid
func (t *Token) Validate() error {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	now := time.Now()

	// Check if token is expired
	if now.After(t.Expiry) {
		t.Status = TokenStatusExpired
		return fmt.Errorf("token has expired")
	}

	// Check if token is not yet valid
	if now.Before(t.NotBefore) {
		return fmt.Errorf("token not yet valid")
	}

	// Check if token is revoked
	if t.Revoked {
		return fmt.Errorf("token has been revoked")
	}

	// Validate claims consistency
	if t.Claims.UserID != t.UserID {
		t.Status = TokenStatusInvalid
		return fmt.Errorf("token claims do not match token metadata")
	}

	// Check nonce for replay attack prevention
	if t.Claims.Nonce == "" {
		t.Status = TokenStatusInvalid
		return fmt.Errorf("nonce missing (replay attack prevention)")
	}

	return nil
}

// IsValid returns true if the token is valid
func (t *Token) IsValid() bool {
	return t.Validate() == nil
}

// IsExpired returns true if the token has expired
func (t *Token) IsExpired() bool {
	t.mutex.RLock()
	defer t.mutex.RUnlock()
	return time.Now().After(t.Expiry)
}

// Revoke marks the token as revoked with the specified reason
func (t *Token) Revoke(reason string) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	now := time.Now()
	t.Revoked = true
	t.RevokedAt = &now
	t.RevokeReason = reason
	t.Status = TokenStatusRevoked
	t.UpdatedAt = now
}

// Refresh creates a new access token from a refresh token
func (t *Token) Refresh(duration time.Duration) (*Token, error) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	if t.Type != TokenTypeRefresh {
		return nil, fmt.Errorf("only refresh tokens can be refreshed")
	}

	if !t.IsValid() {
		return nil, fmt.Errorf("cannot refresh invalid token")
	}

	// Check refresh count limit
	if t.RefreshCount >= 100 {
		return nil, fmt.Errorf("maximum refresh count exceeded")
	}

	// Create new access token
	newToken, err := NewToken(TokenTypeAccess, t.UserID, duration)
	if err != nil {
		return nil, fmt.Errorf("failed to create new token: %w", err)
	}

	// Copy context from refresh token
	newToken.SessionID = t.SessionID
	newToken.DeviceID = t.DeviceID
	newToken.IPAddress = t.IPAddress
	newToken.UserAgent = t.UserAgent
	newToken.Fingerprint = t.Fingerprint

	// Copy claims
	newToken.Claims.Email = t.Claims.Email
	newToken.Claims.Roles = make([]string, len(t.Claims.Roles))
	copy(newToken.Claims.Roles, t.Claims.Roles)
	newToken.Claims.Permissions = make([]string, len(t.Claims.Permissions))
	copy(newToken.Claims.Permissions, t.Claims.Permissions)

	// Update refresh count
	t.RefreshCount++
	t.UpdatedAt = time.Now()

	return newToken, nil
}

// RecordUsage updates the usage statistics for the token
func (t *Token) RecordUsage() {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	now := time.Now()
	t.UsageCount++
	t.LastUsed = now
	t.UpdatedAt = now
}

// AddRole adds a role to the token's claims
func (t *Token) AddRole(role string) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	if role == "" {
		return
	}

	// Check if role already exists
	for _, existingRole := range t.Claims.Roles {
		if existingRole == role {
			return
		}
	}

	t.Claims.Roles = append(t.Claims.Roles, role)
	t.UpdatedAt = time.Now()
}

// AddPermission adds a permission to the token's claims
func (t *Token) AddPermission(permission string) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	if permission == "" {
		return
	}

	// Check if permission already exists
	for _, existingPermission := range t.Claims.Permissions {
		if existingPermission == permission {
			return
		}
	}

	t.Claims.Permissions = append(t.Claims.Permissions, permission)
	t.UpdatedAt = time.Now()
}

// HasRole checks if the token has the specified role
func (t *Token) HasRole(role string) bool {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	for _, existingRole := range t.Claims.Roles {
		if existingRole == role {
			return true
		}
	}
	return false
}

// HasPermission checks if the token has the specified permission
func (t *Token) HasPermission(permission string) bool {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	for _, existingPermission := range t.Claims.Permissions {
		if existingPermission == permission {
			return true
		}
	}
	return false
}

// TokenStore manages token storage and indexing
type TokenStore struct {
	tokens    map[TokenID]*Token
	byUser    map[string][]TokenID
	bySession map[string][]TokenID
	nonces    map[string]bool
	mutex     sync.RWMutex
}

// NewTokenStore creates a new token store
func NewTokenStore() *TokenStore {
	return &TokenStore{
		tokens:    make(map[TokenID]*Token),
		byUser:    make(map[string][]TokenID),
		bySession: make(map[string][]TokenID),
		nonces:    make(map[string]bool),
	}
}

// Add adds a token to the store
func (ts *TokenStore) Add(token *Token) error {
	ts.mutex.Lock()
	defer ts.mutex.Unlock()

	// Validate token before adding
	if err := token.Validate(); err != nil {
		return fmt.Errorf("cannot add invalid token: %w", err)
	}

	// Check for duplicate nonce (replay attack prevention)
	if _, exists := ts.nonces[token.Claims.Nonce]; exists {
		return fmt.Errorf("duplicate nonce detected (possible replay attack)")
	}

	// Store token
	ts.tokens[token.ID] = token
	ts.nonces[token.Claims.Nonce] = true

	// Index by user
	ts.byUser[token.UserID] = append(ts.byUser[token.UserID], token.ID)

	// Index by session if present
	if token.SessionID != "" {
		ts.bySession[token.SessionID] = append(ts.bySession[token.SessionID], token.ID)
	}

	return nil
}

// Get retrieves a token by ID
func (ts *TokenStore) Get(tokenID TokenID) (*Token, error) {
	ts.mutex.RLock()
	defer ts.mutex.RUnlock()

	token, exists := ts.tokens[tokenID]
	if !exists {
		return nil, fmt.Errorf("token not found")
	}

	return token, nil
}

// RevokeByUser revokes all tokens for a specific user
func (ts *TokenStore) RevokeByUser(userID, reason string) int {
	ts.mutex.Lock()
	defer ts.mutex.Unlock()

	tokenIDs, exists := ts.byUser[userID]
	if !exists {
		return 0
	}

	revokedCount := 0
	for _, tokenID := range tokenIDs {
		if token, exists := ts.tokens[tokenID]; exists {
			token.Revoke(reason)
			revokedCount++
		}
	}

	return revokedCount
}

// CleanupExpired removes expired tokens from the store
func (ts *TokenStore) CleanupExpired() int {
	ts.mutex.Lock()
	defer ts.mutex.Unlock()

	now := time.Now()
	removedCount := 0

	for tokenID, token := range ts.tokens {
		if now.After(token.Expiry) {
			// Remove from main storage
			delete(ts.tokens, tokenID)
			delete(ts.nonces, token.Claims.Nonce)

			// Remove from user index
			userTokens := ts.byUser[token.UserID]
			for i, id := range userTokens {
				if id == tokenID {
					ts.byUser[token.UserID] = append(userTokens[:i], userTokens[i+1:]...)
					break
				}
			}

			// Remove from session index
			if token.SessionID != "" {
				sessionTokens := ts.bySession[token.SessionID]
				for i, id := range sessionTokens {
					if id == tokenID {
						ts.bySession[token.SessionID] = append(sessionTokens[:i], sessionTokens[i+1:]...)
						break
					}
				}
			}

			removedCount++
		}
	}

	return removedCount
}

// generateNonce generates a cryptographically secure random nonce
func generateNonce() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
