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
	default:
		logger.Warning("Unknown agent request type: %s from agent %s", requestType, agent.ID)
	}
}

// handleSyncOverlayClientRouting syncs overlay client routing for all connected peers on this agent
// This is called when the agent starts up to ensure routing and bypass networks are applied
// for peers that were already connected before agent restart
func (g *Gateway) handleSyncOverlayClientRouting(agent *AgentConnection) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	logger.Info("Syncing overlay client routing for agent %s", agent.ID)

	db := g.dbManager.GetDB()

	// Get all peers with active routing policies on this agent's overlay_clients interfaces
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
		logger.Error("Failed to query overlay client routing for agent %s: %v", agent.ID, err)
		return
	}
	defer rows.Close()

	syncCount := 0
	for rows.Next() {
		var peerID, interfaceID, exitPeerID int
		if err := rows.Scan(&peerID, &interfaceID, &exitPeerID); err != nil {
			logger.Error("Failed to scan routing row: %v", err)
			continue
		}

		// Trigger routing update (which now includes bypass networks)
		logger.Info("Syncing routing for peer %d -> exit %d on agent %s", peerID, exitPeerID, agent.ID)
		g.triggerRoutingUpdate(ctx, peerID, exitPeerID, interfaceID)
		syncCount++

		// Small delay between commands to avoid overwhelming the agent
		time.Sleep(100 * time.Millisecond)
	}

	if err := rows.Err(); err != nil {
		logger.Error("Error iterating routing rows: %v", err)
	}

	logger.Info("Overlay client routing sync completed for agent %s: %d peers synced", agent.ID, syncCount)
}
