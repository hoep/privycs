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

// DeleteExpiredOAuthStates -- CleanupExpiredStates.
//
// Deletes every expired row, used or not. The predicate used to carry
// "AND used_at IS NULL", which meant a state that had been redeemed was never
// removed -- and since a successful login redeems its state, that was nearly
// all of them. The table grew monotonically: 188 rows, all with used_at set,
// the oldest from 2025-09-28, none ever collected.
//
// Dropping the condition does not weaken replay protection.
// ValidateAndConsumeOAuthState rejects a token three ways: no row
// ("invalid OAuth state token"), used_at set ("already used"), and past
// expires_at ("expired"). Only rows already past expires_at are deleted here,
// so a replay of one is refused on the expiry ground before deletion and on
// the missing-row ground after it. A used but still-fresh state is untouched
// and keeps reporting "already used".
func (r *OAuthStateSQL) DeleteExpiredOAuthStates(ctx context.Context) (sql.Result, error) {
	return r.db.ExecContext(ctx, "DELETE FROM oauth_states WHERE expires_at < NOW()")
}
