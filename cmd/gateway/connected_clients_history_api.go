package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// ConnectedClientsHistoryPoint represents a single data point in time
type ConnectedClientsHistoryPoint struct {
	Timestamp       time.Time `json:"timestamp"`
	ConnectedClients int       `json:"connected_clients"`
}

// ConnectedClientsHistoryResponse represents the API response
type ConnectedClientsHistoryResponse struct {
	Timestamp   time.Time                          `json:"timestamp"`
	TimeRange   string                             `json:"time_range"`
	DataPoints  []ConnectedClientsHistoryPoint     `json:"data_points"`
	Summary     ConnectedClientsHistorySummary     `json:"summary"`
	Source      string                             `json:"source"`
}

// ConnectedClientsHistorySummary provides aggregate statistics
type ConnectedClientsHistorySummary struct {
	Current int     `json:"current"`
	Average float64 `json:"average"`
	Maximum int     `json:"maximum"`
	Minimum int     `json:"minimum"`
	Count   int     `json:"count"`
}

// handleConnectedClientsHistory handles requests for historical connected clients data
func (h *AgentMetricsAPIHandler) handleConnectedClientsHistory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	timeRange := vars["range"]

	// Validate time range
	validRanges := map[string]bool{
		"1h": true, "1d": true, "1w": true, "1mo": true,
	}
	if !validRanges[timeRange] {
		http.Error(w, "Invalid time range. Supported: 1h, 1d, 1w, 1mo", http.StatusBadRequest)
		return
	}

	// Get time window and aggregation interval based on range
	timeWindow, interval, maxPoints := getTimeWindowAndInterval(timeRange)
	
	// Query database for historical data
	dataPoints, err := h.gateway.dbManager.GetConnectedClientsHistory(timeWindow, interval, maxPoints)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get connected clients history: %v", err), http.StatusInternalServerError)
		return
	}

	// Calculate summary statistics with raw data maximum
	summary := h.gateway.dbManager.calculateConnectedClientsSummary(dataPoints, timeWindow)

	response := ConnectedClientsHistoryResponse{
		Timestamp:   time.Now(),
		TimeRange:   timeRange,
		DataPoints:  dataPoints,
		Summary:     summary,
		Source:      "database_timeseries",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// getTimeWindowAndInterval returns the time window, aggregation interval, and max points for a given range
func getTimeWindowAndInterval(timeRange string) (time.Duration, string, int) {
	switch timeRange {
	case "1h":
		return time.Hour, "3 minutes", 20  // 3-minute intervals for last hour (20 points)
	case "1d":
		return 24 * time.Hour, "1 hour", 24
	case "1w":
		return 7 * 24 * time.Hour, "12 hours", 14
	case "1mo":
		return 30 * 24 * time.Hour, "1 day", 30
	default:
		return time.Hour, "3 minutes", 20
	}
}

// calculateConnectedClientsSummary calculates summary statistics from data points
// and queries raw data for accurate maximum values
func (dm *DatabaseManager) calculateConnectedClientsSummary(dataPoints []ConnectedClientsHistoryPoint, timeWindow time.Duration) ConnectedClientsHistorySummary {
	if len(dataPoints) == 0 {
		return ConnectedClientsHistorySummary{}
	}

	current := 0
	total := 0
	maximum := dataPoints[0].ConnectedClients
	minimum := dataPoints[0].ConnectedClients

	for i, point := range dataPoints {
		if i == len(dataPoints)-1 {
			current = point.ConnectedClients
		}
		
		total += point.ConnectedClients
		
		if point.ConnectedClients > maximum {
			maximum = point.ConnectedClients
		}
		if point.ConnectedClients < minimum {
			minimum = point.ConnectedClients
		}
	}

	// Get real maximum from raw data to catch any missed peaks
	rawMaximum := dm.getRawMaximumConnectedClients(timeWindow)
	if rawMaximum > maximum {
		maximum = rawMaximum
	}

	average := float64(total) / float64(len(dataPoints))

	return ConnectedClientsHistorySummary{
		Current: current,
		Average: average,
		Maximum: maximum,
		Minimum: minimum,
		Count:   len(dataPoints),
	}
}

// getRawMaximumConnectedClients gets the true maximum from raw database records
func (dm *DatabaseManager) getRawMaximumConnectedClients(timeWindow time.Duration) int {
	query := `
		WITH interface_metrics AS (
			-- Get all interface-level metrics in the time window
			SELECT 
				time,
				agent_id,
				interface_name,
				connected_peers
			FROM wireguard_metrics_timeseries
			WHERE time >= NOW() - $1::interval
			  AND peer_public_key IS NULL  -- Interface-level metrics only
			  AND connected_peers IS NOT NULL
		),
		agent_totals AS (
			-- Sum connected_peers per agent per timestamp
			SELECT 
				time,
				SUM(connected_peers) as total_connected_clients
			FROM interface_metrics
			GROUP BY time
		)
		SELECT COALESCE(MAX(total_connected_clients), 0) as max_clients
		FROM agent_totals
	`
	
	timeWindowStr := fmt.Sprintf("%d seconds", int(timeWindow.Seconds()))
	
	var maxClients int
	err := dm.db.QueryRow(query, timeWindowStr).Scan(&maxClients)
	if err != nil {
		fmt.Printf("DEBUG: Failed to get raw maximum: %v\n", err)
		return 0
	}
	
	fmt.Printf("DEBUG: Raw maximum connected clients in last %v: %d\n", timeWindow, maxClients)
	return maxClients
}

// GetConnectedClientsHistory retrieves historical connected clients data from database
// using the same calculation logic as GetAgentSummary for consistency
func (dm *DatabaseManager) GetConnectedClientsHistory(timeWindow time.Duration, interval string, maxPoints int) ([]ConnectedClientsHistoryPoint, error) {
	// Special handling for 3-minute intervals
	var query string
	if interval == "3 minutes" {
		// Generate actual 3-minute buckets for the last hour - robust version
		query = `
			WITH time_series AS (
				-- Generate exactly 20 3-minute intervals aligned with bucketed_data calculation
				SELECT generate_series(
					date_trunc('minute', NOW() - INTERVAL '60 minutes') - 
					((EXTRACT(MINUTE FROM (NOW() - INTERVAL '60 minutes'))::int % 3) * INTERVAL '1 minute'),
					date_trunc('minute', NOW()) - 
					((EXTRACT(MINUTE FROM NOW())::int % 3) * INTERVAL '1 minute'),
					'3 minutes'::interval
				) AS bucket
			),
			raw_data AS (
				-- Get ALL raw data points from the last hour with fallback to 0
				SELECT 
					time,
					COALESCE(SUM(connected_peers), 0) as total_connected
				FROM wireguard_metrics_timeseries
				WHERE time >= NOW() - INTERVAL '65 minutes'  -- Extended window for safety
				  AND peer_public_key IS NULL
				  AND connected_peers IS NOT NULL
				GROUP BY time
			),
			bucketed_data AS (
				-- Assign each raw data point to its 3-minute bucket and get MAX
				SELECT 
					date_trunc('minute', time - ((EXTRACT(MINUTE FROM time)::int % 3) * INTERVAL '1 minute')) as bucket,
					COALESCE(MAX(total_connected), 0) as max_clients
				FROM raw_data
				WHERE total_connected >= 0  -- Ensure we have valid data
				GROUP BY bucket
			),
			final_data AS (
				-- Ensure we always have 20 data points with 0 as fallback
				SELECT 
					ts.bucket as timestamp,
					COALESCE(bd.max_clients, 0) as active_clients
				FROM time_series ts
				LEFT JOIN bucketed_data bd ON ts.bucket = bd.bucket
			)
			SELECT timestamp, active_clients
			FROM final_data
			ORDER BY timestamp ASC
			LIMIT 20
		`
		
		rows, err := dm.db.Query(query)
		if err != nil {
			// Fallback: Generate 20 zero-value data points if query fails
			return dm.generateFallbackDataPoints(20, time.Hour), nil
		}
		defer rows.Close()
		
		var dataPoints []ConnectedClientsHistoryPoint
		for rows.Next() {
			var timestamp time.Time
			var activeClients int
			
			err := rows.Scan(&timestamp, &activeClients)
			if err != nil {
				// Continue with fallback if scan fails
				return dm.generateFallbackDataPoints(20, time.Hour), nil
			}
			
			dataPoints = append(dataPoints, ConnectedClientsHistoryPoint{
				Timestamp:       timestamp,
				ConnectedClients: activeClients,
			})
		}
		
		// Ensure we have exactly 20 data points
		if len(dataPoints) == 0 {
			return dm.generateFallbackDataPoints(20, time.Hour), nil
		}
		
		// If we have fewer than expected, pad with zeros at the beginning
		if len(dataPoints) < 20 {
			missing := 20 - len(dataPoints)
			startTime := dataPoints[0].Timestamp.Add(-time.Duration(missing) * 3 * time.Minute)
			
			for i := 0; i < missing; i++ {
				fallbackPoint := ConnectedClientsHistoryPoint{
					Timestamp:       startTime.Add(time.Duration(i) * 3 * time.Minute),
					ConnectedClients: 0,
				}
				dataPoints = append([]ConnectedClientsHistoryPoint{fallbackPoint}, dataPoints...)
			}
		}
		
		return dataPoints, nil
	}
	
	// For other intervals, use date_trunc
	var truncInterval string
	switch interval {
	case "5 minutes":
		truncInterval = "hour"
	case "1 hour":
		truncInterval = "hour"
	case "12 hours":
		truncInterval = "day"
	case "1 day":
		truncInterval = "day"
	default:
		truncInterval = "hour"
	}

	query = `
		WITH time_buckets AS (
			SELECT date_trunc($1, time) as bucket
			FROM wireguard_metrics_timeseries 
			WHERE time >= NOW() - $2::interval
			GROUP BY bucket
		),
		bucketed_metrics AS (
			SELECT 
				date_trunc($1, time) as bucket,
				agent_id,
				interface_name,
				connected_peers,
				ROW_NUMBER() OVER (PARTITION BY date_trunc($1, time), agent_id, interface_name ORDER BY time DESC) as rn
			FROM wireguard_metrics_timeseries w
			WHERE time >= NOW() - $2::interval
			  AND peer_public_key IS NULL
			  AND connected_peers IS NOT NULL
		),
		latest_interface_metrics AS (
			SELECT 
				bucket,
				agent_id,
				interface_name,
				connected_peers
			FROM bucketed_metrics
			WHERE rn = 1
		)
		SELECT 
			tb.bucket as timestamp,
			COALESCE(SUM(lim.connected_peers), 0) as active_clients
		FROM time_buckets tb
		LEFT JOIN latest_interface_metrics lim ON tb.bucket = lim.bucket
		GROUP BY tb.bucket 
		ORDER BY tb.bucket ASC
		LIMIT $3
	`

	timeWindowStr := fmt.Sprintf("%d seconds", int(timeWindow.Seconds()))
	
	rows, err := dm.db.Query(query, truncInterval, timeWindowStr, maxPoints)
	if err != nil {
		return nil, fmt.Errorf("failed to query connected clients history: %w", err)
	}
	defer rows.Close()

	var dataPoints []ConnectedClientsHistoryPoint
	
	for rows.Next() {
		var timestamp time.Time
		var activeClients int

		err := rows.Scan(&timestamp, &activeClients)
		if err != nil {
			return nil, fmt.Errorf("failed to scan connected clients data: %w", err)
		}

		dataPoints = append(dataPoints, ConnectedClientsHistoryPoint{
			Timestamp:       timestamp,
			ConnectedClients: activeClients,
		})
	}

	return dataPoints, nil
}

// generateFallbackDataPoints creates fallback data points with zero values for robust chart display
func (dm *DatabaseManager) generateFallbackDataPoints(count int, timeWindow time.Duration) []ConnectedClientsHistoryPoint {
	var dataPoints []ConnectedClientsHistoryPoint
	now := time.Now()
	
	// Calculate interval based on time window and count
	var interval time.Duration
	if timeWindow == time.Hour && count == 20 {
		interval = 3 * time.Minute // 3-minute intervals for 1 hour
	} else {
		interval = timeWindow / time.Duration(count)
	}
	
	startTime := now.Add(-timeWindow).Truncate(interval)
	
	for i := 0; i < count; i++ {
		timestamp := startTime.Add(time.Duration(i) * interval)
		dataPoints = append(dataPoints, ConnectedClientsHistoryPoint{
			Timestamp:       timestamp,
			ConnectedClients: 0,
		})
	}
	
	return dataPoints
}