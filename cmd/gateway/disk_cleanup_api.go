package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// HandleGetDiskCleanup returns the disk cleanup configuration and current disk usage
func (g *Gateway) HandleGetDiskCleanup(w http.ResponseWriter, r *http.Request) {
	db := g.connectionPool.GetDB()

	config := DiskCleanupConfig{
		SuricataDays:       3,
		OpenVPNDays:        7,
		PostgreSQLDays:     7,
		WebBackupsKeep:     3,
		SuricataStatsMaxMB: 500,
		PostgreSQLMaxMB:    200,
		OpenVPNMaxMB:       100,
		JournalMaxMB:       200,
		DiskWarningPercent: 80,
		AutoEnabled:        true,
		AutoHour:           4,
	}

	var lastRun, lastResult *string

	err := repository.NewServerSettingsSQL(db).GetCleanupConfigFullRow(r.Context()).Scan(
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
		logger.Info("[DiskCleanup] Failed to read config: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to read disk cleanup config", err)
		return
	}

	config.LastRun = lastRun
	config.LastResult = lastResult

	// Get current disk usage
	diskInfo := getDiskUsage()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"config":  config,
		"disk":    diskInfo,
	})
}

// HandleUpdateDiskCleanup updates disk cleanup settings (partial update with pointer fields)
func (g *Gateway) HandleUpdateDiskCleanup(w http.ResponseWriter, r *http.Request) {
	var req struct {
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

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	db := g.connectionPool.GetDB()

	settingsRepo := repository.NewServerSettingsSQL(db)
	if req.SuricataDays != nil {
		if *req.SuricataDays < 1 || *req.SuricataDays > 365 {
			respondWithError(w, http.StatusBadRequest, "suricata_days must be between 1 and 365", nil)
			return
		}
		_ = settingsRepo.SetCleanupSuricataDays(r.Context(), *req.SuricataDays)
	}
	if req.OpenVPNDays != nil {
		if *req.OpenVPNDays < 1 || *req.OpenVPNDays > 365 {
			respondWithError(w, http.StatusBadRequest, "openvpn_days must be between 1 and 365", nil)
			return
		}
		_ = settingsRepo.SetCleanupOpenVPNDays(r.Context(), *req.OpenVPNDays)
	}
	if req.PostgreSQLDays != nil {
		if *req.PostgreSQLDays < 1 || *req.PostgreSQLDays > 365 {
			respondWithError(w, http.StatusBadRequest, "postgresql_days must be between 1 and 365", nil)
			return
		}
		_ = settingsRepo.SetCleanupPostgreSQLDays(r.Context(), *req.PostgreSQLDays)
	}
	if req.WebBackupsKeep != nil {
		if *req.WebBackupsKeep < 1 || *req.WebBackupsKeep > 100 {
			respondWithError(w, http.StatusBadRequest, "web_backups_keep must be between 1 and 100", nil)
			return
		}
		_ = settingsRepo.SetCleanupWebBackupsKeep(r.Context(), *req.WebBackupsKeep)
	}
	if req.SuricataStatsMaxMB != nil {
		if *req.SuricataStatsMaxMB < 10 || *req.SuricataStatsMaxMB > 10000 {
			respondWithError(w, http.StatusBadRequest, "suricata_stats_max_mb must be between 10 and 10000", nil)
			return
		}
		_ = settingsRepo.SetCleanupSuricataStatsMaxMB(r.Context(), *req.SuricataStatsMaxMB)
	}
	if req.PostgreSQLMaxMB != nil {
		if *req.PostgreSQLMaxMB != 0 && (*req.PostgreSQLMaxMB < 10 || *req.PostgreSQLMaxMB > 10000) {
			respondWithError(w, http.StatusBadRequest, "postgresql_max_mb must be between 10 and 10000 (0 disables)", nil)
			return
		}
		_ = settingsRepo.SetCleanupPostgreSQLMaxMB(r.Context(), *req.PostgreSQLMaxMB)
	}
	if req.OpenVPNMaxMB != nil {
		if *req.OpenVPNMaxMB != 0 && (*req.OpenVPNMaxMB < 10 || *req.OpenVPNMaxMB > 10000) {
			respondWithError(w, http.StatusBadRequest, "openvpn_max_mb must be between 10 and 10000 (0 disables)", nil)
			return
		}
		_ = settingsRepo.SetCleanupOpenVPNMaxMB(r.Context(), *req.OpenVPNMaxMB)
	}
	if req.JournalMaxMB != nil {
		if *req.JournalMaxMB != 0 && (*req.JournalMaxMB < 10 || *req.JournalMaxMB > 10000) {
			respondWithError(w, http.StatusBadRequest, "journal_max_mb must be between 10 and 10000 (0 disables)", nil)
			return
		}
		_ = settingsRepo.SetCleanupJournalMaxMB(r.Context(), *req.JournalMaxMB)
	}
	if req.DiskWarningPercent != nil {
		if *req.DiskWarningPercent < 50 || *req.DiskWarningPercent > 99 {
			respondWithError(w, http.StatusBadRequest, "disk_warning_percent must be between 50 and 99", nil)
			return
		}
		_ = settingsRepo.SetCleanupDiskWarningPercent(r.Context(), *req.DiskWarningPercent)
	}
	if req.AutoEnabled != nil {
		_ = settingsRepo.SetCleanupAutoEnabled(r.Context(), *req.AutoEnabled)
	}
	if req.AutoHour != nil {
		if *req.AutoHour < 0 || *req.AutoHour > 23 {
			respondWithError(w, http.StatusBadRequest, "auto_hour must be between 0 and 23", nil)
			return
		}
		_ = settingsRepo.SetCleanupAutoHour(r.Context(), *req.AutoHour)
	}

	logger.Info("[DiskCleanup] Settings updated")

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true})
}

// HandleRunDiskCleanup triggers an immediate disk cleanup
func (g *Gateway) HandleRunDiskCleanup(w http.ResponseWriter, r *http.Request) {
	db := g.connectionPool.GetDB()

	// Read current config
	config := DiskCleanupConfig{
		SuricataDays:       3,
		OpenVPNDays:        7,
		PostgreSQLDays:     7,
		WebBackupsKeep:     3,
		SuricataStatsMaxMB: 500,
		PostgreSQLMaxMB:    200,
		OpenVPNMaxMB:       100,
		JournalMaxMB:       200,
		DiskWarningPercent: 80,
	}

	_ = repository.NewServerSettingsSQL(db).GetCleanupConfigRow(r.Context()).Scan(
		&config.SuricataDays,
		&config.OpenVPNDays,
		&config.PostgreSQLDays,
		&config.WebBackupsKeep,
		&config.SuricataStatsMaxMB,
		&config.DiskWarningPercent,
		&config.PostgreSQLMaxMB,
		&config.OpenVPNMaxMB,
		&config.JournalMaxMB,
	)

	// Run cleanup in background goroutine
	go func() {
		result := runDiskCleanup(config)

		// Build result summary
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

		summary := "cleanup completed"
		if len(parts) > 0 {
			summary = strings.Join(parts, ", ")
		}

		// Update last run status in DB
		_ = repository.NewServerSettingsSQL(db).SetCleanupLastResultNow(r.Context(), summary)

		// Send notification if disk warning
		if result.DiskWarning && g.notificationDispatcher != nil {
			g.notificationDispatcher.Dispatch(NotificationEvent{
				Type:     "disk_warning",
				Title:    "Disk usage warning",
				Message:  fmt.Sprintf("Disk usage is at %d%% (threshold: %d%%)", result.DiskUsedPercent, config.DiskWarningPercent),
				Severity: SeverityWarning,
				Category: "maintenance",
			})
		}
	}()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Disk cleanup triggered",
	})
}

// runScheduledDiskCleanup reads config from DB and runs cleanup (called from backup scheduler)
func (g *Gateway) runScheduledDiskCleanup() {
	db := g.connectionPool.GetDB()

	autoEnabled, err := repository.NewServerSettingsSQL(db).GetCleanupAutoEnabled(context.Background())
	if err != nil || !autoEnabled {
		return
	}

	config := DiskCleanupConfig{
		SuricataDays:       3,
		OpenVPNDays:        7,
		PostgreSQLDays:     7,
		WebBackupsKeep:     3,
		SuricataStatsMaxMB: 500,
		PostgreSQLMaxMB:    200,
		OpenVPNMaxMB:       100,
		JournalMaxMB:       200,
		DiskWarningPercent: 80,
	}

	_ = repository.NewServerSettingsSQL(db).GetCleanupConfigRow(context.Background()).Scan(
		&config.SuricataDays,
		&config.OpenVPNDays,
		&config.PostgreSQLDays,
		&config.WebBackupsKeep,
		&config.SuricataStatsMaxMB,
		&config.DiskWarningPercent,
		&config.PostgreSQLMaxMB,
		&config.OpenVPNMaxMB,
		&config.JournalMaxMB,
	)

	result := runDiskCleanup(config)

	// Update DB with result
	summary := "auto cleanup completed"
	if len(result.Errors) > 0 {
		summary = fmt.Sprintf("auto cleanup completed with errors: %s", strings.Join(result.Errors, "; "))
	}
	_ = repository.NewServerSettingsSQL(db).SetCleanupLastRunAndResult(context.Background(), time.Now(), summary)

	// Disk warning notification
	if result.DiskWarning && g.notificationDispatcher != nil {
		g.notificationDispatcher.Dispatch(NotificationEvent{
			Type:     "disk_warning",
			Title:    "Disk usage warning after cleanup",
			Message:  fmt.Sprintf("Disk usage is at %d%% (threshold: %d%%) even after automatic cleanup", result.DiskUsedPercent, config.DiskWarningPercent),
			Severity: SeverityWarning,
			Category: "maintenance",
		})
	}

	logger.Info("[DiskCleanup] Scheduled cleanup completed (errors=%d)", len(result.Errors))
}
