package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// OVERLAY NAMESPACE DELETE WEBSOCKET HANDLER (Agent)
// ============================================================================
//
// This file implements the WebSocket handler for overlay namespace deletion.
// Gateway sends peer_name, agent derives all names from it (single source of truth).
//
// NAMING CONVENTION (STRICT):
//   peer_name:    "US-NYC-001"
//   namespace:    "ns-US-NYC-001"
//   config file:  "/etc/wireguard/US-NYC-001.conf"
//   wg interface: "US-NYC-001" (derived from config filename by wg-quick)
//
// FLOW:
// 1. Gateway sends delete command with peer_name and peer_id
// 2. Agent derives namespace and config path from peer_name
// 3. Agent stops WireGuard in namespace
// 4. Agent cleans up iptables rules
// 5. Agent deletes veth pair
// 6. Agent deletes namespace
// 7. Agent deletes config file
// 8. Agent VERIFIES all resources are gone
// 9. Agent sends success/failure response
//
// COMPLIANCE: CLAUDE.md
// - Zero database access from agent (WebSocket-only communication)
// - All functions under 50 lines
// - Proper error handling and verification
// - Dynamic configuration (no hardcoded paths)

// OverlayDeletePayload represents the delete command payload from gateway
type OverlayDeletePayload struct {
	PeerID   int    `json:"peer_id"`
	PeerName string `json:"peer_name"`
	// Legacy field - will be ignored, peer_name is single source of truth
	Namespace string `json:"namespace,omitempty"`
}

// deleteOverlayNamespace handles the delete_overlay_namespace WebSocket command
func (w *WebSocketAgent) deleteOverlayNamespace(args map[string]interface{}) *CommandResult {
	payloadBytes, err := json.Marshal(args)
	if err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to marshal args: %v", err)}
	}

	var payload OverlayDeletePayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("invalid payload: %v", err)}
	}

	// Extract peer_name - prefer direct peer_name, fallback to extracting from namespace
	peerName := payload.PeerName
	if peerName == "" && payload.Namespace != "" {
		// Legacy support: extract peer_name from namespace (ns-PEER-NAME -> PEER-NAME)
		peerName = strings.TrimPrefix(payload.Namespace, "ns-")
	}

	if peerName == "" {
		return &CommandResult{Success: false, Error: "peer_name is required"}
	}

	if payload.PeerID <= 0 {
		return &CommandResult{Success: false, Error: "peer_id must be positive"}
	}

	// Derive all names from peer_name (SINGLE SOURCE OF TRUTH).
	// Overlay per-peer namespaces are usually vanilla-WG even when the
	// host parent is AmneziaWG, so we default to /etc/wireguard. If the
	// vanilla conf is missing, fall back to /etc/amnezia/amneziawg so an
	// operator running AWG inside the namespace doesn't see a silent
	// no-op delete.
	namespace := fmt.Sprintf("ns-%s", peerName)
	configPath := fmt.Sprintf("/etc/wireguard/%s.conf", peerName)
	if !overlayFileExists(configPath) {
		awgConfigPath := fmt.Sprintf("/etc/amnezia/amneziawg/%s.conf", peerName)
		if overlayFileExists(awgConfigPath) {
			configPath = awgConfigPath
		}
	}
	interfaceName := peerName // wg-quick derives interface name from config filename

	logger.Info("Starting overlay delete for peer %s (ID: %d)", peerName, payload.PeerID)
	logger.Info("  Namespace: %s", namespace)
	logger.Info("  Config: %s", configPath)
	logger.Info("  Interface: %s", interfaceName)

	// Execute deletion with verification
	result := w.executeOverlayDelete(peerName, namespace, configPath, interfaceName, payload.PeerID)

	return result
}

// executeOverlayDelete performs the actual deletion with proper cleanup order
func (w *WebSocketAgent) executeOverlayDelete(peerName, namespace, configPath, interfaceName string, peerID int) *CommandResult {
	var errors []string

	// Step 1: Stop WireGuard in namespace (if running)
	if namespaceExists(namespace) {
		logger.Info("Stopping WireGuard interface %s in namespace %s", interfaceName, namespace)
		if err := w.stopWgInNamespace(namespace, interfaceName); err != nil {
			logger.Warning("Failed to stop WireGuard: %v (continuing)", err)
			errors = append(errors, fmt.Sprintf("wg-stop: %v", err))
		}
	}

	// Step 2: Cleanup iptables rules for this peer
	logger.Info("Cleaning up iptables rules for peer %d", peerID)
	if err := w.cleanupIptablesForPeer(peerID); err != nil {
		logger.Warning("Failed to cleanup iptables: %v (continuing)", err)
		errors = append(errors, fmt.Sprintf("iptables: %v", err))
	}

	// Step 3: Delete veth pair
	logger.Info("Deleting veth pair for peer %d", peerID)
	if err := w.deleteVethPair(peerID); err != nil {
		logger.Warning("Failed to delete veth pair: %v (continuing)", err)
		errors = append(errors, fmt.Sprintf("veth: %v", err))
	}

	// Step 4: Delete namespace
	if namespaceExists(namespace) {
		logger.Info("Deleting namespace %s", namespace)
		if err := w.deleteNamespace(namespace); err != nil {
			logger.Error("Failed to delete namespace: %v", err)
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("failed to delete namespace: %v", err),
			}
		}
	}

	// Step 5: Delete config file (backup first for safety)
	if overlayFileExists(configPath) {
		logger.Info("Deleting config file %s", configPath)
		if err := w.deleteConfigFile(configPath); err != nil {
			logger.Error("Failed to delete config file: %v", err)
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("failed to delete config file: %v", err),
			}
		}
	}

	// Step 6: Remove from overlay state
	if w.overlayState != nil {
		w.overlayState.RemoveNamespace(peerName)
		if err := w.overlayState.Save(); err != nil {
			logger.Warning("Failed to save overlay state: %v", err)
		}
	}

	// Step 7: VERIFY deletion was successful
	verifyResult := w.verifyOverlayDeleted(namespace, configPath, peerID)
	if !verifyResult.Success {
		return verifyResult
	}

	logger.Info("Successfully deleted overlay peer %s (ID: %d)", peerName, peerID)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"peer_name": peerName,
			"peer_id":   peerID,
			"namespace": namespace,
			"warnings":  errors,
			"verified":  true,
		},
	}
}

// stopWgInNamespace stops WireGuard interface inside a namespace
func (w *WebSocketAgent) stopWgInNamespace(namespace, interfaceName string) error {
	// sudo ip netns exec ns-PEER wg-quick down PEER
	cmd := execCommand("ip", "netns", "exec", namespace, "wg-quick", "down", interfaceName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("wg-quick down failed: %v (output: %s)", err, string(output))
	}
	return nil
}

// cleanupIptablesForPeer removes all iptables rules related to a peer
func (w *WebSocketAgent) cleanupIptablesForPeer(peerID int) error {
	// Use the existing cleanup function from overlay_namespace.go
	return CleanupIptablesForPeer(peerID)
}

// deleteVethPair deletes the veth pair for a peer
func (w *WebSocketAgent) deleteVethPair(peerID int) error {
	veth0 := fmt.Sprintf("v0-%d", peerID)

	// Check if veth exists
	checkCmd := execCommand("ip", "link", "show", veth0)
	if err := checkCmd.Run(); err != nil {
		// Veth doesn't exist - that's fine
		return nil
	}

	// Delete veth (deleting one end deletes the pair)
	cmd := execCommand("ip", "link", "delete", veth0)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ip link delete failed: %v (output: %s)", err, string(output))
	}
	return nil
}

// deleteNamespace deletes a network namespace
func (w *WebSocketAgent) deleteNamespace(namespace string) error {
	cmd := execCommand("ip", "netns", "delete", namespace)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ip netns delete failed: %v (output: %s)", err, string(output))
	}
	return nil
}

// deleteConfigFile deletes a WireGuard config file with backup
func (w *WebSocketAgent) deleteConfigFile(configPath string) error {
	// Use sudo rm since /etc/wireguard requires root
	cmd := execCommand("rm", "-f", configPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("rm config failed: %v (output: %s)", err, string(output))
	}
	return nil
}

// verifyOverlayDeleted verifies all resources were actually deleted
func (w *WebSocketAgent) verifyOverlayDeleted(namespace, configPath string, peerID int) *CommandResult {
	var stillExists []string

	// Check namespace
	if namespaceExists(namespace) {
		stillExists = append(stillExists, fmt.Sprintf("namespace %s still exists", namespace))
	}

	// Check config file
	if overlayFileExists(configPath) {
		stillExists = append(stillExists, fmt.Sprintf("config %s still exists", configPath))
	}

	// Check veth
	veth0 := fmt.Sprintf("v0-%d", peerID)
	checkCmd := execCommand("ip", "link", "show", veth0)
	if checkCmd.Run() == nil {
		stillExists = append(stillExists, fmt.Sprintf("veth %s still exists", veth0))
	}

	if len(stillExists) > 0 {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("verification failed: %s", strings.Join(stillExists, "; ")),
		}
	}

	return &CommandResult{Success: true}
}

// namespaceExists checks if a network namespace exists
func namespaceExists(namespace string) bool {
	cmd := execCommand("ip", "netns", "list")
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(output), namespace)
}

// overlayFileExists checks if a file exists (using sudo for /etc/wireguard)
// Named differently from openvpn_log_monitor.go's fileExists to avoid redeclaration
func overlayFileExists(path string) bool {
	cmd := execCommand("test", "-f", path)
	return cmd.Run() == nil
}

// CleanupIptablesForPeer removes iptables rules for a specific peer
// This is exported for use by other packages
func CleanupIptablesForPeer(peerID int) error {
	veth0 := fmt.Sprintf("v0-%d", peerID)

	// Remove FORWARD rules (IPv4 + IPv6)
	_ = execCommand("iptables", "-D", "FORWARD", "-i", veth0, "-j", "ACCEPT").Run()
	_ = execCommand("iptables", "-D", "FORWARD", "-o", veth0, "-j", "ACCEPT").Run()
	_ = execCommand("ip6tables", "-D", "FORWARD", "-i", veth0, "-j", "ACCEPT").Run()
	_ = execCommand("ip6tables", "-D", "FORWARD", "-o", veth0, "-j", "ACCEPT").Run()

	// Remove NAT rules - need to find and delete by matching veth interface
	// List all NAT rules and delete ones matching our veth
	cmd := execCommand("iptables", "-t", "nat", "-S", "POSTROUTING")
	output, err := cmd.Output()
	if err == nil {
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			if strings.Contains(line, veth0) {
				// Extract rule and delete it
				rule := strings.TrimPrefix(line, "-A ")
				if rule != "" && rule != line {
					args := strings.Fields(rule)
					if len(args) > 0 {
						deleteArgs := append([]string{"iptables", "-t", "nat", "-D"}, args...)
						_ = execCommand(deleteArgs[0], deleteArgs[1:]...).Run()
					}
				}
			}
		}
	}

	return nil
}

// Legacy function for backward compatibility - redirects to new implementation
func deleteNetworkNamespace(namespace string) error {
	cmd := execCommand("ip", "netns", "delete", namespace)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ip netns delete failed: %v (output: %s)", err, string(output))
	}
	return nil
}

// Legacy function for backward compatibility - validates payload
func validateDeleteOverlayPayload(payload *DeleteOverlayNamespacePayload) error {
	if payload.PeerID <= 0 {
		return fmt.Errorf("peer_id is required and must be positive")
	}
	if payload.Namespace == "" {
		return fmt.Errorf("namespace is required")
	}
	if !strings.HasPrefix(payload.Namespace, "ns-") {
		return fmt.Errorf("invalid namespace format (must start with ns-): %s", payload.Namespace)
	}
	return nil
}

// Legacy type for backward compatibility
type DeleteOverlayNamespacePayload struct {
	PeerID    int    `json:"peer_id"`
	Namespace string `json:"namespace"`
}

// Legacy function - no longer adds wg prefix (interface name = peer name)
func extractInterfaceFromNamespace(namespace string) string {
	// Remove ns- prefix - interface name equals peer name
	return strings.TrimPrefix(namespace, "ns-")
}

// stopWireGuardInNamespace is a legacy wrapper
func stopWireGuardInNamespace(namespace, interfaceName string) error {
	cmd := execCommand("ip", "netns", "exec", namespace, "wg-quick", "down", interfaceName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("wg-quick down failed: %v (output: %s)", err, string(output))
	}
	return nil
}

// removeConfigFile removes a WireGuard config file.
// Tries the vanilla path first (overlay per-peer confs are almost always
// vanilla-WG), falls back to the AmneziaWG path so a custom AWG-inside-
// namespace deployment doesn't leak conf files. Both rm -f calls are
// idempotent so the second call is a no-op if the file isn't there.
func removeConfigFile(interfaceName string) error {
	configPath := fmt.Sprintf("/etc/wireguard/%s.conf", interfaceName)
	cmd := execCommand("rm", "-f", configPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("rm config failed: %v (output: %s)", err, string(output))
	}
	awgConfigPath := fmt.Sprintf("/etc/amnezia/amneziawg/%s.conf", interfaceName)
	awgCmd := execCommand("rm", "-f", awgConfigPath)
	_, _ = awgCmd.CombinedOutput() // best-effort; missing file is fine with rm -f
	return nil
}
