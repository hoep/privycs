package main

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/hoep/privycs/pkg/logger"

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

// logCommandUpdateFailed logs that the report of an agent on a command was not
// recorded. For a command that is not tracked there is nothing to record.
func logCommandUpdateFailed(step string, commandID uuid.UUID, err error) {
	var unknown commandNotTrackedError
	if errors.As(err, &unknown) {
		logger.Debug("Report on command %s (%s): %v", commandID, step, err)
		return
	}
	logger.Error("Failed to %s command %s: %v", step, commandID, err)
}

// handleCommandAcknowledgment processes command acknowledgment from agent
func (g *Gateway) handleCommandAcknowledgment(agent *AgentConnection, msg GatewayMessage) {
	data := msg.Data

	commandIDStr, ok := data["command_id"].(string)
	if !ok {
		logger.Error("Missing command_id in command_ack from agent %s", agent.ID)
		return
	}

	commandID, err := uuid.Parse(commandIDStr)
	if err != nil {
		logger.Error("Invalid command_id format in command_ack: %v", err)
		return
	}

	// Update command state
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := g.commandTracker.AcknowledgeCommand(ctx, commandID); err != nil {
		logCommandUpdateFailed("acknowledge", commandID, err)
		return
	}

	logger.Info("[Gateway] Command acknowledged: id=%s agent=%s", commandID, agent.ID)
}

// handleCommandStart processes command execution start from agent
func (g *Gateway) handleCommandStart(agent *AgentConnection, msg GatewayMessage) {
	data := msg.Data

	commandIDStr, ok := data["command_id"].(string)
	if !ok {
		logger.Error("Missing command_id in command_start from agent %s", agent.ID)
		return
	}

	commandID, err := uuid.Parse(commandIDStr)
	if err != nil {
		logger.Error("Invalid command_id format in command_start: %v", err)
		return
	}

	// Update command state
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := g.commandTracker.StartExecution(ctx, commandID); err != nil {
		logCommandUpdateFailed("start", commandID, err)
		return
	}

	logger.Info("[Gateway] Command execution started: id=%s agent=%s", commandID, agent.ID)
}

// handleCommandComplete processes command completion from agent
func (g *Gateway) handleCommandComplete(agent *AgentConnection, msg GatewayMessage) {
	data := msg.Data

	commandIDStr, ok := data["command_id"].(string)
	if !ok {
		logger.Error("Missing command_id in command_complete from agent %s", agent.ID)
		return
	}

	commandID, err := uuid.Parse(commandIDStr)
	if err != nil {
		logger.Error("Invalid command_id format in command_complete: %v", err)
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
		logCommandUpdateFailed("complete", commandID, err)
		return
	}

	logger.Info("[Gateway] Command completed: id=%s agent=%s success=%v", commandID, agent.ID, success)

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
		logger.Error("Failed to marshal command completion event: %v", err)
		return
	}

	// Broadcast to all frontend subscribers
	// Note: This requires WebSocket broadcast infrastructure for frontend
	logger.Info("[Gateway] Broadcasting command completion: %s", string(eventJSON))
}

// broadcastToAgent sends message to specific agent via WebSocket
func (g *Gateway) broadcastToAgent(agentID string, message []byte) {
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists {
		logger.Error("Agent %s not connected, cannot send message", agentID)
		return
	}

	// Create Gateway message
	var msgData map[string]interface{}
	if err := json.Unmarshal(message, &msgData); err != nil {
		logger.Error("Failed to unmarshal message for agent %s: %v", agentID, err)
		return
	}

	gatewayMsg := GatewayMessage{
		Type:      "command",
		Timestamp: time.Now(),
		Data:      msgData,
	}

	// Send via command channel (non-blocking)
	if err := agent.TrySendCommand(gatewayMsg); err != nil {
		logger.Error("Message for agent %s dropped: %v", agentID, err)
		return
	}
	logger.Info("[Gateway] Sent command to agent %s", agentID)
}
