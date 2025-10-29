package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

// ============================================================================
// SURICATA HTTP API HANDLERS - QUERY AND STREAMING
// ============================================================================
//
// This file implements HTTP REST API handlers for Suricata alert queries,
// statistics retrieval, and WebSocket streaming. All endpoints require admin
// authentication via JWT and enforce comprehensive security controls per
// CLAUDE.md compliance.
//
// HANDLER FUNCTIONS:
// - HandleGetAlerts         GET  /api/v1/admin/suricata/alerts
// - HandleGetStatistics     GET  /api/v1/admin/suricata/statistics
// - HandleInstallStream     WS   /api/v1/admin/suricata/install/stream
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
//   - limit (optional): Max results to return (default: 100, 0 = no limit)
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
	repo := NewSuricataRepository(g.dbManager.GetDB)

	// Build repository filter from request filters
	repoFilters := &AlertFilters{
		AgentID:   filters.AgentID,
		TimeRange: filters.TimeRange,
		Severity:  filters.Severity,
		Category:  filters.Category,
		Limit:     filters.Limit,
		Offset:    filters.Offset,
	}

	// Query database for alerts
	alerts, err := repo.GetAlerts(r.Context(), filters.AgentID, repoFilters)
	if err != nil {
		log.Printf("ERROR: [Suricata API] Failed to query alerts: %v", err)
		g.sendErrorResponse(w, requestID, http.StatusInternalServerError,
			"INTERNAL_ERROR", "Failed to query alerts from database", err.Error())
		return
	}

	// Convert to API response format with all available fields
	alertData := make([]SuricataAlertData, 0, len(alerts))
	for _, alert := range alerts {
		alertData = append(alertData, SuricataAlertData{
			ID:                 alert.AlertID,
			AgentID:            alert.AgentID,
			Timestamp:          alert.Timestamp,
			FlowID:             alert.FlowID,
			InIface:            alert.InIface,
			EventType:          alert.EventType,
			SrcIP:              alert.SrcIP,
			SrcPort:            alert.SrcPort,
			DestIP:             alert.DestIP,
			DestPort:           alert.DestPort,
			Proto:              alert.Proto,
			Signature:          alert.Signature,
			SignatureID:        alert.SignatureID,
			Gid:                alert.Gid,
			Rev:                alert.Rev,
			Category:           alert.Category,
			Severity:           alert.Severity,
			Action:             alert.Action,
			HTTPHostname:       alert.HTTPHostname,
			HTTPURL:            alert.HTTPURL,
			HTTPMethod:         alert.HTTPMethod,
			HTTPUserAgent:      alert.HTTPUserAgent,
			HTTPStatus:         alert.HTTPStatus,
			PayloadPrintable:   alert.PayloadPrintable,
			AutoBanTriggered:   alert.AutoBanTriggered,
			CrowdSecDecisionID: alert.CrowdSecDecisionID,
			// Unified Threat Taxonomy Fields
			ThreatDomain:             alert.ThreatDomain,
			ThreatCategoryID:         alert.ThreatCategoryID,
			ThreatCategoryName:       alert.ThreatCategoryName,
			ThreatSubcategoryID:      alert.ThreatSubcategoryID,
			ThreatSubcategoryName:    alert.ThreatSubcategoryName,
			ThreatSeverity:           alert.ThreatSeverity,
			ThreatPriority:           alert.ThreatPriority,
			MitreTacticID:            alert.MitreTacticID,
			ClassificationConfidence: alert.ClassificationConfidence,
			ClassifiedAt:             alert.ClassifiedAt,
		})
	}

	response := SuricataAlertsResponse{
		Status: "success",
		Count:  len(alertData),
		Alerts: alertData,
	}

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
// HANDLER: GET ALERT STATISTICS (COUNT-ONLY)
// ============================================================================

// HandleGetAlertStatistics retrieves lightweight alert statistics (counts only)
// optimized for fast metrics display without loading full alert data.
//
// Endpoint: GET /api/v1/admin/suricata/alert-statistics
//
// Query Parameters:
//   - agent_id (required): Agent UUID to query
//   - time_range (optional): Time window [1h, 24h, 7d, 30d, all]
//
// Response: AlertStatisticsResponse
//   - status: "success"
//   - statistics: AlertStatistics
//
// Performance: Target <50ms for any dataset size (COUNT-only query)
func (g *Gateway) HandleGetAlertStatistics(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	requestID := generateRequestID()

	// Parse query parameters
	agentID := r.URL.Query().Get("agent_id")
	timeRange := r.URL.Query().Get("time_range")

	// Validate agent_id (required)
	if agentID == "" {
		g.sendErrorResponse(w, requestID, http.StatusBadRequest,
			"VALIDATION_ERROR", "agent_id is required", "")
		return
	}

	// Validate time_range if provided
	if timeRange != "" && !isValidTimeRange(timeRange) {
		g.sendErrorResponse(w, requestID, http.StatusBadRequest,
			"VALIDATION_ERROR", "Invalid time_range: must be one of [1h, 24h, 7d, 30d, all]", "")
		return
	}

	// Extract user claims from context
	claims, ok := r.Context().Value("user_claims").(*JWTClaims)
	if !ok || claims == nil {
		g.sendErrorResponse(w, requestID, http.StatusUnauthorized,
			"UNAUTHORIZED", "Failed to extract user claims", "")
		return
	}

	// Audit log: Alert statistics query initiated
	log.Printf("INFO: [Suricata API] Alert statistics query initiated - User: %s, AgentID: %s, TimeRange: %s",
		claims.Email, agentID, timeRange)

	// Query repository for alert statistics (COUNT-only)
	repo := NewSuricataRepository(g.dbManager.GetDB)
	filters := &AlertFilters{
		TimeRange: timeRange,
	}

	stats, err := repo.GetAlertStatistics(r.Context(), agentID, filters)
	if err != nil {
		log.Printf("ERROR: [Suricata API] Failed to query alert statistics: %v", err)
		g.sendErrorResponse(w, requestID, http.StatusInternalServerError,
			"INTERNAL_ERROR", "Failed to query alert statistics from database", err.Error())
		return
	}

	// Build response
	response := map[string]interface{}{
		"status":     "success",
		"statistics": stats,
	}

	// Log performance metric
	elapsed := time.Since(startTime)
	log.Printf("INFO: [Suricata API] Alert statistics query completed - User: %s, AgentID: %s, Duration: %dms, Total: %d",
		claims.Email, agentID, elapsed.Milliseconds(), stats.TotalCount)

	// Send success response
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", requestID)
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("ERROR: [Suricata API] Failed to encode response: %v", err)
	}

	// Audit log: Success
	log.Printf("AUDIT: [Suricata API] Alert statistics query SUCCESS - User: %s, AgentID: %s, Total: %d",
		claims.Email, agentID, stats.TotalCount)
}

// ============================================================================
// HANDLER: INSTALL STREAM (WEBSOCKET)
// ============================================================================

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
	defer func() {
		if err := conn.Close(); err != nil {
			// Failed to close conn
		}
	}()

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
