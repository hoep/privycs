package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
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

	// 1. Get client and interface details from database. assigned_ip_ipv6
	// is needed so we can emit IPv6 bypass rules later (rules must match
	// the tunnel-assigned source address, not the client's WiFi SLAAC).
	var clientID, interfaceID int
	var interfaceRole string
	var overlayProviderID sql.NullInt64
	var overlayProviderVPNType sql.NullString
	var overlayRoutingPolicy string
	var clientAssignedIPv6 sql.NullString
	var ruleExitID int
	var ruleExitProtocol, ruleRegion string

	ovRepo := repository.NewOpenVPNSQL(db)
	err := ovRepo.GetClientForAutoRoutingRow(ctx, interfaceName, agentID, commonName).Scan(
		&clientID, &interfaceID, &interfaceRole,
		&overlayProviderID, &overlayProviderVPNType, &overlayRoutingPolicy,
		&clientAssignedIPv6, &ruleExitID, &ruleExitProtocol, &ruleRegion,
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

	// The connection status is not touched here: this runs in the background, and
	// the client may be gone again by now.

	// The connect line in the log comes before the client gets its address; the
	// report with the address follows and sets up the routing.
	if virtualAddress == "" {
		logger.Debug("OpenVPN client %s has no address yet, routing follows with the next report", commonName)
		return
	}

	// 2. Check if this is an overlay_clients interface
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

	// The rule of the device counts, like for WireGuard; the rule of the shield is
	// for devices without one. A fixed exit stays, and round robin changes the exit
	// when the interval has passed, not when the device connects.
	var exit *UnifiedExitSelection
	keepsExit := overlayRoutingPolicy == "manual" || overlayRoutingPolicy == "round_robin"
	if keepsExit && ruleExitID == 0 && overlayRoutingPolicy == "round_robin" {
		ruleExitID, ruleExitProtocol = g.firstTurnExit(ctx, int(overlayProviderID.Int64), overlayProviderVPNType.String, ruleRegion)
	}
	if keepsExit && ruleExitID > 0 {
		exit, err = routingEngine.getExitByID(ctx, ruleExitID, ExitProtocol(ruleExitProtocol))
	} else {
		exit, err = routingEngine.SelectExitForClient(
			ctx,
			clientID,
			ClientProtocolOpenVPN,
			agentID,
			UnifiedRoutingPolicy(overlayRoutingPolicy),
			protocolPref,
		)
	}

	if err != nil {
		logger.Error("Failed to select exit for OpenVPN client %d: %v", clientID, err)
		return
	}

	logger.Info("Selected exit for OpenVPN client %d: %s (%s, %s)",
		clientID, exit.ExitName, exit.Protocol, exit.SelectionReason)

	g.applyOpenVPNExit(ctx, openVPNDevice{
		ID: clientID, AgentID: agentID, InterfaceName: interfaceName,
		RealAddress: realAddress, VirtualAddress: virtualAddress, IPv6: clientAssignedIPv6.String,
	}, exit, overlayRoutingPolicy, protocolPref)
}

// openVPNDevice is a connected OpenVPN client whose traffic is sent to an exit.
type openVPNDevice struct {
	ID             int
	AgentID        string
	InterfaceName  string
	RealAddress    string
	VirtualAddress string
	IPv6           string
}

// applyOpenVPNExit stores the exit of an OpenVPN client and has the site use it.
// It reports whether the site did.
func (g *Gateway) applyOpenVPNExit(ctx context.Context, d openVPNDevice, exit *UnifiedExitSelection, policy string, protocolPref ProtocolPreference) bool {
	routingEngine := g.getUnifiedRoutingEngine()

	// Skip dispatch when nothing changed since the last setup. OpenVPN
	// clients see the same reroute-storm pattern as WG/IPSec when the
	// auto-routing fires repeatedly with the same exit decision.
	cacheKey := fmt.Sprintf("ovpn:%d", d.ID)
	if globalOverlayAppliedState.matchesAndApply(cacheKey, appliedRoutingDecision{
		AgentID:      d.AgentID,
		ExitProtocol: string(exit.Protocol),
		ExitID:       exit.ExitID,
		VIPv4:        d.VirtualAddress,
		// OpenVPN v6 VIP not currently tracked here; safe default empty.
	}) {
		logger.Debug("OpenVPN auto-routing skip (unchanged): client %d -> exit %s", d.ID, exit.ExitName)
		return true
	}

	// 7. Store the exit. An existing rule keeps everything else: it may have been
	// changed since the policy was read.
	stored, err := repository.SetOpenVPNClientExit(ctx, g.dbManager.GetDB(), d.ID, exit.ExitID, string(exit.Protocol))
	if err == nil && !stored {
		err = routingEngine.UpdateRoutingRule(
			ctx,
			d.ID,
			ClientProtocolOpenVPN,
			exit.ExitID,
			exit.Protocol,
			UnifiedRoutingPolicy(policy),
			protocolPref,
		)
	}

	if err != nil {
		logger.Error("Failed to update routing rule for OpenVPN client %d: %v", d.ID, err)
		globalOverlayAppliedState.invalidate(cacheKey)
		return false
	}

	// 8. Build and send routing command to agent
	cmd := routingEngine.BuildRoutingCommand(
		d.ID,
		ClientProtocolOpenVPN,
		d.VirtualAddress, // Client's VPN IP
		exit,
	)

	logger.Info("Sending cross-protocol routing command to agent %s: client=%d, exit=%s",
		d.AgentID, d.ID, exit.ExitName)

	response, err := g.SendCommandAndWait(d.AgentID, cmd.Command, map[string]interface{}{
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
		logger.Error("Failed to apply routing for OpenVPN client %d: %v", d.ID, err)
		// Not applied: the next report has to try again instead of skipping.
		globalOverlayAppliedState.invalidate(cacheKey)
		g.logOpenVPNRoutingEvent(ctx, d.AgentID, d.ID, exit.ExitID, string(exit.Protocol), policy, d.RealAddress, false, err.Error())
		// Continue to send bypass networks even if routing fails
		// Bypass networks are independent and should still be applied
	} else {
		logger.Info("Routing applied for OpenVPN client %d: %v", d.ID, response)
		g.logOpenVPNRoutingEvent(ctx, d.AgentID, d.ID, exit.ExitID, string(exit.Protocol), policy, d.RealAddress, true, "")
	}

	applied := err == nil

	// 9. Send bypass networks to agent (like WireGuard does)
	// Bypass networks are routes that should go directly, not through the VPN exit
	// Use a fresh context since the original may have expired due to routing command timeout
	bypassCtx, bypassCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer bypassCancel()

	bypassNetworks, err := g.getOpenVPNClientBypassNetworks(bypassCtx, d.ID)
	if err != nil {
		logger.Error("Bypass networks of OpenVPN client %d not readable, the site keeps its current ones: %v", d.ID, err)
		return applied
	}
	if len(bypassNetworks) > 0 {
		// Strip CIDR suffix from assigned_ip_ipv6 if present; addBypassNetworkRule
		// will re-append /128 itself.
		clientIPv6, _, _ := strings.Cut(d.IPv6, "/")
		bypassCmd := map[string]interface{}{
			"command": "update_overlay_client_bypass_networks",
			"args": map[string]interface{}{
				"client_id":       d.ID,
				"client_protocol": "openvpn",
				"interface_name":  d.InterfaceName,
				"client_ip":       d.VirtualAddress,
				"client_ipv6":     clientIPv6,
				"networks":        bypassNetworks,
			},
		}

		g.sendOverlayRoutingCommand(d.AgentID, bypassCmd)
		logger.Info("Sent %d bypass networks for OpenVPN client %d", len(bypassNetworks), d.ID)
	} else {
		logger.Debug("No bypass networks found for OpenVPN client %d", d.ID)
	}
	return applied
}

// getOpenVPNClientBypassNetworks returns the bypass networks of an OpenVPN
// client: its push_routes and its rows in peer_bypass_networks (VPN Exit
// Routing dialog). The site replaces its rules with this list, so an
// incomplete read is an error.
//
// overlay_bypass_networks is not read here: it belongs to WireGuard interfaces
// only (foreign key), and the OpenVPN interface id would match the networks of
// a WireGuard interface that happens to have the same number.
func (g *Gateway) getOpenVPNClientBypassNetworks(ctx context.Context, clientID int) ([]string, error) {
	networkSet := make(map[string]bool)
	ovRepo := repository.NewOpenVPNSQL(g.dbManager.GetDB())

	var pushRoutes []string
	if err := ovRepo.GetClientPushRoutesRow(ctx, clientID).Scan(pq.Array(&pushRoutes)); err != nil {
		return nil, fmt.Errorf("push routes of client %d: %w", clientID, err)
	}
	for _, route := range pushRoutes {
		if route = strings.TrimSpace(route); route != "" {
			networkSet[route] = true
		}
	}

	rows, err := ovRepo.ListClientPeerBypassNetworksRows(ctx, clientID)
	if err = readRows(rows, err, func() error {
		var network string
		if err := rows.Scan(&network); err != nil {
			return err
		}
		if network != "" {
			networkSet[network] = true
		}
		return nil
	}); err != nil {
		return nil, fmt.Errorf("bypass networks of client %d: %w", clientID, err)
	}

	networks := make([]string, 0, len(networkSet))
	for network := range networkSet {
		networks = append(networks, network)
	}
	return networks, nil
}

// openvpnClockTolerance is how far the clocks of a site and the gateway may be
// apart before one session is taken for two.
const openvpnClockTolerance = 30 * time.Second

// storeOpenVPNClientEvent stores a client connection event. sessionStart is when
// the reported session began, zero when that is not known.
func (g *Gateway) storeOpenVPNClientEvent(eventType, commonName, realAddress, virtualAddress, interfaceName, agentID string, sessionStart time.Time) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Emit connect/disconnect events only on a real state TRANSITION. Agents
	// re-report every currently-connected client on each reconnect/resync (and
	// thus after every gateway restart), which previously produced a duplicate
	// "connected" event for an already-connected client. Skip when the last
	// recorded event for this client+interface is the same type (no transition),
	// unless it is older than the session: then the end of the previous session
	// was never recorded and this is a new one.
	if eventType == "connected" || eventType == "disconnected" {
		g.openvpnEventMu.Lock() // reports of one connect arrive almost together
		defer g.openvpnEventMu.Unlock()
		var lastType string
		var lastAt time.Time
		err := g.dbManager.GetDB().QueryRowContext(ctx,
			`SELECT event_type, created_at FROM openvpn_client_events
			 WHERE common_name = $1 AND interface_name = $2
			 ORDER BY created_at DESC LIMIT 1`,
			commonName, interfaceName).Scan(&lastType, &lastAt)
		if err != nil && err != sql.ErrNoRows {
			return fmt.Errorf("read the last event: %w", err)
		}
		sameSession := sessionStart.IsZero() || lastAt.After(sessionStart.Add(-openvpnClockTolerance))
		if err == nil && lastType == eventType && sameSession {
			logger.Debug("Skipping duplicate OpenVPN %s event for %s on %s (no transition)",
				eventType, commonName, interfaceName)
			return nil
		}
	}

	return repository.NewOpenVPNSQL(g.dbManager.GetDB()).InsertClientEvent(
		ctx, interfaceName, agentID, commonName, eventType, realAddress, virtualAddress,
	)
}

// logOpenVPNRoutingEvent logs routing setup result
func (g *Gateway) logOpenVPNRoutingEvent(ctx context.Context, agentID string, clientID, exitID int, exitProtocol, policy, clientIP string, success bool, errorMsg string) {
	db := g.dbManager.GetDB()

	// Truncate client_ip if too long for IPv6 with port info
	if len(clientIP) > 100 {
		clientIP = clientIP[:100]
	}

	err := repository.NewOpenVPNSQL(db).InsertOpenVPNAutoRoutingEvent(
		ctx, agentID, "openvpn_routing", clientID, exitID, exitProtocol, policy, "openvpn_client_connected", clientIP, success, errorMsg,
	)
	if err != nil {
		logger.Error("Failed to log OpenVPN routing event: %v", err)
	}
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
	_ = repository.NewOpenVPNSQL(g.dbManager.GetDB()).InsertCrossProtocolRerouteEvent(
		ctx,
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
	rows, err := repository.NewOpenVPNSQL(db).ListConnectedOverlayClientsWithoutRoutingRows(ctx)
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
		logger.Debug("[MISSING-ROUTING] No connected OpenVPN clients without routing rules found")
		return 0, nil
	}

	logger.Info("[MISSING-ROUTING] Found %d connected OpenVPN client(s) without routing rules", len(clientsToRoute))

	triggered := 0
	for _, client := range clientsToRoute {
		logger.Info("[MISSING-ROUTING] Triggering routing for OpenVPN client %d (%s) on %s",
			client.ClientID, client.CommonName, client.InterfaceName)

		// Trigger the auto-routing process
		globalOverlayAppliedState.invalidate(fmt.Sprintf("ovpn:%d", client.ClientID))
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
	rows, err := repository.NewOpenVPNSQL(db).ListConnectedOverlayClientsWithRoutingRows(ctx)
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

		// Trigger the auto-routing process to re-apply. The table is gone, so
		// the remembered decision must not count as applied.
		globalOverlayAppliedState.invalidate(fmt.Sprintf("ovpn:%d", client.ClientID))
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
