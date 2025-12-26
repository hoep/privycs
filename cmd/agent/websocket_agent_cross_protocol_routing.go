package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// WEBSOCKET AGENT CROSS-PROTOCOL ROUTING COMMANDS
// ============================================================================
//
// This file implements cross-protocol overlay routing commands for the agent.
// It enables routing between different VPN protocols:
// - WireGuard clients → WireGuard exits
// - WireGuard clients → OpenVPN exits
// - OpenVPN clients → WireGuard exits
// - OpenVPN clients → OpenVPN exits
//
// Architecture:
//   Gateway (DB + Business Logic) → WebSocket → Agent (System Commands)
//
// Traffic Flow:
//   Client (WG/OVPN) → ip rules → VPN Exit Namespace (WG/OVPN) → Internet
//
// Command: apply_cross_protocol_routing
//   - client_id, client_protocol, client_network
//   - exit_id, exit_protocol
//   - namespace, veth_host, veth_ns, veth_subnet, tunnel_ip
//
// Compliance: CLAUDE.md - Agent uses system commands, no DB access
// ============================================================================

// applyCrossProtocolRoutingCommand applies routing for any client type to any exit type
// This is the unified routing command that handles all protocol combinations
func (w *WebSocketAgent) applyCrossProtocolRoutingCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	// Parse client information
	clientID, _ := args["client_id"].(float64)
	clientProtocol, _ := args["client_protocol"].(string)
	clientNetwork, _ := args["client_network"].(string)

	// Parse exit information
	exitID, _ := args["exit_id"].(float64)
	exitProtocol, _ := args["exit_protocol"].(string)

	// Parse namespace routing parameters
	namespace, _ := args["namespace"].(string)
	vethHost, _ := args["veth_host"].(string)
	vethNs, _ := args["veth_ns"].(string)
	tunnelIP, _ := args["tunnel_ip"].(string)
	gatewayIP, _ := args["gateway_ip"].(string)

	// Request tracking
	requestID, _ := args["request_id"].(string)

	// Validate required fields
	if clientID == 0 {
		return &CommandResult{Success: false, Error: fmt.Sprintf("client_id required (request_id: %s)", requestID)}
	}
	if clientProtocol == "" {
		return &CommandResult{Success: false, Error: fmt.Sprintf("client_protocol required (request_id: %s)", requestID)}
	}
	if clientNetwork == "" {
		return &CommandResult{Success: false, Error: fmt.Sprintf("client_network required (request_id: %s)", requestID)}
	}
	if exitID == 0 {
		return &CommandResult{Success: false, Error: fmt.Sprintf("exit_id required (request_id: %s)", requestID)}
	}
	if exitProtocol == "" {
		return &CommandResult{Success: false, Error: fmt.Sprintf("exit_protocol required (request_id: %s)", requestID)}
	}
	if namespace == "" {
		return &CommandResult{Success: false, Error: fmt.Sprintf("namespace required (request_id: %s)", requestID)}
	}

	clientIDInt := int(clientID)
	exitIDInt := int(exitID)

	logger.Info("Applying cross-protocol routing: %s client %d (%s) -> %s exit %d (ns: %s)",
		clientProtocol, clientIDInt, clientNetwork, exitProtocol, exitIDInt, namespace)

	// Extract the IP address from the client network (remove CIDR if present)
	clientIP := extractClientIPFromNetwork(clientNetwork)
	if clientIP == "" {
		return &CommandResult{Success: false, Error: fmt.Sprintf("invalid client_network format (request_id: %s)", requestID)}
	}

	// Determine the gateway IP for the namespace veth pair
	var vethGatewayIP string
	if gatewayIP != "" {
		vethGatewayIP = gatewayIP
	} else if vethNs != "" {
		// Parse veth_ns to get the namespace-side IP (gateway for routing)
		vethGatewayIP = extractIPFromVeth(vethNs)
	} else {
		// Fallback: Calculate based on exit ID for WireGuard exits
		if exitProtocol == "wireguard" {
			var err error
			vethGatewayIP, err = w.getVethGatewayIP(exitIDInt)
			if err != nil {
				return &CommandResult{Success: false, Error: fmt.Sprintf("failed to get veth gateway: %v (request_id: %s)", err, requestID)}
			}
		} else {
			// For OpenVPN exits, we need the namespace's veth IP
			vethGatewayIP = getOpenVPNNamespaceGateway(namespace, exitIDInt)
		}
	}

	// Create routing table for this client
	// Use a different table base for OpenVPN clients to avoid conflicts
	var tableNum int
	if clientProtocol == "wireguard" {
		tableNum = overlayClientTableBase + clientIDInt
	} else {
		// OpenVPN clients get tables starting at 5000 to avoid conflict with WireGuard peers
		tableNum = 5000 + clientIDInt
	}

	// Step 1: Setup routing table with route to namespace gateway
	if err := w.setupCrossProtocolRoutingTable(tableNum, vethGatewayIP, exitIDInt, exitProtocol); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to setup routing table: %v (request_id: %s)", err, requestID)}
	}

	// Step 2: Add ip rule to use the routing table for this client's traffic
	if err := w.addClientRoutingRule(clientIP, tableNum); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to add routing rule: %v (request_id: %s)", err, requestID)}
	}

	// Step 3: Ensure NAT MASQUERADE is set up in exit namespace
	if err := w.ensureCrossProtocolNATMasquerade(namespace, exitProtocol, tunnelIP); err != nil {
		logger.Warning("Failed to setup NAT MASQUERADE: %v", err)
		// Non-fatal - might already be set up
	}

	// Step 4: Add return route in namespace for client subnet
	clientSubnet := w.getClientSubnet(clientIP)
	hostSideIP := extractIPFromVeth(vethHost)
	if hostSideIP == "" {
		hostSideIP = w.namespaceToHostIP(vethGatewayIP)
	}
	if err := w.ensureNamespaceReturnRoute(namespace, clientSubnet, hostSideIP); err != nil {
		logger.Warning("Failed to setup namespace return route: %v", err)
		// Non-fatal - might already be set up
	}

	// Step 5: For OpenVPN clients, ensure the client's traffic can reach the namespace
	if clientProtocol == "openvpn" {
		if err := w.ensureOpenVPNClientRouting(clientIP, clientNetwork); err != nil {
			logger.Warning("Failed to setup OpenVPN client routing: %v", err)
		}
	}

	executionTime := time.Since(startTime).Milliseconds()
	logger.Info("Cross-protocol routing applied: %s client %d -> %s exit %d via table %d in %dms",
		clientProtocol, clientIDInt, exitProtocol, exitIDInt, tableNum, executionTime)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"request_id":        requestID,
			"client_id":         clientIDInt,
			"client_protocol":   clientProtocol,
			"client_network":    clientNetwork,
			"client_ip":         clientIP,
			"exit_id":           exitIDInt,
			"exit_protocol":     exitProtocol,
			"namespace":         namespace,
			"routing_table":     tableNum,
			"veth_gateway":      vethGatewayIP,
			"execution_time_ms": executionTime,
		},
	}
}

// extractClientIPFromNetwork extracts the IP address from a network string
// e.g., "10.8.0.2/24" -> "10.8.0.2", "10.8.0.2" -> "10.8.0.2"
func extractClientIPFromNetwork(network string) string {
	if network == "" {
		return ""
	}
	// Remove CIDR notation if present
	if idx := strings.Index(network, "/"); idx != -1 {
		return network[:idx]
	}
	// Validate it looks like an IP
	if strings.Count(network, ".") == 3 {
		return network
	}
	return ""
}

// extractIPFromVeth extracts IP address from veth specification
// e.g., "10.200.1.2/30" -> "10.200.1.2", "v1-123" -> ""
func extractIPFromVeth(veth string) string {
	if veth == "" {
		return ""
	}
	// If it's already an IP address
	if strings.Count(veth, ".") == 3 {
		// Remove CIDR if present
		if idx := strings.Index(veth, "/"); idx != -1 {
			return veth[:idx]
		}
		return veth
	}
	return ""
}

// getOpenVPNNamespaceGateway calculates the gateway IP for an OpenVPN exit namespace
func getOpenVPNNamespaceGateway(namespace string, exitID int) string {
	// OpenVPN exits use a different veth naming convention
	// Format: ovpn-v0-{exitID} for host side, ovpn-v1-{exitID} for namespace side
	// Calculate based on exit ID using similar subnet allocation as WireGuard
	_, nsIPWithMask, _, _ := CalculateVethSubnet(exitID)
	nsIP := strings.Split(nsIPWithMask, "/")[0]
	return nsIP
}

// setupCrossProtocolRoutingTable creates a routing table for cross-protocol routing
func (w *WebSocketAgent) setupCrossProtocolRoutingTable(tableNum int, gatewayIP string, exitID int, exitProtocol string) error {
	tableName := fmt.Sprintf("xproto_client_%d", tableNum)

	// Ensure routing table is defined in /etc/iproute2/rt_tables
	w.ensureRoutingTableDefined(tableNum, tableName)

	// Determine the veth device name based on exit protocol
	var vethDev string
	if exitProtocol == "wireguard" {
		vethDev = fmt.Sprintf("v0-%d", exitID)
	} else {
		// OpenVPN exits use a different naming convention
		vethDev = fmt.Sprintf("ovpn-v0-%d", exitID)
		// Check if device exists, fallback to WireGuard naming
		checkCmd := execCommand("ip", "link", "show", vethDev)
		if checkCmd.Run() != nil {
			vethDev = fmt.Sprintf("v0-%d", exitID)
		}
	}

	table := strconv.Itoa(tableNum)

	// Calculate veth subnet from gateway IP
	vethSubnet := w.calculateVethSubnet(gatewayIP)

	// Flush existing routes in the table
	flushCmd := execCommand("sudo", "ip", "route", "flush", "table", table) // #nosec G204
	_ = flushCmd.Run()

	// Add route to veth subnet
	subnetCmd := execCommand("sudo", "ip", "route", "add", vethSubnet,
		"dev", vethDev, "table", table) // #nosec G204
	if output, err := subnetCmd.CombinedOutput(); err != nil {
		logger.Warning("Failed to add veth subnet route: %v (%s)", err, string(output))
	}

	// Add default route via veth gateway
	routeCmd := execCommand("sudo", "ip", "route", "add", "default",
		"via", gatewayIP, "dev", vethDev, "table", table) // #nosec G204
	if output, err := routeCmd.CombinedOutput(); err != nil {
		// Try replace if add fails
		replaceCmd := execCommand("sudo", "ip", "route", "replace", "default",
			"via", gatewayIP, "dev", vethDev, "table", table) // #nosec G204
		if output2, err2 := replaceCmd.CombinedOutput(); err2 != nil {
			return fmt.Errorf("add route failed: %v (%s), replace also failed: %v (%s)",
				err, string(output), err2, string(output2))
		}
	}

	logger.Debug("Setup cross-protocol routing table %d: default via %s dev %s (subnet %s)",
		tableNum, gatewayIP, vethDev, vethSubnet)
	return nil
}

// ensureCrossProtocolNATMasquerade ensures MASQUERADE is set up in the exit namespace
func (w *WebSocketAgent) ensureCrossProtocolNATMasquerade(namespace, exitProtocol, tunnelIP string) error {
	// Determine the tunnel interface based on protocol
	var tunnelInterface string
	if exitProtocol == "wireguard" {
		// WireGuard: namespace is ns-{peer_name}, interface is {peer_name}
		tunnelInterface = strings.TrimPrefix(namespace, "ns-")
	} else {
		// OpenVPN: namespace is ovpn-{exit_name}, interface is typically tun0 or tap0
		tunnelInterface = "tun0"
		// Try to detect actual interface in namespace
		detectCmd := execCommand("sudo", "ip", "netns", "exec", namespace,
			"ip", "link", "show", "type", "tun") // #nosec G204
		if output, err := detectCmd.Output(); err == nil {
			// Parse output to find tun/tap interface
			for _, line := range strings.Split(string(output), "\n") {
				if strings.Contains(line, ": tun") || strings.Contains(line, ": tap") {
					parts := strings.Split(line, ":")
					if len(parts) >= 2 {
						tunnelInterface = strings.TrimSpace(strings.Split(parts[1], "@")[0])
						break
					}
				}
			}
		}
	}

	if tunnelInterface == namespace {
		return fmt.Errorf("invalid namespace format: %s", namespace)
	}

	// Check if MASQUERADE rule exists
	checkCmd := execCommand("sudo", "ip", "netns", "exec", namespace,
		"iptables", "-t", "nat", "-C", "POSTROUTING",
		"-o", tunnelInterface, "-j", "MASQUERADE") // #nosec G204
	if checkCmd.Run() == nil {
		logger.Debug("MASQUERADE rule already exists in namespace %s", namespace)
		return nil
	}

	// Add MASQUERADE rule
	addCmd := execCommand("sudo", "ip", "netns", "exec", namespace,
		"iptables", "-t", "nat", "-A", "POSTROUTING",
		"-o", tunnelInterface, "-j", "MASQUERADE") // #nosec G204
	if output, err := addCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("iptables MASQUERADE failed: %w (%s)", err, string(output))
	}

	logger.Info("Added NAT MASQUERADE in namespace %s on interface %s", namespace, tunnelInterface)
	return nil
}

// ensureOpenVPNClientRouting ensures OpenVPN client traffic can reach the namespace
// OpenVPN clients connect to the server interface, and their traffic needs routing
func (w *WebSocketAgent) ensureOpenVPNClientRouting(clientIP, clientNetwork string) error {
	// Enable IP forwarding (should already be enabled)
	sysctlCmd := execCommand("sudo", "sysctl", "-w", "net.ipv4.ip_forward=1") // #nosec G204
	_ = sysctlCmd.Run()

	// For OpenVPN clients, we might need additional iptables FORWARD rules
	// Check if FORWARD rule exists
	checkCmd := execCommand("sudo", "iptables", "-C", "FORWARD",
		"-s", clientIP, "-j", "ACCEPT") // #nosec G204
	if checkCmd.Run() == nil {
		return nil // Rule exists
	}

	// Add FORWARD accept rule for client
	addCmd := execCommand("sudo", "iptables", "-I", "FORWARD",
		"-s", clientIP, "-j", "ACCEPT") // #nosec G204
	if output, err := addCmd.CombinedOutput(); err != nil {
		logger.Warning("Failed to add FORWARD rule for OpenVPN client: %v (%s)", err, string(output))
	}

	return nil
}

// removeCrossProtocolRoutingCommand removes cross-protocol routing for a client
func (w *WebSocketAgent) removeCrossProtocolRoutingCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	clientID, _ := args["client_id"].(float64)
	clientProtocol, _ := args["client_protocol"].(string)
	clientIP, _ := args["client_ip"].(string)
	requestID, _ := args["request_id"].(string)

	if clientID == 0 {
		return &CommandResult{Success: false, Error: fmt.Sprintf("client_id required (request_id: %s)", requestID)}
	}

	clientIDInt := int(clientID)

	// Calculate table number based on protocol
	var tableNum int
	if clientProtocol == "wireguard" || clientProtocol == "" {
		tableNum = overlayClientTableBase + clientIDInt
	} else {
		tableNum = 5000 + clientIDInt
	}

	logger.Info("Removing cross-protocol routing for %s client %d", clientProtocol, clientIDInt)

	// Remove ip rules
	if clientIP != "" {
		_ = w.removeBypassRulesForClient(clientIP)

		// Remove main routing rule
		priority := strconv.Itoa(overlayClientRulePriority)
		delCmd := execCommand("sudo", "ip", "rule", "del", "from", clientIP+"/32",
			"priority", priority) // #nosec G204
		_ = delCmd.Run()

		// Remove fwmark rule
		mark := fmt.Sprintf("0x%x", tableNum)
		fwmarkPriority := strconv.Itoa(overlayClientRulePriority - 1)
		delFwmarkCmd := execCommand("sudo", "ip", "rule", "del", "fwmark", mark,
			"priority", fwmarkPriority) // #nosec G204
		_ = delFwmarkCmd.Run()

		// Remove mangle mark rule
		delMarkCmd := execCommand("sudo", "iptables", "-t", "mangle", "-D", "PREROUTING",
			"-s", clientIP, "-j", "MARK", "--set-mark", mark) // #nosec G204
		_ = delMarkCmd.Run()
	}

	// Flush routing table
	flushCmd := execCommand("sudo", "ip", "route", "flush", "table", strconv.Itoa(tableNum)) // #nosec G204
	_ = flushCmd.Run()

	executionTime := time.Since(startTime).Milliseconds()
	logger.Info("Removed cross-protocol routing for client %d in %dms", clientIDInt, executionTime)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"request_id":        requestID,
			"client_id":         clientIDInt,
			"client_protocol":   clientProtocol,
			"routing_table":     tableNum,
			"execution_time_ms": executionTime,
		},
	}
}
