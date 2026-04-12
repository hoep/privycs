package main

import (
	"context"
	"fmt"
	"log"
	"time"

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

	db := g.connectionPool.GetDB()

	query := `
		INSERT INTO routing_sync_log (
			agent_id, sync_timestamp, success, routes_applied, routes_removed, error_message
		) VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := db.ExecContext(context.Background(), query, agentID, time.Now(), success, appliedCount, removedCount, errorMsg)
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

// triggerRoutingResync manually triggers routing sync for specific agent
// This can be called from API endpoints when routes are modified
func (g *Gateway) triggerRoutingResync(agentID string) error {
	// Find agent connection
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists {
		return ErrAgentNotFound
	}

	// Send routing sync
	logger.Info("Manual routing resync triggered for agent %s", agentID)
	go g.sendRoutingSyncToAgent(agent)

	return nil
}

// broadcastRoutingResyncToGroup triggers routing sync for all agents in agent group
// Called when route assignment is created/modified/deleted for an agent group
func (g *Gateway) broadcastRoutingResyncToGroup(groupID string) error {
	// Query all agents in group
	if g.connectionPool == nil || g.connectionPool.GetDB() == nil {
		logger.Error("Cannot broadcast routing resync - database not available")
		return fmt.Errorf("database not available")
	}

	db := g.connectionPool.GetDB()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	query := `
		SELECT agent_id FROM agent_group_members
		WHERE agent_group_id = $1
	`

	rows, err := db.QueryContext(ctx, query, groupID)
	if err != nil {
		logger.Error("Failed to query agents in group %s: %v", groupID, err)
		return err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Printf("Warning: Failed to close rows: %v", err)
		}
	}()

	agentIDs := []string{}
	for rows.Next() {
		var agentID string
		if err := rows.Scan(&agentID); err != nil {
			logger.Warning("Failed to scan agent ID: %v", err)
			continue
		}
		agentIDs = append(agentIDs, agentID)
	}

	// Trigger routing sync for each connected agent
	successCount := 0
	for _, agentID := range agentIDs {
		if err := g.triggerRoutingResync(agentID); err != nil {
			logger.Warning("Failed to trigger routing resync for agent %s: %v", agentID, err)
		} else {
			successCount++
		}
	}

	logger.Info("Broadcast routing resync to group %s: %d/%d agents synced", groupID, successCount, len(agentIDs))
	return nil
}

// scheduledRoutingSyncCheck performs periodic routing sync health check
// This detects agents that haven't received routing updates for extended period
func (g *Gateway) scheduledRoutingSyncCheck() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			g.performRoutingSyncHealthCheck()
		case <-g.shutdownCh:
			log.Printf("Scheduled routing sync check stopped")
			return
		}
	}
}

// performRoutingSyncHealthCheck checks for agents with stale routing sync
func (g *Gateway) performRoutingSyncHealthCheck() {
	if g.connectionPool == nil || g.connectionPool.GetDB() == nil {
		return
	}

	db := g.connectionPool.GetDB()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Find agents that haven't synced routes in 30 minutes
	query := `
		SELECT DISTINCT agent_id
		FROM (
			SELECT agent_id,
				   MAX(sync_timestamp) as last_sync
			FROM routing_sync_log
			GROUP BY agent_id
			HAVING MAX(sync_timestamp) < NOW() - INTERVAL '30 minutes'
		) stale_agents
	`

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		logger.Warning("Failed to query stale routing sync agents: %v", err)
		return
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Printf("Warning: Failed to close rows: %v", err)
		}
	}()

	staleCount := 0
	for rows.Next() {
		var agentID string
		if err := rows.Scan(&agentID); err != nil {
			continue
		}

		// Trigger resync for stale agent
		if err := g.triggerRoutingResync(agentID); err == nil {
			staleCount++
		}
	}

	if staleCount > 0 {
		logger.Info("Routing sync health check: triggered resync for %d stale agents", staleCount)
	}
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

// broadcastRouteAssignmentChange logs route assignment changes for audit trail
// TODO: Integrate with WebSocket broadcaster when available
func (g *Gateway) broadcastRouteAssignmentChange(changeType string, assignmentID string, templateID string, targetType string, targetID string) {
	logger.Info("Route assignment change: %s for assignment %s (template: %s, target: %s/%s)",
		changeType, assignmentID, templateID, targetType, targetID)

	// TODO: Broadcast to WebSocket clients:
	// changeNotification := map[string]interface{}{
	//     "type":          "route_assignment_change",
	//     "change_type":   changeType,
	//     "assignment_id": assignmentID,
	//     "template_id":   templateID,
	//     "target_type":   targetType,
	//     "target_id":     targetID,
	//     "timestamp":     time.Now().Unix(),
	// }
	// g.wsBroadcaster.BroadcastToAll(changeNotification)
}
