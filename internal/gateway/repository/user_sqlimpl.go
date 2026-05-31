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
