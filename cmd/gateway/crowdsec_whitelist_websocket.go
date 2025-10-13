package main

import (
	"log"
)

// ============================================================================
// WEBSOCKET BROADCAST FOR WHITELIST UPDATES
// ============================================================================
// Simple broadcast to frontend - NO response handling from agent (fire-and-forget)

// broadcastWhitelistUpdate broadcasts whitelist changes to frontend clients
func (g *Gateway) broadcastWhitelistUpdate(agentID string, updateType string, entry *WhitelistEntry) {
	message := map[string]interface{}{
		"type":        "whitelist_update",
		"agent_id":    agentID,
		"update_type": updateType, // "created", "updated", "deleted", "synced"
	}

	if entry != nil {
		message["entry"] = entry
	}

	// Broadcast to all connected frontends
	g.BroadcastToFrontendClients(message)

	log.Printf("[WHITELIST_WS] Broadcast update: agent=%s, type=%s", agentID, updateType)
}
