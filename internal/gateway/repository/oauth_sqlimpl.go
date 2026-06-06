package repository

import (
	"context"
	"database/sql"
	"time"
)

// OAuthSQL is the production *sql.DB-backed OAuthRepository.
type OAuthSQL struct {
	db *sql.DB
}

// NewOAuthSQL returns an OAuthSQL bound to the given *sql.DB.
func NewOAuthSQL(db *sql.DB) *OAuthSQL {
	return &OAuthSQL{db: db}
}

// GetUserByEmailRow -- processOAuthAuthentication existing-user lookup.
func (r *OAuthSQL) GetUserByEmailRow(ctx context.Context, email string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, email, first_name, last_name, role, is_active, created_at, last_login_at
		FROM users WHERE email = $1
	`, email)
}

// InsertOAuthUser -- processOAuthAuthentication self-registration insert.
func (r *OAuthSQL) InsertOAuthUser(ctx context.Context, id, email, firstName, lastName string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO users (id, email, first_name, last_name, role, is_active, created_at, last_login_at)
		VALUES ($1, $2, $3, $4, 'user', false, NOW(), NOW())
	`, id, email, firstName, lastName)
	return err
}

// UpdateUserNameAndLogin -- processOAuthAuthentication login name update.
func (r *OAuthSQL) UpdateUserNameAndLogin(ctx context.Context, id, firstName, lastName string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE users SET first_name = $2, last_name = $3, last_login_at = NOW() WHERE id = $1`,
		id, firstName, lastName)
	return err
}

// OAuthAccountExists -- processOAuthAuthentication link check.
func (r *OAuthSQL) OAuthAccountExists(ctx context.Context, userID, providerID, providerUserID string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM user_oauth_accounts
		WHERE user_id = $1 AND provider_id = $2 AND provider_user_id = $3)
	`, userID, providerID, providerUserID).Scan(&exists)
	return exists, err
}

// InsertOAuthAccount -- processOAuthAuthentication account link insert.
func (r *OAuthSQL) InsertOAuthAccount(ctx context.Context, id, userID, providerID, providerUserID, email, displayName, accessToken, refreshToken string, expiresAt *time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO user_oauth_accounts
		(id, user_id, provider_id, provider_user_id, provider_email, provider_display_name,
		 access_token, refresh_token, token_expires_at, linked_at, last_used_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW(), NOW())
	`, id, userID, providerID, providerUserID, email, displayName, accessToken, refreshToken, expiresAt)
	return err
}

// UpdateOAuthAccountTokens -- processOAuthAuthentication token refresh.
func (r *OAuthSQL) UpdateOAuthAccountTokens(ctx context.Context, accessToken, refreshToken string, expiresAt *time.Time, email, name, userID, providerID, providerUserID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE user_oauth_accounts
		SET access_token = $1, refresh_token = $2, token_expires_at = $3,
		    last_used_at = NOW(), provider_email = $4, provider_name = $5
		WHERE user_id = $6 AND provider_id = $7 AND provider_user_id = $8
	`, accessToken, refreshToken, expiresAt, email, name, userID, providerID, providerUserID)
	return err
}

// GetUserSessionTimeoutRow -- processOAuthAuthentication session-timeout
// read.
func (r *OAuthSQL) GetUserSessionTimeoutRow(ctx context.Context, userID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT us.session_timeout
		FROM user_settings us
		WHERE us.user_id = $1
	`, userID)
}

// UpsertUserSessionTimeout -- processOAuthAuthentication default-settings
// creation. SQL preserved verbatim (ON CONFLICT fills only a NULL).
func (r *OAuthSQL) UpsertUserSessionTimeout(ctx context.Context, userID string, timeout int) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO user_settings (user_id, session_timeout)
		VALUES ($1, $2)
		ON CONFLICT (user_id) DO UPDATE SET session_timeout = EXCLUDED.session_timeout
		WHERE user_settings.session_timeout IS NULL
	`, userID, timeout)
	return err
}

// ListUserOAuthAccountsRows -- getUserOAuthAccounts.
func (r *OAuthSQL) ListUserOAuthAccountsRows(ctx context.Context, userID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			uoa.id,
			uoa.provider_id,
			op.name as provider_name,
			op.provider_type,
			op.icon_url,
			uoa.provider_email,
			uoa.provider_name,
			uoa.linked_at,
			uoa.last_used_at
		FROM user_oauth_accounts uoa
		JOIN oauth_providers op ON uoa.provider_id = op.id
		WHERE uoa.user_id = $1
		ORDER BY uoa.linked_at DESC
	`, userID)
}

// OAuthAccountExistsByID -- unlinkOAuthAccount ownership check.
func (r *OAuthSQL) OAuthAccountExistsByID(ctx context.Context, accountID, userID string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM user_oauth_accounts
		WHERE id = $1 AND user_id = $2)
	`, accountID, userID).Scan(&exists)
	return exists, err
}

// UserHasPassword -- unlinkOAuthAccount last-auth-method guard.
func (r *OAuthSQL) UserHasPassword(ctx context.Context, userID string) (bool, error) {
	var hasPassword bool
	err := r.db.QueryRowContext(ctx,
		`SELECT password_hash IS NOT NULL FROM users WHERE id = $1`, userID).Scan(&hasPassword)
	return hasPassword, err
}

// CountOtherOAuthAccounts -- unlinkOAuthAccount last-auth-method guard.
func (r *OAuthSQL) CountOtherOAuthAccounts(ctx context.Context, userID, accountID string) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM user_oauth_accounts
		WHERE user_id = $1 AND id != $2
	`, userID, accountID).Scan(&n)
	return n, err
}

// DeleteOAuthAccount -- unlinkOAuthAccount delete; returns rows affected.
func (r *OAuthSQL) DeleteOAuthAccount(ctx context.Context, accountID, userID string) (int64, error) {
	result, err := r.db.ExecContext(ctx, `
		DELETE FROM user_oauth_accounts
		WHERE id = $1 AND user_id = $2
	`, accountID, userID)
	if err != nil {
		return 0, err
	}
	n, _ := result.RowsAffected()
	return n, nil
}

// ListBrandableProvidersRows -- oauth provider brand backfill read. SQL
// preserved verbatim.
func (r *OAuthSQL) ListBrandableProvidersRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx,
		`SELECT id, provider_type, icon_url, button_color FROM oauth_providers WHERE provider_type IN ('google', 'github', 'microsoft')`)
}

// UpdateProviderBranding -- oauth provider brand backfill write. SQL preserved
// verbatim (3 values variadic: icon_url, button_color, id).
func (r *OAuthSQL) UpdateProviderBranding(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE oauth_providers SET icon_url = $1, button_color = $2 WHERE id = $3`, args...)
	return err
}
