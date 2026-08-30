package repository

import (
	"context"
	"database/sql"
)

// OAuthStateRepository abstracts SQL access for OAuth CSRF/PKCE state tokens
// (cmd/gateway/oauth_state_manager.go): the oauth_states table create /
// validate-consume / cleanup lifecycle. Distinct from the OAuthRepository,
// which owns user_oauth_accounts (linked accounts).
//
// Scope (Phase 2.79): the 4 inline-SQL sites in oauth_state_manager.go.
type OAuthStateRepository interface {
	// InsertOAuthState stores a freshly minted state token + PKCE material
	// (11 values variadic).
	InsertOAuthState(ctx context.Context, args ...interface{}) error
	// GetOAuthStateByTokenRow returns the full oauth_states row for a token,
	// for validation at callback time (Pattern-D).
	GetOAuthStateByTokenRow(ctx context.Context, stateToken string) *sql.Row
	// MarkOAuthStateUsed stamps used_at to make the token single-use.
	MarkOAuthStateUsed(ctx context.Context, usedAt interface{}, id string) error
	// DeleteExpiredOAuthStates removes every expired state row, redeemed or
	// not; returns sql.Result so the caller can report the count.
	DeleteExpiredOAuthStates(ctx context.Context) (sql.Result, error)
}
