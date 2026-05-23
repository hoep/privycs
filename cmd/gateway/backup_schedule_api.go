package main

import (
	"encoding/json"
	"github.com/hoep/privycs/pkg/logger"
	"net/http"
)

// HandleGetBackupSchedule returns the auto-backup configuration
func (g *Gateway) HandleGetBackupSchedule(w http.ResponseWriter, r *http.Request) {
	db := g.connectionPool.GetDB()

	var config struct {
		Enabled          bool    `json:"enabled"`
		RetentionDB      string  `json:"retention_db"`
		RetentionGateway string  `json:"retention_gateway"`
		RetentionAgents  string  `json:"retention_agents"`
		Location         string  `json:"location"`
		Hour             int     `json:"schedule_hour"`
		Minute           int     `json:"schedule_minute"`
		IncludeDB        bool    `json:"include_db"`
		IncludeGateway   bool    `json:"include_gateway"`
		IncludeAgents    bool    `json:"include_agents"`
		LastRun          *string `json:"last_run"`
		LastStatus       *string `json:"last_status"`
		LastError        *string `json:"last_error"`
	}

	err := db.QueryRowContext(r.Context(), `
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
			backup_last_run::text,
			backup_last_status,
			backup_last_error
		FROM server_settings WHERE id = 1
	`).Scan(&config.Enabled, &config.RetentionDB, &config.RetentionGateway, &config.RetentionAgents,
		&config.Location, &config.Hour, &config.Minute,
		&config.IncludeDB, &config.IncludeGateway, &config.IncludeAgents,
		&config.LastRun, &config.LastStatus, &config.LastError)
	if err != nil {
		logger.Info("[Backup] Failed to read schedule: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to read backup config", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"config":  config,
	})
}

// HandleUpdateBackupSchedule updates the auto-backup configuration
func (g *Gateway) HandleUpdateBackupSchedule(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Enabled          *bool   `json:"enabled"`
		RetentionDB      *string `json:"retention_db"`
		RetentionGateway *string `json:"retention_gateway"`
		RetentionAgents  *string `json:"retention_agents"`
		ScheduleHour     *int    `json:"schedule_hour"`
		ScheduleMinute   *int    `json:"schedule_minute"`
		IncludeDB        *bool   `json:"include_db"`
		IncludeGateway   *bool   `json:"include_gateway"`
		IncludeAgents    *bool   `json:"include_agents"`
		BackupLocation   *string `json:"backup_location"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request", nil)
		return
	}

	db := g.connectionPool.GetDB()

	if req.Enabled != nil {
		_, _ = db.ExecContext(r.Context(), "UPDATE server_settings SET backup_automatic_backups = $1 WHERE id = 1", *req.Enabled)
	}
	if req.RetentionDB != nil {
		_, _ = db.ExecContext(r.Context(), "UPDATE server_settings SET backup_retention_db = $1 WHERE id = 1", *req.RetentionDB)
	}
	if req.RetentionGateway != nil {
		_, _ = db.ExecContext(r.Context(), "UPDATE server_settings SET backup_retention_gateway = $1 WHERE id = 1", *req.RetentionGateway)
	}
	if req.RetentionAgents != nil {
		_, _ = db.ExecContext(r.Context(), "UPDATE server_settings SET backup_retention_agents = $1 WHERE id = 1", *req.RetentionAgents)
	}
	if req.ScheduleHour != nil {
		_, _ = db.ExecContext(r.Context(), "UPDATE server_settings SET backup_schedule_hour = $1 WHERE id = 1", *req.ScheduleHour)
	}
	if req.ScheduleMinute != nil {
		_, _ = db.ExecContext(r.Context(), "UPDATE server_settings SET backup_schedule_minute = $1 WHERE id = 1", *req.ScheduleMinute)
	}
	if req.IncludeDB != nil {
		_, _ = db.ExecContext(r.Context(), "UPDATE server_settings SET backup_include_db = $1 WHERE id = 1", *req.IncludeDB)
	}
	if req.IncludeGateway != nil {
		_, _ = db.ExecContext(r.Context(), "UPDATE server_settings SET backup_include_gateway = $1 WHERE id = 1", *req.IncludeGateway)
	}
	if req.IncludeAgents != nil {
		_, _ = db.ExecContext(r.Context(), "UPDATE server_settings SET backup_include_agents = $1 WHERE id = 1", *req.IncludeAgents)
	}
	if req.BackupLocation != nil {
		_, _ = db.ExecContext(r.Context(), "UPDATE server_settings SET backup_location = $1 WHERE id = 1", *req.BackupLocation)
	}

	logger.Info("[Backup] Schedule updated")

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true})
}

// HandleTriggerBackupNow triggers an immediate backup run
func (g *Gateway) HandleTriggerBackupNow(w http.ResponseWriter, r *http.Request) {
	if g.backupScheduler == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Backup scheduler not available", nil)
		return
	}

	config := g.backupScheduler.getConfig()
	go g.backupScheduler.runBackup(config)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Backup triggered",
	})
}

// HandleRunRetentionNow triggers immediate retention cleanup
func (g *Gateway) HandleRunRetentionNow(w http.ResponseWriter, r *http.Request) {
	if g.backupScheduler == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Backup scheduler not available", nil)
		return
	}

	config := g.backupScheduler.getConfig()
	go func() {
		// Local retention
		g.backupScheduler.enforceRetentionForPattern(config.location, "privycs_backup_*.sql.gz", config.retentionDaysDB, "DB")
		g.backupScheduler.enforceRetentionForPattern(config.location, "gateway_backup_*.tar.gz", config.retentionDaysGW, "Gateway")
		g.backupScheduler.enforceRetentionForPattern(config.location, "agent_backup_*.tar.gz", config.retentionDaysAgent, "Agent (local)")
		// Remote agent retention
		g.backupScheduler.enforceRemoteAgentRetention(config.retentionDaysAgent)
	}()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Retention cleanup triggered",
	})
}
