package repository

import (
	"context"
	"database/sql"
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
			COALESCE(cleanup_disk_warning_percent, 80)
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
