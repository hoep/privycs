package main

import (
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

	timestamp := msg.Data["timestamp"]
	log.Printf("[INFO] gateway: Interface %s state changed to %s on agent %s at %v",
		interfaceName, state, agent.ID, timestamp)

	// Map state to database status
	var newStatus string
	if state == "up" {
		newStatus = "active"
	} else {
		newStatus = "inactive"
	}

	// Update interface status in database
	result, err := g.dbManager.GetDB().Exec(`
		UPDATE wireguard_interfaces
		SET status = $1, updated_at = NOW()
		WHERE interface_name = $2 AND agent_id = $3
	`, newStatus, interfaceName, agent.ID)

	if err != nil {
		log.Printf("[ERROR] gateway: Failed to update interface status for %s: %v", interfaceName, err)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		log.Printf("[WARN] gateway: No interface found to update for %s on agent %s", interfaceName, agent.ID)
		return
	}

	// Log the state change event with timestamp
	eventID := fmt.Sprintf("state_change_%s_%d", interfaceName, time.Now().UnixNano())
	eventType := "state_change_" + state

	_, err = g.dbManager.GetDB().Exec(`
		INSERT INTO interface_control_events (
			event_id,
			interface_name,
			agent_id,
			event_type,
			triggered_by,
			success,
			error_message
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, eventID, interfaceName, agent.ID, eventType, "system", true, "")

	if err != nil {
		log.Printf("[ERROR] gateway: Failed to log interface state change event: %v", err)
	} else {
		log.Printf("[DEBUG] gateway: Interface state change event logged with ID: %s", eventID)
	}

	log.Printf("[INFO] gateway: Interface %s status updated to %s (state: %s)", interfaceName, newStatus, state)

	// Broadcast status change to all connected frontend clients for real-time UI update
	g.broadcastInterfaceStatusChange(interfaceName, agent.ID, newStatus, state)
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
