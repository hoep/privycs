package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// SiteLatencyHistoryAPIHandler handles requests for site latency historical data with adaptive table selection
type SiteLatencyHistoryAPIHandler struct {
	getDB func() *sql.DB
}

// NewSiteLatencyHistoryAPIHandler creates a new handler
func NewSiteLatencyHistoryAPIHandler(getDB func() *sql.DB) *SiteLatencyHistoryAPIHandler {
	return &SiteLatencyHistoryAPIHandler{getDB: getDB}
}

// SiteLatencyHistoryRequest represents the query parameters for latency history
type SiteLatencyHistoryRequest struct {
	AgentID   string    `json:"agent_id"`
	GatewayID string    `json:"gateway_id"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	TimeRange string    `json:"time_range"` // "1h", "1d", "1w", "1m", "1y"
}

// SiteLatencyHistoryResponse contains the historical data points
type SiteLatencyHistoryResponse struct {
	AgentID    string                    `json:"agent_id"`
	GatewayID  string                    `json:"gateway_id"`
	Hostname   string                    `json:"hostname"`
	StartTime  time.Time                 `json:"start_time"`
	EndTime    time.Time                 `json:"end_time"`
	TableUsed  string                    `json:"table_used"` // Which aggregation table was used
	DataPoints []SiteLatencyHistoryPoint `json:"data_points"`
	MinLatency float64                   `json:"min_latency"`
	MaxLatency float64                   `json:"max_latency"`
	AvgLatency float64                   `json:"avg_latency"`
}

// SiteLatencyHistoryPoint represents a single data point in history
type SiteLatencyHistoryPoint struct {
	Timestamp         time.Time `json:"timestamp"`
	LatencyMS         float64   `json:"latency_ms"`
	PacketLossPercent float64   `json:"packet_loss_percent"`
	JitterMS          float64   `json:"jitter_ms,omitempty"`
}

// HandleGetHistory handles GET requests for latency history with adaptive table selection
func (h *SiteLatencyHistoryAPIHandler) HandleGetHistory(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	agentID := r.URL.Query().Get("agent_id")
	gatewayID := r.URL.Query().Get("gateway_id")
	timeRange := r.URL.Query().Get("time_range") // "1h", "1d", "1w", "1m", "1y"

	if agentID == "" || gatewayID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id and gateway_id required", nil)
		return
	}

	// Calculate time range
	endTime := time.Now()
	var startTime time.Time
	var tableName string

	switch timeRange {
	case "1h":
		startTime = endTime.Add(-1 * time.Hour)
		tableName = "site_gateway_latency" // Raw data for 1 hour
	case "1d", "":
		startTime = endTime.Add(-24 * time.Hour)
		tableName = "site_gateway_latency_5min" // 5-minute aggregates for 1 day
	case "1w":
		startTime = endTime.Add(-7 * 24 * time.Hour)
		tableName = "site_gateway_latency_hourly" // Hourly aggregates for 1 week
	case "1m":
		startTime = endTime.Add(-30 * 24 * time.Hour)
		tableName = "site_gateway_latency_daily" // Daily aggregates for 1 month
	case "1y":
		startTime = endTime.Add(-365 * 24 * time.Hour)
		tableName = "site_gateway_latency_daily" // Daily aggregates for 1 year
	default:
		respondWithError(w, http.StatusBadRequest, "invalid time_range (use: 1h, 1d, 1w, 1m, 1y)", nil)
		return
	}

	// Get data from appropriate table
	history, err := h.getLatencyHistory(agentID, gatewayID, startTime, endTime, tableName)
	if err != nil {
		logger.Info("[SiteLatencyHistoryAPI] ERROR: Failed to get history: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get latency history", nil)
		return
	}

	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(history); err != nil {
		logger.Info("[SiteLatencyHistoryAPI] ERROR: Failed to encode response: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to encode response", nil)
		return
	}
}

// getLatencyHistory retrieves historical data from the specified table
func (h *SiteLatencyHistoryAPIHandler) getLatencyHistory(
	agentID, gatewayID string,
	startTime, endTime time.Time,
	tableName string,
) (*SiteLatencyHistoryResponse, error) {
	db := h.getDB()

	// Build query based on table (raw vs aggregated)
	var query string

	if tableName == "site_gateway_latency" {
		// Raw table query
		query = fmt.Sprintf(`
			SELECT
				timestamp,
				latency_ms,
				packet_loss_percent,
				jitter_ms,
				hostname
			FROM %s
			WHERE agent_id = $1
				AND gateway_id = $2
				AND timestamp >= $3
				AND timestamp <= $4
				AND measurement_success = true
			ORDER BY timestamp ASC
		`, tableName)
	} else {
		// Aggregated table query
		query = fmt.Sprintf(`
			SELECT
				time as timestamp,
				latency_ms_avg as latency_ms,
				packet_loss_percent_avg as packet_loss_percent,
				jitter_ms_avg as jitter_ms,
				hostname
			FROM %s
			WHERE agent_id = $1
				AND gateway_id = $2
				AND time >= $3
				AND time <= $4
			ORDER BY time ASC
		`, tableName)
	}

	rows, err := db.QueryContext(context.Background(), query, agentID, gatewayID, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	response := &SiteLatencyHistoryResponse{
		AgentID:    agentID,
		GatewayID:  gatewayID,
		StartTime:  startTime,
		EndTime:    endTime,
		TableUsed:  tableName,
		DataPoints: []SiteLatencyHistoryPoint{},
		MinLatency: 999999,
		MaxLatency: 0,
	}

	var totalLatency float64
	var count int

	for rows.Next() {
		var point SiteLatencyHistoryPoint
		var hostname string
		var jitter sql.NullFloat64

		err := rows.Scan(
			&point.Timestamp,
			&point.LatencyMS,
			&point.PacketLossPercent,
			&jitter,
			&hostname,
		)
		if err != nil {
			logger.Info("[SiteLatencyHistoryAPI] WARNING: Failed to scan row: %v", err)
			continue
		}

		if jitter.Valid {
			point.JitterMS = jitter.Float64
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
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	if count > 0 {
		response.AvgLatency = totalLatency / float64(count)
	} else {
		// No data found - reset min/max
		response.MinLatency = 0
		response.MaxLatency = 0
	}

	logger.Info("[SiteLatencyHistoryAPI] Returned %d data points from %s (time range: %s → %s)",
		len(response.DataPoints), tableName, startTime.Format("15:04"), endTime.Format("15:04"))

	return response, nil
}
