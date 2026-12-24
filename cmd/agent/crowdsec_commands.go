package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// crowdsecBlockIP blocks an IP address or CIDR subnet using CrowdSec cscli
func (w *WebSocketAgent) crowdsecBlockIP(args map[string]interface{}) *CommandResult {
	ipAddress, _ := args["ip_address"].(string)
	decisionType, _ := args["decision_type"].(string)
	duration, _ := args["duration"].(string)
	reason, _ := args["reason"].(string)
	scenario, _ := args["scenario"].(string)

	if ipAddress == "" {
		return &CommandResult{
			Success: false,
			Error:   "ip_address is required",
		}
	}

	// Set default values
	decisionType = setDecisionTypeDefault(decisionType)
	duration = setDurationDefault(duration)
	reason = setReasonDefault(reason)
	scenario = setScenarioDefault(scenario)

	// Check for permanent ban
	duration = convertPermanentDuration(duration, &ipAddress, decisionType, reason)

	// Check if CrowdSec is installed
	if !isCrowdSecInstalled() {
		return &CommandResult{
			Success: false,
			Error:   "CrowdSec is not installed on this agent",
		}
	}

	// Validate IP/CIDR and build command
	cmdArgs, err := buildBlockCommand(ipAddress, decisionType, duration, reason, scenario)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   err.Error(),
		}
	}

	// Execute block command
	return executeBlockCommand(cmdArgs, ipAddress, decisionType, duration, reason)
}

// setDecisionTypeDefault returns default decision type if empty
func setDecisionTypeDefault(dt string) string {
	if dt == "" {
		return "ban"
	}
	return dt
}

// setDurationDefault returns default duration if empty
func setDurationDefault(d string) string {
	if d == "" {
		return "4h" // Default 4 hours
	}
	return d
}

// setReasonDefault returns default reason if empty
func setReasonDefault(r string) string {
	if r == "" {
		return "Manual block via Privycs Gateway"
	}
	return r
}

// setScenarioDefault returns default scenario if empty
func setScenarioDefault(s string) string {
	if s == "" {
		return "manual/privycs"
	}
	return s
}

// sanitizeCscliReason turns a free-text ban reason -- which may embed a Suricata
// signature containing shell metacharacters (e.g. > | $) and control characters --
// into a clean, single-line audit label. The reason is passed as a literal argv
// element to `cscli` via exec.Command (there is NO shell), so metacharacters here
// cannot inject a command; this is purely for a readable, well-formed audit trail.
// It drops control characters and shell metacharacters, collapses whitespace, and
// caps the length. A never-empty result keeps the --reason flag well-formed.
func sanitizeCscliReason(reason string) string {
	var b strings.Builder
	b.Grow(len(reason))
	for _, r := range reason {
		switch {
		case r == '\n' || r == '\r' || r == '\t':
			b.WriteByte(' ')
		case r < 0x20 || r == 0x7f:
			// drop other control characters
		case strings.ContainsRune(";&|><$`", r):
			b.WriteByte(' ')
		default:
			b.WriteRune(r)
		}
	}
	// Fields collapses runs of whitespace and trims the ends.
	out := strings.Join(strings.Fields(b.String()), " ")
	const maxReasonLen = 200
	if len(out) > maxReasonLen {
		out = strings.TrimSpace(out[:maxReasonLen])
	}
	if out == "" {
		out = "Privycs ban"
	}
	return out
}

// convertPermanentDuration converts "0" duration to 100 years
func convertPermanentDuration(duration string, ip *string, decisionType, reason string) string {
	isPermanent := (duration == "0")
	if isPermanent {
		logger.Info("CrowdSec: Blocking %s PERMANENTLY (100 years) (type: %s, reason: %s)",
			*ip, decisionType, reason)
		return "876000h" // 100 years - effectively permanent
	}

	logger.Info("CrowdSec: Blocking %s (type: %s, duration: %s, reason: %s)",
		*ip, decisionType, duration, reason)
	return duration
}

// buildBlockCommand builds and validates cscli block command
func buildBlockCommand(ipAddress, decisionType, duration, reason, scenario string) ([]string, error) {
	// Validate cscli command
	if err := security.ValidateCommand("cscli"); err != nil {
		logger.Error("CrowdSec command validation failed: %v", err)
		return nil, fmt.Errorf("command validation failed: %v", err)
	}

	// Validate sudo command
	if err := security.ValidateCommand("sudo"); err != nil {
		logger.Error("sudo command validation failed: %v", err)
		return nil, fmt.Errorf("sudo validation failed: %v", err)
	}

	// Validate IP/CIDR
	isIP, isCIDR, err := security.ValidateIPOrCIDR(ipAddress)
	if err != nil {
		logger.Error("Invalid IP/CIDR %s: %v", ipAddress, err)
		return nil, fmt.Errorf("invalid IP/CIDR: %v", err)
	}

	// Build command based on type
	cmdArgs := buildCscliCommand(ipAddress, isIP, isCIDR, decisionType, duration, reason, scenario)

	// Validate the STRUCTURAL arguments, but exempt the free-text --reason VALUE.
	// The reason embeds the Suricata signature, which legitimately contains shell
	// metacharacters (>, |, $) and words like "exec"/"eval" that the generic
	// shell-injection validator rejects. cscli is run via exec.Command (no shell),
	// so the reason is a literal argv element and cannot inject a command --
	// validating it only produced false-positive ban failures (the IP never got
	// blocked). It is separately normalised by sanitizeCscliReason above.
	toValidate := make([]string, 0, len(cmdArgs))
	skipReasonValue := false
	for _, a := range cmdArgs {
		if skipReasonValue {
			skipReasonValue = false
			continue // skip the --reason value itself
		}
		if a == "--reason" {
			skipReasonValue = true
		}
		toValidate = append(toValidate, a)
	}
	if err := security.ValidateArguments(toValidate); err != nil {
		logger.Error("CrowdSec argument validation failed: %v", err)
		return nil, fmt.Errorf("argument validation failed: %v", err)
	}

	return cmdArgs, nil
}

// buildCscliCommand constructs cscli command arguments
// IMPORTANT: scenario and reason are combined into --reason flag for cscli compatibility
// CrowdSec removed --scenario flag in newer versions, so we combine both into --reason
// Format: "scenario: reason" (e.g., "Suricata IDS Alert: ET CINS Active Threat... (Severity: high)")
func buildCscliCommand(target string, isIP, isCIDR bool, decisionType, duration, reason, scenario string) []string {
	cmdArgs := []string{"cscli", "decisions", "add"}

	// Use --ip for single IP, --range for CIDR
	if isIP {
		cmdArgs = append(cmdArgs, "--ip", target)
	} else if isCIDR {
		cmdArgs = append(cmdArgs, "--range", target)
	}

	// Combine scenario and reason for --reason flag (cscli no longer supports --scenario)
	combinedReason := reason
	if scenario != "" {
		// If scenario exists, prepend it to reason with clear separation
		combinedReason = scenario + ": " + reason
	}
	// Suricata signatures embedded in the reason legitimately contain shell
	// metacharacters and control characters; normalise to a clean single-line
	// audit label. (Injection-safe regardless: passed as literal argv, no shell.)
	combinedReason = sanitizeCscliReason(combinedReason)

	cmdArgs = append(cmdArgs,
		"--type", decisionType,
		"--duration", duration,
		"--reason", combinedReason,
	)

	return cmdArgs
}

// executeBlockCommand executes the cscli block command
func executeBlockCommand(cmdArgs []string, ipAddress, decisionType, duration, reason string) *CommandResult {
	cmd := execCommand(cmdArgs[0], cmdArgs[1:]...) // #nosec G204 -- arguments validated by security.ValidateArguments
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Error("CrowdSec block failed for %s: %v - %s", ipAddress, err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("cscli command failed: %v - %s", err, string(output)),
		}
	}

	logger.Info("CrowdSec: %s blocked successfully", ipAddress)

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

	logger.Info("CrowdSec: Unblocking IP %s", ipAddress)

	// Check if CrowdSec is installed
	if !isCrowdSecInstalled() {
		return &CommandResult{
			Success: false,
			Error:   "CrowdSec is not installed on this agent",
		}
	}

	// Build cscli command
	// cscli decisions delete --ip 1.2.3.4

	// Validate cscli command
	if err := security.ValidateCommand("cscli"); err != nil {
		logger.Error("CrowdSec command validation failed: %v", err)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}

	// Validate the address or network
	_, isRange, err := security.ValidateIPOrCIDR(ipAddress)
	if err != nil {
		logger.Error("Invalid IP address %s: %v", ipAddress, err)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("invalid IP address: %v", err),
		}
	}
	selector := "--ip"
	if isRange {
		selector = "--range"
	}

	// Validate sudo command
	if err := security.ValidateCommand("sudo"); err != nil {
		logger.Error("sudo command validation failed: %v", err)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("sudo validation failed: %v", err),
		}
	}

	cmdArgs := []string{
		"cscli", "decisions", "delete",
		selector, ipAddress,
	}

	// Validate all arguments
	if err := security.ValidateArguments(cmdArgs); err != nil {
		logger.Error("CrowdSec argument validation failed: %v", err)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}

	// Execute cscli command
	cmd := execCommand(cmdArgs[0], cmdArgs[1:]...) // #nosec G204 -- arguments validated by security.ValidateArguments
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Check if error is "no decision found" - this is not a failure
		if strings.Contains(string(output), "no decision found") ||
			strings.Contains(string(output), "decision doesn't exist") {
			logger.Info("CrowdSec: No active decision found for IP %s", ipAddress)
			return &CommandResult{
				Success: true,
				Result: map[string]interface{}{
					"ip_address": ipAddress,
					"message":    "No active decision found for this IP",
					"output":     string(output),
				},
			}
		}

		logger.Error("CrowdSec unblock failed for IP %s: %v - %s", ipAddress, err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("cscli command failed: %v - %s", err, string(output)),
		}
	}

	logger.Info("CrowdSec: IP %s unblocked successfully", ipAddress)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"ip_address": ipAddress,
			"output":     string(output),
		},
	}
}

// getIPSetSize gets the size of CrowdSec ipsets
func getIPSetSize(ipsetName string) int {
	cmd := execCommand("ipset", "list", ipsetName)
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
			strings.HasPrefix(line, "Number of entries:") || strings.HasPrefix(line, "Members:") {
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
	cmd := execCommand("systemctl", "is-active", "crowdsec")
	err := cmd.Run()
	return err == nil
}

// getCrowdSecBouncerMode gets the bouncer mode from config
func getCrowdSecBouncerMode() string {
	// Try to read bouncer config
	cmd := execCommand("grep", "^mode:", "/etc/crowdsec/bouncers/crowdsec-firewall-bouncer.yaml")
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
	logger.Info("CrowdSec: Starting service")

	if !isCrowdSecInstalled() {
		return &CommandResult{
			Success: false,
			Error:   "CrowdSec is not installed on this agent",
		}
	}

	// Execute systemctl start command
	cmd := execCommand("systemctl", "start", "crowdsec")
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Error("CrowdSec service start failed: %v - %s", err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to start service: %v - %s", err, string(output)),
		}
	}

	logger.Info("CrowdSec service started successfully")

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
	logger.Info("CrowdSec: Stopping service")

	if !isCrowdSecInstalled() {
		return &CommandResult{
			Success: false,
			Error:   "CrowdSec is not installed on this agent",
		}
	}

	// Execute systemctl stop command
	cmd := execCommand("systemctl", "stop", "crowdsec")
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Error("CrowdSec service stop failed: %v - %s", err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to stop service: %v - %s", err, string(output)),
		}
	}

	logger.Info("CrowdSec service stopped successfully")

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
	logger.Info("CrowdSec: Restarting service")

	if !isCrowdSecInstalled() {
		return &CommandResult{
			Success: false,
			Error:   "CrowdSec is not installed on this agent",
		}
	}

	// Execute systemctl restart command
	cmd := execCommand("systemctl", "restart", "crowdsec")
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Error("CrowdSec service restart failed: %v - %s", err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to restart service: %v - %s", err, string(output)),
		}
	}

	logger.Info("CrowdSec service restarted successfully")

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
	logger.Info("CrowdSec: Enabling service (start on boot)")

	if !isCrowdSecInstalled() {
		return &CommandResult{
			Success: false,
			Error:   "CrowdSec is not installed on this agent",
		}
	}

	// Execute systemctl enable command
	cmd := execCommand("systemctl", "enable", "crowdsec")
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Error("CrowdSec service enable failed: %v - %s", err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to enable service: %v - %s", err, string(output)),
		}
	}

	logger.Info("CrowdSec service enabled successfully")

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
	logger.Info("CrowdSec: Disabling service (do not start on boot)")

	if !isCrowdSecInstalled() {
		return &CommandResult{
			Success: false,
			Error:   "CrowdSec is not installed on this agent",
		}
	}

	// Execute systemctl disable command
	cmd := execCommand("systemctl", "disable", "crowdsec")
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Error("CrowdSec service disable failed: %v - %s", err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to disable service: %v - %s", err, string(output)),
		}
	}

	logger.Info("CrowdSec service disabled successfully")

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
		logger.Error("CrowdSec service control: missing or invalid 'action' field")
		return
	}

	logger.Info("CrowdSec service control: received %s command", action)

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
		logger.Error("CrowdSec service control: unknown action '%s'", action)
		result = &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Unknown action: %s", action),
		}
	}

	// Send response back to gateway (optional - gateway doesn't wait for response)
	logger.Info("CrowdSec service control %s: success=%v", action, result.Success)
	if !result.Success {
		logger.Error("CrowdSec service control %s failed: %s", action, result.Error)
	}
}

// sendCrowdSecStatusUpdate sends immediate status update to gateway via WebSocket
func (w *WebSocketAgent) sendCrowdSecStatusUpdate(action string) {
	serviceRunning := getCrowdSecServiceStatus()

	logger.Info("Sending CrowdSec status update to gateway: action=%s, service_running=%v", action, serviceRunning)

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
		logger.Error("Failed to send CrowdSec status update: %v", err)
	} else {
		logger.Info("CrowdSec status update sent to gateway")
	}
}

// ============================================================================
// DEPLOYMENT FUNCTIONS
// ============================================================================

// sendCrowdSecDeployProgress sends real-time progress updates for CrowdSec deployment
func (w *WebSocketAgent) sendCrowdSecDeployProgress(step string, progress int, message string, status string) {
	progressMsg := GatewayMessage{
		Type:      "crowdsec_install_progress",
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"step":     step,
			"progress": progress,
			"log":      message,
			"status":   status,
		},
	}
	if err := w.SendMessage(progressMsg); err != nil {
		logger.Error("Failed to send CrowdSec deploy progress: %v", err)
	}
}

// crowdsecDeploy installs and configures CrowdSec with ipset mode
func (w *WebSocketAgent) crowdsecDeploy(args map[string]interface{}) *CommandResult {
	logger.Info("CrowdSec: Starting deployment")

	// Check if CrowdSec is already fully installed (binary + bouncer service running)
	// If only the binary exists but bouncer is not running, allow re-installation
	// to recover from partial installs (e.g., gateway crash during install)
	forceReinstall, _ := args["force"].(bool)
	if isCrowdSecInstalled() && !forceReinstall {
		// Check if bouncer is actually running - if not, this is a partial install
		bouncerRunning := false
		checkCmd := execCommand("systemctl", "is-active", "crowdsec-firewall-bouncer")
		if out, err := checkCmd.Output(); err == nil && strings.TrimSpace(string(out)) == "active" {
			bouncerRunning = true
		}
		if bouncerRunning {
			logger.Warning("CrowdSec is already fully installed")
			w.sendCrowdSecDeployProgress("check", 0, "CrowdSec is already installed", "error")
			return &CommandResult{
				Success: false,
				Error:   "CrowdSec is already installed on this agent",
			}
		}
		logger.Info("CrowdSec binary found but bouncer not running - continuing with installation (partial install recovery)")
		w.sendCrowdSecDeployProgress("check", 5, "Recovering partial installation", "in_progress")
	}

	// Get options from args
	configureIPSet, _ := args["configure_ipset"].(bool)
	startService, _ := args["start_service"].(bool)

	// Step 1: System check
	w.sendCrowdSecDeployProgress("check", 5, "Checking system requirements", "in_progress")
	distro := detectDistribution()
	w.sendCrowdSecDeployProgress("check", 10, fmt.Sprintf("Detected distribution: %s", distro), "in_progress")

	// Step 2: Add CrowdSec repository and install
	w.sendCrowdSecDeployProgress("packages", 15, "Installing CrowdSec package", "in_progress")
	if err := installCrowdSecPackage(); err != nil {
		logger.Error("Failed to install CrowdSec package: %v", err)
		w.sendCrowdSecDeployProgress("packages", 15, fmt.Sprintf("Package installation failed: %v", err), "error")
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to install CrowdSec package: %v", err),
		}
	}
	w.sendCrowdSecDeployProgress("packages", 30, "CrowdSec package installed", "in_progress")

	// Step 3: Install firewall bouncer
	w.sendCrowdSecDeployProgress("bouncer", 35, "Installing firewall bouncer (iptables)", "in_progress")
	if err := installCrowdSecBouncer(); err != nil {
		logger.Error("Failed to install firewall bouncer: %v", err)
		w.sendCrowdSecDeployProgress("bouncer", 35, fmt.Sprintf("Bouncer installation failed: %v", err), "error")
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to install firewall bouncer: %v", err),
		}
	}
	w.sendCrowdSecDeployProgress("bouncer", 45, "Firewall bouncer installed", "in_progress")

	// Step 4: Configure ipset mode if requested
	if configureIPSet {
		w.sendCrowdSecDeployProgress("config", 50, "Configuring ipset mode", "in_progress")
		if err := configureCrowdSecIPSetMode(); err != nil {
			logger.Error("Failed to configure ipset mode: %v", err)
			w.sendCrowdSecDeployProgress("config", 50, fmt.Sprintf("IPSet configuration failed: %v", err), "error")
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("Failed to configure ipset mode: %v", err),
			}
		}
		w.sendCrowdSecDeployProgress("config", 55, "IPSet mode configured", "in_progress")
	} else {
		w.sendCrowdSecDeployProgress("config", 55, "Skipping ipset configuration", "in_progress")
	}

	// Step 5: Update hub and install collections
	w.sendCrowdSecDeployProgress("collections", 58, "Updating CrowdSec hub", "in_progress")
	cmd := execCommand("cscli", "hub", "update")
	if output, err := cmd.CombinedOutput(); err != nil {
		logger.Warning("Failed to update CrowdSec hub: %v - %s", err, string(output))
		w.sendCrowdSecDeployProgress("collections", 60, "Hub update warning (continuing)", "in_progress")
	} else {
		w.sendCrowdSecDeployProgress("collections", 62, "CrowdSec hub updated", "in_progress")
	}

	// Install essential collections
	essentialCollections := []string{
		"crowdsecurity/linux",
		"crowdsecurity/sshd",
		"crowdsecurity/iptables",
		"crowdsecurity/base-http-scenarios",
	}
	for i, collection := range essentialCollections {
		progress := 65 + (i * 5)
		w.sendCrowdSecDeployProgress("collections", progress, fmt.Sprintf("Installing collection: %s", collection), "in_progress")
		cmd = execCommand("cscli", "collections", "install", collection)
		if output, err := cmd.CombinedOutput(); err != nil {
			logger.Warning("Failed to install collection %s: %v - %s", collection, err, string(output))
			w.sendCrowdSecDeployProgress("collections", progress, fmt.Sprintf("Warning: %s install failed (non-critical)", collection), "in_progress")
		} else {
			logger.Info("Installed CrowdSec collection: %s", collection)
		}
	}
	w.sendCrowdSecDeployProgress("collections", 82, "Collections installed", "in_progress")

	// Step 6: Enable service on boot
	w.sendCrowdSecDeployProgress("service", 85, "Enabling CrowdSec service", "in_progress")
	cmd = execCommand("systemctl", "enable", "crowdsec")
	if output, err := cmd.CombinedOutput(); err != nil {
		logger.Warning("Failed to enable CrowdSec service: %v - %s", err, string(output))
	}

	// Step 7: Start service
	if startService {
		w.sendCrowdSecDeployProgress("service", 88, "Starting CrowdSec service", "in_progress")
		cmd := execCommand("systemctl", "start", "crowdsec")
		if output, err := cmd.CombinedOutput(); err != nil {
			logger.Error("Failed to start CrowdSec service: %v - %s", err, string(output))
			w.sendCrowdSecDeployProgress("service", 88, fmt.Sprintf("Service start failed: %v", err), "error")
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("Failed to start CrowdSec service: %v - %s", err, string(output)),
			}
		}
		logger.Info("CrowdSec service started")

		// Wait for service to initialize
		time.Sleep(2 * time.Second)

		// Ensure ipset infrastructure is created
		w.ensureCrowdSecInfrastructure()
		w.sendCrowdSecDeployProgress("service", 95, "CrowdSec service running", "in_progress")
	} else {
		w.sendCrowdSecDeployProgress("service", 95, "Skipping service start", "in_progress")
	}

	// Step 8: Verify installation
	w.sendCrowdSecDeployProgress("verify", 98, "Verifying installation", "in_progress")
	verifyCmd := execCommand("cscli", "version")
	if output, err := verifyCmd.CombinedOutput(); err == nil {
		w.sendCrowdSecDeployProgress("verify", 100, fmt.Sprintf("CrowdSec installed: %s", strings.TrimSpace(string(output))), "success")
	} else {
		w.sendCrowdSecDeployProgress("verify", 100, "CrowdSec deployment completed", "success")
	}

	logger.Info("CrowdSec deployment completed successfully")

	// Send status update
	w.sendCrowdSecStatusUpdate("deploy")

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"message":         "CrowdSec deployed successfully",
			"ipset_mode":      configureIPSet,
			"service_started": startService,
		},
	}
}

// installCrowdSecPackage installs CrowdSec using distribution package manager
func installCrowdSecPackage() error {
	// Detect distribution
	distro := detectDistribution()
	logger.Info("Detected distribution: %s", distro)

	switch distro {
	case "debian", "ubuntu":
		return installCrowdSecDebian()
	case "rhel", "centos", "rocky", "alma":
		return installCrowdSecRedHat()
	default:
		return fmt.Errorf("unsupported distribution: %s", distro)
	}
}

// installCrowdSecDebian installs CrowdSec on Debian/Ubuntu
func installCrowdSecDebian() error {
	// Fix any broken dpkg state from previous partial installations
	fixCmd := aptCommand("--fix-broken", "install", "-y")
	_, _ = fixCmd.CombinedOutput()
	dpkgFix := execCommand("dpkg", "--configure", "-a")
	dpkgFix.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
	_, _ = dpkgFix.CombinedOutput()

	// Step 1: Update packages and install prerequisites
	cmd := aptCommand("update", "-qq")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("apt-get update failed: %v - %s", err, string(output))
	}

	cmd = aptCommand("install", "-y", "-qq", "curl", "gnupg")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to install prerequisites: %v - %s", err, string(output))
	}

	// Step 2: Download GPG key (curl) then dearmor (gpg) as separate steps
	// Use unpredictable temp file for GPG key (prevents TOCTOU symlink attacks)
	gpgTmpFile, tmpErr := os.CreateTemp("", "crowdsec-gpgkey-*.asc")
	if tmpErr != nil {
		return fmt.Errorf("failed to create temp file for GPG key: %v", tmpErr)
	}
	gpgTmpPath := gpgTmpFile.Name()
	_ = gpgTmpFile.Close()
	defer func() { _ = os.Remove(gpgTmpPath) }()

	// Without sudo: root may not write the agent user's file in sticky /tmp
	// (fs.protected_regular). The download needs no privileges.
	curlCmd := execCommandWithoutSudo("curl", "-fsSL", "-o", gpgTmpPath, "https://packagecloud.io/crowdsec/crowdsec/gpgkey")
	if output, err := curlCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to download CrowdSec GPG key: %v - %s", err, string(output))
	}

	gpgCmd := execCommand("gpg", "--batch", "--yes", "--dearmor", "-o", "/usr/share/keyrings/crowdsec-archive-keyring.gpg", gpgTmpPath)
	if output, err := gpgCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to dearmor CrowdSec GPG key: %v - %s", err, string(output))
	}

	// Step 3: Write repo file directly (no shell pipe needed)
	repoLine := "deb [signed-by=/usr/share/keyrings/crowdsec-archive-keyring.gpg] https://packagecloud.io/crowdsec/crowdsec/any/ any main\n"
	if err := writeFileWithSudo("/etc/apt/sources.list.d/crowdsec.list", []byte(repoLine), 0644); err != nil {
		return fmt.Errorf("failed to write CrowdSec repo file: %v", err)
	}

	// Step 4: Update and install CrowdSec
	cmd = aptCommand("update", "-qq")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("apt-get update after repo add failed: %v - %s", err, string(output))
	}

	cmd = aptCommand("install", "-y", "-qq", "crowdsec")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to install CrowdSec: %v - %s", err, string(output))
	}

	// Cleanup temp file
	_ = os.Remove("/tmp/crowdsec-gpgkey.asc")

	return nil
}

// installCrowdSecRedHat installs CrowdSec on RedHat/CentOS/Rocky/Alma
func installCrowdSecRedHat() error {
	// packagecloud publishes CrowdSec RPMs for el/7, el/8, el/9 -- there is no
	// el/10 repo, and the old code hardcoded el/8. Use el/9 for EL9+ (ABI-
	// compatible on EL10) and the exact major for el7/el8.
	elVer := "9"
	if out, e := execCommand("rpm", "-E", "%rhel").CombinedOutput(); e == nil {
		if m := strings.TrimSpace(string(out)); m != "" {
			if n, err := strconv.Atoi(m); err == nil && n < 9 {
				elVer = m
			}
		}
	}
	rpmArch := "x86_64"
	if out, e := execCommand("uname", "-m").CombinedOutput(); e == nil {
		if a := strings.TrimSpace(string(out)); a != "" {
			rpmArch = a
		}
	}

	// GPG key.
	if output, err := execCommand("curl", "-fsSL", "-o", "/etc/pki/rpm-gpg/RPM-GPG-KEY-crowdsec",
		"https://packagecloud.io/crowdsec/crowdsec/gpgkey").CombinedOutput(); err != nil {
		return fmt.Errorf("failed to download CrowdSec GPG key: %v - %s", err, string(output))
	}

	// Write the .repo file directly instead of yum-config-manager, which depends
	// on a plugin package that is not reliably present on dnf5 (EL10).
	repo := fmt.Sprintf(`[crowdsec]
name=CrowdSec
baseurl=https://packagecloud.io/crowdsec/crowdsec/el/%s/%s
enabled=1
gpgcheck=1
gpgkey=https://packagecloud.io/crowdsec/crowdsec/gpgkey
`, elVer, rpmArch)
	if err := writeFileWithSudo("/etc/yum.repos.d/crowdsec.repo", []byte(repo), 0644); err != nil {
		return fmt.Errorf("failed to write CrowdSec repo file: %w", err)
	}

	// Install CrowdSec.
	if output, err := execCommand("dnf", "install", "-y", "crowdsec").CombinedOutput(); err != nil {
		return fmt.Errorf("failed to install CrowdSec: %v - %s", err, string(output))
	}

	return nil
}

// installCrowdSecBouncer installs the firewall bouncer
func installCrowdSecBouncer() error {
	distro := detectDistribution()

	switch distro {
	case "debian", "ubuntu":
		cmd := aptCommand("install", "-y", "-qq", "crowdsec-firewall-bouncer-iptables")
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to install bouncer: %v - %s", err, string(output))
		}
	case "rhel", "centos", "rocky", "alma":
		cmd := execCommand("yum", "install", "-y", "crowdsec-firewall-bouncer-iptables")
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to install bouncer: %v - %s", err, string(output))
		}
	default:
		return fmt.Errorf("unsupported distribution: %s", distro)
	}

	return nil
}

// configureCrowdSecIPSetMode configures the bouncer to use ipset mode
func configureCrowdSecIPSetMode() error {
	configPath := "/etc/crowdsec/bouncers/crowdsec-firewall-bouncer.yaml"

	// Use sed to update the mode configuration
	cmd := execCommand("sed", "-i", "s/^mode:.*/mode: ipset/", configPath)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to configure ipset mode: %v - %s", err, string(output))
	}

	// Verify the change
	cmd = execCommand("grep", "^mode:", configPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to verify ipset mode configuration: %v", err)
	}

	logger.Debug("Bouncer mode configuration: %s", strings.TrimSpace(string(output)))

	return nil
}

// detectDistribution detects the Linux distribution
func detectDistribution() string {
	// Check /etc/os-release using Go file I/O (no shell)
	osRelease, err := readFileWithSudo("/etc/os-release")
	if err != nil {
		logger.Warning("Failed to read /etc/os-release: %v", err)
		return "unknown"
	}
	// Parse ID= line from os-release
	var output []byte
	for _, line := range strings.Split(string(osRelease), "\n") {
		if strings.HasPrefix(line, "ID=") {
			val := strings.TrimPrefix(line, "ID=")
			val = strings.Trim(val, "\"'")
			output = []byte(val)
			break
		}
	}
	if len(output) == 0 {
		logger.Warning("Failed to find ID in /etc/os-release")
		return "unknown"
	}

	distro := strings.TrimSpace(string(output))
	distro = strings.ToLower(distro)

	// Map variants to base distributions
	switch distro {
	case "debian", "ubuntu", "linuxmint", "pop":
		return "debian"
	case "rhel", "centos", "rocky", "almalinux", "fedora":
		return "rhel"
	default:
		return distro
	}
}

// ============================================================================
// VERSION AND UPDATE MANAGEMENT
// ============================================================================

// getCrowdSecVersion retrieves installed CrowdSec version
func getCrowdSecVersion() string {
	cmd := execCommand("crowdsec", "-version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "unknown"
	}

	// Parse version from output: "version: v1.7.1-debian-pragmatic-amd64-259d0f2e"
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "version:") {
			parts := strings.Split(line, ":")
			if len(parts) >= 2 {
				version := strings.TrimSpace(parts[1])
				// Remove leading 'v' if present
				version = strings.TrimPrefix(version, "v")

				// Extract only numeric version (e.g., "1.7.1-debian-..." -> "1.7.1")
				// This ensures we compare only semantic versions, not build metadata
				if strings.Contains(version, "-") {
					versionParts := strings.Split(version, "-")
					version = versionParts[0]
				}

				return version
			}
		}
	}

	return "unknown"
}

// crowdsecCheckUpdate checks for available CrowdSec updates
func (w *WebSocketAgent) crowdsecCheckUpdate(args map[string]interface{}) *CommandResult {
	logger.Info("CrowdSec: Checking for updates")

	if !isCrowdSecInstalled() {
		return &CommandResult{
			Success: false,
			Error:   "CrowdSec is not installed",
		}
	}

	currentVersion := getCrowdSecVersion()
	distro := detectDistribution()

	var availableVersion string
	var updateAvailable bool

	// Check available version based on distribution
	switch distro {
	case "debian":
		// Use apt-cache policy to check available version
		cmd := execCommand("apt-cache", "policy", "crowdsec")
		output, err := cmd.CombinedOutput()
		if err != nil {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("Failed to check for updates: %v", err),
			}
		}

		availableVersion = parseAvailableVersionFromApt(string(output))

	case "rhel":
		// Use yum check-update to check available version
		cmd := execCommand("yum", "list", "updates", "crowdsec")
		output, err := cmd.CombinedOutput()
		// yum returns exit code 0 if updates available, 1 if not
		if err == nil {
			availableVersion = parseAvailableVersionFromYum(string(output))
		} else {
			// No updates available
			availableVersion = currentVersion
		}

	default:
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Unsupported distribution: %s", distro),
		}
	}

	updateAvailable = currentVersion != availableVersion && availableVersion != "unknown" && availableVersion != ""

	logger.Info("CrowdSec version check completed (current=%s, available=%s, update_available=%v)",
		currentVersion, availableVersion, updateAvailable)

	return &CommandResult{
		Success: true,
		Error:   "Version check completed",
		Result: map[string]interface{}{
			"current_version":   currentVersion,
			"available_version": availableVersion,
			"update_available":  updateAvailable,
		},
	}
}

// parseAvailableVersionFromApt parses available version from apt-cache policy output
func parseAvailableVersionFromApt(output string) string {
	lines := strings.Split(output, "\n")
	for i, line := range lines {
		if strings.Contains(line, "Candidate:") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				version := parts[1]
				// Remove epoch if present (e.g., "1:1.5.6-1" -> "1.5.6-1")
				if strings.Contains(version, ":") {
					versionParts := strings.Split(version, ":")
					if len(versionParts) == 2 {
						version = versionParts[1]
					}
				}
				// Remove package suffix (e.g., "1.5.6-1" -> "1.5.6")
				if strings.Contains(version, "-") {
					versionParts := strings.Split(version, "-")
					version = versionParts[0]
				}
				return version
			}
		}
		// Also check for "Installed:" line context
		if i > 0 && strings.Contains(lines[i-1], "Installed:") {
			continue
		}
	}
	return "unknown"
}

// parseAvailableVersionFromYum parses available version from yum list updates output
func parseAvailableVersionFromYum(output string) string {
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.Contains(line, "crowdsec.") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				version := parts[1]
				// Remove package suffix
				if strings.Contains(version, "-") {
					versionParts := strings.Split(version, "-")
					version = versionParts[0]
				}
				return version
			}
		}
	}
	return "unknown"
}

// crowdsecPerformUpdate performs CrowdSec package update
func (w *WebSocketAgent) crowdsecPerformUpdate(args map[string]interface{}) *CommandResult {
	logger.Info("CrowdSec: Starting update")

	if !isCrowdSecInstalled() {
		return &CommandResult{
			Success: false,
			Error:   "CrowdSec is not installed",
		}
	}

	distro := detectDistribution()
	var cmd *exec.Cmd

	switch distro {
	case "debian":
		// Update CrowdSec on Debian/Ubuntu
		cmd = aptCommand("update", "-qq")
		if err := cmd.Run(); err != nil {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("Failed to update package list: %v", err),
			}
		}

		cmd = aptCommand("install", "--only-upgrade", "-y", "crowdsec", "crowdsec-firewall-bouncer-iptables")
		output, err := cmd.CombinedOutput()
		if err != nil {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("Failed to upgrade CrowdSec: %v - %s", err, string(output)),
			}
		}

	case "rhel":
		// Update CrowdSec on RedHat/CentOS
		cmd = execCommand("yum", "update", "-y", "crowdsec", "crowdsec-firewall-bouncer-iptables")
		output, err := cmd.CombinedOutput()
		if err != nil {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("Failed to upgrade CrowdSec: %v - %s", err, string(output)),
			}
		}

	default:
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Unsupported distribution: %s", distro),
		}
	}

	// Restart CrowdSec service to apply update
	cmd = execCommand("systemctl", "restart", "crowdsec")
	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to restart CrowdSec service: %v", err)
	}

	// Get new version
	newVersion := getCrowdSecVersion()

	logger.Info("CrowdSec updated successfully (new version: %s)", newVersion)

	return &CommandResult{
		Success: true,
		Error:   "CrowdSec updated successfully",
		Result: map[string]interface{}{
			"new_version": newVersion,
		},
	}
}
