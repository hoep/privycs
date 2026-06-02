package repository

import (
	"context"
	"database/sql"
)

// AuthRepository abstracts SQL access for the authentication service
// (cmd/gateway/auth_database.go): user lookup/creation, failed-attempt /
// lockout bookkeeping, the user_sessions lifecycle, and the auth_audit_log.
//
// Scope (Phase 2.51): the 14 inline-SQL sites in auth_database.go. Password
// hashing, token generation, IP sanitisation and the login policy stay in
// AuthService; only the SQL boundary moves here. The two user_settings
// session-timeout helpers duplicate OAuthRepository's (same SQL, different
// caller) -- a Phase-3 consolidation into UserSettingsRepository is noted.
type AuthRepository interface {
	// GetUserByEmailFullRow / GetUserByIDFullRow return the full 19-col
	// auth user projection (Pattern-D; ErrNoRows => not found). Distinct
	// WHERE clause is the only difference.
	GetUserByEmailFullRow(ctx context.Context, email string) *sql.Row
	GetUserByIDFullRow(ctx context.Context, userID string) *sql.Row
	// CreateUserRow inserts a user and returns created_at/updated_at
	// (Pattern-D RETURNING; 6 values variadic).
	CreateUserRow(ctx context.Context, args ...interface{}) *sql.Row
	// CountUsersByEmail returns the number of users with the given email --
	// the self-registration duplicate guard.
	CountUsersByEmail(ctx context.Context, email string) (int, error)
	// RegisterInactiveUser inserts a self-registered user as role='user',
	// is_active=false (awaiting admin activation). The password_hash is supplied
	// by the caller (hashing stays in the handler); 5 values variadic
	// (id, email, password_hash, first_name, last_name). Distinct from
	// CreateUserRow (admin-created active user with explicit role + RETURNING).
	RegisterInactiveUser(ctx context.Context, args ...interface{}) error
	// IncrementFailedAttempts bumps failed_attempts and locks the account
	// once it reaches maxFailedAttempts, for lockoutMinutes.
	IncrementFailedAttempts(ctx context.Context, lockoutMinutes, maxFailedAttempts int, userID string) error
	// ResetFailedAttempts clears the counter + lock on success.
	ResetFailedAttempts(ctx context.Context, userID string) error
	// UpdateLastLogin bumps last_login_at + login_count.
	UpdateLastLogin(ctx context.Context, userID string) error
	// GetSessionTimeoutRow returns user_settings.session_timeout (Pattern-D).
	GetSessionTimeoutRow(ctx context.Context, userID string) *sql.Row
	// EnsureUserSettingsTimeout creates the default session timeout if
	// absent (ON CONFLICT fills only NULL).
	EnsureUserSettingsTimeout(ctx context.Context, userID string, timeout int) error

	// GetSessionTimeoutWithCustomRow returns (session_timeout, COALESCE(
	// session_timeout_is_custom, false)) for a user -- the AuthService
	// effective-timeout resolution. Pattern-D row-handoff. Distinct from
	// GetSessionTimeoutRow (adds the is_custom flag).
	GetSessionTimeoutWithCustomRow(ctx context.Context, userID string) *sql.Row
	// SetUserSettingsTimeoutCustom upserts session_timeout +
	// session_timeout_is_custom=false (the AuthService apply path). Distinct from
	// EnsureUserSettingsTimeout, which only fills a NULL timeout and omits the
	// is_custom column.
	SetUserSettingsTimeoutCustom(ctx context.Context, userID string, timeout int) error
	// CreateSession inserts a user_sessions row (7 values variadic).
	CreateSession(ctx context.Context, args ...interface{}) error
	// IsSessionValidRow returns COUNT(*) of matching non-revoked,
	// unexpired sessions by id-or-token (Pattern-D).
	IsSessionValidRow(ctx context.Context, sessionID string) *sql.Row
	// RevokeSession revokes a single session by id-or-token.
	RevokeSession(ctx context.Context, sessionID string) error
	// RevokeAllUserSessions revokes a user's active sessions.
	RevokeAllUserSessions(ctx context.Context, userID string) error
	// RevokeAllSessions revokes every active session (no user filter) and
	// returns sql.Result so the caller can log the revoked count. Used by the
	// global invalidate-all-sessions path.
	RevokeAllSessions(ctx context.Context) (sql.Result, error)
	// GetSessionByRefreshTokenRow returns the joined session+user
	// projection for a valid refresh token (Pattern-D).
	GetSessionByRefreshTokenRow(ctx context.Context, refreshToken string) *sql.Row
	// LogAuthEvent appends an auth_audit_log row (7 values variadic).
	LogAuthEvent(ctx context.Context, args ...interface{}) error

	// DeleteExpiredSessions removes user_sessions whose access OR refresh
	// expiry has passed; returns sql.Result for the cleanup count.
	DeleteExpiredSessions(ctx context.Context) (sql.Result, error)
	// ListUserSessionsRows returns the active (non-revoked, unexpired)
	// sessions of a user ordered by last_activity (Pattern-D row-handoff).
	ListUserSessionsRows(ctx context.Context, userID string) (*sql.Rows, error)
	// TouchSessionActivity bumps last_activity on a session matched by id or
	// token (still-valid only); returns sql.Result for RowsAffected.
	TouchSessionActivity(ctx context.Context, sessionID string) (sql.Result, error)
}
