package main

import (
	"fmt"
	"log"
	"os/exec"
	"strings"
	"time"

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

// convertPermanentDuration converts "0" duration to 100 years
func convertPermanentDuration(duration string, ip *string, decisionType, reason string) string {
	isPermanent := (duration == "0")
	if isPermanent {
		log.Printf("[INFO] CrowdSec: Blocking %s PERMANENTLY (100 years) (type: %s, reason: %s)",
			*ip, decisionType, reason)
		return "876000h" // 100 years - effectively permanent
	}

	log.Printf("[INFO] CrowdSec: Blocking %s (type: %s, duration: %s, reason: %s)",
		*ip, decisionType, duration, reason)
	return duration
}

// buildBlockCommand builds and validates cscli block command
func buildBlockCommand(ipAddress, decisionType, duration, reason, scenario string) ([]string, error) {
	// Validate cscli command
	if err := security.ValidateCommand("cscli"); err != nil {
		log.Printf("[ERROR] CrowdSec command validation failed: %v", err)
		return nil, fmt.Errorf("command validation failed: %v", err)
	}

	// Validate sudo command
	if err := security.ValidateCommand("sudo"); err != nil {
		log.Printf("[ERROR] sudo command validation failed: %v", err)
		return nil, fmt.Errorf("sudo validation failed: %v", err)
	}

	// Validate IP/CIDR
	isIP, isCIDR, err := security.ValidateIPOrCIDR(ipAddress)
	if err != nil {
		log.Printf("[ERROR] Invalid IP/CIDR %s: %v", ipAddress, err)
		return nil, fmt.Errorf("invalid IP/CIDR: %v", err)
	}

	// Build command based on type
	cmdArgs := buildCscliCommand(ipAddress, isIP, isCIDR, decisionType, duration, reason, scenario)

	// Validate all arguments
	if err := security.ValidateArguments(cmdArgs); err != nil {
		log.Printf("[ERROR] CrowdSec argument validation failed: %v", err)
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

	cmdArgs = append(cmdArgs,
		"--type", decisionType,
		"--duration", duration,
		"--reason", combinedReason,
	)

	return cmdArgs
}

// executeBlockCommand executes the cscli block command
func executeBlockCommand(cmdArgs []string, ipAddress, decisionType, duration, reason string) *CommandResult {
	cmd := exec.Command("sudo", cmdArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("[ERROR] CrowdSec block failed for %s: %v - %s", ipAddress, err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("cscli command failed: %v - %s", err, string(output)),
		}
	}

	log.Printf("[SUCCESS] CrowdSec: %s blocked successfully", ipAddress)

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

	// Validate cscli command
	if err := security.ValidateCommand("cscli"); err != nil {
		log.Printf("[ERROR] CrowdSec command validation failed: %v", err)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}

	// Validate IP address
	if err := security.ValidateIPAddress(ipAddress); err != nil {
		log.Printf("[ERROR] Invalid IP address %s: %v", ipAddress, err)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("invalid IP address: %v", err),
		}
	}

	// Validate sudo command
	if err := security.ValidateCommand("sudo"); err != nil {
		log.Printf("[ERROR] sudo command validation failed: %v", err)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("sudo validation failed: %v", err),
		}
	}

	cmdArgs := []string{
		"cscli", "decisions", "delete",
		"--ip", ipAddress,
	}

	// Validate all arguments
	if err := security.ValidateArguments(cmdArgs); err != nil {
		log.Printf("[ERROR] CrowdSec argument validation failed: %v", err)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}

	// Execute cscli command
	cmd := exec.Command("sudo", cmdArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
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

// ============================================================================
// DEPLOYMENT FUNCTIONS
// ============================================================================

// crowdsecDeploy installs and configures CrowdSec with ipset mode
func (w *WebSocketAgent) crowdsecDeploy(args map[string]interface{}) *CommandResult {
	log.Printf("[INFO] CrowdSec: Starting deployment")

	// Check if CrowdSec is already installed
	if isCrowdSecInstalled() {
		log.Printf("[WARNING] CrowdSec is already installed")
		return &CommandResult{
			Success: false,
			Error:   "CrowdSec is already installed on this agent",
		}
	}

	// Get options from args
	configureIPSet, _ := args["configure_ipset"].(bool)
	startService, _ := args["start_service"].(bool)

	// Step 1: Add CrowdSec repository and install
	log.Printf("[INFO] Step 1/5: Installing CrowdSec package")
	if err := installCrowdSecPackage(); err != nil {
		log.Printf("[ERROR] Failed to install CrowdSec package: %v", err)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to install CrowdSec package: %v", err),
		}
	}
	log.Printf("[SUCCESS] CrowdSec package installed")

	// Step 2: Install firewall bouncer
	log.Printf("[INFO] Step 2/5: Installing firewall bouncer")
	if err := installCrowdSecBouncer(); err != nil {
		log.Printf("[ERROR] Failed to install firewall bouncer: %v", err)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to install firewall bouncer: %v", err),
		}
	}
	log.Printf("[SUCCESS] Firewall bouncer installed")

	// Step 3: Configure ipset mode if requested
	if configureIPSet {
		log.Printf("[INFO] Step 3/5: Configuring ipset mode")
		if err := configureCrowdSecIPSetMode(); err != nil {
			log.Printf("[ERROR] Failed to configure ipset mode: %v", err)
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("Failed to configure ipset mode: %v", err),
			}
		}
		log.Printf("[SUCCESS] IPSet mode configured")
	} else {
		log.Printf("[INFO] Step 3/5: Skipping ipset configuration (not requested)")
	}

	// Step 4: Enable service on boot
	log.Printf("[INFO] Step 4/5: Enabling CrowdSec service")
	cmd := exec.Command("sudo", "systemctl", "enable", "crowdsec")
	if output, err := cmd.CombinedOutput(); err != nil {
		log.Printf("[WARNING] Failed to enable CrowdSec service: %v - %s", err, string(output))
	} else {
		log.Printf("[SUCCESS] CrowdSec service enabled")
	}

	// Step 5: Start service if requested
	if startService {
		log.Printf("[INFO] Step 5/5: Starting CrowdSec service")
		cmd := exec.Command("sudo", "systemctl", "start", "crowdsec")
		if output, err := cmd.CombinedOutput(); err != nil {
			log.Printf("[ERROR] Failed to start CrowdSec service: %v - %s", err, string(output))
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("Failed to start CrowdSec service: %v - %s", err, string(output)),
			}
		}
		log.Printf("[SUCCESS] CrowdSec service started")

		// Wait a moment for service to initialize
		time.Sleep(2 * time.Second)

		// Ensure ipset infrastructure is created
		w.ensureCrowdSecInfrastructure()
	} else {
		log.Printf("[INFO] Step 5/5: Skipping service start (not requested)")
	}

	log.Printf("[SUCCESS] CrowdSec deployment completed successfully")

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
	log.Printf("[INFO] Detected distribution: %s", distro)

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
	// Add CrowdSec repository
	commands := [][]string{
		{"sudo", "apt-get", "update"},
		{"sudo", "apt-get", "install", "-y", "curl", "gnupg"},
		{"sudo", "bash", "-c", "curl -fsSL https://packagecloud.io/crowdsec/crowdsec/gpgkey | gpg --dearmor -o /usr/share/keyrings/crowdsec-archive-keyring.gpg"},
		{"sudo", "bash", "-c", "echo 'deb [signed-by=/usr/share/keyrings/crowdsec-archive-keyring.gpg] https://packagecloud.io/crowdsec/crowdsec/any/ any main' > /etc/apt/sources.list.d/crowdsec.list"},
		{"sudo", "apt-get", "update"},
		{"sudo", "apt-get", "install", "-y", "crowdsec"},
	}

	for _, cmdArgs := range commands {
		// Validate command
		if err := security.ValidateCommand(cmdArgs[0]); err != nil {
			return fmt.Errorf("command validation failed for %s: %w", cmdArgs[0], err)
		}

		// Validate arguments
		if err := security.ValidateArguments(cmdArgs); err != nil {
			return fmt.Errorf("argument validation failed: %w", err)
		}

		cmd := exec.Command(cmdArgs[0], cmdArgs[1:]...) // #nosec G204 -- arguments validated by security.ValidateArguments
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("command failed: %v - %s", err, string(output))
		}
	}

	return nil
}

// installCrowdSecRedHat installs CrowdSec on RedHat/CentOS/Rocky/Alma
func installCrowdSecRedHat() error {
	// Add CrowdSec repository
	commands := [][]string{
		{"sudo", "yum", "install", "-y", "yum-utils"},
		{"sudo", "yum-config-manager", "--add-repo", "https://packagecloud.io/crowdsec/crowdsec/el/8/$basearch"},
		{"sudo", "bash", "-c", "curl -fsSL https://packagecloud.io/crowdsec/crowdsec/gpgkey | tee /etc/pki/rpm-gpg/RPM-GPG-KEY-crowdsec"},
		{"sudo", "yum", "install", "-y", "crowdsec"},
	}

	for _, cmdArgs := range commands {
		// Validate command
		if err := security.ValidateCommand(cmdArgs[0]); err != nil {
			return fmt.Errorf("command validation failed for %s: %w", cmdArgs[0], err)
		}

		// Validate arguments
		if err := security.ValidateArguments(cmdArgs); err != nil {
			return fmt.Errorf("argument validation failed: %w", err)
		}

		cmd := exec.Command(cmdArgs[0], cmdArgs[1:]...) // #nosec G204 -- arguments validated by security.ValidateArguments
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("command failed: %v - %s", err, string(output))
		}
	}

	return nil
}

// installCrowdSecBouncer installs the firewall bouncer
func installCrowdSecBouncer() error {
	distro := detectDistribution()

	switch distro {
	case "debian", "ubuntu":
		cmd := exec.Command("sudo", "apt-get", "install", "-y", "crowdsec-firewall-bouncer-iptables")
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to install bouncer: %v - %s", err, string(output))
		}
	case "rhel", "centos", "rocky", "alma":
		cmd := exec.Command("sudo", "yum", "install", "-y", "crowdsec-firewall-bouncer-iptables")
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
	cmd := exec.Command("sudo", "sed", "-i", "s/^mode:.*/mode: ipset/", configPath)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to configure ipset mode: %v - %s", err, string(output))
	}

	// Verify the change
	cmd = exec.Command("sudo", "grep", "^mode:", configPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to verify ipset mode configuration: %v", err)
	}

	log.Printf("[DEBUG] Bouncer mode configuration: %s", strings.TrimSpace(string(output)))

	return nil
}

// detectDistribution detects the Linux distribution
func detectDistribution() string {
	// Check /etc/os-release
	cmd := exec.Command("bash", "-c", "source /etc/os-release && echo $ID")
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("[WARNING] Failed to detect distribution: %v", err)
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
	cmd := exec.Command("crowdsec", "-version")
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
	log.Printf("[INFO] CrowdSec: Checking for updates")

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
		cmd := exec.Command("apt-cache", "policy", "crowdsec")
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
		cmd := exec.Command("yum", "list", "updates", "crowdsec")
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

	log.Printf("[SUCCESS] CrowdSec version check completed (current=%s, available=%s, update_available=%v)",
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
	log.Printf("[INFO] CrowdSec: Starting update")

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
		cmd = exec.Command("sudo", "apt-get", "update")
		if err := cmd.Run(); err != nil {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("Failed to update package list: %v", err),
			}
		}

		cmd = exec.Command("sudo", "apt-get", "install", "--only-upgrade", "-y", "crowdsec", "crowdsec-firewall-bouncer-iptables")
		output, err := cmd.CombinedOutput()
		if err != nil {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("Failed to upgrade CrowdSec: %v - %s", err, string(output)),
			}
		}

	case "rhel":
		// Update CrowdSec on RedHat/CentOS
		cmd = exec.Command("sudo", "yum", "update", "-y", "crowdsec", "crowdsec-firewall-bouncer-iptables")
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
	cmd = exec.Command("sudo", "systemctl", "restart", "crowdsec")
	if err := cmd.Run(); err != nil {
		log.Printf("[WARN] Failed to restart CrowdSec service: %v", err)
	}

	// Get new version
	newVersion := getCrowdSecVersion()

	log.Printf("[SUCCESS] CrowdSec updated successfully (new version: %s)", newVersion)

	return &CommandResult{
		Success: true,
		Error:   "CrowdSec updated successfully",
		Result: map[string]interface{}{
			"new_version": newVersion,
		},
	}
}
