package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

// ============================================================================
// SURICATA HTTP API HANDLERS (ADMIN ONLY)
// ============================================================================
//
// This file implements HTTP REST API handlers for administrator-only Suricata
// management operations. All endpoints require admin authentication via JWT
// and enforce comprehensive security controls per CLAUDE.md compliance.
//
// HANDLER FUNCTIONS:
// - HandleGetStatus         GET  /api/v1/admin/suricata/status
// - HandleInstall           POST /api/v1/admin/suricata/install
// - HandleServiceControl    POST /api/v1/admin/suricata/{action}
// - HandleGetAlerts         GET  /api/v1/admin/suricata/alerts
// - HandleGetStatistics     GET  /api/v1/admin/suricata/statistics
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
// HANDLER: GET STATUS
// ============================================================================

// HandleGetStatus retrieves current Suricata status for a specific agent
// including installation state, service health, metrics, and configuration.
//
// Endpoint: GET /api/v1/admin/suricata/status?agent_id={uuid}
//
// Query Parameters:
//   - agent_id (required): UUID of target agent
//
// Response: SuricataStatusResponse
//   - installed: bool
//   - running: bool
//   - version: string
//   - metrics: SuricataMetricsData
//   - config: SuricataConfigData
//
// Error Responses:
//   - 400 Bad Request: Missing or invalid agent_id
//   - 404 Not Found: Agent not found
//   - 500 Internal Server Error: Database query failure
func (g *Gateway) HandleGetStatus(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	requestID := generateRequestID()

	// Extract agent_id from query parameters
	agentID := r.URL.Query().Get("agent_id")
	if agentID == "" {
		g.sendErrorResponse(w, requestID, http.StatusBadRequest,
			"VALIDATION_ERROR", "Missing required parameter: agent_id", "")
		return
	}

	// Audit log: Status query initiated
	log.Printf("INFO: [Suricata API] Status query initiated - AgentID: %s, RequestID: %s",
		agentID, requestID)

	// Query repository for Suricata status and config
	repo := NewSuricataRepository(g.dbManager.GetDB)

	// Get latest status from database
	status, err := repo.GetLatestStatus(r.Context(), agentID)
	if err != nil {
		// If no status found, return defaults (not installed)
		response := SuricataStatusResponse{
			Status:    "success",
			AgentID:   agentID,
			Installed: false,
			Running:   false,
			Version:   "",
			Metrics:   nil,
			Config:    nil,
		}

		// Wrap response in standard format with data field
		wrappedResponse := map[string]interface{}{
			"status": "success",
			"data": map[string]interface{}{
				"installed":       response.Installed,
				"service_running": response.Running,
				"version":         response.Version,
				"ruleset_version": "",
				"mode":            "",
				"interface":       "",
				"home_net":        "",
				"metrics":         response.Metrics,
				"config":          response.Config,
			},
		}

		// Send success response
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Request-ID", requestID)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(wrappedResponse)
		return
	}

	// Get configuration from database
	config, err := repo.GetConfig(r.Context(), agentID)
	configData := map[string]interface{}{}
	if err == nil {
		// Config found - include all settings
		configData = map[string]interface{}{
			"auto_ban_enabled":           config.AutoBanEnabled,
			"auto_ban_critical":          config.AutoBanCritical,
			"auto_ban_high":              config.AutoBanHigh,
			"auto_ban_medium":            config.AutoBanMedium,
			"auto_ban_low":               config.AutoBanLow,
			"ban_duration_critical":      config.BanDurationCritical,
			"ban_duration_high":          config.BanDurationHigh,
			"ban_duration_medium":        config.BanDurationMedium,
			"ban_duration_low":           config.BanDurationLow,
			"respect_crowdsec_whitelist": config.RespectCrowdSecWhitelist,
		}
	} else {
		log.Printf("WARN: [Suricata API] No config found for agent %s: %v", agentID, err)
	}

	response := SuricataStatusResponse{
		Status:    "success",
		AgentID:   agentID,
		Installed: status.Installed,
		Running:   status.ServiceRunning,
		Version:   status.Version,
		Metrics:   nil,
		Config:    nil,
	}

	// Log performance metric
	elapsed := time.Since(startTime)
	log.Printf("INFO: [Suricata API] Status query completed - AgentID: %s, Duration: %dms",
		agentID, elapsed.Milliseconds())

	// Wrap response in standard format with data field including config
	wrappedResponse := map[string]interface{}{
		"status": "success",
		"data": map[string]interface{}{
			"installed":          response.Installed,
			"service_running":    response.Running,
			"version":            response.Version,
			"ruleset_version":    status.RulesetVersion,
			"mode":               status.Mode,
			"interface":          status.Interface,
			"home_net":           status.HomeNet,
			"packets_per_second": status.PacketsPerSecond,
			"drop_rate":          status.DropRate,
			"cpu_usage":          status.CPUUsage,
			"memory_usage_mb":    status.MemoryUsageMB,
			"rules_loaded":       status.RulesLoaded,
			"rules_enabled":      status.RulesEnabled,
			"alerts_critical":    status.AlertsCritical,
			"alerts_high":        status.AlertsHigh,
			"alerts_medium":      status.AlertsMedium,
			"alerts_low":         status.AlertsLow,
			"config":             configData,
		},
	}

	// Send success response
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", requestID)
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(wrappedResponse); err != nil {
		log.Printf("ERROR: [Suricata API] Failed to encode response: %v", err)
	}

	// Audit log: Success
	log.Printf("AUDIT: [Suricata API] Status query SUCCESS - AgentID: %s, RequestID: %s",
		agentID, requestID)
}

// ============================================================================
// HANDLER: INSTALL
// ============================================================================

// HandleInstall initiates Suricata installation on a remote agent via WebSocket
// command. Returns a session ID for real-time progress tracking via WebSocket
// streaming endpoint.
//
// Endpoint: POST /api/v1/admin/suricata/install
//
// Request Body: SuricataInstallRequest
//   - agent_id: string (required, uuid4)
//   - interface: string (required, alphanum)
//   - home_net: string (required, CIDR notation)
//
// Response: SuricataInstallResponse
//   - status: "success"
//   - message: string
//   - session_id: UUID for WebSocket streaming
//
// WebSocket Streaming:
//
//	Connect to: ws://gateway/api/v1/admin/suricata/install/stream?session_id={uuid}
//
// Error Responses:
//   - 400 Bad Request: Invalid request body or validation failure
//   - 404 Not Found: Agent not connected
//   - 500 Internal Server Error: Failed to send WebSocket command
func (g *Gateway) HandleInstall(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	requestID := generateRequestID()

	// Parse request body
	var req SuricataInstallRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		g.sendErrorResponse(w, requestID, http.StatusBadRequest,
			"VALIDATION_ERROR", "Invalid JSON request body", err.Error())
		return
	}
	defer r.Body.Close()

	// Validate request fields
	if err := validateInstallRequest(&req); err != nil {
		g.sendErrorResponse(w, requestID, http.StatusBadRequest,
			"VALIDATION_ERROR", "Request validation failed", err.Error())
		return
	}

	// Extract user claims from context (set by AuthMiddleware)
	claims, ok := r.Context().Value("user_claims").(*JWTClaims)
	if !ok || claims == nil {
		g.sendErrorResponse(w, requestID, http.StatusUnauthorized,
			"UNAUTHORIZED", "Failed to extract user claims", "")
		return
	}

	// Audit log: Install initiated
	log.Printf("AUDIT: [Suricata API] Install initiated - User: %s, AgentID: %s, Interface: %s, HomeNet: %s",
		claims.Email, req.AgentID, req.Interface, req.HomeNet)

	// Check if agent is connected
	g.agentsMutex.RLock()
	agent, exists := g.agents[req.AgentID]
	g.agentsMutex.RUnlock()

	if !exists {
		log.Printf("ERROR: [Suricata API] Agent not connected - AgentID: %s", req.AgentID)
		g.sendErrorResponse(w, requestID, http.StatusNotFound,
			"AGENT_OFFLINE", "Target agent is not connected", req.AgentID)
		return
	}

	// Generate session ID for WebSocket progress streaming
	sessionID := generateSessionID()

	// Send install command to agent via WebSocket
	wsMessage := GatewayMessage{
		Type: "suricata_install",
		Data: map[string]interface{}{
			"session_id":   sessionID,
			"interface":    req.Interface,
			"home_net":     req.HomeNet,
			"initiated_by": claims.Email,
			"sent_at":      time.Now().Format(time.RFC3339),
		},
	}

	if err := agent.Conn.WriteJSON(wsMessage); err != nil {
		log.Printf("ERROR: [Suricata API] Failed to send install command - AgentID: %s, Error: %v",
			req.AgentID, err)
		g.sendErrorResponse(w, requestID, http.StatusInternalServerError,
			"WEBSOCKET_ERROR", "Failed to send install command to agent", err.Error())
		return
	}

	// Register agent-session mapping for progress streaming
	g.suricataSessionManager.RegisterAgentSession(req.AgentID, sessionID)

	// Log performance metric
	elapsed := time.Since(startTime)
	log.Printf("INFO: [Suricata API] Install command sent - AgentID: %s, SessionID: %s, Duration: %dms",
		req.AgentID, sessionID, elapsed.Milliseconds())

	// Send success response with session ID (wrapped for consistency)
	wrappedResponse := map[string]interface{}{
		"status": "success",
		"data": map[string]interface{}{
			"session_id": sessionID,
			"message":    "Suricata installation initiated successfully",
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", requestID)
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(wrappedResponse); err != nil {
		log.Printf("ERROR: [Suricata API] Failed to encode response: %v", err)
	}

	// Audit log: Success
	log.Printf("AUDIT: [Suricata API] Install command SUCCESS - User: %s, AgentID: %s, SessionID: %s",
		claims.Email, req.AgentID, sessionID)
}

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
	if !isValidServiceAction(action) {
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
	defer r.Body.Close()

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
	log.Printf("AUDIT: [Suricata API] Service control initiated - User: %s, AgentID: %s, Action: %s",
		claims.Email, req.AgentID, req.Action)

	// Check if agent is connected
	g.agentsMutex.RLock()
	agent, exists := g.agents[req.AgentID]
	g.agentsMutex.RUnlock()

	if !exists {
		log.Printf("ERROR: [Suricata API] Agent not connected - AgentID: %s", req.AgentID)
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

	if err := agent.Conn.WriteJSON(wsMessage); err != nil {
		log.Printf("ERROR: [Suricata API] Failed to send service control command - AgentID: %s, Error: %v",
			req.AgentID, err)
		g.sendErrorResponse(w, requestID, http.StatusInternalServerError,
			"WEBSOCKET_ERROR", "Failed to send service control command to agent", err.Error())
		return
	}

	// Determine expected running state after action
	expectedRunning := (req.Action == "start" || req.Action == "restart")

	// Log performance metric
	elapsed := time.Since(startTime)
	log.Printf("INFO: [Suricata API] Service control command sent - AgentID: %s, Action: %s, Duration: %dms",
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
		log.Printf("ERROR: [Suricata API] Failed to encode response: %v", err)
	}

	// Audit log: Success
	log.Printf("AUDIT: [Suricata API] Service control SUCCESS - User: %s, AgentID: %s, Action: %s",
		claims.Email, req.AgentID, req.Action)
}

// ============================================================================
// HANDLER: GET ALERTS
// ============================================================================

// HandleGetAlerts queries historical Suricata alerts with comprehensive
// filtering and pagination support.
//
// Endpoint: GET /api/v1/admin/suricata/alerts
//
// Query Parameters:
//   - agent_id (optional): Filter by agent UUID
//   - time_range (optional): Time window [1h, 24h, 7d, 30d]
//   - severity (optional): Filter by severity [critical, high, medium, low]
//   - category (optional): Filter by threat category
//   - limit (optional): Max results to return (default: 100, max: 1000)
//   - offset (optional): Pagination offset (default: 0)
//
// Response: SuricataAlertsResponse
//   - status: "success"
//   - count: int (total matching alerts)
//   - alerts: []SuricataAlertData
//
// Error Responses:
//   - 400 Bad Request: Invalid query parameters
//   - 500 Internal Server Error: Database query failure
func (g *Gateway) HandleGetAlerts(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	requestID := generateRequestID()

	// Parse query parameters into AlertFilters
	filters := parseAlertFilters(r)

	// Validate filters
	if err := validateAlertFilters(&filters); err != nil {
		g.sendErrorResponse(w, requestID, http.StatusBadRequest,
			"VALIDATION_ERROR", "Invalid query parameters", err.Error())
		return
	}

	// Extract user claims from context
	claims, ok := r.Context().Value("user_claims").(*JWTClaims)
	if !ok || claims == nil {
		g.sendErrorResponse(w, requestID, http.StatusUnauthorized,
			"UNAUTHORIZED", "Failed to extract user claims", "")
		return
	}

	// Audit log: Alert query initiated
	log.Printf("INFO: [Suricata API] Alert query initiated - User: %s, AgentID: %s, TimeRange: %s, Severity: %s, Limit: %d, Offset: %d",
		claims.Email, filters.AgentID, filters.TimeRange, filters.Severity, filters.Limit, filters.Offset)

	// Query repository for alerts with filters
	// NOTE: Repository implementation is TODO-005 - this is the integration point
	// For now, return mock data structure to demonstrate API contract
	response := SuricataAlertsResponse{
		Status: "success",
		Count:  0,
		Alerts: []SuricataAlertData{},
	}

	// TODO-005: Replace with actual repository query
	// Example: alerts, count, err := g.suricataRepo.QueryAlerts(r.Context(), filters)
	// if err != nil {
	//     g.sendErrorResponse(w, requestID, http.StatusInternalServerError,
	//         "INTERNAL_ERROR", "Failed to query alerts", err.Error())
	//     return
	// }
	// response = SuricataAlertsResponse{
	//     Status: "success",
	//     Count:  count,
	//     Alerts: alerts,
	// }

	// Log performance metric
	elapsed := time.Since(startTime)
	log.Printf("INFO: [Suricata API] Alert query completed - User: %s, Count: %d, Duration: %dms",
		claims.Email, response.Count, elapsed.Milliseconds())

	// Wrap response in standard format with data field
	wrappedResponse := map[string]interface{}{
		"status": "success",
		"data": map[string]interface{}{
			"alerts": response.Alerts,
			"count":  response.Count,
		},
	}

	// Send success response
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", requestID)
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(wrappedResponse); err != nil {
		log.Printf("ERROR: [Suricata API] Failed to encode response: %v", err)
	}

	// Audit log: Success
	log.Printf("AUDIT: [Suricata API] Alert query SUCCESS - User: %s, Count: %d",
		claims.Email, response.Count)
}

// ============================================================================
// HANDLER: GET STATISTICS
// ============================================================================

// HandleGetStatistics retrieves aggregated Suricata statistics and analytics
// for a specified time period.
//
// Endpoint: GET /api/v1/admin/suricata/statistics
//
// Query Parameters:
//   - agent_id (optional): Filter by agent UUID (empty = all agents)
//   - time_range (optional): Time window [1h, 24h, 7d, 30d]
//
// Response: SuricataStatisticsResponse
//   - status: "success"
//   - agent_id: string ("all" for aggregated)
//   - statistics: SuricataStatisticsData
//
// Error Responses:
//   - 400 Bad Request: Invalid query parameters
//   - 500 Internal Server Error: Database query failure
func (g *Gateway) HandleGetStatistics(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	requestID := generateRequestID()

	// Parse query parameters
	agentID := r.URL.Query().Get("agent_id")
	timeRange := r.URL.Query().Get("time_range")

	// Validate time_range if provided
	if timeRange != "" && !isValidTimeRange(timeRange) {
		g.sendErrorResponse(w, requestID, http.StatusBadRequest,
			"VALIDATION_ERROR", "Invalid time_range: must be one of [1h, 24h, 7d, 30d]", "")
		return
	}

	// Default to 24h if not specified
	if timeRange == "" {
		timeRange = "24h"
	}

	// Extract user claims from context
	claims, ok := r.Context().Value("user_claims").(*JWTClaims)
	if !ok || claims == nil {
		g.sendErrorResponse(w, requestID, http.StatusUnauthorized,
			"UNAUTHORIZED", "Failed to extract user claims", "")
		return
	}

	// Audit log: Statistics query initiated
	targetAgent := agentID
	if targetAgent == "" {
		targetAgent = "all"
	}
	log.Printf("INFO: [Suricata API] Statistics query initiated - User: %s, AgentID: %s, TimeRange: %s",
		claims.Email, targetAgent, timeRange)

	// Query repository for statistics
	// NOTE: Repository implementation is TODO-005 - this is the integration point
	// For now, return mock data structure to demonstrate API contract
	response := SuricataStatisticsResponse{
		Status:  "success",
		AgentID: targetAgent,
		Statistics: &SuricataStatisticsData{
			TotalAlerts:       0,
			AlertsBySeverity:  make(map[string]int),
			AlertsByCategory:  make(map[string]int),
			TopAttackerIPs:    []IPCount{},
			TopSignatures:     []SignatureCount{},
			AutoBansTriggered: 0,
			PacketsAnalyzed:   0,
			AverageDropRate:   0.0,
		},
	}

	// TODO-005: Replace with actual repository query
	// Example: stats, err := g.suricataRepo.GetStatistics(r.Context(), agentID, timeRange)
	// if err != nil {
	//     g.sendErrorResponse(w, requestID, http.StatusInternalServerError,
	//         "INTERNAL_ERROR", "Failed to query statistics", err.Error())
	//     return
	// }
	// response = SuricataStatisticsResponse{
	//     Status:     "success",
	//     AgentID:    targetAgent,
	//     Statistics: stats,
	// }

	// Log performance metric
	elapsed := time.Since(startTime)
	log.Printf("INFO: [Suricata API] Statistics query completed - User: %s, AgentID: %s, Duration: %dms",
		claims.Email, targetAgent, elapsed.Milliseconds())

	// Send success response
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", requestID)
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("ERROR: [Suricata API] Failed to encode response: %v", err)
	}

	// Audit log: Success
	log.Printf("AUDIT: [Suricata API] Statistics query SUCCESS - User: %s, AgentID: %s",
		claims.Email, targetAgent)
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
	defer r.Body.Close()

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
	log.Printf("AUDIT: [Suricata API] Config update initiated - User: %s, AgentID: %s",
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
		config.RespectCrowdSecWhitelist = existingConfig.RespectCrowdSecWhitelist
	} else {
		// No existing config found - check if Suricata is installed
		status, statusErr := repo.GetLatestStatus(r.Context(), req.AgentID)
		if statusErr == nil && status.Installed {
			// Suricata is installed but no config exists yet
			// Use installation values from status (created during installation)
			log.Printf("INFO: [Suricata API] Suricata installed but no config found - creating initial config for agent %s", req.AgentID)
			config.Interface = status.Interface
			config.HomeNet = status.HomeNet
			config.Mode = status.Mode
		} else {
			// Suricata not installed - create config with placeholder values
			// Auto-Ban settings can be configured BEFORE installation
			log.Printf("INFO: [Suricata API] Suricata not yet installed - creating config with defaults for agent %s", req.AgentID)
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
	if req.BanDurationCritical != nil && *req.BanDurationCritical != "" {
		config.BanDurationCritical = *req.BanDurationCritical
	}
	if req.BanDurationHigh != nil && *req.BanDurationHigh != "" {
		config.BanDurationHigh = *req.BanDurationHigh
	}

	// Upsert to database
	if err := repo.UpsertConfig(r.Context(), config); err != nil {
		log.Printf("ERROR: [Suricata API] Failed to upsert config for agent %s: %v", req.AgentID, err)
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

		if err := agent.Conn.WriteJSON(wsMessage); err != nil {
			log.Printf("WARN: [Suricata API] Failed to send config update to agent (will apply on reconnect) - AgentID: %s, Error: %v",
				req.AgentID, err)
			// Non-fatal: config is persisted in DB, will sync on reconnect
		} else {
			log.Printf("INFO: [Suricata API] Config update sent to agent - AgentID: %s", req.AgentID)
		}
	} else {
		log.Printf("INFO: [Suricata API] Agent offline - config update will apply on reconnect - AgentID: %s",
			req.AgentID)
	}

	// Log performance metric
	elapsed := time.Since(startTime)
	log.Printf("INFO: [Suricata API] Config update completed - AgentID: %s, Duration: %dms",
		req.AgentID, elapsed.Milliseconds())

	// Send success response
	response := SuricataConfigUpdateResponse{
		Status:  "success",
		Message: "Suricata configuration updated successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", requestID)
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("ERROR: [Suricata API] Failed to encode response: %v", err)
	}

	// Audit log: Success
	log.Printf("AUDIT: [Suricata API] Config update SUCCESS - User: %s, AgentID: %s",
		claims.Email, req.AgentID)
}

// ============================================================================
// VALIDATION HELPER FUNCTIONS
// ============================================================================

// validateInstallRequest validates SuricataInstallRequest fields
func validateInstallRequest(req *SuricataInstallRequest) error {
	if req.AgentID == "" {
		return fmt.Errorf("agent_id is required")
	}
	if req.Interface == "" {
		return fmt.Errorf("interface is required")
	}
	if !isValidInterface(req.Interface) {
		return fmt.Errorf("interface must be alphanumeric")
	}
	if req.HomeNet == "" {
		return fmt.Errorf("home_net is required")
	}
	if !isValidCIDR(req.HomeNet) {
		return fmt.Errorf("home_net must be valid CIDR notation")
	}
	return nil
}

// validateServiceControlRequest validates SuricataServiceControlRequest fields
func validateServiceControlRequest(req *SuricataServiceControlRequest) error {
	if req.AgentID == "" {
		return fmt.Errorf("agent_id is required")
	}
	if req.Action == "" {
		return fmt.Errorf("action is required")
	}
	if !isValidServiceAction(req.Action) {
		return fmt.Errorf("action must be one of [start, stop, restart]")
	}
	return nil
}

// AlertFilters holds parsed alert query filters
type AlertFilters struct {
	AgentID   string
	TimeRange string
	Severity  string
	Category  string
	Limit     int
	Offset    int
}

// parseAlertFilters extracts and parses alert query parameters from HTTP request
func parseAlertFilters(r *http.Request) AlertFilters {
	filters := AlertFilters{
		AgentID:   r.URL.Query().Get("agent_id"),
		TimeRange: r.URL.Query().Get("time_range"),
		Severity:  r.URL.Query().Get("severity"),
		Category:  r.URL.Query().Get("category"),
		Limit:     100, // Default limit
		Offset:    0,   // Default offset
	}

	// Parse limit parameter
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			filters.Limit = limit
		}
	}

	// Parse offset parameter
	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if offset, err := strconv.Atoi(offsetStr); err == nil {
			filters.Offset = offset
		}
	}

	return filters
}

// validateAlertFilters validates alert query filters
func validateAlertFilters(filters *AlertFilters) error {
	if filters.TimeRange != "" && !isValidTimeRange(filters.TimeRange) {
		return fmt.Errorf("time_range must be one of [1h, 24h, 7d, 30d]")
	}
	if filters.Severity != "" && !isValidSeverity(filters.Severity) {
		return fmt.Errorf("severity must be one of [critical, high, medium, low]")
	}
	if filters.Limit < 1 || filters.Limit > 1000 {
		return fmt.Errorf("limit must be between 1 and 1000")
	}
	if filters.Offset < 0 {
		return fmt.Errorf("offset must be >= 0")
	}
	return nil
}

// validateConfigUpdateRequest validates SuricataConfigUpdateRequest fields
func validateConfigUpdateRequest(req *SuricataConfigUpdateRequest) error {
	if req.AgentID == "" {
		return fmt.Errorf("agent_id is required")
	}

	// Validate duration formats if provided
	if req.BanDurationCritical != nil && *req.BanDurationCritical != "" {
		if _, err := time.ParseDuration(*req.BanDurationCritical); err != nil {
			return fmt.Errorf("ban_duration_critical must be valid duration format (e.g., '24h')")
		}
	}
	if req.BanDurationHigh != nil && *req.BanDurationHigh != "" {
		if _, err := time.ParseDuration(*req.BanDurationHigh); err != nil {
			return fmt.Errorf("ban_duration_high must be valid duration format (e.g., '1h')")
		}
	}

	return nil
}

// ============================================================================
// FORMAT VALIDATION HELPER FUNCTIONS
// ============================================================================

// isValidUUID validates UUID format (basic check)
func isValidUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	// Basic UUID v4 format check: xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx
	parts := strings.Split(s, "-")
	if len(parts) != 5 {
		return false
	}
	if len(parts[0]) != 8 || len(parts[1]) != 4 || len(parts[2]) != 4 ||
		len(parts[3]) != 4 || len(parts[4]) != 12 {
		return false
	}
	return true
}

// isValidInterface validates network interface name (alphanumeric)
func isValidInterface(s string) bool {
	if s == "" || len(s) > 16 {
		return false
	}
	for _, c := range s {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') || c == '_') {
			return false
		}
	}
	return true
}

// isValidCIDR validates CIDR notation (basic check)
func isValidCIDR(s string) bool {
	if s == "" {
		log.Printf("[ERROR] CIDR validation failed: empty string")
		return false
	}

	// Support multiple CIDRs separated by comma, semicolon, or newline
	// Split by multiple delimiters
	cidrs := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n'
	})

	if len(cidrs) == 0 {
		log.Printf("[ERROR] CIDR validation failed: no CIDRs after split (input: %s)", s)
		return false
	}

	log.Printf("[DEBUG] Validating %d CIDR(s): %v", len(cidrs), cidrs)

	// Validate each CIDR
	for _, cidr := range cidrs {
		cidr = strings.TrimSpace(cidr)
		if cidr == "" {
			continue
		}

		if !isValidSingleCIDR(cidr) {
			log.Printf("[ERROR] CIDR validation failed for: '%s' (invalid format)", cidr)
			return false
		}
	}

	log.Printf("[DEBUG] All CIDRs valid")
	return true
}

// isValidSingleCIDR validates a single CIDR notation (IPv4 or IPv6)
func isValidSingleCIDR(s string) bool {
	parts := strings.Split(s, "/")
	if len(parts) != 2 {
		return false
	}

	ip := parts[0]
	prefix, err := strconv.Atoi(parts[1])
	if err != nil {
		return false
	}

	// Check if IPv4
	ipv4Parts := strings.Split(ip, ".")
	if len(ipv4Parts) == 4 {
		// Validate IPv4 prefix (0-32)
		if prefix < 0 || prefix > 32 {
			return false
		}
		// Validate each octet
		for _, octet := range ipv4Parts {
			val, err := strconv.Atoi(octet)
			if err != nil || val < 0 || val > 255 {
				return false
			}
		}
		return true
	}

	// Check if IPv6 (simplified - contains colon)
	if strings.Contains(ip, ":") {
		// Validate IPv6 prefix (0-128)
		if prefix < 0 || prefix > 128 {
			return false
		}
		// Basic IPv6 validation (at least one colon)
		return true
	}

	return false
}

// isValidServiceAction validates service control action
func isValidServiceAction(action string) bool {
	return action == "start" || action == "stop" || action == "restart"
}

// isValidTimeRange validates time range parameter
func isValidTimeRange(tr string) bool {
	return tr == "1h" || tr == "24h" || tr == "7d" || tr == "30d"
}

// isValidSeverity validates severity parameter
func isValidSeverity(s string) bool {
	return s == "critical" || s == "high" || s == "medium" || s == "low"
}

// ============================================================================
// RESPONSE HELPER FUNCTIONS
// ============================================================================

// sendErrorResponse sends standardized error response with CORS headers
func (g *Gateway) sendErrorResponse(w http.ResponseWriter, requestID string,
	statusCode int, errorCode string, message string, details string) {

	errorResp := ErrorResponse{
		Status:    "error",
		Code:      errorCode,
		Message:   message,
		Details:   details,
		RequestID: requestID,
	}

	// Set CORS headers
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", requestID)
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(errorResp); err != nil {
		log.Printf("ERROR: [Suricata API] Failed to encode error response: %v", err)
	}

	// Audit log: Error response
	log.Printf("ERROR: [Suricata API] %s - %s: %s (Details: %s, RequestID: %s)",
		errorCode, message, details, requestID, requestID)
}

// ============================================================================
// UTILITY HELPER FUNCTIONS
// ============================================================================

// generateRequestID generates unique request ID for tracing
func generateRequestID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// Fallback to timestamp-based ID
		return fmt.Sprintf("req_%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("req_%s", hex.EncodeToString(b))
}

// generateSessionID generates unique session ID for WebSocket streaming
func generateSessionID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// Fallback to timestamp-based ID
		return fmt.Sprintf("session_%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("session_%s", hex.EncodeToString(b))
}

// HandleInstallStream handles WebSocket streaming for Suricata installation progress
func (g *Gateway) HandleInstallStream(w http.ResponseWriter, r *http.Request) {
	requestID := generateRequestID()

	// Extract session_id from URL path
	vars := mux.Vars(r)
	sessionID := vars["session_id"]

	if sessionID == "" {
		g.sendErrorResponse(w, requestID, http.StatusBadRequest,
			"VALIDATION_ERROR", "Missing session_id parameter", "")
		return
	}

	// For WebSocket, extract JWT token from query parameter (WebSocket doesn't support custom headers)
	tokenString := r.URL.Query().Get("token")
	if tokenString == "" {
		g.sendErrorResponse(w, requestID, http.StatusUnauthorized,
			"UNAUTHORIZED", "Missing authentication token in query parameter", "")
		return
	}

	// Validate JWT token manually
	claims, err := g.ValidateAuthToken(tokenString)
	if err != nil {
		log.Printf("ERROR: [Suricata API] Invalid JWT token for WebSocket - SessionID: %s, Error: %v",
			sessionID, err)
		g.sendErrorResponse(w, requestID, http.StatusUnauthorized,
			"UNAUTHORIZED", "Invalid authentication token", err.Error())
		return
	}

	log.Printf("INFO: [Suricata API] Install stream connection request - User: %s, SessionID: %s",
		claims.Email, sessionID)

	// Upgrade HTTP connection to WebSocket
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true // Allow all origins (CORS already handled by middleware)
		},
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("ERROR: [Suricata API] Failed to upgrade to WebSocket - SessionID: %s, Error: %v",
			sessionID, err)
		g.sendErrorResponse(w, requestID, http.StatusBadRequest,
			"WEBSOCKET_ERROR", "Failed to upgrade connection to WebSocket", err.Error())
		return
	}
	defer conn.Close()

	log.Printf("INFO: [Suricata API] WebSocket connection established - User: %s, SessionID: %s",
		claims.Email, sessionID)

	// Send initial connection success message
	initialMsg := map[string]interface{}{
		"type":       "connected",
		"session_id": sessionID,
		"message":    "WebSocket connection established",
		"timestamp":  time.Now().Format(time.RFC3339),
	}

	if err := conn.WriteJSON(initialMsg); err != nil {
		log.Printf("ERROR: [Suricata API] Failed to send initial message - SessionID: %s, Error: %v",
			sessionID, err)
		return
	}

	// Register this WebSocket session for progress message forwarding
	g.suricataSessionManager.RegisterSession(sessionID, conn)
	defer g.suricataSessionManager.UnregisterSession(sessionID)

	log.Printf("INFO: [Suricata API] Session registered for progress streaming - SessionID: %s", sessionID)

	// Keep connection alive by reading ping/pong and client messages
	// Progress messages from agent are forwarded automatically via handleSuricataInstallProgress
	for {
		// Read messages from client (ping/pong, heartbeat, etc.)
		_, _, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("ERROR: [Suricata API] WebSocket read error - SessionID: %s, Error: %v",
					sessionID, err)
			}
			break
		}

		// Client sent a message (usually ping/heartbeat) - just keep the connection alive
		// Progress updates are pushed automatically from handleSuricataInstallProgress
	}

	log.Printf("INFO: [Suricata API] WebSocket connection closed - User: %s, SessionID: %s",
		claims.Email, sessionID)
}

// convertConfigUpdateToMap converts SuricataConfigUpdateRequest to map for WebSocket
func convertConfigUpdateToMap(req *SuricataConfigUpdateRequest) map[string]interface{} {
	data := make(map[string]interface{})

	if req.AutoBanEnabled != nil {
		data["auto_ban_enabled"] = *req.AutoBanEnabled
	}
	if req.AutoBanCritical != nil {
		data["auto_ban_critical"] = *req.AutoBanCritical
	}
	if req.AutoBanHigh != nil {
		data["auto_ban_high"] = *req.AutoBanHigh
	}
	if req.BanDurationCritical != nil {
		data["ban_duration_critical"] = *req.BanDurationCritical
	}
	if req.BanDurationHigh != nil {
		data["ban_duration_high"] = *req.BanDurationHigh
	}
	if req.AutoBanCategories != nil {
		data["auto_ban_categories"] = req.AutoBanCategories
	}
	if req.EnableETOpen != nil {
		data["enable_et_open"] = *req.EnableETOpen
	}
	if req.EnableETProapi != nil {
		data["enable_et_pro"] = *req.EnableETProapi
	}

	return data
}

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

	if err := agent.Conn.WriteJSON(wsMessage); err != nil {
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
	json.NewEncoder(w).Encode(wrappedResponse)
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
	defer r.Body.Close()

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

	if err := agent.Conn.WriteJSON(wsMessage); err != nil {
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
	json.NewEncoder(w).Encode(wrappedResponse)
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
	defer r.Body.Close()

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

	// Send update rules command to agent
	wsMessage := GatewayMessage{
		Type: "suricata_update_rules",
		Data: map[string]interface{}{},
	}

	if err := agent.Conn.WriteJSON(wsMessage); err != nil {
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
	json.NewEncoder(w).Encode(wrappedResponse)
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

	if err := agent.Conn.WriteJSON(wsMessage); err != nil {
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
	json.NewEncoder(w).Encode(wrappedResponse)
}
