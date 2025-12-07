package main

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// ROUND-ROBIN ROTATION COMMAND
// ============================================================================
//
// This command handles automatic rotation of exits for round-robin routing policy.
// Called by Gateway's RoundRobinRotationWorker every N seconds.
//
// Flow:
//   1. Gateway detects rotation needed (interval expired)
//   2. Gateway sends rotate_round_robin_exit command
//   3. Agent updates routing rules (this file)
//   4. Agent sends confirmation
//   5. Gateway updates DB (ONLY after confirmation)

// rotateRoundRobinExitCommand rotates a client to a new VPN exit
func (w *WebSocketAgent) rotateRoundRobinExitCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	clientPeerID, _ := args["client_peer_id"].(float64)
	oldExitPeerID, _ := args["old_exit_peer_id"].(float64)
	newExitPeerID, _ := args["exit_peer_id"].(float64)
	newExitNamespace, _ := args["exit_namespace"].(string)
	clientInterface, _ := args["client_interface"].(string)
	clientAllowedIP, _ := args["client_allowed_ip"].(string)
	region, _ := args["region"].(string)
	nextIndex, _ := args["next_index"].(float64)
	serverNetworks, _ := args["server_networks"].(string) // Bypass networks from gateway

	if clientPeerID == 0 || newExitPeerID == 0 || newExitNamespace == "" {
		return &CommandResult{
			Success: false,
			Error:   "client_peer_id, exit_peer_id, and exit_namespace required",
		}
	}

	clientPeerIDInt := int(clientPeerID)
	oldExitPeerIDInt := int(oldExitPeerID)
	newExitPeerIDInt := int(newExitPeerID)

	logger.Info("[ROUND-ROBIN] Rotating client peer %d: exit %d → %d (namespace: %s, region: %s, index: %.0f)",
		clientPeerIDInt, oldExitPeerIDInt, newExitPeerIDInt, newExitNamespace, region, nextIndex)

	// Step 1: Get client WireGuard IP
	var clientWGIP string
	var err error

	if clientAllowedIP != "" {
		clientWGIP = clientAllowedIP
		logger.Debug("[ROUND-ROBIN] Using provided client IP: %s", clientWGIP)
	} else {
		clientWGIP, err = w.getClientWireGuardIP(clientInterface, clientPeerIDInt)
		if err != nil {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("failed to get client WG IP: %v", err),
			}
		}
		logger.Debug("[ROUND-ROBIN] Looked up client IP: %s", clientWGIP)
	}

	// Step 2: Get new veth gateway IP
	newVethGatewayIP, err := w.getVethGatewayIP(newExitPeerIDInt)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to get new veth gateway IP: %v", err),
		}
	}

	// Step 3: Update routing table
	tableNum := overlayClientTableBase + clientPeerIDInt
	if err := w.setupClientRoutingTable(tableNum, newVethGatewayIP, newExitPeerIDInt); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to update routing table: %v", err),
		}
	}

	// Step 4: Update iptables mangle rules (mark packets for new table)
	mark := fmt.Sprintf("0x%x", tableNum)

	// Remove old mangle rule
	delMarkCmd := exec.Command("sudo", "iptables", "-t", "mangle", "-D", "PREROUTING",
		"-s", clientWGIP, "-j", "MARK", "--set-mark", mark) // #nosec G204
	_ = delMarkCmd.Run() // Ignore errors - might not exist

	// Add new mangle rule
	addMarkCmd := exec.Command("sudo", "iptables", "-t", "mangle", "-A", "PREROUTING",
		"-s", clientWGIP, "-j", "MARK", "--set-mark", mark) // #nosec G204
	if output, err := addMarkCmd.CombinedOutput(); err != nil {
		logger.Warning("[ROUND-ROBIN] Failed to add mangle mark rule: %v (%s)", err, string(output))
	}

	// Step 5: Ensure NAT MASQUERADE in new exit namespace
	if err := w.ensureNATMasquerade(newExitPeerIDInt, newExitNamespace); err != nil {
		logger.Warning("[ROUND-ROBIN] Failed to setup NAT MASQUERADE in new namespace: %v", err)
		// Non-fatal - might already exist
	}

	// Step 6: Add return route in new namespace for client subnet
	clientSubnet := w.getClientSubnet(clientWGIP)
	if err := w.ensureNamespaceReturnRoute(newExitNamespace, clientSubnet, newVethGatewayIP); err != nil {
		logger.Warning("[ROUND-ROBIN] Failed to setup namespace return route: %v", err)
		// Non-fatal
	}

	// Step 7: Update bypass networks for this client
	if serverNetworks != "" {
		networks := parseNetworks(serverNetworks)
		if len(networks) > 0 {
			logger.Info("[ROUND-ROBIN] Updating bypass networks for client %d: %v", clientPeerIDInt, networks)
			if err := w.updateBypassNetworksForClient(clientWGIP, clientPeerIDInt, networks); err != nil {
				logger.Warning("[ROUND-ROBIN] Failed to update bypass networks: %v", err)
				// Non-fatal - continue with rotation
			}
		}
	}

	executionTime := time.Since(startTime).Milliseconds()
	logger.Info("[ROUND-ROBIN] ✅ Rotation completed for client %d in %dms: routing via %s (table %d)",
		clientPeerIDInt, executionTime, newExitNamespace, tableNum)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"client_peer_id":    clientPeerIDInt,
			"old_exit_peer_id":  oldExitPeerIDInt,
			"new_exit_peer_id":  newExitPeerIDInt,
			"exit_namespace":    newExitNamespace,
			"client_wg_ip":      clientWGIP,
			"routing_table":     tableNum,
			"veth_gateway":      newVethGatewayIP,
			"region":            region,
			"next_index":        int(nextIndex),
			"execution_time_ms": executionTime,
		},
	}
}

// updateBypassNetworksForClient updates bypass network rules for a client during rotation
func (w *WebSocketAgent) updateBypassNetworksForClient(clientIP string, clientPeerID int, networks []string) error {
	tableNum := overlayClientTableBase + clientPeerID

	// Remove existing bypass rules for this client
	if err := w.removeBypassRulesForClient(clientIP); err != nil {
		logger.Warning("Failed to remove existing bypass rules: %v", err)
	}

	// Add bypass rules for each network
	for _, network := range networks {
		if err := w.addBypassNetworkRule(clientIP, network, tableNum); err != nil {
			logger.Warning("Failed to add bypass rule for %s: %v", network, err)
		}
	}

	return nil
}

// parseNetworks parses a comma-separated list of networks
func parseNetworks(networksStr string) []string {
	if networksStr == "" {
		return []string{}
	}
	networks := []string{}
	for _, network := range strings.Split(networksStr, ",") {
		network = strings.TrimSpace(network)
		if network != "" {
			networks = append(networks, network)
		}
	}
	return networks
}
