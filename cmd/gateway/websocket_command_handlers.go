package main

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/google/uuid"
)

// ============================================================================
// WEBSOCKET COMMAND ACKNOWLEDGMENT HANDLERS (Gateway)
// ============================================================================
//
// This file implements WebSocket handlers for receiving command acknowledgments
// and status updates from agents.
//
// MESSAGE TYPES:
// - command_ack: Agent acknowledged command receipt
// - command_start: Agent started command execution
// - command_complete: Agent completed command execution
//
// COMPLIANCE: CLAUDE.md
// - All functions <50 lines
// - Comprehensive error handling
// - Structured logging
// - Thread-safe operations

// handleCommandAcknowledgment processes command acknowledgment from agent
func (g *Gateway) handleCommandAcknowledgment(agent *AgentConnection, msg GatewayMessage) {
	data := msg.Data

	commandIDStr, ok := data["command_id"].(string)
	if !ok {
		log.Printf("[ERROR] Missing command_id in command_ack from agent %s", agent.ID)
		return
	}

	commandID, err := uuid.Parse(commandIDStr)
	if err != nil {
		log.Printf("[ERROR] Invalid command_id format in command_ack: %v", err)
		return
	}

	// Update command state
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := g.commandTracker.AcknowledgeCommand(ctx, commandID); err != nil {
		log.Printf("[ERROR] Failed to acknowledge command %s: %v", commandID, err)
		return
	}

	log.Printf("[Gateway] Command acknowledged: id=%s agent=%s", commandID, agent.ID)
}

// handleCommandStart processes command execution start from agent
func (g *Gateway) handleCommandStart(agent *AgentConnection, msg GatewayMessage) {
	data := msg.Data

	commandIDStr, ok := data["command_id"].(string)
	if !ok {
		log.Printf("[ERROR] Missing command_id in command_start from agent %s", agent.ID)
		return
	}

	commandID, err := uuid.Parse(commandIDStr)
	if err != nil {
		log.Printf("[ERROR] Invalid command_id format in command_start: %v", err)
		return
	}

	// Update command state
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := g.commandTracker.StartExecution(ctx, commandID); err != nil {
		log.Printf("[ERROR] Failed to start command execution %s: %v", commandID, err)
		return
	}

	log.Printf("[Gateway] Command execution started: id=%s agent=%s", commandID, agent.ID)
}

// handleCommandComplete processes command completion from agent
func (g *Gateway) handleCommandComplete(agent *AgentConnection, msg GatewayMessage) {
	data := msg.Data

	commandIDStr, ok := data["command_id"].(string)
	if !ok {
		log.Printf("[ERROR] Missing command_id in command_complete from agent %s", agent.ID)
		return
	}

	commandID, err := uuid.Parse(commandIDStr)
	if err != nil {
		log.Printf("[ERROR] Invalid command_id format in command_complete: %v", err)
		return
	}

	// Parse success flag
	success, _ := data["success"].(bool)

	// Parse error message
	errorMsg, _ := data["error"].(string)

	// Parse result data
	resultData := make(map[string]interface{})
	if result, ok := data["result"].(map[string]interface{}); ok {
		resultData = result
	}

	// Update command state
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := g.commandTracker.CompleteCommand(ctx, commandID, success, errorMsg, resultData); err != nil {
		log.Printf("[ERROR] Failed to complete command %s: %v", commandID, err)
		return
	}

	log.Printf("[Gateway] Command completed: id=%s agent=%s success=%v", commandID, agent.ID, success)

	// Broadcast completion event to WebSocket subscribers
	g.broadcastCommandCompletion(commandID, success, errorMsg, resultData)
}

// broadcastCommandCompletion broadcasts command completion to frontend WebSocket subscribers
func (g *Gateway) broadcastCommandCompletion(
	commandID uuid.UUID,
	success bool,
	errorMsg string,
	resultData map[string]interface{},
) {
	event := map[string]interface{}{
		"type":       "command_completed",
		"command_id": commandID.String(),
		"success":    success,
		"error":      errorMsg,
		"result":     resultData,
		"timestamp":  time.Now().Format(time.RFC3339),
	}

	eventJSON, err := json.Marshal(event)
	if err != nil {
		log.Printf("[ERROR] Failed to marshal command completion event: %v", err)
		return
	}

	// Broadcast to all frontend subscribers
	// Note: This requires WebSocket broadcast infrastructure for frontend
	log.Printf("[Gateway] Broadcasting command completion: %s", string(eventJSON))
}

// broadcastToAgent sends message to specific agent via WebSocket
func (g *Gateway) broadcastToAgent(agentID string, message []byte) {
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists {
		log.Printf("[ERROR] Agent %s not connected, cannot send message", agentID)
		return
	}

	// Create Gateway message
	var msgData map[string]interface{}
	if err := json.Unmarshal(message, &msgData); err != nil {
		log.Printf("[ERROR] Failed to unmarshal message for agent %s: %v", agentID, err)
		return
	}

	gatewayMsg := GatewayMessage{
		Type:      "command",
		Timestamp: time.Now(),
		Data:      msgData,
	}

	// Send via command channel (non-blocking)
	select {
	case agent.commandChannel <- gatewayMsg:
		log.Printf("[Gateway] Sent command to agent %s", agentID)
	default:
		log.Printf("[ERROR] Agent %s command channel full, dropping message", agentID)
	}
}
