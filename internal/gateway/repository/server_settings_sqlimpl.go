package repository

import (
	"context"
	"database/sql"
	"fmt"
)

// ServerSettingsSQL is the production *sql.DB-backed
// ServerSettingsRepository.
type ServerSettingsSQL struct {
	db *sql.DB
}

// NewServerSettingsSQL returns a ServerSettingsSQL bound to the given
// *sql.DB.
func NewServerSettingsSQL(db *sql.DB) *ServerSettingsSQL {
	return &ServerSettingsSQL{db: db}
}

// GetCleanupConfigFullRow migrated from
// cmd/gateway/disk_cleanup_api.go's HandleGetDiskCleanup. SQL
// preserved verbatim including the cleanup_last_run::text cast.
func (r *ServerSettingsSQL) GetCleanupConfigFullRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(cleanup_suricata_days, 3),
			COALESCE(cleanup_openvpn_days, 7),
			COALESCE(cleanup_postgresql_days, 7),
			COALESCE(cleanup_web_backups_keep, 3),
			COALESCE(cleanup_suricata_stats_max_mb, 500),
			COALESCE(cleanup_disk_warning_percent, 80),
			COALESCE(cleanup_postgresql_max_mb, 200),
			COALESCE(cleanup_openvpn_max_mb, 100),
			COALESCE(cleanup_journal_max_mb, 200),
			COALESCE(cleanup_auto_enabled, true),
			COALESCE(cleanup_auto_hour, 4),
			cleanup_last_run::text,
			cleanup_last_result
		FROM server_settings WHERE id = 1
	`)
}

// GetCleanupConfigRow migrated from two sites in
// cmd/gateway/disk_cleanup_api.go (HandleTriggerDiskCleanup +
// runScheduledDiskCleanup config loads). SQL preserved verbatim.
func (r *ServerSettingsSQL) GetCleanupConfigRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(cleanup_suricata_days, 3),
			COALESCE(cleanup_openvpn_days, 7),
			COALESCE(cleanup_postgresql_days, 7),
			COALESCE(cleanup_web_backups_keep, 3),
			COALESCE(cleanup_suricata_stats_max_mb, 500),
			COALESCE(cleanup_disk_warning_percent, 80),
			COALESCE(cleanup_postgresql_max_mb, 200),
			COALESCE(cleanup_openvpn_max_mb, 100),
			COALESCE(cleanup_journal_max_mb, 200)
		FROM server_settings WHERE id = 1
	`)
}

// GetCleanupAutoEnabled migrated from
// cmd/gateway/disk_cleanup_api.go's runScheduledDiskCleanup gate.
// SQL preserved verbatim.
func (r *ServerSettingsSQL) GetCleanupAutoEnabled(ctx context.Context) (bool, error) {
	var enabled bool
	err := r.db.QueryRowContext(ctx,
		"SELECT COALESCE(cleanup_auto_enabled, true) FROM server_settings WHERE id = 1").Scan(&enabled)
	return enabled, err
}

// GetSystemLogLevel returns the operator-configured log level, or an empty
// string when the singleton row is absent or the column is NULL. An empty string
// means "not configured" -- the caller keeps the level it booted with rather than
// guessing one.
func (r *ServerSettingsSQL) GetSystemLogLevel(ctx context.Context) (string, error) {
	var level sql.NullString
	err := r.db.QueryRowContext(ctx,
		"SELECT system_log_level FROM server_settings WHERE id = 1").Scan(&level)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return level.String, err
}

func (r *ServerSettingsSQL) SetCleanupSuricataDays(ctx context.Context, v int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE server_settings SET cleanup_suricata_days = $1 WHERE id = 1", v)
	return err
}

func (r *ServerSettingsSQL) SetCleanupOpenVPNDays(ctx context.Context, v int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE server_settings SET cleanup_openvpn_days = $1 WHERE id = 1", v)
	return err
}

func (r *ServerSettingsSQL) SetCleanupPostgreSQLDays(ctx context.Context, v int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE server_settings SET cleanup_postgresql_days = $1 WHERE id = 1", v)
	return err
}

func (r *ServerSettingsSQL) SetCleanupWebBackupsKeep(ctx context.Context, v int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE server_settings SET cleanup_web_backups_keep = $1 WHERE id = 1", v)
	return err
}

func (r *ServerSettingsSQL) SetCleanupSuricataStatsMaxMB(ctx context.Context, v int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE server_settings SET cleanup_suricata_stats_max_mb = $1 WHERE id = 1", v)
	return err
}

func (r *ServerSettingsSQL) SetCleanupPostgreSQLMaxMB(ctx context.Context, v int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE server_settings SET cleanup_postgresql_max_mb = $1 WHERE id = 1", v)
	return err
}

func (r *ServerSettingsSQL) SetCleanupOpenVPNMaxMB(ctx context.Context, v int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE server_settings SET cleanup_openvpn_max_mb = $1 WHERE id = 1", v)
	return err
}

func (r *ServerSettingsSQL) SetCleanupJournalMaxMB(ctx context.Context, v int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE server_settings SET cleanup_journal_max_mb = $1 WHERE id = 1", v)
	return err
}

func (r *ServerSettingsSQL) SetCleanupDiskWarningPercent(ctx context.Context, v int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE server_settings SET cleanup_disk_warning_percent = $1 WHERE id = 1", v)
	return err
}

func (r *ServerSettingsSQL) SetCleanupAutoEnabled(ctx context.Context, v bool) error {
	_, err := r.db.ExecContext(ctx, "UPDATE server_settings SET cleanup_auto_enabled = $1 WHERE id = 1", v)
	return err
}

func (r *ServerSettingsSQL) SetCleanupAutoHour(ctx context.Context, v int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE server_settings SET cleanup_auto_hour = $1 WHERE id = 1", v)
	return err
}

// SetCleanupLastResultNow migrated from
// cmd/gateway/disk_cleanup_api.go's manual-trigger goroutine. SQL
// preserved verbatim including the literal NOW().
func (r *ServerSettingsSQL) SetCleanupLastResultNow(ctx context.Context, summary string) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE server_settings SET cleanup_last_run = NOW(), cleanup_last_result = $1 WHERE id = 1", summary)
	return err
}

// SetCleanupLastRunAndResult migrated from
// cmd/gateway/disk_cleanup_api.go's runScheduledDiskCleanup result
// write. SQL preserved verbatim (explicit timestamp, not NOW()).
func (r *ServerSettingsSQL) SetCleanupLastRunAndResult(ctx context.Context, lastRun interface{}, summary string) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE server_settings SET cleanup_last_run = $1, cleanup_last_result = $2 WHERE id = 1", lastRun, summary)
	return err
}

// backupMountUpdatableColumns is the fixed allowlist of backup_mount_*
// columns HandleUpdateBackupMount patches one at a time. It bounds the
// column name interpolated into UpdateBackupMountField so the formatted
// SQL never carries a caller-supplied identifier.
var backupMountUpdatableColumns = map[string]bool{
	"backup_mount_enabled":            true,
	"backup_mount_type":               true,
	"backup_mount_server":             true,
	"backup_mount_share":              true,
	"backup_mount_username":           true,
	"backup_mount_password_encrypted": true,
	"backup_mount_ssh_key_encrypted":  true,
	"backup_mount_options":            true,
	"backup_mount_point":              true,
}

// UpdateBackupMountField migrated from cmd/gateway/backup_mount_api.go's
// HandleUpdateBackupMount (9 single-column UPDATE sites collapsed into
// one). The column is validated against backupMountUpdatableColumns
// before interpolation; value binds as $1.
func (r *ServerSettingsSQL) UpdateBackupMountField(ctx context.Context, column string, value interface{}) error {
	if !backupMountUpdatableColumns[column] {
		return fmt.Errorf("server_settings: backup-mount column %q is not updatable", column)
	}
	// #nosec G201 -- column is constrained to the backupMountUpdatableColumns allowlist above; never caller-supplied free text
	q := fmt.Sprintf("UPDATE server_settings SET %s = $1 WHERE id = 1", column)
	_, err := r.db.ExecContext(ctx, q, value)
	return err
}

// SetBackupLocation migrated from cmd/gateway/backup_mount_api.go's
// mount/unmount handlers. SQL preserved verbatim (the three identical
// backup_location updates collapse to this one method).
func (r *ServerSettingsSQL) SetBackupLocation(ctx context.Context, location string) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE server_settings SET backup_location = $1 WHERE id = 1", location)
	return err
}

// GetBackupLocationRow migrated from cmd/gateway/backup_restore_api.go's
// getBackupLocation. SQL preserved verbatim.
func (r *ServerSettingsSQL) GetBackupLocationRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, "SELECT backup_location FROM server_settings WHERE id = 1")
}

// GetBackupLocationOrDefault migrated from cmd/gateway/gateway_backup_api.go's
// getActiveBackupDir. SQL preserved verbatim (COALESCE default in-query).
func (r *ServerSettingsSQL) GetBackupLocationOrDefault(ctx context.Context) (string, error) {
	var loc string
	err := r.db.QueryRowContext(ctx,
		"SELECT COALESCE(backup_location, '/var/backups/privycs') FROM server_settings WHERE id = 1").Scan(&loc)
	return loc, err
}

// GetBackupScheduleRow migrated from cmd/gateway/backup_schedule_api.go's
// HandleGetBackupSchedule. SQL preserved verbatim (13-col projection with
// COALESCE defaults + the retention fallbacks to backup_retention).
// Pattern-D row-handoff.
func (r *ServerSettingsSQL) GetBackupScheduleRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COALESCE(backup_automatic_backups, true),
			COALESCE(backup_retention_db, backup_retention, '30'),
			COALESCE(backup_retention_gateway, backup_retention, '30'),
			COALESCE(backup_retention_agents, backup_retention, '30'),
			COALESCE(backup_location, '/var/backups/privycs'),
			COALESCE(backup_schedule_hour, 3),
			COALESCE(backup_schedule_minute, 0),
			COALESCE(backup_include_db, true),
			COALESCE(backup_include_gateway, true),
			COALESCE(backup_include_agents, true),
			to_char(backup_last_run AT TIME ZONE current_setting('TimeZone') AT TIME ZONE 'UTC',
				'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
			backup_last_status,
			backup_last_error,
			COALESCE(backup_db_scope, 'full')
		FROM server_settings WHERE id = 1
	`)
}

// backupScheduleUpdatableColumns is the fixed allowlist of columns
// HandleUpdateBackupSchedule patches one at a time. Bounds the column
// name interpolated into UpdateBackupScheduleField.
var backupScheduleUpdatableColumns = map[string]bool{
	"backup_automatic_backups": true,
	"backup_retention_db":      true,
	"backup_retention_gateway": true,
	"backup_retention_agents":  true,
	"backup_schedule_hour":     true,
	"backup_schedule_minute":   true,
	"backup_include_db":        true,
	"backup_include_gateway":   true,
	"backup_include_agents":    true,
	"backup_location":          true,
	"backup_db_scope":          true,
	// Configuration snapshot: cadence in minutes (0 = off) and its own
	// retention. Separate from backup_retention_db because snapshots live in
	// their own file-name bucket and arrive far more often.
	"backup_config_snapshot_minutes": true,
	"backup_config_retention_days":   true,
}

// UpdateBackupScheduleField migrated from
// cmd/gateway/backup_schedule_api.go's HandleUpdateBackupSchedule (10
// single-column UPDATE sites collapsed into one). column validated
// against backupScheduleUpdatableColumns before interpolation; value
// binds as $1.
func (r *ServerSettingsSQL) UpdateBackupScheduleField(ctx context.Context, column string, value interface{}) error {
	if !backupScheduleUpdatableColumns[column] {
		return fmt.Errorf("server_settings: backup-schedule column %q is not updatable", column)
	}
	// #nosec G201 -- column is constrained to the backupScheduleUpdatableColumns allowlist above; never caller-supplied free text
	q := fmt.Sprintf("UPDATE server_settings SET %s = $1 WHERE id = 1", column)
	_, err := r.db.ExecContext(ctx, q, value)
	return err
}

// GetBackupSchedulerConfigRow -- BackupScheduler.readConfig. SQL preserved
// verbatim.
func (r *ServerSettingsSQL) GetBackupSchedulerConfigRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT backup_automatic_backups,
			COALESCE(backup_retention_db, backup_retention, '30'),
			COALESCE(backup_retention_gateway, backup_retention, '30'),
			COALESCE(backup_retention_agents, backup_retention, '30'),
			backup_location,
			backup_schedule_hour, backup_schedule_minute,
			backup_include_db, backup_include_gateway, backup_include_agents,
			COALESCE(backup_db_scope, 'full')
		FROM server_settings WHERE id = 1`)
}

// SetBackupLastRunStatus -- BackupScheduler.updateStatus. SQL preserved
// verbatim.
func (r *ServerSettingsSQL) SetBackupLastRunStatus(ctx context.Context, status, errMsg string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE server_settings SET backup_last_run = NOW(), backup_last_status = $1, backup_last_error = $2 WHERE id = 1`,
		status, errMsg)
	return err
}

// GetServerSettingsRow -- settings API HandleGetServerSettings load. SQL
// preserved verbatim.
func (r *ServerSettingsSQL) GetServerSettingsRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, system_hostname, system_timezone, system_log_level,
		       network_primary_dns, network_secondary_dns, network_default_gateway,
		       security_firewall_enabled, security_auto_updates, security_ssh_key_auth,
		       backup_automatic_backups, backup_retention, backup_location,
		       updated_at
		FROM server_settings
		WHERE id = 1
	`)
}

// GetBackupMountConfigRow -- BackupMountService config load. SQL preserved
// verbatim.
func (r *ServerSettingsSQL) GetBackupMountConfigRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `SELECT
		COALESCE(backup_mount_enabled, false),
		COALESCE(backup_mount_type, ''),
		COALESCE(backup_mount_server, ''),
		COALESCE(backup_mount_share, ''),
		COALESCE(backup_mount_username, ''),
		COALESCE(backup_mount_password_encrypted, ''),
		COALESCE(backup_mount_ssh_key_encrypted, ''),
		COALESCE(backup_mount_options, ''),
		COALESCE(backup_mount_point, '/mnt/privycs-backup'),
		COALESCE(backup_mount_status, ''),
		COALESCE(backup_mount_last_error, '')
	FROM server_settings WHERE id = 1`)
}

// CleanupSettingsUpdate carries a partial disk-cleanup settings update; nil
// fields keep their stored value.
type CleanupSettingsUpdate struct {
	SuricataDays       *int
	OpenVPNDays        *int
	PostgreSQLDays     *int
	WebBackupsKeep     *int
	SuricataStatsMaxMB *int
	PostgreSQLMaxMB    *int
	OpenVPNMaxMB       *int
	JournalMaxMB       *int
	DiskWarningPercent *int
	AutoEnabled        *bool
	AutoHour           *int
}

// UpdateCleanupSettings writes a partial disk-cleanup settings update in one
// statement, so a request either stores all of its fields or none.
func (r *ServerSettingsSQL) UpdateCleanupSettings(ctx context.Context, u CleanupSettingsUpdate) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE server_settings SET
			cleanup_suricata_days         = COALESCE($1, cleanup_suricata_days),
			cleanup_openvpn_days          = COALESCE($2, cleanup_openvpn_days),
			cleanup_postgresql_days       = COALESCE($3, cleanup_postgresql_days),
			cleanup_web_backups_keep      = COALESCE($4, cleanup_web_backups_keep),
			cleanup_suricata_stats_max_mb = COALESCE($5, cleanup_suricata_stats_max_mb),
			cleanup_postgresql_max_mb     = COALESCE($6, cleanup_postgresql_max_mb),
			cleanup_openvpn_max_mb        = COALESCE($7, cleanup_openvpn_max_mb),
			cleanup_journal_max_mb        = COALESCE($8, cleanup_journal_max_mb),
			cleanup_disk_warning_percent  = COALESCE($9, cleanup_disk_warning_percent),
			cleanup_auto_enabled          = COALESCE($10, cleanup_auto_enabled),
			cleanup_auto_hour             = COALESCE($11, cleanup_auto_hour)
		WHERE id = 1`,
		u.SuricataDays, u.OpenVPNDays, u.PostgreSQLDays, u.WebBackupsKeep,
		u.SuricataStatsMaxMB, u.PostgreSQLMaxMB, u.OpenVPNMaxMB, u.JournalMaxMB,
		u.DiskWarningPercent, u.AutoEnabled, u.AutoHour)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// GetCleanupScheduleRow returns cleanup_auto_enabled, cleanup_auto_hour and
// cleanup_last_run (NULL when the cleanup never ran) for the daily
// disk-cleanup scheduler.
func (r *ServerSettingsSQL) GetCleanupScheduleRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COALESCE(cleanup_auto_enabled, true), COALESCE(cleanup_auto_hour, 4), cleanup_last_run
		FROM server_settings WHERE id = 1`)
}

// GetGeoMaxMindCredentialsRow returns geo_maxmind_account_id and the stored
// (encrypted) license key; the caller scans the key into an
// EncryptedString, which decrypts it.
func (r *ServerSettingsSQL) GetGeoMaxMindCredentialsRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COALESCE(geo_maxmind_account_id, ''), COALESCE(geo_maxmind_license_key_encrypted, '')
		FROM server_settings WHERE id = 1`)
}

// SetGeoMaxMindCredentials stores the MaxMind account ID and, when
// licenseKey is non-nil, the license key (an EncryptedString encrypts it;
// an empty value clears it). A nil licenseKey keeps the stored key.
func (r *ServerSettingsSQL) SetGeoMaxMindCredentials(ctx context.Context, accountID string, licenseKey interface{}) error {
	var res sql.Result
	var err error
	if licenseKey == nil {
		res, err = r.db.ExecContext(ctx,
			`UPDATE server_settings SET geo_maxmind_account_id = $1 WHERE id = 1`, accountID)
	} else {
		res, err = r.db.ExecContext(ctx,
			`UPDATE server_settings SET geo_maxmind_account_id = $1, geo_maxmind_license_key_encrypted = $2 WHERE id = 1`,
			accountID, licenseKey)
	}
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return nil
}
