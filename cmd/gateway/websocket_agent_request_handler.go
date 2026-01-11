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

	logger.Info("Syncing overlay client routing for agent %s (WireGuard + OpenVPN)", agent.ID)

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

	logger.Info("Overlay client routing sync completed for agent %s: %d WireGuard + %d OpenVPN clients synced",
		agent.ID, wgSyncCount, ovpnSyncCount)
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
			tx.Rollback()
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

		// Map agent status to health_status
		// Agent sends: active, inactive, partial, error, disconnected, stopping, starting
		// DB stores: healthy, unhealthy, offline
		//
		// Status mapping:
		// - active → healthy (namespace running, connectivity OK)
		// - partial, starting → unhealthy (namespace has issues but is trying)
		// - inactive, disconnected, error, stopping → offline (namespace not running)
		var healthStatus string
		isConnected := false
		switch status {
		case "active":
			healthStatus = "healthy"
			isConnected = true
		case "partial", "starting":
			healthStatus = "unhealthy"
		default:
			// inactive, disconnected, error, stopping, unknown → offline
			healthStatus = "offline"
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

		// Get current health status for comparison
		var oldHealthStatus string
		_ = tx.QueryRowContext(ctx, `SELECT COALESCE(health_status, 'offline') FROM wireguard_peers WHERE id = $1`, dbPeerID).Scan(&oldHealthStatus)

		// Update peer health status
		_, err = tx.ExecContext(ctx, `
			UPDATE wireguard_peers
			SET is_connected = $1,
			    last_handshake = CASE WHEN $1 = true THEN NOW() ELSE last_handshake END,
			    health_status = $2
			WHERE id = $3
		`, isConnected, healthStatus, dbPeerID)

		if err != nil {
			logger.Error("Failed to update health status for peer %s (ID: %d): %v", peerName, dbPeerID, err)
			continue
		}

		// Log status change to history if changed (with debouncing)
		if oldHealthStatus != healthStatus {
			// Debounce: Check if this exact transition was logged in the last 5 minutes
			var recentCount int
			_ = tx.QueryRowContext(ctx, `
				SELECT COUNT(*) FROM overlay_endpoint_history
				WHERE peer_id = $1
				  AND old_status = $2
				  AND new_status = $3
				  AND created_at > NOW() - INTERVAL '5 minutes'
			`, dbPeerID, oldHealthStatus, healthStatus).Scan(&recentCount)

			if recentCount == 0 {
				_, _ = tx.ExecContext(ctx, `
					INSERT INTO overlay_endpoint_history
					(event_type, peer_id, peer_name, old_status, new_status, trigger_reason, agent_id)
					VALUES ('health_change', $1, $2, $3, $4, 'ping_check', $5)
				`, dbPeerID, peerName, oldHealthStatus, healthStatus, agent.ID)
				logger.Info("Exit point %s health changed: %s -> %s (ping-based)", peerName, oldHealthStatus, healthStatus)
			} else {
				logger.Debug("Exit point %s health change %s -> %s suppressed (debounced)", peerName, oldHealthStatus, healthStatus)
			}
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
