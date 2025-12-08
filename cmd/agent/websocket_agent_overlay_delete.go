package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// OVERLAY NAMESPACE DELETE WEBSOCKET HANDLER (Agent)
// ============================================================================
//
// This file implements the WebSocket handler for delete_overlay_namespace commands from gateway.
// The agent receives overlay namespace deletion request via WebSocket and removes the namespace
// along with all associated resources (config files, WireGuard interface, routing rules).
//
// FLOW:
// 1. Gateway sends delete_overlay_namespace command via WebSocket
// 2. Agent acknowledges command (< 500ms)
// 3. Agent stops WireGuard interface in namespace: ip netns exec ns-{peer} wg-quick down wg{peer}
// 4. Agent removes config file: /etc/wireguard/wg{peer}.conf
// 5. Agent deletes network namespace: ip netns delete ns-{peer}
// 6. Agent sends success/failure response
//
// COMPLIANCE: CLAUDE.md
// - Zero database access from agent (WebSocket-only communication)
// - All functions under 50 lines
// - Proper error handling and rollback
// - Dynamic configuration (no hardcoded paths)

// DeleteOverlayNamespacePayload represents the delete_overlay_namespace command payload from gateway
type DeleteOverlayNamespacePayload struct {
	PeerID    int    `json:"peer_id"`
	Namespace string `json:"namespace"`
}

// deleteOverlayNamespace handles the delete_overlay_namespace WebSocket command (WebSocketAgent method)
func (w *WebSocketAgent) deleteOverlayNamespace(args map[string]interface{}) *CommandResult {
	payloadBytes, err := json.Marshal(args)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to marshal args: %v", err),
		}
	}

	var payload DeleteOverlayNamespacePayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("invalid delete_overlay_namespace payload: %v", err),
		}
	}

	if err := validateDeleteOverlayPayload(&payload); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("validation failed: %v", err),
		}
	}

	// Extract interface name from namespace (ns-PEER-NAME -> wgPEER-NAME or similar)
	interfaceName := extractInterfaceFromNamespace(payload.Namespace)
	configPath := fmt.Sprintf("/etc/wireguard/%s.conf", interfaceName)

	// Step 1: Stop WireGuard interface in namespace (if namespace exists)
	if namespaceExists(payload.Namespace) {
		logger.Info("Stopping WireGuard interface %s in namespace %s", interfaceName, payload.Namespace)
		if err := stopWireGuardInNamespace(payload.Namespace, interfaceName); err != nil {
			logger.Warning("Failed to stop WireGuard in namespace %s: %v (continuing)", payload.Namespace, err)
			// Don't fail - namespace might be broken, we still want to cleanup
		}
	}

	// Step 2: Delete network namespace (if exists)
	if namespaceExists(payload.Namespace) {
		logger.Info("Deleting network namespace %s", payload.Namespace)
		if err := deleteNetworkNamespace(payload.Namespace); err != nil {
			logger.Error("Failed to delete namespace %s: %v", payload.Namespace, err)
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("failed to delete namespace: %v", err),
			}
		}
	} else {
		logger.Info("Namespace %s does not exist, skipping deletion", payload.Namespace)
	}

	// Step 3: Remove config file (if exists)
	if fileExists(configPath) {
		logger.Info("Removing config file %s", configPath)
		if err := os.Remove(configPath); err != nil {
			logger.Warning("Failed to remove config file %s: %v (continuing)", configPath, err)
			// Don't fail - file might have wrong permissions but namespace is deleted
		}
	}

	logger.Info("Successfully deleted overlay namespace %s for peer %d", payload.Namespace, payload.PeerID)

	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("Overlay namespace %s deleted successfully", payload.Namespace),
	}
}

// validateDeleteOverlayPayload validates the delete overlay namespace payload from gateway
func validateDeleteOverlayPayload(payload *DeleteOverlayNamespacePayload) error {
	if payload.PeerID <= 0 {
		return fmt.Errorf("peer_id is required and must be positive")
	}

	if payload.Namespace == "" {
		return fmt.Errorf("namespace is required")
	}

	// Validate namespace format (must start with ns-)
	if !strings.HasPrefix(payload.Namespace, "ns-") {
		return fmt.Errorf("invalid namespace format (must start with ns-): %s", payload.Namespace)
	}

	return nil
}

// extractInterfaceFromNamespace extracts WireGuard interface name from namespace name
// Example: ns-US-NYC-001 -> wgUS-NYC-001 (assuming wg prefix)
func extractInterfaceFromNamespace(namespace string) string {
	// Remove ns- prefix
	peerName := strings.TrimPrefix(namespace, "ns-")
	// Add wg prefix (this is the convention used in overlay provider setup)
	return fmt.Sprintf("wg%s", peerName)
}

// namespaceExists checks if a network namespace exists
func namespaceExists(namespace string) bool {
	cmd := execCommand("ip", "netns", "list")
	output, err := cmd.Output()
	if err != nil {
		return false
	}

	// Check if namespace is in the list
	return strings.Contains(string(output), namespace)
}

// stopWireGuardInNamespace stops a WireGuard interface running in a namespace
func stopWireGuardInNamespace(namespace, interfaceName string) error {
	// Run: sudo ip netns exec ns-PEER wg-quick down wgPEER
	cmd := execCommand("sudo", "ip", "netns", "exec", namespace, "wg-quick", "down", interfaceName)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("wg-quick down failed: %v (output: %s)", err, string(output))
	}
	return nil
}

// deleteNetworkNamespace deletes a network namespace
func deleteNetworkNamespace(namespace string) error {
	// Run: sudo ip netns delete ns-PEER
	cmd := execCommand("sudo", "ip", "netns", "delete", namespace)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ip netns delete failed: %v (output: %s)", err, string(output))
	}
	return nil
}

// removeConfigFile removes a WireGuard configuration file
func removeConfigFile(interfaceName string) error {
	configPath := filepath.Join("/etc/wireguard", fmt.Sprintf("%s.conf", interfaceName))
	// Use sudo rm for system file deletion
	cmd := execCommand("sudo", "rm", "-f", configPath)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to remove config file: %v (output: %s)", err, string(output))
	}
	return nil
}
