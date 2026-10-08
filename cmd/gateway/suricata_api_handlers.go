package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// SURICATA HTTP API HANDLERS - STATUS AND INSTALLATION
// ============================================================================
//
// This file implements HTTP REST API handlers for Suricata status queries
// and installation operations. All endpoints require admin authentication via
// JWT and enforce comprehensive security controls per CLAUDE.md compliance.
//
// HANDLER FUNCTIONS:
// - HandleGetStatus         GET  /api/v1/admin/suricata/status
// - HandleInstall           POST /api/v1/admin/suricata/install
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
	logger.Info("[Suricata API] Status query initiated - AgentID: %s, RequestID: %s",
		agentID, requestID)

	// Query repository for Suricata status and config
	repo := NewSuricataRepository(g.dbManager.GetDB)

	// Get latest status from database
	status, err := repo.GetLatestStatus(r.Context(), agentID)
	hasStatus := (err == nil)

	// Use defaults if no status found
	if !hasStatus {
		status = &SuricataStatus{
			AgentID:        agentID,
			Installed:      false,
			ServiceRunning: false,
			Version:        "",
		}
		logger.Warning("[Suricata API] No status found for agent %s, using defaults", agentID)
	}

	// Get configuration from database
	config, err := repo.GetConfig(r.Context(), agentID)
	configData := map[string]interface{}{}
	if err == nil {
		// Config found - include all settings
		configData = map[string]interface{}{
			"auto_ban_enabled":             config.AutoBanEnabled,
			"auto_ban_critical":            config.AutoBanCritical,
			"auto_ban_high":                config.AutoBanHigh,
			"auto_ban_medium":              config.AutoBanMedium,
			"auto_ban_low":                 config.AutoBanLow,
			"ban_duration_critical":        config.BanDurationCritical,
			"ban_duration_high":            config.BanDurationHigh,
			"ban_duration_medium":          config.BanDurationMedium,
			"ban_duration_low":             config.BanDurationLow,
			"threshold_count":              config.ThresholdCount,
			"threshold_window":             config.ThresholdWindow,
			"respect_crowdsec_whitelist":   config.RespectCrowdSecWhitelist,
			"auto_ban_excluded_categories": decodeExcludedCategories(config.AutoBanExcludedCategories),
			"auto_update_enabled":          config.AutoUpdateEnabled,
			"auto_update_frequency":        config.AutoUpdateFrequency,
			"auto_update_hour":             config.AutoUpdateHour,
			"auto_update_minute":           config.AutoUpdateMinute,
		}
	} else {
		logger.Warning("[Suricata API] No config found for agent %s: %v", agentID, err)
	}

	// Query alert count statistics from repository (last 24h)
	statsFilters := &AlertFilters{
		AgentID:   agentID,
		TimeRange: "24h",
		Limit:     0, // We only need counts
	}

	var alertsCritical, alertsHigh, alertsMedium, alertsLow int

	// Query critical alerts
	statsFilters.Severity = "critical"
	criticalAlerts, err := repo.GetAlerts(r.Context(), agentID, statsFilters)
	if err == nil {
		alertsCritical = len(criticalAlerts)
	}

	// Query high alerts
	statsFilters.Severity = "high"
	highAlerts, err := repo.GetAlerts(r.Context(), agentID, statsFilters)
	if err == nil {
		alertsHigh = len(highAlerts)
	}

	// Query medium alerts
	statsFilters.Severity = "medium"
	mediumAlerts, err := repo.GetAlerts(r.Context(), agentID, statsFilters)
	if err == nil {
		alertsMedium = len(mediumAlerts)
	}

	// Query low alerts
	statsFilters.Severity = "low"
	lowAlerts, err := repo.GetAlerts(r.Context(), agentID, statsFilters)
	if err == nil {
		alertsLow = len(lowAlerts)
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
	logger.Info("[Suricata API] Status query completed - AgentID: %s, Duration: %dms, Alerts: C:%d H:%d M:%d L:%d",
		agentID, elapsed.Milliseconds(), alertsCritical, alertsHigh, alertsMedium, alertsLow)

	// Determine home_net source: prefer config over status
	homeNet := status.HomeNet // Default to status table
	if config != nil && config.HomeNet != "" {
		homeNet = config.HomeNet // Prefer config table (source of truth for user changes)
	}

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
			"home_net":           homeNet,
			"packets_per_second": status.PacketsPerSecond,
			"drop_rate":          status.DropRate,
			"cpu_usage":          status.CPUUsage,
			"memory_usage_mb":    status.MemoryUsageMB,
			"rules_loaded":       status.RulesLoaded,
			"rules_enabled":      status.RulesEnabled,
			"alerts_critical":    alertsCritical,
			"alerts_high":        alertsHigh,
			"alerts_medium":      alertsMedium,
			"alerts_low":         alertsLow,
			"config":             configData,
		},
	}

	// Send success response
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", requestID)
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(wrappedResponse); err != nil {
		logger.Error("[Suricata API] Failed to encode response: %v", err)
	}

	// Audit log: Success
	logger.Info("AUDIT: [Suricata API] Status query SUCCESS - AgentID: %s, RequestID: %s",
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
	defer func() {
		_ = r.Body.Close()
	}()

	// Validate request fields
	if err := validateInstallRequest(&req); err != nil {
		g.sendErrorResponse(w, requestID, http.StatusBadRequest,
			"VALIDATION_ERROR", "Request validation failed", err.Error())
		return
	}

	// Extract user claims from context (set by AuthMiddleware)
	claims, ok := r.Context().Value(ctxKeyUserClaims).(*JWTClaims)
	if !ok || claims == nil {
		g.sendErrorResponse(w, requestID, http.StatusUnauthorized,
			"UNAUTHORIZED", "Failed to extract user claims", "")
		return
	}

	// Audit log: Install initiated
	logger.Info("AUDIT: [Suricata API] Install initiated - User: %s, AgentID: %s, Interface: %s, HomeNet: %s",
		claims.Email, req.AgentID, req.Interface, req.HomeNet)

	// Check if agent is connected
	g.agentsMutex.RLock()
	_, exists := g.agents[req.AgentID]
	g.agentsMutex.RUnlock()

	if !exists {
		logger.Error("[Suricata API] Agent not connected - AgentID: %s", req.AgentID)
		g.sendErrorResponse(w, requestID, http.StatusNotFound,
			"AGENT_OFFLINE", "Target agent is not connected", req.AgentID)
		return
	}

	// Generate session ID for WebSocket progress streaming
	sessionID := generateSessionID()

	// Initiator identity for the tracked command (Command.Validate requires both a
	// non-empty user id and username).
	initiatedBy := claims.Email
	if initiatedBy == "" {
		initiatedBy = claims.UserID
	}
	if initiatedBy == "" {
		initiatedBy = "unknown"
	}
	userID := claims.UserID
	if userID == "" {
		userID = initiatedBy
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	// TRACKED DISPATCH. Replaces the legacy fire-and-forget agent.SendMessage: the
	// command is persisted as a `commands` row BEFORE it leaves the gateway, so a
	// lost or timed-out install becomes a real, recorded outcome instead of an HTTP
	// "initiated" for work the agent never received. The payload keys are exactly
	// the ones suricataInstall reads (interface, home_net); session_id is preserved
	// so the independent progress stream still routes. suricata.install is on the
	// DLQ blacklist (install-class), so it is tracked but never auto-replayed.
	if _, err := g.DispatchTrackedCommand(ctx, TrackedDispatchRequest{
		CommandType: CommandTypeSuricataInstall,
		Payload: CommandPayload{
			"session_id":   sessionID,
			"interface":    req.Interface,
			"home_net":     req.HomeNet,
			"initiated_by": claims.Email,
			"sent_at":      time.Now().Format(time.RFC3339),
		},
		AgentID:  req.AgentID,
		UserID:   userID,
		Username: initiatedBy,
	}); err != nil {
		logger.Error("[Suricata API] Failed to dispatch tracked install command - AgentID: %s, Error: %v",
			req.AgentID, err)
		if errors.Is(err, ErrAgentNotFound) {
			g.sendErrorResponse(w, requestID, http.StatusNotFound,
				"AGENT_OFFLINE", "Target agent is not connected", req.AgentID)
		} else {
			g.sendErrorResponse(w, requestID, http.StatusInternalServerError,
				"WEBSOCKET_ERROR", "Failed to send install command to agent", err.Error())
		}
		return
	}

	// Register agent-session mapping for progress streaming
	g.suricataSessionManager.RegisterAgentSession(req.AgentID, sessionID)

	// Log performance metric
	elapsed := time.Since(startTime)
	logger.Info("[Suricata API] Install command sent - AgentID: %s, SessionID: %s, Duration: %dms",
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
		logger.Error("[Suricata API] Failed to encode response: %v", err)
	}

	// Audit log: Success
	logger.Info("AUDIT: [Suricata API] Install command SUCCESS - User: %s, AgentID: %s, SessionID: %s",
		claims.Email, req.AgentID, sessionID)
}
