package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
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
	err = repository.NewOAuthStateSQL(s.connectionPool.GetDB()).InsertOAuthState(context.Background(),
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
	stateRepo := repository.NewOAuthStateSQL(s.connectionPool.GetDB())

	var state OAuthState
	var usedAt sql.NullTime

	err := stateRepo.GetOAuthStateByTokenRow(context.Background(), stateToken).Scan(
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
	err = stateRepo.MarkOAuthStateUsed(context.Background(), time.Now(), state.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to mark OAuth state as used: %w", err)
	}

	return &state, nil
}

// CleanupExpiredStates removes expired OAuth states
func (s *OAuthProviderService) CleanupExpiredStates() (int, error) {
	result, err := repository.NewOAuthStateSQL(s.connectionPool.GetDB()).DeleteExpiredOAuthStates(context.Background())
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
