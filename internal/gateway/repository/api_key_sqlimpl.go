package repository

import (
	"context"
	"database/sql"
)

// APIKeySQL is the production *sql.DB-backed APIKeyRepository.
type APIKeySQL struct {
	db *sql.DB
}

// NewAPIKeySQL returns an APIKeySQL bound to the given *sql.DB.
func NewAPIKeySQL(db *sql.DB) *APIKeySQL {
	return &APIKeySQL{db: db}
}

// ValidateAPIKeyByHashRow -- validateAPIKey. SQL preserved verbatim.
func (r *APIKeySQL) ValidateAPIKeyByHashRow(ctx context.Context, keyHash string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT ak.id, ak.user_id, ak.scopes, u.email, u.role
		FROM api_keys ak
		JOIN users u ON ak.user_id = u.id
		WHERE ak.key_hash = $1
		  AND ak.revoked_at IS NULL
		  AND (ak.expires_at IS NULL OR ak.expires_at > NOW())
		  AND u.is_active = true
	`, keyHash)
}

// UpdateAPIKeyUsage -- validateAPIKey async usage bump. SQL preserved verbatim.
func (r *APIKeySQL) UpdateAPIKeyUsage(ctx context.Context, keyID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE api_keys
		SET last_used_at = NOW(), request_count = request_count + 1, updated_at = NOW()
		WHERE id = $1
	`, keyID)
	return err
}

// InsertAPIKeyRow -- createAPIKey. SQL preserved verbatim (RETURNING without
// key_hash; 6 values variadic).
func (r *APIKeySQL) InsertAPIKeyRow(ctx context.Context, args ...interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO api_keys (user_id, name, key_prefix, key_hash, scopes, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, user_id, name, key_prefix, scopes, expires_at, created_at, updated_at
	`, args...)
}

// ListUserAPIKeysRows -- listAPIKeysByUser. SQL preserved verbatim (no hash).
func (r *APIKeySQL) ListUserAPIKeysRows(ctx context.Context, userID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, user_id, name, key_prefix, scopes, last_used_at, request_count, expires_at, revoked_at, created_at, updated_at
		FROM api_keys
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
}

// ListAllAPIKeysRows -- listAllAPIKeys. SQL preserved verbatim (no hash).
func (r *APIKeySQL) ListAllAPIKeysRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT ak.id, ak.user_id, COALESCE(u.email, ''), ak.name, ak.key_prefix, ak.scopes,
		       ak.last_used_at, ak.request_count, ak.expires_at, ak.revoked_at, ak.created_at, ak.updated_at
		FROM api_keys ak
		LEFT JOIN users u ON ak.user_id = u.id
		ORDER BY ak.created_at DESC
	`)
}

// RevokeAPIKeyAsAdmin -- revokeAPIKey admin branch. SQL preserved verbatim.
func (r *APIKeySQL) RevokeAPIKeyAsAdmin(ctx context.Context, keyID string) (sql.Result, error) {
	return r.db.ExecContext(ctx,
		`UPDATE api_keys SET revoked_at = NOW(), updated_at = NOW() WHERE id = $1 AND revoked_at IS NULL`,
		keyID)
}

// RevokeAPIKeyAsOwner -- revokeAPIKey owner branch. SQL preserved verbatim.
func (r *APIKeySQL) RevokeAPIKeyAsOwner(ctx context.Context, keyID, userID string) (sql.Result, error) {
	return r.db.ExecContext(ctx,
		`UPDATE api_keys SET revoked_at = NOW(), updated_at = NOW() WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL`,
		keyID, userID)
}
