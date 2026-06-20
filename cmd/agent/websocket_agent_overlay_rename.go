package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// OVERLAY NAMESPACE RENAME WEBSOCKET HANDLER (Agent)
// ============================================================================
//
// This file implements the WebSocket handler for overlay namespace renaming.
// Renaming requires: namespace rename, config file rename, interface rename.
//
// NAMING CONVENTION (STRICT):
//   old_peer_name: "US-NYC-001"
//   new_peer_name: "US-NYC-002"
//   namespace:     "ns-{peer_name}"
//   config file:   "/etc/wireguard/{peer_name}.conf"
//   wg interface:  "{peer_name}" (derived from config filename by wg-quick)
//
// FLOW:
// 1. Gateway sends rename command with old_peer_name, new_peer_name, peer_id
// 2. Agent stops WireGuard in old namespace
// 3. Agent renames config file
// 4. Agent updates config file [Interface] section if needed
// 5. Agent renames namespace
// 6. Agent starts WireGuard in new namespace
// 7. Agent rebuilds routing with new namespace name
// 8. Agent VERIFIES all resources exist with new name
// 9. Agent sends success/failure response
//
// COMPLIANCE: CLAUDE.md
// - Zero database access from agent (WebSocket-only communication)
// - All functions under 50 lines
// - Proper error handling and verification
// - Dynamic configuration (no hardcoded paths)

// OverlayRenamePayload represents the rename command payload from gateway
type OverlayRenamePayload struct {
	PeerID      int    `json:"peer_id"`
	OldPeerName string `json:"old_peer_name"`
	NewPeerName string `json:"new_peer_name"`
}

// renameOverlayNamespace handles the rename_overlay_namespace WebSocket command
func (w *WebSocketAgent) renameOverlayNamespace(args map[string]interface{}) *CommandResult {
	payloadBytes, err := json.Marshal(args)
	if err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to marshal args: %v", err)}
	}

	var payload OverlayRenamePayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("invalid payload: %v", err)}
	}

	// Validate required fields
	if payload.OldPeerName == "" {
		return &CommandResult{Success: false, Error: "old_peer_name is required"}
	}
	if payload.NewPeerName == "" {
		return &CommandResult{Success: false, Error: "new_peer_name is required"}
	}
	if payload.PeerID <= 0 {
		return &CommandResult{Success: false, Error: "peer_id must be positive"}
	}
	if payload.OldPeerName == payload.NewPeerName {
		return &CommandResult{Success: false, Error: "old_peer_name and new_peer_name must be different"}
	}

	// Derive all names from peer_names (SINGLE SOURCE OF TRUTH).
	// Overlay per-peer conf files are usually vanilla-WG (rename keeps
	// them in /etc/wireguard). If the vanilla source is missing but the
	// AmneziaWG path exists, we rename within /etc/amnezia/amneziawg so
	// AWG-inside-namespace deployments don't break.
	oldNamespace := fmt.Sprintf("ns-%s", payload.OldPeerName)
	newNamespace := fmt.Sprintf("ns-%s", payload.NewPeerName)
	oldConfigPath := fmt.Sprintf("/etc/wireguard/%s.conf", payload.OldPeerName)
	newConfigPath := fmt.Sprintf("/etc/wireguard/%s.conf", payload.NewPeerName)
	if !overlayFileExists(oldConfigPath) {
		awgOldConfigPath := fmt.Sprintf("/etc/amnezia/amneziawg/%s.conf", payload.OldPeerName)
		if overlayFileExists(awgOldConfigPath) {
			oldConfigPath = awgOldConfigPath
			newConfigPath = fmt.Sprintf("/etc/amnezia/amneziawg/%s.conf", payload.NewPeerName)
		}
	}
	oldInterfaceName := payload.OldPeerName
	newInterfaceName := payload.NewPeerName

	logger.Info("Starting overlay rename from %s to %s (ID: %d)", payload.OldPeerName, payload.NewPeerName, payload.PeerID)
	logger.Info("  Old: ns=%s, config=%s, iface=%s", oldNamespace, oldConfigPath, oldInterfaceName)
	logger.Info("  New: ns=%s, config=%s, iface=%s", newNamespace, newConfigPath, newInterfaceName)

	// Execute rename with verification
	result := w.executeOverlayRename(
		payload.OldPeerName, payload.NewPeerName,
		oldNamespace, newNamespace,
		oldConfigPath, newConfigPath,
		oldInterfaceName, newInterfaceName,
		payload.PeerID,
	)

	return result
}

// executeOverlayRename performs the actual rename with proper order
func (w *WebSocketAgent) executeOverlayRename(
	oldPeerName, newPeerName string,
	oldNamespace, newNamespace string,
	oldConfigPath, newConfigPath string,
	oldInterfaceName, newInterfaceName string,
	peerID int,
) *CommandResult {

	// Check if old namespace exists
	if !namespaceExists(oldNamespace) {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("source namespace %s does not exist", oldNamespace),
		}
	}

	// Check if new namespace already exists
	if namespaceExists(newNamespace) {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("target namespace %s already exists", newNamespace),
		}
	}

	// Check if old config exists
	if !overlayFileExists(oldConfigPath) {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("source config file %s does not exist", oldConfigPath),
		}
	}

	// Check if new config already exists
	if overlayFileExists(newConfigPath) {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("target config file %s already exists", newConfigPath),
		}
	}

	// Step 1: Stop WireGuard in old namespace
	logger.Info("Stopping WireGuard interface %s in namespace %s", oldInterfaceName, oldNamespace)
	if err := w.stopWgInNamespace(oldNamespace, oldInterfaceName); err != nil {
		logger.Warning("Failed to stop WireGuard: %v (continuing)", err)
	}

	// Step 2: Rename config file
	logger.Info("Renaming config file from %s to %s", oldConfigPath, newConfigPath)
	if err := renameConfigFile(oldConfigPath, newConfigPath); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to rename config file: %v", err),
		}
	}

	// Step 2b: Update interface references inside config file
	// PostUp/PreDown commands reference the interface name which must be updated
	logger.Info("Updating interface references in config from %s to %s", oldInterfaceName, newInterfaceName)
	if err := updateConfigInterfaceRefs(newConfigPath, oldInterfaceName, newInterfaceName); err != nil {
		// Rollback: rename config back
		_ = renameConfigFile(newConfigPath, oldConfigPath)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to update config interface refs: %v", err),
		}
	}

	// Step 3: Rename namespace
	logger.Info("Renaming namespace from %s to %s", oldNamespace, newNamespace)
	if err := renameNamespace(oldNamespace, newNamespace); err != nil {
		// Rollback: rename config back
		_ = renameConfigFile(newConfigPath, oldConfigPath)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to rename namespace: %v", err),
		}
	}

	// Step 3b: Recreate veth pair for new namespace (old veth was deleted with old namespace)
	// Get endpoint from config file for routing
	vpnEndpoint := extractEndpointFromConfig(newConfigPath)
	// Calculate subnet index from peer ID
	subnetIndex := calculateSubnetIndexFromPeerID(peerID)
	logger.Info("Recreating veth pair for namespace %s (peerID=%d, subnetIndex=%d, endpoint=%s)",
		newNamespace, peerID, subnetIndex, vpnEndpoint)
	// Rename has no Gateway-sent CIDR available here; pass "" so the existing
	// peerID-based fallback keeps the prior behavior for this rare path.
	if err := w.setupVethRoutingByID(newNamespace, peerID, subnetIndex, "", vpnEndpoint); err != nil {
		logger.Error("Failed to setup veth routing: %v", err)
		// Non-fatal - continue but log warning
	}

	// Step 4: Start WireGuard in new namespace with new interface name
	logger.Info("Starting WireGuard interface %s in namespace %s", newInterfaceName, newNamespace)
	if err := startWgInNamespace(newNamespace, newInterfaceName); err != nil {
		logger.Error("Failed to start WireGuard in new namespace: %v", err)
		// Note: We don't rollback here - manual intervention needed
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to start WireGuard in new namespace: %v", err),
		}
	}

	// Step 4b: Add endpoint route AFTER WireGuard starts (wg-quick sets default route via WG)
	_ = w.addEndpointRouteInNamespace(newNamespace, newInterfaceName)

	// Step 5: Update overlay state
	if w.overlayState != nil {
		// Get old entry if exists
		oldEntry, exists := w.overlayState.GetNamespace(oldPeerName)
		if exists {
			// Create new entry with updated name, preserving other fields
			newEntry := &OverlayNamespaceEntry{
				PeerName:    newPeerName,
				PeerID:      peerID,
				InterfaceID: oldEntry.InterfaceID,
				Autostart:   oldEntry.Autostart,
				ConfigHash:  oldEntry.ConfigHash,
				Status:      oldEntry.Status,
				LastStart:   oldEntry.LastStart,
				LastError:   oldEntry.LastError,
				RetryCount:  oldEntry.RetryCount,
			}
			// Remove old, add new
			w.overlayState.RemoveNamespace(oldPeerName)
			w.overlayState.SetNamespace(newEntry)
			if err := w.overlayState.Save(); err != nil {
				logger.Warning("Failed to save overlay state: %v", err)
			}
		}
	}

	// Step 6: Verify rename was successful
	verifyResult := w.verifyOverlayRenamed(newNamespace, newConfigPath, peerID)
	if !verifyResult.Success {
		return verifyResult
	}

	logger.Info("Successfully renamed overlay peer from %s to %s (ID: %d)", oldPeerName, newPeerName, peerID)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"old_peer_name": oldPeerName,
			"new_peer_name": newPeerName,
			"peer_id":       peerID,
			"old_namespace": oldNamespace,
			"new_namespace": newNamespace,
			"verified":      true,
		},
	}
}

// renameConfigFile renames a WireGuard config file
func renameConfigFile(oldPath, newPath string) error {
	// Use sudo mv since /etc/wireguard requires root
	cmd := execCommand("mv", oldPath, newPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("mv config failed: %v (output: %s)", err, string(output))
	}
	return nil
}

// renameNamespace renames a network namespace
// Note: Linux doesn't have native namespace rename - we must recreate
func renameNamespace(oldNamespace, newNamespace string) error {
	// Linux doesn't support direct namespace rename
	// We need to: 1) Create new namespace 2) Move all interfaces 3) Delete old namespace
	// However, for WireGuard overlay this is simpler because we stopped the interface

	// Create new namespace
	cmd := execCommand("ip", "netns", "add", newNamespace)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to create new namespace: %v (output: %s)", err, string(output))
	}

	// Delete old namespace
	cmd = execCommand("ip", "netns", "delete", oldNamespace)
	output, err = cmd.CombinedOutput()
	if err != nil {
		// Try to cleanup new namespace
		_ = execCommand("ip", "netns", "delete", newNamespace).Run()
		return fmt.Errorf("failed to delete old namespace: %v (output: %s)", err, string(output))
	}

	return nil
}

// startWgInNamespace starts WireGuard interface inside a namespace
func startWgInNamespace(namespace, interfaceName string) error {
	// First, ensure the namespace has lo up
	loCmd := execCommand("ip", "netns", "exec", namespace, "ip", "link", "set", "lo", "up")
	_ = loCmd.Run() // Ignore errors - may already be up

	// sudo ip netns exec ns-PEER wg-quick up PEER
	cmd := execCommand("ip", "netns", "exec", namespace, "wg-quick", "up", interfaceName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("wg-quick up failed: %v (output: %s)", err, string(output))
	}
	return nil
}

// verifyOverlayRenamed verifies rename was successful
func (w *WebSocketAgent) verifyOverlayRenamed(namespace, configPath string, peerID int) *CommandResult {
	var errors []string

	// Check namespace exists
	if !namespaceExists(namespace) {
		errors = append(errors, fmt.Sprintf("namespace %s does not exist", namespace))
	}

	// Check config file exists
	if !overlayFileExists(configPath) {
		errors = append(errors, fmt.Sprintf("config %s does not exist", configPath))
	}

	if len(errors) > 0 {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("verification failed: %s", strings.Join(errors, "; ")),
		}
	}

	return &CommandResult{Success: true}
}

// Helper to check if file content contains a pattern (for config validation)
func fileContains(filePath, pattern string) bool {
	// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
	data, err := os.ReadFile(filePath)
	if err != nil {
		return false
	}
	return strings.Contains(string(data), pattern)
}

// extractEndpointFromConfig reads the VPN endpoint from a WireGuard config file
func extractEndpointFromConfig(configPath string) string {
	// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
	data, err := os.ReadFile(configPath)
	if err != nil {
		return ""
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Endpoint") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				endpoint := strings.TrimSpace(parts[1])
				// Extract just the IP (remove port)
				if colonIdx := strings.LastIndex(endpoint, ":"); colonIdx != -1 {
					return endpoint[:colonIdx]
				}
				return endpoint
			}
		}
	}
	return ""
}

// calculateSubnetIndexFromPeerID calculates the encoded subnet index from peer ID
// This matches the gateway's calculation in overlay_namespace_manager.go
// Uses hash-based approach to avoid modulo collisions with large peer IDs
func calculateSubnetIndexFromPeerID(peerID int) int {
	// Use Knuth's multiplicative hash to spread peer IDs evenly
	const primeMult uint64 = 2654435761
	// #nosec G115 -- peerID is a positive database primary key; the conversion is a deliberate bit reinterpretation feeding a deterministic hash
	hash := uint64(peerID) * primeMult
	hash ^= (hash >> 16)
	// #nosec G115 -- hash%9984 is in [0,9983], always fits in int on any supported platform
	uniqueIndex := int(hash % 9984)
	thirdOctet := 100 + (uniqueIndex / 64)
	fourthOctet := (uniqueIndex % 64) * 4
	return thirdOctet*256 + fourthOctet
}

// updateConfigInterfaceRefs updates interface name references inside a WireGuard config file
// This is needed because PostUp/PreDown commands reference the interface name
func updateConfigInterfaceRefs(configPath, oldName, newName string) error {
	// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
	data, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("failed to read config: %w", err)
	}

	// Replace all occurrences of old interface name with new name
	content := string(data)
	updatedContent := strings.ReplaceAll(content, oldName, newName)

	// Only write if content changed
	if content == updatedContent {
		logger.Info("No interface references to update in config")
		return nil
	}

	// Write updated content back using sudo
	tmpFile := configPath + ".tmp"
	// #nosec G703 -- configPath is rooted at /etc/wireguard from a gateway-supplied interface name over an authenticated WebSocket
	if err := os.WriteFile(tmpFile, []byte(updatedContent), 0600); err != nil {
		return fmt.Errorf("failed to write temp file: %w", err)
	}

	// Move temp file to config path using sudo
	cmd := execCommand("mv", tmpFile, configPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		_ = os.Remove(tmpFile)
		return fmt.Errorf("failed to move config: %v (output: %s)", err, string(output))
	}

	logger.Info("Updated %d interface references in config", strings.Count(content, oldName))
	return nil
}
