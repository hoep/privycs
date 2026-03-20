package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

// ============================================================================
// SURICATA UPDATE API HANDLERS
// ============================================================================
//
// This file contains Suricata update-related API handlers.
// Extracted from suricata_api_handlers.go for CLAUDE.md compliance.
//
// HANDLER FUNCTIONS:
// - HandleCheckUpdate
// - HandlePerformUpdate
// - HandleUpdateRules
// - HandleCheckRulesetUpdate

// ============================================================================
// HANDLER: CHECK UPDATE
// ============================================================================

// HandleCheckUpdate checks if Suricata update is available on agent
func (g *Gateway) HandleCheckUpdate(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	requestID := generateRequestID()

	// Extract agent_id from query parameters
	agentID := r.URL.Query().Get("agent_id")
	if agentID == "" {
		g.sendErrorResponse(w, requestID, http.StatusBadRequest,
			"VALIDATION_ERROR", "Missing required parameter: agent_id", "")
		return
	}

	// Check if agent is connected
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists {
		g.sendErrorResponse(w, requestID, http.StatusNotFound,
			"AGENT_OFFLINE", "Target agent is not connected", agentID)
		return
	}

	// Send check update command to agent via WebSocket
	wsMessage := GatewayMessage{
		Type: "command",
		Data: map[string]interface{}{
			"command": "suricata_check_update",
		},
		RequestID: requestID,
	}

	if err := agent.SendMessage(wsMessage); err != nil {
		log.Printf("ERROR: [Suricata API] Failed to send check update command - AgentID: %s", agentID)
		g.sendErrorResponse(w, requestID, http.StatusInternalServerError,
			"WEBSOCKET_ERROR", "Failed to send command to agent", err.Error())
		return
	}

	// Log performance metric
	elapsed := time.Since(startTime)
	log.Printf("INFO: [Suricata API] Check update command sent - AgentID: %s, Duration: %dms",
		agentID, elapsed.Milliseconds())

	// Send immediate response - result will be broadcast via WebSocket
	wrappedResponse := map[string]interface{}{
		"status": "success",
		"data": map[string]interface{}{
			"message": "Check update command sent to agent",
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", requestID)
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(wrappedResponse); err != nil {
		log.Printf("Warning: Failed to encode JSON response: %v", err)
	}
}

// ============================================================================
// HANDLER: PERFORM UPDATE
// ============================================================================

// HandlePerformUpdate initiates Suricata update on agent
func (g *Gateway) HandlePerformUpdate(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	requestID := generateRequestID()

	// Parse request body
	var req struct {
		AgentID string `json:"agent_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		g.sendErrorResponse(w, requestID, http.StatusBadRequest,
			"VALIDATION_ERROR", "Invalid JSON request body", err.Error())
		return
	}
	defer func() {
		if err := r.Body.Close(); err != nil {
			// Failed to close response body
		}
	}()

	if req.AgentID == "" {
		g.sendErrorResponse(w, requestID, http.StatusBadRequest,
			"VALIDATION_ERROR", "agent_id is required", "")
		return
	}

	// Check if agent is connected
	g.agentsMutex.RLock()
	agent, exists := g.agents[req.AgentID]
	g.agentsMutex.RUnlock()

	if !exists {
		g.sendErrorResponse(w, requestID, http.StatusNotFound,
			"AGENT_OFFLINE", "Target agent is not connected", req.AgentID)
		return
	}

	// Send update command to agent
	wsMessage := GatewayMessage{
		Type: "suricata_update",
		Data: map[string]interface{}{},
	}

	if err := agent.SendMessage(wsMessage); err != nil {
		log.Printf("ERROR: [Suricata API] Failed to send update command - AgentID: %s", req.AgentID)
		g.sendErrorResponse(w, requestID, http.StatusInternalServerError,
			"WEBSOCKET_ERROR", "Failed to send command to agent", err.Error())
		return
	}

	elapsed := time.Since(startTime)
	log.Printf("INFO: [Suricata API] Update command sent - AgentID: %s, Duration: %dms",
		req.AgentID, elapsed.Milliseconds())

	wrappedResponse := map[string]interface{}{
		"status": "success",
		"data": map[string]interface{}{
			"message": "Suricata update initiated",
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", requestID)
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(wrappedResponse); err != nil {
		log.Printf("Warning: Failed to encode JSON response: %v", err)
	}
}

// ============================================================================
// HANDLER: UPDATE RULES
// ============================================================================

// HandleUpdateRules initiates ruleset update on agent
func (g *Gateway) HandleUpdateRules(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	requestID := generateRequestID()

	// Parse request body
	var req struct {
		AgentID string `json:"agent_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		g.sendErrorResponse(w, requestID, http.StatusBadRequest,
			"VALIDATION_ERROR", "Invalid JSON request body", err.Error())
		return
	}
	defer func() {
		if err := r.Body.Close(); err != nil {
			// Failed to close response body
		}
	}()

	if req.AgentID == "" {
		g.sendErrorResponse(w, requestID, http.StatusBadRequest,
			"VALIDATION_ERROR", "agent_id is required", "")
		return
	}

	// Check if agent is connected
	g.agentsMutex.RLock()
	agent, exists := g.agents[req.AgentID]
	g.agentsMutex.RUnlock()

	if !exists {
		g.sendErrorResponse(w, requestID, http.StatusNotFound,
			"AGENT_OFFLINE", "Target agent is not connected", req.AgentID)
		return
	}

	// Send update rules command to agent (as command type so it gets routed through handleCommand)
	wsMessage := GatewayMessage{
		Type: "command",
		Data: map[string]interface{}{
			"command":   "suricata_update_rules",
			"arguments": map[string]interface{}{},
		},
	}

	if err := agent.SendMessage(wsMessage); err != nil {
		log.Printf("ERROR: [Suricata API] Failed to send update rules command - AgentID: %s", req.AgentID)
		g.sendErrorResponse(w, requestID, http.StatusInternalServerError,
			"WEBSOCKET_ERROR", "Failed to send command to agent", err.Error())
		return
	}

	elapsed := time.Since(startTime)
	log.Printf("INFO: [Suricata API] Update rules command sent - AgentID: %s, Duration: %dms",
		req.AgentID, elapsed.Milliseconds())

	wrappedResponse := map[string]interface{}{
		"status": "success",
		"data": map[string]interface{}{
			"message": "Ruleset update initiated",
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", requestID)
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(wrappedResponse); err != nil {
		log.Printf("Warning: Failed to encode JSON response: %v", err)
	}
}

// ============================================================================
// HANDLER: CHECK RULESET UPDATE
// ============================================================================

// HandleCheckRulesetUpdate checks if ruleset update is available on agent
func (g *Gateway) HandleCheckRulesetUpdate(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	requestID := generateRequestID()

	// Extract agent_id from query parameters
	agentID := r.URL.Query().Get("agent_id")
	if agentID == "" {
		g.sendErrorResponse(w, requestID, http.StatusBadRequest,
			"VALIDATION_ERROR", "Missing required parameter: agent_id", "")
		return
	}

	// Check if agent is connected
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists {
		g.sendErrorResponse(w, requestID, http.StatusNotFound,
			"AGENT_OFFLINE", "Target agent is not connected", agentID)
		return
	}

	// Send check ruleset update command to agent via WebSocket
	wsMessage := GatewayMessage{
		Type: "command",
		Data: map[string]interface{}{
			"command": "suricata_check_ruleset_update",
		},
		RequestID: requestID,
	}

	if err := agent.SendMessage(wsMessage); err != nil {
		log.Printf("ERROR: [Suricata API] Failed to send check ruleset update command - AgentID: %s", agentID)
		g.sendErrorResponse(w, requestID, http.StatusInternalServerError,
			"WEBSOCKET_ERROR", "Failed to send command to agent", err.Error())
		return
	}

	elapsed := time.Since(startTime)
	log.Printf("INFO: [Suricata API] Check ruleset update command sent - AgentID: %s, Duration: %dms",
		agentID, elapsed.Milliseconds())

	// Send immediate response - result will be broadcast via WebSocket
	wrappedResponse := map[string]interface{}{
		"status": "success",
		"data": map[string]interface{}{
			"message": "Check ruleset update command sent to agent",
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", requestID)
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(wrappedResponse); err != nil {
		log.Printf("Warning: Failed to encode JSON response: %v", err)
	}
}
