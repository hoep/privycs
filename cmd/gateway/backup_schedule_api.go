package main

import (
	"encoding/json"
	"net/http"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// HandleGetBackupSchedule returns the auto-backup configuration
func (g *Gateway) HandleGetBackupSchedule(w http.ResponseWriter, r *http.Request) {
	db := g.connectionPool.GetDB()

	var config struct {
		Enabled           bool    `json:"enabled"`
		RetentionDB       string  `json:"retention_db"`
		RetentionGateway  string  `json:"retention_gateway"`
		RetentionAgents   string  `json:"retention_agents"`
		Location          string  `json:"location"`
		Hour              int     `json:"schedule_hour"`
		Minute            int     `json:"schedule_minute"`
		IncludeDB         bool    `json:"include_db"`
		IncludeGateway    bool    `json:"include_gateway"`
		IncludeAgents     bool    `json:"include_agents"`
		LastRun           *string `json:"last_run"`
		LastStatus        *string `json:"last_status"`
		LastError         *string `json:"last_error"`
		DBScope           string  `json:"db_backup_scope"`
		SnapshotMinutes   int     `json:"config_snapshot_minutes"`
		SnapshotRetention int     `json:"config_retention_days"`
	}

	err := repository.NewServerSettingsSQL(db).GetBackupScheduleRow(r.Context()).Scan(
		&config.Enabled, &config.RetentionDB, &config.RetentionGateway, &config.RetentionAgents,
		&config.Location, &config.Hour, &config.Minute,
		&config.IncludeDB, &config.IncludeGateway, &config.IncludeAgents,
		&config.LastRun, &config.LastStatus, &config.LastError, &config.DBScope)
	if err != nil {
		logger.Info("[Backup] Failed to read schedule: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to read backup config", nil)
		return
	}

	// Read separately: GetBackupScheduleRow's column list is shared with other
	// callers, and widening it would make them all depend on this feature's
	// migration. A missing column (pre-migration) leaves the zero values, which
	// read as "snapshot off" -- the same as a fresh install.
	_ = db.QueryRowContext(r.Context(), `
		SELECT COALESCE(backup_config_snapshot_minutes, 0),
		       COALESCE(backup_config_retention_days, 7)
		FROM server_settings WHERE id = 1`).Scan(&config.SnapshotMinutes, &config.SnapshotRetention)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"config":  config,
	})
}

// HandleUpdateBackupSchedule updates the auto-backup configuration
func (g *Gateway) HandleUpdateBackupSchedule(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Enabled           *bool   `json:"enabled"`
		RetentionDB       *string `json:"retention_db"`
		RetentionGateway  *string `json:"retention_gateway"`
		RetentionAgents   *string `json:"retention_agents"`
		ScheduleHour      *int    `json:"schedule_hour"`
		ScheduleMinute    *int    `json:"schedule_minute"`
		IncludeDB         *bool   `json:"include_db"`
		IncludeGateway    *bool   `json:"include_gateway"`
		IncludeAgents     *bool   `json:"include_agents"`
		BackupLocation    *string `json:"backup_location"`
		DBScope           *string `json:"db_backup_scope"`
		SnapshotMinutes   *int    `json:"config_snapshot_minutes"`
		SnapshotRetention *int    `json:"config_retention_days"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request", nil)
		return
	}

	repo := repository.NewServerSettingsSQL(g.connectionPool.GetDB())

	if req.Enabled != nil {
		_ = repo.UpdateBackupScheduleField(r.Context(), "backup_automatic_backups", *req.Enabled)
	}
	if req.RetentionDB != nil {
		_ = repo.UpdateBackupScheduleField(r.Context(), "backup_retention_db", *req.RetentionDB)
	}
	if req.RetentionGateway != nil {
		_ = repo.UpdateBackupScheduleField(r.Context(), "backup_retention_gateway", *req.RetentionGateway)
	}
	if req.RetentionAgents != nil {
		_ = repo.UpdateBackupScheduleField(r.Context(), "backup_retention_agents", *req.RetentionAgents)
	}
	if req.ScheduleHour != nil {
		_ = repo.UpdateBackupScheduleField(r.Context(), "backup_schedule_hour", *req.ScheduleHour)
	}
	if req.ScheduleMinute != nil {
		_ = repo.UpdateBackupScheduleField(r.Context(), "backup_schedule_minute", *req.ScheduleMinute)
	}
	if req.IncludeDB != nil {
		_ = repo.UpdateBackupScheduleField(r.Context(), "backup_include_db", *req.IncludeDB)
	}
	if req.IncludeGateway != nil {
		_ = repo.UpdateBackupScheduleField(r.Context(), "backup_include_gateway", *req.IncludeGateway)
	}
	if req.IncludeAgents != nil {
		_ = repo.UpdateBackupScheduleField(r.Context(), "backup_include_agents", *req.IncludeAgents)
	}
	if req.BackupLocation != nil {
		_ = repo.UpdateBackupScheduleField(r.Context(), "backup_location", *req.BackupLocation)
	}
	if req.DBScope != nil && isValidBackupScope(*req.DBScope) {
		_ = repo.UpdateBackupScheduleField(r.Context(), "backup_db_scope", *req.DBScope)
	}
	if req.SnapshotMinutes != nil {
		// Clamped rather than rejected: the scheduler ticks once a minute, so
		// anything under that cannot be honoured, and a runaway value would put a
		// dump on the database every few seconds. Negative means off.
		m := *req.SnapshotMinutes
		if m < 0 {
			m = 0
		}
		if m > 0 && m < 5 {
			m = 5
		}
		_ = repo.UpdateBackupScheduleField(r.Context(), "backup_config_snapshot_minutes", m)
	}
	if req.SnapshotRetention != nil {
		d := *req.SnapshotRetention
		if d < 1 {
			d = 1
		}
		_ = repo.UpdateBackupScheduleField(r.Context(), "backup_config_retention_days", d)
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
