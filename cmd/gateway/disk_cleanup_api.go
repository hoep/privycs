package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// diskCleanupRunning allows one disk cleanup at a time: "Run Now" and the
// daily schedule would otherwise run find/truncate over the same files at
// once.
var diskCleanupRunning sync.Mutex

// loadDiskCleanupConfig reads the stored disk-cleanup settings. A read error
// is returned, never replaced by built-in values: a cleanup must not delete
// with settings the operator did not choose.
func loadDiskCleanupConfig(ctx context.Context, db *sql.DB) (DiskCleanupConfig, error) {
	var config DiskCleanupConfig
	if db == nil {
		return config, fmt.Errorf("database not available")
	}
	var lastRun, lastResult *string
	err := repository.NewServerSettingsSQL(db).GetCleanupConfigFullRow(ctx).Scan(
		&config.SuricataDays,
		&config.OpenVPNDays,
		&config.PostgreSQLDays,
		&config.WebBackupsKeep,
		&config.SuricataStatsMaxMB,
		&config.DiskWarningPercent,
		&config.PostgreSQLMaxMB,
		&config.OpenVPNMaxMB,
		&config.JournalMaxMB,
		&config.AutoEnabled,
		&config.AutoHour,
		&lastRun,
		&lastResult,
	)
	if err != nil {
		return config, err
	}
	config.LastRun = lastRun
	config.LastResult = lastResult
	return config, nil
}

// HandleGetDiskCleanup returns the disk cleanup configuration and current disk usage
func (g *Gateway) HandleGetDiskCleanup(w http.ResponseWriter, r *http.Request) {
	config, err := loadDiskCleanupConfig(r.Context(), g.connectionPool.GetDB())
	if err != nil {
		logger.Info("[DiskCleanup] Failed to read config: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to read disk cleanup config", err)
		return
	}

	// Get current disk usage
	diskInfo := getDiskUsage()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"config":  config,
		"disk":    diskInfo,
	})
}

// diskCleanupUpdateRequest is the partial update body of PUT
// /api/v1/settings/disk-cleanup; nil fields keep their stored value.
type diskCleanupUpdateRequest struct {
	SuricataDays       *int  `json:"suricata_days"`
	OpenVPNDays        *int  `json:"openvpn_days"`
	PostgreSQLDays     *int  `json:"postgresql_days"`
	WebBackupsKeep     *int  `json:"web_backups_keep"`
	SuricataStatsMaxMB *int  `json:"suricata_stats_max_mb"`
	PostgreSQLMaxMB    *int  `json:"postgresql_max_mb"`
	OpenVPNMaxMB       *int  `json:"openvpn_max_mb"`
	JournalMaxMB       *int  `json:"journal_max_mb"`
	DiskWarningPercent *int  `json:"disk_warning_percent"`
	AutoEnabled        *bool `json:"auto_enabled"`
	AutoHour           *int  `json:"auto_hour"`
}

// validate checks every provided field before anything is written, so an
// invalid value no longer leaves the fields before it saved.
func (req *diskCleanupUpdateRequest) validate() error {
	inRange := func(v *int, lo, hi int, msg string) error {
		if v != nil && (*v < lo || *v > hi) {
			return fmt.Errorf("%s", msg)
		}
		return nil
	}
	zeroOrRange := func(v *int, lo, hi int, msg string) error {
		if v != nil && *v != 0 && (*v < lo || *v > hi) {
			return fmt.Errorf("%s", msg)
		}
		return nil
	}
	checks := []error{
		inRange(req.SuricataDays, 1, 365, "suricata_days must be between 1 and 365"),
		inRange(req.OpenVPNDays, 1, 365, "openvpn_days must be between 1 and 365"),
		inRange(req.PostgreSQLDays, 1, 365, "postgresql_days must be between 1 and 365"),
		inRange(req.WebBackupsKeep, 1, 100, "web_backups_keep must be between 1 and 100"),
		inRange(req.SuricataStatsMaxMB, 10, 10000, "suricata_stats_max_mb must be between 10 and 10000"),
		zeroOrRange(req.PostgreSQLMaxMB, 10, 10000, "postgresql_max_mb must be between 10 and 10000 (0 disables)"),
		zeroOrRange(req.OpenVPNMaxMB, 10, 10000, "openvpn_max_mb must be between 10 and 10000 (0 disables)"),
		zeroOrRange(req.JournalMaxMB, 10, 10000, "journal_max_mb must be between 10 and 10000 (0 disables)"),
		inRange(req.DiskWarningPercent, 50, 99, "disk_warning_percent must be between 50 and 99"),
		inRange(req.AutoHour, 0, 23, "auto_hour must be between 0 and 23"),
	}
	for _, err := range checks {
		if err != nil {
			return err
		}
	}
	return nil
}

// HandleUpdateDiskCleanup updates disk cleanup settings (partial update with pointer fields)
func (g *Gateway) HandleUpdateDiskCleanup(w http.ResponseWriter, r *http.Request) {
	var req diskCleanupUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	if err := req.validate(); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	db := g.connectionPool.GetDB()
	if db == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Database not available", nil)
		return
	}
	err := repository.NewServerSettingsSQL(db).UpdateCleanupSettings(r.Context(), repository.CleanupSettingsUpdate{
		SuricataDays:       req.SuricataDays,
		OpenVPNDays:        req.OpenVPNDays,
		PostgreSQLDays:     req.PostgreSQLDays,
		WebBackupsKeep:     req.WebBackupsKeep,
		SuricataStatsMaxMB: req.SuricataStatsMaxMB,
		PostgreSQLMaxMB:    req.PostgreSQLMaxMB,
		OpenVPNMaxMB:       req.OpenVPNMaxMB,
		JournalMaxMB:       req.JournalMaxMB,
		DiskWarningPercent: req.DiskWarningPercent,
		AutoEnabled:        req.AutoEnabled,
		AutoHour:           req.AutoHour,
	})
	if err != nil {
		logger.Error("[DiskCleanup] Failed to save settings: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to save disk cleanup settings", err)
		return
	}

	logger.Info("[DiskCleanup] Settings updated")

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true})
}

// diskCleanupSummary renders a cleanup result for cleanup_last_result.
func diskCleanupSummary(result CleanupResult) string {
	var parts []string
	if result.SuricataFiles > 0 {
		parts = append(parts, fmt.Sprintf("suricata: %d files", result.SuricataFiles))
	}
	if result.OpenVPNFiles > 0 {
		parts = append(parts, fmt.Sprintf("openvpn: %d files", result.OpenVPNFiles))
	}
	if result.PostgreSQLFiles > 0 {
		parts = append(parts, fmt.Sprintf("postgresql: %d files", result.PostgreSQLFiles))
	}
	if result.WebBackups > 0 {
		parts = append(parts, fmt.Sprintf("web backups: %d removed", result.WebBackups))
	}
	if result.StatsTruncated {
		parts = append(parts, "stats.log truncated")
	}
	if result.PostgreSQLTruncated {
		parts = append(parts, "postgresql log truncated")
	}
	if result.OpenVPNTruncated {
		parts = append(parts, "openvpn.log truncated")
	}
	if result.JournalVacuumed {
		parts = append(parts, "journal vacuumed")
	}
	if result.DiskWarning {
		parts = append(parts, fmt.Sprintf("disk warning: %d%%", result.DiskUsedPercent))
	}
	if len(result.Errors) > 0 {
		parts = append(parts, fmt.Sprintf("errors: %s", strings.Join(result.Errors, "; ")))
	}
	if len(parts) == 0 {
		return "cleanup completed"
	}
	return strings.Join(parts, ", ")
}

// executeDiskCleanup runs one cleanup with config, stores its result and
// sends the disk warning. The caller holds diskCleanupRunning. It uses its
// own context: the result is written after the triggering HTTP request has
// returned, when the request's context is already cancelled -- which is why
// "Run Now" never recorded its result before.
func (g *Gateway) executeDiskCleanup(config DiskCleanupConfig, label string) {
	result := runDiskCleanup(config)
	summary := label + ": " + diskCleanupSummary(result)

	db := g.connectionPool.GetDB()
	if db != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := repository.NewServerSettingsSQL(db).SetCleanupLastRunAndResult(ctx, time.Now(), summary); err != nil {
			logger.Error("[DiskCleanup] Failed to record result: %v", err)
		}
	}

	if result.DiskWarning && g.notificationDispatcher != nil {
		g.notificationDispatcher.Dispatch(NotificationEvent{
			Type:     "disk_warning",
			Title:    "Disk usage warning after cleanup",
			Message:  fmt.Sprintf("Disk usage is at %d%% (threshold: %d%%) after disk cleanup", result.DiskUsedPercent, config.DiskWarningPercent),
			Severity: SeverityWarning,
			Category: "maintenance",
		})
	}

	logger.Info("[DiskCleanup] %s completed (errors=%d)", label, len(result.Errors))
}

// HandleRunDiskCleanup triggers an immediate disk cleanup
func (g *Gateway) HandleRunDiskCleanup(w http.ResponseWriter, r *http.Request) {
	config, err := loadDiskCleanupConfig(r.Context(), g.connectionPool.GetDB())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to read disk cleanup config", err)
		return
	}
	if !diskCleanupRunning.TryLock() {
		respondWithError(w, http.StatusConflict, "A disk cleanup is already running", nil)
		return
	}

	go func() {
		defer diskCleanupRunning.Unlock()
		g.executeDiskCleanup(config, "manual cleanup")
	}()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Disk cleanup triggered",
	})
}

// runScheduledDiskCleanup runs the daily automatic cleanup (called from the
// disk cleanup scheduler). A run already in progress is not doubled.
func (g *Gateway) runScheduledDiskCleanup() {
	config, err := loadDiskCleanupConfig(context.Background(), g.connectionPool.GetDB())
	if err != nil {
		logger.Error("[DiskCleanup] Scheduled cleanup skipped, config not readable: %v", err)
		return
	}
	if !config.AutoEnabled {
		return
	}
	if !diskCleanupRunning.TryLock() {
		logger.Info("[DiskCleanup] Scheduled cleanup skipped, a cleanup is already running")
		return
	}
	defer diskCleanupRunning.Unlock()
	g.executeDiskCleanup(config, "auto cleanup")
}
