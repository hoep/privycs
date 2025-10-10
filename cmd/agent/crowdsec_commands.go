package main

import (
	"fmt"
	"log"
	"os/exec"
	"strings"
	"time"
)

// crowdsecBlockIP blocks an IP address using CrowdSec cscli
func (w *WebSocketAgent) crowdsecBlockIP(args map[string]interface{}) *CommandResult {
	ipAddress, _ := args["ip_address"].(string)
	decisionType, _ := args["decision_type"].(string)
	duration, _ := args["duration"].(string)
	reason, _ := args["reason"].(string)

	if ipAddress == "" {
		return &CommandResult{
			Success: false,
			Error:   "ip_address is required",
		}
	}

	// Default values
	if decisionType == "" {
		decisionType = "ban"
	}
	if duration == "" {
		duration = "4h" // Default 4 hours
	}
	if reason == "" {
		reason = "Manual block via Privycs Gateway"
	}

	log.Printf("[INFO] CrowdSec: Blocking IP %s (type: %s, duration: %s, reason: %s)",
		ipAddress, decisionType, duration, reason)

	// Check if CrowdSec is installed
	if !isCrowdSecInstalled() {
		return &CommandResult{
			Success: false,
			Error:   "CrowdSec is not installed on this agent",
		}
	}

	// Build cscli command
	// cscli decisions add --ip 1.2.3.4 --type ban --duration 4h --reason "Manual block"
	cmdArgs := []string{
		"decisions", "add",
		"--ip", ipAddress,
		"--type", decisionType,
		"--duration", duration,
		"--reason", reason,
	}

	// Execute cscli command
	cmd := exec.Command("sudo", append([]string{"cscli"}, cmdArgs...)...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("[ERROR] CrowdSec block failed for IP %s: %v - %s", ipAddress, err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("cscli command failed: %v - %s", err, string(output)),
		}
	}

	log.Printf("[SUCCESS] CrowdSec: IP %s blocked successfully", ipAddress)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"ip_address":    ipAddress,
			"decision_type": decisionType,
			"duration":      duration,
			"reason":        reason,
			"output":        string(output),
		},
	}
}

// crowdsecUnblockIP unblocks an IP address using CrowdSec cscli
func (w *WebSocketAgent) crowdsecUnblockIP(args map[string]interface{}) *CommandResult {
	ipAddress, _ := args["ip_address"].(string)

	if ipAddress == "" {
		return &CommandResult{
			Success: false,
			Error:   "ip_address is required",
		}
	}

	log.Printf("[INFO] CrowdSec: Unblocking IP %s", ipAddress)

	// Check if CrowdSec is installed
	if !isCrowdSecInstalled() {
		return &CommandResult{
			Success: false,
			Error:   "CrowdSec is not installed on this agent",
		}
	}

	// Build cscli command
	// cscli decisions delete --ip 1.2.3.4
	cmdArgs := []string{
		"decisions", "delete",
		"--ip", ipAddress,
	}

	// Execute cscli command
	cmd := exec.Command("sudo", append([]string{"cscli"}, cmdArgs...)...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Check if error is "no decision found" - this is not a failure
		if strings.Contains(string(output), "no decision found") ||
			strings.Contains(string(output), "decision doesn't exist") {
			log.Printf("[INFO] CrowdSec: No active decision found for IP %s", ipAddress)
			return &CommandResult{
				Success: true,
				Result: map[string]interface{}{
					"ip_address": ipAddress,
					"message":    "No active decision found for this IP",
					"output":     string(output),
				},
			}
		}

		log.Printf("[ERROR] CrowdSec unblock failed for IP %s: %v - %s", ipAddress, err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("cscli command failed: %v - %s", err, string(output)),
		}
	}

	log.Printf("[SUCCESS] CrowdSec: IP %s unblocked successfully", ipAddress)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"ip_address": ipAddress,
			"output":     string(output),
		},
	}
}

// getCrowdSecDecisions retrieves current CrowdSec decisions
func getCrowdSecDecisions() ([]map[string]interface{}, error) {
	// Execute: cscli decisions list -o json
	cmd := exec.Command("sudo", "cscli", "decisions", "list", "-o", "json")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to get decisions: %v - %s", err, string(output))
	}

	// Parse JSON output
	// CrowdSec returns array of decision objects
	// For now, return raw output - can be parsed in reporter if needed
	decisions := []map[string]interface{}{
		{
			"raw_output": string(output),
		},
	}

	return decisions, nil
}

// getCrowdSecAlerts retrieves recent CrowdSec alerts
func getCrowdSecAlerts() ([]map[string]interface{}, error) {
	// Execute: cscli alerts list -o json
	cmd := exec.Command("sudo", "cscli", "alerts", "list", "-o", "json")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to get alerts: %v - %s", err, string(output))
	}

	// Parse JSON output
	alerts := []map[string]interface{}{
		{
			"raw_output": string(output),
		},
	}

	return alerts, nil
}

// getIPSetSize gets the size of CrowdSec ipsets
func getIPSetSize(ipsetName string) int {
	cmd := exec.Command("sudo", "ipset", "list", ipsetName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return 0
	}

	// Count lines that look like IP addresses
	// Simple heuristic: count lines containing dots (IPv4) or colons (IPv6)
	lines := strings.Split(string(output), "\n")
	count := 0
	for _, line := range lines {
		line = strings.TrimSpace(line)
		// Skip header lines and empty lines
		if line == "" || strings.HasPrefix(line, "Name:") ||
			strings.HasPrefix(line, "Type:") || strings.HasPrefix(line, "Header:") ||
			strings.HasPrefix(line, "Size in memory:") || strings.HasPrefix(line, "References:") ||
			strings.HasPrefix(line, "Number of entries:") {
			continue
		}
		// Count lines that look like IPs
		if strings.Contains(line, ".") || strings.Contains(line, ":") {
			count++
		}
	}

	return count
}

// getCrowdSecServiceStatus checks if CrowdSec service is running
func getCrowdSecServiceStatus() bool {
	cmd := exec.Command("systemctl", "is-active", "crowdsec")
	err := cmd.Run()
	return err == nil
}

// getCrowdSecBouncerMode gets the bouncer mode from config
func getCrowdSecBouncerMode() string {
	// Try to read bouncer config
	cmd := exec.Command("sudo", "grep", "^mode:", "/etc/crowdsec/bouncers/crowdsec-firewall-bouncer.yaml")
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Fallback: check which ipsets exist to determine mode
		if isCrowdSecIPSetMode() {
			return "ipset"
		}
		return "unknown"
	}

	// Parse mode from config: "mode: ipset" or "mode: iptables" or "mode: nftables"
	modeStr := strings.TrimSpace(string(output))
	parts := strings.Split(modeStr, ":")
	if len(parts) == 2 {
		mode := strings.TrimSpace(parts[1])
		return mode
	}

	return "unknown"
}

// ============================================================================
// SERVICE MANAGEMENT FUNCTIONS
// ============================================================================

// crowdsecServiceStart starts the CrowdSec service
func (w *WebSocketAgent) crowdsecServiceStart() *CommandResult {
	log.Printf("[INFO] CrowdSec: Starting service")

	if !isCrowdSecInstalled() {
		return &CommandResult{
			Success: false,
			Error:   "CrowdSec is not installed on this agent",
		}
	}

	// Execute systemctl start command
	cmd := exec.Command("sudo", "systemctl", "start", "crowdsec")
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("[ERROR] CrowdSec service start failed: %v - %s", err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to start service: %v - %s", err, string(output)),
		}
	}

	log.Printf("[SUCCESS] CrowdSec service started successfully")

	// Send immediate status update to gateway via WebSocket
	w.sendCrowdSecStatusUpdate("start")

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"action": "start",
			"output": string(output),
		},
	}
}

// crowdsecServiceStop stops the CrowdSec service
func (w *WebSocketAgent) crowdsecServiceStop() *CommandResult {
	log.Printf("[INFO] CrowdSec: Stopping service")

	if !isCrowdSecInstalled() {
		return &CommandResult{
			Success: false,
			Error:   "CrowdSec is not installed on this agent",
		}
	}

	// Execute systemctl stop command
	cmd := exec.Command("sudo", "systemctl", "stop", "crowdsec")
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("[ERROR] CrowdSec service stop failed: %v - %s", err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to stop service: %v - %s", err, string(output)),
		}
	}

	log.Printf("[SUCCESS] CrowdSec service stopped successfully")

	// Send immediate status update to gateway via WebSocket
	w.sendCrowdSecStatusUpdate("stop")

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"action": "stop",
			"output": string(output),
		},
	}
}

// crowdsecServiceRestart restarts the CrowdSec service
func (w *WebSocketAgent) crowdsecServiceRestart() *CommandResult {
	log.Printf("[INFO] CrowdSec: Restarting service")

	if !isCrowdSecInstalled() {
		return &CommandResult{
			Success: false,
			Error:   "CrowdSec is not installed on this agent",
		}
	}

	// Execute systemctl restart command
	cmd := exec.Command("sudo", "systemctl", "restart", "crowdsec")
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("[ERROR] CrowdSec service restart failed: %v - %s", err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to restart service: %v - %s", err, string(output)),
		}
	}

	log.Printf("[SUCCESS] CrowdSec service restarted successfully")

	// Send immediate status update to gateway via WebSocket
	w.sendCrowdSecStatusUpdate("restart")

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"action": "restart",
			"output": string(output),
		},
	}
}

// crowdsecServiceEnable enables the CrowdSec service (start on boot)
func (w *WebSocketAgent) crowdsecServiceEnable() *CommandResult {
	log.Printf("[INFO] CrowdSec: Enabling service (start on boot)")

	if !isCrowdSecInstalled() {
		return &CommandResult{
			Success: false,
			Error:   "CrowdSec is not installed on this agent",
		}
	}

	// Execute systemctl enable command
	cmd := exec.Command("sudo", "systemctl", "enable", "crowdsec")
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("[ERROR] CrowdSec service enable failed: %v - %s", err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to enable service: %v - %s", err, string(output)),
		}
	}

	log.Printf("[SUCCESS] CrowdSec service enabled successfully")

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"action": "enable",
			"output": string(output),
		},
	}
}

// crowdsecServiceDisable disables the CrowdSec service (do not start on boot)
func (w *WebSocketAgent) crowdsecServiceDisable() *CommandResult {
	log.Printf("[INFO] CrowdSec: Disabling service (do not start on boot)")

	if !isCrowdSecInstalled() {
		return &CommandResult{
			Success: false,
			Error:   "CrowdSec is not installed on this agent",
		}
	}

	// Execute systemctl disable command
	cmd := exec.Command("sudo", "systemctl", "disable", "crowdsec")
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("[ERROR] CrowdSec service disable failed: %v - %s", err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to disable service: %v - %s", err, string(output)),
		}
	}

	log.Printf("[SUCCESS] CrowdSec service disabled successfully")

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"action": "disable",
			"output": string(output),
		},
	}
}

// handleCrowdSecServiceControl handles CrowdSec service control WebSocket messages
func (w *WebSocketAgent) handleCrowdSecServiceControl(msg GatewayMessage) {
	action, ok := msg.Data["action"].(string)
	if !ok {
		log.Printf("[ERROR] CrowdSec service control: missing or invalid 'action' field")
		return
	}

	log.Printf("[INFO] CrowdSec service control: received %s command", action)

	var result *CommandResult

	switch action {
	case "start":
		result = w.crowdsecServiceStart()
	case "stop":
		result = w.crowdsecServiceStop()
	case "restart":
		result = w.crowdsecServiceRestart()
	case "enable":
		result = w.crowdsecServiceEnable()
	case "disable":
		result = w.crowdsecServiceDisable()
	default:
		log.Printf("[ERROR] CrowdSec service control: unknown action '%s'", action)
		result = &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Unknown action: %s", action),
		}
	}

	// Send response back to gateway (optional - gateway doesn't wait for response)
	log.Printf("[INFO] CrowdSec service control %s: success=%v", action, result.Success)
	if !result.Success {
		log.Printf("[ERROR] CrowdSec service control %s failed: %s", action, result.Error)
	}
}

// sendCrowdSecStatusUpdate sends immediate status update to gateway via WebSocket
func (w *WebSocketAgent) sendCrowdSecStatusUpdate(action string) {
	serviceRunning := getCrowdSecServiceStatus()

	log.Printf("[INFO] Sending CrowdSec status update to gateway: action=%s, service_running=%v", action, serviceRunning)

	// Send WebSocket message to gateway with current status
	msg := GatewayMessage{
		Type:      "crowdsec_status_update",
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"action":          action,
			"service_running": serviceRunning,
			"bouncer_mode":    getCrowdSecBouncerMode(),
		},
	}

	if err := w.sendMessage(msg); err != nil {
		log.Printf("[ERROR] Failed to send CrowdSec status update: %v", err)
	} else {
		log.Printf("[SUCCESS] CrowdSec status update sent to gateway")
	}
}
