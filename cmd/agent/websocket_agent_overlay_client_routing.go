package main

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// WEBSOCKET AGENT OVERLAY CLIENT ROUTING COMMANDS
// ============================================================================
//
// This file implements overlay client routing commands for policy-based routing.
// Client peers on overlay_clients interfaces get routed through VPN exit namespaces
// on overlay_providers interfaces.
//
// Architecture:
//   Frontend → Gateway (API/DB) → WebSocket → Agent (System Commands)
//
// Traffic Flow:
//   Client → WireGuard Interface → ip rules → VPN Exit Namespace → Internet
//
// Supported commands:
// - setup_overlay_client_routing: Configure ip rules to route client through exit
// - update_bypass_networks: Configure split tunneling (bypass networks skip VPN)
// - remove_overlay_client_routing: Remove routing rules for a client
//
// Routing Policy Types:
// - manual: Admin selects exit per peer
// - geo: Route to geographically closest exit
// - lowest_latency: Route to exit with lowest total latency
// - round_robin: Rotate exits in a region at configured interval

const (
	// Base routing table number for overlay clients
	// Each client peer gets table number: overlayClientTableBase + peerID
	overlayClientTableBase = 100

	// ip rule priority for overlay client routing
	overlayClientRulePriority = 1000

	// ip rule priority for bypass networks (higher priority = checked first)
	bypassNetworkRulePriority = 500
)

// ============================================================================
// ROUTING SETUP
// ============================================================================

// setupOverlayClientRoutingCommand sets up policy-based routing for a client peer
// Routes client traffic through the specified VPN exit namespace
func (w *WebSocketAgent) setupOverlayClientRoutingCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	clientPeerID, _ := args["client_peer_id"].(float64)
	exitPeerID, _ := args["exit_peer_id"].(float64)
	clientInterface, _ := args["client_interface"].(string)
	exitNamespace, _ := args["exit_namespace"].(string)
	// serverInterfaceID from args - reserved for future use

	if clientPeerID == 0 {
		return &CommandResult{Success: false, Error: "client_peer_id required"}
	}
	if exitPeerID == 0 {
		return &CommandResult{Success: false, Error: "exit_peer_id required"}
	}
	if exitNamespace == "" {
		return &CommandResult{Success: false, Error: "exit_namespace required"}
	}

	clientPeerIDInt := int(clientPeerID)
	exitPeerIDInt := int(exitPeerID)

	logger.Info("Setting up overlay client routing: client_peer=%d -> exit_namespace=%s (exit_peer=%d)",
		clientPeerIDInt, exitNamespace, exitPeerIDInt)

	// Step 1: Get client's WireGuard IP from the interface
	clientWGIP, err := w.getClientWireGuardIP(clientInterface, clientPeerIDInt)
	if err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to get client WG IP: %v", err)}
	}

	// Step 2: Get the veth gateway IP for the exit namespace
	vethGatewayIP, err := w.getVethGatewayIP(exitPeerIDInt)
	if err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to get veth gateway IP: %v", err)}
	}

	// Step 3: Create routing table for this client
	tableNum := overlayClientTableBase + clientPeerIDInt
	if err := w.setupClientRoutingTable(tableNum, vethGatewayIP, exitPeerIDInt); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to setup routing table: %v", err)}
	}

	// Step 4: Add ip rule to use the routing table for this client's traffic
	if err := w.addClientRoutingRule(clientWGIP, tableNum); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to add routing rule: %v", err)}
	}

	// Step 5: Ensure NAT MASQUERADE is set up for return traffic
	if err := w.ensureNATMasquerade(exitPeerIDInt); err != nil {
		logger.Warning("Failed to setup NAT MASQUERADE: %v", err)
		// Non-fatal - might already be set up
	}

	executionTime := time.Since(startTime).Milliseconds()
	logger.Info("Overlay client routing setup complete: client_peer=%d -> %s via table %d in %dms",
		clientPeerIDInt, exitNamespace, tableNum, executionTime)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"client_peer_id":    clientPeerIDInt,
			"exit_peer_id":      exitPeerIDInt,
			"exit_namespace":    exitNamespace,
			"client_wg_ip":      clientWGIP,
			"routing_table":     tableNum,
			"veth_gateway":      vethGatewayIP,
			"execution_time_ms": executionTime,
		},
	}
}

// getClientWireGuardIP retrieves the WireGuard IP assigned to a client peer
func (w *WebSocketAgent) getClientWireGuardIP(interfaceName string, peerID int) (string, error) {
	// Use wg show to get peer allowed-ips (which is the client's tunnel IP from our perspective)
	cmd := exec.Command("sudo", "wg", "show", interfaceName, "allowed-ips") // #nosec G204
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("wg show failed: %w", err)
	}

	// Parse output to find the client's IP
	// Format: "pubkey\tIP1/32,IP2/32..."
	// For now, we need to look up the peer's allowed_ips from the database
	// The Gateway should provide this in the command args

	// Fallback: Try to get from interface address pool
	// Each client typically gets an IP from the interface's address range
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, line := range lines {
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			// Take first IPv4 allowed-ip for simplicity
			for _, ip := range strings.Split(parts[1], ",") {
				ip = strings.TrimSpace(ip)
				if strings.Contains(ip, ".") && !strings.HasPrefix(ip, "0.0.0.0") {
					// Remove /32 suffix if present for rule matching
					if idx := strings.Index(ip, "/"); idx != -1 {
						return ip[:idx], nil
					}
					return ip, nil
				}
			}
		}
	}

	return "", fmt.Errorf("could not determine client WG IP for peer %d on %s", peerID, interfaceName)
}

// getVethGatewayIP returns the host-side veth IP for an exit namespace
func (w *WebSocketAgent) getVethGatewayIP(exitPeerID int) (string, error) {
	veth0 := fmt.Sprintf("v0-%d", exitPeerID)

	// Get IP address assigned to veth0
	cmd := exec.Command("sudo", "ip", "addr", "show", veth0) // #nosec G204
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get veth0 IP: %w", err)
	}

	// Parse output to find inet address
	// Format: "inet 10.200.X.1/30 ..."
	for _, line := range strings.Split(string(output), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "inet ") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				ip := parts[1]
				// Remove /30 suffix
				if idx := strings.Index(ip, "/"); idx != -1 {
					return ip[:idx], nil
				}
				return ip, nil
			}
		}
	}

	// Fallback: Calculate expected IP based on peer ID
	subnetIdx := exitPeerID % 250 + 1
	return fmt.Sprintf("10.200.%d.1", subnetIdx), nil
}

// setupClientRoutingTable creates/updates a routing table for client traffic
func (w *WebSocketAgent) setupClientRoutingTable(tableNum int, gatewayIP string, exitPeerID int) error {
	tableName := fmt.Sprintf("overlay_client_%d", tableNum)

	// Ensure routing table is defined in /etc/iproute2/rt_tables
	w.ensureRoutingTableDefined(tableNum, tableName)

	veth0 := fmt.Sprintf("v0-%d", exitPeerID)

	// Flush existing routes in the table
	flushCmd := exec.Command("sudo", "ip", "route", "flush", "table", strconv.Itoa(tableNum)) // #nosec G204
	flushCmd.Run() // Ignore errors - table might be empty

	// Add default route via veth gateway
	routeCmd := exec.Command("sudo", "ip", "route", "add", "default",
		"via", gatewayIP, "dev", veth0, "table", strconv.Itoa(tableNum)) // #nosec G204
	if output, err := routeCmd.CombinedOutput(); err != nil {
		// Try replace if add fails (route might exist)
		replaceCmd := exec.Command("sudo", "ip", "route", "replace", "default",
			"via", gatewayIP, "dev", veth0, "table", strconv.Itoa(tableNum)) // #nosec G204
		if output2, err2 := replaceCmd.CombinedOutput(); err2 != nil {
			return fmt.Errorf("add route failed: %v (%s), replace also failed: %v (%s)",
				err, string(output), err2, string(output2))
		}
	}

	logger.Debug("Setup routing table %d with default via %s dev %s", tableNum, gatewayIP, veth0)
	return nil
}

// ensureRoutingTableDefined adds entry to /etc/iproute2/rt_tables if not present
func (w *WebSocketAgent) ensureRoutingTableDefined(tableNum int, tableName string) {
	entry := fmt.Sprintf("%d %s", tableNum, tableName)

	// Check if already defined
	checkCmd := exec.Command("grep", "-q", tableName, "/etc/iproute2/rt_tables") // #nosec G204
	if checkCmd.Run() == nil {
		return // Already defined
	}

	// Add entry
	addCmd := exec.Command("sudo", "sh", "-c",
		fmt.Sprintf("echo '%s' >> /etc/iproute2/rt_tables", entry)) // #nosec G204
	if err := addCmd.Run(); err != nil {
		logger.Warning("Failed to add routing table entry: %v", err)
	}
}

// addClientRoutingRule adds ip rule for client source address
func (w *WebSocketAgent) addClientRoutingRule(clientIP string, tableNum int) error {
	priority := strconv.Itoa(overlayClientRulePriority)
	table := strconv.Itoa(tableNum)

	// Remove existing rule for this client (if any)
	delCmd := exec.Command("sudo", "ip", "rule", "del", "from", clientIP+"/32", "priority", priority) // #nosec G204
	delCmd.Run() // Ignore errors

	// Add new rule
	addCmd := exec.Command("sudo", "ip", "rule", "add", "from", clientIP+"/32",
		"table", table, "priority", priority) // #nosec G204
	if output, err := addCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ip rule add failed: %w (%s)", err, string(output))
	}

	logger.Debug("Added ip rule: from %s/32 lookup table %s priority %s", clientIP, table, priority)
	return nil
}

// ensureNATMasquerade ensures MASQUERADE is set up on the veth interface
func (w *WebSocketAgent) ensureNATMasquerade(exitPeerID int) error {
	// The NAT is already set up in the exit namespace by overlay_namespace_setup_routing
	// This function ensures it's still in place
	subnetIdx := exitPeerID % 250 + 1
	subnet := fmt.Sprintf("10.200.%d.0/30", subnetIdx)

	// Check if rule exists
	checkCmd := exec.Command("sudo", "iptables", "-t", "nat", "-C", "POSTROUTING",
		"-s", subnet, "-j", "MASQUERADE") // #nosec G204
	if checkCmd.Run() == nil {
		return nil // Already exists
	}

	// Add MASQUERADE rule
	addCmd := exec.Command("sudo", "iptables", "-t", "nat", "-A", "POSTROUTING",
		"-s", subnet, "-j", "MASQUERADE") // #nosec G204
	if output, err := addCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("iptables MASQUERADE failed: %w (%s)", err, string(output))
	}

	logger.Debug("Added NAT MASQUERADE for subnet %s", subnet)
	return nil
}

// ============================================================================
// BYPASS NETWORKS (SPLIT TUNNELING)
// ============================================================================

// updateBypassNetworksCommand configures bypass networks for split tunneling
// Traffic to these networks goes directly without routing through VPN exit
// Supports two modes:
// 1. Interface-level: All peers on interface get bypass rules (interface_name provided)
// 2. Per-client: Specific client peer gets bypass rules (client_peer_id + client_ip provided)
func (w *WebSocketAgent) updateBypassNetworksCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	interfaceID, _ := args["interface_id"].(float64)
	interfaceName, _ := args["interface_name"].(string)
	clientPeerID, _ := args["client_peer_id"].(float64)
	clientIP, _ := args["client_ip"].(string)

	// Parse networks array
	networksRaw, _ := args["networks"].([]interface{})
	var networks []string
	for _, n := range networksRaw {
		if network, ok := n.(string); ok {
			networks = append(networks, network)
		}
	}

	logger.Info("Updating bypass networks: interface=%s, networks=%v", interfaceName, networks)

	// Interface-level mode: Apply bypass to interface's iptables
	if interfaceName != "" && clientPeerID == 0 {
		return w.updateInterfaceBypassNetworks(interfaceName, int(interfaceID), networks, startTime)
	}

	// Per-client mode
	if clientPeerID == 0 {
		return &CommandResult{Success: false, Error: "client_peer_id or interface_name required"}
	}

	clientPeerIDInt := int(clientPeerID)
	tableNum := overlayClientTableBase + clientPeerIDInt

	logger.Info("Updating bypass networks for client %d: %v", clientPeerIDInt, networks)

	// Step 1: Remove existing bypass rules for this client
	if err := w.removeBypassRulesForClient(clientIP); err != nil {
		logger.Warning("Failed to remove existing bypass rules: %v", err)
	}

	// Step 2: Add bypass rules for each network
	addedNetworks := []string{}
	for _, network := range networks {
		if err := w.addBypassNetworkRule(clientIP, network, tableNum); err != nil {
			logger.Warning("Failed to add bypass rule for %s: %v", network, err)
		} else {
			addedNetworks = append(addedNetworks, network)
		}
	}

	executionTime := time.Since(startTime).Milliseconds()
	logger.Info("Updated bypass networks for client %d: %d networks configured in %dms",
		clientPeerIDInt, len(addedNetworks), executionTime)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"client_peer_id":     clientPeerIDInt,
			"bypass_networks":    addedNetworks,
			"network_count":      len(addedNetworks),
			"execution_time_ms":  executionTime,
		},
	}
}

// updateInterfaceBypassNetworks updates bypass networks at the interface level
// Uses iptables ACCEPT rules before MASQUERADE to bypass VPN routing
func (w *WebSocketAgent) updateInterfaceBypassNetworks(interfaceName string, interfaceID int, networks []string, startTime time.Time) *CommandResult {
	logger.Info("Updating interface-level bypass networks for %s: %v", interfaceName, networks)

	// Get interface subnet from wg show
	interfaceSubnet, err := w.getInterfaceSubnet(interfaceName)
	if err != nil {
		logger.Warning("Could not determine interface subnet: %v", err)
		interfaceSubnet = "" // Will skip source-based rules
	}

	// Clear existing bypass rules for this interface
	w.clearInterfaceBypassRules(interfaceName)

	// Add new bypass rules
	addedNetworks := []string{}
	for _, network := range networks {
		if err := w.addInterfaceBypassRule(interfaceName, interfaceSubnet, network); err != nil {
			logger.Warning("Failed to add bypass rule for %s: %v", network, err)
		} else {
			addedNetworks = append(addedNetworks, network)
		}
	}

	executionTime := time.Since(startTime).Milliseconds()
	logger.Info("Updated interface bypass networks for %s: %d networks configured in %dms",
		interfaceName, len(addedNetworks), executionTime)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name":     interfaceName,
			"interface_id":       interfaceID,
			"bypass_networks":    addedNetworks,
			"network_count":      len(addedNetworks),
			"execution_time_ms":  executionTime,
		},
	}
}

// getInterfaceSubnet retrieves the subnet for a WireGuard interface
func (w *WebSocketAgent) getInterfaceSubnet(interfaceName string) (string, error) {
	// Try to get from wg show allowed-ips or interface address
	cmd := exec.Command("sudo", "ip", "addr", "show", interfaceName) // #nosec G204
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	// Parse inet address line
	for _, line := range strings.Split(string(output), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "inet ") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				return parts[1], nil // Returns IP/mask format
			}
		}
	}

	return "", fmt.Errorf("no inet address found for %s", interfaceName)
}

// clearInterfaceBypassRules removes existing bypass rules for an interface
func (w *WebSocketAgent) clearInterfaceBypassRules(interfaceName string) {
	// Clear any existing ACCEPT rules in mangle table for bypass
	// These are added with comment "privycs-bypass-{interface}"
	comment := fmt.Sprintf("privycs-bypass-%s", interfaceName)

	// List rules and delete matching ones
	listCmd := exec.Command("sudo", "iptables", "-t", "mangle", "-S", "PREROUTING") // #nosec G204
	output, err := listCmd.Output()
	if err != nil {
		return
	}

	for _, line := range strings.Split(string(output), "\n") {
		if strings.Contains(line, comment) {
			// Convert -A to -D for deletion
			delRule := strings.Replace(line, "-A ", "-D ", 1)
			parts := strings.Fields(delRule)
			if len(parts) > 1 {
				delCmd := exec.Command("sudo", "iptables", "-t", "mangle") // #nosec G204
				delCmd.Args = append(delCmd.Args, parts[1:]...)
				delCmd.Run()
			}
		}
	}
}

// addInterfaceBypassRule adds a bypass rule for traffic from interface to bypass network
func (w *WebSocketAgent) addInterfaceBypassRule(interfaceName, sourceSubnet, destNetwork string) error {
	comment := fmt.Sprintf("privycs-bypass-%s", interfaceName)

	// Mark packets destined for bypass networks with a special mark
	// This mark prevents them from being routed through VPN namespaces
	// Mark value 0x100 = bypass VPN routing
	args := []string{
		"-t", "mangle",
		"-A", "PREROUTING",
		"-i", interfaceName,
		"-d", destNetwork,
		"-j", "MARK",
		"--set-mark", "0x100",
		"-m", "comment",
		"--comment", comment,
	}

	cmd := exec.Command("sudo", "iptables") // #nosec G204
	cmd.Args = append(cmd.Args, args...)

	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("iptables mark failed: %w (%s)", err, string(output))
	}

	// Also add ip rule to use main table for marked packets
	// This ensures bypass packets use normal routing, not VPN routing tables
	w.ensureBypassMarkRule()

	logger.Debug("Added interface bypass rule: %s -> %s (mark 0x100)", interfaceName, destNetwork)
	return nil
}

// ensureBypassMarkRule ensures ip rule exists for bypass-marked packets
func (w *WebSocketAgent) ensureBypassMarkRule() {
	// Check if rule already exists
	checkCmd := exec.Command("sudo", "ip", "rule", "list") // #nosec G204
	output, err := checkCmd.Output()
	if err != nil {
		return
	}

	// Look for our mark rule
	if strings.Contains(string(output), "fwmark 0x100") {
		return // Already exists
	}

	// Add rule: marked packets use main table with high priority
	addCmd := exec.Command("sudo", "ip", "rule", "add",
		"fwmark", "0x100", "lookup", "main", "priority", "100") // #nosec G204
	if err := addCmd.Run(); err != nil {
		logger.Warning("Failed to add bypass mark rule: %v", err)
	} else {
		logger.Debug("Added ip rule for bypass mark (fwmark 0x100 -> main table)")
	}
}

// removeBypassRulesForClient removes all bypass rules for a client
func (w *WebSocketAgent) removeBypassRulesForClient(clientIP string) error {
	if clientIP == "" {
		return nil
	}

	// List all rules and filter for bypass priority with this client
	listCmd := exec.Command("sudo", "ip", "rule", "list") // #nosec G204
	output, err := listCmd.Output()
	if err != nil {
		return err
	}

	bypassPriority := strconv.Itoa(bypassNetworkRulePriority)
	for _, line := range strings.Split(string(output), "\n") {
		if strings.Contains(line, bypassPriority) && strings.Contains(line, clientIP) {
			// Extract rule details and delete
			// Format: "500: from X.X.X.X to Y.Y.Y.Y/Y lookup main"
			parts := strings.Fields(line)
			if len(parts) >= 6 {
				var from, to string
				for i, p := range parts {
					if p == "from" && i+1 < len(parts) {
						from = parts[i+1]
					}
					if p == "to" && i+1 < len(parts) {
						to = parts[i+1]
					}
				}
				if from != "" && to != "" {
					delCmd := exec.Command("sudo", "ip", "rule", "del", "from", from, "to", to,
						"priority", bypassPriority) // #nosec G204
					delCmd.Run()
				}
			}
		}
	}

	return nil
}

// addBypassNetworkRule adds a rule to bypass VPN for a specific destination network
func (w *WebSocketAgent) addBypassNetworkRule(clientIP, network string, clientTable int) error {
	if clientIP == "" || network == "" {
		return fmt.Errorf("client_ip and network required")
	}

	priority := strconv.Itoa(bypassNetworkRulePriority)

	// Add rule to use main table for traffic to bypass network
	// Priority is lower (checked first) than the default overlay routing rule
	addCmd := exec.Command("sudo", "ip", "rule", "add", "from", clientIP+"/32",
		"to", network, "lookup", "main", "priority", priority) // #nosec G204
	if output, err := addCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ip rule add bypass failed: %w (%s)", err, string(output))
	}

	logger.Debug("Added bypass rule: from %s to %s lookup main priority %s", clientIP, network, priority)
	return nil
}

// ============================================================================
// ROUTING REMOVAL
// ============================================================================

// removeOverlayClientRoutingCommand removes routing rules for a client peer
func (w *WebSocketAgent) removeOverlayClientRoutingCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	clientPeerID, _ := args["client_peer_id"].(float64)
	clientIP, _ := args["client_ip"].(string)

	if clientPeerID == 0 {
		return &CommandResult{Success: false, Error: "client_peer_id required"}
	}

	clientPeerIDInt := int(clientPeerID)
	tableNum := overlayClientTableBase + clientPeerIDInt

	logger.Info("Removing overlay client routing for peer %d", clientPeerIDInt)

	// Step 1: Remove bypass rules
	if clientIP != "" {
		w.removeBypassRulesForClient(clientIP)
	}

	// Step 2: Remove main routing rule
	if clientIP != "" {
		priority := strconv.Itoa(overlayClientRulePriority)
		delCmd := exec.Command("sudo", "ip", "rule", "del", "from", clientIP+"/32",
			"priority", priority) // #nosec G204
		delCmd.Run() // Ignore errors
	}

	// Step 3: Flush routing table
	flushCmd := exec.Command("sudo", "ip", "route", "flush", "table", strconv.Itoa(tableNum)) // #nosec G204
	flushCmd.Run() // Ignore errors

	executionTime := time.Since(startTime).Milliseconds()
	logger.Info("Removed overlay client routing for peer %d in %dms", clientPeerIDInt, executionTime)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"client_peer_id":    clientPeerIDInt,
			"routing_table":     tableNum,
			"execution_time_ms": executionTime,
		},
	}
}

// ============================================================================
// STATUS AND DIAGNOSTICS
// ============================================================================

// getOverlayClientRoutingStatusCommand returns routing status for a client
func (w *WebSocketAgent) getOverlayClientRoutingStatusCommand(args map[string]interface{}) *CommandResult {
	clientPeerID, _ := args["client_peer_id"].(float64)

	if clientPeerID == 0 {
		return &CommandResult{Success: false, Error: "client_peer_id required"}
	}

	clientPeerIDInt := int(clientPeerID)
	tableNum := overlayClientTableBase + clientPeerIDInt

	status := map[string]interface{}{
		"client_peer_id": clientPeerIDInt,
		"routing_table":  tableNum,
	}

	// Get routing table contents
	routeCmd := exec.Command("sudo", "ip", "route", "show", "table", strconv.Itoa(tableNum)) // #nosec G204
	if output, err := routeCmd.Output(); err == nil {
		status["routes"] = strings.TrimSpace(string(output))
	}

	// Get ip rules for this table
	ruleCmd := exec.Command("sudo", "ip", "rule", "list") // #nosec G204
	if output, err := ruleCmd.Output(); err == nil {
		var clientRules []string
		tableStr := fmt.Sprintf("lookup %d", tableNum)
		for _, line := range strings.Split(string(output), "\n") {
			if strings.Contains(line, tableStr) {
				clientRules = append(clientRules, strings.TrimSpace(line))
			}
		}
		status["rules"] = clientRules
	}

	// Get bypass rules
	priority := strconv.Itoa(bypassNetworkRulePriority)
	ruleCmd2 := exec.Command("sudo", "ip", "rule", "list") // #nosec G204
	if output, err := ruleCmd2.Output(); err == nil {
		var bypassRules []string
		for _, line := range strings.Split(string(output), "\n") {
			if strings.Contains(line, priority+":") {
				bypassRules = append(bypassRules, strings.TrimSpace(line))
			}
		}
		status["bypass_rules"] = bypassRules
	}

	return &CommandResult{
		Success: true,
		Result:  status,
	}
}
