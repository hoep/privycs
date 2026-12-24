package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/lib/pq"
)

// APIKey represents an API key record in the database
type APIKey struct {
	ID           string     `json:"id"`
	UserID       string     `json:"user_id,omitempty"`
	UserEmail    string     `json:"user_email,omitempty"`
	Name         string     `json:"name"`
	KeyPrefix    string     `json:"key_prefix"`
	Scopes       []string   `json:"scopes"`
	LastUsedAt   *time.Time `json:"last_used_at"`
	RequestCount int        `json:"request_count"`
	ExpiresAt    *time.Time `json:"expires_at"`
	RevokedAt    *time.Time `json:"revoked_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// APIKeyCreateRequest represents a request to create a new API key
type APIKeyCreateRequest struct {
	Name          string   `json:"name"`
	Scopes        []string `json:"scopes"`
	ExpiresInDays *int     `json:"expires_in_days"`
	UserID        string   `json:"user_id,omitempty"` // Admin only: create key for another user
}

// APIKeyCreateResponse includes the full key (only returned on creation)
type APIKeyCreateResponse struct {
	Success   bool       `json:"success"`
	Key       string     `json:"key"`
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Prefix    string     `json:"prefix"`
	Scopes    []string   `json:"scopes"`
	ExpiresAt *time.Time `json:"expires_at"`
}

// generateAPIKey generates a new API key with prefix, plaintext key, and hash
func generateAPIKey() (plaintext string, prefix string, hash string, err error) {
	// Generate 16 random bytes -> 32 hex chars
	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", "", "", fmt.Errorf("failed to generate random bytes: %w", err)
	}

	// Build plaintext key: pvcs_ + 32 hex chars
	plaintext = "pvcs_" + hex.EncodeToString(randomBytes)

	// Prefix: first 8 chars for identification display
	prefix = plaintext[:8]

	// Hash: SHA-256 of full key
	hashBytes := sha256.Sum256([]byte(plaintext))
	hash = hex.EncodeToString(hashBytes[:])

	return plaintext, prefix, hash, nil
}

// hashAPIKey computes the SHA-256 hash of a given API key string
func hashAPIKey(key string) string {
	hashBytes := sha256.Sum256([]byte(key))
	return hex.EncodeToString(hashBytes[:])
}

// validateAPIKey validates an API key and returns user information
// It checks the key is not revoked and not expired, updates usage stats
func validateAPIKey(ctx context.Context, db *sql.DB, key string) (userID string, email string, role string, scopes []string, err error) {
	keyHash := hashAPIKey(key)

	apiKeyRepo := repository.NewAPIKeySQL(db)
	var keyID string
	err = apiKeyRepo.ValidateAPIKeyByHashRow(ctx, keyHash).Scan(&keyID, &userID, pq.Array(&scopes), &email, &role)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", "", "", nil, fmt.Errorf("invalid or expired API key")
		}
		return "", "", "", nil, fmt.Errorf("failed to validate API key: %w", err)
	}

	// Update last_used_at and increment request_count asynchronously
	// The request context ends with the response; the update must outlive it.
	usageCtx := context.WithoutCancel(ctx)
	go func() {
		usageCtx, cancel := context.WithTimeout(usageCtx, 10*time.Second)
		defer cancel()
		if updateErr := apiKeyRepo.UpdateAPIKeyUsage(usageCtx, keyID); updateErr != nil {
			logger.Info("[APIKeys] Failed to update usage stats for key %s: %v", keyID, updateErr)
		}
	}()

	return userID, email, role, scopes, nil
}

// createAPIKey stores a new API key record in the database
func createAPIKey(ctx context.Context, db *sql.DB, userID string, name string, prefix string, keyHash string, scopes []string, expiresAt *time.Time) (*APIKey, error) {
	apiKey := &APIKey{}
	err := repository.NewAPIKeySQL(db).
		InsertAPIKeyRow(ctx, userID, name, prefix, keyHash, pq.Array(scopes), expiresAt).Scan(
		&apiKey.ID,
		&apiKey.UserID,
		&apiKey.Name,
		&apiKey.KeyPrefix,
		pq.Array(&apiKey.Scopes),
		&apiKey.ExpiresAt,
		&apiKey.CreatedAt,
		&apiKey.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create API key: %w", err)
	}

	return apiKey, nil
}

// listAPIKeysByUser returns all non-deleted API keys for a user (never returns hash)
func listAPIKeysByUser(ctx context.Context, db *sql.DB, userID string) ([]*APIKey, error) {
	rows, err := repository.NewAPIKeySQL(db).ListUserAPIKeysRows(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list API keys: %w", err)
	}
	defer rows.Close()

	var keys []*APIKey
	for rows.Next() {
		k := &APIKey{}
		if err := rows.Scan(
			&k.ID, &k.UserID, &k.Name, &k.KeyPrefix, pq.Array(&k.Scopes),
			&k.LastUsedAt, &k.RequestCount, &k.ExpiresAt, &k.RevokedAt, &k.CreatedAt, &k.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan API key row: %w", err)
		}
		keys = append(keys, k)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list API keys: %w", err)
	}

	return keys, nil
}

// listAllAPIKeys returns all API keys for admin view with user email (never returns hash)
func listAllAPIKeys(ctx context.Context, db *sql.DB) ([]*APIKey, error) {
	rows, err := repository.NewAPIKeySQL(db).ListAllAPIKeysRows(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list all API keys: %w", err)
	}
	defer rows.Close()

	var keys []*APIKey
	for rows.Next() {
		k := &APIKey{}
		if err := rows.Scan(
			&k.ID, &k.UserID, &k.UserEmail, &k.Name, &k.KeyPrefix, pq.Array(&k.Scopes),
			&k.LastUsedAt, &k.RequestCount, &k.ExpiresAt, &k.RevokedAt, &k.CreatedAt, &k.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan API key row: %w", err)
		}
		keys = append(keys, k)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list all API keys: %w", err)
	}

	return keys, nil
}

// revokeAPIKey sets revoked_at on an API key (soft delete)
func revokeAPIKey(ctx context.Context, db *sql.DB, keyID string, userID string, isAdmin bool) error {
	apiKeyRepo := repository.NewAPIKeySQL(db)
	var result sql.Result
	var err error
	if isAdmin {
		// Admin can revoke any key
		result, err = apiKeyRepo.RevokeAPIKeyAsAdmin(ctx, keyID)
	} else {
		// Regular users can only revoke their own keys
		result, err = apiKeyRepo.RevokeAPIKeyAsOwner(ctx, keyID, userID)
	}
	if err != nil {
		return fmt.Errorf("failed to revoke API key: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check revocation result: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("API key not found or already revoked")
	}

	return nil
}
