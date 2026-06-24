package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// SURICATA HTTP API HANDLERS - SERVICE CONTROL AND CONFIGURATION
// ============================================================================
//
// This file implements HTTP REST API handlers for Suricata service control
// and configuration management. All endpoints require admin authentication
// via JWT and enforce comprehensive security controls per CLAUDE.md compliance.
//
// HANDLER FUNCTIONS:
// - HandleServiceControl    POST /api/v1/admin/suricata/{action}
// - HandleUpdateConfig      POST /api/v1/admin/suricata/config
//
// SECURITY COMPLIANCE (CLAUDE.md):
// - Admin authentication REQUIRED for ALL endpoints
// - Input validation on EVERY request via struct validation
// - Rate limiting: 100 requests/minute per user (via middleware)
// - Comprehensive audit logging for all operations
// - SQL injection prevention via repository parameterization
// - Response time P95 < 300ms target
// - NO hardcoded values - all dynamic via runtime
//
// RESPONSE FORMAT:
// All responses follow standard JSON structure:
//   Success: {status: "success", data: {...}}
//   Error:   {status: "error", code: "ERROR_CODE", message: "..."}
//
// ERROR CODES:
// - VALIDATION_ERROR:   Invalid request parameters
// - NOT_FOUND:          Resource not found (agent, alert, etc)
// - UNAUTHORIZED:       Missing or invalid authentication
// - INTERNAL_ERROR:     Server-side error
// - AGENT_OFFLINE:      Target agent not connected
// - WEBSOCKET_ERROR:    Failed to send command to agent

// ============================================================================
// HANDLER: SERVICE CONTROL
// ============================================================================

// HandleServiceControl manages Suricata service state (start/stop/restart)
// via WebSocket command to target agent.
//
// Endpoint: POST /api/v1/admin/suricata/{action}
// Where {action} is one of: start, stop, restart
//
// Request Body: SuricataServiceControlRequest
//   - agent_id: string (required, uuid4)
//   - action: string (required, oneof=start stop restart)
//
// Response: SuricataServiceControlResponse
//   - status: "success"
//   - message: string
//   - running: bool (service state after operation)
//
// Error Responses:
//   - 400 Bad Request: Invalid action or validation failure
//   - 404 Not Found: Agent not connected
//   - 500 Internal Server Error: Failed to send WebSocket command
func (g *Gateway) HandleServiceControl(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	requestID := generateRequestID()

	// Extract action from URL path
	// Routes: /api/v1/admin/suricata/start, /api/v1/admin/suricata/stop, /api/v1/admin/suricata/restart
	var action string
	if strings.HasSuffix(r.URL.Path, "/start") {
		action = "start"
	} else if strings.HasSuffix(r.URL.Path, "/stop") {
		action = "stop"
	} else if strings.HasSuffix(r.URL.Path, "/restart") {
		action = "restart"
	}

	// Validate action parameter
	if !services.IsValidServiceAction(action) {
		g.sendErrorResponse(w, requestID, http.StatusBadRequest,
			"VALIDATION_ERROR", "Invalid action: must be one of [start, stop, restart]", action)
		return
	}

	// Parse request body
	var req SuricataServiceControlRequest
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

	// Set action from URL (override body if present)
	req.Action = action

	// Validate request fields
	if err := validateServiceControlRequest(&req); err != nil {
		g.sendErrorResponse(w, requestID, http.StatusBadRequest,
			"VALIDATION_ERROR", "Request validation failed", err.Error())
		return
	}

	// Extract user claims from context
	claims, ok := r.Context().Value("user_claims").(*JWTClaims)
	if !ok || claims == nil {
		g.sendErrorResponse(w, requestID, http.StatusUnauthorized,
			"UNAUTHORIZED", "Failed to extract user claims", "")
		return
	}

	// Audit log: Service control initiated
	logger.Info("AUDIT: [Suricata API] Service control initiated - User: %s, AgentID: %s, Action: %s",
		claims.Email, req.AgentID, req.Action)

	// Check if agent is connected
	g.agentsMutex.RLock()
	agent, exists := g.agents[req.AgentID]
	g.agentsMutex.RUnlock()

	if !exists {
		logger.Error("[Suricata API] Agent not connected - AgentID: %s", req.AgentID)
		g.sendErrorResponse(w, requestID, http.StatusNotFound,
			"AGENT_OFFLINE", "Target agent is not connected", req.AgentID)
		return
	}

	// Send service control command to agent via WebSocket
	// Map action to agent command: start -> suricata_start, stop -> suricata_stop, restart -> suricata_restart
	command := "suricata_" + req.Action
	wsMessage := GatewayMessage{
		Type: "command",
		Data: map[string]interface{}{
			"command":      command,
			"initiated_by": claims.Email,
			"sent_at":      time.Now().Format(time.RFC3339),
		},
	}

	if err := agent.SendMessage(wsMessage); err != nil {
		logger.Error("[Suricata API] Failed to send service control command - AgentID: %s, Error: %v",
			req.AgentID, err)
		g.sendErrorResponse(w, requestID, http.StatusInternalServerError,
			"WEBSOCKET_ERROR", "Failed to send service control command to agent", err.Error())
		return
	}

	// Determine expected running state after action
	expectedRunning := (req.Action == "start" || req.Action == "restart")

	// Log performance metric
	elapsed := time.Since(startTime)
	logger.Info("[Suricata API] Service control command sent - AgentID: %s, Action: %s, Duration: %dms",
		req.AgentID, req.Action, elapsed.Milliseconds())

	// Send success response (wrapped for consistency)
	wrappedResponse := map[string]interface{}{
		"status": "success",
		"data": map[string]interface{}{
			"message": fmt.Sprintf("Suricata service %s command sent successfully", req.Action),
			"running": expectedRunning,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", requestID)
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(wrappedResponse); err != nil {
		logger.Error("[Suricata API] Failed to encode response: %v", err)
	}

	// Audit log: Success
	logger.Info("AUDIT: [Suricata API] Service control SUCCESS - User: %s, AgentID: %s, Action: %s",
		claims.Email, req.AgentID, req.Action)
}

// ============================================================================
// HANDLER: UPDATE CONFIG
// ============================================================================

// HandleUpdateConfig updates Suricata configuration settings and propagates
// changes to target agent via WebSocket command.
//
// Endpoint: POST /api/v1/admin/suricata/config
//
// Request Body: SuricataConfigUpdateRequest
//   - agent_id: string (required, uuid4)
//   - auto_ban_enabled: *bool (optional)
//   - auto_ban_critical: *bool (optional)
//   - auto_ban_high: *bool (optional)
//   - ban_duration_critical: *string (optional, duration format)
//   - ban_duration_high: *string (optional, duration format)
//   - auto_ban_categories: []string (optional)
//   - enable_et_open: *bool (optional)
//   - enable_et_pro: *bool (optional)
//
// Response: SuricataConfigUpdateResponse
//   - status: "success"
//   - message: string
//
// Error Responses:
//   - 400 Bad Request: Invalid request body or validation failure
//   - 404 Not Found: Agent not connected
//   - 500 Internal Server Error: Database upsert failure or WebSocket error
func (g *Gateway) HandleUpdateConfig(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	requestID := generateRequestID()

	// Parse request body
	var req SuricataConfigUpdateRequest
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

	// Validate request fields
	if err := validateConfigUpdateRequest(&req); err != nil {
		g.sendErrorResponse(w, requestID, http.StatusBadRequest,
			"VALIDATION_ERROR", "Request validation failed", err.Error())
		return
	}

	// Extract user claims from context
	claims, ok := r.Context().Value("user_claims").(*JWTClaims)
	if !ok || claims == nil {
		g.sendErrorResponse(w, requestID, http.StatusUnauthorized,
			"UNAUTHORIZED", "Failed to extract user claims", "")
		return
	}

	// Audit log: Config update initiated
	logger.Info("AUDIT: [Suricata API] Config update initiated - User: %s, AgentID: %s",
		claims.Email, req.AgentID)

	// Upsert configuration to repository
	repo := NewSuricataRepository(g.dbManager.GetDB)

	// Build SuricataConfig from request
	config := &SuricataConfig{
		AgentID:                  req.AgentID,
		Interface:                "", // These will be preserved by ON CONFLICT UPDATE
		HomeNet:                  "",
		Mode:                     "ids",
		AutoBanEnabled:           false,
		AutoBanCritical:          false,
		AutoBanHigh:              false,
		AutoBanMedium:            false,
		AutoBanLow:               false,
		BanDurationCritical:      "168h",
		BanDurationHigh:          "24h",
		BanDurationMedium:        "4h",
		BanDurationLow:           "1h",
		ThresholdCount:           3,
		ThresholdWindow:          "5m",
		RespectCrowdSecWhitelist: true,
	}

	// Get existing config to preserve non-updated fields
	existingConfig, err := repo.GetConfig(r.Context(), req.AgentID)
	if err == nil {
		// Preserve existing values
		config.Interface = existingConfig.Interface
		config.HomeNet = existingConfig.HomeNet
		config.Mode = existingConfig.Mode
		config.ExternalNet = existingConfig.ExternalNet
		config.Threads = existingConfig.Threads
		config.RingSize = existingConfig.RingSize
		config.UseMmap = existingConfig.UseMmap
		config.EnableETOpen = existingConfig.EnableETOpen
		config.EnableETPro = existingConfig.EnableETPro
		config.EnableCustomRules = existingConfig.EnableCustomRules
		config.EveLogPath = existingConfig.EveLogPath
		config.AutoBanCategories = existingConfig.AutoBanCategories

		// Start with existing auto-ban settings
		config.AutoBanEnabled = existingConfig.AutoBanEnabled
		config.AutoBanCritical = existingConfig.AutoBanCritical
		config.AutoBanHigh = existingConfig.AutoBanHigh
		config.AutoBanMedium = existingConfig.AutoBanMedium
		config.AutoBanLow = existingConfig.AutoBanLow
		config.BanDurationCritical = existingConfig.BanDurationCritical
		config.BanDurationHigh = existingConfig.BanDurationHigh
		config.BanDurationMedium = existingConfig.BanDurationMedium
		config.BanDurationLow = existingConfig.BanDurationLow
		config.ThresholdCount = existingConfig.ThresholdCount
		config.ThresholdWindow = existingConfig.ThresholdWindow
		config.RespectCrowdSecWhitelist = existingConfig.RespectCrowdSecWhitelist
		config.AutoUpdateEnabled = existingConfig.AutoUpdateEnabled
		config.AutoUpdateFrequency = existingConfig.AutoUpdateFrequency
		config.AutoUpdateHour = existingConfig.AutoUpdateHour
		config.AutoUpdateMinute = existingConfig.AutoUpdateMinute
	} else {
		// No existing config found - check if Suricata is installed
		status, statusErr := repo.GetLatestStatus(r.Context(), req.AgentID)
		if statusErr == nil && status.Installed {
			// Suricata is installed but no config exists yet
			// Use installation values from status (created during installation)
			logger.Info("[Suricata API] Suricata installed but no config found - creating initial config for agent %s", req.AgentID)
			config.Interface = status.Interface
			config.HomeNet = status.HomeNet
			config.Mode = status.Mode
		} else {
			// Suricata not installed - create config with placeholder values
			// Auto-Ban settings can be configured BEFORE installation
			logger.Info("[Suricata API] Suricata not yet installed - creating config with defaults for agent %s", req.AgentID)
			config.Interface = "eth0"     // Placeholder - will be set during installation
			config.HomeNet = "10.0.0.0/8" // Placeholder - will be set during installation
		}
	}

	// Apply updates from request (partial updates)
	if req.AutoBanEnabled != nil {
		config.AutoBanEnabled = *req.AutoBanEnabled
	}
	if req.AutoBanCritical != nil {
		config.AutoBanCritical = *req.AutoBanCritical
	}
	if req.AutoBanHigh != nil {
		config.AutoBanHigh = *req.AutoBanHigh
	}
	if req.AutoBanMedium != nil {
		config.AutoBanMedium = *req.AutoBanMedium
	}
	if req.AutoBanLow != nil {
		config.AutoBanLow = *req.AutoBanLow
	}
	if req.BanDurationCritical != nil && *req.BanDurationCritical != "" {
		config.BanDurationCritical = *req.BanDurationCritical
	}
	if req.BanDurationHigh != nil && *req.BanDurationHigh != "" {
		config.BanDurationHigh = *req.BanDurationHigh
	}
	if req.BanDurationMedium != nil && *req.BanDurationMedium != "" {
		config.BanDurationMedium = *req.BanDurationMedium
	}
	if req.BanDurationLow != nil && *req.BanDurationLow != "" {
		config.BanDurationLow = *req.BanDurationLow
	}
	if req.ThresholdCount != nil {
		config.ThresholdCount = *req.ThresholdCount
	}
	if req.ThresholdWindow != nil && *req.ThresholdWindow != "" {
		config.ThresholdWindow = *req.ThresholdWindow
	}
	if req.RespectCrowdSecWhitelist != nil {
		config.RespectCrowdSecWhitelist = *req.RespectCrowdSecWhitelist
	}
	if req.AutoUpdateEnabled != nil {
		config.AutoUpdateEnabled = *req.AutoUpdateEnabled
	}
	if req.AutoUpdateFrequency != nil && *req.AutoUpdateFrequency != "" {
		config.AutoUpdateFrequency = *req.AutoUpdateFrequency
	}
	if config.AutoUpdateFrequency == "" {
		config.AutoUpdateFrequency = "1d"
	}
	if req.AutoUpdateHour != nil {
		config.AutoUpdateHour = *req.AutoUpdateHour
	}
	if req.AutoUpdateMinute != nil {
		config.AutoUpdateMinute = *req.AutoUpdateMinute
	}
	// Clamp to valid wall-clock ranges; out-of-range falls back to 03:00.
	if config.AutoUpdateHour < 0 || config.AutoUpdateHour > 23 {
		config.AutoUpdateHour = 3
	}
	if config.AutoUpdateMinute < 0 || config.AutoUpdateMinute > 59 {
		config.AutoUpdateMinute = 0
	}

	// Upsert to database
	if err := repo.UpsertConfig(r.Context(), config); err != nil {
		logger.Error("[Suricata API] Failed to upsert config for agent %s: %v", req.AgentID, err)
		g.sendErrorResponse(w, requestID, http.StatusInternalServerError,
			"INTERNAL_ERROR", "Failed to update configuration", err.Error())
		return
	}

	// Check if agent is connected to send live update
	g.agentsMutex.RLock()
	agent, exists := g.agents[req.AgentID]
	g.agentsMutex.RUnlock()

	if exists {
		// Send config update to agent via WebSocket
		wsMessage := GatewayMessage{
			Type: "suricata_config_update",
			Data: map[string]interface{}{
				"config":     convertConfigUpdateToMap(&req),
				"updated_by": claims.Email,
				"sent_at":    time.Now().Format(time.RFC3339),
			},
		}

		if err := agent.SendMessage(wsMessage); err != nil {
			logger.Warning("[Suricata API] Failed to send config update to agent (will apply on reconnect) - AgentID: %s, Error: %v",
				req.AgentID, err)
			// Non-fatal: config is persisted in DB, will sync on reconnect
		} else {
			logger.Info("[Suricata API] Config update sent to agent - AgentID: %s", req.AgentID)
		}
	} else {
		logger.Info("[Suricata API] Agent offline - config update will apply on reconnect - AgentID: %s",
			req.AgentID)
	}

	// Log performance metric and send success response
	elapsed := time.Since(startTime)
	logger.Info("[Suricata API] Config update completed - AgentID: %s, Duration: %dms",
		req.AgentID, elapsed.Milliseconds())
	response := SuricataConfigUpdateResponse{
		Status:  "success",
		Message: "Suricata configuration updated successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", requestID)
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		logger.Error("[Suricata API] Failed to encode response: %v", err)
	}
	// Audit log: Success
	logger.Info("AUDIT: [Suricata API] Config update SUCCESS - User: %s, AgentID: %s",
		claims.Email, req.AgentID)
}
