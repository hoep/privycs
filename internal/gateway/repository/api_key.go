package repository

import (
	"context"
	"database/sql"
)

// APIKeyRepository abstracts SQL access for the API-key service
// (cmd/gateway/api_key_service.go): validation-by-hash, usage tracking,
// creation, listing, and revocation.
//
// SECURITY: API keys are SHA-256 hashed in the service before they reach this
// repository. The repository only ever stores or matches the irreversible
// key_hash -- it never sees, returns, or logs plaintext keys, and the list
// projections deliberately omit key_hash.
//
// Scope (Phase 2.70): the 6 inline-SQL sites in api_key_service.go (revoke
// has admin and owner-scoped static variants).
type APIKeyRepository interface {
	// ValidateAPIKeyByHashRow returns (id, user_id, scopes, email, role) for
	// an active, non-expired key matching the hash (Pattern-D).
	ValidateAPIKeyByHashRow(ctx context.Context, keyHash string) *sql.Row
	// UpdateAPIKeyUsage bumps last_used_at + request_count for a key.
	UpdateAPIKeyUsage(ctx context.Context, keyID string) error
	// InsertAPIKeyRow stores a new key (hash + metadata) and returns the
	// created row without the hash (Pattern-D RETURNING; 6 values variadic).
	InsertAPIKeyRow(ctx context.Context, args ...interface{}) *sql.Row
	// ListUserAPIKeysRows returns a user's keys, newest first, never
	// including the hash (Pattern-D).
	ListUserAPIKeysRows(ctx context.Context, userID string) (*sql.Rows, error)
	// ListAllAPIKeysRows returns all keys with user email for the admin view,
	// never including the hash (Pattern-D).
	ListAllAPIKeysRows(ctx context.Context) (*sql.Rows, error)
	// RevokeAPIKeyAsAdmin soft-deletes any key by id. Distinct from the owner
	// variant by the absence of the user_id guard.
	RevokeAPIKeyAsAdmin(ctx context.Context, keyID string) (sql.Result, error)
	// RevokeAPIKeyAsOwner soft-deletes a key only if it belongs to userID.
	RevokeAPIKeyAsOwner(ctx context.Context, keyID, userID string) (sql.Result, error)
}
