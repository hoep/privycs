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
