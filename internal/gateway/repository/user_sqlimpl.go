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
