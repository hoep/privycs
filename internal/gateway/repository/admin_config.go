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
}
