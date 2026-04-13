package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"time"

	"github.com/google/uuid"
)

// CreateOAuthState creates a new OAuth state for CSRF protection
func (s *OAuthProviderService) CreateOAuthState(providerID, originalURL, userAgent, ipAddress string) (*OAuthState, error) {
	// Generate secure random state token
	stateBytes := make([]byte, 32)
	if _, err := rand.Read(stateBytes); err != nil {
		return nil, fmt.Errorf("failed to generate state token: %w", err)
	}

	state := &OAuthState{
		ID:          uuid.New().String(),
		StateToken:  base64.URLEncoding.EncodeToString(stateBytes),
		ProviderID:  providerID,
		OriginalURL: originalURL,
		UserAgent:   userAgent,
		IPAddress:   ipAddress,
		CreatedAt:   time.Now(),
		ExpiresAt:   time.Now().Add(s.config.StateExpiry),
	}

	// Generate PKCE parameters if provider supports it
	provider, err := s.GetProvider(providerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get provider: %w", err)
	}

	if provider.PKCEEnabled {
		// Generate code verifier (43-128 characters)
		verifierBytes := make([]byte, 32)
		if _, err := rand.Read(verifierBytes); err != nil {
			return nil, fmt.Errorf("failed to generate code verifier: %w", err)
		}
		state.CodeVerifier = base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(verifierBytes)

		// Generate code challenge (SHA256 of verifier)
		hash := sha256.Sum256([]byte(state.CodeVerifier))
		state.CodeChallenge = base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(hash[:])
		state.CodeChallengeMethod = "S256"
	}

	// Store state in database
	db := s.connectionPool.GetDB()
	query := `
		INSERT INTO oauth_states (
			id, state_token, provider_id, code_verifier, code_challenge,
			code_challenge_method, original_url, user_agent, ip_address,
			created_at, expires_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	_, err = db.ExecContext(context.Background(), query,
		state.ID, state.StateToken, state.ProviderID, state.CodeVerifier,
		state.CodeChallenge, state.CodeChallengeMethod, state.OriginalURL,
		state.UserAgent, state.IPAddress, state.CreatedAt, state.ExpiresAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to store OAuth state: %w", err)
	}

	return state, nil
}

// ValidateAndConsumeOAuthState validates and consumes an OAuth state
func (s *OAuthProviderService) ValidateAndConsumeOAuthState(stateToken, userAgent, ipAddress string) (*OAuthState, error) {
	db := s.connectionPool.GetDB()

	// Get and validate state
	query := `
		SELECT id, state_token, provider_id, code_verifier, code_challenge,
		       code_challenge_method, original_url, user_agent, ip_address,
		       created_at, expires_at, used_at
		FROM oauth_states
		WHERE state_token = $1
	`

	var state OAuthState
	var usedAt sql.NullTime

	err := db.QueryRowContext(context.Background(), query, stateToken).Scan(
		&state.ID, &state.StateToken, &state.ProviderID, &state.CodeVerifier,
		&state.CodeChallenge, &state.CodeChallengeMethod, &state.OriginalURL,
		&state.UserAgent, &state.IPAddress, &state.CreatedAt, &state.ExpiresAt, &usedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("invalid OAuth state token")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to validate OAuth state: %w", err)
	}

	// Check if already used
	if usedAt.Valid {
		return nil, fmt.Errorf("OAuth state token already used")
	}

	// Check expiration
	if time.Now().After(state.ExpiresAt) {
		return nil, fmt.Errorf("OAuth state token expired")
	}

	// Security checks (optional, can be made configurable)
	if state.UserAgent != userAgent {
		logger.Warning("OAuth state user agent mismatch for state %s", state.ID)
	}
	if state.IPAddress != ipAddress {
		logger.Warning("OAuth state IP address mismatch for state %s", state.ID)
	}

	// Mark state as used
	_, err = db.ExecContext(context.Background(), "UPDATE oauth_states SET used_at = $1 WHERE id = $2", time.Now(), state.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to mark OAuth state as used: %w", err)
	}

	return &state, nil
}

// CleanupExpiredStates removes expired OAuth states
func (s *OAuthProviderService) CleanupExpiredStates() (int, error) {
	db := s.connectionPool.GetDB()

	result, err := db.ExecContext(context.Background(), "DELETE FROM oauth_states WHERE expires_at < NOW() AND used_at IS NULL")
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup expired OAuth states: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected > 0 {
		logger.Info("Cleaned up %d expired OAuth states", rowsAffected)
	}

	return int(rowsAffected), nil
}
