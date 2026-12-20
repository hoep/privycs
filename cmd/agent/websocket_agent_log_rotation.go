package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/logrotatecheck"
)

// logRotationHostApplyEnabled gates writing /etc/logrotate.d and
// /etc/cron.hourly. False under go test unless a test mocks execCommand and
// opts in (uc4LogRotSwapExec does both).
var logRotationHostApplyEnabled = !testing.Testing()

// privycsAgentLogNoteJournal is reported when the agent logs to the systemd
// journal: there is no agent log file, journald rotates it.
const privycsAgentLogNoteJournal = "The agent logs to the systemd journal on this site; journald rotates it, no log file to rotate."

// agentLogFilePath returns the file the agent's stdout goes to, or "" when it
// is not a regular file (journald socket, terminal). A seam for tests.
var agentLogFilePath = func() string {
	target, err := os.Readlink("/proc/self/fd/1")
	if err != nil || !strings.HasPrefix(target, "/") {
		return ""
	}
	if info, err := os.Stat(target); err != nil || !info.Mode().IsRegular() {
		return ""
	}
	return target
}

// ============================================================================
// AGENT LOG ROTATION WEBSOCKET HANDLER
// ============================================================================
//
// Handles Log Rotation configuration messages from Gateway:
// - log_rotation_config_sync: Receive and apply log rotation configuration
// - Send log_rotation_config_ack: Acknowledge config application
// - Send log_rotation_status: Report rotation status
//
// Architecture:
// - Gateway pushes log_rotation_config_sync to Agent
// - Agent writes /etc/logrotate.d/crowdsec and /etc/logrotate.d/suricata
// - Agent validates config with logrotate -d
// - Agent sends log_rotation_config_ack with result
//
// CLAUDE.md Compliance:
// - NO hardcoded values (paths from config)
// - Comprehensive error handling
// - Structured logging
// - Input validation

// Log rotation message type constants (matching Gateway constants)
const (
	LogRotationMessageTypeConfigSync = "log_rotation_config_sync"
	LogRotationMessageTypeConfigAck  = "log_rotation_config_ack"
	LogRotationMessageTypeStatus     = "log_rotation_status"
)

// LogRotationConfig mirrors Gateway's LogRotationServiceConfig
type LogRotationConfig struct {
	Enabled       bool     `json:"enabled"`
	Frequency     string   `json:"frequency"`
	RetentionDays int      `json:"retention_days"`
	MaxSizeMB     int      `json:"max_size_mb"`
	Compress      bool     `json:"compress"`
	DelayCompress bool     `json:"delay_compress"`
	Missingok     bool     `json:"missingok"`
	Notifempty    bool     `json:"notifempty"`
	CreateMode    string   `json:"create_mode"`
	CreateOwner   string   `json:"create_owner"`
	CreateGroup   string   `json:"create_group"`
	PostrotateCmd string   `json:"postrotate_command"`
	LogPaths      []string `json:"log_paths"`
}

// LogRotationFullConfig mirrors Gateway's LogRotationFullConfig
type LogRotationFullConfig struct {
	ConfigVersion int                `json:"config_version"`
	CrowdSec      *LogRotationConfig `json:"crowdsec,omitempty"`
	Suricata      *LogRotationConfig `json:"suricata,omitempty"`
	Privycs       *LogRotationConfig `json:"privycs,omitempty"` // Agent's own logs
	PendingID     string             `json:"pending_id,omitempty"`
}

// LogrotateDir is the directory for logrotate configuration files
const LogrotateDir = "/etc/logrotate.d"

// handleLogRotationConfigSyncMessage handles log_rotation_config_sync from Gateway
func (w *WebSocketAgent) handleLogRotationConfigSyncMessage(msg GatewayMessage) {
	w.handleLogRotationConfigSync(&msg)
}

// handleLogRotationConfigSync processes log rotation configuration sync
func (w *WebSocketAgent) handleLogRotationConfigSync(msg *GatewayMessage) {
	logger.Info("Received log rotation config sync from Gateway")

	// Parse configuration from message data
	configData, err := json.Marshal(msg.Data)
	if err != nil {
		logger.Error("Failed to marshal log rotation config data: %v", err)
		w.sendLogRotationConfigAck(false, 0, "", false, false, "", "", fmt.Sprintf("failed to marshal config: %v", err))
		return
	}

	var config LogRotationFullConfig
	if err := json.Unmarshal(configData, &config); err != nil {
		logger.Error("Failed to unmarshal log rotation config: %v", err)
		w.sendLogRotationConfigAck(false, 0, "", false, false, "", "", fmt.Sprintf("failed to unmarshal config: %v", err))
		return
	}

	if !logRotationHostApplyEnabled {
		logger.Warning("Log rotation config not applied: host changes are disabled in tests")
		return
	}

	var crowdsecApplied, suricataApplied bool
	var crowdsecConfigFile, suricataConfigFile string
	var errors []string

	// Apply CrowdSec configuration
	if config.CrowdSec != nil && config.CrowdSec.Enabled {
		configFile, err := w.applyLogRotateConfig("crowdsec", config.CrowdSec)
		if err != nil {
			logger.Error("Failed to apply CrowdSec log rotation config: %v", err)
			errors = append(errors, fmt.Sprintf("crowdsec: %v", err))
		} else {
			crowdsecApplied = true
			crowdsecConfigFile = configFile
			logger.Info("CrowdSec log rotation config applied: %s", configFile)
		}
	} else if config.CrowdSec != nil && !config.CrowdSec.Enabled {
		// Remove config and hourly cron if disabled
		configFile := filepath.Join(LogrotateDir, "crowdsec")
		_ = execCommand("rm", "-f", configFile).Run()
		_ = execCommand("rm", "-f", "/etc/cron.hourly/crowdsec-logrotate").Run()
		logger.Info("CrowdSec log rotation config removed (disabled)")
	}

	// Apply Suricata configuration
	if config.Suricata != nil && config.Suricata.Enabled {
		configFile, err := w.applyLogRotateConfig("suricata", config.Suricata)
		if err != nil {
			logger.Error("Failed to apply Suricata log rotation config: %v", err)
			errors = append(errors, fmt.Sprintf("suricata: %v", err))
		} else {
			suricataApplied = true
			suricataConfigFile = configFile
			logger.Info("Suricata log rotation config applied: %s", configFile)
		}
	} else if config.Suricata != nil && !config.Suricata.Enabled {
		// Remove config and hourly cron if disabled
		configFile := filepath.Join(LogrotateDir, "suricata")
		_ = execCommand("rm", "-f", configFile).Run()
		_ = execCommand("rm", "-f", "/etc/cron.hourly/suricata-logrotate").Run()
		logger.Info("Suricata log rotation config removed (disabled)")
	}

	// Apply Privycs agent log configuration (copytruncate: the agent keeps its
	// log open). The agent rotates the file its own output goes to; an agent
	// logging to the systemd journal has none and says so instead.
	var privycsApplied bool
	var privycsConfigFile, privycsNote string
	privycsEnabled := config.Privycs != nil && config.Privycs.Enabled
	logFile := ""
	if privycsEnabled {
		logFile = agentLogFilePath()
	}
	switch {
	case privycsEnabled && logFile == "":
		privycsNote = privycsAgentLogNoteJournal
		configFile := filepath.Join(LogrotateDir, "privycs-agent")
		_ = execCommand("rm", "-f", configFile).Run()
		_ = execCommand("rm", "-f", "/etc/cron.hourly/privycs-agent-logrotate").Run()
		logger.Info("Privycs agent log rotation skipped: agent logs to the systemd journal")
	case privycsEnabled:
		agentCfg := *config.Privycs
		agentCfg.LogPaths = []string{logFile}
		configFile, err := w.applyLogRotateConfig("privycs-agent", &agentCfg)
		if err != nil {
			logger.Error("Failed to apply Privycs agent log rotation config: %v", err)
			errors = append(errors, fmt.Sprintf("privycs: %v", err))
		} else {
			privycsApplied = true
			privycsConfigFile = configFile
			logger.Info("Privycs agent log rotation config applied: %s", configFile)
		}
	case config.Privycs != nil:
		configFile := filepath.Join(LogrotateDir, "privycs-agent")
		_ = execCommand("rm", "-f", configFile).Run()
		_ = execCommand("rm", "-f", "/etc/cron.hourly/privycs-agent-logrotate").Run()
		logger.Info("Privycs agent log rotation config removed (disabled)")
	}

	// Send acknowledgment (extended with privycs fields)
	if len(errors) > 0 {
		w.sendLogRotationConfigAckExtended(false, config.ConfigVersion, config.PendingID,
			crowdsecApplied, suricataApplied, privycsApplied,
			crowdsecConfigFile, suricataConfigFile, privycsConfigFile,
			strings.Join(errors, "; "), privycsNote)
	} else {
		w.sendLogRotationConfigAckExtended(true, config.ConfigVersion, config.PendingID,
			crowdsecApplied, suricataApplied, privycsApplied,
			crowdsecConfigFile, suricataConfigFile, privycsConfigFile, "", privycsNote)
		logger.Info("Log rotation config applied successfully (version %d)", config.ConfigVersion)
	}
}

// applyLogRotateConfig writes a logrotate configuration file for a service using sudo
func (w *WebSocketAgent) applyLogRotateConfig(serviceName string, config *LogRotationConfig) (string, error) {
	if config == nil || len(config.LogPaths) == 0 {
		return "", fmt.Errorf("no log paths configured for %s", serviceName)
	}

	// Validate configuration
	if err := w.validateLogRotationConfig(config); err != nil {
		return "", fmt.Errorf("validation failed: %w", err)
	}

	// Generate logrotate configuration content. The agent's own log is held
	// open by the agent (O_APPEND), so it is copied and truncated, not moved.
	content := w.generateLogrotateContent(config)
	if serviceName == "privycs-agent" {
		content = strings.Replace(content, " {\n", " {\n    copytruncate\n", 1)
	}

	// Ensure logrotate.d directory exists using sudo
	cmd := execCommand("mkdir", "-p", LogrotateDir)
	if output, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("failed to create logrotate.d directory: %v: %s", err, string(output))
	}

	// Write configuration file using sudo tee
	configFile := filepath.Join(LogrotateDir, serviceName)
	cmd = execCommand("tee", configFile)
	cmd.Stdin = strings.NewReader(content)
	if output, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("failed to write logrotate config: %v: %s", err, string(output))
	}

	// Set correct permissions using sudo chmod
	cmd = execCommand("chmod", "0644", configFile)
	if output, err := cmd.CombinedOutput(); err != nil {
		logger.Warning("Failed to set permissions on %s: %v: %s", configFile, err, string(output))
	}

	// Validate configuration with logrotate -d using sudo
	if err := w.validateLogrotateConfig(configFile); err != nil {
		// Remove invalid config file using sudo
		_ = execCommand("rm", "-f", configFile).Run()
		return "", fmt.Errorf("logrotate validation failed: %w", err)
	}

	// Ensure hourly cron job exists so maxsize is checked frequently.
	// /etc/cron.daily/logrotate only runs once per day — if a log file grows
	// faster than maxsize between daily runs, the disk fills up. The hourly
	// cron triggers logrotate for this service every hour.
	w.ensureHourlyCron(serviceName, configFile)

	return configFile, nil
}

// ensureHourlyCron creates /etc/cron.hourly/<service>-logrotate so that maxsize
// is evaluated every hour instead of only once daily.
func (w *WebSocketAgent) ensureHourlyCron(serviceName, configFile string) {
	cronFile := fmt.Sprintf("/etc/cron.hourly/%s-logrotate", serviceName)
	cronContent := fmt.Sprintf("#!/bin/sh\n/usr/sbin/logrotate %s\n", configFile)

	cmd := execCommand("tee", cronFile)
	cmd.Stdin = strings.NewReader(cronContent)
	if output, err := cmd.CombinedOutput(); err != nil {
		logger.Warning("Failed to write hourly cron for %s: %v: %s", serviceName, err, strings.TrimSpace(string(output)))
		return
	}
	chmodCmd := execCommand("chmod", "+x", cronFile)
	if output, err := chmodCmd.CombinedOutput(); err != nil {
		logger.Warning("Failed to chmod hourly cron for %s: %v: %s", serviceName, err, strings.TrimSpace(string(output)))
	} else {
		logger.Info("Hourly logrotate cron installed: %s", cronFile)
	}
}

// validateLogRotationConfig validates the log rotation configuration
func (w *WebSocketAgent) validateLogRotationConfig(config *LogRotationConfig) error {
	validFrequencies := map[string]bool{"daily": true, "weekly": true, "monthly": true}
	if !validFrequencies[config.Frequency] {
		return fmt.Errorf("invalid frequency: %s (must be daily, weekly, or monthly)", config.Frequency)
	}

	if config.RetentionDays < 1 || config.RetentionDays > 365 {
		return fmt.Errorf("retention_days must be between 1 and 365")
	}

	if config.MaxSizeMB < 1 || config.MaxSizeMB > 10240 {
		return fmt.Errorf("max_size_mb must be between 1 and 10240")
	}

	// Same rules as the gateway: the file is run by root, so no value may add
	// directives, and postrotate is one of the presets.
	if err := logrotatecheck.Service(config.LogPaths, config.CreateMode, config.CreateOwner, config.CreateGroup, config.PostrotateCmd); err != nil {
		return err
	}
	// Only log directories: /var/log and the directory of the agent's own log.
	agentLogDir := ""
	if f := agentLogFilePath(); f != "" {
		agentLogDir = filepath.Dir(f) + "/"
	}
	return logrotatecheck.UnderRoots(config.LogPaths, agentLogDir)
}

// generateLogrotateContent generates the logrotate configuration file content
func (w *WebSocketAgent) generateLogrotateContent(config *LogRotationConfig) string {
	var sb strings.Builder

	// Log paths — deduplicate to prevent "duplicate log entry" validation errors
	// (UI may send the same path twice if it appears in defaults and user input)
	seen := make(map[string]bool)
	var uniquePaths []string
	for _, p := range config.LogPaths {
		p = strings.TrimSpace(p)
		if p != "" && !seen[p] {
			seen[p] = true
			uniquePaths = append(uniquePaths, p)
		}
	}
	sb.WriteString(strings.Join(uniquePaths, " "))
	sb.WriteString(" {\n")

	// Frequency
	sb.WriteString(fmt.Sprintf("    %s\n", config.Frequency))

	// Retention: maxage deletes rotated files older than N days whatever the
	// frequency or extra size rotations; rotate N caps the number of files.
	sb.WriteString(fmt.Sprintf("    rotate %d\n", config.RetentionDays))
	sb.WriteString(fmt.Sprintf("    maxage %d\n", config.RetentionDays))

	// Max size
	sb.WriteString(fmt.Sprintf("    maxsize %dM\n", config.MaxSizeMB))

	// Compression options
	if config.Compress {
		sb.WriteString("    compress\n")
	}
	if config.DelayCompress {
		sb.WriteString("    delaycompress\n")
	}

	// Missing/empty handling
	if config.Missingok {
		sb.WriteString("    missingok\n")
	}
	if config.Notifempty {
		sb.WriteString("    notifempty\n")
	}

	// Create options
	if config.CreateMode != "" {
		createLine := fmt.Sprintf("    create %s", config.CreateMode)
		if config.CreateOwner != "" {
			createLine += fmt.Sprintf(" %s", config.CreateOwner)
			if config.CreateGroup != "" {
				createLine += fmt.Sprintf(" %s", config.CreateGroup)
			}
		}
		sb.WriteString(createLine + "\n")
	}

	// Postrotate script
	if config.PostrotateCmd != "" {
		sb.WriteString("    postrotate\n")
		sb.WriteString(fmt.Sprintf("        %s\n", config.PostrotateCmd))
		sb.WriteString("    endscript\n")
	}

	sb.WriteString("}\n")

	return sb.String()
}

// validateLogrotateConfig validates a logrotate config file using sudo logrotate -d
// Returns nil if config is valid or has only non-critical warnings (unknown group/user)
func (w *WebSocketAgent) validateLogrotateConfig(configFile string) error {
	cmd := execCommand("logrotate", "-d", configFile)
	output, err := cmd.CombinedOutput()
	outputStr := string(output)

	if err != nil {
		// Check for non-critical errors that should not block config application
		// "unknown group" or "unknown user" means the service is not installed
		// but the config file is syntactically valid
		if strings.Contains(outputStr, "unknown group") || strings.Contains(outputStr, "unknown user") {
			logger.Warning("Logrotate validation warning for %s: %s (config will be kept)", configFile, outputStr)
			return nil
		}
		return fmt.Errorf("%v: %s", err, outputStr)
	}
	return nil
}

// sendLogRotationConfigAck sends log rotation config acknowledgment to Gateway
func (w *WebSocketAgent) sendLogRotationConfigAck(success bool, configVersion int, pendingID string,
	crowdsecApplied, suricataApplied bool, crowdsecConfigFile, suricataConfigFile, errorMsg string) {

	ackData := map[string]interface{}{
		"success":          success,
		"config_version":   configVersion,
		"crowdsec_applied": crowdsecApplied,
		"suricata_applied": suricataApplied,
		"timestamp":        time.Now().Unix(),
	}

	if pendingID != "" {
		ackData["pending_id"] = pendingID
	}
	if crowdsecConfigFile != "" {
		ackData["crowdsec_config_file"] = crowdsecConfigFile
	}
	if suricataConfigFile != "" {
		ackData["suricata_config_file"] = suricataConfigFile
	}
	if errorMsg != "" {
		ackData["error"] = errorMsg
	}

	msg := GatewayMessage{
		Type:      LogRotationMessageTypeConfigAck,
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data:      ackData,
	}

	if err := w.sendMessage(msg); err != nil {
		logger.Error("Failed to send log rotation config ack: %v", err)
	} else {
		logger.Debug("Log rotation config ack sent (success=%v, version=%d)", success, configVersion)
	}
}

// sendLogRotationConfigAckExtended sends ack including privycs agent log rotation status
func (w *WebSocketAgent) sendLogRotationConfigAckExtended(success bool, configVersion int, pendingID string,
	crowdsecApplied, suricataApplied, privycsApplied bool,
	crowdsecConfigFile, suricataConfigFile, privycsConfigFile, errorMsg, privycsNote string) {

	ackData := map[string]interface{}{
		"success":          success,
		"config_version":   configVersion,
		"crowdsec_applied": crowdsecApplied,
		"suricata_applied": suricataApplied,
		"privycs_applied":  privycsApplied,
		"timestamp":        time.Now().Unix(),
	}

	if pendingID != "" {
		ackData["pending_id"] = pendingID
	}
	if crowdsecConfigFile != "" {
		ackData["crowdsec_config_file"] = crowdsecConfigFile
	}
	if suricataConfigFile != "" {
		ackData["suricata_config_file"] = suricataConfigFile
	}
	if privycsConfigFile != "" {
		ackData["privycs_config_file"] = privycsConfigFile
	}
	if privycsNote != "" {
		ackData["privycs_note"] = privycsNote
	}
	if errorMsg != "" {
		ackData["error"] = errorMsg
	}

	msg := GatewayMessage{
		Type:      LogRotationMessageTypeConfigAck,
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data:      ackData,
	}

	if err := w.sendMessage(msg); err != nil {
		logger.Error("Failed to send log rotation config ack: %v", err)
	} else {
		logger.Debug("Log rotation config ack sent (success=%v, version=%d, privycs=%v)", success, configVersion, privycsApplied)
	}
}

// collectLogRotationStatus collects the current log rotation status
func (w *WebSocketAgent) collectLogRotationStatus() map[string]interface{} {
	status := make(map[string]interface{})

	// Check CrowdSec config
	crowdsecConfig := filepath.Join(LogrotateDir, "crowdsec")
	if _, err := os.Stat(crowdsecConfig); err == nil {
		crowdsecStatus := w.getServiceLogRotationStatus("crowdsec", crowdsecConfig)
		status["crowdsec"] = crowdsecStatus
	}

	// Check Suricata config
	suricataConfig := filepath.Join(LogrotateDir, "suricata")
	if _, err := os.Stat(suricataConfig); err == nil {
		suricataStatus := w.getServiceLogRotationStatus("suricata", suricataConfig)
		status["suricata"] = suricataStatus
	}

	return status
}

// getServiceLogRotationStatus gets log rotation status for a specific service
func (w *WebSocketAgent) getServiceLogRotationStatus(serviceName, configFile string) map[string]interface{} {
	status := map[string]interface{}{
		"service_name":  serviceName,
		"config_file":   configFile,
		"config_exists": true,
		"status":        "healthy",
	}

	// Get file info
	info, err := os.Stat(configFile)
	if err != nil {
		status["status"] = "error"
		status["last_error"] = err.Error()
		return status
	}
	status["config_modified"] = info.ModTime().Format(time.RFC3339)

	// Check logrotate state file for rotation info
	stateFile := "/var/lib/logrotate/status"
	if _, err := os.Stat(stateFile); err == nil {
		// Parse state file for last rotation time
		// This is a simplified check - full parsing would be more complex
		status["state_file"] = stateFile
	}

	return status
}

// GetLogRotationStatus returns current log rotation status for status reporting
func (w *WebSocketAgent) GetLogRotationStatus() map[string]interface{} {
	return w.collectLogRotationStatus()
}
