package main

import (
	"context"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// sendRoutingSyncToAgent sends routing configuration to agent immediately after authentication
// This implements event-driven routing synchronization - routes are pushed on agent connect
func (g *Gateway) sendRoutingSyncToAgent(agent *AgentConnection) {
	if agent == nil || agent.ID == "" {
		logger.Error("Cannot send routing sync - invalid agent connection")
		return
	}

	// Check if routing repository is available
	if g.connectionPool == nil {
		logger.Warning("Cannot send routing sync to agent %s - connection pool not initialized", agent.ID)
		return
	}

	// Create routing repository instance (will be injected from main.go later)
	routingRepo := &RoutingRepository{
		connectionPool: g.connectionPool,
	}

	// Query routes for this agent from database
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	routes, err := routingRepo.GetRoutesForAgent(ctx, agent.ID)
	if err != nil {
		logger.Error("Failed to query routes for agent %s: %v", agent.ID, err)
		g.sendRoutingSyncError(agent, err.Error())
		return
	}

	// Send routes to agent via WebSocket
	routingSyncMsg := GatewayMessage{
		Type:      MessageTypeRoutingSync,
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"routes":      routes,
			"route_count": len(routes),
			"sync_time":   time.Now().Unix(),
		},
	}

	if err := agent.SendMessage(routingSyncMsg); err != nil {
		logger.Error("Failed to send routing sync to agent %s: %v", agent.ID, err)
		return
	}

	logger.Info("Routing sync sent to agent %s: %d routes pushed", agent.ID, len(routes))
	logger.Debug("Agent %s routing sync completed successfully", agent.ID)
}

// sendRoutingSyncError sends routing sync error response to agent
func (g *Gateway) sendRoutingSyncError(agent *AgentConnection, errorMsg string) {
	errorResponse := GatewayMessage{
		Type:      MessageTypeError,
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"error":   errorMsg,
			"context": "routing_sync",
		},
	}

	if err := agent.SendMessage(errorResponse); err != nil {
		logger.Error("Failed to send routing sync error to agent %s: %v", agent.ID, err)
	}
}

// handleRoutingSyncResponse handles routing sync acknowledgment from agent
// Agent sends this after successfully applying routes to kernel routing table
func (g *Gateway) handleRoutingSyncResponse(agent *AgentConnection, msg GatewayMessage) {
	success, _ := msg.Data["success"].(bool)
	appliedCount, _ := msg.Data["applied_count"].(float64)
	removedCount, _ := msg.Data["removed_count"].(float64)
	errorMsg, _ := msg.Data["error"].(string)

	if success {
		logger.Info("Agent %s successfully applied routing sync: %d routes applied, %d routes removed",
			agent.ID, int(appliedCount), int(removedCount))

		// Store routing sync status in database
		g.storeRoutingSyncStatus(agent.ID, true, int(appliedCount), int(removedCount), "")
	} else {
		logger.Error("Agent %s failed to apply routing sync: %s", agent.ID, errorMsg)
		g.storeRoutingSyncStatus(agent.ID, false, 0, 0, errorMsg)
	}
}

// storeRoutingSyncStatus stores routing sync result in database for audit trail
func (g *Gateway) storeRoutingSyncStatus(agentID string, success bool, appliedCount int, removedCount int, errorMsg string) {
	if g.connectionPool == nil || g.connectionPool.GetDB() == nil {
		logger.Warning("Cannot store routing sync status - database not available")
		return
	}

	err := repository.NewRouteDiscoverySQL(g.connectionPool.GetDB()).InsertRoutingSyncLog(context.Background(),
		agentID, time.Now(), success, appliedCount, removedCount, errorMsg)
	if err != nil {
		logger.Error("Failed to store routing sync status for agent %s: %v", agentID, err)
		return
	}

	// Broadcast status update to connected WebSocket clients
	status := "success"
	if !success {
		status = "failed"
	}
	g.broadcastRouteStatusUpdate(agentID, status, appliedCount, removedCount)
}

// broadcastRouteStatusUpdate logs route status changes for real-time monitoring
// TODO: Integrate with WebSocket broadcaster when available
func (g *Gateway) broadcastRouteStatusUpdate(agentID string, status string, routesApplied int, routesRemoved int) {
	logger.Info("Route status update for agent %s: %s (applied: %d, removed: %d)",
		agentID, status, routesApplied, routesRemoved)

	// TODO: Broadcast to WebSocket clients:
	// statusUpdate := map[string]interface{}{
	//     "type":           "route_status_update",
	//     "agent_id":       agentID,
	//     "status":         status,
	//     "routes_applied": routesApplied,
	//     "routes_removed": routesRemoved,
	//     "timestamp":      time.Now().Unix(),
	// }
	// g.wsBroadcaster.BroadcastToAll(statusUpdate)
}
