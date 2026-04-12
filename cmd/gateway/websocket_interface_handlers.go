package main

import (
	"context"
	"fmt"
	"log"
	"time"
)

// handleInterfaceStateChange processes interface up/down events from agent
func (g *Gateway) handleInterfaceStateChange(agent *AgentConnection, msg GatewayMessage) {
	interfaceName, ok := msg.Data["interface_name"].(string)
	if !ok || interfaceName == "" {
		log.Printf("[ERROR] gateway: Invalid interface_state_change message - missing interface_name")
		return
	}

	state, ok := msg.Data["state"].(string)
	if !ok || (state != "up" && state != "down") {
		log.Printf("[ERROR] gateway: Invalid interface_state_change message - invalid state: %v", msg.Data["state"])
		return
	}

	log.Printf("[INFO] gateway: Interface %s state changed to %s on agent %s", interfaceName, state, agent.ID)

	newStatus := mapStateToStatus(state)

	// State-Change-Detection: Skip if status unchanged
	if !g.checkInterfaceStatusChanged(interfaceName, agent.ID, newStatus) {
		return
	}

	// Update database
	if !g.updateInterfaceStatusInDB(interfaceName, agent.ID, newStatus) {
		return
	}

	// Log event
	g.logInterfaceStateChangeEvent(interfaceName, agent.ID, state)

	log.Printf("[INFO] gateway: Interface %s status updated to %s", interfaceName, newStatus)
	g.broadcastInterfaceStatusChange(interfaceName, agent.ID, newStatus, state)
}

// mapStateToStatus converts interface state to database status
func mapStateToStatus(state string) string {
	if state == "up" {
		return "active"
	}
	return "inactive"
}

// checkInterfaceStatusChanged checks if interface status actually changed
func (g *Gateway) checkInterfaceStatusChanged(interfaceName, agentID, newStatus string) bool {
	var currentStatus string
	err := g.dbManager.GetDB().QueryRowContext(context.Background(), `
		SELECT status FROM wireguard_interfaces
		WHERE interface_name = $1 AND agent_id = $2
	`, interfaceName, agentID).Scan(&currentStatus)

	if err != nil {
		log.Printf("[ERROR] gateway: Failed to query interface status for %s: %v", interfaceName, err)
		return false
	}

	if currentStatus == newStatus {
		log.Printf("[DEBUG] gateway: Interface %s status unchanged (%s), skipping duplicate event", interfaceName, currentStatus)
		return false
	}

	return true
}

// updateInterfaceStatusInDB updates interface status in database
func (g *Gateway) updateInterfaceStatusInDB(interfaceName, agentID, newStatus string) bool {
	result, err := g.dbManager.GetDB().ExecContext(context.Background(), `
		UPDATE wireguard_interfaces
		SET status = $1, updated_at = NOW()
		WHERE interface_name = $2 AND agent_id = $3
	`, newStatus, interfaceName, agentID)

	if err != nil {
		log.Printf("[ERROR] gateway: Failed to update interface status for %s: %v", interfaceName, err)
		return false
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		log.Printf("[WARN] gateway: No interface found to update for %s on agent %s", interfaceName, agentID)
		return false
	}

	return true
}

// logInterfaceStateChangeEvent logs interface state change to database
func (g *Gateway) logInterfaceStateChangeEvent(interfaceName, agentID, state string) {
	eventID := fmt.Sprintf("state_change_%s_%d", interfaceName, time.Now().UnixNano())
	eventType := "state_change_" + state

	_, err := g.dbManager.GetDB().ExecContext(context.Background(), `
		INSERT INTO interface_control_events (
			event_id, interface_name, agent_id, event_type, triggered_by, success, error_message
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, eventID, interfaceName, agentID, eventType, "system", true, "")

	if err != nil {
		log.Printf("[ERROR] gateway: Failed to log interface state change event: %v", err)
	}
}

// broadcastInterfaceStatusChange sends interface status update to all frontend WebSocket clients
func (g *Gateway) broadcastInterfaceStatusChange(interfaceName, agentID, status, state string) {
	updateMessage := map[string]interface{}{
		"type": "interface_status_update",
		"data": map[string]interface{}{
			"interface_name": interfaceName,
			"agent_id":       agentID,
			"status":         status,
			"state":          state,
			"timestamp":      time.Now().Unix(),
		},
	}

	// Use existing broadcast mechanism to send to frontend clients
	g.BroadcastToFrontendClients(updateMessage)
	log.Printf("[DEBUG] gateway: Broadcast interface %s status change to frontend clients", interfaceName)
}
