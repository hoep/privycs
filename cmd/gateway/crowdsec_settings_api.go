package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// ============================================================================
// CROWDSEC SETTINGS TYPES
// ============================================================================

// CrowdSecSettings represents CrowdSec configuration for an agent
type CrowdSecSettings struct {
	AgentID               string    `json:"agent_id"`
	BanDuration           string    `json:"ban_duration"`           // e.g., "4h", "24h", "168h"
	ProgressiveBan        bool      `json:"progressive_ban"`        // Enable progressive ban escalation
	ProgressiveMultiplier int       `json:"progressive_multiplier"` // 2, 3, or 4
	DebugMode             bool      `json:"debug_mode"`             // Enable CrowdSec debug logging
	UpdatedAt             time.Time `json:"updated_at"`
}

// CrowdSecSettingsUpdateRequest is the request to update settings
type CrowdSecSettingsUpdateRequest struct {
	BanDuration           string `json:"ban_duration"`
	ProgressiveBan        bool   `json:"progressive_ban"`
	ProgressiveMultiplier int    `json:"progressive_multiplier"`
	DebugMode             bool   `json:"debug_mode"`
}

// ============================================================================
// API HANDLERS
// ============================================================================

// handleGetCrowdSecSettings returns CrowdSec settings for an agent

func (g *Gateway) handleGetCrowdSecSettings(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	// Query settings from database
	var settings CrowdSecSettings
	query := `
		SELECT agent_id, ban_duration, progressive_ban, progressive_multiplier, debug_mode, updated_at
		FROM crowdsec_settings
		WHERE agent_id = $1
	`

	err := g.dbManager.GetDB().QueryRow(query, agentID).Scan(
		&settings.AgentID,
		&settings.BanDuration,
		&settings.ProgressiveBan,
		&settings.ProgressiveMultiplier,
		&settings.DebugMode,
		&settings.UpdatedAt,
	)

	if err != nil {
		log.Printf("[ERROR] Failed to get CrowdSec settings for agent %s: %v", agentID, err)

		// Return default settings if not found
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"success": true,
			"settings": CrowdSecSettings{
				AgentID:               agentID,
				BanDuration:           "4h",
				ProgressiveBan:        false,
				ProgressiveMultiplier: 3,
				DebugMode:             false,
				UpdatedAt:             time.Now(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":  true,
		"settings": settings,
	})
}

// handleUpdateCrowdSecSettings updates CrowdSec settings and sends update to agent via WebSocket
func (g *Gateway) handleUpdateCrowdSecSettings(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	// Parse request body
	var req CrowdSecSettingsUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("[ERROR] Failed to parse CrowdSec settings update request: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "Invalid request body",
		})
		return
	}

	// Validate ban_duration format
	validDurations := map[string]bool{
		"1h": true, "2h": true, "4h": true, "8h": true,
		"12h": true, "24h": true, "48h": true, "72h": true, "168h": true,
	}
	if !validDurations[req.BanDuration] {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "Invalid ban_duration. Must be one of: 1h, 2h, 4h, 8h, 12h, 24h, 48h, 72h, 168h",
		})
		return
	}

	// Validate progressive_multiplier
	if req.ProgressiveMultiplier < 2 || req.ProgressiveMultiplier > 4 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "Invalid progressive_multiplier. Must be 2, 3, or 4",
		})
		return
	}

	// Update database
	query := `
		INSERT INTO crowdsec_settings (agent_id, ban_duration, progressive_ban, progressive_multiplier, debug_mode, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		ON CONFLICT (agent_id)
		DO UPDATE SET
			ban_duration = EXCLUDED.ban_duration,
			progressive_ban = EXCLUDED.progressive_ban,
			progressive_multiplier = EXCLUDED.progressive_multiplier,
			debug_mode = EXCLUDED.debug_mode,
			updated_at = NOW()
	`

	_, err := g.dbManager.GetDB().Exec(query,
		agentID,
		req.BanDuration,
		req.ProgressiveBan,
		req.ProgressiveMultiplier,
		req.DebugMode,
	)

	if err != nil {
		log.Printf("[ERROR] Failed to update CrowdSec settings for agent %s: %v", agentID, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "Failed to save settings",
		})
		return
	}

	log.Printf("[INFO] CrowdSec settings updated for agent %s: ban_duration=%s, progressive_ban=%v, multiplier=%d, debug=%v",
		agentID, req.BanDuration, req.ProgressiveBan, req.ProgressiveMultiplier, req.DebugMode)

	// Send WebSocket message to agent to apply settings
	success := g.sendCrowdSecSettingsUpdate(agentID, req)

	if !success {
		log.Printf("[ERROR] Failed to send CrowdSec settings update to agent %s via WebSocket", agentID)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "Settings saved but failed to notify agent. Agent may be offline.",
		})
		return
	}

	// Return success immediately - agent will send response via WebSocket
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Settings update sent to agent. Please wait for confirmation...",
		"settings": CrowdSecSettings{
			AgentID:               agentID,
			BanDuration:           req.BanDuration,
			ProgressiveBan:        req.ProgressiveBan,
			ProgressiveMultiplier: req.ProgressiveMultiplier,
			DebugMode:             req.DebugMode,
			UpdatedAt:             time.Now(),
		},
	})
}

// sendCrowdSecSettingsUpdate sends settings update command to agent via WebSocket
func (g *Gateway) sendCrowdSecSettingsUpdate(agentID string, settings CrowdSecSettingsUpdateRequest) bool {
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists {
		log.Printf("[ERROR] Agent %s not connected via WebSocket", agentID)
		return false
	}

	// Create WebSocket message
	message := GatewayMessage{
		Type:      "crowdsec_settings_update",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"ban_duration":           settings.BanDuration,
			"progressive_ban":        settings.ProgressiveBan,
			"progressive_multiplier": settings.ProgressiveMultiplier,
			"debug_mode":             settings.DebugMode,
		},
	}

	// Send to agent
	agent.mutex.Lock()
	defer agent.mutex.Unlock()

	if err := agent.Conn.WriteJSON(message); err != nil {
		log.Printf("[ERROR] Failed to send crowdsec_settings_update to agent %s: %v", agentID, err)
		return false
	}

	log.Printf("[DEBUG] Sent crowdsec_settings_update to agent %s via WebSocket", agentID)
	return true
}

// handleCrowdSecSettingsUpdateResponse handles response from agent after settings update
func (g *Gateway) handleCrowdSecSettingsUpdateResponse(agent *AgentConnection, msg GatewayMessage) {
	agentID := agent.ID
	log.Printf("[DEBUG] Received crowdsec_settings_update_response from agent %s", agentID)

	// Extract response data
	success, _ := msg.Data["success"].(bool)
	message, _ := msg.Data["message"].(string)
	errorMsg, _ := msg.Data["error"].(string)

	if success {
		log.Printf("[SUCCESS] CrowdSec settings applied successfully on agent %s: %s", agentID, message)

		// Broadcast success to frontend clients
		g.broadcastCrowdSecSettingsUpdateSuccess(agentID, message)
	} else {
		log.Printf("[ERROR] CrowdSec settings update failed on agent %s: %s", agentID, errorMsg)

		// Broadcast error to frontend clients
		g.broadcastCrowdSecSettingsUpdateError(agentID, errorMsg)
	}
}

// broadcastCrowdSecSettingsUpdateSuccess broadcasts success notification to frontend
func (g *Gateway) broadcastCrowdSecSettingsUpdateSuccess(agentID, message string) {
	broadcastMsg := map[string]interface{}{
		"type": "crowdsec_settings_update_success",
		"data": map[string]interface{}{
			"agent_id":  agentID,
			"message":   message,
			"timestamp": time.Now().Unix(),
		},
	}

	g.BroadcastToFrontendClients(broadcastMsg)
	log.Printf("[DEBUG] Broadcast crowdsec_settings_update_success to frontend for agent %s", agentID)
}

// broadcastCrowdSecSettingsUpdateError broadcasts error notification to frontend
func (g *Gateway) broadcastCrowdSecSettingsUpdateError(agentID, errorMsg string) {
	broadcastMsg := map[string]interface{}{
		"type": "crowdsec_settings_update_error",
		"data": map[string]interface{}{
			"agent_id":  agentID,
			"error":     errorMsg,
			"timestamp": time.Now().Unix(),
		},
	}

	g.BroadcastToFrontendClients(broadcastMsg)
	log.Printf("[DEBUG] Broadcast crowdsec_settings_update_error to frontend for agent %s", agentID)
}

// ============================================================================
// CROWDSEC UPDATE MANAGEMENT
// ============================================================================

// handleCrowdSecCheckUpdateResponse handles response from agent after checking for updates
func (g *Gateway) handleCrowdSecCheckUpdateResponse(agent *AgentConnection, msg GatewayMessage) {
	agentID := agent.ID
	log.Printf("[INFO] Received check update response from agent %s: %+v", agentID, msg.Data)

	// Broadcast result to frontend
	broadcastData := map[string]interface{}{
		"type": "crowdsec_check_update_result",
		"data": map[string]interface{}{
			"agent_id": agentID,
			"result":   msg.Data,
		},
	}

	log.Printf("[DEBUG] Broadcasting crowdsec_check_update_result to frontend clients")
	g.BroadcastToFrontendClients(broadcastData)
}

// handleCrowdSecPerformUpdateResponse handles response from agent after performing update
func (g *Gateway) handleCrowdSecPerformUpdateResponse(agent *AgentConnection, msg GatewayMessage) {
	agentID := agent.ID
	log.Printf("[INFO] Received perform update response from agent %s: %+v", agentID, msg.Data)

	// Extract response data
	success, _ := msg.Data["success"].(bool)
	errorMsg, _ := msg.Data["error"].(string)
	result, _ := msg.Data["result"].(map[string]interface{})

	if success {
		newVersion := ""
		if result != nil {
			newVersion, _ = result["new_version"].(string)
		}
		log.Printf("[SUCCESS] CrowdSec updated successfully on agent %s to version %s", agentID, newVersion)
	} else {
		log.Printf("[ERROR] CrowdSec update failed on agent %s: %s", agentID, errorMsg)
	}

	// Broadcast result to frontend
	broadcastData := map[string]interface{}{
		"type": "crowdsec_perform_update_result",
		"data": map[string]interface{}{
			"agent_id": agentID,
			"success":  success,
			"error":    errorMsg,
			"result":   result,
		},
	}

	log.Printf("[DEBUG] Broadcasting crowdsec_perform_update_result to frontend clients")
	g.BroadcastToFrontendClients(broadcastData)
}

// ============================================================================
// API HANDLERS FOR UPDATE MANAGEMENT
// ============================================================================

// handleCrowdSecCheckUpdate triggers update check on agent via WebSocket
func (g *Gateway) handleCrowdSecCheckUpdate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	log.Printf("[INFO] Checking for CrowdSec updates on agent %s", agentID)

	// Check if agent is connected
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists {
		log.Printf("[ERROR] Agent %s not connected", agentID)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "Agent not connected",
		})
		return
	}

	// Send command to agent via WebSocket
	requestID := generateRequestID()
	message := GatewayMessage{
		Type:      "command",
		RequestID: requestID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "crowdsec_check_update",
		},
	}

	agent.mutex.Lock()
	err := agent.Conn.WriteJSON(message)
	agent.mutex.Unlock()

	if err != nil {
		log.Printf("[ERROR] Failed to send check update command to agent %s: %v", agentID, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "Failed to send command to agent",
		})
		return
	}

	log.Printf("[DEBUG] Sent crowdsec_check_update command to agent %s", agentID)

	// Return success - result will be broadcast via WebSocket
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":    true,
		"message":    "Update check initiated",
		"request_id": requestID,
	})
}

// handleCrowdSecPerformUpdate triggers update execution on agent via WebSocket
func (g *Gateway) handleCrowdSecPerformUpdate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	log.Printf("[INFO] Performing CrowdSec update on agent %s", agentID)

	// Check if agent is connected
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists {
		log.Printf("[ERROR] Agent %s not connected", agentID)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "Agent not connected",
		})
		return
	}

	// Send command to agent via WebSocket
	requestID := generateRequestID()
	message := GatewayMessage{
		Type:      "command",
		RequestID: requestID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "crowdsec_perform_update",
		},
	}

	agent.mutex.Lock()
	err := agent.Conn.WriteJSON(message)
	agent.mutex.Unlock()

	if err != nil {
		log.Printf("[ERROR] Failed to send perform update command to agent %s: %v", agentID, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "Failed to send command to agent",
		})
		return
	}

	log.Printf("[DEBUG] Sent crowdsec_perform_update command to agent %s", agentID)

	// Return success - result will be broadcast via WebSocket
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":    true,
		"message":    "Update initiated",
		"request_id": requestID,
	})
}
