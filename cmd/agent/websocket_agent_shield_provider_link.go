package main

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// WEBSOCKET AGENT SHIELD-PROVIDER LINK COMMANDS
// ============================================================================
//
// This file implements UNIVERSAL commands for linking Shield interfaces
// (WireGuard OR OpenVPN) to existing VPN Provider tunnels (WireGuard OR OpenVPN).
//
// Supported Combinations:
// - WireGuard Shield -> WireGuard Provider
// - WireGuard Shield -> OpenVPN Provider
// - OpenVPN Shield -> WireGuard Provider
// - OpenVPN Shield -> OpenVPN Provider
//
// Architecture:
//   Gateway (DB + Business Logic) -> WebSocket -> Agent (System Commands)
//
// Traffic Flow after linking:
//   Shield Client -> ip rule -> Provider Namespace -> VPN Tunnel -> Internet
//
// Commands:
// - shield_provider_link_activate: Create routing rules for link
// - shield_provider_link_deactivate: Remove routing rules
//
// Compliance: CLAUDE.md - Agent executes system commands, no DB access

// ShieldProviderLinkParams contains all parameters for link activation
// Protocol-agnostic: works for WG->WG, WG->OVPN, OVPN->WG, OVPN->OVPN
type ShieldProviderLinkParams struct {
	LinkID              int
	RequestID           string

	// Shield (Client) Interface
	ShieldInterfaceID   int
	ShieldInterfaceType string // "wireguard" or "openvpn"
	ShieldInterfaceName string
	ShieldClientSubnet  string // e.g., "10.100.113.0/24" or "10.8.0.0/24"

	// Provider (Exit) Tunnel
	ProviderType        string // "wireguard" or "openvpn"
	ProviderNamespace   string // ns-{name} (WG) or ns-ovpn-{name} (OVPN)
	ProviderVethHost    string // v0-{id} (WG) or v0-ovpn-{id} (OVPN)
	ProviderVethNs      string
	ProviderVethHostIP  string // 10.200.x.x (WG) or 10.201.x.x (OVPN)
	ProviderVethNsIP    string
	ProviderTunnelDev   string // "wg0" (WG) or "tun0" (OVPN)

	// Routing
	RoutingTableBase int
	RoutingPriority  int
}

// shieldProviderLinkActivateCommand creates routing infrastructure for shield-provider link
// Works for all 4 protocol combinations
func (w *WebSocketAgent) shieldProviderLinkActivateCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	// Parse parameters
	params, err := parseShieldProviderLinkParams(args)
	if err != nil {
		return &CommandResult{Success: false, Error: err.Error()}
	}

	logger.Info("Activating shield-provider link %d: %s shield -> %s provider (ns: %s)",
		params.LinkID, params.ShieldInterfaceType, params.ProviderType, params.ProviderNamespace)

	// Step 1: Verify provider namespace exists
	if !w.shieldNamespaceExists(params.ProviderNamespace) {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("provider namespace %s not found", params.ProviderNamespace),
		}
	}

	routingRules := 0
	natRules := 0
	returnRoutes := 0

	// Step 2: Create routing table for shield subnet traffic
	if err := w.addShieldRoutingTable(params); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("routing table failed: %v", err)}
	}
	routingRules++

	// Step 3: Add ip rule for shield client subnet
	if err := w.addShieldIPRule(params); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("ip rule failed: %v", err)}
	}
	routingRules++

	// Step 4: Add NAT MASQUERADE in provider namespace
	if err := w.addShieldNATMasquerade(params); err != nil {
		logger.Warning("NAT MASQUERADE warning: %v", err)
	} else {
		natRules++
	}

	// Step 5: Add return route in provider namespace
	if err := w.addShieldReturnRoute(params); err != nil {
		logger.Warning("Return route warning: %v", err)
	} else {
		returnRoutes++
	}

	executionTime := time.Since(startTime).Milliseconds()

	logger.Info("Shield-provider link %d activated in %dms (rules: %d, nat: %d, routes: %d)",
		params.LinkID, executionTime, routingRules, natRules, returnRoutes)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"link_id":               params.LinkID,
			"request_id":            params.RequestID,
			"status":                "active",
			"shield_interface_type": params.ShieldInterfaceType,
			"provider_type":         params.ProviderType,
			"routing_rules_created": routingRules,
			"nat_rules_created":     natRules,
			"return_routes_created": returnRoutes,
			"execution_time_ms":     executionTime,
		},
	}
}

// shieldProviderLinkDeactivateCommand removes routing infrastructure for shield-provider link
func (w *WebSocketAgent) shieldProviderLinkDeactivateCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	// Parse required parameters
	linkID, _ := args["link_id"].(float64)
	requestID, _ := args["request_id"].(string)
	shieldClientSubnet, _ := args["shield_client_subnet"].(string)
	providerNamespace, _ := args["provider_namespace"].(string)
	providerTunnelDevice, _ := args["provider_tunnel_device"].(string)
	routingTableBase, _ := args["routing_table_base"].(float64)

	if shieldClientSubnet == "" || providerNamespace == "" {
		return &CommandResult{Success: false, Error: "shield_client_subnet and provider_namespace required"}
	}

	tableNum := int(routingTableBase)
	if tableNum == 0 {
		tableNum = 6000
	}

	logger.Info("Deactivating shield-provider link %d: removing routing for %s via %s",
		int(linkID), shieldClientSubnet, providerNamespace)

	rulesRemoved := 0
	natRemoved := 0
	routesRemoved := 0

	// Step 1: Remove ip rule for shield client subnet
	if err := w.removeShieldIPRule(shieldClientSubnet, tableNum); err != nil {
		logger.Warning("Failed to remove ip rule: %v", err)
	} else {
		rulesRemoved++
	}

	// Step 2: Flush routing table
	if err := w.flushShieldRoutingTable(tableNum); err != nil {
		logger.Warning("Failed to flush routing table: %v", err)
	} else {
		rulesRemoved++
	}

	// Step 3: Remove NAT MASQUERADE in provider namespace
	if providerTunnelDevice != "" {
		if err := w.removeShieldNATMasquerade(providerNamespace, shieldClientSubnet, providerTunnelDevice); err != nil {
			logger.Warning("Failed to remove NAT rule: %v", err)
		} else {
			natRemoved++
		}
	}

	// Step 4: Remove return route in provider namespace
	if err := w.removeShieldReturnRoute(providerNamespace, shieldClientSubnet); err != nil {
		logger.Warning("Failed to remove return route: %v", err)
	} else {
		routesRemoved++
	}

	executionTime := time.Since(startTime).Milliseconds()

	logger.Info("Shield-provider link %d deactivated in %dms (rules: %d, nat: %d, routes: %d)",
		int(linkID), executionTime, rulesRemoved, natRemoved, routesRemoved)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"link_id":             int(linkID),
			"request_id":          requestID,
			"status":              "inactive",
			"rules_removed":       rulesRemoved,
			"nat_removed":         natRemoved,
			"routes_removed":      routesRemoved,
			"execution_time_ms":   executionTime,
		},
	}
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

func parseShieldProviderLinkParams(args map[string]interface{}) (*ShieldProviderLinkParams, error) {
	params := &ShieldProviderLinkParams{}

	// Link identification
	if v, ok := args["link_id"].(float64); ok {
		params.LinkID = int(v)
	}
	params.RequestID, _ = args["request_id"].(string)

	// Shield interface
	if v, ok := args["shield_interface_id"].(float64); ok {
		params.ShieldInterfaceID = int(v)
	}
	params.ShieldInterfaceType, _ = args["shield_interface_type"].(string)
	params.ShieldInterfaceName, _ = args["shield_interface_name"].(string)
	params.ShieldClientSubnet, _ = args["shield_client_subnet"].(string)

	// Provider
	params.ProviderType, _ = args["provider_type"].(string)
	params.ProviderNamespace, _ = args["provider_namespace"].(string)
	params.ProviderVethHost, _ = args["provider_veth_host"].(string)
	params.ProviderVethNs, _ = args["provider_veth_ns"].(string)
	params.ProviderVethHostIP, _ = args["provider_veth_host_ip"].(string)
	params.ProviderVethNsIP, _ = args["provider_veth_ns_ip"].(string)
	params.ProviderTunnelDev, _ = args["provider_tunnel_device"].(string)

	// Routing
	if v, ok := args["routing_table_base"].(float64); ok {
		params.RoutingTableBase = int(v)
	}
	if params.RoutingTableBase == 0 {
		params.RoutingTableBase = 6000
	}
	if v, ok := args["routing_priority"].(float64); ok {
		params.RoutingPriority = int(v)
	}
	if params.RoutingPriority == 0 {
		params.RoutingPriority = 100
	}

	// Validation
	if params.ShieldClientSubnet == "" {
		return nil, fmt.Errorf("shield_client_subnet required")
	}
	if params.ProviderNamespace == "" {
		return nil, fmt.Errorf("provider_namespace required")
	}
	if params.ProviderVethHostIP == "" {
		return nil, fmt.Errorf("provider_veth_host_ip required")
	}

	return params, nil
}

// shieldNamespaceExists checks if a network namespace exists
func (w *WebSocketAgent) shieldNamespaceExists(namespace string) bool {
	cmd := exec.Command("ip", "netns", "list")
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(output), namespace)
}

// addShieldRoutingTable creates routing table with default via provider veth
func (w *WebSocketAgent) addShieldRoutingTable(p *ShieldProviderLinkParams) error {
	// Extract IP without CIDR mask
	vethIP := strings.Split(p.ProviderVethHostIP, "/")[0]

	// ip route add default via {provider_veth_host_ip} table {routing_table_base}
	cmd := exec.Command("sudo", "ip", "route", "add", "default",
		"via", vethIP, "table", fmt.Sprintf("%d", p.RoutingTableBase))
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Ignore "File exists" errors (rule already exists)
		if !strings.Contains(string(output), "File exists") {
			return fmt.Errorf("%s", string(output))
		}
	}

	logger.Debug("Added routing table %d: default via %s", p.RoutingTableBase, vethIP)
	return nil
}

// addShieldIPRule adds ip rule for shield client subnet
func (w *WebSocketAgent) addShieldIPRule(p *ShieldProviderLinkParams) error {
	// ip rule add from {shield_client_subnet} lookup {routing_table_base} priority {priority}
	cmd := exec.Command("sudo", "ip", "rule", "add",
		"from", p.ShieldClientSubnet,
		"lookup", fmt.Sprintf("%d", p.RoutingTableBase),
		"priority", fmt.Sprintf("%d", p.RoutingPriority))
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Ignore "File exists" errors (rule already exists)
		if !strings.Contains(string(output), "File exists") {
			return fmt.Errorf("%s", string(output))
		}
	}

	logger.Debug("Added ip rule: from %s lookup %d priority %d",
		p.ShieldClientSubnet, p.RoutingTableBase, p.RoutingPriority)
	return nil
}

// addShieldNATMasquerade adds NAT MASQUERADE in provider namespace
func (w *WebSocketAgent) addShieldNATMasquerade(p *ShieldProviderLinkParams) error {
	// Check if rule exists first
	checkCmd := exec.Command("sudo", "ip", "netns", "exec", p.ProviderNamespace,
		"iptables", "-t", "nat", "-C", "POSTROUTING",
		"-s", p.ShieldClientSubnet, "-o", p.ProviderTunnelDev, "-j", "MASQUERADE")
	if checkCmd.Run() == nil {
		logger.Debug("NAT MASQUERADE already exists for %s", p.ShieldClientSubnet)
		return nil // Rule already exists
	}

	// Add rule
	cmd := exec.Command("sudo", "ip", "netns", "exec", p.ProviderNamespace,
		"iptables", "-t", "nat", "-A", "POSTROUTING",
		"-s", p.ShieldClientSubnet, "-o", p.ProviderTunnelDev, "-j", "MASQUERADE")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s", string(output))
	}

	logger.Debug("Added NAT MASQUERADE in %s: %s -> %s", p.ProviderNamespace, p.ShieldClientSubnet, p.ProviderTunnelDev)
	return nil
}

// addShieldReturnRoute adds return route in provider namespace for shield subnet
func (w *WebSocketAgent) addShieldReturnRoute(p *ShieldProviderLinkParams) error {
	// Get the host-side veth IP as gateway for return traffic
	// The host veth IP is typically the .1 address, NS side is .2
	hostIP := strings.Split(p.ProviderVethHostIP, "/")[0]

	cmd := exec.Command("sudo", "ip", "netns", "exec", p.ProviderNamespace,
		"ip", "route", "add", p.ShieldClientSubnet, "via", hostIP)
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Ignore "File exists" errors
		if !strings.Contains(string(output), "File exists") {
			return fmt.Errorf("%s", string(output))
		}
	}

	logger.Debug("Added return route in %s: %s via %s", p.ProviderNamespace, p.ShieldClientSubnet, hostIP)
	return nil
}

// removeShieldIPRule removes ip rule for shield client subnet
func (w *WebSocketAgent) removeShieldIPRule(subnet string, tableNum int) error {
	cmd := exec.Command("sudo", "ip", "rule", "del", "from", subnet, "lookup", fmt.Sprintf("%d", tableNum))
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Ignore "No such file or directory" (rule doesn't exist)
		if !strings.Contains(string(output), "No such file") && !strings.Contains(string(output), "Cannot find") {
			return fmt.Errorf("%s", string(output))
		}
	}
	return nil
}

// flushShieldRoutingTable flushes a routing table
func (w *WebSocketAgent) flushShieldRoutingTable(tableNum int) error {
	cmd := exec.Command("sudo", "ip", "route", "flush", "table", fmt.Sprintf("%d", tableNum))
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Ignore errors for non-existent tables
		if !strings.Contains(string(output), "No such process") && !strings.Contains(string(output), "Cannot find") {
			return fmt.Errorf("%s", string(output))
		}
	}
	return nil
}

// removeShieldNATMasquerade removes NAT MASQUERADE from provider namespace
func (w *WebSocketAgent) removeShieldNATMasquerade(namespace, subnet, tunnelDev string) error {
	cmd := exec.Command("sudo", "ip", "netns", "exec", namespace,
		"iptables", "-t", "nat", "-D", "POSTROUTING",
		"-s", subnet, "-o", tunnelDev, "-j", "MASQUERADE")
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Ignore errors if rule doesn't exist
		if !strings.Contains(string(output), "does not exist") && !strings.Contains(string(output), "No chain") {
			return fmt.Errorf("%s", string(output))
		}
	}
	return nil
}

// removeShieldReturnRoute removes return route from provider namespace
func (w *WebSocketAgent) removeShieldReturnRoute(namespace, subnet string) error {
	cmd := exec.Command("sudo", "ip", "netns", "exec", namespace,
		"ip", "route", "del", subnet)
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Ignore errors if route doesn't exist
		if !strings.Contains(string(output), "No such process") && !strings.Contains(string(output), "Cannot find") {
			return fmt.Errorf("%s", string(output))
		}
	}
	return nil
}
