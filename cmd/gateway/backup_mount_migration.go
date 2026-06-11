package main

import (
	"context"
	"database/sql"

	"github.com/hoep/privycs/pkg/logger"
)

// ensureBackupMountSchema adds remote mount columns to server_settings
func ensureBackupMountSchema(db *sql.DB) {
	columns := []struct {
		name string
		def  string
	}{
		{"backup_mount_enabled", "BOOLEAN DEFAULT false"},
		{"backup_mount_type", "TEXT"},
		{"backup_mount_server", "TEXT"},
		{"backup_mount_share", "TEXT"},
		{"backup_mount_username", "TEXT"},
		{"backup_mount_password_encrypted", "TEXT"},
		{"backup_mount_ssh_key_encrypted", "TEXT"},
		{"backup_mount_options", "TEXT"},
		{"backup_mount_point", "TEXT DEFAULT '/mnt/privycs-backup'"},
		{"backup_mount_status", "TEXT"},
		{"backup_mount_last_error", "TEXT"},
	}

	for _, col := range columns {
		_, err := db.ExecContext(context.Background(), "ALTER TABLE server_settings ADD COLUMN IF NOT EXISTS "+col.name+" "+col.def)
		if err != nil {
			logger.Info("[BackupMount] Failed to add column %s: %v", col.name, err)
		}
	}

	logger.Info("[BackupMount] Schema migration complete")
}
