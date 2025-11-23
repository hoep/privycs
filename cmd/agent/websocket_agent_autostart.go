package main

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// INTERFACE AUTOSTART COMMANDS
// ============================================================================
//
// This file implements commands for enabling/disabling interface autostart
// on system boot. For regular interfaces, it uses systemd (wg-quick@interface).
// For overlay providers, it manages namespace autostart state.

// setInterfaceAutostartCommand enables or disables systemd autostart for a regular interface
func (w *WebSocketAgent) setInterfaceAutostartCommand(args map[string]interface{}) *CommandResult {
	interfaceName, ok := args["interface_name"].(string)
	if !ok || interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name is required",
		}
	}

	autostart, ok := args["autostart"].(bool)
	if !ok {
		return &CommandResult{
			Success: false,
			Error:   "autostart (boolean) is required",
		}
	}

	logger.Info("Setting autostart=%v for interface %s", autostart, interfaceName)

	var cmd *exec.Cmd
	var action string

	if autostart {
		// Enable systemd service
		action = "enable"
		cmd = exec.Command("sudo", "systemctl", "enable", fmt.Sprintf("wg-quick@%s", interfaceName))
	} else {
		// Disable systemd service
		action = "disable"
		cmd = exec.Command("sudo", "systemctl", "disable", fmt.Sprintf("wg-quick@%s", interfaceName))
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Error("Failed to %s wg-quick@%s: %v, output: %s", action, interfaceName, err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to %s autostart: %s", action, string(output)),
		}
	}

	// Verify the service state
	checkCmd := exec.Command("systemctl", "is-enabled", fmt.Sprintf("wg-quick@%s", interfaceName))
	checkOutput, _ := checkCmd.CombinedOutput()
	isEnabled := strings.TrimSpace(string(checkOutput)) == "enabled"

	logger.Info("Successfully %sd autostart for interface %s (verified: is_enabled=%v)", action, interfaceName, isEnabled)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name":  interfaceName,
			"autostart":       autostart,
			"systemd_enabled": isEnabled,
			"action":          action,
		},
	}
}

// setOverlayAutostartCommand enables or disables autostart for all namespace peers of an overlay interface
func (w *WebSocketAgent) setOverlayAutostartCommand(args map[string]interface{}) *CommandResult {
	interfaceIDFloat, ok := args["interface_id"].(float64)
	if !ok {
		return &CommandResult{
			Success: false,
			Error:   "interface_id is required",
		}
	}
	interfaceID := int(interfaceIDFloat)

	autostart, ok := args["autostart"].(bool)
	if !ok {
		return &CommandResult{
			Success: false,
			Error:   "autostart (boolean) is required",
		}
	}

	logger.Info("Setting overlay autostart=%v for interface_id=%d", autostart, interfaceID)

	// Update local overlay state
	if w.overlayState == nil {
		return &CommandResult{
			Success: false,
			Error:   "Overlay state not initialized",
		}
	}

	// Get all namespaces for this interface and update their autostart flag
	updatedCount := 0
	for _, entry := range w.overlayState.GetAllNamespaces() {
		if entry.InterfaceID == interfaceID {
			entry.Autostart = autostart
			updatedCount++
			logger.Info("Updated autostart=%v for namespace %s", autostart, entry.PeerName)
		}
	}

	// Save state to disk
	if err := w.overlayState.Save(); err != nil {
		logger.Error("Failed to save overlay state: %v", err)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to save state: %v", err),
		}
	}

	logger.Info("Successfully set overlay autostart=%v for %d namespaces", autostart, updatedCount)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_id":    interfaceID,
			"autostart":       autostart,
			"namespaces_updated": updatedCount,
		},
	}
}

// GetAutostartInterfaces returns all interfaces that should autostart on boot
// This is called during agent startup to restore interface state
func (w *WebSocketAgent) GetAutostartInterfaces() ([]string, error) {
	// List all wg-quick services
	cmd := exec.Command("systemctl", "list-unit-files", "wg-quick@*.service", "--state=enabled", "--no-legend")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to list enabled services: %w", err)
	}

	var interfaces []string
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, line := range lines {
		// Format: wg-quick@wg0.service enabled ...
		if strings.HasPrefix(line, "wg-quick@") {
			parts := strings.Fields(line)
			if len(parts) >= 1 {
				// Extract interface name from wg-quick@interface.service
				serviceName := parts[0]
				serviceName = strings.TrimPrefix(serviceName, "wg-quick@")
				serviceName = strings.TrimSuffix(serviceName, ".service")
				interfaces = append(interfaces, serviceName)
			}
		}
	}

	return interfaces, nil
}

// StartAutostartInterfaces starts all interfaces that have autostart enabled
// This is called during agent startup
func (w *WebSocketAgent) StartAutostartInterfaces() error {
	// Start regular interfaces with systemd autostart
	interfaces, err := w.GetAutostartInterfaces()
	if err != nil {
		logger.Warning("Failed to get autostart interfaces: %v", err)
	} else {
		for _, iface := range interfaces {
			// Check if already running
			checkCmd := exec.Command("ip", "link", "show", iface)
			if checkCmd.Run() == nil {
				logger.Info("Interface %s is already running", iface)
				continue
			}

			// Start the interface
			logger.Info("Starting autostart interface: %s", iface)
			startCmd := exec.Command("sudo", "systemctl", "start", fmt.Sprintf("wg-quick@%s", iface))
			if output, err := startCmd.CombinedOutput(); err != nil {
				logger.Error("Failed to start %s: %v, output: %s", iface, err, string(output))
			} else {
				logger.Info("Successfully started interface %s", iface)
			}
		}
	}

	// Start overlay namespaces with autostart
	if w.overlayStartup != nil {
		if err := w.overlayStartup.RunStartupSequence(w.ctx); err != nil {
			logger.Error("Failed to run overlay startup sequence: %v", err)
		}
	}

	return nil
}

// IsSystemdEnabled checks if a wg-quick service is enabled in systemd
func IsSystemdEnabled(interfaceName string) bool {
	cmd := exec.Command("systemctl", "is-enabled", fmt.Sprintf("wg-quick@%s", interfaceName))
	output, err := cmd.CombinedOutput()
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(output)) == "enabled"
}
