package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// IPSEC OVERLAY CLIENT ROUTING COMMANDS
// ============================================================================
//
// Implements policy-based routing for IPSec/IKEv2 client connections through
// overlay exit namespaces. Reuses the protocol-agnostic routing primitives
// from websocket_agent_overlay_client_routing.go.
//
// Architecture:
//   Frontend -> Gateway (API/DB) -> WebSocket -> Agent (System Commands)
//
// Traffic Flow:
//   IPSec Client -> strongSwan -> ip rules -> VPN Exit Namespace -> Internet
//
// Table numbering: 300 + connection_id (avoids collision with WG base 100, OVPN base 10100)
// ============================================================================

const (
	// Base routing table number for IPSec overlay clients
	// Each IPSec connection gets table: ipsecOverlayClientTableBase + connectionID
	ipsecOverlayClientTableBase = 300
)

// ============================================================================
// SETUP IPSEC CLIENT ROUTING
// ============================================================================

// setupIPSecOverlayClientRoutingCommand sets up policy-based routing for an
// IPSec client connection through a VPN exit namespace.
//
// Required args:
//   - connection_id (float64): IPSec connection ID
//   - client_virtual_ip (string): Virtual IP assigned to the client by strongSwan
//   - exit_namespace (string): Target exit namespace name (without ns-ipsec- prefix)
//   - exit_id (float64): IPSec overlay exit ID
//
// Optional args:
//   - client_interface (string): Interface name for host route setup
//   - veth_gateway_ip (string): Pre-calculated veth gateway IP for cross-protocol routing
//     (e.g., when IPSec client routes through a WireGuard or OpenVPN exit namespace)
func (w *WebSocketAgent) setupIPSecOverlayClientRoutingCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	connectionID, _ := args["connection_id"].(float64)
	clientVirtualIP, _ := args["client_virtual_ip"].(string)
	exitNamespace, _ := args["exit_namespace"].(string)
	exitID, _ := args["exit_id"].(float64)
	clientInterface, _ := args["client_interface"].(string)
	vethGatewayIPArg, _ := args["veth_gateway_ip"].(string) // Cross-protocol: gateway provides this

	if connectionID == 0 {
		return &CommandResult{Success: false, Error: "connection_id required"}
	}
	if clientVirtualIP == "" {
		return &CommandResult{Success: false, Error: "client_virtual_ip required"}
	}
	if exitNamespace == "" {
		return &CommandResult{Success: false, Error: "exit_namespace required"}
	}
	if exitID == 0 {
		return &CommandResult{Success: false, Error: "exit_id required"}
	}

	connectionIDInt := int(connectionID)
	exitIDInt := int(exitID)

	// For cross-protocol routing (e.g., IPSec client -> WireGuard exit), the gateway
	// sends the full namespace name directly (e.g., "ns-DE-FRA-MV-403").
	// For same-protocol (IPSec -> IPSec), we build it with the IPSec prefix.
	fullNamespace := exitNamespace
	if vethGatewayIPArg == "" {
		// Same-protocol: build ns-ipsec-<exitName>
		fullNamespace = IPSecNamespacePrefix + exitNamespace
	}

	logger.Info("Setting up IPSec overlay client routing: connection=%d (vip=%s) -> %s (exit=%d)",
		connectionIDInt, clientVirtualIP, fullNamespace, exitIDInt)

	// Step 1: Get veth gateway IP
	// If veth_gateway_ip was provided (cross-protocol case), use it directly.
	// Otherwise, look up from IPSec namespace manager.
	vethGatewayIP := vethGatewayIPArg
	if vethGatewayIP == "" {
		var err error
		vethGatewayIP, err = w.getVethGatewayIPForIPSecExit(exitNamespace, exitIDInt)
		if err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("failed to get veth gateway IP for IPSec exit: %v", err)}
		}
	} else {
		logger.Info("Using pre-calculated veth gateway IP %s (cross-protocol routing)", vethGatewayIP)
	}

	// Step 2: Create routing table for this IPSec client
	tableNum := ipsecOverlayClientTableBase + connectionIDInt
	if err := w.setupClientRoutingTable(tableNum, vethGatewayIP, exitIDInt); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to setup routing table: %v", err)}
	}

	// Step 3: Add ip rules to route this client's traffic through the table
	if err := w.addClientRoutingRule(clientVirtualIP, tableNum); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to add routing rule: %v", err)}
	}

	// Step 4: Ensure NAT MASQUERADE in exit namespace
	if err := w.ensureNATMasquerade(exitIDInt, fullNamespace); err != nil {
		logger.Warning("Failed to setup NAT MASQUERADE for IPSec exit: %v", err)
	}

	// Step 5: Add return route in namespace for client subnet
	clientSubnet := w.getClientSubnet(clientVirtualIP)
	if err := w.ensureNamespaceReturnRoute(fullNamespace, clientSubnet, vethGatewayIP); err != nil {
		logger.Warning("Failed to setup namespace return route: %v", err)
	}

	// Step 5b: Ensure MASQUERADE for client VIP subnet on ALL interfaces.
	// Bypass traffic (split tunneling) routes through non-overlay interfaces
	// (eth1, wgRouter1, wgMobile1, etc.) where the destination device doesn't
	// know how to route back to the IPSec VIP pool. MASQUERADE rewrites the
	// source to the server's IP on the outgoing interface.
	if err := w.ensureVIPSubnetMasquerade(clientSubnet); err != nil {
		logger.Warning("Failed to setup VIP subnet MASQUERADE: %v", err)
	}

	// Step 6: Ensure host route for client via interface (if provided)
	if clientInterface != "" {
		if err := w.ensureHostRouteForClient(clientInterface, clientSubnet); err != nil {
			logger.Warning("Failed to setup host route for IPSec client: %v", err)
		}
	}

	executionTime := time.Since(startTime).Milliseconds()
	logger.Info("IPSec overlay client routing setup complete: connection=%d -> %s via table %d in %dms",
		connectionIDInt, fullNamespace, tableNum, executionTime)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"connection_id":     connectionIDInt,
			"exit_id":           exitIDInt,
			"exit_namespace":    fullNamespace,
			"client_virtual_ip": clientVirtualIP,
			"routing_table":     tableNum,
			"veth_gateway":      vethGatewayIP,
			"execution_time_ms": executionTime,
		},
	}
}

// ============================================================================
// REMOVE IPSEC CLIENT ROUTING
// ============================================================================

// removeIPSecOverlayClientRoutingCommand removes routing rules for an IPSec connection.
//
// Required args:
//   - connection_id (float64): IPSec connection ID
//
// Optional args:
//   - client_virtual_ip (string): Client VIP (for precise rule removal)
func (w *WebSocketAgent) removeIPSecOverlayClientRoutingCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	connectionID, _ := args["connection_id"].(float64)
	clientVirtualIP, _ := args["client_virtual_ip"].(string)

	if connectionID == 0 {
		return &CommandResult{Success: false, Error: "connection_id required"}
	}

	connectionIDInt := int(connectionID)
	tableNum := ipsecOverlayClientTableBase + connectionIDInt

	logger.Info("Removing IPSec overlay client routing for connection %d", connectionIDInt)

	// Step 1: Remove bypass rules if we have the client IP
	if clientVirtualIP != "" {
		_ = w.removeBypassRulesForClient(clientVirtualIP)
	}

	// Step 2: Remove fwmark ip rule
	if clientVirtualIP != "" {
		fwmarkPriority := strconv.Itoa(overlayClientRulePriority - 1)
		fwmarkHex := fmt.Sprintf("0x%x", tableNum)
		delFwmark := execCommand("ip", "rule", "del", "fwmark", fwmarkHex,
			"priority", fwmarkPriority) // #nosec G204
		_ = delFwmark.Run()
	}

	// Step 3: Remove source-based ip rule
	if clientVirtualIP != "" {
		priority := strconv.Itoa(overlayClientRulePriority)
		delRule := execCommand("ip", "rule", "del", "from", clientVirtualIP+"/32",
			"priority", priority) // #nosec G204
		_ = delRule.Run()
	}

	// Step 4: Remove mangle PREROUTING mark rule
	if clientVirtualIP != "" {
		fwmarkHex := fmt.Sprintf("0x%x", tableNum)
		delMangle := execCommand("iptables", "-t", "mangle", "-D", "PREROUTING",
			"-s", clientVirtualIP, "-j", "MARK", "--set-mark", fwmarkHex) // #nosec G204
		_ = delMangle.Run()
	}

	// Step 5: Flush routing table
	flushCmd := execCommand("ip", "route", "flush", "table", strconv.Itoa(tableNum)) // #nosec G204
	_ = flushCmd.Run()

	executionTime := time.Since(startTime).Milliseconds()
	logger.Info("Removed IPSec overlay client routing for connection %d in %dms", connectionIDInt, executionTime)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"connection_id":     connectionIDInt,
			"routing_table":     tableNum,
			"execution_time_ms": executionTime,
		},
	}
}

// ============================================================================
// BYPASS NETWORKS (SPLIT TUNNELING)
// ============================================================================

// updateIPSecBypassNetworksCommand configures bypass networks for split tunneling
// on an IPSec connection. Bypass networks go directly to the internet, not through
// the VPN exit.
//
// Required args:
//   - connection_id (float64): IPSec connection ID
//   - client_virtual_ip (string): Client VIP for ip rule matching
//   - networks ([]string): CIDR networks to bypass VPN
func (w *WebSocketAgent) updateIPSecBypassNetworksCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	connectionID, _ := args["connection_id"].(float64)
	clientVirtualIP, _ := args["client_virtual_ip"].(string)

	// Parse networks array
	networksRaw, _ := args["networks"].([]interface{})
	var networks []string
	for _, n := range networksRaw {
		if network, ok := n.(string); ok {
			networks = append(networks, network)
		}
	}

	if connectionID == 0 {
		return &CommandResult{Success: false, Error: "connection_id required"}
	}
	if clientVirtualIP == "" {
		return &CommandResult{Success: false, Error: "client_virtual_ip required"}
	}

	connectionIDInt := int(connectionID)
	tableNum := ipsecOverlayClientTableBase + connectionIDInt

	logger.Info("Updating IPSec bypass networks: connection=%d, ip=%s, networks=%d",
		connectionIDInt, clientVirtualIP, len(networks))

	// Remove existing bypass rules for this client
	if err := w.removeBypassRulesForClient(clientVirtualIP); err != nil {
		logger.Warning("Failed to remove existing bypass rules for %s: %v", clientVirtualIP, err)
	}

	// Ensure bypass routing table exists
	if err := w.ensureBypassRoutingTable(); err != nil {
		logger.Warning("Failed to ensure bypass routing table: %v", err)
	}

	// Add bypass rules for each network
	addedNetworks := []string{}
	failedNetworks := []string{}
	for _, network := range networks {
		if err := w.addBypassNetworkRule(clientVirtualIP, network, tableNum); err != nil {
			logger.Warning("Failed to add IPSec bypass rule for %s: %v", network, err)
			failedNetworks = append(failedNetworks, network)
		} else {
			addedNetworks = append(addedNetworks, network)
		}
	}

	executionTime := time.Since(startTime).Milliseconds()
	logger.Info("Updated IPSec bypass networks: connection=%d, networks=%d/%d in %dms",
		connectionIDInt, len(addedNetworks), len(networks), executionTime)

	return &CommandResult{
		Success: len(failedNetworks) == 0,
		Result: map[string]interface{}{
			"connection_id":     connectionIDInt,
			"client_virtual_ip": clientVirtualIP,
			"bypass_networks":   addedNetworks,
			"failed_networks":   failedNetworks,
			"network_count":     len(addedNetworks),
			"execution_time_ms": executionTime,
		},
	}
}

// ============================================================================
// STATUS AND DIAGNOSTICS
// ============================================================================

// getIPSecOverlayClientRoutingStatusCommand returns routing status for an IPSec connection.
//
// Required args:
//   - connection_id (float64): IPSec connection ID
func (w *WebSocketAgent) getIPSecOverlayClientRoutingStatusCommand(args map[string]interface{}) *CommandResult {
	connectionID, _ := args["connection_id"].(float64)

	if connectionID == 0 {
		return &CommandResult{Success: false, Error: "connection_id required"}
	}

	connectionIDInt := int(connectionID)
	tableNum := ipsecOverlayClientTableBase + connectionIDInt

	status := map[string]interface{}{
		"connection_id": connectionIDInt,
		"routing_table": tableNum,
		"protocol":      "ipsec",
	}

	// Get routing table contents
	routeCmd := execCommand("ip", "route", "show", "table", strconv.Itoa(tableNum)) // #nosec G204
	if output, err := routeCmd.Output(); err == nil {
		routeStr := strings.TrimSpace(string(output))
		status["routes"] = routeStr
		status["has_routes"] = routeStr != ""
	} else {
		status["routes"] = ""
		status["has_routes"] = false
	}

	// Get ip rules for this table
	ruleCmd := execCommand("ip", "rule", "list") // #nosec G204
	if output, err := ruleCmd.Output(); err == nil {
		var clientRules []string
		tableStr := fmt.Sprintf("lookup %d", tableNum)
		for _, line := range strings.Split(string(output), "\n") {
			if strings.Contains(line, tableStr) {
				clientRules = append(clientRules, strings.TrimSpace(line))
			}
		}
		status["rules"] = clientRules
		status["has_rules"] = len(clientRules) > 0
	}

	// Get bypass rules (priority 500)
	priority := strconv.Itoa(bypassNetworkRulePriority)
	ruleCmd2 := execCommand("ip", "rule", "list") // #nosec G204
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

// ============================================================================
// IPSEC-SPECIFIC HELPERS
// ============================================================================

// getVethGatewayIPForIPSecExit returns the namespace-side veth IP for an IPSec
// exit namespace. This is the gateway IP that client traffic should be routed to.
//
// Unlike getVethGatewayIP (which uses overlayState for WireGuard exits), this
// function queries the IPSec namespace manager and falls back to the actual
// veth interface IP on the system.
func (w *WebSocketAgent) getVethGatewayIPForIPSecExit(exitName string, exitID int) (string, error) {
	manager := NewIPSecNamespaceManager()

	// Step 1: Try to get from IPSec namespace manager
	info, err := manager.GetNamespaceInfo(exitName, exitID)
	if err == nil && info != nil && info.NamespaceIP != "" {
		// NamespaceIP is already the namespace-side IP (the .2 address)
		nsIP := info.NamespaceIP
		// Remove CIDR suffix if present
		if idx := strings.Index(nsIP, "/"); idx != -1 {
			nsIP = nsIP[:idx]
		}
		logger.Debug("getVethGatewayIPForIPSecExit: Using namespace manager IP %s for exit %s (ID %d)", nsIP, exitName, exitID)
		return nsIP, nil
	}

	// Step 2: Try to read from actual veth interface
	vethHost := fmt.Sprintf("%s%d", IPSecVethHostPrefix, exitID)
	cmd := execCommand("ip", "addr", "show", vethHost) // #nosec G204
	output, err := cmd.Output()
	if err == nil {
		for _, line := range strings.Split(string(output), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "inet ") {
				parts := strings.Fields(line)
				if len(parts) >= 2 {
					ip := parts[1]
					if idx := strings.Index(ip, "/"); idx != -1 {
						ip = ip[:idx]
					}
					// Convert host-side to namespace-side (add 1 to last octet)
					logger.Debug("getVethGatewayIPForIPSecExit: Using system veth IP for exit %s", exitName)
					return w.hostToNamespaceIP(ip), nil
				}
			}
		}
	}

	// Step 3: Calculate from IP pool formula (last resort)
	logger.Warning("getVethGatewayIPForIPSecExit: Falling back to calculation for exit %s (ID %d)", exitName, exitID)
	thirdOctet := exitID / 256
	fourthBase := (exitID % 256) * 4
	nsIP := fmt.Sprintf("%s.%d.%d", IPSecVethPoolBase, thirdOctet, fourthBase+2)
	return nsIP, nil
}
