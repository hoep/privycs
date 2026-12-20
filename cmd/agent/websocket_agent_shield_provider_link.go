package main

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// errBypassRuleIPVersionMismatch is returned when a bypass rule cannot be
// expressed because the shield subnet and the destination network belong to
// different IP families. The kernel cannot mix IPv4 and IPv6 in a single ip
// rule, so this is a structural impossibility rather than a transient error.
//
// It is still a network the caller ASKED FOR and did NOT get, so it must never
// be reported as applied. Callers distinguish it with errors.Is only to label
// it accurately, never to hide it.
var errBypassRuleIPVersionMismatch = errors.New("ip version mismatch between shield subnet and destination network")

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
	LinkID    int
	RequestID string

	// Shield (Client) Interface
	ShieldInterfaceID   int
	ShieldInterfaceType string // "wireguard" or "openvpn"
	ShieldInterfaceName string
	ShieldClientSubnet  string // e.g., "10.100.113.0/24" or "10.8.0.0/24"

	// Provider (Exit) Tunnel
	ProviderType       string // "wireguard" or "openvpn"
	ProviderNamespace  string // ns-{name} (WG) or ns-ovpn-{name} (OVPN)
	ProviderVethHost   string // v0-{id} (WG) or v0-ovpn-{id} (OVPN)
	ProviderVethNs     string
	ProviderVethHostIP string // 10.200.x.x (WG) or 10.201.x.x (OVPN)
	ProviderVethNsIP   string
	ProviderTunnelDev  string // "wg0" (WG) or "tun0" (OVPN)

	// Routing
	RoutingTableBase int
	RoutingPriority  int

	// Bypass Networks - local networks that should NOT go through VPN exit
	// These are "networks behind server" that clients need to access locally
	BypassNetworks []string
}

const (
	// Bypass rules use priority 50 (higher than Shield's 100) to be evaluated first
	shieldBypassRulePriority = 50
	// Use existing bypass table 50 which contains local network routes
	shieldBypassRoutingTable = 50
)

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

	// Step 6: Add bypass rules for local networks (networks behind server)
	// These rules have higher priority (50) than the VPN routing (100)
	// Traffic to bypass networks uses table 50 which has local routes
	// Bypass failures here are still only logged, but they are now also carried
	// in the result payload so the gateway can see exactly which networks did
	// not get a rule instead of inferring "all of them" from a success reply.
	bypassRulesCreated := 0
	bypassSkipped := []string{}
	bypassFailed := []string{}
	if len(params.BypassNetworks) > 0 {
		logger.Info("Adding %d bypass network rules for shield %s", len(params.BypassNetworks), params.ShieldClientSubnet)
		for _, network := range params.BypassNetworks {
			err := w.addShieldBypassRule(params.ShieldClientSubnet, network)
			switch {
			case err == nil:
				bypassRulesCreated++
			case errors.Is(err, errBypassRuleIPVersionMismatch):
				logger.Warning("Bypass network %s not appliable to shield subnet %s: %v",
					network, params.ShieldClientSubnet, err)
				bypassSkipped = append(bypassSkipped, network)
			default:
				logger.Warning("Failed to add bypass rule for %s: %v", network, err)
				bypassFailed = append(bypassFailed, network)
			}
		}
	}

	executionTime := time.Since(startTime).Milliseconds()

	logger.Info("Shield-provider link %d activated in %dms (rules: %d, nat: %d, routes: %d, bypass: %d, bypass_failed: %d, bypass_skipped: %d)",
		params.LinkID, executionTime, routingRules, natRules, returnRoutes,
		bypassRulesCreated, len(bypassFailed), len(bypassSkipped))

	activateResult := map[string]interface{}{
		"link_id":               params.LinkID,
		"request_id":            params.RequestID,
		"status":                "active",
		"shield_interface_type": params.ShieldInterfaceType,
		"provider_type":         params.ProviderType,
		"routing_rules_created": routingRules,
		"nat_rules_created":     natRules,
		"return_routes_created": returnRoutes,
		"bypass_rules_created":  bypassRulesCreated,
		"execution_time_ms":     executionTime,
	}
	if len(bypassFailed) > 0 {
		activateResult["bypass_networks_failed"] = bypassFailed
	}
	if len(bypassSkipped) > 0 {
		activateResult["bypass_networks_skipped"] = bypassSkipped
	}

	return &CommandResult{
		Success: true,
		Result:  activateResult,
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

	// Step 5: Remove bypass rules for this shield subnet
	bypassRemoved := w.removeShieldBypassRules(shieldClientSubnet)

	executionTime := time.Since(startTime).Milliseconds()

	logger.Info("Shield-provider link %d deactivated in %dms (rules: %d, nat: %d, routes: %d, bypass: %d)",
		int(linkID), executionTime, rulesRemoved, natRemoved, routesRemoved, bypassRemoved)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"link_id":           int(linkID),
			"request_id":        requestID,
			"status":            "inactive",
			"rules_removed":     rulesRemoved,
			"nat_removed":       natRemoved,
			"routes_removed":    routesRemoved,
			"bypass_removed":    bypassRemoved,
			"execution_time_ms": executionTime,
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

	// Bypass networks (optional - networks that should be routed locally, not via VPN)
	if v, ok := args["bypass_networks"].([]interface{}); ok {
		for _, net := range v {
			if netStr, ok := net.(string); ok && netStr != "" {
				// Skip IPv6 for now (table 50 may not have IPv6 routes)
				if !strings.Contains(netStr, ":") {
					params.BypassNetworks = append(params.BypassNetworks, netStr)
				}
			}
		}
	}
	// Also support comma-separated string format
	if v, ok := args["bypass_networks"].(string); ok && v != "" {
		for _, net := range strings.Split(v, ",") {
			net = strings.TrimSpace(net)
			if net != "" && !strings.Contains(net, ":") {
				params.BypassNetworks = append(params.BypassNetworks, net)
			}
		}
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
// Traffic must route TO the namespace side (ProviderVethNsIP), not the host side
func (w *WebSocketAgent) addShieldRoutingTable(p *ShieldProviderLinkParams) error {
	// Use namespace-side veth IP as gateway (traffic enters namespace via this IP)
	// Fallback to host IP if NS IP not available (backward compatibility)
	gatewayIP := p.ProviderVethNsIP
	if gatewayIP == "" {
		gatewayIP = p.ProviderVethHostIP
	}
	// Extract IP without CIDR mask
	vethIP := strings.Split(gatewayIP, "/")[0]

	// Also need the host-side veth device name
	vethDev := p.ProviderVethHost
	if vethDev == "" {
		vethDev = fmt.Sprintf("v0-%d", 0) // Fallback - should not happen
	}

	// ip route add default via {namespace_veth_ip} dev {host_veth_dev} table {routing_table_base}
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := execCommand("ip", "route", "add", "default",
		"via", vethIP, "dev", vethDev, "table", fmt.Sprintf("%d", p.RoutingTableBase))
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Ignore "File exists" errors (rule already exists)
		if !strings.Contains(string(output), "File exists") {
			return fmt.Errorf("%s", string(output))
		}
	}

	logger.Debug("Added routing table %d: default via %s dev %s", p.RoutingTableBase, vethIP, vethDev)
	return nil
}

// addShieldIPRule adds ip rule for shield client subnet
func (w *WebSocketAgent) addShieldIPRule(p *ShieldProviderLinkParams) error {
	// ip rule add from {shield_client_subnet} lookup {routing_table_base} priority {priority}
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := execCommand("ip", "rule", "add",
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
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	checkCmd := execCommand("ip", "netns", "exec", p.ProviderNamespace,
		"iptables", "-t", "nat", "-C", "POSTROUTING",
		"-s", p.ShieldClientSubnet, "-o", p.ProviderTunnelDev, "-j", "MASQUERADE")
	if checkCmd.Run() == nil {
		logger.Debug("NAT MASQUERADE already exists for %s", p.ShieldClientSubnet)
		return nil // Rule already exists
	}

	// Add rule
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := execAppendOnce("ip", "netns", "exec", p.ProviderNamespace,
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

	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := execCommand("ip", "netns", "exec", p.ProviderNamespace,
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
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := execCommand("ip", "rule", "del", "from", subnet, "lookup", fmt.Sprintf("%d", tableNum))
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
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := execCommand("ip", "route", "flush", "table", fmt.Sprintf("%d", tableNum))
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
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := execCommand("ip", "netns", "exec", namespace,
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
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := execCommand("ip", "netns", "exec", namespace,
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

// ============================================================================
// BYPASS NETWORK RULES
// ============================================================================
// Bypass rules allow traffic from Shield clients to reach local networks
// (networks behind server) without going through the VPN exit.
//
// Example: Shield client on 10.100.121.0/24 needs to reach 10.10.10.0/24
// Without bypass: 10.100.121.x -> table 6000 -> VPN exit (wrong!)
// With bypass:    10.100.121.x -> 10.10.10.0/24 -> table 50 -> wgRouter1 (correct!)
//
// The bypass rule has higher priority (50) than the VPN routing rule (100).

// addShieldBypassRule adds a bypass rule for traffic from shield subnet to local network
func (w *WebSocketAgent) addShieldBypassRule(shieldSubnet, destNetwork string) error {
	// Detect if destination network is IPv6 (contains :)
	isDestIPv6 := strings.Contains(destNetwork, ":")
	// Detect if source subnet is IPv6 (contains :)
	isSourceIPv6 := strings.Contains(shieldSubnet, ":")

	// CRITICAL: Cannot mix IPv4 and IPv6 in the same ip rule!
	// If dest is IPv6 but source is IPv4 (or vice versa), no rule can be built.
	//
	// This used to `return nil` ("silently skip, not an error"), which told the
	// caller the bypass network had been applied when no rule existed at all.
	// Report it instead; the caller decides how to surface it, but it can no
	// longer be mistaken for success.
	if isDestIPv6 != isSourceIPv6 {
		return fmt.Errorf("%w: source=%s (ipv6=%v), dest=%s (ipv6=%v)",
			errBypassRuleIPVersionMismatch, shieldSubnet, isSourceIPv6, destNetwork, isDestIPv6)
	}

	// ip rule add from {shield_subnet} to {dest_network} lookup 50 priority 50
	var cmd *exec.Cmd
	if isDestIPv6 {
		// IPv6: use ip -6 rule
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		cmd = execCommand("ip", "-6", "rule", "add",
			"from", shieldSubnet,
			"to", destNetwork,
			"lookup", fmt.Sprintf("%d", shieldBypassRoutingTable),
			"priority", fmt.Sprintf("%d", shieldBypassRulePriority))
	} else {
		// IPv4: use standard ip rule
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		cmd = execCommand("ip", "rule", "add",
			"from", shieldSubnet,
			"to", destNetwork,
			"lookup", fmt.Sprintf("%d", shieldBypassRoutingTable),
			"priority", fmt.Sprintf("%d", shieldBypassRulePriority))
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		// Ignore "File exists" errors (rule already exists)
		if !strings.Contains(string(output), "File exists") {
			return fmt.Errorf("%s", string(output))
		}
	}

	logger.Debug("Added shield bypass rule: from %s to %s lookup %d priority %d (ipv6=%v)",
		shieldSubnet, destNetwork, shieldBypassRoutingTable, shieldBypassRulePriority, isDestIPv6)
	return nil
}

// listShieldBypassDestinations returns the destination networks that currently
// have a bypass rule installed for shieldSubnet.
//
// An error means the live rule set could NOT be read. That is deliberately
// distinct from "no rules installed": a caller that is about to reconcile must
// not mistake a blind read for an empty state and tear down what it cannot see.
func (w *WebSocketAgent) listShieldBypassDestinations(shieldSubnet string) ([]string, error) {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := execCommand("ip", "rule", "show")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("ip rule show failed: %w", err)
	}

	destinations := []string{}

	// Match rules of the shape: priority 50 from {shieldSubnet} to {network} lookup 50
	priorityStr := fmt.Sprintf("%d:", shieldBypassRulePriority)
	for _, line := range strings.Split(string(output), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, priorityStr) {
			continue
		}
		if !strings.Contains(line, "from "+shieldSubnet) {
			continue
		}
		if !strings.Contains(line, fmt.Sprintf("lookup %d", shieldBypassRoutingTable)) {
			continue
		}

		// Extract destination network from rule
		// Format: "50:	from 10.100.121.0/24 to 10.10.10.0/24 lookup 50"
		parts := strings.Fields(line)
		for i, part := range parts {
			if part == "to" && i+1 < len(parts) {
				destinations = append(destinations, parts[i+1])
				break
			}
		}
	}

	return destinations, nil
}

// removeShieldBypassRule removes a single bypass rule for a shield subnet
func (w *WebSocketAgent) removeShieldBypassRule(shieldSubnet, destNetwork string) error {
	ipArgs := []string{"rule", "del"}
	if strings.Contains(destNetwork, ":") {
		ipArgs = []string{"-6", "rule", "del"}
	}
	ipArgs = append(ipArgs,
		"from", shieldSubnet,
		"to", destNetwork,
		"lookup", fmt.Sprintf("%d", shieldBypassRoutingTable),
		"priority", fmt.Sprintf("%d", shieldBypassRulePriority))

	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	delCmd := execCommand("ip", ipArgs...)
	if output, err := delCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s", strings.TrimSpace(string(output)))
	}

	logger.Debug("Removed shield bypass rule: from %s to %s", shieldSubnet, destNetwork)
	return nil
}

// removeShieldBypassRules removes all bypass rules for a shield subnet
// Returns the number of rules removed
func (w *WebSocketAgent) removeShieldBypassRules(shieldSubnet string) int {
	destinations, err := w.listShieldBypassDestinations(shieldSubnet)
	if err != nil {
		logger.Warning("Failed to list ip rules: %v", err)
		return 0
	}

	removed := 0
	for _, destNetwork := range destinations {
		if err := w.removeShieldBypassRule(shieldSubnet, destNetwork); err == nil {
			removed++
		}
	}

	return removed
}

// ============================================================================
// BYPASS NETWORK UPDATE COMMAND
// ============================================================================
// This command updates bypass rules for an active Shield-Provider link.
// Called when push_routes (OpenVPN) or server_networks (WireGuard) are modified.
//
// Flow:
// 1. Remove all existing bypass rules for the shield subnet
// 2. Add new bypass rules for the updated network list
//
// This allows dynamic updates without requiring link deactivation/reactivation.

// shieldUpdateBypassNetworksCommand updates bypass rules for an active shield link
func (w *WebSocketAgent) shieldUpdateBypassNetworksCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	// Parse required parameters
	linkID, _ := args["link_id"].(float64)
	requestID, _ := args["request_id"].(string)
	shieldClientSubnet, _ := args["shield_client_subnet"].(string)

	if shieldClientSubnet == "" {
		return &CommandResult{
			Success: false,
			Error:   "shield_client_subnet is required",
		}
	}

	// Parse the requested bypass networks (supports both array and comma-separated
	// string). Nothing is discarded here: a network the caller asked for that we
	// cannot apply is classified and REPORTED below, never dropped on the floor.
	requested := parseShieldBypassNetworkArg(args["bypass_networks"])

	// A single ip rule cannot mix IP families, so a destination whose family
	// differs from the shield subnet's has no expressible rule. Previously such
	// networks (in practice IPv6) were filtered out during parsing and the
	// command returned success, so the gateway believed a bypass network was in
	// place for which no rule had ever existed.
	shieldIsIPv6 := strings.Contains(shieldClientSubnet, ":")
	desired := []string{}
	unappliable := []string{}
	for _, network := range requested {
		if strings.Contains(network, ":") != shieldIsIPv6 {
			unappliable = append(unappliable, network)
			continue
		}
		desired = append(desired, network)
	}

	logger.Info("Updating bypass networks for shield link %d (subnet: %s): %d requested, %d appliable",
		int(linkID), shieldClientSubnet, len(requested), len(desired))

	// Step 1: Read the rules that are actually installed right now.
	//
	// The previous implementation removed EVERY existing bypass rule and then
	// re-added the desired ones, swallowing each failed re-add. The removal
	// always succeeds and the re-add may not, so a failed update left the client
	// with FEWER bypass rules than before while reporting success. We reconcile
	// against the live state instead, so a failing add can no longer destroy a
	// working rule.
	current, err := w.listShieldBypassDestinations(shieldClientSubnet)
	if err != nil {
		// We cannot see the live state, so we must not tear anything down.
		return &CommandResult{
			Success: false,
			Error: fmt.Sprintf("cannot read current bypass rules for %s: %v",
				shieldClientSubnet, err),
		}
	}

	desiredSet := make(map[string]bool, len(desired))
	for _, network := range desired {
		desiredSet[network] = true
	}
	currentSet := make(map[string]bool, len(current))
	for _, network := range current {
		currentSet[network] = true
	}

	// Step 2: Remove only the rules that are no longer wanted.
	removedCount := 0
	removeFailed := []string{}
	for _, network := range current {
		if desiredSet[network] {
			continue
		}
		if err := w.removeShieldBypassRule(shieldClientSubnet, network); err != nil {
			logger.Warning("Failed to remove stale bypass rule for %s: %v", network, err)
			removeFailed = append(removeFailed, network)
			continue
		}
		removedCount++
	}

	// Step 3: Add only the rules that are missing.
	addedCount := 0
	unchangedCount := 0
	failedNetworks := []string{}
	for _, network := range desired {
		if currentSet[network] {
			unchangedCount++
			continue
		}
		if err := w.addShieldBypassRule(shieldClientSubnet, network); err != nil {
			logger.Warning("Failed to add bypass rule for %s: %v", network, err)
			failedNetworks = append(failedNetworks, network)
			continue
		}
		addedCount++
	}

	executionTime := time.Since(startTime).Milliseconds()

	result := map[string]interface{}{
		"link_id":           int(linkID),
		"request_id":        requestID,
		"shield_subnet":     shieldClientSubnet,
		"rules_removed":     removedCount,
		"rules_added":       addedCount,
		"rules_unchanged":   unchangedCount,
		"execution_time_ms": executionTime,
	}
	if len(failedNetworks) > 0 {
		result["failed_networks"] = failedNetworks
	}
	if len(unappliable) > 0 {
		result["unappliable_networks"] = unappliable
	}
	if len(removeFailed) > 0 {
		result["stale_rules_not_removed"] = removeFailed
	}

	// A bypass network the caller asked for and did not get means this command
	// did NOT do the work it was sent to do. Say so, and name the networks: the
	// gateway turns a success:false reply into a Go error, so this is the only
	// channel through which the operator can learn which networks are missing.
	problems := []string{}
	if len(failedNetworks) > 0 {
		problems = append(problems, fmt.Sprintf("could not apply bypass networks: %s",
			strings.Join(failedNetworks, ", ")))
	}
	if len(unappliable) > 0 {
		problems = append(problems, fmt.Sprintf(
			"bypass networks not appliable to shield subnet %s (IP family mismatch): %s",
			shieldClientSubnet, strings.Join(unappliable, ", ")))
	}
	if len(removeFailed) > 0 {
		problems = append(problems, fmt.Sprintf("could not remove stale bypass rules: %s",
			strings.Join(removeFailed, ", ")))
	}

	if len(problems) > 0 {
		logger.Warning("Shield bypass update for link %d INCOMPLETE in %dms (added: %d, removed: %d, unchanged: %d): %s",
			int(linkID), executionTime, addedCount, removedCount, unchangedCount, strings.Join(problems, "; "))
		return &CommandResult{
			Success: false,
			Result:  result,
			Error:   strings.Join(problems, "; "),
		}
	}

	logger.Info("Shield bypass networks updated for link %d in %dms (removed: %d, added: %d, unchanged: %d)",
		int(linkID), executionTime, removedCount, addedCount, unchangedCount)

	return &CommandResult{
		Success: true,
		Result:  result,
	}
}

// parseShieldBypassNetworkArg normalizes the bypass_networks argument, which the
// gateway may send either as a JSON array or as a comma-separated string.
// It performs no filtering: classification of what can and cannot be applied is
// the caller's job, so that nothing is silently discarded during parsing.
func parseShieldBypassNetworkArg(raw interface{}) []string {
	networks := []string{}

	switch v := raw.(type) {
	case []interface{}:
		for _, entry := range v {
			if netStr, ok := entry.(string); ok {
				if netStr = strings.TrimSpace(netStr); netStr != "" {
					networks = append(networks, netStr)
				}
			}
		}
	case string:
		for _, netStr := range strings.Split(v, ",") {
			if netStr = strings.TrimSpace(netStr); netStr != "" {
				networks = append(networks, netStr)
			}
		}
	}

	return networks
}
