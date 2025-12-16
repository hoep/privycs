// cmd/gateway/suricata_websocket_commands.go
package main

import (
	"context"
	"fmt"
	"log"
	"time"
)

// ============================================================================
// WEBSOCKET COMMAND HANDLERS FOR SURICATA
// ============================================================================
//
// This file implements WebSocket command handlers for Gateway ↔ Agent
// communication for Suricata IDS/IPS management.
//
// Command handlers:
// - Installation command
// - Service control commands (start, stop, restart)
// - Status query command
// - Alert history query command
// - Rule reload command
// - Command transmission and response handling
//
// COMPLIANCE REQUIREMENTS (CLAUDE.md):
// - Input validation on all command parameters
// - Comprehensive error handling with context
// - Audit logging for all command executions
// - No hardcoded values (all parameters dynamic)

// ============================================================================
// INSTALLATION COMMAND HANDLER
// ============================================================================

// handleSuricataInstallCommand handles Suricata installation command
func (g *Gateway) handleSuricataInstallCommand(agent *AgentConnection, requestID string, arguments map[string]interface{}) {
	agentID := agent.ID

	// Extract installation parameters
	interfaceName, _ := arguments["interface"].(string)
	homeNet, _ := arguments["home_net"].(string)
	mode, _ := arguments["mode"].(string)

	// Validate required parameters
	if interfaceName == "" {
		g.sendWebSocketErrorResponse(agent, requestID, "interface parameter is required")
		return
	}

	if homeNet == "" {
		g.sendWebSocketErrorResponse(agent, requestID, "home_net parameter is required")
		return
	}

	// Validate mode (default to "ids" if not specified)
	if mode == "" {
		mode = "ids"
	}
	if mode != "ids" && mode != "ips" {
		g.sendWebSocketErrorResponse(agent, requestID, "mode must be 'ids' or 'ips'")
		return
	}

	log.Printf("[INFO] Processing Suricata installation for agent %s: interface=%s, home_net=%s, mode=%s",
		agentID, interfaceName, homeNet, mode)

	// Pre-deployment compliance validation
	config := &SuricataConfig{
		AgentID:   agentID,
		Interface: interfaceName,
		HomeNet:   homeNet,
		Mode:      mode,
	}

	if err := g.ValidateSuricataDeployment(agentID, config); err != nil {
		log.Printf("[ERROR] Suricata deployment validation failed for agent %s: %v", agentID, err)
		g.sendWebSocketErrorResponse(agent, requestID, fmt.Sprintf("deployment validation failed: %v", err))
		return
	}

	// Send installation command to agent
	response := g.sendCommandToAgent(agent, CmdSuricataInstall, arguments, 5*time.Minute)

	if response == nil {
		log.Printf("[ERROR] No response from agent %s for installation command", agentID)
		g.sendWebSocketErrorResponse(agent, requestID, "agent did not respond to installation command")
		return
	}

	// Store configuration in database
	repo := g.getSuricataRepository()
	ctx := context.Background()
	if err := repo.UpsertConfig(ctx, config); err != nil {
		log.Printf("[ERROR] Failed to store Suricata config for agent %s: %v", agentID, err)
	}

	log.Printf("[SUCCESS] Suricata installation initiated for agent %s", agentID)
}

// ============================================================================
// SERVICE COMMAND HANDLERS
// ============================================================================

// handleSuricataServiceCommand handles service control commands (start, stop, restart)
func (g *Gateway) handleSuricataServiceCommand(agent *AgentConnection, requestID string, action string, arguments map[string]interface{}) {
	agentID := agent.ID

	log.Printf("[INFO] Processing Suricata service command for agent %s: action=%s", agentID, action)

	// Send service command to agent
	command := fmt.Sprintf("suricata_%s", action)
	response := g.sendCommandToAgent(agent, command, arguments, 30*time.Second)

	if response == nil {
		log.Printf("[ERROR] No response from agent %s for service %s command", agentID, action)
		g.sendWebSocketErrorResponse(agent, requestID, fmt.Sprintf("agent did not respond to %s command", action))
		return
	}

	log.Printf("[SUCCESS] Suricata service %s completed for agent %s", action, agentID)
}

// ============================================================================
// QUERY COMMAND HANDLERS
// ============================================================================

// handleSuricataGetStatusCommand handles status query command
func (g *Gateway) handleSuricataGetStatusCommand(agent *AgentConnection, requestID string, arguments map[string]interface{}) {
	agentID := agent.ID

	log.Printf("[INFO] Processing Suricata status query for agent %s", agentID)

	// Send status query to agent
	response := g.sendCommandToAgent(agent, CmdSuricataGetStatus, arguments, 10*time.Second)

	if response == nil {
		log.Printf("[ERROR] No response from agent %s for status query", agentID)
		g.sendWebSocketErrorResponse(agent, requestID, "agent did not respond to status query")
		return
	}

	log.Printf("[SUCCESS] Suricata status retrieved for agent %s", agentID)
}

// handleSuricataGetAlertsCommand handles alert history query command
func (g *Gateway) handleSuricataGetAlertsCommand(agent *AgentConnection, requestID string, arguments map[string]interface{}) {
	agentID := agent.ID

	// Extract query parameters
	limit, _ := arguments["limit"].(float64)
	if limit == 0 {
		limit = 100
	}

	offset, _ := arguments["offset"].(float64)

	log.Printf("[INFO] Processing Suricata alerts query for agent %s: limit=%d, offset=%d", agentID, int(limit), int(offset))

	// Query alerts from database
	repo := g.getSuricataRepository()
	filters := &AlertFilters{
		Limit:  int(limit),
		Offset: int(offset),
	}

	alerts, err := repo.GetAlerts(context.Background(), agentID, filters)
	if err != nil {
		log.Printf("[ERROR] Failed to query Suricata alerts for agent %s: %v", agentID, err)
		g.sendWebSocketErrorResponse(agent, requestID, fmt.Sprintf("failed to query alerts: %v", err))
		return
	}

	// Send alerts to agent
	g.sendSuccessResponse(agent, requestID, map[string]interface{}{
		"alerts": alerts,
		"count":  len(alerts),
	})

	log.Printf("[SUCCESS] Retrieved %d Suricata alerts for agent %s", len(alerts), agentID)
}

// handleSuricataReloadRulesCommand handles rule reload command
func (g *Gateway) handleSuricataReloadRulesCommand(agent *AgentConnection, requestID string, arguments map[string]interface{}) {
	agentID := agent.ID

	log.Printf("[INFO] Processing Suricata rule reload for agent %s", agentID)

	// Send reload command to agent
	response := g.sendCommandToAgent(agent, CmdSuricataReloadRules, arguments, 30*time.Second)

	if response == nil {
		log.Printf("[ERROR] No response from agent %s for rule reload command", agentID)
		g.sendWebSocketErrorResponse(agent, requestID, "agent did not respond to rule reload command")
		return
	}

	log.Printf("[SUCCESS] Suricata rules reloaded for agent %s", agentID)
}

// ============================================================================
// COMMAND TRANSMISSION HELPERS
// ============================================================================

// sendCommandToAgent sends a command to agent and waits for response
func (g *Gateway) sendCommandToAgent(agent *AgentConnection, command string, arguments map[string]interface{}, timeout time.Duration) map[string]interface{} {
	// Create command message
	msg := GatewayMessage{
		Type:      "command",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command":   command,
			"arguments": arguments,
		},
	}

	// Send message to agent using SendMessage for thread-safe write
	if err := agent.SendMessage(msg); err != nil {
		log.Printf("Warning: Failed to send WebSocket message: %v", err)
	}

	// TODO: Implement response waiting with timeout
	// This requires a response tracking mechanism
	return nil
}

// sendErrorResponse sends error response to agent
func (g *Gateway) sendWebSocketErrorResponse(agent *AgentConnection, requestID string, errorMsg string) {
	msg := GatewayMessage{
		Type:      "error",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		RequestID: requestID,
		Data: map[string]interface{}{
			"error": errorMsg,
		},
	}

	if err := agent.SendMessage(msg); err != nil {
		log.Printf("Warning: Failed to send WebSocket message: %v", err)
	}
}

// sendSuccessResponse sends success response to agent
func (g *Gateway) sendSuccessResponse(agent *AgentConnection, requestID string, data map[string]interface{}) {
	msg := GatewayMessage{
		Type:      "success",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		RequestID: requestID,
		Data:      data,
	}

	if err := agent.SendMessage(msg); err != nil {
		log.Printf("Warning: Failed to send WebSocket message: %v", err)
	}
}
