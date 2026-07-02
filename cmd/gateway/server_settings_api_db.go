package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/lib/pq"
)

// ensureServerSettingsTable creates the server_settings table if it doesn't exist
func (h *ServerSettingsAPIHandler) ensureServerSettingsTable() error {
	createTableQuery := `
		CREATE TABLE IF NOT EXISTS server_settings (
			id INTEGER PRIMARY KEY DEFAULT 1,
			system_hostname TEXT,
			system_timezone TEXT DEFAULT 'UTC',
			system_log_level TEXT DEFAULT 'info',
			network_primary_dns TEXT,
			network_secondary_dns TEXT,
			network_default_gateway TEXT,
			security_firewall_enabled BOOLEAN DEFAULT true,
			security_auto_updates BOOLEAN DEFAULT true,
			security_ssh_key_auth BOOLEAN DEFAULT false,
			backup_automatic_backups BOOLEAN DEFAULT true,
			backup_retention TEXT DEFAULT '30',
			backup_location TEXT DEFAULT '/var/backups/privycs',
			backup_schedule_hour INTEGER DEFAULT 3,
			backup_schedule_minute INTEGER DEFAULT 0,
			backup_include_db BOOLEAN DEFAULT true,
			backup_include_gateway BOOLEAN DEFAULT true,
			backup_include_agents BOOLEAN DEFAULT true,
			backup_retention_db TEXT DEFAULT '30',
			backup_retention_gateway TEXT DEFAULT '30',
			backup_retention_agents TEXT DEFAULT '30',
			backup_db_scope VARCHAR(20) DEFAULT 'full',
			replication_enabled BOOLEAN NOT NULL DEFAULT false,
			replication_standby_host VARCHAR(255) NOT NULL DEFAULT '',
			replication_standby_port INTEGER NOT NULL DEFAULT 5432,
			replication_failover_mode VARCHAR(20) NOT NULL DEFAULT 'manual',
			backup_last_run TIMESTAMP,
			backup_last_status TEXT,
			backup_last_error TEXT,
			backup_mount_enabled BOOLEAN DEFAULT false,
			backup_mount_type TEXT,
			backup_mount_server TEXT,
			backup_mount_share TEXT,
			backup_mount_username TEXT,
			backup_mount_password_encrypted TEXT,
			backup_mount_ssh_key_encrypted TEXT,
			backup_mount_options TEXT,
			backup_mount_point TEXT DEFAULT '/mnt/privycs-backup',
			backup_mount_status TEXT,
			backup_mount_last_error TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			CONSTRAINT check_single_row CHECK (id = 1)
		)
	`

	_, err := h.db.ExecContext(context.Background(), createTableQuery)
	if err != nil {
		// Check if it's a permission error
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "42501" {
			logger.Info("Permission denied for schema public - table creation skipped")
			return nil // Don't fail - table might already exist
		}
		return fmt.Errorf("failed to create server_settings table: %v", err)
	}

	return nil
}

// sendJSON sends a JSON response
func (h *ServerSettingsAPIHandler) sendJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Error("Failed to encode JSON response: %v", err)
	}
}

// sendError sends an error response
func (h *ServerSettingsAPIHandler) sendError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	h.respondJSON(w, map[string]interface{}{
		"success": false,
		"message": message,
	})
}
