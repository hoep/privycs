package repository

import (
	"context"
	"database/sql"
	"fmt"
)

// AuthSQL is the production *sql.DB-backed AuthRepository.
type AuthSQL struct {
	db *sql.DB
}

// NewAuthSQL returns an AuthSQL bound to the given *sql.DB.
func NewAuthSQL(db *sql.DB) *AuthSQL {
	return &AuthSQL{db: db}
}

const authUserProjection = `
	SELECT id, email, password_hash, role, first_name, last_name, avatar, is_active,
	       mfa_enabled, totp_enabled, passkey_enabled, last_login_at, failed_attempts,
	       locked_until, password_changed_at, created_at, updated_at,
	       COALESCE(ldap_source, false) as ldap_source, COALESCE(ldap_dn, '') as ldap_dn
	FROM users
	WHERE `

// GetUserByEmailFullRow -- GetUserByEmail. SQL preserved verbatim.
func (r *AuthSQL) GetUserByEmailFullRow(ctx context.Context, email string) *sql.Row {
	return r.db.QueryRowContext(ctx, authUserProjection+`email = $1`, email)
}

// GetUserByIDFullRow -- GetUserByID. Same projection as
// GetUserByEmailFullRow, WHERE id. SQL preserved verbatim.
func (r *AuthSQL) GetUserByIDFullRow(ctx context.Context, userID string) *sql.Row {
	return r.db.QueryRowContext(ctx, authUserProjection+`id = $1`, userID)
}

// CreateUserRow -- CreateUser. SQL preserved verbatim (RETURNING
// created_at, updated_at; 6 values variadic).
func (r *AuthSQL) CreateUserRow(ctx context.Context, args ...interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO users (id, email, password_hash, role, first_name, last_name,
		                   is_active, password_changed_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		RETURNING created_at, updated_at
	`, args...)
}

// IncrementFailedAttempts -- IncrementFailedAttempts. The lockout INTERVAL
// minutes is interpolated via Sprintf exactly as the handler did (an int
// from server config, never user input); maxFailedAttempts + userID bind.
func (r *AuthSQL) IncrementFailedAttempts(ctx context.Context, lockoutMinutes, maxFailedAttempts int, userID string) error {
	query := `
		UPDATE users
		SET failed_attempts = failed_attempts + 1,
		    locked_until = CASE
		        WHEN failed_attempts + 1 >= $1 THEN CURRENT_TIMESTAMP + INTERVAL '%d minutes'
		        ELSE locked_until
		    END,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`
	// #nosec G201 -- lockoutMinutes is an int from server config (LockoutDuration), never caller/user input
	_, err := r.db.ExecContext(ctx, fmt.Sprintf(query, lockoutMinutes), maxFailedAttempts, userID)
	return err
}

// ResetFailedAttempts -- ResetFailedAttempts. SQL preserved verbatim.
func (r *AuthSQL) ResetFailedAttempts(ctx context.Context, userID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE users
		SET failed_attempts = 0, locked_until = NULL, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`, userID)
	return err
}

// UpdateLastLogin -- UpdateLastLogin. SQL preserved verbatim.
func (r *AuthSQL) UpdateLastLogin(ctx context.Context, userID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE users
		SET last_login_at = CURRENT_TIMESTAMP,
		    login_count = COALESCE(login_count, 0) + 1,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`, userID)
	return err
}

// CreateSession -- CreateSession insert. SQL preserved verbatim (7 values
// variadic).
func (r *AuthSQL) CreateSession(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO user_sessions (user_id, session_token, refresh_token, ip_address, user_agent,
		                          expires_at, refresh_expires_at, created_at, last_activity)
		VALUES ($1, $2, $3, $4, $5, $6, $7, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`, args...)
	return err
}

// IsSessionValidRow -- IsSessionValid. SQL preserved verbatim.
func (r *AuthSQL) IsSessionValidRow(ctx context.Context, sessionID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM user_sessions
		WHERE (id::text = $1 OR session_token = $1)
		  AND revoked = false
		  AND expires_at > CURRENT_TIMESTAMP
	`, sessionID)
}

// SessionRecordExistsRow reports whether a session row exists for this token,
// whatever its state. A login token always has one; an OAuth token does not.
func (r *AuthSQL) SessionRecordExistsRow(ctx context.Context, token string) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM user_sessions WHERE session_token = $1)`, token)
}

// RevokeSession -- RevokeSession. SQL preserved verbatim.
func (r *AuthSQL) RevokeSession(ctx context.Context, sessionID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE user_sessions
		SET revoked = true, revoked_at = CURRENT_TIMESTAMP
		WHERE id::text = $1 OR session_token = $1
	`, sessionID)
	return err
}

// RetireSession lets a session that was replaced by a refresh run out within a
// minute. Requests under way, and another tab refreshing at the same moment,
// still carry its tokens; revoking it at once signed the user out.
func (r *AuthSQL) RetireSession(ctx context.Context, sessionToken string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE user_sessions
		SET expires_at = LEAST(expires_at, CURRENT_TIMESTAMP + INTERVAL '1 minute'),
		    refresh_expires_at = LEAST(refresh_expires_at, CURRENT_TIMESTAMP + INTERVAL '1 minute')
		WHERE session_token = $1
	`, sessionToken)
	return err
}

// RevokeOtherUserSessions ends every session of the user except keepToken.
func (r *AuthSQL) RevokeOtherUserSessions(ctx context.Context, userID, keepToken string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE user_sessions
		SET revoked = true, revoked_at = CURRENT_TIMESTAMP
		WHERE user_id = $1 AND revoked = false AND session_token <> $2
	`, userID, keepToken)
	return err
}

// RevokeAllUserSessions -- RevokeAllUserSessions. SQL preserved verbatim.
func (r *AuthSQL) RevokeAllUserSessions(ctx context.Context, userID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE user_sessions
		SET revoked = true, revoked_at = CURRENT_TIMESTAMP
		WHERE user_id = $1 AND revoked = false
	`, userID)
	return err
}

// RevokeAllSessions -- invalidateAllSessions. SQL preserved verbatim.
func (r *AuthSQL) RevokeAllSessions(ctx context.Context) (sql.Result, error) {
	return r.db.ExecContext(ctx, `
		UPDATE user_sessions
		SET revoked = true, revoked_at = CURRENT_TIMESTAMP
		WHERE revoked = false
	`)
}

// GetSessionByRefreshTokenRow -- RefreshSession lookup. SQL preserved
// verbatim (JOIN users, validity guards).
func (r *AuthSQL) GetSessionByRefreshTokenRow(ctx context.Context, refreshToken string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT s.user_id, s.session_token, u.email, u.role, u.first_name, u.last_name,
		       u.mfa_enabled, u.totp_enabled, u.passkey_enabled
		FROM user_sessions s
		JOIN users u ON s.user_id = u.id
		WHERE s.refresh_token = $1
		  AND s.revoked = false
		  AND s.refresh_expires_at > CURRENT_TIMESTAMP
		  AND u.is_active = true
	`, refreshToken)
}

// LogAuthEvent -- LogAuthEvent (8 values variadic).
//
// ip_address is inet, so it holds the one address that can be relied on. The
// origin a request merely CLAIMED, and whether that claim could be checked,
// goes into metadata: an inet column cannot express "someone said 203.0.113.9
// but we could not verify it", and losing that distinction is what makes an
// audit trail misleading rather than merely incomplete.
func (r *AuthSQL) LogAuthEvent(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO auth_audit_log (user_id, email, action, ip_address, user_agent, success, error_message, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, args...)
	return err
}

// DeleteExpiredSessions -- CleanupExpiredSessions. SQL preserved verbatim.
func (r *AuthSQL) DeleteExpiredSessions(ctx context.Context) (sql.Result, error) {
	return r.db.ExecContext(ctx, `
		DELETE FROM user_sessions
		WHERE expires_at < CURRENT_TIMESTAMP
		   OR refresh_expires_at < CURRENT_TIMESTAMP
	`)
}

// ListUserSessionsRows -- GetUserSessions. SQL preserved verbatim.
func (r *AuthSQL) ListUserSessionsRows(ctx context.Context, userID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, ip_address, user_agent, created_at, last_activity, expires_at
		FROM user_sessions
		WHERE user_id = $1 AND revoked = false AND expires_at > CURRENT_TIMESTAMP
		ORDER BY last_activity DESC
	`, userID)
}

// TouchSessionActivity notes that a session is in use, at most once a minute.
func (r *AuthSQL) TouchSessionActivity(ctx context.Context, sessionID string) (sql.Result, error) {
	return r.db.ExecContext(ctx, `
		UPDATE user_sessions
		SET last_activity = CURRENT_TIMESTAMP
		WHERE session_token = $1 AND expires_at > CURRENT_TIMESTAMP
		  AND last_activity < CURRENT_TIMESTAMP - INTERVAL '1 minute'
	`, sessionID)
}

// CountUsersByEmail -- self-registration duplicate-email guard. SQL preserved
// verbatim.
func (r *AuthSQL) CountUsersByEmail(ctx context.Context, email string) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE email = $1", email).Scan(&n)
	return n, err
}

// RegisterInactiveUser -- self-registration insert (inactive, role 'user'). SQL
// preserved verbatim.
func (r *AuthSQL) RegisterInactiveUser(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO users (id, email, password_hash, first_name, last_name, role, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, 'user', false, NOW(), NOW())
	`, args...)
	return err
}

// GetSessionTimeoutWithCustomRow -- AuthService effective-timeout resolution.
// SQL preserved verbatim.
func (r *AuthSQL) GetSessionTimeoutWithCustomRow(ctx context.Context, userID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT us.session_timeout, COALESCE(us.session_timeout_is_custom, false)
		FROM user_settings us
		WHERE us.user_id = $1
	`, userID)
}

// SetUserSettingsTimeoutCustom -- AuthService default-settings upsert. SQL
// preserved verbatim.
func (r *AuthSQL) SetUserSettingsTimeoutCustom(ctx context.Context, userID string, timeout int) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO user_settings (user_id, session_timeout, session_timeout_is_custom)
		VALUES ($1, $2, false)
		ON CONFLICT (user_id) DO UPDATE SET
			session_timeout = EXCLUDED.session_timeout,
			session_timeout_is_custom = EXCLUDED.session_timeout_is_custom
		WHERE user_settings.session_timeout IS NULL
	`, userID, timeout)
	return err
}
