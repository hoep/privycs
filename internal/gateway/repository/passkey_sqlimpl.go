package repository

import (
	"context"
	"database/sql"
)

// PasskeySQL is the production *sql.DB-backed PasskeyRepository.
type PasskeySQL struct {
	db *sql.DB
}

// NewPasskeySQL returns a PasskeySQL bound to the given *sql.DB.
func NewPasskeySQL(db *sql.DB) *PasskeySQL {
	return &PasskeySQL{db: db}
}

// ListUserPasskeysRows -- GetUserCredentials. SQL preserved verbatim.
func (r *PasskeySQL) ListUserPasskeysRows(ctx context.Context, userID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT credential_id, public_key, aaguid, sign_count
		FROM user_passkeys
		WHERE user_id = $1
		ORDER BY created_at ASC
	`, userID)
}

// InsertPasskey -- storeCredential. SQL preserved verbatim (6 values variadic).
func (r *PasskeySQL) InsertPasskey(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO user_passkeys (user_id, credential_id, public_key, name, aaguid, sign_count)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, args...)
	return err
}

// UpdatePasskeySignCount -- updateCredentialSignCount. SQL preserved verbatim.
func (r *PasskeySQL) UpdatePasskeySignCount(ctx context.Context, signCount uint32, credentialID string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE user_passkeys SET sign_count = $1 WHERE credential_id = $2`, signCount, credentialID)
	return err
}

// TouchPasskeyLastUsed -- updateCredentialLastUsed. SQL preserved verbatim.
func (r *PasskeySQL) TouchPasskeyLastUsed(ctx context.Context, credentialID string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE user_passkeys SET last_used = CURRENT_TIMESTAMP WHERE credential_id = $1`, credentialID)
	return err
}

// GetUserByPasskeyCredentialRow -- getUserByCredentialID. SQL preserved
// verbatim.
func (r *PasskeySQL) GetUserByPasskeyCredentialRow(ctx context.Context, credentialID, credentialIDWithPadding string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT up.user_id, up.credential_id, up.public_key, up.aaguid, up.sign_count, up.name,
		       u.id, u.email, u.first_name, u.last_name, u.role, u.created_at, u.updated_at
		FROM user_passkeys up
		JOIN users u ON up.user_id = u.id
		WHERE up.credential_id = $1 OR up.credential_id = $2
	`, credentialID, credentialIDWithPadding)
}

// --- passkey management view (passkey_user.go) ---

// ListUserPasskeyDetailsRows -- ListUserPasskeys. SQL preserved verbatim.
func (r *PasskeySQL) ListUserPasskeyDetailsRows(ctx context.Context, userID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, user_id, credential_id, name, aaguid, sign_count,
		       created_at::timestamptz, last_used::timestamptz
		FROM user_passkeys
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
}

// DeletePasskey -- DeletePasskey. SQL preserved verbatim.
func (r *PasskeySQL) DeletePasskey(ctx context.Context, passkeyID, userID string) (sql.Result, error) {
	return r.db.ExecContext(ctx, `DELETE FROM user_passkeys WHERE id = $1 AND user_id = $2`, passkeyID, userID)
}

// CountUserPasskeysRow -- DeletePasskey remaining-count check. SQL preserved
// verbatim.
func (r *PasskeySQL) CountUserPasskeysRow(ctx context.Context, userID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM user_passkeys WHERE user_id = $1`, userID)
}

// SetUserPasskeyEnabled -- updateUserPasskeyEnabled. SQL preserved verbatim.
func (r *PasskeySQL) SetUserPasskeyEnabled(ctx context.Context, enabled bool, userID string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET passkey_enabled = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`, enabled, userID)
	return err
}
