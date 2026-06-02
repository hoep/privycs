package repository

import (
	"context"
	"database/sql"
)

// PasskeyRepository abstracts SQL access for the WebAuthn passkey service
// (cmd/gateway/passkey_credentials.go): the user_passkeys table CRUD and the
// credential->user join used at authentication time.
//
// Passkey public_key columns are WebAuthn PUBLIC keys (not secrets); they move
// through the repository as opaque blobs.
//
// Scope (Phase 2.74): the 5 inline-SQL sites in passkey_credentials.go.
type PasskeyRepository interface {
	// ListUserPasskeysRows returns (credential_id, public_key, aaguid,
	// sign_count) for a user's passkeys (Pattern-D).
	ListUserPasskeysRows(ctx context.Context, userID string) (*sql.Rows, error)
	// InsertPasskey stores a new passkey credential (6 values variadic).
	InsertPasskey(ctx context.Context, args ...interface{}) error
	// UpdatePasskeySignCount writes the post-auth sign_count for a credential.
	UpdatePasskeySignCount(ctx context.Context, signCount uint32, credentialID string) error
	// TouchPasskeyLastUsed stamps last_used for a credential.
	TouchPasskeyLastUsed(ctx context.Context, credentialID string) error
	// GetUserByPasskeyCredentialRow joins user_passkeys to users to resolve a
	// credential id (with/without base64 padding) to its owner (Pattern-D).
	GetUserByPasskeyCredentialRow(ctx context.Context, credentialID, credentialIDWithPadding string) *sql.Row

	// --- passkey management view (passkey_user.go) ---

	// ListUserPasskeyDetailsRows returns the management-view passkey columns
	// (id, user_id, credential_id, name, aaguid, sign_count, created_at,
	// last_used) for a user (Pattern-D). Distinct projection from
	// ListUserPasskeysRows (the auth-time view).
	ListUserPasskeyDetailsRows(ctx context.Context, userID string) (*sql.Rows, error)
	// DeletePasskey removes a passkey by id, scoped to its owner; returns
	// sql.Result so the caller can 404 on no-match.
	DeletePasskey(ctx context.Context, passkeyID, userID string) (sql.Result, error)
	// CountUserPasskeysRow returns the user's remaining passkey count
	// (Pattern-D).
	CountUserPasskeysRow(ctx context.Context, userID string) *sql.Row
	// SetUserPasskeyEnabled toggles users.passkey_enabled.
	SetUserPasskeyEnabled(ctx context.Context, enabled bool, userID string) error
}
