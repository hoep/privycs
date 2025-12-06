package main

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// OPENVPN COMMAND HANDLERS - PHASE 4.1
// ============================================================================
//
// This file implements OpenVPN interface management commands for the Agent.
// These commands are received via WebSocket from the Gateway and execute
// system-level OpenVPN operations.
//
// Architecture Compliance:
// - ALL database operations happen in Gateway ONLY
// - ALL system commands happen in Agent ONLY
// - Communication via WebSocket commands and responses
//
// Supported Commands:
// - openvpn_create_interface: Create new OpenVPN server interface
// - openvpn_update_interface: Update existing interface configuration
// - openvpn_delete_interface: Remove interface and cleanup
// - openvpn_start: Start OpenVPN service instance
// - openvpn_stop: Stop OpenVPN service instance
// - openvpn_restart: Restart OpenVPN service instance
// - openvpn_reload: Reload configuration (SIGHUP)
// - openvpn_status: Get interface status via management interface

const (
	openVPNServerConfigDir = "/etc/openvpn/server"
	openVPNLogDir          = "/var/log/openvpn"
	openVPNRunDir          = "/run/openvpn"
)

// ============================================================================
// TODO-4.1.1: Create OpenVPN Interface
// ============================================================================

// createOpenVPNInterfaceCommand creates a new OpenVPN server interface
func (w *WebSocketAgent) createOpenVPNInterfaceCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name is required",
		}
	}

	logger.Info("Creating OpenVPN interface: %s", interfaceName)

	// Validate interface name (alphanumeric + underscore/hyphen only)
	if !isValidInterfaceName(interfaceName) {
		return &CommandResult{
			Success: false,
			Error:   "invalid interface name - use alphanumeric characters, underscore, or hyphen only",
		}
	}

	// Validate interface_role and interface_mode
	interfaceRole, _ := args["interface_role"].(string)
	interfaceMode, _ := args["interface_mode"].(string)

	if interfaceRole == "" {
		interfaceRole = "server" // default to server role for backward compatibility
		args["interface_role"] = interfaceRole
	}
	if interfaceMode == "" {
		interfaceMode = "server" // default to server mode for backward compatibility
		args["interface_mode"] = interfaceMode
	}

	// Validate role+mode combination
	if err := validateOpenVPNRoleMode(interfaceRole, interfaceMode, args); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("invalid role/mode combination: %v", err),
		}
	}

	logger.Info("Creating OpenVPN interface with role=%s mode=%s", interfaceRole, interfaceMode)

	// Create server config directory if needed (with sudo)
	cmd := exec.Command("sudo", "mkdir", "-p", openVPNServerConfigDir)
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to create config directory: %v", err),
		}
	}

	// Create CCD directory for client-specific configs (with sudo)
	ccdDir := filepath.Join(openVPNServerConfigDir, interfaceName, "ccd")
	cmd = exec.Command("sudo", "mkdir", "-p", ccdDir)
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to create ccd directory: %v", err),
		}
	}

	// Generate PKI (CA, server cert, DH params, TLS-Auth key)
	logger.Info("Generating PKI for interface: %s", interfaceName)
	pkiPaths, err := GeneratePKI(interfaceName)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to generate PKI: %v", err),
		}
	}

	// Add PKI paths to args for config generation
	args["ca_path"] = pkiPaths.CACertPath
	args["server_cert_path"] = pkiPaths.ServerCertPath
	args["server_key_path"] = pkiPaths.ServerKeyPath
	args["dh_params_path"] = pkiPaths.DHParamsPath
	args["tls_auth_key_path"] = pkiPaths.TLSAuthKeyPath
	args["crl_path"] = pkiPaths.CRLPath

	// Generate server configuration file
	configPath := filepath.Join(openVPNServerConfigDir, fmt.Sprintf("%s.conf", interfaceName))
	if err := generateOpenVPNServerConfig(configPath, args); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to generate config: %v", err),
		}
	}

	// Set secure permissions (root only) with sudo
	cmd = exec.Command("sudo", "chmod", "0600", configPath)
	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to set config permissions: %v", err)
	}

	// Generate NAT scripts if role is 'server'
	if interfaceRole == "server" {
		if err := generateNATScripts(interfaceName); err != nil {
			logger.Warning("Failed to generate NAT scripts: %v", err)
		}
	}

	logger.Info("OpenVPN interface created: %s", interfaceName)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": interfaceName,
			"config_path":    configPath,
			"ccd_dir":        ccdDir,
		},
	}
}

// ============================================================================
// TODO-4.1.2: Update OpenVPN Interface
// ============================================================================

// updateOpenVPNInterfaceCommand updates an existing OpenVPN interface
func (w *WebSocketAgent) updateOpenVPNInterfaceCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name is required",
		}
	}

	logger.Info("Updating OpenVPN interface: %s", interfaceName)

	// Check if interface is running
	wasRunning := isOpenVPNServiceRunning(interfaceName)

	// Stop interface if running
	if wasRunning {
		if err := stopOpenVPNService(interfaceName); err != nil {
			logger.Warning("Failed to stop interface before update: %v", err)
		}
	}

	// Update configuration file
	configPath := filepath.Join(openVPNServerConfigDir, fmt.Sprintf("%s.conf", interfaceName))
	if err := generateOpenVPNServerConfig(configPath, args); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to update config: %v", err),
		}
	}

	// Restart if was running
	if wasRunning {
		if err := startOpenVPNService(interfaceName); err != nil {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("config updated but failed to restart: %v", err),
			}
		}
	}

	logger.Info("OpenVPN interface updated: %s", interfaceName)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": interfaceName,
			"config_path":    configPath,
			"restarted":      wasRunning,
		},
	}
}

// ============================================================================
// TODO-4.1.3: Delete OpenVPN Interface
// ============================================================================

// deleteOpenVPNInterfaceCommand deletes an OpenVPN interface
func (w *WebSocketAgent) deleteOpenVPNInterfaceCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name is required",
		}
	}

	logger.Info("Deleting OpenVPN interface: %s", interfaceName)

	// Stop service if running
	if isOpenVPNServiceRunning(interfaceName) {
		if err := stopOpenVPNService(interfaceName); err != nil {
			logger.Warning("Failed to stop service: %v", err)
		}
	}

	// Disable systemd service
	serviceName := fmt.Sprintf("openvpn-server@%s", interfaceName)
	cmd := exec.Command("sudo", "systemctl", "disable", serviceName)
	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to disable service: %v", err)
	}

	// Remove config file (with sudo)
	configPath := filepath.Join(openVPNServerConfigDir, fmt.Sprintf("%s.conf", interfaceName))
	cmd = exec.Command("sudo", "rm", "-f", configPath)
	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to remove config: %v", err)
	}

	// Remove CCD directory (with sudo)
	ccdDir := filepath.Join(openVPNServerConfigDir, interfaceName)
	cmd = exec.Command("sudo", "rm", "-rf", ccdDir)
	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to remove ccd directory: %v", err)
	}

	logger.Info("OpenVPN interface deleted: %s", interfaceName)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": interfaceName,
		},
	}
}

// ============================================================================
// TODO-4.1.4: Start OpenVPN Interface
// ============================================================================

// startOpenVPNInterfaceCommand starts an OpenVPN interface
func (w *WebSocketAgent) startOpenVPNInterfaceCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name is required",
		}
	}

	logger.Info("Starting OpenVPN interface: %s", interfaceName)

	if err := startOpenVPNService(interfaceName); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to start: %v", err),
		}
	}

	// Get PID
	pid := getOpenVPNServicePID(interfaceName)

	logger.Info("OpenVPN interface started: %s (PID: %d)", interfaceName, pid)

	// Send activity event
	w.sendOpenVPNActivityEvent("openvpn_started", interfaceName, map[string]interface{}{
		"pid":            pid,
		"protocol":       "openvpn",
		"interface_type": "openvpn",
	})

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": interfaceName,
			"status":         "active",
			"pid":            pid,
		},
	}
}

// ============================================================================
// TODO-4.1.5: Stop OpenVPN Interface
// ============================================================================

// stopOpenVPNInterfaceCommand stops an OpenVPN interface
func (w *WebSocketAgent) stopOpenVPNInterfaceCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name is required",
		}
	}

	logger.Info("Stopping OpenVPN interface: %s", interfaceName)

	if err := stopOpenVPNService(interfaceName); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to stop: %v", err),
		}
	}

	logger.Info("OpenVPN interface stopped: %s", interfaceName)

	// Send activity event
	w.sendOpenVPNActivityEvent("openvpn_stopped", interfaceName, map[string]interface{}{
		"protocol":       "openvpn",
		"interface_type": "openvpn",
	})

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": interfaceName,
			"status":         "inactive",
		},
	}
}

// ============================================================================
// TODO-4.1.6: Restart OpenVPN Interface
// ============================================================================

// restartOpenVPNInterfaceCommand restarts an OpenVPN interface
func (w *WebSocketAgent) restartOpenVPNInterfaceCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name is required",
		}
	}

	logger.Info("Restarting OpenVPN interface: %s", interfaceName)

	serviceName := fmt.Sprintf("openvpn-server@%s", interfaceName)
	cmd := exec.Command("sudo", "systemctl", "restart", serviceName)
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to restart: %v", err),
		}
	}

	// Wait for service to start
	time.Sleep(2 * time.Second)

	// Get new PID
	pid := getOpenVPNServicePID(interfaceName)

	logger.Info("OpenVPN interface restarted: %s (PID: %d)", interfaceName, pid)

	// Send activity event
	w.sendOpenVPNActivityEvent("openvpn_restarted", interfaceName, map[string]interface{}{
		"pid":            pid,
		"protocol":       "openvpn",
		"interface_type": "openvpn",
	})

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": interfaceName,
			"status":         "active",
			"pid":            pid,
		},
	}
}

// ============================================================================
// TODO-4.1.7: Reload OpenVPN Interface
// ============================================================================

// reloadOpenVPNInterfaceCommand reloads OpenVPN configuration (SIGHUP)
func (w *WebSocketAgent) reloadOpenVPNInterfaceCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name is required",
		}
	}

	logger.Info("Reloading OpenVPN interface: %s", interfaceName)

	serviceName := fmt.Sprintf("openvpn-server@%s", interfaceName)
	cmd := exec.Command("sudo", "systemctl", "reload", serviceName)
	if err := cmd.Run(); err != nil {
		// If reload not supported, try kill -SIGHUP
		pid := getOpenVPNServicePID(interfaceName)
		if pid > 0 {
			killCmd := exec.Command("sudo", "kill", "-SIGHUP", strconv.Itoa(pid))
			if err := killCmd.Run(); err != nil {
				return &CommandResult{
					Success: false,
					Error:   fmt.Sprintf("failed to reload: %v", err),
				}
			}
		} else {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("failed to reload: %v", err),
			}
		}
	}

	logger.Info("OpenVPN interface reloaded: %s", interfaceName)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": interfaceName,
		},
	}
}

// ============================================================================
// TODO-4.1.8: Get OpenVPN Status
// ============================================================================

// getOpenVPNStatusCommand gets OpenVPN interface status
func (w *WebSocketAgent) getOpenVPNStatusCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name is required",
		}
	}

	logger.Debug("Getting OpenVPN status: %s", interfaceName)

	isRunning := isOpenVPNServiceRunning(interfaceName)
	isEnabled := isOpenVPNServiceEnabled(interfaceName)
	pid := getOpenVPNServicePID(interfaceName)

	status := "inactive"
	if isRunning {
		status = "active"
	}

	// TODO Phase 4.5: Connect to management interface and get detailed status
	// For now, return basic systemd status

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name":  interfaceName,
			"status":          status,
			"pid":             pid,
			"running":         isRunning,
			"autostart":       isEnabled,
			"systemd_enabled": isEnabled,
		},
	}
}

// ============================================================================
// TODO-4.1.9: Set OpenVPN Autostart
// ============================================================================

// setOpenVPNAutostartCommand enables or disables autostart for OpenVPN interface
func (w *WebSocketAgent) setOpenVPNAutostartCommand(args map[string]interface{}) *CommandResult {
	logger.Info("[AUTOSTART] Command received with args: %+v", args)

	interfaceName, _ := args["interface_name"].(string)
	if interfaceName == "" {
		logger.Error("[AUTOSTART] Missing interface_name in args")
		return &CommandResult{
			Success: false,
			Error:   "interface_name is required",
		}
	}

	autostart, ok := args["autostart"].(bool)
	if !ok {
		logger.Error("[AUTOSTART] Invalid or missing autostart boolean in args")
		return &CommandResult{
			Success: false,
			Error:   "autostart (boolean) is required",
		}
	}

	logger.Info("[AUTOSTART] Setting OpenVPN autostart for %s: %v", interfaceName, autostart)

	serviceName := fmt.Sprintf("openvpn-server@%s", interfaceName)
	logger.Info("[AUTOSTART] Service name: %s", serviceName)

	var cmd *exec.Cmd
	if autostart {
		// Enable autostart
		cmd = exec.Command("sudo", "systemctl", "enable", serviceName)
		logger.Info("[AUTOSTART] Executing: sudo systemctl enable %s", serviceName)
	} else {
		// Disable autostart
		cmd = exec.Command("sudo", "systemctl", "disable", serviceName)
		logger.Info("[AUTOSTART] Executing: sudo systemctl disable %s", serviceName)
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Error("[AUTOSTART] systemctl command failed: %v, output: %s", err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to set autostart: %v (output: %s)", err, string(output)),
		}
	}
	logger.Info("[AUTOSTART] systemctl command succeeded, output: %s", string(output))

	// Verify the change
	isEnabled := isOpenVPNServiceEnabled(interfaceName)
	logger.Info("[AUTOSTART] Verification: isEnabled=%v, expected=%v", isEnabled, autostart)

	if isEnabled != autostart {
		logger.Error("[AUTOSTART] Verification failed! isEnabled=%v but expected=%v", isEnabled, autostart)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("autostart setting verification failed: isEnabled=%v but expected=%v", isEnabled, autostart),
		}
	}

	logger.Info("[AUTOSTART] Successfully updated autostart for %s to %v", interfaceName, autostart)

	// Send activity event
	w.sendOpenVPNActivityEvent("openvpn_autostart_changed", interfaceName, map[string]interface{}{
		"autostart":       autostart,
		"systemd_enabled": isEnabled,
		"protocol":        "openvpn",
		"interface_type":  "openvpn",
	})

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name":  interfaceName,
			"autostart":       autostart,
			"systemd_enabled": isEnabled,
		},
	}
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

// isValidInterfaceName validates interface name format
func isValidInterfaceName(name string) bool {
	if len(name) == 0 || len(name) > 64 {
		return false
	}
	for _, c := range name {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-') {
			return false
		}
	}
	return true
}

// isOpenVPNServiceRunning checks if OpenVPN service is active
func isOpenVPNServiceRunning(interfaceName string) bool {
	serviceName := fmt.Sprintf("openvpn-server@%s", interfaceName)
	cmd := exec.Command("sudo", "systemctl", "is-active", serviceName)
	output, _ := cmd.Output()
	return strings.TrimSpace(string(output)) == "active"
}

// isOpenVPNServiceEnabled checks if OpenVPN service is enabled (autostart)
func isOpenVPNServiceEnabled(interfaceName string) bool {
	serviceName := fmt.Sprintf("openvpn-server@%s", interfaceName)
	cmd := exec.Command("sudo", "systemctl", "is-enabled", serviceName)
	output, _ := cmd.Output()
	return strings.TrimSpace(string(output)) == "enabled"
}

// startOpenVPNService starts OpenVPN service
func startOpenVPNService(interfaceName string) error {
	serviceName := fmt.Sprintf("openvpn-server@%s", interfaceName)
	cmd := exec.Command("sudo", "systemctl", "start", serviceName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("systemctl start failed: %v", err)
	}

	// Wait for service to initialize
	time.Sleep(1 * time.Second)

	// Verify it started
	if !isOpenVPNServiceRunning(interfaceName) {
		return fmt.Errorf("service failed to start")
	}

	return nil
}

// stopOpenVPNService stops OpenVPN service
func stopOpenVPNService(interfaceName string) error {
	serviceName := fmt.Sprintf("openvpn-server@%s", interfaceName)
	cmd := exec.Command("sudo", "systemctl", "stop", serviceName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("systemctl stop failed: %v", err)
	}

	// Wait for clean shutdown
	time.Sleep(1 * time.Second)

	return nil
}

// getOpenVPNServicePID gets the PID of OpenVPN service
func getOpenVPNServicePID(interfaceName string) int {
	serviceName := fmt.Sprintf("openvpn-server@%s", interfaceName)
	cmd := exec.Command("sudo", "systemctl", "show", "--property=MainPID", serviceName)
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	// Parse "MainPID=12345"
	parts := strings.Split(strings.TrimSpace(string(output)), "=")
	if len(parts) != 2 {
		return 0
	}

	pid, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0
	}

	return pid
}

// generateOpenVPNServerConfig generates OpenVPN server configuration file
func generateOpenVPNServerConfig(configPath string, args map[string]interface{}) error {
	// Parse args into ServerConfigData struct
	configData := ParseServerConfigFromArgs(args)

	// Set default paths if not provided
	if configData.LogFile == "" {
		configData.LogFile = "/var/log/openvpn/openvpn.log"
	}
	if configData.StatusFile == "" {
		configData.StatusFile = "/var/log/openvpn/status.log"
	}
	if configData.CCDDir == "" {
		configData.CCDDir = filepath.Join(openVPNServerConfigDir, configData.InterfaceName, "ccd")
	}

	// Generate config from template
	config, err := GenerateServerConfig(configData)
	if err != nil {
		return fmt.Errorf("failed to generate config: %v", err)
	}

	// Write config file with sudo using tee (redirect output to /dev/null)
	cmd := exec.Command("bash", "-c", fmt.Sprintf("sudo tee %s > /dev/null", configPath))
	cmd.Stdin = strings.NewReader(config)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to write config file: %v", err)
	}
	return nil
}

// ============================================================================
// ACTIVITY EVENT LOGGING
// ============================================================================

// sendOpenVPNActivityEvent sends an activity event to the gateway for logging
func (w *WebSocketAgent) sendOpenVPNActivityEvent(eventType, interfaceName string, metadata map[string]interface{}) {
	if w.conn == nil {
		logger.Warning("Cannot send activity event: no WebSocket connection")
		return
	}

	eventData := map[string]interface{}{
		"event_id":        uuid.New().String(),
		"event_type":      eventType,
		"event_category":  "vpn",
		"event_timestamp": time.Now().UTC().Format(time.RFC3339),
		"actor_type":      "agent",
		"actor_id":        w.config.AgentID,
		"target_type":     "interface",
		"target_id":       interfaceName,
		"target_name":     interfaceName,
		"severity":        "info",
		"success":         true,
	}

	// Add metadata if provided
	if metadata != nil {
		eventData["metadata"] = metadata
	}

	msg := GatewayMessage{
		Type:      "system_activity_event",
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data:      eventData,
	}

	if err := w.conn.WriteJSON(msg); err != nil {
		logger.Error("Failed to send OpenVPN activity event: %v", err)
	} else {
		logger.Debug("Sent OpenVPN activity event: %s for %s", eventType, interfaceName)
	}
}

// ============================================================================
// NAT SCRIPT GENERATION
// ============================================================================

// generateNATScripts creates NAT up/down scripts for server role
func generateNATScripts(interfaceName string) error {
	scriptsDir := "/etc/openvpn/scripts"

	// Create scripts directory with sudo
	cmd := exec.Command("sudo", "mkdir", "-p", scriptsDir)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to create scripts directory: %v", err)
	}

	// Detect default interface for NAT
	defaultIface := "eth0" // fallback
	cmd = exec.Command("bash", "-c", "ip route | grep default | awk '{print $5}' | head -n1")
	if output, err := cmd.Output(); err == nil {
		if iface := strings.TrimSpace(string(output)); iface != "" {
			defaultIface = iface
		}
	}

	// NAT UP script
	natUpScript := fmt.Sprintf(`#!/bin/bash
# OpenVPN NAT UP script for %s
# Generated by Privycs Agent

# Enable IP forwarding
echo 1 > /proc/sys/net/ipv4/ip_forward

# Add NAT rule for Internet access
iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o %s -j MASQUERADE

# Allow forwarding
iptables -A FORWARD -i tun0 -o %s -j ACCEPT
iptables -A FORWARD -i %s -o tun0 -m state --state RELATED,ESTABLISHED -j ACCEPT

exit 0
`, interfaceName, defaultIface, defaultIface, defaultIface)

	// NAT DOWN script
	natDownScript := fmt.Sprintf(`#!/bin/bash
# OpenVPN NAT DOWN script for %s
# Generated by Privycs Agent

# Remove NAT rule
iptables -t nat -D POSTROUTING -s 10.8.0.0/24 -o %s -j MASQUERADE 2>/dev/null || true

# Remove forwarding rules
iptables -D FORWARD -i tun0 -o %s -j ACCEPT 2>/dev/null || true
iptables -D FORWARD -i %s -o tun0 -m state --state RELATED,ESTABLISHED -j ACCEPT 2>/dev/null || true

exit 0
`, interfaceName, defaultIface, defaultIface, defaultIface)

	// Write NAT UP script
	natUpPath := filepath.Join(scriptsDir, "nat-up.sh")
	cmd = exec.Command("bash", "-c", fmt.Sprintf("sudo tee %s > /dev/null", natUpPath))
	cmd.Stdin = strings.NewReader(natUpScript)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to write nat-up script: %v", err)
	}

	// Write NAT DOWN script
	natDownPath := filepath.Join(scriptsDir, "nat-down.sh")
	cmd = exec.Command("bash", "-c", fmt.Sprintf("sudo tee %s > /dev/null", natDownPath))
	cmd.Stdin = strings.NewReader(natDownScript)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to write nat-down script: %v", err)
	}

	// Make scripts executable
	cmd = exec.Command("sudo", "chmod", "0755", natUpPath)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to set nat-up permissions: %v", err)
	}

	cmd = exec.Command("sudo", "chmod", "0755", natDownPath)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to set nat-down permissions: %v", err)
	}

	// Set ownership to root:root
	cmd = exec.Command("sudo", "chown", "root:root", natUpPath, natDownPath)
	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to set script ownership: %v", err)
	}

	logger.Info("NAT scripts generated for %s", interfaceName)
	return nil
}

// ============================================================================
// ROLE+MODE VALIDATION
// ============================================================================

// validateOpenVPNRoleMode validates interface_role and interface_mode combinations
func validateOpenVPNRoleMode(role, mode string, args map[string]interface{}) error {
	// Validate role
	validRoles := map[string]bool{
		"server":            true,
		"routing":           true,
		"overlay":           true,
		"overlay_providers": true,
		"overlay_clients":   true,
	}
	if !validRoles[role] {
		return fmt.Errorf("invalid interface_role '%s' - must be one of: server, routing, overlay, overlay_providers, overlay_clients", role)
	}

	// Validate mode
	validModes := map[string]bool{
		"server": true,
		"client": true,
		"hybrid": true,
	}
	if !validModes[mode] {
		return fmt.Errorf("invalid interface_mode '%s' - must be one of: server, client, hybrid", mode)
	}

	// Validate mode-specific requirements
	port, hasPort := args["port"].(float64)
	listenPort, hasListenPort := args["listen_port"].(float64)
	if hasListenPort {
		port = listenPort
		hasPort = true
	}

	// Mode validation
	if mode == "server" || mode == "hybrid" {
		if !hasPort || int(port) == 0 {
			return fmt.Errorf("interface_mode '%s' requires listen_port", mode)
		}
	}

	// Client mode should not have listen port
	if mode == "client" {
		if hasPort && int(port) > 0 {
			return fmt.Errorf("interface_mode 'client' should not have listen_port set")
		}
	}

	// Validate role+mode combinations
	// All 9 combinations are valid, but log warnings for unusual cases
	if role == "server" && mode == "client" {
		logger.Info("Creating server+client interface (cascaded VPN client)")
	} else if role == "routing" && mode == "client" {
		logger.Info("Creating routing+client interface (site spoke)")
	} else if role == "overlay" && mode == "server" {
		logger.Info("Creating overlay+server interface (chain entry)")
	} else if role == "overlay" && mode == "client" {
		logger.Info("Creating overlay+client interface (chain exit)")
	} else if mode == "hybrid" {
		logger.Info("Creating hybrid mode interface (accepts connections AND connects to endpoints)")
	}

	return nil
}
