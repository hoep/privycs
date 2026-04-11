package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// ============================================================================
// WEBSOCKET AGENT COMMANDS - WIREGUARD INTERFACE MANAGEMENT
// ============================================================================

// getInterfaceNameFromArgs extracts interface name from command arguments.
// Accepts both "interface" (legacy/internal) and "interface_name" (unified VPN API).
func getInterfaceNameFromArgs(args map[string]interface{}) string {
	if name, ok := args["interface"].(string); ok && name != "" {
		return name
	}
	if name, ok := args["interface_name"].(string); ok && name != "" {
		return name
	}
	return ""
}

//
// This file implements WireGuard-specific interface management commands
// received from the gateway via WebSocket.
//
// Supported operations:
// - updateWireguardConfig: Update interface configuration and restart
// - addWireguardPeer: Add peer to running interface
// - removeWireguardPeer: Remove peer from interface
// - startWireguardInterface: Bring interface up
// - stopWireguardInterface: Bring interface down
// - restartWireguardInterface: Full interface restart
//
// Security:
// - All commands validated via security.ValidateCommand()
// - All arguments validated via security.ValidateArguments()
// - Interface names validated via security.ValidateInterface()
// - #nosec annotations document validation
//
// Core command routing is in websocket_agent_commands.go

// ============================================================================
// CONFIGURATION MANAGEMENT
// ============================================================================

// updateWireguardConfig updates WireGuard interface configuration
func (w *WebSocketAgent) updateWireguardConfig(args map[string]interface{}) *CommandResult {
	// Validate wg-quick command
	if err := security.ValidateCommand("wg-quick"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}

	interfaceName := getInterfaceNameFromArgs(args)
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

	// SAFETY: Backup existing config before overwriting.
	// If the new config is broken (missing peers, missing PrivateKey),
	// we can restore from backup.
	backupPath := configPath + ".pre-update"
	_ = execCommand("cp", "-f", configPath, backupPath).Run()

	// Stop interface if running - ensure full cleanup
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
	cmd := execCommand("wg-quick", downArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
	_ = cmd.Run()                               // Ignore errors if interface not running

	// Additional cleanup: remove interface link if still exists
	// This handles cases where wg-quick down didn't fully clean up
	// #nosec G204 -- interface name validated by security.ValidateInterface
	cleanupCmd := execCommand("ip", "link", "delete", interfaceName)
	_ = cleanupCmd.Run() // Ignore errors - interface might not exist

	// Write new config via sudo tee (agent runs as privycs, config owned by root)
	// Using execCommand() which auto-prepends sudo
	writeCmd := execCommand("tee", configPath)
	writeCmd.Stdin = strings.NewReader(configContent)
	writeCmd.Stdout = nil // suppress tee stdout echo
	if output, err := writeCmd.CombinedOutput(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to write config: %v (%s)", err, string(output)),
		}
	}
	// Set permissions to 0600 (root-only read/write, required by wg-quick)
	_ = execCommand("chmod", "600", configPath).Run()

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
	cmd = execCommand("wg-quick", upArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
	output, err := cmd.CombinedOutput()
	if err != nil {
		// ROLLBACK: Restore backup config and try to bring interface back up
		logger.Error("Failed to start interface %s with new config: %v - %s", interfaceName, err, string(output))
		logger.Info("Attempting rollback to pre-update config for %s", interfaceName)
		_ = execCommand("cp", "-f", backupPath, configPath).Run()
		rollbackCmd := execCommand("wg-quick", "up", interfaceName)
		if rollbackOut, rollbackErr := rollbackCmd.CombinedOutput(); rollbackErr != nil {
			logger.Error("Rollback also failed for %s: %v - %s", interfaceName, rollbackErr, string(rollbackOut))
		} else {
			logger.Info("Rollback successful — %s restored to previous config", interfaceName)
		}
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to start interface with new config (rolled back): %v - %s", err, string(output)),
		}
	}

	// Cleanup backup on success
	_ = execCommand("rm", "-f", backupPath).Run()

	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("WireGuard interface %s updated and restarted", interfaceName),
	}
}

// ============================================================================
// PEER MANAGEMENT
// ============================================================================

// addWireguardPeer adds a peer to existing WireGuard interface
func (w *WebSocketAgent) addWireguardPeer(args map[string]interface{}) *CommandResult {
	// Validate wg command
	if err := security.ValidateCommand("wg"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}

	interfaceName := getInterfaceNameFromArgs(args)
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
	if err := security.ValidateCommand("sudo"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("sudo validation failed: %v", err),
		}
	}
	if err := security.ValidateCommand("wg"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("wg validation failed: %v", err),
		}
	}

	// Prepend "wg" to args for sudo execution
	fullArgs := append([]string{"wg"}, cmdArgs...)
	if err := security.ValidateArguments(fullArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}

	cmd := execCommand(fullArgs[0], fullArgs[1:]...) // #nosec G204 -- arguments validated by security.ValidateArguments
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
	interfaceName := getInterfaceNameFromArgs(args)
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

	// STEP 1: Remove peer from config file
	configPath := getWireGuardConfigPath(interfaceName)
	originalContent, err := readConfigFile(configPath)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to read config: %v", err),
		}
	}

	// Remove peer section from config
	newContent, found := removePeerFromConfig(originalContent, publicKey)
	if !found {
		logger.Warning("Peer %s not found in config file %s", publicKey[:12], configPath)
	}
	if err := writeConfigFile(configPath, newContent); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to write config: %v", err),
		}
	}

	// STEP 2: Remove peer from running interface (hot reload)
	if err := security.ValidateCommand("wg"); err != nil {
		rollbackConfig(configPath, originalContent)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}
	cmdArgs := []string{"set", interfaceName, "peer", publicKey, "remove"}
	if err := security.ValidateArguments(cmdArgs); err != nil {
		rollbackConfig(configPath, originalContent)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}

	// Build sudo command: sudo wg set interface peer publicKey remove
	sudoArgs := append([]string{"wg"}, cmdArgs...)
	cmd := execCommand(sudoArgs[0], sudoArgs[1:]...) // #nosec G204 -- arguments validated by security.ValidateArguments
	output, err := cmd.CombinedOutput()
	if err != nil {
		outputStr := string(output)
		// Check if interface simply doesn't exist (not running) - this is OK, config was already updated
		if strings.Contains(outputStr, "No such device") || strings.Contains(outputStr, "does not exist") {
			logger.Info("Interface %s is not running (No such device) - peer %s removed from config file only", interfaceName, publicKey[:12])
			// Don't rollback - the config file was successfully updated
			return &CommandResult{
				Success: true,
				Result:  fmt.Sprintf("Peer %s removed from config file (interface %s not running)", publicKey[:12]+"...", interfaceName),
			}
		}
		// Other errors - rollback and return failure
		logger.Error("Failed to remove peer %s from running interface %s: %v - Output: %s", publicKey[:12], interfaceName, err, outputStr)
		rollbackConfig(configPath, originalContent)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to remove peer from running interface: %v - %s", err, outputStr),
		}
	}

	logger.Info("Successfully removed peer %s from interface %s (config + running)", publicKey[:12], interfaceName)

	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("Peer %s removed from interface %s (config + running)", publicKey[:12]+"...", interfaceName),
	}
}

// ============================================================================
// INTERFACE LIFECYCLE MANAGEMENT
// ============================================================================

// restartWireguardInterface restarts a WireGuard interface
func (w *WebSocketAgent) restartWireguardInterface(args map[string]interface{}) *CommandResult {
	interfaceName := getInterfaceNameFromArgs(args)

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
	cmd := execCommand("wg-quick", downArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
	_ = cmd.Run()                               // Ignore error - interface might already be down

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
	cmd = execCommand("wg-quick", upArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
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
	interfaceName := getInterfaceNameFromArgs(args)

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
	cmd := execCommand("wg-quick", upArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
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
	interfaceName := getInterfaceNameFromArgs(args)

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
	cmd := execCommand("wg-quick", downArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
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

// deleteWireguardInterface stops and removes a WireGuard interface including its config file
func (w *WebSocketAgent) deleteWireguardInterface(args map[string]interface{}) *CommandResult {
	interfaceName := getInterfaceNameFromArgs(args)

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

	// First try to stop the interface (ignore errors if already stopped)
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
	cmd := execCommand("wg-quick", downArgs...) // #nosec G204 -- arguments validated
	_ = cmd.Run()                               // Ignore error - interface might already be down

	// Remove config file
	configPath := fmt.Sprintf("/etc/wireguard/%s.conf", interfaceName)
	if err := os.Remove(configPath); err != nil && !os.IsNotExist(err) {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to remove config file: %v", err),
		}
	}

	// Also disable systemd service if it exists
	disableCmd := execCommand("systemctl", "disable", fmt.Sprintf("wg-quick@%s", interfaceName)) // #nosec G204
	_ = disableCmd.Run()                                                                         // Ignore error if service doesn't exist

	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("WireGuard interface %s deleted (stopped and config removed)", interfaceName),
	}
}
