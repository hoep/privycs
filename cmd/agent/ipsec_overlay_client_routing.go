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
	clientVirtualIPv6, _ := args["client_virtual_ip_ipv6"].(string)
	exitNamespace, _ := args["exit_namespace"].(string)
	exitID, _ := args["exit_id"].(float64)
	// client_interface is the strongSwan connection name (for logging/diagnostics only)
	// IPSec uses xfrm policies, not a network device, so we don't use it for routing
	vethGatewayIPArg, _ := args["veth_gateway_ip"].(string) // Cross-protocol: gateway provides this
	pinnedDNS := parsePinnedDNS(args["pushed_dns"])         // v0.8.2.1 DNS /32 pin (see setupClientRoutingTable docstring)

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
	if err := w.setupClientRoutingTable(tableNum, vethGatewayIP, exitIDInt, pinnedDNS); err != nil {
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

	// Step 6: IPv6 default route + namespace MASQUERADE — UNCONDITIONAL.
	// The v4 and v6 default routes in this table MUST point to the same exit
	// at all times. If we only update v4 here (because the gateway didn't
	// pass a v6 VIP), a stale v6-default from a previous re-route survives
	// and v4/v6 traffic leaves through different namespaces — the client
	// sees asymmetric public IPs and apps that pin v4↔v6 (Cloudflare bot
	// fight, banking, captcha) break. Observed 2026-05-06 with Client-
	// Android-Shielded: v4 → MV-101, v6 → MV-102 → "no internet".
	// Match the WG/OpenVPN setup pattern (websocket_agent_overlay_client_
	// routing.go:139) which already does this unconditionally.
	if err := w.setupClientRoutingTableIPv6(tableNum, vethGatewayIP, exitIDInt); err != nil {
		logger.Warning("Failed to setup IPv6 routing table %d: %v (non-fatal)", tableNum, err)
	}
	if err := w.ensureNATMasqueradeIPv6(exitIDInt, fullNamespace, "wireguard"); err != nil {
		logger.Warning("Failed to setup IPv6 NAT MASQUERADE: %v", err)
	}

	// Step 6b: VIP-specific IPv6 plumbing — only when strongSwan actually
	// assigned a v6 VIP to this client. Without a VIP, source-based rule
	// and VIP-subnet MASQ have nothing to bind to.
	if clientVirtualIPv6 != "" {
		logger.Info("Setting up IPv6 source rule + VIP MASQ for VIP %s (table %d)", clientVirtualIPv6, tableNum)
		if err := w.addClientRoutingRuleIPv6(clientVirtualIPv6, tableNum); err != nil {
			logger.Warning("Failed to add IPv6 routing rule: %v", err)
		}
		if err := w.ensureVIPSubnetMasqueradeIPv6(clientVirtualIPv6); err != nil {
			logger.Warning("Failed to setup IPv6 VIP subnet MASQUERADE: %v", err)
		}
	}

	// Step 7: Verify v4 and v6 defaults in this table point to the same dev.
	// Detects future drift if any other code path forgets to keep them paired.
	w.assertOverlayDefaultsAligned(tableNum)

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
	clientVirtualIPv6, _ := args["client_virtual_ip_ipv6"].(string)

	if connectionID == 0 {
		return &CommandResult{Success: false, Error: "connection_id required"}
	}

	connectionIDInt := int(connectionID)
	tableNum := ipsecOverlayClientTableBase + connectionIDInt
	fwmarkHex := fmt.Sprintf("0x%x", tableNum)

	logger.Info("Removing IPSec overlay client routing for connection %d (vip=%s, vip6=%s)", connectionIDInt, clientVirtualIP, clientVirtualIPv6)

	// Step 1: Remove bypass rules if we have the client IP
	if clientVirtualIP != "" {
		_ = w.removeBypassRulesForClient(clientVirtualIP)
	}

	// Step 2: Remove fwmark ip rule (always, doesn't need VIP)
	fwmarkPriority := strconv.Itoa(overlayClientRulePriority - 1)
	delFwmark := execCommand("ip", "rule", "del", "fwmark", fwmarkHex,
		"priority", fwmarkPriority) // #nosec G204
	_ = delFwmark.Run()

	// Step 3: Remove source-based ip rule
	if clientVirtualIP != "" {
		priority := strconv.Itoa(overlayClientRulePriority)
		delRule := execCommand("ip", "rule", "del", "from", clientVirtualIP+"/32",
			"priority", priority) // #nosec G204
		_ = delRule.Run()
	} else {
		// VIP unknown: scan ip rules for any that reference our table and remove them
		w.removeIPRulesForTable(tableNum)
	}

	// Step 4: Remove ALL mangle PREROUTING mark rules for this table.
	// Uses mark-based scan so it works even when VIP is unknown or when
	// multiple VIPs were assigned over time (VIP alternation).
	w.removeAllMarkRulesForMark(fwmarkHex)

	// Step 5: Flush routing table (both IPv4 and IPv6)
	flushCmd := execCommand("ip", "route", "flush", "table", strconv.Itoa(tableNum)) // #nosec G204
	_ = flushCmd.Run()
	flushCmd6 := execCommand("ip", "-6", "route", "flush", "table", strconv.Itoa(tableNum)) // #nosec G204
	_ = flushCmd6.Run()

	// Step 6: Remove IPv6 routing rules
	delFwmark6 := execCommand("ip", "-6", "rule", "del", "fwmark", fwmarkHex,
		"priority", fwmarkPriority) // #nosec G204
	_ = delFwmark6.Run()

	if clientVirtualIPv6 != "" {
		priority6 := strconv.Itoa(overlayClientRulePriority)
		delRule6 := execCommand("ip", "-6", "rule", "del", "from", clientVirtualIPv6+"/128",
			"priority", priority6) // #nosec G204
		_ = delRule6.Run()
	} else {
		// Scan and remove IPv6 rules for this table
		w.removeIPv6RulesForTable(tableNum)
	}

	// Step 7: Remove IPv6 MARK rules from ip6tables
	w.removeAllMarkRulesForMarkIPv6(fwmarkHex)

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

// removeAllMarkRulesForMark removes ALL iptables mangle PREROUTING rules that set
// the given mark value, regardless of source IP. This ensures complete cleanup
// even when VIP changed multiple times (e.g., .2 -> .3 -> .5).
func (w *WebSocketAgent) removeAllMarkRulesForMark(mark string) {
	// Remove IPv4 MARK rules
	listCmd := execCommand("iptables", "-t", "mangle", "-S", "PREROUTING") // #nosec G204
	output, err := listCmd.Output()
	if err == nil {
		w.removeMarkRulesFromOutput(string(output), mark, "iptables")
	}

	// Remove IPv6 MARK rules — required for IPv6-only IPSec overlay clients
	listCmd6 := execCommand("ip6tables", "-t", "mangle", "-S", "PREROUTING") // #nosec G204
	output6, err6 := listCmd6.Output()
	if err6 == nil {
		w.removeMarkRulesFromOutput(string(output6), mark, "ip6tables")
	}
}

// removeMarkRulesFromOutput parses iptables/ip6tables -S output and removes matching MARK rules
func (w *WebSocketAgent) removeMarkRulesFromOutput(output, mark, iptablesCmd string) {
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if !strings.Contains(line, mark) || !strings.Contains(line, "MARK") {
			continue
		}
		// Extract source IP
		parts := strings.Fields(line)
		for i, p := range parts {
			if p == "-s" && i+1 < len(parts) {
				srcIP := parts[i+1]
				delCmd := execCommand(iptablesCmd, "-t", "mangle", "-D", "PREROUTING",
					"-s", srcIP, "-j", "MARK", "--set-mark", mark) // #nosec G204
				if delCmd.Run() == nil {
					logger.Debug("Removed %s MARK rule: -s %s --set-mark %s", iptablesCmd, srcIP, mark)
				}
				break
			}
		}
	}
}

// removeIPRulesForTable removes all source-based ip rules that reference the
// given routing table. Used when clientVirtualIP is unknown.
func (w *WebSocketAgent) removeIPRulesForTable(tableNum int) {
	tableName := fmt.Sprintf("overlay_client_%d", tableNum)
	tableStr := strconv.Itoa(tableNum)

	listCmd := execCommand("ip", "rule", "list") // #nosec G204
	output, err := listCmd.Output()
	if err != nil {
		return
	}

	for _, line := range strings.Split(string(output), "\n") {
		line = strings.TrimSpace(line)
		if !strings.Contains(line, tableName) && !strings.Contains(line, "lookup "+tableStr) {
			continue
		}
		// Parse "PRIORITY: from X.X.X.X/32 lookup TABLE"
		// Extract the "from" IP
		parts := strings.Fields(line)
		for i, p := range parts {
			if p == "from" && i+1 < len(parts) {
				fromIP := parts[i+1]
				if fromIP == "all" {
					continue // fwmark rule, handled separately
				}
				priority := strconv.Itoa(overlayClientRulePriority)
				delCmd := execCommand("ip", "rule", "del", "from", fromIP,
					"priority", priority) // #nosec G204
				if delCmd.Run() == nil {
					logger.Debug("Removed stale ip rule: from %s lookup %s", fromIP, tableName)
				}
				break
			}
		}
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
//   - client_virtual_ip (string): Client VIP for ip rule matching (IPv4)
//   - networks ([]string): CIDR networks to bypass VPN
//
// Optional args:
//   - client_virtual_ip_ipv6 (string): Client IPv6 VIP. Required so that
//     IPv6 bypass networks can match an ip rule source of the correct
//     family — a v4 source + v6 destination is silently dropped by
//     addBypassNetworkRule (same bug class that was fixed for WireGuard
//     and OpenVPN shielded clients in v0.8.1.136).
//
// Contract (mirrors updateOverlayClientBypassNetworksCommand in
// websocket_agent_overlay_client_routing.go): the command succeeds ONLY when
// every network the gateway asked for has an ip rule in the kernel and no stale
// rule was left behind. An IPv6 network requested for a connection with no IPv6
// VIP is NOT applicable and is therefore reported as a failure — it used to be
// dropped with a Debug line while the gateway was told the bypass was in place.
func (w *WebSocketAgent) updateIPSecBypassNetworksCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	connectionID, _ := args["connection_id"].(float64)
	clientVirtualIP, _ := args["client_virtual_ip"].(string)
	clientVirtualIPv6, _ := args["client_virtual_ip_ipv6"].(string)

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

	logger.Info("Updating IPSec bypass networks: connection=%d, ip=%s, ipv6=%s, networks=%d",
		connectionIDInt, clientVirtualIP, clientVirtualIPv6, len(networks))

	// Remove existing bypass rules for this client (both families). A stale rule
	// that could not be deleted keeps bypassing a network the operator has since
	// switched off, so its removal failure is reported, never swallowed.
	preErrs := w.removeStaleBypassRules(clientVirtualIP, clientVirtualIPv6)

	// Ensure bypass routing table exists. Without it the priority-500 rules look
	// up a table that has no routes, so every requested bypass network dead-ends.
	// That only matters when networks were actually requested — clearing the
	// bypass list needs no table.
	if err := w.ensureBypassRoutingTable(); err != nil {
		logger.Error("IPSec bypass: routing table %d could not be ensured: %v", bypassRoutingTable, err)
		if len(networks) > 0 {
			preErrs = append(preErrs,
				fmt.Sprintf("bypass routing table %d not ensured: %v", bypassRoutingTable, err))
		}
	}

	// Add bypass rules for each network, dispatching IPv6 networks through
	// the v6 source and IPv4 networks through the v4 source. An IPv6 network
	// requested for a connection with no IPv6 VIP CANNOT be installed — from
	// the operator's point of view that is identical to a failed rule (traffic
	// the gateway believes is bypassed still leaves through the exit), so it is
	// reported instead of skipped.
	rep := newBypassApplyReport()
	for _, network := range networks {
		srcIP := clientVirtualIP
		if strings.Contains(network, ":") {
			if clientVirtualIPv6 == "" {
				rep.markFailed(network,
					"connection has no IPv6 VIP (client_virtual_ip_ipv6 empty) - no ip rule installed")
				continue
			}
			srcIP = clientVirtualIPv6
		}
		if err := w.addBypassNetworkRule(srcIP, network, tableNum); err != nil {
			rep.markFailed(network, err.Error())
		} else {
			rep.markApplied(network)
		}
	}

	executionTime := time.Since(startTime).Milliseconds()
	errMsg := bypassFailureError(len(networks), rep, preErrs)
	if errMsg != "" {
		// Error, not Warning: this is the line that has to be visible the next
		// time someone asks why an IPSec client "lost" its bypass networks.
		logger.Error("update_ipsec_bypass_networks FAILED: connection=%d vip=%s vip6=%s: %s",
			connectionIDInt, clientVirtualIP, clientVirtualIPv6, errMsg)
	} else {
		logger.Info("Updated IPSec bypass networks: connection=%d, networks=%d/%d in %dms",
			connectionIDInt, len(rep.applied), len(networks), executionTime)
	}

	return &CommandResult{
		Success: errMsg == "",
		// Without this the gateway's SendCommandAndWait turns a failure into
		// "agent command failed without error message".
		Error: errMsg,
		Result: map[string]interface{}{
			"connection_id":          connectionIDInt,
			"client_virtual_ip":      clientVirtualIP,
			"client_virtual_ip_ipv6": clientVirtualIPv6,
			"bypass_networks":        rep.applied,
			"failed_networks":        rep.failed,
			"failure_reasons":        rep.reasons,
			"stale_rule_errors":      preErrs,
			"network_count":          len(rep.applied),
			"requested_count":        len(networks),
			"execution_time_ms":      executionTime,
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
