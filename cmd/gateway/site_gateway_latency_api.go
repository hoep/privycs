package main

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// ============================================================================
// SITE GATEWAY LATENCY HTTP API ENDPOINTS (Gateway)
// ============================================================================
//
// This file implements HTTP REST API endpoints for querying site gateway latency
// measurements and health rankings for intelligent site selection.
//
// ENDPOINTS:
// GET /api/v1/sites/latency/latest?agent_id={id}
// GET /api/v1/sites/latency/history?agent_id={id}&gateway_id={id}&from={timestamp}&to={timestamp}
// GET /api/v1/sites/health/ranking?agent_id={id}
//
// COMPLIANCE: CLAUDE.md
// - All endpoints require authentication via RequireAdmin middleware
// - Parameterized queries via repository layer
// - Comprehensive error handling
// - Proper HTTP status codes
// - Max function complexity: <50 lines

// RegisterSiteGatewayLatencyRoutes registers site gateway latency API routes with authentication
func (g *Gateway) RegisterSiteGatewayLatencyRoutes(router *mux.Router) {
	authMiddleware := NewAuthMiddleware(g)

	// Server latency endpoints (protected)
	router.HandleFunc("/api/v1/sites/latency/latest",
		authMiddleware.RequireAdmin(g.handleGetLatestSiteGatewayLatency)).Methods("GET")
	router.HandleFunc("/api/v1/sites/latency/history",
		authMiddleware.RequireAdmin(g.handleGetSiteGatewayLatencyHistory)).Methods("GET")
	router.HandleFunc("/api/v1/sites/latency/summary",
		authMiddleware.RequireAdmin(g.handleGetLatencySummary)).Methods("GET")
	router.HandleFunc("/api/v1/sites/health/ranking",
		authMiddleware.RequireAdmin(g.handleGetServerHealthRanking)).Methods("GET")
	router.HandleFunc("/api/v1/sites/health/ranking/all",
		authMiddleware.RequireAdmin(g.handleGetAllAgentsHealthRanking)).Methods("GET")

	logger.Info("Registered site gateway latency API routes (5 endpoints with authentication)")
}

// ============================================================================
// SITE GATEWAY LATENCY HANDLERS
// ============================================================================

// handleGetLatestSiteGatewayLatency returns latest latency measurements for all servers
// Query params: agent_id (required)
func (g *Gateway) handleGetLatestSiteGatewayLatency(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "Missing required parameter: agent_id", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	// Get latest latency for all servers
	if g.latencyRepo == nil {
		respondWithError(w, http.StatusInternalServerError, "Latency repository not initialized", nil)
		logger.Error("Latency repository is nil")
		return
	}

	summaries, err := g.latencyRepo.GetLatestByAgent(r.Context(), agentID)
	if err != nil {
		logger.Error("Failed to get latest latency for %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve site gateway latency", nil)
		return
	}

	// Handle context cancellation
	select {
	case <-ctx.Done():
		respondWithError(w, http.StatusRequestTimeout, "Request timeout", nil)
		return
	default:
	}

	response := map[string]interface{}{
		"agent_id":  agentID,
		"timestamp": time.Now(),
		"servers":   summaries,
		"count":     len(summaries),
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		logger.Error("Failed to encode latency response: %v", err)
	}
}

// handleGetSiteGatewayLatencyHistory returns historical latency data for visualization with adaptive table selection
// Query params: agent_id (required), gateway_id (required), time_range (1h|6h|1d|1w|1m|1y), from (RFC3339), to (RFC3339)
func (g *Gateway) handleGetSiteGatewayLatencyHistory(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	gatewayID := r.URL.Query().Get("gateway_id")
	if agentID == "" || gatewayID == "" {
		respondWithError(w, http.StatusBadRequest, "Missing required parameters: agent_id and gateway_id", nil)
		return
	}

	// Get time_range parameter for adaptive table selection
	timeRange := r.URL.Query().Get("time_range")
	if timeRange == "" {
		timeRange = "1d" // Default to 1 day
	}

	// Calculate time range and select appropriate table
	endTime := time.Now()
	var startTime time.Time
	var tableName string
	var timeColumn string

	switch timeRange {
	case "1h":
		startTime = endTime.Add(-1 * time.Hour)
		tableName = "site_gateway_latency" // Raw data for 1 hour
		timeColumn = "timestamp"
	case "6h":
		startTime = endTime.Add(-6 * time.Hour)
		tableName = "site_gateway_latency_5min" // 5-minute aggregates for 6 hours
		timeColumn = "time"
	case "1d":
		startTime = endTime.Add(-24 * time.Hour)
		tableName = "site_gateway_latency_5min" // 5-minute aggregates for 1 day
		timeColumn = "time"
	case "1w":
		startTime = endTime.Add(-7 * 24 * time.Hour)
		tableName = "site_gateway_latency_hourly" // Hourly aggregates for 1 week
		timeColumn = "time"
	case "1m":
		startTime = endTime.Add(-30 * 24 * time.Hour)
		tableName = "site_gateway_latency_daily" // Daily aggregates for 1 month
		timeColumn = "time"
	case "1y":
		startTime = endTime.Add(-365 * 24 * time.Hour)
		tableName = "site_gateway_latency_daily" // Daily aggregates for 1 year
		timeColumn = "time"
	default:
		respondWithError(w, http.StatusBadRequest, "Invalid time_range (use: 1h, 6h, 1d, 1w, 1m, 1y)", nil)
		return
	}

	// Allow override with explicit from/to parameters
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")
	if fromStr != "" && toStr != "" {
		var err error
		startTime, err = time.Parse(time.RFC3339, fromStr)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid 'from' timestamp format (use RFC3339)", nil)
			return
		}

		endTime, err = time.Parse(time.RFC3339, toStr)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid 'to' timestamp format (use RFC3339)", nil)
			return
		}

		if endTime.Before(startTime) {
			respondWithError(w, http.StatusBadRequest, "'to' timestamp must be after 'from' timestamp", nil)
			return
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	// Query appropriate table based on selection
	history, err := g.getLatencyHistoryFromTable(agentID, gatewayID, startTime, endTime, tableName, timeColumn)
	if err != nil {
		logger.Error("Failed to get latency history from %s for %s/%s: %v", tableName, agentID, gatewayID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve latency history", nil)
		return
	}

	// Handle context cancellation
	select {
	case <-ctx.Done():
		respondWithError(w, http.StatusRequestTimeout, "Request timeout", nil)
		return
	default:
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(history); err != nil {
		logger.Error("Failed to encode latency history response: %v", err)
	}
}

// handleGetServerHealthRanking returns ranked list of servers by health score
// Query params: agent_id (required)
func (g *Gateway) handleGetServerHealthRanking(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "Missing required parameter: agent_id", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	if g.latencyRepo == nil {
		respondWithError(w, http.StatusInternalServerError, "Latency repository not initialized", nil)
		return
	}

	rankings, err := g.latencyRepo.GetServerHealthRanking(r.Context(), agentID)
	if err != nil {
		logger.Error("Failed to get server health ranking for %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve server health ranking", nil)
		return
	}

	// Handle context cancellation
	select {
	case <-ctx.Done():
		respondWithError(w, http.StatusRequestTimeout, "Request timeout", nil)
		return
	default:
	}

	response := map[string]interface{}{
		"agent_id":      agentID,
		"timestamp":     time.Now(),
		"servers":       rankings,
		"count":         len(rankings),
		"best_server":   nil,
		"scoring_model": "weighted: latency(40%) + cpu(20%) + memory(20%) + connections(10%) + packet_loss(10%)",
	}

	// Set best server if available
	if len(rankings) > 0 {
		response["best_server"] = rankings[0]
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		logger.Error("Failed to encode health ranking response: %v", err)
	}
}

// handleGetAllAgentsHealthRanking returns health ranking for ALL agents in the system
// No query params required - returns complete agent comparison
func (g *Gateway) handleGetAllAgentsHealthRanking(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	if g.latencyRepo == nil {
		respondWithError(w, http.StatusInternalServerError, "Latency repository not initialized", nil)
		return
	}

	rankings, err := g.latencyRepo.GetAllAgentsHealthRanking(r.Context())
	if err != nil {
		logger.Error("Failed to get all agents health ranking: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve all agents health ranking", nil)
		return
	}

	// Handle context cancellation
	select {
	case <-ctx.Done():
		respondWithError(w, http.StatusRequestTimeout, "Request timeout", nil)
		return
	default:
	}

	response := map[string]interface{}{
		"timestamp":     time.Now(),
		"agents":        rankings,
		"count":         len(rankings),
		"best_agent":    nil,
		"scoring_model": "weighted: latency(40%) + cpu(20%) + memory(20%) + connections(10%) + packet_loss(10%)",
	}

	// Set best agent if available
	if len(rankings) > 0 {
		response["best_agent"] = rankings[0]
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		logger.Error("Failed to encode all agents health ranking response: %v", err)
	}
}

// handleGetLatencySummary returns aggregated latency data for mini chart visualization
// Optional param: agent_id - filter to a specific agent
// GET /api/v1/sites/latency/summary[?agent_id=xxx]
func (g *Gateway) handleGetLatencySummary(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()
	agentID := r.URL.Query().Get("agent_id")

	// Query last 20 minutes of aggregated latency data (1 point per minute)
	var query string
	var args []interface{}

	if agentID != "" {
		query = `
			SELECT
				date_trunc('minute', timestamp) as minute,
				AVG(latency_ms) as avg_latency
			FROM site_gateway_latency
			WHERE timestamp >= NOW() - INTERVAL '20 minutes'
				AND measurement_success = true
				AND agent_id = $1
			GROUP BY date_trunc('minute', timestamp)
			ORDER BY minute ASC
			LIMIT 20
		`
		args = append(args, agentID)
	} else {
		query = `
			SELECT
				date_trunc('minute', timestamp) as minute,
				AVG(latency_ms) as avg_latency
			FROM site_gateway_latency
			WHERE timestamp >= NOW() - INTERVAL '20 minutes'
				AND measurement_success = true
			GROUP BY date_trunc('minute', timestamp)
			ORDER BY minute ASC
			LIMIT 20
		`
	}

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		logger.Error("Failed to get latency summary: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve latency summary", nil)
		return
	}
	defer rows.Close()

	type LatencyPoint struct {
		Timestamp time.Time `json:"timestamp"`
		LatencyMS float64   `json:"latency_ms"`
	}

	var dataPoints []LatencyPoint
	for rows.Next() {
		var point LatencyPoint
		if err := rows.Scan(&point.Timestamp, &point.LatencyMS); err != nil {
			logger.Warning("Failed to scan latency summary row: %v", err)
			continue
		}
		dataPoints = append(dataPoints, point)
	}

	// Handle context cancellation
	select {
	case <-ctx.Done():
		respondWithError(w, http.StatusRequestTimeout, "Request timeout", nil)
		return
	default:
	}

	response := map[string]interface{}{
		"timestamp":   time.Now(),
		"data_points": dataPoints,
		"count":       len(dataPoints),
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		logger.Error("Failed to encode latency summary response: %v", err)
	}
}

// ============================================================================
// HELPER FUNCTIONS FOR ADAPTIVE TABLE QUERYING
// ============================================================================

// getLatencyHistoryFromTable queries the appropriate aggregation table based on time range
func (g *Gateway) getLatencyHistoryFromTable(
	agentID, gatewayID string,
	startTime, endTime time.Time,
	tableName, timeColumn string,
) (*repository.SiteGatewayLatencyHistory, error) {
	db := g.dbManager.GetDB()

	// Build query based on table (raw vs aggregated)
	var query string

	if tableName == "site_gateway_latency" {
		// Raw table query
		query = `
			SELECT
				timestamp,
				latency_ms,
				packet_loss_percent,
				jitter_ms,
				hostname
			FROM site_gateway_latency
			WHERE agent_id = $1
				AND gateway_id = $2
				AND timestamp >= $3
				AND timestamp <= $4
				AND measurement_success = true
			ORDER BY timestamp ASC
		`
	} else {
		// Aggregated table query
		query = `
			SELECT
				time as timestamp,
				latency_ms_avg as latency_ms,
				packet_loss_percent_avg as packet_loss_percent,
				jitter_ms_avg as jitter_ms,
				hostname
			FROM ` + tableName + `
			WHERE agent_id = $1
				AND gateway_id = $2
				AND time >= $3
				AND time <= $4
			ORDER BY time ASC
		`
	}

	rows, err := db.QueryContext(context.Background(), query, agentID, gatewayID, startTime, endTime)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	response := &repository.SiteGatewayLatencyHistory{
		AgentID:    agentID,
		GatewayID:  gatewayID,
		StartTime:  startTime,
		EndTime:    endTime,
		TableUsed:  tableName,
		DataPoints: []repository.LatencyHistoryPoint{},
		MinLatency: 999999,
		MaxLatency: 0,
	}

	var totalLatency float64
	var count int

	for rows.Next() {
		var point repository.LatencyHistoryPoint
		var hostname string
		var jitter *float64

		err := rows.Scan(
			&point.Timestamp,
			&point.LatencyMS,
			&point.PacketLossPercent,
			&jitter,
			&hostname,
		)
		if err != nil {
			logger.Warning("Failed to scan row: %v", err)
			continue
		}

		if jitter != nil {
			point.JitterMS = *jitter
		}

		response.DataPoints = append(response.DataPoints, point)
		response.Hostname = hostname

		// Calculate statistics
		totalLatency += point.LatencyMS
		count++

		if point.LatencyMS < response.MinLatency {
			response.MinLatency = point.LatencyMS
		}
		if point.LatencyMS > response.MaxLatency {
			response.MaxLatency = point.LatencyMS
		}
	}

	if count > 0 {
		response.AvgLatency = totalLatency / float64(count)
	} else {
		// No data found - reset min/max
		response.MinLatency = 0
		response.MaxLatency = 0
	}

	logger.Info("Returned %d data points from %s for %s/%s (time range: %s → %s)",
		len(response.DataPoints), tableName, agentID, gatewayID,
		startTime.Format("15:04"), endTime.Format("15:04"))

	return response, nil
}
