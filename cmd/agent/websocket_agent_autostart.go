package main

import (
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"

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

	// Variant-aware unit name. Older gateway callers that pre-date AWG
	// support omit obfuscation_enabled; defaulting to false maps to
	// wg-quick@ which is the only correct option for the legacy path.
	obfuscationEnabled, _ := args["obfuscation_enabled"].(bool)
	variant := VariantFromObfuscationEnabled(obfuscationEnabled)
	unitName := variant.SystemdUnitName(interfaceName)

	logger.Info("Setting autostart=%v for interface %s (variant=%s, unit=%s)", autostart, interfaceName, variant, unitName)

	var cmd *exec.Cmd
	var action string

	// Defensive: when toggling on, also disable the OTHER variant's
	// unit if it happens to be enabled (e.g. operator just switched
	// obfuscation on). systemd has no problem disabling a non-enabled
	// unit, so this is a cheap idempotency guarantee.
	if autostart {
		for _, v := range AllVariants() {
			if v == variant {
				continue
			}
			otherUnit := v.SystemdUnitName(interfaceName)
			// #nosec G204 -- unit name composed from validated interfaceName + constant template
			_ = execCommand("systemctl", "disable", otherUnit).Run()
		}
		action = "enable"
		// #nosec G204 -- interface name validated from database and sanitized
		cmd = execCommand("systemctl", "enable", unitName)
	} else {
		action = "disable"
		// #nosec G204 -- interface name validated from database and sanitized
		cmd = execCommand("systemctl", "disable", unitName)
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Error("Failed to %s %s: %v, output: %s", action, unitName, err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to %s autostart: %s", action, string(output)),
		}
	}

	// Verify the service state
	// #nosec G204 -- interface name validated from database and sanitized
	checkCmd := execCommand("systemctl", "is-enabled", unitName)
	checkOutput, _ := checkCmd.CombinedOutput()
	isEnabled := strings.TrimSpace(string(checkOutput)) == "enabled"

	logger.Info("Successfully %sd autostart for interface %s (variant=%s, verified: is_enabled=%v)", action, interfaceName, variant, isEnabled)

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
			"interface_id":       interfaceID,
			"autostart":          autostart,
			"namespaces_updated": updatedCount,
		},
	}
}

// GetAutostartInterfaces returns all interfaces that should autostart on boot.
// This is called during agent startup to restore interface state. Walks
// both wg-quick@*.service AND awg-quick@*.service so AmneziaWG interfaces
// are returned alongside vanilla WireGuard ones — the agent does not care
// which variant a given interface uses, only its name.
func (w *WebSocketAgent) GetAutostartInterfaces() ([]string, error) {
	seen := make(map[string]struct{})
	var interfaces []string

	for _, v := range AllVariants() {
		// #nosec G204 -- glob composed from constant SystemdUnitGlob()
		cmd := execCommand("systemctl", "list-unit-files", v.SystemdUnitGlob(), "--state=enabled", "--no-legend")
		output, err := cmd.CombinedOutput()
		if err != nil {
			// Per-variant failure is non-fatal — the OTHER variant might
			// still be enumerable. Most common cause: awg-quick@ template
			// not installed on this host (no AWG package).
			logger.Debug("list-unit-files for %s: %v", v.SystemdUnitGlob(), err)
			continue
		}

		prefix := strings.TrimSuffix(v.SystemdUnitGlob(), "*.service") // "wg-quick@" or "awg-quick@"
		lines := strings.Split(strings.TrimSpace(string(output)), "\n")
		for _, line := range lines {
			if !strings.HasPrefix(line, prefix) {
				continue
			}
			parts := strings.Fields(line)
			if len(parts) < 1 {
				continue
			}
			name := strings.TrimPrefix(parts[0], prefix)
			name = strings.TrimSuffix(name, ".service")
			if _, dup := seen[name]; dup {
				// Same iface enabled under both variants — pathological
				// state, but tolerate by taking the first.
				continue
			}
			seen[name] = struct{}{}
			interfaces = append(interfaces, name)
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
			// #nosec G204 -- interface name extracted from systemd service list
			checkCmd := execCommand("ip", "link", "show", iface)
			if checkCmd.Run() == nil {
				logger.Info("Interface %s is already running", iface)
				continue
			}

			// Pick the right systemd unit by probing both variants — the unit
			// the operator actually enabled is the one we should start. If
			// neither is enabled (race between disable+enable), default to
			// wg-quick@ as before.
			unit := fmt.Sprintf("wg-quick@%s", iface)
			for _, v := range AllVariants() {
				probe := execCommand("systemctl", "is-enabled", v.SystemdUnitName(iface))
				if out, err := probe.CombinedOutput(); err == nil && strings.TrimSpace(string(out)) == "enabled" {
					unit = v.SystemdUnitName(iface)
					break
				}
			}

			// Start the interface
			logger.Info("Starting autostart interface: %s (unit=%s)", iface, unit)
			// #nosec G204 -- unit name composed from constant template + iface from systemd list
			startCmd := execCommand("systemctl", "start", unit)
			if output, err := startCmd.CombinedOutput(); err != nil {
				logger.Error("Failed to start %s: %v, output: %s", iface, err, string(output))
			} else {
				logger.Info("Successfully started interface %s via %s", iface, unit)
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

// IsSystemdEnabled returns true if either wg-quick@<iface> or
// awg-quick@<iface> is enabled in systemd. We probe both because the
// caller doesn't always know the variant — checking only wg-quick@ would
// report AmneziaWG interfaces as disabled even when their awg-quick@ unit
// is enabled.
func IsSystemdEnabled(interfaceName string) bool {
	for _, v := range AllVariants() {
		// #nosec G204 -- unit composed from constant template + validated iface
		cmd := execCommand("systemctl", "is-enabled", v.SystemdUnitName(interfaceName))
		if output, err := cmd.CombinedOutput(); err == nil &&
			strings.TrimSpace(string(output)) == "enabled" {
			return true
		}
	}
	return false
}

// requestAutostartOverlayPeers requests the list of autostart overlay peers from gateway
func (w *WebSocketAgent) requestAutostartOverlayPeers() {
	// Brief delay to ensure connection is stable
	time.Sleep(500 * time.Millisecond)

	logger.Info("Requesting autostart overlay peers from gateway...")

	msg := GatewayMessage{
		Type:      "get_autostart_overlay_peers",
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		RequestID: fmt.Sprintf("autostart-%d", time.Now().UnixNano()),
		Data:      map[string]interface{}{},
	}

	if err := w.sendMessage(msg); err != nil {
		logger.Error("Failed to request autostart overlay peers: %v", err)
	}
}

// handleAutostartOverlayPeersResponse handles the response with autostart peers
func (w *WebSocketAgent) handleAutostartOverlayPeersResponse(msg GatewayMessage) {
	success, _ := msg.Data["success"].(bool)
	if !success {
		errMsg, _ := msg.Data["error"].(string)
		logger.Error("Failed to get autostart overlay peers: %s", errMsg)
		return
	}

	peersRaw, ok := msg.Data["peers"].([]interface{})
	if !ok {
		logger.Warning("No peers in autostart response")
		return
	}

	count := len(peersRaw)
	if count == 0 {
		logger.Info("No autostart overlay peers to activate")
		return
	}

	logger.Info("Received %d autostart overlay peers, activating namespaces in parallel...", count)

	// Activate all peers in parallel using goroutines
	var wg sync.WaitGroup
	successCount := 0
	failCount := 0
	var countMu sync.Mutex

	for _, peerRaw := range peersRaw {
		peer, ok := peerRaw.(map[string]interface{})
		if !ok {
			continue
		}

		peerName, _ := peer["peer_name"].(string)
		peerIDFloat, _ := peer["peer_id"].(float64)
		interfaceIDFloat, _ := peer["interface_id"].(float64)
		peerID := int(peerIDFloat)
		interfaceID := int(interfaceIDFloat)

		if peerName == "" || peerID == 0 {
			continue
		}

		wg.Add(1)
		go func(peerName string, peerID, interfaceID int) {
			defer wg.Done()

			// Read config from /etc/wireguard/{peerName}.conf — overlay
			// namespace peers are vanilla-WG even when host parents run
			// AWG, but fall back to /etc/amnezia/amneziawg/ so AWG-only
			// edge cases don't silently skip autostart.
			configPath := fmt.Sprintf("/etc/wireguard/%s.conf", peerName)
			// #nosec G204 -- peer name validated from database and sanitized
			configBytes, err := execCommand("cat", configPath).Output()
			if err != nil {
				awgPath := fmt.Sprintf("/etc/amnezia/amneziawg/%s.conf", peerName)
				if awgBytes, awgErr := execCommand("cat", awgPath).Output(); awgErr == nil {
					configBytes = awgBytes
					configPath = awgPath
					err = nil
				}
			}
			if err != nil {
				logger.Error("Failed to read config for %s: %v", peerName, err)
				countMu.Lock()
				failCount++
				countMu.Unlock()
				return
			}

			args := map[string]interface{}{
				"peer_name":      peerName,
				"peer_id":        float64(peerID),
				"interface_id":   float64(interfaceID),
				"config_content": string(configBytes),
				"autostart":      true,
			}
			result := w.overlayNamespaceActivateCommand(args)

			countMu.Lock()
			if result.Success {
				successCount++
				logger.Info("Activated namespace for %s", peerName)
			} else {
				failCount++
				logger.Error("Failed to activate %s: %s", peerName, result.Error)
			}
			countMu.Unlock()
		}(peerName, peerID, interfaceID)
	}

	wg.Wait()
	logger.Info("Autostart completed: %d success, %d failed", successCount, failCount)
}
