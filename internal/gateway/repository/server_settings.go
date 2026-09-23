package repository

import (
	"context"
	"database/sql"
)

// ServerSettingsRepository covers SQL against the singleton
// server_settings row (id = 1) -- specifically the disk-cleanup
// configuration columns (cleanup_*) read and written by
// cmd/gateway/disk_cleanup_api.go.
//
// Scope (Phase 2.29): the fourteen inline-SQL sites in
// disk_cleanup_api.go. The per-field setters are deliberately
// distinct methods (one per column) rather than a single
// column-name-parameterized update: the source had eight static
// literal UPDATE statements, and a dynamic-column variant would
// introduce SQL-identifier interpolation where none existed. The
// column identity is the contract, not a parameter.
type ServerSettingsRepository interface {
	// GetCleanupConfigFullRow returns *sql.Row with the 10-col
	// cleanup config projection INCLUDING cleanup_last_run::text and
	// cleanup_last_result, used by HandleGetDiskCleanup. COALESCE
	// defaults preserved verbatim. Pattern-D row-handoff.
	GetCleanupConfigFullRow(ctx context.Context) *sql.Row

	// GetCleanupConfigRow returns *sql.Row with the 6-col cleanup
	// config projection (no last_run / last_result), used by the
	// cleanup-run paths that only need the thresholds. Pattern-D
	// row-handoff.
	GetCleanupConfigRow(ctx context.Context) *sql.Row

	// GetCleanupAutoEnabled returns COALESCE(cleanup_auto_enabled,
	// true) -- the scheduled-cleanup gate.
	GetCleanupAutoEnabled(ctx context.Context) (bool, error)

	// GetSystemLogLevel returns the operator-configured log level from
	// system_log_level, or "" when unset. See cmd/gateway/log_level_runtime.go
	// for the startup precedence this feeds.
	GetSystemLogLevel(ctx context.Context) (string, error)

	// Per-column setters (HandleUpdateDiskCleanup). Each updates
	// exactly one cleanup_* column on the id=1 singleton.
	SetCleanupSuricataDays(ctx context.Context, v int) error
	SetCleanupOpenVPNDays(ctx context.Context, v int) error
	SetCleanupPostgreSQLDays(ctx context.Context, v int) error
	SetCleanupWebBackupsKeep(ctx context.Context, v int) error
	SetCleanupSuricataStatsMaxMB(ctx context.Context, v int) error
	SetCleanupDiskWarningPercent(ctx context.Context, v int) error
	SetCleanupAutoEnabled(ctx context.Context, v bool) error
	SetCleanupAutoHour(ctx context.Context, v int) error

	// SetCleanupLastResultNow writes cleanup_last_run = NOW() +
	// cleanup_last_result. Used by the manual-trigger background
	// goroutine.
	SetCleanupLastResultNow(ctx context.Context, summary string) error

	// SetCleanupLastRunAndResult writes cleanup_last_run = $1 +
	// cleanup_last_result = $2. Used by the scheduled-cleanup path
	// which supplies an explicit timestamp. Distinct from
	// SetCleanupLastResultNow (literal NOW() vs bound timestamp).
	SetCleanupLastRunAndResult(ctx context.Context, lastRun interface{}, summary string) error

	// UpdateBackupMountField patches one backup_mount_* column of the
	// id=1 row (column validated against backupMountUpdatableColumns).
	// Collapses the 9 single-column UPDATE sites of
	// HandleUpdateBackupMount.
	UpdateBackupMountField(ctx context.Context, column string, value interface{}) error
	// SetBackupLocation writes backup_location (the three identical
	// mount/unmount updates).
	SetBackupLocation(ctx context.Context, location string) error

	// GetBackupLocationRow returns *sql.Row with the raw backup_location
	// column of the id=1 singleton (no COALESCE -- the caller applies its
	// own /var/backups/privycs fallback on NULL/empty). Pattern-D row-handoff.
	GetBackupLocationRow(ctx context.Context) *sql.Row

	// GetBackupLocationOrDefault returns the backup_location of the id=1
	// singleton COALESCEd to '/var/backups/privycs' in SQL. Distinct from
	// GetBackupLocationRow, which returns the raw column for callers that
	// apply their own fallback.
	GetBackupLocationOrDefault(ctx context.Context) (string, error)

	// GetBackupScheduleRow returns the 13-col auto-backup config
	// projection (HandleGetBackupSchedule). Pattern-D row-handoff.
	GetBackupScheduleRow(ctx context.Context) *sql.Row
	// UpdateBackupScheduleField patches one backup-schedule column of the
	// id=1 row (validated against backupScheduleUpdatableColumns).
	UpdateBackupScheduleField(ctx context.Context, column string, value interface{}) error

	// GetBackupSchedulerConfigRow returns the 10-col runtime config the
	// BackupScheduler worker reads (automatic-backups flag, per-target
	// retention COALESCEd, location, schedule hour/minute, include flags).
	// Pattern-D row-handoff. Distinct from GetBackupScheduleRow (the 13-col
	// API projection).
	GetBackupSchedulerConfigRow(ctx context.Context) *sql.Row
	// SetBackupLastRunStatus stamps backup_last_run = NOW() and writes the
	// last status + error on the id=1 row (BackupScheduler.updateStatus).
	SetBackupLastRunStatus(ctx context.Context, status, errMsg string) error

	// GetServerSettingsRow returns the 14-column server_settings id=1 projection
	// behind the settings API GET handler. Pattern-D row-handoff (caller maps
	// sql.Null* into the ServerSettings DTO).
	GetServerSettingsRow(ctx context.Context) *sql.Row

	// GetBackupMountConfigRow returns the 11-column backup_mount_* config of the
	// id=1 singleton (all COALESCEd to defaults) -- the BackupMountService load.
	// Pattern-D row-handoff; the encrypted password/ssh-key columns stay opaque.
	GetBackupMountConfigRow(ctx context.Context) *sql.Row
}
