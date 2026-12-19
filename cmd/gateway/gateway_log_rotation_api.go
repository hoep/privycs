package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// GATEWAY LOG ROTATION API
// ============================================================================
// Manages log rotation settings for the gateway's own log files
// (gateway.log; agent.log is rotated per site). Stored in system_config as JSON.
// Generates /etc/logrotate.d/privycs and an hourly cron when settings change.
//
// Endpoints:
//   GET  /api/v1/settings/log-rotation  - Get current config
//   PUT  /api/v1/settings/log-rotation  - Update config + regenerate logrotate

// GatewayLogRotationConfig represents gateway log rotation settings
type GatewayLogRotationConfig struct {
	Enabled       bool          `json:"enabled"`
	Frequency     string        `json:"frequency"`               // daily, weekly, monthly
	RetentionDays int           `json:"retention_days"`          // days: rotate N + maxage N
	MaxSizeMB     int           `json:"max_size_mb"`             // maxsize NM
	Compress      bool          `json:"compress"`                // compress old logs
	CurrentSizes  *LogFileSizes `json:"current_sizes,omitempty"` // read-only, populated on GET
}

// LogFileSizes contains current log file sizes (read-only, not stored)
type LogFileSizes struct {
	GatewayLogBytes int64  `json:"gateway_log_bytes"`
	GatewayLogHuman string `json:"gateway_log_human"`
	RotatedFiles    int    `json:"rotated_files"`
}

const (
	logRotationConfigKey = "gateway_log_rotation"
	logrotateFilePath    = "/etc/logrotate.d/privycs"
	// logrotateCronPath runs logrotate hourly so maxsize takes effect between
	// the daily system runs (same pattern as the agent's privycs-agent cron).
	logrotateCronPath = "/etc/cron.hourly/privycs-logrotate"
)

// logrotateHostApplyEnabled gates every host mutation of the gateway log
// rotation (/etc/logrotate.d and /etc/cron.hourly). Tests run with it false so
// no test can write or remove the live files; generateLogrotateFile then fails
// closed with an error instead of touching the host.
var logrotateHostApplyEnabled = !testing.Testing()

// DefaultGatewayLogRotationConfig returns sensible defaults
func DefaultGatewayLogRotationConfig() *GatewayLogRotationConfig {
	return &GatewayLogRotationConfig{
		Enabled:       true,
		Frequency:     "daily",
		RetentionDays: 14,
		MaxSizeMB:     50,
		Compress:      true,
	}
}

// HandleGetGatewayLogRotation returns current gateway log rotation config
func (g *Gateway) HandleGetGatewayLogRotation(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()
	config, err := loadGatewayLogRotationConfig(ctx, db)
	if err != nil {
		logger.Error("Failed to load gateway log rotation config: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load configuration", nil)
		return
	}

	// Add current file sizes (read-only info)
	config.CurrentSizes = getLogFileSizes()

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"config":  config,
	})
}

// HandleUpdateGatewayLogRotation updates config and regenerates logrotate file
func (g *Gateway) HandleUpdateGatewayLogRotation(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var config GatewayLogRotationConfig
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON", nil)
		return
	}

	// Validate
	if err := validateGatewayLogRotationConfig(&config); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	db := g.dbManager.GetDB()

	// Save to DB
	if err := saveGatewayLogRotationConfig(ctx, db, &config); err != nil {
		logger.Error("Failed to save gateway log rotation config: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to save configuration", nil)
		return
	}

	// Regenerate logrotate file
	if err := generateLogrotateFile(&config); err != nil {
		logger.Error("Failed to generate logrotate file: %v", err)
		// The config is saved and is applied again at the next gateway start;
		// applied=false lets the UI report that it is not active yet.
		g.respondJSON(w, map[string]interface{}{
			"success": true,
			"applied": false,
			"message": "Configuration saved, but logrotate file generation failed: " + err.Error(),
			"config":  config,
		})
		return
	}

	logger.Info("Gateway log rotation config updated: frequency=%s, retention=%d days, maxsize=%dMB, compress=%v",
		config.Frequency, config.RetentionDays, config.MaxSizeMB, config.Compress)

	config.CurrentSizes = getLogFileSizes()
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"applied": true,
		"message": "Log rotation configuration updated successfully",
		"config":  config,
	})
}

// ============================================================================
// DATABASE OPERATIONS
// ============================================================================

func loadGatewayLogRotationConfig(ctx context.Context, db *sql.DB) (*GatewayLogRotationConfig, error) {
	var configJSON sql.NullString
	err := repository.NewSystemConfigKVSQL(db).GetValueRow(ctx, logRotationConfigKey).Scan(&configJSON)

	if err == sql.ErrNoRows || !configJSON.Valid || configJSON.String == "" {
		// Return defaults if no config exists
		return DefaultGatewayLogRotationConfig(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	var config GatewayLogRotationConfig
	if err := json.Unmarshal([]byte(configJSON.String), &config); err != nil {
		return nil, fmt.Errorf("unmarshal failed: %w", err)
	}
	return &config, nil
}

func saveGatewayLogRotationConfig(ctx context.Context, db *sql.DB, config *GatewayLogRotationConfig) error {
	configJSON, err := json.Marshal(config)
	if err != nil {
		return fmt.Errorf("marshal failed: %w", err)
	}

	return repository.NewSystemConfigKVSQL(db).UpsertValue(ctx, logRotationConfigKey, string(configJSON))
}

// ============================================================================
// LOGROTATE FILE GENERATOR
// ============================================================================

func generateLogrotateFile(config *GatewayLogRotationConfig) error {
	if !logrotateHostApplyEnabled {
		return fmt.Errorf("host apply of the logrotate configuration is disabled")
	}
	if !config.Enabled {
		// Remove logrotate file and hourly cron if disabled
		if err := exec.Command("sudo", "rm", "-f", logrotateFilePath, logrotateCronPath).Run(); err != nil {
			return fmt.Errorf("failed to remove logrotate file: %w", err)
		}
		return nil
	}

	// Determine log directory
	logDir := getLogDir()

	// Build logrotate config (pure text assembly extracted to services).
	content := services.BuildGatewayLogrotateConfig(
		logDir, config.Frequency, time.Now().Format(time.RFC3339),
		config.RetentionDays, config.MaxSizeMB, config.Compress)

	// Write via sudo tee (logrotate dir is root-owned)
	cmd := exec.Command("sudo", "tee", logrotateFilePath)
	cmd.Stdin = strings.NewReader(content)
	cmd.Stdout = nil
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to write logrotate file: %v - %s", err, string(output))
	}

	return writeLogrotateHourlyCron()
}

// writeLogrotateHourlyCron installs the hourly cron that runs logrotate for
// the gateway file, so a log past maxsize is rotated within the hour.
func writeLogrotateHourlyCron() error {
	content := "#!/bin/sh\n/usr/sbin/logrotate " + logrotateFilePath + "\n"
	cmd := exec.Command("sudo", "tee", logrotateCronPath)
	cmd.Stdin = strings.NewReader(content)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to write hourly logrotate cron: %v - %s", err, string(output))
	}
	if output, err := exec.Command("sudo", "chmod", "0755", logrotateCronPath).CombinedOutput(); err != nil {
		return fmt.Errorf("failed to make hourly logrotate cron executable: %v - %s", err, string(output))
	}
	return nil
}

func getLogDir() string {
	// Use the same log dir as privycs-start.sh
	execPath, err := os.Executable()
	if err != nil {
		return "/opt/privycs/logs"
	}
	// Binary is in bin/, logs are in logs/ (sibling directory)
	dir := execPath
	for i := 0; i < 2; i++ {
		idx := strings.LastIndex(dir, "/")
		if idx > 0 {
			dir = dir[:idx]
		}
	}
	return dir + "/logs"
}

// ============================================================================
// VALIDATION & HELPERS
// ============================================================================

func validateGatewayLogRotationConfig(config *GatewayLogRotationConfig) error {
	if !config.Enabled {
		return nil
	}

	validFreqs := map[string]bool{"daily": true, "weekly": true, "monthly": true}
	if !validFreqs[config.Frequency] {
		return fmt.Errorf("frequency must be daily, weekly, or monthly")
	}

	if config.RetentionDays < 1 || config.RetentionDays > 365 {
		return fmt.Errorf("retention_days must be between 1 and 365")
	}

	if config.MaxSizeMB < 1 || config.MaxSizeMB > 10240 {
		return fmt.Errorf("max_size_mb must be between 1 and 10240")
	}

	return nil
}

func getLogFileSizes() *LogFileSizes {
	logDir := getLogDir()
	sizes := &LogFileSizes{}

	if info, err := os.Stat(logDir + "/gateway.log"); err == nil {
		sizes.GatewayLogBytes = info.Size()
		sizes.GatewayLogHuman = services.FormatBytes(info.Size())
	}

	sizes.RotatedFiles = countRotatedGatewayLogs(logDir)

	return sizes
}

// countRotatedGatewayLogs counts rotated gateway.log files in logDir;
// agent.log is rotated per site and is not counted here.
func countRotatedGatewayLogs(logDir string) int {
	n := 0
	entries, _ := os.ReadDir(logDir)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "gateway.log.") {
			n++
		}
	}
	return n
}

// EnsureLogRotationOnStartup applies logrotate config from DB on gateway start
func (g *Gateway) EnsureLogRotationOnStartup() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()
	config, err := loadGatewayLogRotationConfig(ctx, db)
	if err != nil {
		logger.Warning("Failed to load gateway log rotation config on startup: %v", err)
		// Apply defaults
		config = DefaultGatewayLogRotationConfig()
	}

	if err := generateLogrotateFile(config); err != nil {
		logger.Warning("Failed to generate logrotate file on startup: %v", err)
	} else {
		logger.Info("Gateway log rotation configured: %s, %d days retention, %dMB max (hourly size check)",
			config.Frequency, config.RetentionDays, config.MaxSizeMB)
	}
}
