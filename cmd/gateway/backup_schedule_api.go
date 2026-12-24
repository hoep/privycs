package main

import (
	"encoding/json"
	"net/http"
	"strconv"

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
		LocalLocation     string  `json:"local_location"`
		Running           bool    `json:"running"`
	}
	config.LocalLocation = gatewayBackupDir
	config.Running = g.backupScheduler != nil && g.backupScheduler.busy.Load()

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

	// Checked before the first write: a rejected request changes nothing.
	inRange := func(v *int, lo, hi int) bool { return v == nil || (*v >= lo && *v <= hi) }
	if !inRange(req.ScheduleHour, 0, 23) || !inRange(req.ScheduleMinute, 0, 59) {
		respondWithError(w, http.StatusBadRequest, "The backup time must be between 00:00 and 23:59", nil)
		return
	}
	for _, days := range []*string{req.RetentionDB, req.RetentionGateway, req.RetentionAgents} {
		if days == nil {
			continue
		}
		if n, err := strconv.Atoi(*days); err != nil || n < 0 {
			respondWithError(w, http.StatusBadRequest, "The retention must be a number of days", nil)
			return
		}
	}
	if req.DBScope != nil && !isValidBackupScope(*req.DBScope) {
		respondWithError(w, http.StatusBadRequest, "Unknown database backup scope", nil)
		return
	}
	if loc := req.BackupLocation; loc != nil && *loc != gatewayBackupDir &&
		*loc != g.readMountConfig(r.Context()).MountPoint {
		respondWithError(w, http.StatusBadRequest,
			"The backup destination must be the local directory or the remote storage", nil)
		return
	}

	type change struct {
		column string
		value  interface{}
	}
	var changes []change
	set := func(column string, given bool, value func() interface{}) {
		if given {
			changes = append(changes, change{column, value()})
		}
	}
	set("backup_automatic_backups", req.Enabled != nil, func() interface{} { return *req.Enabled })
	set("backup_retention_db", req.RetentionDB != nil, func() interface{} { return *req.RetentionDB })
	set("backup_retention_gateway", req.RetentionGateway != nil, func() interface{} { return *req.RetentionGateway })
	set("backup_retention_agents", req.RetentionAgents != nil, func() interface{} { return *req.RetentionAgents })
	set("backup_schedule_hour", req.ScheduleHour != nil, func() interface{} { return *req.ScheduleHour })
	set("backup_schedule_minute", req.ScheduleMinute != nil, func() interface{} { return *req.ScheduleMinute })
	set("backup_include_db", req.IncludeDB != nil, func() interface{} { return *req.IncludeDB })
	set("backup_include_gateway", req.IncludeGateway != nil, func() interface{} { return *req.IncludeGateway })
	set("backup_include_agents", req.IncludeAgents != nil, func() interface{} { return *req.IncludeAgents })
	set("backup_location", req.BackupLocation != nil, func() interface{} { return *req.BackupLocation })
	set("backup_db_scope", req.DBScope != nil, func() interface{} { return *req.DBScope })
	set("backup_config_snapshot_minutes", req.SnapshotMinutes != nil, func() interface{} {
		// Clamped rather than rejected: the scheduler ticks once a minute, so
		// anything under that cannot be honoured, and a runaway value would put a
		// dump on the database every few seconds. Negative means off.
		if *req.SnapshotMinutes <= 0 {
			return 0
		}
		return max(*req.SnapshotMinutes, 5)
	})
	set("backup_config_retention_days", req.SnapshotRetention != nil, func() interface{} {
		return max(*req.SnapshotRetention, 1)
	})

	repo := repository.NewServerSettingsSQL(g.connectionPool.GetDB())
	for _, c := range changes {
		if err := repo.UpdateBackupScheduleField(r.Context(), c.column, c.value); err != nil {
			logger.Error("[Backup] Saving %s failed: %v", c.column, err)
			respondWithError(w, http.StatusInternalServerError, "Failed to save the backup settings", nil)
			return
		}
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

	if g.backupScheduler.busy.Load() {
		respondWithError(w, http.StatusConflict, "A backup is already running", nil)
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
	config.location = usableBackupDir(config.location)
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
