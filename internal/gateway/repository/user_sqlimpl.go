package repository

import (
	"context"
	"database/sql"
)

// UserSQL is the production *sql.DB-backed UserRepository.
type UserSQL struct {
	db *sql.DB
}

// NewUserSQL returns a UserSQL bound to the given *sql.DB.
func NewUserSQL(db *sql.DB) *UserSQL {
	return &UserSQL{db: db}
}

// GetTOTPSecretByVerified migrated from cmd/gateway/totp_service.go's
// getUnverifiedTOTPSecret and getTOTPSecret pair. SQL preserved verbatim.
func (r *UserSQL) GetTOTPSecretByVerified(ctx context.Context, userID string, verified bool) (string, error) {
	var secret string
	err := r.db.QueryRowContext(ctx,
		`SELECT secret_key FROM user_totp_secrets WHERE user_id = $1 AND verified = $2`,
		userID, verified,
	).Scan(&secret)
	return secret, err
}

// GetTOTPStatus migrated from cmd/gateway/totp_service.go's GetTOTPStatus.
// SQL preserved verbatim.
func (r *UserSQL) GetTOTPStatus(ctx context.Context, userID string) (bool, bool, error) {
	var totpEnabled, mfaEnabled bool
	err := r.db.QueryRowContext(ctx,
		`SELECT totp_enabled, mfa_enabled FROM users WHERE id = $1`,
		userID,
	).Scan(&totpEnabled, &mfaEnabled)
	return totpEnabled, mfaEnabled, err
}

// StoreTOTPSecret migrated from cmd/gateway/totp_service.go's
// storeTOTPSecret. SQL preserved verbatim including the ON CONFLICT
// DO UPDATE clause.
func (r *UserSQL) StoreTOTPSecret(ctx context.Context, userID, secret, backupCodesArray string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO user_totp_secrets (user_id, secret_key, backup_codes, verified, created_at)
		VALUES ($1, $2, $3, false, CURRENT_TIMESTAMP)
		ON CONFLICT (user_id)
		DO UPDATE SET
			secret_key = EXCLUDED.secret_key,
			backup_codes = EXCLUDED.backup_codes,
			verified = false,
			created_at = CURRENT_TIMESTAMP
	`, userID, secret, backupCodesArray)
	return err
}

// ListTOTPBackupCodes migrated from cmd/gateway/totp_service.go's
// getBackupCodes. SQL preserved verbatim including the unnest() expansion.
// Per-row scan errors are returned to match the original handler, which
// fails on the first scan failure.
func (r *UserSQL) ListTOTPBackupCodes(ctx context.Context, userID string) ([]string, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT unnest(backup_codes) FROM user_totp_secrets WHERE user_id = $1",
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var codes []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		codes = append(codes, code)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return codes, nil
}

// CountUsers migrated from cmd/gateway/auth_seeder.go.
func (r *UserSQL) CountUsers(ctx context.Context) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&n)
	return n, err
}

// CountActiveUsers migrated from cmd/gateway/auth_seeder.go.
func (r *UserSQL) CountActiveUsers(ctx context.Context) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE is_active = true").Scan(&n)
	return n, err
}

// CountMFAEnabledUsers migrated from cmd/gateway/auth_seeder.go.
func (r *UserSQL) CountMFAEnabledUsers(ctx context.Context) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM users WHERE mfa_enabled = true AND is_active = true",
	).Scan(&n)
	return n, err
}

// CountRecentSuccessfulLogins migrated from cmd/gateway/auth_seeder.go.
// SQL preserved verbatim including the literal '24 hours' interval.
func (r *UserSQL) CountRecentSuccessfulLogins(ctx context.Context) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(DISTINCT user_id)
		FROM auth_audit_log
		WHERE action = 'login'
		  AND success = true
		  AND created_at > CURRENT_TIMESTAMP - INTERVAL '24 hours'
	`).Scan(&n)
	return n, err
}

// CountByID migrated from three sites:
//   - cmd/gateway/ldap_sync_service.go
//   - cmd/gateway/auth_endpoints.go
//   - cmd/gateway/user_management_service_mutations.go
//
// SQL preserved verbatim.
func (r *UserSQL) CountByID(ctx context.Context, userID string) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM users WHERE id = $1",
		userID,
	).Scan(&n)
	return n, err
}

// GetOldestAdminID migrated from the two notification-health-monitor
// sites in cmd/gateway/notification_health_monitor.go. SQL preserved
// verbatim including the role='admin' literal and the
// ORDER BY created_at ASC LIMIT 1 tail.
func (r *UserSQL) GetOldestAdminID(ctx context.Context) (string, error) {
	var id string
	err := r.db.QueryRowContext(ctx,
		`SELECT id FROM users WHERE role = 'admin' ORDER BY created_at ASC LIMIT 1`,
	).Scan(&id)
	return id, err
}

// --- system auth seeder (auth_seeder.go) ---

// InsertSeededUser -- createNewUser. SQL preserved verbatim (7 values
// variadic).
func (r *UserSQL) InsertSeededUser(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO users (
			id, email, password_hash, role, first_name, last_name,
			is_active, mfa_enabled, totp_enabled, passkey_enabled,
			failed_attempts, password_changed_at, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, false, false, false, 0,
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		)
	`, args...)
	return err
}

// UpdateSeededUser -- updateExistingUser. SQL preserved verbatim (5 values
// variadic; intentionally does NOT touch password).
func (r *UserSQL) UpdateSeededUser(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE users
		SET role = $1, first_name = $2, last_name = $3,
		    is_active = $4, updated_at = CURRENT_TIMESTAMP
		WHERE id = $5
	`, args...)
	return err
}

// DeleteOldAuthAuditLogs -- CleanupOldAuditLogs. SQL preserved verbatim.
func (r *UserSQL) DeleteOldAuthAuditLogs(ctx context.Context) (sql.Result, error) {
	return r.db.ExecContext(ctx, `
		DELETE FROM auth_audit_log
		WHERE created_at < CURRENT_TIMESTAMP - INTERVAL '90 days'
	`)
}

// ListUserCountsByRoleRows -- GetUserStats role breakdown. SQL preserved
// verbatim.
func (r *UserSQL) ListUserCountsByRoleRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT role, COUNT(*) as count
		FROM users
		WHERE is_active = true
		GROUP BY role
		ORDER BY count DESC
	`)
}

// UnlockExpiredAccounts -- RunDailyMaintenance unlock. SQL preserved verbatim.
func (r *UserSQL) UnlockExpiredAccounts(ctx context.Context) (sql.Result, error) {
	return r.db.ExecContext(ctx, `
		UPDATE users
		SET failed_attempts = 0, locked_until = NULL
		WHERE locked_until IS NOT NULL
		  AND locked_until < CURRENT_TIMESTAMP
	`)
}

// ActiveUserExists -- HandleCreateAPIKey admin target-user validation. SQL
// preserved verbatim.
func (r *UserSQL) ActiveUserExists(ctx context.Context, userID string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM users WHERE id = $1 AND is_active = true)`,
		userID,
	).Scan(&exists)
	return exists, err
}

// GetPasswordHash -- ChangePassword current-hash read. SQL preserved verbatim
// (hash opaque; bcrypt comparison stays in the handler).
func (r *UserSQL) GetPasswordHash(ctx context.Context, userID string) (string, error) {
	var hash string
	err := r.db.QueryRowContext(ctx,
		`SELECT password_hash FROM users WHERE id = $1`, userID).Scan(&hash)
	return hash, err
}

// UpdatePasswordHash -- ChangePassword write. SQL preserved verbatim.
func (r *UserSQL) UpdatePasswordHash(ctx context.Context, hash, userID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE users
		SET password_hash = $1, password_changed_at = NOW(), updated_at = NOW()
		WHERE id = $2
	`, hash, userID)
	return err
}

// SetPasswordResetToken stores a reset token with a fixed 1-hour expiry for an
// ACTIVE user matched by email. Returns rows affected (0 = no such active user,
// so callers can stay silent without leaking account existence).
func (r *UserSQL) SetPasswordResetToken(ctx context.Context, token, email string) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE users
		SET password_reset_token = $1,
		    password_reset_expires = NOW() + interval '1 hour',
		    updated_at = NOW()
		WHERE LOWER(email) = LOWER($2) AND is_active = true
	`, token, email)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// GetUserByValidResetToken returns the id+email of the user holding a non-expired
// reset token (sql.ErrNoRows when none match).
func (r *UserSQL) GetUserByValidResetToken(ctx context.Context, token string) (userID, email string, err error) {
	err = r.db.QueryRowContext(ctx, `
		SELECT id, email FROM users
		WHERE password_reset_token = $1 AND password_reset_expires > NOW()
	`, token).Scan(&userID, &email)
	return userID, email, err
}

// ResetPasswordWithToken sets a new password hash and clears the reset token and
// any lockout for the given user.
func (r *UserSQL) ResetPasswordWithToken(ctx context.Context, hash, userID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE users
		SET password_hash = $1, password_reset_token = NULL, password_reset_expires = NULL,
		    failed_attempts = 0, locked_until = NULL, password_changed_at = NOW(), updated_at = NOW()
		WHERE id = $2
	`, hash, userID)
	return err
}

// GetUserProfileRow -- GetUserProfile. SQL preserved verbatim (correlated
// oauth_enabled subquery included).
func (r *UserSQL) GetUserProfileRow(ctx context.Context, userID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT u.id, u.email, u.first_name, u.last_name, u.avatar, u.role, u.is_active,
		       u.mfa_enabled, u.totp_enabled, u.passkey_enabled,
		       (SELECT COUNT(*) FROM user_oauth_accounts WHERE user_id = u.id AND account_status = 'active') > 0 as oauth_enabled,
		       u.created_at, u.updated_at
		FROM users u
		WHERE u.id = $1
	`, userID)
}

// UpdateUserProfile -- UpdateUserProfile. SQL preserved verbatim.
func (r *UserSQL) UpdateUserProfile(ctx context.Context, firstName, lastName, email, userID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE users
		SET first_name = $1, last_name = $2, email = $3, updated_at = NOW()
		WHERE id = $4
	`, firstName, lastName, email, userID)
	return err
}
