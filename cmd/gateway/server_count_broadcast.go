package main

import (
	"context"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// broadcastServerCount broadcasts total connected server count and per-agent
// connection status to frontend clients. This updates the Servers badge in the
// sidebar as well as site cards and health indicators on /sites and /dashboard.
func (g *Gateway) broadcastServerCount() {
	g.agentsMutex.RLock()
	connectedIDs := make([]string, 0, len(g.agents))
	agentVersions := make(map[string]map[string]string, len(g.agents))
	for id, agent := range g.agents {
		// The virtual standalone pseudo-agent (privycs-system) has no WebSocket
		// connection and is never in the DB-backed /api/servers list. Excluding it
		// keeps the sidebar/dashboard "connected servers" count consistent with
		// that list (was: sidebar showed N+1 until a hard refresh re-fetched N).
		if agent.IsSystemAgent && agent.Conn == nil {
			continue
		}
		connectedIDs = append(connectedIDs, id)
		agentVersions[id] = map[string]string{
			"version":      agent.Version,
			"build_number": agent.BuildNumber,
		}
	}
	connectedCount := len(connectedIDs)
	g.agentsMutex.RUnlock()

	// Query total configured agents from database (includes offline)
	var totalCount int
	if g.dbManager != nil {
		count, err := repository.NewAgentSQL(g.dbManager.GetDB()).CountActiveAgentConfigs(context.Background())
		totalCount = count
		if err != nil {
			logger.Error("Failed to query total server count: %v", err)
			// Fallback to connected count only
			totalCount = connectedCount
		}
	} else {
		totalCount = connectedCount
	}

	// Broadcast server count update with per-agent connection status
	message := map[string]interface{}{
		"type": "server_count_update",
		"data": map[string]interface{}{
			"connected_count": connectedCount,
			"total_count":     totalCount,
			"connected_ids":   connectedIDs,
			"agent_versions":  agentVersions,
			"timestamp":       time.Now().Unix(),
		},
	}

	g.BroadcastToFrontendClients(message)
	logger.Debug("Broadcast server_count_update: %d connected, %d total", connectedCount, totalCount)
}
