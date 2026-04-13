package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"time"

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

	query := `
		SELECT ak.id, ak.user_id, ak.scopes, u.email, u.role
		FROM api_keys ak
		JOIN users u ON ak.user_id = u.id
		WHERE ak.key_hash = $1
		  AND ak.revoked_at IS NULL
		  AND (ak.expires_at IS NULL OR ak.expires_at > NOW())
		  AND u.is_active = true
	`

	var keyID string
	err = db.QueryRowContext(ctx, query, keyHash).Scan(&keyID, &userID, pq.Array(&scopes), &email, &role)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", "", "", nil, fmt.Errorf("invalid or expired API key")
		}
		return "", "", "", nil, fmt.Errorf("failed to validate API key: %w", err)
	}

	// Update last_used_at and increment request_count asynchronously
	go func() {
		_, updateErr := db.ExecContext(ctx, `
			UPDATE api_keys
			SET last_used_at = NOW(), request_count = request_count + 1, updated_at = NOW()
			WHERE id = $1
		`, keyID)
		if updateErr != nil {
			logger.Info("[APIKeys] Failed to update usage stats for key %s: %v", keyID, updateErr)
		}
	}()

	return userID, email, role, scopes, nil
}

// createAPIKey stores a new API key record in the database
func createAPIKey(ctx context.Context, db *sql.DB, userID string, name string, prefix string, keyHash string, scopes []string, expiresAt *time.Time) (*APIKey, error) {
	query := `
		INSERT INTO api_keys (user_id, name, key_prefix, key_hash, scopes, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, user_id, name, key_prefix, scopes, expires_at, created_at, updated_at
	`

	apiKey := &APIKey{}
	err := db.QueryRowContext(ctx, query, userID, name, prefix, keyHash, pq.Array(scopes), expiresAt).Scan(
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
	query := `
		SELECT id, user_id, name, key_prefix, scopes, last_used_at, request_count, expires_at, revoked_at, created_at, updated_at
		FROM api_keys
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := db.QueryContext(ctx, query, userID)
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

	return keys, nil
}

// listAllAPIKeys returns all API keys for admin view with user email (never returns hash)
func listAllAPIKeys(ctx context.Context, db *sql.DB) ([]*APIKey, error) {
	query := `
		SELECT ak.id, ak.user_id, COALESCE(u.email, ''), ak.name, ak.key_prefix, ak.scopes,
		       ak.last_used_at, ak.request_count, ak.expires_at, ak.revoked_at, ak.created_at, ak.updated_at
		FROM api_keys ak
		LEFT JOIN users u ON ak.user_id = u.id
		ORDER BY ak.created_at DESC
	`

	rows, err := db.QueryContext(ctx, query)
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

	return keys, nil
}

// revokeAPIKey sets revoked_at on an API key (soft delete)
func revokeAPIKey(ctx context.Context, db *sql.DB, keyID string, userID string, isAdmin bool) error {
	var query string
	var args []interface{}

	if isAdmin {
		// Admin can revoke any key
		query = `UPDATE api_keys SET revoked_at = NOW(), updated_at = NOW() WHERE id = $1 AND revoked_at IS NULL`
		args = []interface{}{keyID}
	} else {
		// Regular users can only revoke their own keys
		query = `UPDATE api_keys SET revoked_at = NOW(), updated_at = NOW() WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL`
		args = []interface{}{keyID, userID}
	}

	result, err := db.ExecContext(ctx, query, args...)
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
