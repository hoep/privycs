package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

// ============================================================================
// GATEWAY LOG ROTATION API
// ============================================================================
// Manages log rotation settings for the gateway's own log files
// (gateway.log, agent.log). Stored in system_config table as JSON.
// Generates /etc/logrotate.d/privycs when settings change.
//
// Endpoints:
//   GET  /api/v1/settings/log-rotation  - Get current config
//   PUT  /api/v1/settings/log-rotation  - Update config + regenerate logrotate

// GatewayLogRotationConfig represents gateway log rotation settings
type GatewayLogRotationConfig struct {
	Enabled       bool          `json:"enabled"`
	Frequency     string        `json:"frequency"`               // daily, weekly, monthly
	RetentionDays int           `json:"retention_days"`          // rotate N (number of old logs to keep)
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
)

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
		log.Printf("ERROR: Failed to load gateway log rotation config: %v", err)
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
		log.Printf("ERROR: Failed to save gateway log rotation config: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to save configuration", nil)
		return
	}

	// Regenerate logrotate file
	if err := generateLogrotateFile(&config); err != nil {
		log.Printf("ERROR: Failed to generate logrotate file: %v", err)
		// Still return success — config saved, logrotate will be retried
		g.respondJSON(w, map[string]interface{}{
			"success": true,
			"message": "Configuration saved, but logrotate file generation failed: " + err.Error(),
			"config":  config,
		})
		return
	}

	log.Printf("INFO: Gateway log rotation config updated: frequency=%s, retention=%d, maxsize=%dMB, compress=%v",
		config.Frequency, config.RetentionDays, config.MaxSizeMB, config.Compress)

	config.CurrentSizes = getLogFileSizes()
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Log rotation configuration updated successfully",
		"config":  config,
	})
}

// ============================================================================
// DATABASE OPERATIONS
// ============================================================================

func loadGatewayLogRotationConfig(ctx context.Context, db *sql.DB) (*GatewayLogRotationConfig, error) {
	var configJSON sql.NullString
	err := db.QueryRowContext(ctx,
		`SELECT value FROM system_config WHERE key = $1`, logRotationConfigKey,
	).Scan(&configJSON)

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

	_, err = db.ExecContext(ctx, `
		INSERT INTO system_config (key, value, updated_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (key) DO UPDATE SET value = $2, updated_at = NOW()
	`, logRotationConfigKey, string(configJSON))
	return err
}

// ============================================================================
// LOGROTATE FILE GENERATOR
// ============================================================================

func generateLogrotateFile(config *GatewayLogRotationConfig) error {
	if !config.Enabled {
		// Remove logrotate file if disabled
		if err := exec.Command("sudo", "rm", "-f", logrotateFilePath).Run(); err != nil {
			return fmt.Errorf("failed to remove logrotate file: %w", err)
		}
		return nil
	}

	// Determine log directory
	logDir := getLogDir()

	// Build logrotate config
	var sb strings.Builder
	sb.WriteString("# Privycs Gateway and Agent log rotation\n")
	sb.WriteString("# Auto-generated by Privycs - configure via /settings/log-rotation\n")
	sb.WriteString("# Last updated: " + time.Now().Format(time.RFC3339) + "\n\n")

	// Only gateway.log — agent.log rotation is managed per-agent under /sites/config
	for _, logFile := range []string{"gateway.log"} {
		logPath := logDir + "/" + logFile
		sb.WriteString(logPath + " {\n")
		sb.WriteString("    " + config.Frequency + "\n")
		sb.WriteString(fmt.Sprintf("    rotate %d\n", config.RetentionDays))
		sb.WriteString(fmt.Sprintf("    maxsize %dM\n", config.MaxSizeMB))
		if config.Compress {
			sb.WriteString("    compress\n")
			sb.WriteString("    delaycompress\n")
		}
		sb.WriteString("    missingok\n")
		sb.WriteString("    notifempty\n")
		sb.WriteString("    copytruncate\n")
		sb.WriteString("    create 0644 privycs privycs\n")
		sb.WriteString("}\n\n")
	}

	content := sb.String()

	// Write via sudo tee (logrotate dir is root-owned)
	cmd := exec.Command("sudo", "tee", logrotateFilePath)
	cmd.Stdin = strings.NewReader(content)
	cmd.Stdout = nil
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to write logrotate file: %v - %s", err, string(output))
	}

	return nil
}

func getLogDir() string {
	// Use the same log dir as privycs-start.sh
	execPath, err := os.Executable()
	if err != nil {
		return "/home/privycs/projects/privycs/logs"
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
		sizes.GatewayLogHuman = formatBytes(info.Size())
	}

	// Count rotated files
	entries, _ := os.ReadDir(logDir)
	for _, e := range entries {
		name := e.Name()
		if strings.Contains(name, ".log.") || strings.HasSuffix(name, ".gz") {
			sizes.RotatedFiles++
		}
	}

	return sizes
}

// EnsureLogRotationOnStartup applies logrotate config from DB on gateway start
func (g *Gateway) EnsureLogRotationOnStartup() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()
	config, err := loadGatewayLogRotationConfig(ctx, db)
	if err != nil {
		log.Printf("WARNING: Failed to load gateway log rotation config on startup: %v", err)
		// Apply defaults
		config = DefaultGatewayLogRotationConfig()
	}

	if err := generateLogrotateFile(config); err != nil {
		log.Printf("WARNING: Failed to generate logrotate file on startup: %v", err)
	} else {
		log.Printf("INFO: Gateway log rotation configured: %s, %d days retention, %dMB max",
			config.Frequency, config.RetentionDays, config.MaxSizeMB)
	}
}
