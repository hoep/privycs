package repository

import (
	"context"
	"database/sql"
)

// AdminConfigSQL is the production *sql.DB-backed AdminConfigRepository.
type AdminConfigSQL struct {
	db *sql.DB
}

// NewAdminConfigSQL returns an AdminConfigSQL bound to the given *sql.DB.
func NewAdminConfigSQL(db *sql.DB) *AdminConfigSQL {
	return &AdminConfigSQL{db: db}
}

// SetLDAPSyncRunning migrated from cmd/gateway/ldap_sync_service.go
// (start-of-sync and deferred end-of-sync sites). SQL preserved
// verbatim except for one consolidation tweak: the originals embedded
// the boolean literally (SET sync_running = true / false), this method
// uses a placeholder ($1) so a single method covers both sites. The
// bound parameter still resolves to a Postgres boolean -- behavior is
// identical from the database's perspective. Other clauses (NOW(),
// id = 1 singleton key) are unchanged.
func (r *AdminConfigSQL) SetLDAPSyncRunning(ctx context.Context, running bool) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE ldap_configurations SET sync_running = $1, updated_at = NOW() WHERE id = 1`,
		running,
	)
	return err
}

// SetBackupMountStatus migrated from cmd/gateway/backup_mount_service.go's
// updateMountStatus helper. SQL preserved verbatim including the
// id = 1 singleton key.
func (r *AdminConfigSQL) SetBackupMountStatus(ctx context.Context, status, lastError string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE server_settings SET backup_mount_status = $1, backup_mount_last_error = $2 WHERE id = 1`,
		status, lastError,
	)
	return err
}

// SetBackupLocation migrated from cmd/gateway/backup_mount_service.go's
// mount-success branch. SQL preserved verbatim including the id = 1
// singleton key.
func (r *AdminConfigSQL) SetBackupLocation(ctx context.Context, mountPoint string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE server_settings SET backup_location = $1 WHERE id = 1`,
		mountPoint,
	)
	return err
}

// DeleteSMTPConfiguration migrated from cmd/gateway/smtp_config.go's
// HandleDeleteSMTPConfig. Returns sql.Result so the call site can
// translate RowsAffected = 0 into HTTP 404. SQL preserved verbatim.
func (r *AdminConfigSQL) DeleteSMTPConfiguration(ctx context.Context, configID string) (sql.Result, error) {
	return r.db.ExecContext(ctx,
		`DELETE FROM smtp_configurations WHERE id = $1`,
		configID,
	)
}

// --- smtp_configurations full CRUD (smtp_config.go) ---

// ListSMTPConfigurationsRows -- GetSMTPConfigurations. SQL preserved verbatim.
func (r *AdminConfigSQL) ListSMTPConfigurationsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, name, smtp_host, smtp_port, security_type, username,
		       from_email, from_name, reply_to_email, connection_timeout,
		       read_timeout, max_connections, max_emails_per_hour,
		       max_emails_per_day, enabled, is_default, verify_ssl,
		       test_mode, created_at, updated_at, created_by,
		       last_tested_at, test_status, test_error_message
		FROM smtp_configurations
		ORDER BY is_default DESC, name
	`)
}

// GetSMTPConfigurationRow -- GetSMTPConfiguration. SQL preserved verbatim.
func (r *AdminConfigSQL) GetSMTPConfigurationRow(ctx context.Context, configID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, name, smtp_host, smtp_port, security_type, username,
		       password_encrypted, encryption_key_id, from_email, from_name,
		       reply_to_email, connection_timeout, read_timeout, max_connections,
		       max_emails_per_hour, max_emails_per_day, enabled, is_default,
		       verify_ssl, test_mode, created_at, updated_at, created_by,
		       last_tested_at, test_status, test_error_message
		FROM smtp_configurations
		WHERE id = $1
	`, configID)
}

// InsertSMTPConfiguration -- CreateSMTPConfiguration. SQL preserved verbatim
// (23 values variadic; password is an EncryptedString driver.Valuer).
func (r *AdminConfigSQL) InsertSMTPConfiguration(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO smtp_configurations (
			id, name, smtp_host, smtp_port, security_type, username,
			password_encrypted, encryption_key_id, from_email, from_name,
			reply_to_email, connection_timeout, read_timeout, max_connections,
			max_emails_per_hour, max_emails_per_day, enabled, is_default,
			verify_ssl, test_mode, created_at, updated_at, created_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23
		)
	`, args...)
	return err
}

// UpdateSMTPConfigurationWithPassword -- UpdateSMTPConfiguration password
// branch. SQL preserved verbatim (22 values variadic).
func (r *AdminConfigSQL) UpdateSMTPConfigurationWithPassword(ctx context.Context, args ...interface{}) (sql.Result, error) {
	return r.db.ExecContext(ctx, `
		UPDATE smtp_configurations SET
			name = $2, smtp_host = $3, smtp_port = $4, security_type = $5,
			username = $6, password_encrypted = $7, encryption_key_id = $8,
			from_email = $9, from_name = $10, reply_to_email = $11,
			connection_timeout = $12, read_timeout = $13, max_connections = $14,
			max_emails_per_hour = $15, max_emails_per_day = $16, enabled = $17,
			is_default = $18, verify_ssl = $19, test_mode = $20,
			updated_at = $21, updated_by = $22
		WHERE id = $1
	`, args...)
}

// UpdateSMTPConfigurationWithoutPassword -- UpdateSMTPConfiguration
// no-password branch. SQL preserved verbatim (20 values variadic).
func (r *AdminConfigSQL) UpdateSMTPConfigurationWithoutPassword(ctx context.Context, args ...interface{}) (sql.Result, error) {
	return r.db.ExecContext(ctx, `
		UPDATE smtp_configurations SET
			name = $2, smtp_host = $3, smtp_port = $4, security_type = $5,
			username = $6, from_email = $7, from_name = $8, reply_to_email = $9,
			connection_timeout = $10, read_timeout = $11, max_connections = $12,
			max_emails_per_hour = $13, max_emails_per_day = $14, enabled = $15,
			is_default = $16, verify_ssl = $17, test_mode = $18,
			updated_at = $19, updated_by = $20
		WHERE id = $1
	`, args...)
}

// CountActiveEmailQueueForConfigRow -- DeleteSMTPConfiguration usage check.
// SQL preserved verbatim.
func (r *AdminConfigSQL) CountActiveEmailQueueForConfigRow(ctx context.Context, configID string) *sql.Row {
	return r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM email_queue WHERE smtp_config_id = $1 AND status IN ('pending', 'sending')", configID)
}

// SetSMTPTestStatus -- TestSMTPConfiguration status write. SQL preserved
// verbatim.
func (r *AdminConfigSQL) SetSMTPTestStatus(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE smtp_configurations SET last_tested_at = $1, test_status = $2, test_error_message = $3 WHERE id = $4",
		args...)
	return err
}
