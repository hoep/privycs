package repository

import (
	"context"
	"database/sql"
)

// OAuthStateSQL is the production *sql.DB-backed OAuthStateRepository.
type OAuthStateSQL struct {
	db *sql.DB
}

// NewOAuthStateSQL returns an OAuthStateSQL bound to the given *sql.DB.
func NewOAuthStateSQL(db *sql.DB) *OAuthStateSQL {
	return &OAuthStateSQL{db: db}
}

// InsertOAuthState -- GenerateOAuthState store. SQL preserved verbatim (11
// values variadic).
func (r *OAuthStateSQL) InsertOAuthState(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO oauth_states (
			id, state_token, provider_id, code_verifier, code_challenge,
			code_challenge_method, original_url, user_agent, ip_address,
			created_at, expires_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, args...)
	return err
}

// GetOAuthStateByTokenRow -- ValidateAndConsumeOAuthState lookup. SQL
// preserved verbatim.
func (r *OAuthStateSQL) GetOAuthStateByTokenRow(ctx context.Context, stateToken string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, state_token, provider_id, code_verifier, code_challenge,
		       code_challenge_method, original_url, user_agent, ip_address,
		       created_at, expires_at, used_at
		FROM oauth_states
		WHERE state_token = $1
	`, stateToken)
}

// MarkOAuthStateUsed -- ValidateAndConsumeOAuthState consume. SQL preserved
// verbatim.
func (r *OAuthStateSQL) MarkOAuthStateUsed(ctx context.Context, usedAt interface{}, id string) error {
	_, err := r.db.ExecContext(ctx, "UPDATE oauth_states SET used_at = $1 WHERE id = $2", usedAt, id)
	return err
}

// DeleteExpiredOAuthStates -- CleanupExpiredStates. SQL preserved verbatim.
func (r *OAuthStateSQL) DeleteExpiredOAuthStates(ctx context.Context) (sql.Result, error) {
	return r.db.ExecContext(ctx, "DELETE FROM oauth_states WHERE expires_at < NOW() AND used_at IS NULL")
}
