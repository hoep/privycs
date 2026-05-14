package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// handlePeerConnected processes peer_connected events from agent for auto-routing
func (g *Gateway) handlePeerConnected(agent *AgentConnection, msg GatewayMessage) {
	interfaceName, ok := msg.Data["interface_name"].(string)
	if !ok || interfaceName == "" {
		logger.Error("Invalid peer_connected message - missing interface_name")
		return
	}

	peerPublicKey, ok := msg.Data["peer_public_key"].(string)
	if !ok || peerPublicKey == "" {
		logger.Error("Invalid peer_connected message - missing peer_public_key")
		return
	}

	endpointIP, ok := msg.Data["endpoint_ip"].(string)
	if !ok || endpointIP == "" {
		logger.Error("Invalid peer_connected message - missing endpoint_ip")
		return
	}

	logger.Info("Peer connected event: interface=%s, endpoint=%s", interfaceName, endpointIP)

	// Broadcast to frontend immediately (real-time notification)
	allowedIPsData, _ := msg.Data["allowed_ips"].([]interface{})
	allowedIPsStr := "unknown"
	if len(allowedIPsData) > 0 {
		allowedIPsStr = fmt.Sprintf("%v", allowedIPsData[0])
	}

	// Store activity event and broadcast to frontend
	go func() {
		if err := g.storePeerActivityEvent(
			"connected",
			peerPublicKey,
			endpointIP,
			allowedIPsStr,
			interfaceName,
			agent.ID,
			"",
			nil,
		); err != nil {
			logger.Error("Failed to store peer connected event: %v", err)
		}
	}()

	// Check if this is a routing interface - if so, sync bypass routing table
	// This ensures overlay clients can reach site-to-site peer networks via bypass rules
	go g.syncBypassTableIfRoutingInterface(agent, interfaceName)

	// Process auto-routing in background
	go g.processAutoRouting(agent.ID, interfaceName, peerPublicKey, endpointIP)
}

// syncBypassTableIfRoutingInterface checks if the interface is a routing interface
// and triggers bypass table sync on the agent if so.
// This is necessary because when a peer connects on a routing interface (like wgRouter1),
// the kernel adds routes to the main table, but these routes need to be synced to
// bypass table 50 for overlay clients to reach site-to-site peer networks.
func (g *Gateway) syncBypassTableIfRoutingInterface(agent *AgentConnection, interfaceName string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	// Check interface role
	var interfaceRole string
	err := db.QueryRowContext(ctx, `
		SELECT interface_role
		FROM wireguard_interfaces
		WHERE interface_name = $1 AND agent_id = $2
	`, interfaceName, agent.ID).Scan(&interfaceRole)

	if err != nil {
		if err != sql.ErrNoRows {
			logger.Error("Failed to query interface role: %v", err)
		}
		return
	}

	// Only sync for routing interfaces
	if interfaceRole != "routing" {
		return
	}

	logger.Info("Peer connected on routing interface %s, triggering bypass table sync", interfaceName)

	// Send sync command to agent using SendCommandAndWait
	_, err = g.SendCommandAndWait(agent.ID, "sync_bypass_routing_table", map[string]interface{}{
		"trigger":        "peer_connected",
		"interface_name": interfaceName,
	}, 10*time.Second)

	if err != nil {
		logger.Error("Failed to sync bypass routing table: %v", err)
	} else {
		logger.Info("Bypass routing table synced after peer connected on %s", interfaceName)
	}
}

// processAutoRouting handles automatic routing setup for newly connected peers
func (g *Gateway) processAutoRouting(agentID, interfaceName, peerPublicKey, endpointIP string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	// 1. Get peer details from database
	var peerID, interfaceID int
	var peerName string
	err := db.QueryRowContext(ctx, `
		SELECT p.id, p.interface_id, p.peer_name
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.interface_name = $1 AND i.agent_id = $2 AND p.public_key = $3
	`, interfaceName, agentID, peerPublicKey).Scan(&peerID, &interfaceID, &peerName)

	if err != nil {
		if err == sql.ErrNoRows {
			logger.Warning("Peer not found in database: interface=%s, public_key=%s", interfaceName, peerPublicKey[:16])
		} else {
			logger.Error("Failed to query peer: %v", err)
		}
		return
	}

	logger.Debug("Found peer: id=%d, name=%s, interface_id=%d", peerID, peerName, interfaceID)

	// 2. Update peer endpoint IP in database
	_, err = db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET last_seen_ip = $1, updated_at = NOW()
		WHERE id = $2
	`, endpointIP, peerID)

	if err != nil {
		logger.Error("Failed to update peer endpoint IP: %v", err)
		// Continue - not critical
	}

	// 3. Check if peer has routing policy configured
	var routingPolicy string
	var providerInterfaceID sql.NullInt64
	err = db.QueryRowContext(ctx, `
		SELECT prr.routing_policy, i.overlay_provider_interface_id
		FROM peer_routing_rules prr
		JOIN wireguard_interfaces i ON prr.server_interface_id = i.id
		WHERE prr.peer_id = $1 AND prr.enabled = true
		LIMIT 1
	`, peerID).Scan(&routingPolicy, &providerInterfaceID)

	if err != nil {
		if err == sql.ErrNoRows {
			// No routing rule in peer_routing_rules. Check if the interface has a default
			// overlay_routing_policy and auto-create a rule so new peers on overlay_clients
			// interfaces always get routed through an exit point.
			g.autoCreateWireGuardRoutingRule(ctx, agentID, peerID, peerName, interfaceID, endpointIP)
		} else {
			logger.Error("Failed to query routing policy: %v", err)
		}
		return
	}

	// Get provider interface ID (required for geo/latency/round-robin policies)
	var providerIfaceID int
	if providerInterfaceID.Valid {
		providerIfaceID = int(providerInterfaceID.Int64)
	}

	logger.Info("Auto-routing for peer %d (%s): policy=%s", peerID, peerName, routingPolicy)

	// 4. Select exit based on policy
	var selectedExitPeerID int

	switch RoutingPolicy(routingPolicy) {
	case RoutingPolicyManual:
		// Manual policy: exit already configured in database
		err = db.QueryRowContext(ctx, `
			SELECT routing_provider_peer_id
			FROM peer_routing_rules
			WHERE peer_id = $1 AND enabled = true
			LIMIT 1
		`, peerID).Scan(&selectedExitPeerID)

		if err != nil || selectedExitPeerID == 0 {
			logger.Warning("Manual policy configured but no exit assigned for peer %d", peerID)
			return
		}

	case RoutingPolicyGeo:
		// Geo-based policy: select closest exit based on endpoint IP
		logger.Info("Performing geo-based exit selection for peer %d (client IP: %s)", peerID, endpointIP)

		// Update client geo info first
		routingManager := NewOverlayClientRoutingManager(g)
		err = routingManager.UpdateClientGeoInfo(ctx, peerID, endpointIP)
		if err != nil {
			logger.Error("Failed to update client geo info: %v", err)
			return
		}

		// Select geo-optimized exit
		exit, err := routingManager.selectGeoExit(ctx, peerID, providerIfaceID)
		if err != nil {
			logger.Error("Failed to select geo-optimized exit: %v", err)
			return
		}

		selectedExitPeerID = exit.ExitPeerID
		logger.Info("Selected geo-optimized exit for peer %d: %s (%s)", peerID, exit.ExitPeerName, exit.ExitCountryCode)

	case RoutingPolicyLowestLatency:
		// Lowest latency policy: select exit with lowest RTT
		routingManager := NewOverlayClientRoutingManager(g)
		exit, err := routingManager.selectLowestLatencyExit(ctx, peerID, providerIfaceID)
		if err != nil {
			logger.Error("Failed to select lowest latency exit: %v", err)
			return
		}

		selectedExitPeerID = exit.ExitPeerID
		logger.Info("Selected lowest latency exit for peer %d: %s (RTT: %.2fms)", peerID, exit.ExitPeerName, exit.ExitLatencyMs)

	case RoutingPolicyRoundRobin:
		// Round robin: handled by worker, get current exit from database
		err = db.QueryRowContext(ctx, `
			SELECT routing_provider_peer_id
			FROM peer_routing_rules
			WHERE peer_id = $1 AND enabled = true
			LIMIT 1
		`, peerID).Scan(&selectedExitPeerID)

		if err != nil || selectedExitPeerID == 0 {
			// First connection: trigger initial round robin selection
			routingManager := NewOverlayClientRoutingManager(g)
			exit, err := routingManager.selectRoundRobinExit(ctx, peerID, providerIfaceID)
			if err != nil {
				logger.Error("Failed to select round robin exit: %v", err)
				return
			}
			selectedExitPeerID = exit.ExitPeerID
			logger.Info("Selected initial round robin exit for peer %d: %s", peerID, exit.ExitPeerName)
		}

	default:
		logger.Warning("Unknown routing policy '%s' for peer %d, skipping auto-routing", routingPolicy, peerID)
		return
	}

	if selectedExitPeerID == 0 {
		logger.Error("No exit selected for peer %d, auto-routing aborted", peerID)
		return
	}

	// 5. Update routing rule in database
	_, err = db.ExecContext(ctx, `
		UPDATE peer_routing_rules
		SET routing_provider_peer_id = $1, updated_at = NOW()
		WHERE peer_id = $2 AND enabled = true
	`, selectedExitPeerID, peerID)

	if err != nil {
		logger.Error("Failed to update routing rule: %v", err)
		return
	}

	// Skip dispatch when nothing changed since the last setup. WireGuard
	// shielded peers are the most reroute-storm-prone clients because the
	// agent reports peer_connected on every endpoint change. With Bug A
	// (port-only changes ignored) this is already much quieter, but real
	// IP changes (mobile carrier handover) still trigger this path; if the
	// geo decision picks the same exit, we still don't need a re-setup.
	cacheKey := fmt.Sprintf("wg:%d", peerID)
	if globalOverlayAppliedState.matchesAndApply(cacheKey, appliedRoutingDecision{
		AgentID:      agentID,
		ExitProtocol: "wireguard",
		ExitID:       selectedExitPeerID,
		// WG peers don't track v4/v6 VIPs at this layer (the agent looks them
		// up from wg show); empty strings here are fine and stable.
	}) {
		logger.Debug("Auto-routing skip (unchanged): peer %d -> exit %d", peerID, selectedExitPeerID)
		return
	}

	// 6. Trigger routing setup on agent
	logger.Info("Triggering routing setup for peer %d → exit %d", peerID, selectedExitPeerID)
	g.triggerRoutingUpdate(ctx, peerID, selectedExitPeerID, interfaceID)

	// 7. Log auto-routing event
	g.logAutoRoutingEvent(ctx, agentID, peerID, selectedExitPeerID, routingPolicy, endpointIP)
}

// logAutoRoutingEvent logs automatic routing setup to database
func (g *Gateway) logAutoRoutingEvent(ctx context.Context, agentID string, peerID, exitPeerID int, policy, clientIP string) {
	// Truncate client_ip if too long for IPv6 with port info
	if len(clientIP) > 100 {
		clientIP = clientIP[:100]
	}

	_, err := g.dbManager.GetDB().ExecContext(ctx, `
		INSERT INTO routing_events (
			agent_id,
			event_type,
			peer_id,
			exit_peer_id,
			routing_policy,
			trigger_type,
			client_ip,
			success,
			created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
	`, agentID, "wireguard_routing", peerID, exitPeerID, policy, "peer_connected", clientIP, true)

	if err != nil {
		logger.Error("Failed to log auto-routing event: %v", err)
	}
}

// autoCreateWireGuardRoutingRule creates a default routing rule for a WireGuard peer
// on an overlay_clients interface that has no routing rule yet. Uses the interface's
// overlay_routing_policy (default: lowest_latency) to select the best exit.
func (g *Gateway) autoCreateWireGuardRoutingRule(ctx context.Context, agentID string, peerID int, peerName string, interfaceID int, endpointIP string) {
	db := g.dbManager.GetDB()

	// Check if this is an overlay_clients interface with a routing policy
	var interfaceRole string
	var overlayRoutingPolicy string
	var overlayProviderInterfaceID sql.NullInt64
	err := db.QueryRowContext(ctx, `
		SELECT interface_role, COALESCE(overlay_routing_policy, 'lowest_latency'), overlay_provider_interface_id
		FROM wireguard_interfaces
		WHERE id = $1
	`, interfaceID).Scan(&interfaceRole, &overlayRoutingPolicy, &overlayProviderInterfaceID)

	if err != nil || interfaceRole != "overlay_clients" {
		logger.Debug("No routing policy configured for peer %d (%s), interface not overlay_clients", peerID, peerName)
		return
	}

	if !overlayProviderInterfaceID.Valid {
		logger.Warning("No overlay provider configured for interface %d, cannot auto-route peer %d", interfaceID, peerID)
		return
	}

	providerIfaceID := int(overlayProviderInterfaceID.Int64)
	policy := RoutingPolicy(overlayRoutingPolicy)

	logger.Info("Auto-creating routing rule for peer %d (%s): policy=%s, provider=%d", peerID, peerName, policy, providerIfaceID)

	// Update client geo info if using geo policy
	routingManager := NewOverlayClientRoutingManager(g)
	if policy == RoutingPolicyGeo && endpointIP != "" {
		_ = routingManager.UpdateClientGeoInfo(ctx, peerID, endpointIP)
	}

	// Select exit using the interface's default policy
	exit, err := routingManager.SelectExitForPeerWithPool(ctx, peerID, policy, providerIfaceID, interfaceID, "wireguard")
	if err != nil {
		logger.Error("Auto-create routing: failed to select exit for peer %d (policy=%s): %v", peerID, policy, err)
		return
	}

	// Store the routing rule — handle cross-protocol exits (WireGuard vs OpenVPN)
	exitProtocol := exit.ExitProtocol
	if exitProtocol == "" {
		exitProtocol = "wireguard"
	}

	if exitProtocol == "openvpn" {
		// OpenVPN exit: store in openvpn_exit_id, leave routing_provider_peer_id NULL
		_, err = db.ExecContext(ctx, `
			INSERT INTO peer_routing_rules (server_interface_id, peer_id, openvpn_exit_id, routing_policy, client_protocol, exit_protocol, enabled)
			VALUES ($1, $2, $3, $4, 'wireguard', 'openvpn', true)
			ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
			DO UPDATE SET openvpn_exit_id = $3, routing_provider_peer_id = NULL, routing_policy = $4, exit_protocol = 'openvpn', updated_at = NOW()
		`, providerIfaceID, peerID, exit.ExitPeerID, string(policy))
	} else {
		// WireGuard exit: store in routing_provider_peer_id
		_, err = db.ExecContext(ctx, `
			INSERT INTO peer_routing_rules (server_interface_id, peer_id, routing_provider_peer_id, routing_policy, client_protocol, exit_protocol, enabled)
			VALUES ($1, $2, $3, $4, 'wireguard', 'wireguard', true)
			ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
			DO UPDATE SET routing_provider_peer_id = $3, openvpn_exit_id = NULL, routing_policy = $4, exit_protocol = 'wireguard', updated_at = NOW()
		`, providerIfaceID, peerID, exit.ExitPeerID, string(policy))
	}

	if err != nil {
		logger.Error("Auto-create routing: failed to store rule for peer %d: %v", peerID, err)
		return
	}

	logger.Info("Auto-created routing rule for peer %d (%s): policy=%s, exit=%d (%s, protocol=%s, reason=%s)",
		peerID, peerName, policy, exit.ExitPeerID, exit.ExitPeerName, exitProtocol, exit.SelectionReason)

	// Trigger routing setup on agent — branch on exit protocol.
	// triggerRoutingUpdate is WireGuard-exit-only (JOINs on wireguard_peers).
	// For OpenVPN / IPSec exits we use the cross-protocol command path that
	// is already wired in the OpenVPN-client-connected handler (and which
	// the agent implements via applyCrossProtocolRoutingCommand).
	if exitProtocol == "wireguard" {
		g.triggerRoutingUpdate(ctx, peerID, exit.ExitPeerID, interfaceID)
	} else {
		g.triggerCrossProtocolRoutingForWGPeer(ctx, agentID, peerID, exit.ExitPeerID, exitProtocol, interfaceID)
	}

	// Log the event
	g.logAutoRoutingEvent(ctx, agentID, peerID, exit.ExitPeerID, string(policy), endpointIP)
}

// triggerCrossProtocolRoutingForWGPeer sends an apply_cross_protocol_routing
// command to the agent for a WireGuard client peer whose selected exit is
// NOT WireGuard (currently: OpenVPN). It mirrors the existing
// OpenVPN-client → WireGuard-exit path used in websocket_openvpn_client_connected_handler.go,
// but adapted for WG-client direction. Without this branch the
// auto-routing flow silently failed for any WG-peer routed to an OpenVPN
// exit because triggerRoutingUpdate's wireguard_peers JOIN returned no
// rows, dropping the entire setup_overlay_client_routing command.
func (g *Gateway) triggerCrossProtocolRoutingForWGPeer(
	ctx context.Context,
	agentID string,
	clientPeerID, exitID int,
	exitProtocol string,
	serverInterfaceID int,
) {
	routingEngine := g.getUnifiedRoutingEngine()
	if routingEngine == nil {
		logger.Error("[CrossProtocol-Auto] Unified routing engine not available, cannot set up cross-protocol routing for WG peer %d", clientPeerID)
		return
	}

	// Look up exit details (namespace, veth, tunnel_ip) for the non-WG exit.
	exitSelection, err := routingEngine.getExitByID(ctx, exitID, ExitProtocol(exitProtocol))
	if err != nil {
		logger.Error("[CrossProtocol-Auto] Failed to look up %s exit %d for WG peer %d: %v", exitProtocol, exitID, clientPeerID, err)
		return
	}

	// Get the client peer's tunnel IP (first /32 from allowed_ips). The
	// agent uses this as the rule-source IP and as the bypass-anchor.
	var clientNetwork string
	err = g.dbManager.GetDB().QueryRowContext(ctx, `
		SELECT COALESCE(wg_interface_ip, SPLIT_PART(allowed_ips, ',', 1))
		FROM wireguard_peers WHERE id = $1
	`, clientPeerID).Scan(&clientNetwork)
	if err != nil {
		logger.Error("[CrossProtocol-Auto] Failed to get client network for WG peer %d: %v", clientPeerID, err)
		return
	}
	clientNetwork = strings.TrimSpace(clientNetwork)

	cmd := routingEngine.BuildRoutingCommand(
		clientPeerID,
		ClientProtocolWireGuard,
		clientNetwork,
		exitSelection,
	)

	logger.Info("[CrossProtocol-Auto] Sending apply_cross_protocol_routing to agent %s: wg_peer=%d -> %s exit=%s (namespace=%s)",
		agentID, clientPeerID, exitProtocol, exitSelection.ExitName, exitSelection.Namespace)

	_, err = g.SendCommandAndWait(agentID, cmd.Command, map[string]interface{}{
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
		logger.Error("[CrossProtocol-Auto] apply_cross_protocol_routing failed for WG peer %d: %v", clientPeerID, err)
		return
	}
	logger.Info("[CrossProtocol-Auto] Cross-protocol routing applied for WG peer %d -> %s exit %s", clientPeerID, exitProtocol, exitSelection.ExitName)
}
