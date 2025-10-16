package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"

	"github.com/hoep/privycs/pkg/security"
)

// executeCommand executes a command received from gateway
func (w *WebSocketAgent) executeCommand(command string, args map[string]interface{}) *CommandResult {
	// log.Printf("Executing command: %s with args: %v", command, args)

	switch command {
	case "restart_service":
		return w.restartService(args)
	case "get_status":
		return w.getStatus()
	case "update_config":
		return w.updateConfig(args)
	case "update_wireguard_config":
		return w.updateWireguardConfig(args)
	case "add_wireguard_peer":
		return w.addWireguardPeer(args)
	case "remove_wireguard_peer":
		return w.removeWireguardPeer(args)
	case "start_wireguard_interface":
		return w.startWireguardInterface(args)
	case "restart_wireguard_interface":
		return w.restartWireguardInterface(args)
	case "stop_wireguard_interface":
		return w.stopWireguardInterface(args)
	case "crowdsec_block_ip":
		return w.crowdsecBlockIP(args)
	case "crowdsec_unblock_ip":
		return w.crowdsecUnblockIP(args)
	case "crowdsec_deploy":
		return w.crowdsecDeploy(args)
	case "crowdsec_check_update":
		return w.crowdsecCheckUpdate(args)
	case "crowdsec_perform_update":
		return w.crowdsecPerformUpdate(args)
	case "crowdsec_whitelist_sync":
		// Handle whitelist sync - this is special case handled differently
		if err := w.handleWhitelistSync(args); err != nil {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("Whitelist sync failed: %v", err),
			}
		}
		return &CommandResult{
			Success: true,
			Result:  "Whitelist sync initiated",
		}
	case "detect_public_ip":
		return w.detectPublicIP(args)
	case "suricata_install":
		return w.suricataInstall(args)
	case "suricata_start":
		return w.suricataStart(args)
	case "suricata_stop":
		return w.suricataStop(args)
	case "suricata_restart":
		return w.suricataRestart(args)
	case "suricata_get_status":
		return w.suricataGetStatus(args)
	case "suricata_get_alerts":
		return w.suricataGetAlerts(args)
	case "suricata_reload_rules":
		return w.suricataReloadRules(args)
	case "suricata_check_update":
		return w.suricataCheckUpdate(args)
	case "suricata_update":
		return w.suricataUpdate(args)
	case "suricata_check_ruleset_update":
		return w.suricataCheckRulesetUpdate(args)
	case "suricata_update_rules":
		return w.suricataUpdateRules(args)
	default:
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Unknown command: %s", command),
		}
	}
}

// restartService restarts a service
func (w *WebSocketAgent) restartService(args map[string]interface{}) *CommandResult {
	serviceName, _ := args["service_name"].(string)
	// log.Printf("Restarting service: %s", serviceName)

	// TODO: Implement actual service restart
	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("Service %s restarted", serviceName),
	}
}

// getStatus returns agent status
func (w *WebSocketAgent) getStatus() *CommandResult {
	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"agent_id":      w.config.AgentID,
			"location":      w.config.Location,
			"authenticated": w.authenticated,
			"uptime":        time.Since(time.Now()).Seconds(),
		},
	}
}

// updateConfig updates agent configuration
func (w *WebSocketAgent) updateConfig(args map[string]interface{}) *CommandResult {
	// log.Printf("Updating configuration: %v", args)

	// TODO: Implement configuration update
	return &CommandResult{
		Success: true,
		Result:  "Configuration updated",
	}
}

// updateWireguardConfig updates WireGuard interface configuration
func (w *WebSocketAgent) updateWireguardConfig(args map[string]interface{}) *CommandResult {
	// Validate wg-quick command
	if err := security.ValidateCommand("wg-quick"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}

	interfaceName, _ := args["interface"].(string)
	configContent, _ := args["config"].(string)

	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface name required",
		}
	}

	if configContent == "" {
		return &CommandResult{
			Success: false,
			Error:   "config content required",
		}
	}

	// Write config to /etc/wireguard/
	configPath := fmt.Sprintf("/etc/wireguard/%s.conf", interfaceName)

	// Validate interface name
	if err := security.ValidateInterface(interfaceName); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("invalid interface name: %v", err),
		}
	}

	// Stop interface if running
	// Validate command and arguments
	if err := security.ValidateCommand("wg-quick"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}
	downArgs := []string{"down", interfaceName}
	if err := security.ValidateArguments(downArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}
	cmd := exec.Command("wg-quick", downArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
	cmd.Run()                                    // Ignore errors if interface not running

	// Write new config
	if err := os.WriteFile(configPath, []byte(configContent), 0600); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to write config: %v", err),
		}
	}

	// Start interface with new config
	// Validate command and arguments
	if err := security.ValidateCommand("wg-quick"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}
	upArgs := []string{"up", interfaceName}
	if err := security.ValidateArguments(upArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}
	cmd = exec.Command("wg-quick", upArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to start interface: %v", err),
		}
	}

	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("WireGuard interface %s updated and restarted", interfaceName),
	}
}

// addWireguardPeer adds a peer to existing WireGuard interface
func (w *WebSocketAgent) addWireguardPeer(args map[string]interface{}) *CommandResult {
	// Validate wg command
	if err := security.ValidateCommand("wg"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}

	interfaceName, _ := args["interface"].(string)
	publicKey, _ := args["public_key"].(string)
	allowedIPs, _ := args["allowed_ips"].(string)
	endpoint, _ := args["endpoint"].(string)

	if interfaceName == "" || publicKey == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface and public_key required",
		}
	}

	// Validate interface name
	if err := security.ValidateInterface(interfaceName); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("invalid interface name: %v", err),
		}
	}

	// Build wg command
	cmdArgs := []string{"set", interfaceName, "peer", publicKey}

	if allowedIPs != "" {
		cmdArgs = append(cmdArgs, "allowed-ips", allowedIPs)
	}

	if endpoint != "" {
		cmdArgs = append(cmdArgs, "endpoint", endpoint)
	}

	// Validate command and arguments
	if err := security.ValidateCommand("wg"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}
	if err := security.ValidateArguments(cmdArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}

	cmd := exec.Command("wg", cmdArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to add peer: %v", err),
		}
	}

	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("Peer %s added to interface %s", publicKey[:12]+"...", interfaceName),
	}
}

// removeWireguardPeer removes a peer from WireGuard interface
func (w *WebSocketAgent) removeWireguardPeer(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface"].(string)
	publicKey, _ := args["public_key"].(string)

	if interfaceName == "" || publicKey == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface and public_key required",
		}
	}

	// Validate interface name
	if err := security.ValidateInterface(interfaceName); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("invalid interface name: %v", err),
		}
	}

	// Validate command and arguments
	if err := security.ValidateCommand("wg"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}
	cmdArgs := []string{"set", interfaceName, "peer", publicKey, "remove"}
	if err := security.ValidateArguments(cmdArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}

	cmd := exec.Command("wg", cmdArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to remove peer: %v", err),
		}
	}

	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("Peer %s removed from interface %s", publicKey[:12]+"...", interfaceName),
	}
}

// restartWireguardInterface restarts a WireGuard interface
func (w *WebSocketAgent) restartWireguardInterface(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface"].(string)

	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface name required",
		}
	}

	// Validate interface name
	if err := security.ValidateInterface(interfaceName); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("invalid interface name: %v", err),
		}
	}

	// Stop interface (ignore errors if already stopped)
	// Validate command and arguments
	if err := security.ValidateCommand("wg-quick"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}
	downArgs := []string{"down", interfaceName}
	if err := security.ValidateArguments(downArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}
	cmd := exec.Command("wg-quick", downArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
	cmd.Run()                                    // Ignore error - interface might already be down

	// Wait a moment to ensure clean shutdown
	time.Sleep(500 * time.Millisecond)

	// Start interface - this is the critical operation
	// Validate command and arguments
	if err := security.ValidateCommand("wg-quick"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}
	upArgs := []string{"up", interfaceName}
	if err := security.ValidateArguments(upArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}
	cmd = exec.Command("wg-quick", upArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
	output, err := cmd.CombinedOutput()
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to start interface: %v - %s", err, string(output)),
		}
	}

	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("WireGuard interface %s restarted", interfaceName),
	}
}

// startWireguardInterface starts a WireGuard interface
func (w *WebSocketAgent) startWireguardInterface(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface"].(string)

	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface name required",
		}
	}

	// Validate interface name
	if err := security.ValidateInterface(interfaceName); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("invalid interface name: %v", err),
		}
	}

	// Start interface
	// Validate command and arguments
	if err := security.ValidateCommand("wg-quick"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}
	upArgs := []string{"up", interfaceName}
	if err := security.ValidateArguments(upArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}
	cmd := exec.Command("wg-quick", upArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to start interface: %v", err),
		}
	}

	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("WireGuard interface %s started", interfaceName),
	}
}

// stopWireguardInterface stops a WireGuard interface
func (w *WebSocketAgent) stopWireguardInterface(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface"].(string)

	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface name required",
		}
	}

	// Validate interface name
	if err := security.ValidateInterface(interfaceName); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("invalid interface name: %v", err),
		}
	}

	// Stop interface
	// Validate command and arguments
	if err := security.ValidateCommand("wg-quick"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}
	downArgs := []string{"down", interfaceName}
	if err := security.ValidateArguments(downArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}
	cmd := exec.Command("wg-quick", downArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to stop interface: %v", err),
		}
	}

	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("WireGuard interface %s stopped", interfaceName),
	}
}

// detectPublicIP triggers public IP detection and reports to gateway
func (w *WebSocketAgent) detectPublicIP(args map[string]interface{}) *CommandResult {
	log.Printf("[INFO] Received command to detect public IP")

	// Use existing PublicIPReporter
	reporter := NewPublicIPReporter(w.config.GatewayURL, w.config.AgentID)

	// Trigger detection and report
	if err := reporter.DetectAndReport(); err != nil {
		log.Printf("[ERROR] Failed to detect and report public IP: %v", err)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to detect public IP: %v", err),
		}
	}

	log.Printf("[SUCCESS] Public IP detected and reported to gateway")
	return &CommandResult{
		Success: true,
		Result:  "Public IP detection completed successfully",
	}
}
