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
// OPENVPN CLIENT CONNECTED HANDLER
// ============================================================================
//
// Handles openvpn_client_connected events from agents and triggers auto-routing
// for OpenVPN overlay clients using the UnifiedRoutingEngine.
//
// This enables cross-protocol routing where OpenVPN clients can be routed
// through either WireGuard or OpenVPN overlay exits.
//
// Compliance: CLAUDE.md - Gateway-only DB access, WebSocket for agent commands
// ============================================================================

// handleOpenVPNClientConnected processes openvpn_client_connected events from agent
func (g *Gateway) handleOpenVPNClientConnected(agent *AgentConnection, msg GatewayMessage) {
	// Extract required fields
	interfaceName, ok := msg.Data["interface_name"].(string)
	if !ok || interfaceName == "" {
		logger.Error("Invalid openvpn_client_connected message - missing interface_name")
		return
	}

	commonName, ok := msg.Data["common_name"].(string)
	if !ok || commonName == "" {
		logger.Error("Invalid openvpn_client_connected message - missing common_name")
		return
	}

	realAddress, _ := msg.Data["real_address"].(string)
	virtualAddress, _ := msg.Data["virtual_address"].(string)

	logger.Info("OpenVPN client connected: interface=%s, cn=%s, real=%s, virtual=%s",
		interfaceName, commonName, realAddress, virtualAddress)

	// Store activity event
	go func() {
		if err := g.storeOpenVPNClientEvent(
			"connected",
			commonName,
			realAddress,
			virtualAddress,
			interfaceName,
			agent.ID,
		); err != nil {
			logger.Error("Failed to store OpenVPN client connected event: %v", err)
		}
	}()

	// Process auto-routing in background
	go g.processOpenVPNAutoRouting(agent.ID, interfaceName, commonName, realAddress, virtualAddress)
}

// handleOpenVPNClientDisconnected processes openvpn_client_disconnected events
func (g *Gateway) handleOpenVPNClientDisconnected(agent *AgentConnection, msg GatewayMessage) {
	interfaceName, _ := msg.Data["interface_name"].(string)
	commonName, _ := msg.Data["common_name"].(string)
	bytesReceived, _ := msg.Data["bytes_received"].(float64)
	bytesSent, _ := msg.Data["bytes_sent"].(float64)
	duration, _ := msg.Data["duration_seconds"].(float64)

	logger.Info("OpenVPN client disconnected: interface=%s, cn=%s, duration=%ds, rx=%d, tx=%d",
		interfaceName, commonName, int(duration), int64(bytesReceived), int64(bytesSent))

	// Update client status in database
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		db := g.dbManager.GetDB()
		_, err := db.ExecContext(ctx, `
			UPDATE openvpn_clients
			SET is_connected = false,
				bytes_received = $1,
				bytes_sent = $2,
				last_ref = NOW(),
				updated_at = NOW()
			WHERE certificate_cn = $3
			  AND interface_id IN (
				SELECT id FROM openvpn_interfaces
				WHERE interface_name = $4 AND agent_id = $5
			  )
		`, int64(bytesReceived), int64(bytesSent), commonName, interfaceName, agent.ID)

		if err != nil {
			logger.Error("Failed to update disconnected OpenVPN client: %v", err)
		}
	}()
}

// processOpenVPNAutoRouting handles automatic routing setup for newly connected OpenVPN clients
func (g *Gateway) processOpenVPNAutoRouting(agentID, interfaceName, commonName, realAddress, virtualAddress string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	// Strip port from real_address if present (OpenVPN sends IP:port format)
	// The inet type in PostgreSQL doesn't accept ports
	realAddressForDB := realAddress
	if idx := strings.LastIndex(realAddressForDB, ":"); idx != -1 {
		// Check if this looks like an IPv6 address or IP:port
		if !strings.Contains(realAddressForDB[:idx], ":") {
			// It's IPv4:port format, strip the port
			realAddressForDB = realAddressForDB[:idx]
		}
	}

	// 1. Get client and interface details from database
	var clientID, interfaceID int
	var interfaceRole string
	var overlayProviderID sql.NullInt64
	var overlayProviderVPNType sql.NullString
	var overlayRoutingPolicy string

	err := db.QueryRowContext(ctx, `
		SELECT
			c.id,
			i.id,
			i.interface_role,
			i.overlay_provider_interface_id,
			i.overlay_provider_vpn_type,
			COALESCE(i.overlay_routing_policy, 'manual')
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE i.interface_name = $1 AND i.agent_id = $2 AND c.certificate_cn = $3
	`, interfaceName, agentID, commonName).Scan(
		&clientID, &interfaceID, &interfaceRole,
		&overlayProviderID, &overlayProviderVPNType, &overlayRoutingPolicy,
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
	}, 30*time.Second)

	if err != nil {
		logger.Error("Failed to apply routing for OpenVPN client %d: %v", clientID, err)
		g.logOpenVPNRoutingEvent(ctx, clientID, exit.ExitID, string(exit.Protocol), overlayRoutingPolicy, realAddress, false, err.Error())
		// Continue to send bypass networks even if routing fails
		// Bypass networks are independent and should still be applied
	} else {
		logger.Info("Routing applied for OpenVPN client %d: %v", clientID, response)
		g.logOpenVPNRoutingEvent(ctx, clientID, exit.ExitID, string(exit.Protocol), overlayRoutingPolicy, realAddress, true, "")
	}

	// 9. Send bypass networks to agent (like WireGuard does)
	// Bypass networks are routes that should go directly, not through the VPN exit
	// Use a fresh context since the original may have expired due to routing command timeout
	bypassCtx, bypassCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer bypassCancel()

	bypassNetworks := g.getOpenVPNClientBypassNetworks(bypassCtx, clientID, interfaceID)
	if len(bypassNetworks) > 0 {
		bypassCmd := map[string]interface{}{
			"command": "update_overlay_client_bypass_networks",
			"args": map[string]interface{}{
				"client_id":       clientID,
				"client_protocol": "openvpn",
				"interface_name":  interfaceName,
				"client_ip":       virtualAddress,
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
func (g *Gateway) logOpenVPNRoutingEvent(ctx context.Context, clientID, exitID int, exitProtocol, policy, clientIP string, success bool, errorMsg string) {
	db := g.dbManager.GetDB()

	_, err := db.ExecContext(ctx, `
		INSERT INTO routing_events (
			openvpn_client_id,
			exit_peer_id,
			exit_protocol,
			routing_policy,
			trigger_type,
			client_ip,
			success,
			error_message,
			created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
	`, clientID, exitID, exitProtocol, policy, "openvpn_client_connected", clientIP, success, errorMsg)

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
			COALESCE(i.overlay_routing_policy, 'manual')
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
			COALESCE(i.overlay_routing_policy, 'manual'),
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
