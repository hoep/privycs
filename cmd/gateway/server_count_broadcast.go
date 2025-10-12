package main

import (
	"log"
	"time"
)

// broadcastServerCount broadcasts total connected server count to frontend clients
// This updates the Servers badge in the sidebar when agents connect/disconnect
func (g *Gateway) broadcastServerCount() {
	g.agentsMutex.RLock()
	connectedCount := len(g.agents)
	g.agentsMutex.RUnlock()

	// Query total configured agents from database (includes offline)
	var totalCount int
	if g.dbManager != nil {
		query := `SELECT COUNT(*) FROM agent_configurations WHERE status = 'active'`
		err := g.dbManager.GetDB().QueryRow(query).Scan(&totalCount)
		if err != nil {
			log.Printf("[ERROR] Failed to query total server count: %v", err)
			// Fallback to connected count only
			totalCount = connectedCount
		}
	} else {
		totalCount = connectedCount
	}

	// Broadcast server count update
	message := map[string]interface{}{
		"type": "server_count_update",
		"data": map[string]interface{}{
			"connected_count": connectedCount,
			"total_count":     totalCount,
			"timestamp":       time.Now().Unix(),
		},
	}

	g.BroadcastToFrontendClients(message)
	log.Printf("[DEBUG] Broadcast server_count_update: %d connected, %d total", connectedCount, totalCount)
}
