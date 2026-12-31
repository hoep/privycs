package main

import (
	"fmt"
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
	clientAllowedIPs, _ := args["client_allowed_ips"].(string) // both families; absent from older gateways
	region, _ := args["region"].(string)
	nextIndex, _ := args["next_index"].(float64)
	serverNetworks, _ := args["server_networks"].(string) // Bypass networks from gateway
	pinnedDNS := parsePinnedDNS(args["pushed_dns"])       // v0.8.2.1 DNS /32 pin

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

	// The client's IPv6 address moves to the new exit together with IPv4.
	clientIPv6 := extractClientIPv6(clientAllowedIPs)
	if clientAllowedIPs == "" {
		clientIPv6 = w.getClientIPv6FromPeer(clientInterface, clientWGIP)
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
	if err := w.setupClientRoutingTable(tableNum, newVethGatewayIP, newExitPeerIDInt, pinnedDNS); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to update routing table: %v", err),
		}
	}

	// Step 4: Re-apply routing rules (mark + ip rules).
	// Use addClientRoutingRule which handles stale rule cleanup, correct rule
	// ordering (-I instead of -A), and idempotent ip rule management.
	//
	// This is the step that actually steers the client: the fwmark/ip rule pair
	// is what sends the client's packets into the new exit's routing table. Its
	// error used to be a Warning and the rotation then reported Success -- i.e.
	// the gateway persisted "client is now on exit N" for a client that was
	// steered nowhere. It is fatal: without these rules the rotation did not
	// happen, so it must not be reported as if it had.
	if err := w.addClientRoutingRule(clientWGIP, tableNum); err != nil {
		logger.Error("[ROUND-ROBIN] Rotation of client %d ABORTED: routing rules for %s (table %d) not installed: %v",
			clientPeerIDInt, clientWGIP, tableNum, err)
		return &CommandResult{
			Success: false,
			Error: fmt.Sprintf("client %s is NOT routed through exit %d: ip rule/mark for table %d not installed: %v",
				clientWGIP, newExitPeerIDInt, tableNum, err),
		}
	}

	// Step 4a: Move the client's IPv6 traffic to the same exit.
	warnings := w.rotateClientIPv6(clientIPv6, tableNum, newVethGatewayIP, newExitPeerIDInt, newExitNamespace)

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

	// Step 7: Re-apply the bypass networks for this client.
	//
	// The rotation moved the client's traffic to a new exit and, in doing so,
	// wiped and rebuilt its bypass rules. If any network did not make it back
	// into the kernel, the client's LAN/site/DNS traffic that must NOT go
	// through the exit is now going through the exit. That is a failed
	// rotation, not a warning -- see updateBypassNetworksForClient.
	networks := parseNetworks(serverNetworks)
	rep := newBypassApplyReport()
	var staleErrs []string
	if len(networks) > 0 {
		logger.Info("[ROUND-ROBIN] Updating bypass networks for client %d: %v", clientPeerIDInt, networks)
		rep, staleErrs = w.updateBypassNetworksForClient(clientWGIP, clientIPv6, clientPeerIDInt, networks)
	}
	bypassErr := bypassFailureError(len(networks), rep, staleErrs)

	executionTime := time.Since(startTime).Milliseconds()
	result := map[string]interface{}{
		"client_peer_id":         clientPeerIDInt,
		"old_exit_peer_id":       oldExitPeerIDInt,
		"new_exit_peer_id":       newExitPeerIDInt,
		"exit_namespace":         newExitNamespace,
		"client_wg_ip":           clientWGIP,
		"client_ipv6":            clientIPv6,
		"warnings":               warnings,
		"routing_table":          tableNum,
		"veth_gateway":           newVethGatewayIP,
		"region":                 region,
		"next_index":             int(nextIndex),
		"bypass_networks":        rep.applied,
		"failed_networks":        rep.failed,
		"failure_reasons":        rep.reasons,
		"skipped_networks":       rep.skipped,
		"skip_reasons":           rep.skipReasons,
		"stale_rule_errors":      staleErrs,
		"requested_bypass_count": len(networks),
		"execution_time_ms":      executionTime,
	}

	if bypassErr != "" {
		// The exit switch itself went through; the bypass restore did not. The
		// gateway (round_robin_rotation_worker) reads success/error and will NOT
		// persist the new exit for a failed command, so it retries the identical
		// rotation on the next tick -- every step here is idempotent, so the
		// retry re-attempts exactly the rules that are missing. Until it
		// succeeds the operator gets an error per tick instead of a green
		// rotation over a client that lost its bypass networks.
		logger.Error("[ROUND-ROBIN] Rotation of client %d to exit %d FAILED: bypass networks not restored: %s",
			clientPeerIDInt, newExitPeerIDInt, bypassErr)
		return &CommandResult{
			Success: false,
			Error: fmt.Sprintf("client %d was moved to exit %d but its bypass networks are NOT in effect: %s",
				clientPeerIDInt, newExitPeerIDInt, bypassErr),
			Result: result,
		}
	}

	logger.Info("[ROUND-ROBIN] Rotation completed for client %d in %dms: routing via %s (table %d), bypass networks %d/%d",
		clientPeerIDInt, executionTime, newExitNamespace, tableNum, len(rep.applied), len(networks))

	return &CommandResult{
		Success: true,
		Result:  result,
	}
}

// rotateClientIPv6 points the IPv6 half of the client's routing at the new
// exit, with the same steps setup_overlay_client_routing uses. Without it a
// rotation moved only IPv4 and the client's IPv6 traffic kept leaving through
// the old exit until the next full routing setup. As there, a failed step does
// not undo the IPv4 rotation; it is returned so the result names it.
func (w *WebSocketAgent) rotateClientIPv6(clientIPv6 string, tableNum int, vethGatewayIP string, exitPeerID int, exitNamespace string) []string {
	warnings := []string{}
	note := func(format string, a ...interface{}) {
		msg := fmt.Sprintf(format, a...)
		logger.Warning("[ROUND-ROBIN] %s", msg)
		warnings = append(warnings, msg)
	}

	// The table's IPv6 default moves for every client, so that both defaults
	// point at the same exit.
	if err := w.setupClientRoutingTableIPv6(tableNum, vethGatewayIP, exitPeerID); err != nil {
		note("failed to update IPv6 routing table %d: %v", tableNum, err)
	}
	if clientIPv6 == "" {
		return warnings
	}
	if err := w.addClientRoutingRuleIPv6(clientIPv6, tableNum); err != nil {
		note("failed to add IPv6 routing rule for %s: %v", clientIPv6, err)
	}
	if err := w.ensureNATMasqueradeIPv6(exitPeerID, exitNamespace, "wireguard"); err != nil {
		note("failed to set up IPv6 NAT in %s: %v", exitNamespace, err)
	}
	if subnet := w.getClientSubnetIPv6(clientIPv6); subnet != "" {
		if err := w.ensureNamespaceReturnRouteIPv6(exitNamespace, subnet, exitPeerID, "wireguard"); err != nil {
			note("failed to set up IPv6 return route for %s in %s: %v", subnet, exitNamespace, err)
		}
	}
	return warnings
}

// updateBypassNetworksForClient re-applies a client's bypass networks after an
// exit rotation and reports, network by network, what actually reached the
// kernel. It returns the apply report plus the errors from removing the
// client's previous rules.
//
// It does NOT return nil-on-failure any more, and it must not: the sequence is
// destructive by construction. Every existing bypass rule for the client is
// removed first (a network the operator has since switched off must not keep
// bypassing), and only then is the requested set re-added. The remove
// practically always succeeds; an add can fail. Swallowing those add failures --
// what this function used to do, while the caller reported a successful
// rotation -- is therefore strictly worse than never having run at all: the
// client ends up with FEWER bypass rules than before the rotation and nothing
// anywhere says so.
//
// Family note: a rule needs source and destination in the same family, so an
// IPv6 network is installed with the client's IPv6 address. A client without
// one has no IPv6 traffic to exempt: the network is reported as skipped, the
// same as update_peer_bypass_networks does. Counting it as a failure made every
// rotation of a client with IPv6 bypass networks fail after it had been carried
// out, and the gateway kept the old exit in its database.
func (w *WebSocketAgent) updateBypassNetworksForClient(clientIP, clientIPv6 string, clientPeerID int, networks []string) (*bypassApplyReport, []string) {
	tableNum := overlayClientTableBase + clientPeerID

	// Remove the client's previous bypass rules in both families. A stale rule
	// that could not be removed is a failure of this command, not a warning, so
	// it is carried out.
	defer lockBypassRules(clientIP)()
	staleErrs := w.removeStaleBypassRules(clientIP, clientIPv6)

	rep := newBypassApplyReport()
	for _, network := range networks {
		srcIP := clientIP
		if strings.Contains(network, ":") {
			if clientIPv6 == "" {
				rep.markSkipped(network, "client has no IPv6 address - v6 network not applicable")
				continue
			}
			srcIP = clientIPv6
		}
		if err := w.addBypassNetworkRule(srcIP, network, tableNum); err != nil {
			rep.markFailed(network, err.Error())
			continue
		}
		rep.markApplied(network)
	}

	return rep, staleErrs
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
