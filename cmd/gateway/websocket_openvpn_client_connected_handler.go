package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/lib/pq"
)

// ============================================================================
// OPENVPN CLIENT ROUTING LOGIC
// ============================================================================
//
// Contains the routing logic for OpenVPN overlay clients using UnifiedRoutingEngine.
// The actual message handlers are in websocket_openvpn_handlers.go
// (handleOpenVPNClientConnect, handleOpenVPNClientDisconnect).
//
// This file provides:
// - processOpenVPNAutoRouting: Main routing setup for connected clients
// - processOpenVPNAutoRoutingByCommonName: Routing when interface is unknown
// - TriggerMissingOpenVPNRouting: Trigger routing for clients missing rules
// - ProcessCrossProtocolHealthRerouting: Health-based rerouting
//
// Compliance: CLAUDE.md - Gateway-only DB access, WebSocket for agent commands
// ============================================================================

// processOpenVPNAutoRouting handles automatic routing setup for newly connected OpenVPN clients
func (g *Gateway) processOpenVPNAutoRouting(agentID, interfaceName, commonName, realAddress, virtualAddress string) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	// Extract clean IP from OpenVPN real_address format
	// OpenVPN sends various formats:
	// - IPv4:port           -> "192.168.1.1:51820"
	// - udp:[IPv4]:port     -> "udp:192.168.1.1:51820"
	// - udp6:[IPv6]:port    -> "udp6:[2001:db8::1]:41813"
	// - tcp:[IPv4]:port     -> "tcp:192.168.1.1:443"
	// - tcp6:[IPv6]:port    -> "tcp6:[2001:db8::1]:443"
	realAddressForDB := realAddress

	// 1. Remove protocol prefix (udp4:, tcp4:, udp6:, tcp6:, udp:, tcp:)
	if idx := strings.Index(realAddressForDB, ":"); idx != -1 {
		prefix := realAddressForDB[:idx]
		if prefix == "udp" || prefix == "udp4" || prefix == "udp6" || prefix == "tcp" || prefix == "tcp4" || prefix == "tcp6" {
			realAddressForDB = realAddressForDB[idx+1:]
		}
	}

	// 2. Handle IPv6 in brackets: [IPv6]:port -> IPv6
	if strings.HasPrefix(realAddressForDB, "[") {
		if endBracket := strings.Index(realAddressForDB, "]"); endBracket != -1 {
			realAddressForDB = realAddressForDB[1:endBracket]
		}
	} else {
		// 3. Handle IPv4:port format (no brackets)
		if idx := strings.LastIndex(realAddressForDB, ":"); idx != -1 {
			// Only strip if this is IPv4 (no other colons before the last one)
			if !strings.Contains(realAddressForDB[:idx], ":") {
				realAddressForDB = realAddressForDB[:idx]
			}
		}
	}

	logger.Debug("[OpenVPN] Extracted IP from real_address: '%s' -> '%s'", realAddress, realAddressForDB)

	// 1. Get client and interface details from database. assigned_ip_ipv6
	// is needed so we can emit IPv6 bypass rules later (rules must match
	// the tunnel-assigned source address, not the client's WiFi SLAAC).
	var clientID, interfaceID int
	var interfaceRole string
	var overlayProviderID sql.NullInt64
	var overlayProviderVPNType sql.NullString
	var overlayRoutingPolicy string
	var clientAssignedIPv6 sql.NullString

	err := db.QueryRowContext(ctx, `
		SELECT
			c.id,
			i.id,
			i.interface_role,
			i.overlay_provider_interface_id,
			i.overlay_provider_vpn_type,
			COALESCE(i.overlay_routing_policy, 'lowest_latency'),
			c.assigned_ip_ipv6::text
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE i.interface_name = $1 AND i.agent_id = $2 AND c.certificate_cn = $3
	`, interfaceName, agentID, commonName).Scan(
		&clientID, &interfaceID, &interfaceRole,
		&overlayProviderID, &overlayProviderVPNType, &overlayRoutingPolicy,
		&clientAssignedIPv6,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			logger.Warning("OpenVPN client not found: interface=%s, cn=%s", interfaceName, commonName)
		} else {
			logger.Error("Failed to query OpenVPN client: %v", err)
		}
		return
	}

	logger.Debug("Found OpenVPN client: id=%d, interface_id=%d, role=%s", clientID, interfaceID, interfaceRole)

	// 2. Update client connection status
	_, err = db.ExecContext(ctx, `
		UPDATE openvpn_clients
		SET is_connected = true,
			real_address = $1,
			virtual_address = $2,
			connected_since = NOW(),
			last_ref = NOW(),
			updated_at = NOW()
		WHERE id = $3
	`, realAddressForDB, virtualAddress, clientID)

	if err != nil {
		logger.Error("Failed to update OpenVPN client status: %v", err)
	}

	// 3. Check if this is an overlay_clients interface
	if interfaceRole != "overlay_clients" {
		logger.Debug("OpenVPN interface %s is not overlay_clients (role=%s), skipping auto-routing",
			interfaceName, interfaceRole)
		return
	}

	// 4. Check if overlay provider is configured
	if !overlayProviderID.Valid {
		logger.Warning("No overlay provider configured for OpenVPN interface %s", interfaceName)
		return
	}

	logger.Info("Auto-routing OpenVPN client %d (%s): policy=%s, provider_type=%s",
		clientID, commonName, overlayRoutingPolicy, overlayProviderVPNType.String)

	// 5. Determine protocol preference from overlay_provider_vpn_type
	protocolPref := PreferAny
	if overlayProviderVPNType.Valid {
		if overlayProviderVPNType.String == "wireguard" {
			protocolPref = PreferWireGuard
		} else if overlayProviderVPNType.String == "openvpn" {
			protocolPref = PreferOpenVPN
		}
	}

	// 6. Use UnifiedRoutingEngine for exit selection
	routingEngine := g.getUnifiedRoutingEngine()
	if routingEngine == nil {
		logger.Error("UnifiedRoutingEngine not available")
		return
	}

	exit, err := routingEngine.SelectExitForClient(
		ctx,
		clientID,
		ClientProtocolOpenVPN,
		agentID,
		UnifiedRoutingPolicy(overlayRoutingPolicy),
		protocolPref,
	)

	if err != nil {
		logger.Error("Failed to select exit for OpenVPN client %d: %v", clientID, err)
		return
	}

	logger.Info("Selected exit for OpenVPN client %d: %s (%s, %s)",
		clientID, exit.ExitName, exit.Protocol, exit.SelectionReason)

	// Skip dispatch when nothing changed since the last setup. OpenVPN
	// clients see the same reroute-storm pattern as WG/IPSec when the
	// auto-routing fires repeatedly with the same exit decision.
	cacheKey := fmt.Sprintf("ovpn:%d", clientID)
	if globalOverlayAppliedState.matchesAndApply(cacheKey, appliedRoutingDecision{
		AgentID:      agentID,
		ExitProtocol: string(exit.Protocol),
		ExitID:       exit.ExitID,
		VIPv4:        virtualAddress,
		// OpenVPN v6 VIP not currently tracked here; safe default empty.
	}) {
		logger.Debug("OpenVPN auto-routing skip (unchanged): client %d -> exit %s", clientID, exit.ExitName)
		return
	}

	// 7. Update routing rule in database
	err = routingEngine.UpdateRoutingRule(
		ctx,
		clientID,
		ClientProtocolOpenVPN,
		exit.ExitID,
		exit.Protocol,
		UnifiedRoutingPolicy(overlayRoutingPolicy),
		protocolPref,
	)

	if err != nil {
		logger.Error("Failed to update routing rule for OpenVPN client %d: %v", clientID, err)
		return
	}

	// 8. Build and send routing command to agent
	cmd := routingEngine.BuildRoutingCommand(
		clientID,
		ClientProtocolOpenVPN,
		virtualAddress, // Client's VPN IP
		exit,
	)

	logger.Info("Sending cross-protocol routing command to agent %s: client=%d, exit=%s",
		agentID, clientID, exit.ExitName)

	response, err := g.SendCommandAndWait(agentID, cmd.Command, map[string]interface{}{
		"client_id":       cmd.ClientID,
		"client_protocol": cmd.ClientProtocol,
		"client_network":  cmd.ClientNetwork,
		"exit_id":         cmd.ExitID,
		"exit_protocol":   cmd.ExitProtocol,
		"namespace":       cmd.Namespace,
		"veth_host":       cmd.VethHost,
		"veth_ns":         cmd.VethNs,
		"veth_subnet":     cmd.VethSubnet,
		"tunnel_ip":       cmd.TunnelIP,
		"overlay_mtu":     cmd.OverlayMTU,
		"request_id":      cmd.RequestID,
	}, 60*time.Second)

	if err != nil {
		logger.Error("Failed to apply routing for OpenVPN client %d: %v", clientID, err)
		g.logOpenVPNRoutingEvent(ctx, agentID, clientID, exit.ExitID, string(exit.Protocol), overlayRoutingPolicy, realAddress, false, err.Error())
		// Continue to send bypass networks even if routing fails
		// Bypass networks are independent and should still be applied
	} else {
		logger.Info("Routing applied for OpenVPN client %d: %v", clientID, response)
		g.logOpenVPNRoutingEvent(ctx, agentID, clientID, exit.ExitID, string(exit.Protocol), overlayRoutingPolicy, realAddress, true, "")
	}

	// 9. Send bypass networks to agent (like WireGuard does)
	// Bypass networks are routes that should go directly, not through the VPN exit
	// Use a fresh context since the original may have expired due to routing command timeout
	bypassCtx, bypassCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer bypassCancel()

	bypassNetworks := g.getOpenVPNClientBypassNetworks(bypassCtx, clientID, interfaceID)
	if len(bypassNetworks) > 0 {
		// Strip CIDR suffix from assigned_ip_ipv6 if present; addBypassNetworkRule
		// will re-append /128 itself.
		clientIPv6 := ""
		if clientAssignedIPv6.Valid {
			clientIPv6 = clientAssignedIPv6.String
			if idx := strings.Index(clientIPv6, "/"); idx != -1 {
				clientIPv6 = clientIPv6[:idx]
			}
		}
		bypassCmd := map[string]interface{}{
			"command": "update_overlay_client_bypass_networks",
			"args": map[string]interface{}{
				"client_id":       clientID,
				"client_protocol": "openvpn",
				"interface_name":  interfaceName,
				"client_ip":       virtualAddress,
				"client_ipv6":     clientIPv6,
				"networks":        bypassNetworks,
			},
		}

		g.sendOverlayRoutingCommand(agentID, bypassCmd)
		logger.Info("Sent %d bypass networks for OpenVPN client %d", len(bypassNetworks), clientID)
	} else {
		logger.Debug("No bypass networks found for OpenVPN client %d", clientID)
	}
}

// getOpenVPNClientBypassNetworks retrieves all bypass networks for an OpenVPN client
// This includes:
// 1. Client-level push_routes from openvpn_clients table
// 2. Interface-level bypass networks from overlay_bypass_networks table
// 3. Client-level bypass networks from peer_bypass_networks table (VPN Exit Routing modal)
func (g *Gateway) getOpenVPNClientBypassNetworks(ctx context.Context, clientID, interfaceID int) []string {
	db := g.dbManager.GetDB()
	networkSet := make(map[string]bool)

	// 1. Get client-level push_routes (bypass networks from openvpn_clients)
	var pushRoutes []string
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(push_routes, '{}')
		FROM openvpn_clients
		WHERE id = $1
	`, clientID).Scan(pq.Array(&pushRoutes))
	if err == nil {
		for _, route := range pushRoutes {
			route = strings.TrimSpace(route)
			if route != "" {
				networkSet[route] = true
			}
		}
	}

	// 2. Get interface-level bypass networks from overlay_bypass_networks table
	rows, err := db.QueryContext(ctx, `
		SELECT network::text
		FROM overlay_bypass_networks
		WHERE interface_id = $1 AND enabled = true
		ORDER BY priority ASC
	`, interfaceID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var network string
			if err := rows.Scan(&network); err == nil && network != "" {
				networkSet[network] = true
			}
		}
	}

	// 3. Get client-level bypass networks from peer_bypass_networks table
	// These are configured via the VPN Exit Routing modal in the UI
	peerRows, err := db.QueryContext(ctx, `
		SELECT network
		FROM peer_bypass_networks
		WHERE openvpn_client_id = $1 AND enabled = true
		ORDER BY priority ASC
	`, clientID)
	if err == nil {
		defer peerRows.Close()
		for peerRows.Next() {
			var network string
			if err := peerRows.Scan(&network); err == nil && network != "" {
				networkSet[network] = true
			}
		}
	}

	// Convert to slice
	networks := make([]string, 0, len(networkSet))
	for network := range networkSet {
		networks = append(networks, network)
	}

	return networks
}

// storeOpenVPNClientEvent stores a client connection event
func (g *Gateway) storeOpenVPNClientEvent(eventType, commonName, realAddress, virtualAddress, interfaceName, agentID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	_, err := db.ExecContext(ctx, `
		INSERT INTO openvpn_client_events (
			interface_name, agent_id, common_name, event_type,
			real_address, virtual_address, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, NOW())
	`, interfaceName, agentID, commonName, eventType, realAddress, virtualAddress)

	return err
}

// logOpenVPNRoutingEvent logs routing setup result
func (g *Gateway) logOpenVPNRoutingEvent(ctx context.Context, agentID string, clientID, exitID int, exitProtocol, policy, clientIP string, success bool, errorMsg string) {
	db := g.dbManager.GetDB()

	// Truncate client_ip if too long for IPv6 with port info
	if len(clientIP) > 100 {
		clientIP = clientIP[:100]
	}

	_, err := db.ExecContext(ctx, `
		INSERT INTO routing_events (
			agent_id,
			event_type,
			openvpn_client_id,
			exit_peer_id,
			exit_protocol,
			routing_policy,
			trigger_type,
			client_ip,
			success,
			error_message,
			created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW())
	`, agentID, "openvpn_routing", clientID, exitID, exitProtocol, policy, "openvpn_client_connected", clientIP, success, errorMsg)

	if err != nil {
		logger.Error("Failed to log OpenVPN routing event: %v", err)
	}
}

// processOpenVPNAutoRoutingByCommonName handles auto-routing when interface_name is unknown
// It looks up the client by common_name across all interfaces for the agent
func (g *Gateway) processOpenVPNAutoRoutingByCommonName(agentID, commonName, realAddress, virtualAddress string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	// Query to find the client and interface by common_name across all interfaces for this agent
	var clientID, interfaceID int
	var interfaceName, interfaceRole string
	var overlayProviderID sql.NullInt64
	var overlayProviderVPNType sql.NullString
	var overlayRoutingPolicy string

	err := db.QueryRowContext(ctx, `
		SELECT
			c.id,
			i.id,
			i.interface_name,
			i.interface_role,
			i.overlay_provider_interface_id,
			i.overlay_provider_vpn_type,
			COALESCE(i.overlay_routing_policy, 'lowest_latency')
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE i.agent_id = $1 AND c.certificate_cn = $2
		ORDER BY c.updated_at DESC
		LIMIT 1
	`, agentID, commonName).Scan(
		&clientID, &interfaceID, &interfaceName, &interfaceRole,
		&overlayProviderID, &overlayProviderVPNType, &overlayRoutingPolicy,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			logger.Warning("OpenVPN client not found by common_name: cn=%s, agent=%s", commonName, agentID)
		} else {
			logger.Error("Failed to query OpenVPN client by common_name: %v", err)
		}
		return
	}

	logger.Debug("Found OpenVPN client by common_name: id=%d, interface=%s, role=%s", clientID, interfaceName, interfaceRole)

	// Delegate to the main auto-routing function now that we have the interface name
	g.processOpenVPNAutoRouting(agentID, interfaceName, commonName, realAddress, virtualAddress)
}

// getUnifiedRoutingEngine returns the UnifiedRoutingEngine instance
func (g *Gateway) getUnifiedRoutingEngine() *UnifiedRoutingEngine {
	// Check if already cached
	if g.unifiedRoutingEngine != nil {
		return g.unifiedRoutingEngine
	}

	// Create new instance
	g.unifiedRoutingEngine = NewUnifiedRoutingEngine(g.dbManager.GetDB)
	return g.unifiedRoutingEngine
}

// ============================================================================
// CROSS-PROTOCOL HEALTH REROUTING
// ============================================================================

// ProcessCrossProtocolHealthRerouting finds clients on unhealthy exits and reroutes them
// This method is called periodically to handle both WireGuard and OpenVPN clients
func (g *Gateway) ProcessCrossProtocolHealthRerouting() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	routingEngine := g.getUnifiedRoutingEngine()
	if routingEngine == nil {
		logger.Error("[HEALTH-REROUTE] UnifiedRoutingEngine not available")
		return
	}

	// Find all clients on unhealthy exits (both WireGuard and OpenVPN)
	unhealthyClients, err := routingEngine.FindClientsOnUnhealthyExits(ctx)
	if err != nil {
		logger.Error("[HEALTH-REROUTE] Failed to find clients on unhealthy exits: %v", err)
		return
	}

	if len(unhealthyClients) == 0 {
		return // No clients need rerouting
	}

	logger.Info("[HEALTH-REROUTE] Found %d client(s) on unhealthy exits", len(unhealthyClients))

	rerouted := 0
	for _, client := range unhealthyClients {
		if err := g.rerouteUnhealthyClient(ctx, routingEngine, &client); err != nil {
			logger.Error("[HEALTH-REROUTE] Failed to reroute client %d (%s): %v",
				client.ClientID, client.ClientName, err)
		} else {
			rerouted++
		}
	}

	if rerouted > 0 {
		logger.Info("[HEALTH-REROUTE] Rerouted %d client(s) from unhealthy exits", rerouted)
	}
}

// rerouteUnhealthyClient reroutes a single client from an unhealthy exit to a healthy one
func (g *Gateway) rerouteUnhealthyClient(
	ctx context.Context,
	routingEngine *UnifiedRoutingEngine,
	client *UnhealthyExitClient,
) error {
	// Determine protocol preference (prefer same protocol as current exit if possible)
	protocolPref := PreferAny
	if client.CurrentExitProtocol != "" {
		switch ExitProtocol(client.CurrentExitProtocol) {
		case ExitProtocolWireGuard:
			protocolPref = PreferWireGuard
		case ExitProtocolOpenVPN:
			protocolPref = PreferOpenVPN
		}
	}

	// Select a new healthy exit
	exit, err := routingEngine.SelectExitForClient(
		ctx,
		client.ClientID,
		client.ClientProtocol,
		client.AgentID,
		UnifiedRoutingPolicy(client.RoutingPolicy),
		protocolPref,
	)
	if err != nil {
		return fmt.Errorf("failed to select healthy exit: %w", err)
	}

	logger.Info("[HEALTH-REROUTE] Rerouting %s client %d (%s): unhealthy %s → healthy %s (%s)",
		client.ClientProtocol, client.ClientID, client.ClientName,
		client.CurrentExitName, exit.ExitName, exit.Protocol)

	// Update routing rule in database
	err = routingEngine.UpdateRoutingRule(
		ctx,
		client.ClientID,
		client.ClientProtocol,
		exit.ExitID,
		exit.Protocol,
		UnifiedRoutingPolicy(client.RoutingPolicy),
		protocolPref,
	)
	if err != nil {
		return fmt.Errorf("failed to update routing rule: %w", err)
	}

	// Build and send routing command to agent
	cmd := routingEngine.BuildRoutingCommand(
		client.ClientID,
		client.ClientProtocol,
		client.ClientNetwork,
		exit,
	)

	result, err := g.SendCommandAndWait(client.AgentID, cmd.Command, map[string]interface{}{
		"client_id":       cmd.ClientID,
		"client_protocol": cmd.ClientProtocol,
		"client_network":  cmd.ClientNetwork,
		"exit_id":         cmd.ExitID,
		"exit_protocol":   cmd.ExitProtocol,
		"namespace":       cmd.Namespace,
		"veth_host":       cmd.VethHost,
		"veth_ns":         cmd.VethNs,
		"veth_subnet":     cmd.VethSubnet,
		"tunnel_ip":       cmd.TunnelIP,
		"overlay_mtu":     cmd.OverlayMTU,
		"request_id":      cmd.RequestID,
		"trigger_reason":  "unhealthy_exit",
	}, 15*time.Second)

	if err != nil {
		return fmt.Errorf("agent command failed: %w", err)
	}

	// Check command result
	success, ok := result["success"].(bool)
	if !ok || !success {
		errorMsg := "unknown error"
		if errStr, ok := result["error"].(string); ok {
			errorMsg = errStr
		}
		return fmt.Errorf("agent reroute failed: %s", errorMsg)
	}

	// Log the reroute event
	db := g.dbManager.GetDB()
	_, _ = db.ExecContext(ctx, `
		INSERT INTO routing_events (
			agent_id, peer_id, openvpn_client_id, exit_peer_id, exit_protocol,
			routing_policy, trigger_type, event_type, success, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, 'unhealthy_exit', 'reroute', true, NOW())
	`,
		client.AgentID,
		sql.NullInt64{Int64: int64(client.ClientID), Valid: client.ClientProtocol == ClientProtocolWireGuard},
		sql.NullInt64{Int64: int64(client.ClientID), Valid: client.ClientProtocol == ClientProtocolOpenVPN},
		exit.ExitID,
		string(exit.Protocol),
		client.RoutingPolicy,
	)

	logger.Info("[HEALTH-REROUTE] Successfully rerouted %s client %d (%s) to %s (%s)",
		client.ClientProtocol, client.ClientID, client.ClientName, exit.ExitName, exit.Protocol)

	return nil
}

// ============================================================================
// MISSING ROUTING TRIGGER FOR CONNECTED CLIENTS
// ============================================================================

// TriggerMissingOpenVPNRouting finds connected OpenVPN clients on overlay_clients
// interfaces that don't have routing rules and triggers auto-routing for them.
// This is useful when switching from Shield-Provider Link to Overlay Client Routing
// for already connected clients.
func (g *Gateway) TriggerMissingOpenVPNRouting() (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	// Find connected OpenVPN clients on overlay_clients interfaces
	// that don't have routing rules
	rows, err := db.QueryContext(ctx, `
		SELECT
			c.id AS client_id,
			c.certificate_cn AS common_name,
			c.real_address,
			c.virtual_address::text,
			i.interface_name,
			i.agent_id,
			COALESCE(i.overlay_routing_policy, 'lowest_latency'),
			i.overlay_provider_interface_id,
			i.overlay_provider_vpn_type
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		LEFT JOIN peer_routing_rules r ON r.openvpn_client_id = c.id AND r.enabled = true
		WHERE i.interface_role = 'overlay_clients'
		  AND i.overlay_provider_interface_id IS NOT NULL
		  AND c.is_connected = true
		  AND r.id IS NULL
	`)
	if err != nil {
		return 0, fmt.Errorf("failed to query connected clients without routing: %w", err)
	}
	defer rows.Close()

	var clientsToRoute []struct {
		ClientID               int
		CommonName             string
		RemoteAddress          string
		VirtualAddress         string
		InterfaceName          string
		AgentID                string
		RoutingPolicy          string
		OverlayProviderID      int
		OverlayProviderVPNType string
	}

	for rows.Next() {
		var client struct {
			ClientID               int
			CommonName             string
			RemoteAddress          string
			VirtualAddress         string
			InterfaceName          string
			AgentID                string
			RoutingPolicy          string
			OverlayProviderID      int
			OverlayProviderVPNType string
		}

		var remoteAddr, virtualAddr sql.NullString
		var providerID sql.NullInt64
		var providerType sql.NullString

		err := rows.Scan(
			&client.ClientID,
			&client.CommonName,
			&remoteAddr,
			&virtualAddr,
			&client.InterfaceName,
			&client.AgentID,
			&client.RoutingPolicy,
			&providerID,
			&providerType,
		)
		if err != nil {
			logger.Error("[MISSING-ROUTING] Failed to scan client: %v", err)
			continue
		}

		if remoteAddr.Valid {
			client.RemoteAddress = remoteAddr.String
		}
		if virtualAddr.Valid {
			client.VirtualAddress = virtualAddr.String
		}
		if providerID.Valid {
			client.OverlayProviderID = int(providerID.Int64)
		}
		if providerType.Valid {
			client.OverlayProviderVPNType = providerType.String
		}

		clientsToRoute = append(clientsToRoute, client)
	}

	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("error iterating clients: %w", err)
	}

	if len(clientsToRoute) == 0 {
		logger.Info("[MISSING-ROUTING] No connected OpenVPN clients without routing rules found")
		return 0, nil
	}

	logger.Info("[MISSING-ROUTING] Found %d connected OpenVPN client(s) without routing rules", len(clientsToRoute))

	triggered := 0
	for _, client := range clientsToRoute {
		logger.Info("[MISSING-ROUTING] Triggering routing for OpenVPN client %d (%s) on %s",
			client.ClientID, client.CommonName, client.InterfaceName)

		// Trigger the auto-routing process
		go g.processOpenVPNAutoRouting(
			client.AgentID,
			client.InterfaceName,
			client.CommonName,
			client.RemoteAddress,
			client.VirtualAddress,
		)
		triggered++
	}

	return triggered, nil
}

// ============================================================================
// REPAIR EMPTY ROUTING TABLES FOR CONNECTED CLIENTS
// ============================================================================

// RepairEmptyOpenVPNRoutingTables finds connected OpenVPN clients that have
// routing rules in the database but empty routing tables in the kernel.
// This can happen when:
// - The exit namespace wasn't ready when routing was first applied
// - The system was rebooted and routing tables weren't persisted
// - There was a transient error during initial routing setup
//
// This function re-applies routing for all affected clients.
func (g *Gateway) RepairEmptyOpenVPNRoutingTables() (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	// Find connected OpenVPN clients on overlay_clients interfaces
	// that HAVE routing rules (unlike TriggerMissingOpenVPNRouting which finds those WITHOUT)
	rows, err := db.QueryContext(ctx, `
		SELECT
			c.id AS client_id,
			c.certificate_cn AS common_name,
			c.real_address,
			c.virtual_address::text,
			i.interface_name,
			i.agent_id,
			COALESCE(i.overlay_routing_policy, 'lowest_latency'),
			i.overlay_provider_interface_id,
			i.overlay_provider_vpn_type,
			r.routing_provider_peer_id,
			r.exit_protocol
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		JOIN peer_routing_rules r ON r.openvpn_client_id = c.id AND r.enabled = true
		WHERE i.interface_role = 'overlay_clients'
		  AND i.overlay_provider_interface_id IS NOT NULL
		  AND c.is_connected = true
		  AND r.routing_provider_peer_id IS NOT NULL
	`)
	if err != nil {
		return 0, fmt.Errorf("failed to query connected clients with routing: %w", err)
	}
	defer rows.Close()

	type clientToRepair struct {
		ClientID               int
		CommonName             string
		RemoteAddress          string
		VirtualAddress         string
		InterfaceName          string
		AgentID                string
		RoutingPolicy          string
		OverlayProviderID      int
		OverlayProviderVPNType string
		ExitPeerID             int
		ExitProtocol           string
	}

	var clientsToCheck []clientToRepair

	for rows.Next() {
		var client clientToRepair
		var remoteAddr, virtualAddr sql.NullString
		var providerID, exitPeerID sql.NullInt64
		var providerType, exitProtocol sql.NullString

		err := rows.Scan(
			&client.ClientID,
			&client.CommonName,
			&remoteAddr,
			&virtualAddr,
			&client.InterfaceName,
			&client.AgentID,
			&client.RoutingPolicy,
			&providerID,
			&providerType,
			&exitPeerID,
			&exitProtocol,
		)
		if err != nil {
			logger.Error("[REPAIR-ROUTING] Failed to scan client: %v", err)
			continue
		}

		if remoteAddr.Valid {
			client.RemoteAddress = remoteAddr.String
		}
		if virtualAddr.Valid {
			client.VirtualAddress = virtualAddr.String
		}
		if providerID.Valid {
			client.OverlayProviderID = int(providerID.Int64)
		}
		if providerType.Valid {
			client.OverlayProviderVPNType = providerType.String
		}
		if exitPeerID.Valid {
			client.ExitPeerID = int(exitPeerID.Int64)
		}
		if exitProtocol.Valid {
			client.ExitProtocol = exitProtocol.String
		}

		clientsToCheck = append(clientsToCheck, client)
	}

	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("error iterating clients: %w", err)
	}

	if len(clientsToCheck) == 0 {
		logger.Debug("[REPAIR-ROUTING] No connected OpenVPN clients with routing rules found")
		return 0, nil
	}

	logger.Info("[REPAIR-ROUTING] Checking %d connected OpenVPN client(s) for empty routing tables", len(clientsToCheck))

	// Check each client's routing table and repair if empty
	repaired := 0
	for _, client := range clientsToCheck {
		// Calculate the routing table number for this client
		tableNum := 5000 + client.ClientID

		// Check if agent is connected
		agent := g.GetAgentByID(client.AgentID)
		if agent == nil {
			logger.Warning("[REPAIR-ROUTING] Agent %s not connected, skipping client %d", client.AgentID, client.ClientID)
			continue
		}

		// Check if routing table has routes
		checkResult, err := g.SendCommandAndWait(client.AgentID, "check_routing_table_empty", map[string]interface{}{
			"table_num": tableNum,
		}, 5*time.Second)

		if err != nil {
			logger.Warning("[REPAIR-ROUTING] Failed to check routing table for client %d: %v", client.ClientID, err)
			// Assume table is empty and try to repair
		}

		isEmpty := true
		if checkResult != nil {
			if empty, ok := checkResult["is_empty"].(bool); ok {
				isEmpty = empty
			}
		}

		if !isEmpty {
			logger.Debug("[REPAIR-ROUTING] Client %d (%s) routing table %d is not empty, skipping",
				client.ClientID, client.CommonName, tableNum)
			continue
		}

		// Table is empty - re-apply routing
		logger.Info("[REPAIR-ROUTING] Repairing empty routing table for OpenVPN client %d (%s) on %s",
			client.ClientID, client.CommonName, client.InterfaceName)

		// Trigger the auto-routing process to re-apply
		g.processOpenVPNAutoRouting(
			client.AgentID,
			client.InterfaceName,
			client.CommonName,
			client.RemoteAddress,
			client.VirtualAddress,
		)
		repaired++
	}

	if repaired > 0 {
		logger.Info("[REPAIR-ROUTING] Repaired routing for %d OpenVPN client(s)", repaired)
	}

	return repaired, nil
}
