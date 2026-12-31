package main

import (
	"context"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// handleAgentRequest handles various requests from agents
func (g *Gateway) handleAgentRequest(agent *AgentConnection, msg GatewayMessage) {
	requestType, ok := msg.Data["request_type"].(string)
	if !ok {
		logger.Error("Agent request missing request_type from agent %s", agent.ID)
		return
	}

	switch requestType {
	case "sync_overlay_client_routing":
		g.handleSyncOverlayClientRouting(agent)
	case "sync_overlay_health_status":
		g.handleSyncOverlayHealthStatus(agent, msg)
	default:
		logger.Warning("Unknown agent request type: %s from agent %s", requestType, agent.ID)
	}
}

// handleSyncOverlayClientRouting syncs overlay client routing for all connected peers on this agent
// This is called when the agent starts up to ensure routing and bypass networks are applied
// for peers that were already connected before agent restart
// Supports both WireGuard AND OpenVPN overlay clients (cross-protocol routing)
func (g *Gateway) handleSyncOverlayClientRouting(agent *AgentConnection) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	logger.Info("Syncing overlay client routing for agent %s (WireGuard + OpenVPN + IPSec)", agent.ID)

	db := g.dbManager.GetDB()
	wgSyncCount := 0
	ovpnSyncCount := 0

	// ============================================================================
	// PART 1: Sync WireGuard overlay clients
	// ============================================================================
	rows, err := db.QueryContext(ctx, `
		SELECT
			p.id AS peer_id,
			i.id AS interface_id,
			prr.routing_provider_peer_id AS exit_peer_id
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		JOIN peer_routing_rules prr ON prr.peer_id = p.id
		WHERE i.agent_id = $1
			AND i.interface_role = 'overlay_clients'
			AND prr.enabled = true
			AND prr.routing_provider_peer_id IS NOT NULL
	`, agent.ID)

	if err != nil {
		logger.Error("Failed to query WireGuard overlay client routing for agent %s: %v", agent.ID, err)
	} else {
		defer rows.Close()

		for rows.Next() {
			var peerID, interfaceID, exitPeerID int
			if err := rows.Scan(&peerID, &interfaceID, &exitPeerID); err != nil {
				logger.Error("Failed to scan WireGuard routing row: %v", err)
				continue
			}

			// Trigger routing update (which now includes bypass networks)
			logger.Info("Syncing WireGuard routing for peer %d -> exit %d on agent %s", peerID, exitPeerID, agent.ID)
			g.triggerRoutingUpdate(ctx, peerID, exitPeerID, interfaceID)
			wgSyncCount++

			// Small delay between commands to avoid overwhelming the agent
			time.Sleep(100 * time.Millisecond)
		}

		if err := rows.Err(); err != nil {
			logger.Error("Error iterating WireGuard routing rows: %v", err)
		}
	}

	// ============================================================================
	// PART 1b: Auto-assign exits for WireGuard peers with NULL routing_provider_peer_id
	// This handles peers whose exit was cleared (e.g., after cross-agent clone or manual reset)
	// and are currently connected but never got a new exit assigned.
	// ============================================================================
	nullRows, err := db.QueryContext(ctx, `
		SELECT
			p.id AS peer_id,
			p.peer_name,
			p.public_key,
			i.interface_name,
			COALESCE(p.last_seen_ip::text, '') AS last_seen_ip
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		JOIN peer_routing_rules prr ON prr.peer_id = p.id
		WHERE i.agent_id = $1
			AND i.interface_role = 'overlay_clients'
			AND prr.enabled = true
			AND prr.routing_provider_peer_id IS NULL
			AND prr.routing_policy != 'manual'
	`, agent.ID)

	if err != nil {
		logger.Error("Failed to query NULL-exit WireGuard peers for agent %s: %v", agent.ID, err)
	} else {
		defer nullRows.Close()
		nullCount := 0

		for nullRows.Next() {
			var peerID int
			var peerName, publicKey, interfaceName, lastSeenIP string
			if err := nullRows.Scan(&peerID, &peerName, &publicKey, &interfaceName, &lastSeenIP); err != nil {
				logger.Error("Failed to scan NULL-exit routing row: %v", err)
				continue
			}

			logger.Info("Auto-assigning exit for peer %d (%s) with NULL exit on agent %s",
				peerID, peerName, agent.ID)

			// Trigger the same auto-routing flow as peer_connected
			go g.processAutoRouting(agent.ID, interfaceName, publicKey, lastSeenIP)
			nullCount++
			time.Sleep(200 * time.Millisecond)
		}

		if nullCount > 0 {
			logger.Info("Triggered auto-routing for %d WireGuard peers with unassigned exits on agent %s", nullCount, agent.ID)
		}
	}
	logIncompleteRead("the peers without an exit", nullRows, nil)

	// ============================================================================
	// PART 2: Sync OpenVPN overlay clients with existing routing rules
	// ============================================================================
	ovpnRows, err := db.QueryContext(ctx, `
		SELECT
			c.id AS client_id,
			c.certificate_cn AS common_name,
			c.real_address,
			c.virtual_address::text,
			i.interface_name,
			COALESCE(prr.routing_provider_peer_id, prr.openvpn_exit_id) AS exit_id,
			CASE
				WHEN prr.routing_provider_peer_id IS NOT NULL THEN 'wireguard'
				WHEN prr.openvpn_exit_id IS NOT NULL THEN 'openvpn'
				ELSE 'unknown'
			END AS exit_protocol
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		JOIN peer_routing_rules prr ON prr.openvpn_client_id = c.id
		WHERE i.agent_id = $1
			AND i.interface_role = 'overlay_clients'
			AND prr.enabled = true
			AND (prr.routing_provider_peer_id IS NOT NULL OR prr.openvpn_exit_id IS NOT NULL)
			AND c.is_connected = true
	`, agent.ID)

	if err != nil {
		logger.Error("Failed to query OpenVPN overlay client routing for agent %s: %v", agent.ID, err)
	} else {
		defer ovpnRows.Close()

		for ovpnRows.Next() {
			var clientID, exitID int
			var commonName, interfaceName, exitProtocol string
			var realAddress, virtualAddress *string

			if err := ovpnRows.Scan(&clientID, &commonName, &realAddress, &virtualAddress, &interfaceName, &exitID, &exitProtocol); err != nil {
				logger.Error("Failed to scan OpenVPN routing row: %v", err)
				continue
			}

			// Get string values with fallbacks
			realAddr := ""
			virtualAddr := ""
			if realAddress != nil {
				realAddr = *realAddress
			}
			if virtualAddress != nil {
				virtualAddr = *virtualAddress
			}

			logger.Info("Syncing OpenVPN routing for client %d (%s) -> %s exit %d on agent %s",
				clientID, commonName, exitProtocol, exitID, agent.ID)

			// Trigger auto-routing process for OpenVPN client
			// This uses the same path as when client connects
			go g.processOpenVPNAutoRouting(
				agent.ID,
				interfaceName,
				commonName,
				realAddr,
				virtualAddr,
			)
			ovpnSyncCount++

			// Small delay between commands to avoid overwhelming the agent
			time.Sleep(100 * time.Millisecond)
		}

		if err := ovpnRows.Err(); err != nil {
			logger.Error("Error iterating OpenVPN routing rows: %v", err)
		}
	}

	// ============================================================================
	// PART 3: Sync IPSec overlay clients with existing routing rules
	// ============================================================================
	// Delay IPSec sync to avoid race with SA monitor's initial burst.
	// The SA monitor fires ipsec_client_connected for ALL existing SAs on startup,
	// which triggers remove+setup cycles. If we fire sync simultaneously, the
	// SA monitor's remove commands tear down what sync just set up.
	// By waiting 15s, the SA monitor's initial burst settles and our sync
	// acts as a reliable fallback for any commands that were lost.
	go g.syncIPSecOverlayClientRouting(agent.ID)

	logger.Info("Overlay client routing sync completed for agent %s: %d WireGuard + %d OpenVPN clients synced (IPSec sync scheduled with delay)",
		agent.ID, wgSyncCount, ovpnSyncCount)
}

// syncIPSecOverlayClientRouting syncs IPSec overlay client routing with a delay.
// It waits for the SA monitor's initial burst to settle, then sends setup commands.
// This ensures routing is restored even if the SA monitor's commands were lost.
func (g *Gateway) syncIPSecOverlayClientRouting(agentID string) {
	// Wait for SA monitor's initial burst to settle
	time.Sleep(15 * time.Second)

	// Verify agent is still connected before proceeding
	g.agentsMutex.RLock()
	_, connected := g.agents[agentID]
	g.agentsMutex.RUnlock()
	if !connected {
		logger.Debug("Agent %s disconnected before IPSec routing sync could run", agentID)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()
	ipsecSyncCount := 0

	ipsecRows, err := db.QueryContext(ctx, `
		SELECT
			c.id AS connection_id,
			c.connection_name,
			c.virtual_ip,
			COALESCE(c.virtual_ip_ipv6, '') AS virtual_ip_ipv6
		FROM ipsec_connections c
		JOIN ipsec_interfaces i ON c.interface_id = i.id
		WHERE i.agent_id = $1
			AND i.interface_role = 'overlay_clients'
			AND c.is_connected = true
			AND c.virtual_ip IS NOT NULL
	`, agentID)

	if err != nil {
		logger.Error("Failed to query IPSec overlay client routing for agent %s: %v", agentID, err)
		return
	}
	defer ipsecRows.Close()

	for ipsecRows.Next() {
		var connectionID int
		var connectionName string
		var clientVirtualIP string
		var clientVirtualIPv6 string

		if err := ipsecRows.Scan(&connectionID, &connectionName, &clientVirtualIP, &clientVirtualIPv6); err != nil {
			logger.Error("Failed to scan IPSec routing row: %v", err)
			continue
		}

		logger.Info("Syncing IPSec routing for connection %d (%s, vip=%s) on agent %s",
			connectionID, connectionName, clientVirtualIP, agentID)

		g.processIPSecAutoRouting(ctx, agentID, connectionID, clientVirtualIP, clientVirtualIPv6, connectionName)
		ipsecSyncCount++

		// Delay between commands to let the agent finish processing each one
		// (agent takes 1-4s per routing setup due to ip rule/route operations)
		time.Sleep(5 * time.Second)
	}

	if err := ipsecRows.Err(); err != nil {
		logger.Error("Error iterating IPSec routing rows: %v", err)
	}

	if ipsecSyncCount > 0 {
		logger.Info("IPSec overlay client routing sync completed for agent %s: %d connections synced", agentID, ipsecSyncCount)
	}
}

// handleSyncOverlayHealthStatus receives health status from agent and updates database
// This is the push-based mechanism for real-time health updates from agent's ping-based checks
// CRITICAL: All updates are wrapped in a single transaction to prevent stats flapping
func (g *Gateway) handleSyncOverlayHealthStatus(agent *AgentConnection, msg GatewayMessage) {
	logger.Info("Received overlay health status sync from agent %s", agent.ID)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Extract overlay_status from message
	overlayStatus, ok := msg.Data["overlay_status"].(map[string]interface{})
	if !ok {
		logger.Error("Invalid overlay_status data from agent %s", agent.ID)
		return
	}

	// Extract namespaces array
	namespacesRaw, ok := overlayStatus["namespaces"].([]interface{})
	if !ok {
		logger.Debug("No namespaces in health status sync from agent %s", agent.ID)
		return
	}

	db := g.dbManager.GetDB()

	// Start transaction to ensure atomic update of all peers
	// This prevents stats flapping when frontend queries during update
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		logger.Error("Failed to start transaction for health sync from agent %s: %v", agent.ID, err)
		return
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	updateCount := 0

	for _, nsRaw := range namespacesRaw {
		ns, ok := nsRaw.(map[string]interface{})
		if !ok {
			continue
		}

		// Extract peer_name and status
		peerName, _ := ns["peer_name"].(string)
		status, _ := ns["status"].(string)
		peerID, _ := ns["peer_id"].(float64) // JSON numbers are float64

		if peerName == "" || status == "" {
			continue
		}

		// Map agent status to connection state
		// Agent sends: active, inactive, partial, error, disconnected, stopping, starting
		isConnected := status == "active"

		// Map overlay status to health_status for DB
		healthStatus := "offline"
		if status == "active" {
			healthStatus = "healthy"
		}

		// Update wireguard_peers table
		// Find peer by peer_name (which is the network namespace name) in overlay_providers interface
		var dbPeerID int
		err := tx.QueryRowContext(ctx, `
			SELECT p.id FROM wireguard_peers p
			JOIN wireguard_interfaces i ON p.interface_id = i.id
			WHERE p.peer_name = $1
			  AND i.agent_id = $2
			  AND i.interface_role = 'overlay_providers'
		`, peerName, agent.ID).Scan(&dbPeerID)

		if err != nil {
			// Try using peer_id if name lookup failed
			if int(peerID) > 0 {
				dbPeerID = int(peerID)
			} else {
				logger.Debug("Peer %s not found in DB for agent %s", peerName, agent.ID)
				continue
			}
		}

		// Update health_status and is_connected from agent-reported data
		// Agent is now the source of truth for overlay peer health (replaces DirectHealthChecker)
		_, err = tx.ExecContext(ctx, `
			UPDATE wireguard_peers
			SET health_status = $1,
			    is_connected = $2,
			    last_handshake = CASE WHEN $2 = true THEN NOW() ELSE last_handshake END,
			    last_health_check = NOW(),
			    updated_at = NOW()
			WHERE id = $3
			  AND interface_id IN (
			      SELECT id FROM wireguard_interfaces
			      WHERE agent_id = $4 AND interface_role = 'overlay_providers'
			  )
		`, healthStatus, isConnected, dbPeerID, agent.ID)

		if err != nil {
			logger.Error("Failed to update health status for peer %s (ID: %d): %v", peerName, dbPeerID, err)
			continue
		}

		updateCount++
	}

	// Commit transaction - all updates become visible atomically
	if err = tx.Commit(); err != nil {
		logger.Error("Failed to commit health sync transaction from agent %s: %v", agent.ID, err)
		return
	}

	if updateCount > 0 {
		logger.Debug("Overlay health status sync from agent %s: %d peers updated (atomic transaction)", agent.ID, updateCount)
	}
}
