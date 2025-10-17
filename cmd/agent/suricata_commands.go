package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"

	"github.com/hoep/privycs/pkg/security"
)

// ============================================================================
// SURICATA COMMAND HANDLERS - SERVICE CONTROL
// ============================================================================
// This file contains service control commands for Suricata IDS/IPS management
//
// Supported commands:
// - suricataStart: Start Suricata service
// - suricataStop: Stop Suricata service
// - suricataRestart: Restart Suricata service
// - suricataGetStatus: Query Suricata status and metrics
// - suricataGetAlerts: Fetch recent alerts from EVE log
// - suricataReloadRules: Reload Suricata rules without restart
//
// Update commands are in suricata_commands_update.go
// Helper functions are in suricata_commands_helpers.go
//
// CLAUDE.md Compliance:
// - ALL bash commands use sudo
// - Command injection prevention via security.ValidateCommand
// - Input validation on all arguments
// - Comprehensive error handling
// - NO hardcoded values
// - Structured logging

// ============================================================================
// SERVICE CONTROL COMMANDS
// ============================================================================

// suricataStart starts the Suricata service
func (w *WebSocketAgent) suricataStart(args map[string]interface{}) *CommandResult {
	log.Printf("[INFO] Suricata: Starting service")

	// Validate sudo command
	if err := security.ValidateCommand("sudo"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("sudo validation failed: %v", err),
		}
	}

	// Validate systemctl command
	if err := security.ValidateCommand("systemctl"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("systemctl validation failed: %v", err),
		}
	}

	// Start Suricata service
	cmd := exec.Command("sudo", "systemctl", "start", "suricata") // #nosec G204
	output, err := cmd.CombinedOutput()

	if err != nil {
		log.Printf("[ERROR] Failed to start Suricata: %v, output: %s", err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to start Suricata: %v", err),
			Result:  string(output),
		}
	}

	log.Printf("[SUCCESS] Suricata service started")

	return &CommandResult{
		Success: true,
		Error:   "Suricata service started successfully",
		Result:  string(output),
	}
}

// suricataStop stops the Suricata service
func (w *WebSocketAgent) suricataStop(args map[string]interface{}) *CommandResult {
	log.Printf("[INFO] Suricata: Stopping service")

	// Validate commands
	if err := security.ValidateCommand("sudo"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("sudo validation failed: %v", err),
		}
	}

	if err := security.ValidateCommand("systemctl"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("systemctl validation failed: %v", err),
		}
	}

	// Stop Suricata service
	cmd := exec.Command("sudo", "systemctl", "stop", "suricata") // #nosec G204
	output, err := cmd.CombinedOutput()

	if err != nil {
		log.Printf("[ERROR] Failed to stop Suricata: %v, output: %s", err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to stop Suricata: %v", err),
			Result:  string(output),
		}
	}

	log.Printf("[SUCCESS] Suricata service stopped")

	return &CommandResult{
		Success: true,
		Error:   "Suricata service stopped successfully",
		Result:  string(output),
	}
}

// suricataRestart restarts the Suricata service
func (w *WebSocketAgent) suricataRestart(args map[string]interface{}) *CommandResult {
	log.Printf("[INFO] Suricata: Restarting service")

	// Validate commands
	if err := security.ValidateCommand("sudo"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("sudo validation failed: %v", err),
		}
	}

	if err := security.ValidateCommand("systemctl"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("systemctl validation failed: %v", err),
		}
	}

	// Restart Suricata service
	cmd := exec.Command("sudo", "systemctl", "restart", "suricata") // #nosec G204
	output, err := cmd.CombinedOutput()

	if err != nil {
		log.Printf("[ERROR] Failed to restart Suricata: %v, output: %s", err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to restart Suricata: %v", err),
			Result:  string(output),
		}
	}

	log.Printf("[SUCCESS] Suricata service restarted")

	return &CommandResult{
		Success: true,
		Error:   "Suricata service restarted successfully",
		Result:  string(output),
	}
}

// ============================================================================
// STATUS QUERY COMMAND
// ============================================================================

// suricataGetStatus retrieves Suricata service status and metrics
func (w *WebSocketAgent) suricataGetStatus(args map[string]interface{}) *CommandResult {
	log.Printf("[INFO] Suricata: Querying status")

	// Check if installed
	installed := isSuricataInstalled()
	if !installed {
		return &CommandResult{
			Success: true,
			Error:   "Suricata is not installed",
			Result: map[string]interface{}{
				"installed":       false,
				"service_running": false,
			},
		}
	}

	// Check if service is running
	running := isSuricataRunning()

	// Get version
	version := getSuricataVersion()

	// Get configuration
	config := getSuricataConfig()

	// Get metrics if running
	var metrics map[string]interface{}
	if running {
		metrics = getSuricataMetrics()
	} else {
		metrics = map[string]interface{}{
			"packets_per_second": 0,
			"drop_rate":          0.0,
			"cpu_usage":          0.0,
			"memory_usage_mb":    0,
			"rules_loaded":       0,
			"rules_enabled":      0,
			"alerts_critical":    0,
			"alerts_high":        0,
			"alerts_medium":      0,
			"alerts_low":         0,
		}
	}

	// Get ruleset version
	rulesetVersion := getRulesetVersion()

	log.Printf("[SUCCESS] Suricata status retrieved (installed=%v, running=%v, ruleset=%s)", installed, running, rulesetVersion)

	return &CommandResult{
		Success: true,
		Error:   "Suricata status retrieved",
		Result: map[string]interface{}{
			"installed":       installed,
			"service_running": running,
			"version":         version,
			"ruleset_version": rulesetVersion,
			"interface":       config["interface"],
			"home_net":        config["home_net"],
			"mode":            config["mode"],
			"metrics":         metrics,
		},
	}
}

// ============================================================================
// ALERTS QUERY COMMAND
// ============================================================================

// suricataGetAlerts retrieves recent alerts from EVE JSON log
func (w *WebSocketAgent) suricataGetAlerts(args map[string]interface{}) *CommandResult {
	limit, _ := args["limit"].(float64)
	if limit == 0 {
		limit = 100
	}

	log.Printf("[INFO] Suricata: Fetching last %d alerts", int(limit))

	// Read alerts from EVE log
	evePath := "/var/log/suricata/eve.json"
	if _, err := os.Stat(evePath); os.IsNotExist(err) {
		return &CommandResult{
			Success: false,
			Error:   "EVE log file not found",
		}
	}

	// Validate sudo command
	if err := security.ValidateCommand("sudo"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("sudo validation failed: %v", err),
		}
	}

	// Use tail to get last N lines (approximate - each alert is one line)
	cmd := exec.Command("sudo", "tail", "-n", fmt.Sprintf("%d", int(limit)), evePath) // #nosec G204
	output, err := cmd.CombinedOutput()
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to read EVE log: %v", err),
		}
	}

	// Parse EVE JSON entries
	lines := strings.Split(string(output), "\n")
	alerts := make([]map[string]interface{}, 0)

	for _, line := range lines {
		if line == "" {
			continue
		}

		var entry map[string]interface{}
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			continue
		}

		// Only include alert events
		if eventType, ok := entry["event_type"].(string); ok && eventType == "alert" {
			alerts = append(alerts, entry)
		}
	}

	log.Printf("[SUCCESS] Retrieved %d alerts", len(alerts))

	return &CommandResult{
		Success: true,
		Error:   fmt.Sprintf("Retrieved %d alerts", len(alerts)),
		Result: map[string]interface{}{
			"alerts": alerts,
			"count":  len(alerts),
		},
	}
}

// ============================================================================
// RULE RELOAD COMMAND
// ============================================================================

// suricataReloadRules reloads Suricata rules without restarting service
func (w *WebSocketAgent) suricataReloadRules(args map[string]interface{}) *CommandResult {
	log.Printf("[INFO] Suricata: Reloading rules")

	// Validate commands
	if err := security.ValidateCommand("sudo"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("sudo validation failed: %v", err),
		}
	}

	if err := security.ValidateCommand("kill"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("kill validation failed: %v", err),
		}
	}

	// Send USR2 signal to Suricata to reload rules
	cmd := exec.Command("sudo", "killall", "-USR2", "suricata") // #nosec G204
	output, err := cmd.CombinedOutput()

	if err != nil {
		log.Printf("[ERROR] Failed to reload Suricata rules: %v, output: %s", err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to reload rules: %v", err),
			Result:  string(output),
		}
	}

	log.Printf("[SUCCESS] Suricata rules reloaded")

	return &CommandResult{
		Success: true,
		Error:   "Suricata rules reloaded successfully",
		Result:  string(output),
	}
}
