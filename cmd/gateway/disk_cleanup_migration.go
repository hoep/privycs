package main

import (
	"context"
	"database/sql"

	"github.com/hoep/privycs/pkg/logger"
)

// ensureDiskCleanupSchema adds disk cleanup columns to server_settings
func ensureDiskCleanupSchema(db *sql.DB) {
	columns := []string{
		// Guarantee the singleton row exists so ADD COLUMN ... DEFAULT
		// actually backfills the new columns (the baseline creates the
		// table but seeds no id=1 row; every other column is nullable or
		// defaulted, so this INSERT cannot fail).
		"INSERT INTO server_settings (id) VALUES (1) ON CONFLICT (id) DO NOTHING",
		"ALTER TABLE server_settings ADD COLUMN IF NOT EXISTS cleanup_suricata_days INTEGER DEFAULT 3",
		"ALTER TABLE server_settings ADD COLUMN IF NOT EXISTS cleanup_openvpn_days INTEGER DEFAULT 7",
		"ALTER TABLE server_settings ADD COLUMN IF NOT EXISTS cleanup_postgresql_days INTEGER DEFAULT 7",
		"ALTER TABLE server_settings ADD COLUMN IF NOT EXISTS cleanup_web_backups_keep INTEGER DEFAULT 3",
		"ALTER TABLE server_settings ADD COLUMN IF NOT EXISTS cleanup_suricata_stats_max_mb INTEGER DEFAULT 500",
		"ALTER TABLE server_settings ADD COLUMN IF NOT EXISTS cleanup_postgresql_max_mb INTEGER DEFAULT 200",
		"ALTER TABLE server_settings ADD COLUMN IF NOT EXISTS cleanup_openvpn_max_mb INTEGER DEFAULT 100",
		"ALTER TABLE server_settings ADD COLUMN IF NOT EXISTS cleanup_journal_max_mb INTEGER DEFAULT 200",
		"ALTER TABLE server_settings ADD COLUMN IF NOT EXISTS cleanup_disk_warning_percent INTEGER DEFAULT 80",
		"ALTER TABLE server_settings ADD COLUMN IF NOT EXISTS cleanup_auto_enabled BOOLEAN DEFAULT true",
		"ALTER TABLE server_settings ADD COLUMN IF NOT EXISTS cleanup_auto_hour INTEGER DEFAULT 4",
		"ALTER TABLE server_settings ADD COLUMN IF NOT EXISTS cleanup_last_run TIMESTAMP WITH TIME ZONE",
		"ALTER TABLE server_settings ADD COLUMN IF NOT EXISTS cleanup_last_result TEXT",
	}

	for _, col := range columns {
		if _, err := db.ExecContext(context.Background(), col); err != nil {
			logger.Info("[DiskCleanup] Migration warning: %v", err)
		}
	}

	logger.Info("[DiskCleanup] Schema migration completed")
}
