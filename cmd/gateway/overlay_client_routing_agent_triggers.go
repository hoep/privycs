package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/hoep/privycs/internal/gateway/netutil"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// triggerRoutingUpdate sends a WebSocket command to the agent to update routing
func (g *Gateway) triggerRoutingUpdate(ctx context.Context, clientPeerID, exitPeerID, serverInterfaceID int) {
	// Get agent ID for this interface
	agentID, err := repository.NewWireGuardSQL(g.dbManager.GetDB()).GetInterfaceAgentID(ctx, serverInterfaceID)
	if err != nil {
		logger.Error("Failed to get agent ID for routing update: %v", err)
		return
	}

	// Get interface, peer details for the routing command.
	// We need BOTH the single wg_interface_ip (for the IPv4-only routing
	// setup command) AND the full allowed_ips string (so bypass network
	// commands carry the client's v6 address too — otherwise the agent
	// can't install IPv6 bypass rules because v4/v6 family mismatch
	// silently drops them).
	var interfaceName string
	var exitNamespace string
	var wgInterfaceIP, allowedIPs sql.NullString

	var interfaceDNS sql.NullString
	err = repository.NewWireGuardSQL(g.dbManager.GetDB()).TwinPeerRoutingDetailsRow(ctx, exitPeerID, clientPeerID).Scan(
		&interfaceName, &exitNamespace, &wgInterfaceIP, &allowedIPs, &interfaceDNS,
	)

	if err != nil {
		// CRITICAL — cross-protocol case (exit is OpenVPN/IPSec, not WireGuard):
		// the JOIN on `wireguard_peers ep ON ep.id = exitPeerID` matches no row
		// when exitPeerID is actually an openvpn_overlay_exits.id or similar.
		// The triggerRoutingUpdate path was WG-exit-only. Loud error so the
		// silent-fail that left cross-protocol peers without ip rules stops
		// being invisible. TODO: implement cross-protocol routing setup
		// (separate command path; agent already has the namespace-resolution
		// logic for OpenVPN exits via openvpn_overlay_exits table).
		if err == sql.ErrNoRows {
			logger.Error("[triggerRoutingUpdate] Cross-protocol routing not wired: client_peer=%d, exit_peer=%d not found in wireguard_peers (exit likely OpenVPN/IPSec). No setup_overlay_client_routing command sent. Workaround: assign a WireGuard exit instead.", clientPeerID, exitPeerID)
		} else {
			logger.Error("Failed to get routing details: %v", err)
		}
		return
	}

	// v0.8.2.1: pushed-DNS list for the per-client /32 pin. Without this,
	// shielded clients with empty Bypass would route DNS-to-internal-IP
	// through the exit veth (where the gateway DNS is unreachable) and
	// see "DNS server unreachable / internet dead". The interface's `dns`
	// column is the source of truth for what we tell the client to use.
	pushedDNS := netutil.SplitCommaSpace(interfaceDNS.String)

	// For the single-IPv4 routing-setup command prefer wg_interface_ip,
	// fall back to allowed_ips (matches the previous COALESCE behavior).
	peerAllowedIP := wgInterfaceIP.String
	if peerAllowedIP == "" {
		peerAllowedIP = allowedIPs.String
	}

	// Extract client IPv4 for the setup command (strip /32 suffix, take
	// only the v4 segment if the string has both families).
	clientIP := peerAllowedIP
	if commaIdx := strings.Index(clientIP, ","); commaIdx != -1 {
		clientIP = clientIP[:commaIdx]
	}
	if idx := strings.Index(clientIP, "/"); idx != -1 {
		clientIP = clientIP[:idx]
	}

	// For the bypass-networks command we want the full allowed_ips string
	// so the agent sees both v4 and v6 client addresses and can install
	// bypass rules in both families. Fall back to whatever we resolved
	// above when allowed_ips is NULL.
	bypassPeerAllowedIP := allowedIPs.String
	if bypassPeerAllowedIP == "" {
		bypassPeerAllowedIP = peerAllowedIP
	}

	// Send WebSocket command to agent for routing setup
	cmd := map[string]interface{}{
		"command": "setup_overlay_client_routing",
		"args": map[string]interface{}{
			"client_peer_id":      clientPeerID,
			"exit_peer_id":        exitPeerID,
			"client_interface":    interfaceName,
			"client_allowed_ip":   clientIP, // Add client IP to avoid lookup confusion
			"exit_namespace":      exitNamespace,
			"server_interface_id": serverInterfaceID,
			"pushed_dns":          pushedDNS,
		},
	}

	g.sendOverlayRoutingCommand(agentID, cmd)

	// Get all bypass networks for this peer (from peer_bypass_networks table + interface level)
	routingManager := NewOverlayClientRoutingManager(g)
	cleanNetworks, err := routingManager.GetAllBypassNetworksForPeer(ctx, clientPeerID)
	if err == nil && len(cleanNetworks) > 0 {
		bypassCmd := map[string]interface{}{
			"command": "update_peer_bypass_networks",
			"args": map[string]interface{}{
				"peer_id":         clientPeerID,
				"interface_name":  interfaceName,
				"peer_allowed_ip": bypassPeerAllowedIP,
				"networks":        cleanNetworks,
			},
		}

		g.sendOverlayRoutingCommand(agentID, bypassCmd)
		logger.Info("Sent bypass networks for peer %d: %d networks", clientPeerID, len(cleanNetworks))
	}
}

// triggerBypassNetworkUpdate sends a WebSocket command to update bypass networks
func (g *Gateway) triggerBypassNetworkUpdate(ctx context.Context, interfaceID int) {
	// Get agent ID and bypass networks
	agentID, interfaceName, err := repository.NewWireGuardSQL(g.dbManager.GetDB()).GetInterfaceAgentAndName(ctx, interfaceID)
	if err != nil {
		logger.Error("Failed to get agent ID for bypass update: %v", err)
		return
	}

	routingManager := NewOverlayClientRoutingManager(g)
	networks, err := routingManager.GetBypassNetworks(ctx, interfaceID)
	if err != nil {
		logger.Error("Failed to get bypass networks: %v", err)
		return
	}

	// Convert to simple string list
	var networkCIDRs []string
	for _, n := range networks {
		if n.Enabled {
			networkCIDRs = append(networkCIDRs, n.Network)
		}
	}

	// Send WebSocket command to agent
	cmd := map[string]interface{}{
		"command": "update_bypass_networks",
		"args": map[string]interface{}{
			"interface_id":   interfaceID,
			"interface_name": interfaceName,
			"networks":       networkCIDRs,
		},
	}

	g.sendOverlayRoutingCommand(agentID, cmd)
}

// sendOverlayRoutingCommand sends a routing command to an agent via WebSocket
func (g *Gateway) sendOverlayRoutingCommand(agentID string, cmd map[string]interface{}) {
	cmdName, _ := cmd["command"].(string)
	logger.Info("Sending overlay routing command to agent %s: %s", agentID, cmdName)

	if err := g.SendCommandToAgent(agentID, cmd); err != nil {
		logger.Error("Failed to send overlay routing command to agent %s: %v", agentID, err)
	} else {
		logger.Debug("Overlay routing command sent successfully: %s", cmdName)
	}
}

// triggerPeerBypassNetworkUpdate sends a WebSocket command to update peer bypass networks
// Supports both WireGuard peers and OpenVPN clients
func (g *Gateway) triggerPeerBypassNetworkUpdate(ctx context.Context, clientID int) {
	db := g.dbManager.GetDB()
	routingManager := NewOverlayClientRoutingManager(g)

	// Detect client type
	clientType, exists := routingManager.DetectClientType(ctx, clientID)
	if !exists {
		logger.Error("Failed to detect client type for bypass update: client %d not found", clientID)
		return
	}

	var agentID, interfaceName, clientAllowedIPs string

	switch clientType {
	case ClientTypeIPSec:
		// Get IPSec connection details - use virtual_ip as clientAllowedIPs,
		// and virtual_ip_ipv6 so IPv6 bypass rules get the correct source.
		var clientIPv6Raw sql.NullString
		err := repository.NewIPSecSQL(db).GetConnectionRoutingDetailsRow(ctx, clientID).Scan(
			&agentID, &interfaceName, &clientAllowedIPs, &clientIPv6Raw,
		)
		if err != nil {
			logger.Error("Failed to get IPSec connection details for bypass update: %v", err)
			return
		}

		// For IPSec, use the dedicated IPSec bypass sync instead
		if clientAllowedIPs != "" {
			clientV6 := ""
			if clientIPv6Raw.Valid {
				clientV6 = clientIPv6Raw.String
				if idx := strings.Index(clientV6, "/"); idx != -1 {
					clientV6 = clientV6[:idx]
				}
			}
			g.sendIPSecBypassNetworksToAgent(ctx, clientID, clientAllowedIPs, clientV6, agentID)
		}
		return
	case ClientTypeOpenVPN:
		// Get OpenVPN client details
		err := repository.NewOpenVPNSQL(db).GetClientBypassUpdateDetailsRow(ctx, clientID).Scan(
			&agentID, &interfaceName, &clientAllowedIPs,
		)
		if err != nil {
			logger.Error("Failed to get OpenVPN client details for bypass update: %v", err)
			return
		}
	default:
		// Get WireGuard peer details
		err := repository.NewWireGuardSQL(db).GetPeerBypassUpdateDetailsRow(ctx, clientID).Scan(
			&agentID, &interfaceName, &clientAllowedIPs,
		)
		if err != nil {
			logger.Error("Failed to get WireGuard peer details for bypass update: %v", err)
			return
		}
	}

	networks, err := routingManager.GetPeerBypassNetworks(ctx, clientID)
	if err != nil {
		logger.Error("Failed to get peer bypass networks: %v", err)
		return
	}

	// Convert to simple string list
	var networkCIDRs []string
	for _, n := range networks {
		if n.Enabled {
			networkCIDRs = append(networkCIDRs, n.Network)
		}
	}

	// Send WebSocket command to agent
	cmd := map[string]interface{}{
		"command": "update_peer_bypass_networks",
		"args": map[string]interface{}{
			"peer_id":         clientID,
			"client_type":     string(clientType),
			"interface_name":  interfaceName,
			"peer_allowed_ip": clientAllowedIPs,
			"networks":        networkCIDRs,
		},
	}

	g.sendOverlayRoutingCommand(agentID, cmd)
}

// buildOpenVPNClientCCDArgs assembles the COMPLETE openvpn_update_client_ccd
// argument map for an OpenVPN client from DB state and returns the agent that
// owns the client's interface.
//
// Every CCD writer outside the create/update handlers must go through this
// builder. The agent rewrites the CCD file wholesale (tee) and emits push-reset
// as soon as push_routes is present, which discards every server-level push --
// including the interface's `push "dhcp-option DNS ..."`. A payload that carries
// push_routes but omits push_dns / excluded_networks therefore does not merge
// with what is on disk, it erases it: the client ends up on a full tunnel with
// no resolver and without its net_gateway exceptions.
func (g *Gateway) buildOpenVPNClientCCDArgs(ctx context.Context, clientID int) (map[string]interface{}, string, error) {
	db := g.dbManager.GetDB()
	ovRepo := repository.NewOpenVPNSQL(db)

	var clientName, interfaceName, agentID, interfaceRole string
	var assignedIP sql.NullString
	var persistentTunnel bool
	var interfaceID int

	if err := ovRepo.GetClientCCDDetailsRow(ctx, clientID).Scan(
		&clientName, &interfaceName, &agentID, &assignedIP, &persistentTunnel, &interfaceID, &interfaceRole,
	); err != nil {
		return nil, "", fmt.Errorf("client %d CCD details: %w", clientID, err)
	}

	// Get push_routes and iroutes from client
	pushRoutesRaw, iroutesRaw, pushRoutesErr := ovRepo.GetClientPushRoutesAndIroute(ctx, clientID)
	if pushRoutesErr != nil {
		logger.Error("Failed to get push_routes for client %d: %v", clientID, pushRoutesErr)
	}

	// Interface push_routes: the fallback source for an overlay_clients client
	// that carries none of its own. A query error is NOT the same as "interface
	// defines no routes" — falling through would apply the full-tunnel catch-all
	// to an interface that may well define split-tunnel routes, so the CCD is
	// refused instead of guessed.
	ifacePushRoutes, ifaceRoutesErr := ovRepo.GetInterfacePushRoutes(ctx, interfaceID)
	if ifaceRoutesErr != nil && interfaceRole == "overlay_clients" {
		return nil, "", fmt.Errorf("interface %d push_routes: %w", interfaceID, ifaceRoutesErr)
	}

	// Get interface DNS servers and resolve with agent's CoreDNS IP
	pushDNSRaw, _ := ovRepo.GetInterfacePushDNS(ctx, interfaceID)
	var ifacePushDNS []string
	if pushDNSRaw.Valid && pushDNSRaw.String != "" {
		for _, dns := range strings.Split(pushDNSRaw.String, ",") {
			dns = strings.TrimSpace(dns)
			if dns != "" {
				ifacePushDNS = append(ifacePushDNS, dns)
			}
		}
	}
	// Prepend agent's own CoreDNS IP for internal domain resolution
	resolvedDNS := g.resolveOpenVPNPushDNS(ctx, ifacePushDNS, agentID)

	// Get excluded networks
	routingManager := NewOverlayClientRoutingManager(g)
	excludedNetworks, err := routingManager.GetPeerBypassNetworks(ctx, clientID, "excluded")
	if err != nil {
		return nil, "", fmt.Errorf("excluded networks for client %d: %w", clientID, err)
	}

	var excludedCIDRs []string
	for _, n := range excludedNetworks {
		if n.Enabled {
			excludedCIDRs = append(excludedCIDRs, n.Network)
		}
	}

	ccdData := map[string]interface{}{
		"interface_name":    interfaceName,
		"client_name":       clientName,
		"persistent_tunnel": persistentTunnel,
		// interface_role drives the agent's MTU handling and its wide-prefix
		// route guard (overlay_clients need reduced MTU).
		"interface_role": interfaceRole,
	}

	if assignedIP.Valid && assignedIP.String != "" {
		ccdData["assigned_ip"] = assignedIP.String
		for k, v := range g.buildOpenVPNCCDIPv6Fields(ctx, interfaceID, assignedIP.String) {
			ccdData[k] = v
		}
	}
	if pushRoutesRaw.Valid && pushRoutesRaw.String != "" {
		ccdData["push_routes"] = pushRoutesRaw.String
	}
	applyOpenVPNCCDOverlayPushRoutes(ccdData, interfaceRole, ifacePushRoutes.String)
	if iroutesRaw.Valid && iroutesRaw.String != "" {
		ccdData["iroutes"] = iroutesRaw.String
	}
	applyOpenVPNCCDRedirectGateway(ccdData, interfaceName, interfaceRole)
	if len(resolvedDNS) > 0 {
		ccdData["push_dns"] = strings.Join(resolvedDNS, ",")
	}
	if len(excludedCIDRs) > 0 {
		ccdData["excluded_networks"] = strings.Join(excludedCIDRs, ",")
	}

	return ccdData, agentID, nil
}

// triggerExcludedNetworkCCDUpdate fetches excluded networks for an OpenVPN client
// and sends a full CCD update command to the agent so the CCD file includes
// push "route X.X.X.X MASK net_gateway" directives
func (g *Gateway) triggerExcludedNetworkCCDUpdate(ctx context.Context, clientID int) {
	ccdData, agentID, err := g.buildOpenVPNClientCCDArgs(ctx, clientID)
	if err != nil {
		logger.Error("Failed to build CCD update for OpenVPN client %d: %v", clientID, err)
		return
	}
	ccdData["command"] = "openvpn_update_client_ccd"

	if err := g.SendCommandToAgent(agentID, ccdData); err != nil {
		logger.Error("Failed to send excluded network CCD update to agent: %v", err)
	} else {
		logger.Info("Excluded network CCD update sent for client %v", ccdData["client_name"])
	}
}
