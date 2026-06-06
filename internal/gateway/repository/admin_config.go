package repository

import (
	"context"
	"database/sql"
)

// AdminConfigRepository covers SQL access to singleton-style admin
// configuration tables (currently ldap_configurations, with smtp_*
// and similar to follow as they are migrated out of cmd/gateway).
//
// "Singleton-style" means the table holds at most one logical row per
// type and is keyed either by a hard-coded id (id = 1) or by a small,
// integer-typed primary key.
//
// Scope: cmd/gateway/ldap_sync_service.go currently inlines two
// statements that fit this seam (start-sync / end-sync flag toggle on
// id = 1). The method-set growth policy mirrors the other repositories
// in this package -- one method per consolidated cmd/gateway call
// site, SQL preserved verbatim, audits diff-clean per PR.
type AdminConfigRepository interface {
	// SetLDAPSyncRunning toggles ldap_configurations.sync_running for
	// the singleton row (id = 1). Called twice in cmd/gateway/
	// ldap_sync_service.go: once at the start of a sync (true) and
	// once in a deferred cleanup (false). Both sites are fire-and-
	// forget at the call site -- a transient failure must not stop
	// the sync attempt itself.
	SetLDAPSyncRunning(ctx context.Context, running bool) error

	// SetBackupMountStatus updates the backup-mount status/error
	// columns on the server_settings singleton row (id = 1). Called
	// from cmd/gateway/backup_mount_service.go's updateMountStatus
	// helper. lastError may be empty when status is "mounted" /
	// "unmounted".
	SetBackupMountStatus(ctx context.Context, status, lastError string) error

	// SetBackupLocation writes server_settings.backup_location on the
	// singleton row (id = 1). Used by the mount-success branch in
	// cmd/gateway/backup_mount_service.go to record where backups
	// should land. Fire-and-forget at the call site.
	SetBackupLocation(ctx context.Context, mountPoint string) error

	// DeleteSMTPConfiguration removes an smtp_configurations row by id.
	// configID is a UUID-string (the table uses TEXT/UUID for its
	// primary key, not INTEGER). Returns sql.Result so callers can
	// inspect RowsAffected (the smtp delete handler does, to emit a
	// 404 when no row matched).
	DeleteSMTPConfiguration(ctx context.Context, configID string) (sql.Result, error)

	// --- smtp_configurations full CRUD (smtp_config.go) ---

	// ListSMTPConfigurationsRows returns all smtp_configurations (without
	// the password column) ordered by is_default, name (Pattern-D).
	ListSMTPConfigurationsRows(ctx context.Context) (*sql.Rows, error)
	// GetSMTPConfigurationRow returns one smtp_configurations row including
	// password_encrypted (Pattern-D). The caller scans the password column
	// into an EncryptedString, which decrypts transparently -- the repo
	// only hands back the opaque stored value.
	GetSMTPConfigurationRow(ctx context.Context, configID string) *sql.Row
	// InsertSMTPConfiguration inserts one smtp_configurations row (23 values
	// variadic). The password arg is an EncryptedString driver.Valuer that
	// encrypts at the driver boundary -- the repo never sees plaintext.
	InsertSMTPConfiguration(ctx context.Context, args ...interface{}) error
	// UpdateSMTPConfigurationWithPassword updates all columns including
	// password_encrypted (22 values variadic). Distinct from the no-password
	// variant by the password_encrypted/encryption_key_id columns.
	UpdateSMTPConfigurationWithPassword(ctx context.Context, args ...interface{}) (sql.Result, error)
	// UpdateSMTPConfigurationWithoutPassword updates all columns except the
	// password (20 values variadic).
	UpdateSMTPConfigurationWithoutPassword(ctx context.Context, args ...interface{}) (sql.Result, error)
	// CountActiveEmailQueueForConfigRow returns the count of pending/sending
	// email_queue rows referencing a config, to block deletes (Pattern-D).
	CountActiveEmailQueueForConfigRow(ctx context.Context, configID string) *sql.Row
	// SetSMTPTestStatus writes last_tested_at/test_status/test_error_message
	// after a connection test.
	SetSMTPTestStatus(ctx context.Context, args ...interface{}) error
}
