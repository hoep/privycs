package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// BandwidthData represents current bandwidth usage
type BandwidthData struct {
	Timestamp           time.Time `json:"timestamp"`
	UploadBytesPerSec   int64     `json:"upload_bytes_per_sec"`
	DownloadBytesPerSec int64     `json:"download_bytes_per_sec"`
	TotalBytesPerSec    int64     `json:"total_bytes_per_sec"`
	Source              string    `json:"source"`
}

// BandwidthResponse represents the API response
type BandwidthResponse struct {
	Timestamp time.Time     `json:"timestamp"`
	Data      BandwidthData `json:"data"`
	Success   bool          `json:"success"`
}

// BandwidthHistoryPoint represents a single point in bandwidth history
type BandwidthHistoryPoint struct {
	Timestamp     time.Time `json:"timestamp"`
	RxBytesPerSec int64     `json:"rx_bytes_per_sec"`
	TxBytesPerSec int64     `json:"tx_bytes_per_sec"`
}

// BandwidthHistoryResponse represents the API response for historical bandwidth data
type BandwidthHistoryResponse struct {
	Timestamp time.Time               `json:"timestamp"`
	Data      []BandwidthHistoryPoint `json:"data"`
	Count     int                     `json:"count"`
	Success   bool                    `json:"success"`
}

// handleCurrentBandwidth handles requests for current bandwidth usage
func (h *AgentMetricsAPIHandler) handleCurrentBandwidth(w http.ResponseWriter, r *http.Request) {
	bandwidthData, err := h.gateway.dbManager.GetCurrentBandwidth()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get bandwidth data: %v", err), http.StatusInternalServerError)
		return
	}

	response := BandwidthResponse{
		Timestamp: time.Now(),
		Data:      *bandwidthData,
		Success:   true,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleBandwidthHistory handles requests for historical bandwidth data
func (h *AgentMetricsAPIHandler) handleBandwidthHistory(w http.ResponseWriter, r *http.Request) {
	// Get limit from query parameter, default to 60
	limitParam := r.URL.Query().Get("limit")
	limit := 60
	if limitParam != "" {
		if parsedLimit, err := fmt.Sscanf(limitParam, "%d", &limit); err != nil || parsedLimit != 1 {
			limit = 60 // fallback to default
		}
	}

	historyData, err := h.gateway.dbManager.GetBandwidthHistory(limit)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get bandwidth history: %v", err), http.StatusInternalServerError)
		return
	}

	response := BandwidthHistoryResponse{
		Timestamp: time.Now(),
		Data:      historyData,
		Count:     len(historyData),
		Success:   true,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetCurrentBandwidth calculates current bandwidth from the last two database entries
func (dm *DatabaseManager) GetCurrentBandwidth() (*BandwidthData, error) {
	// Get the last two aggregated measurements to calculate rate
	query := `
		WITH interface_totals AS (
			-- Sum rx_bytes and tx_bytes per timestamp across all interfaces
			SELECT 
				time,
				SUM(rx_bytes) as total_rx_bytes,
				SUM(tx_bytes) as total_tx_bytes
			FROM wireguard_metrics_timeseries
			WHERE peer_public_key IS NULL  -- Interface-level metrics only
			  AND time >= NOW() - INTERVAL '10 minutes'  -- Last 10 minutes
			  AND rx_bytes IS NOT NULL 
			  AND tx_bytes IS NOT NULL
			GROUP BY time
			ORDER BY time DESC
			LIMIT 2
		),
		rate_calculation AS (
			-- Calculate bytes per second from the last two measurements
			SELECT 
				t1.time as latest_time,
				t2.time as previous_time,
				t1.total_rx_bytes as latest_rx,
				t1.total_tx_bytes as latest_tx,
				t2.total_rx_bytes as previous_rx,
				t2.total_tx_bytes as previous_tx,
				EXTRACT(EPOCH FROM (t1.time - t2.time)) as time_diff_seconds
			FROM interface_totals t1
			CROSS JOIN interface_totals t2
			WHERE t1.time > t2.time
			LIMIT 1
		)
		SELECT 
			latest_time,
			CASE 
				WHEN time_diff_seconds > 0 AND latest_rx >= previous_rx THEN 
					ROUND((latest_rx - previous_rx) / time_diff_seconds)
				ELSE 0
			END as rx_bytes_per_sec,
			CASE 
				WHEN time_diff_seconds > 0 AND latest_tx >= previous_tx THEN 
					ROUND((latest_tx - previous_tx) / time_diff_seconds)
				ELSE 0
			END as tx_bytes_per_sec,
			time_diff_seconds
		FROM rate_calculation
	`

	var latestTime time.Time
	var rxBytesPerSec, txBytesPerSec int64
	var timeDiffSeconds float64

	err := dm.GetDB().QueryRow(query).Scan(&latestTime, &rxBytesPerSec, &txBytesPerSec, &timeDiffSeconds)
	if err != nil {
		// Return zero values if no data available
		return &BandwidthData{
			Timestamp:           time.Now(),
			UploadBytesPerSec:   0,
			DownloadBytesPerSec: 0,
			TotalBytesPerSec:    0,
			Source:              "database_calculated",
		}, nil
	}

	return &BandwidthData{
		Timestamp:           latestTime,
		UploadBytesPerSec:   txBytesPerSec,
		DownloadBytesPerSec: rxBytesPerSec,
		TotalBytesPerSec:    rxBytesPerSec + txBytesPerSec,
		Source:              "database_calculated",
	}, nil
}

// GetBandwidthHistory retrieves historical bandwidth data points
func (dm *DatabaseManager) GetBandwidthHistory(limit int) ([]BandwidthHistoryPoint, error) {
	// Get historical bandwidth data calculated from consecutive measurements
	query := `
		WITH interface_totals AS (
			-- Sum rx_bytes and tx_bytes per timestamp across all interfaces
			SELECT 
				time,
				SUM(rx_bytes) as total_rx_bytes,
				SUM(tx_bytes) as total_tx_bytes
			FROM wireguard_metrics_timeseries
			WHERE peer_public_key IS NULL  -- Interface-level metrics only
			  AND time >= NOW() - INTERVAL '1 hour'  -- Last hour for performance
			  AND rx_bytes IS NOT NULL 
			  AND tx_bytes IS NOT NULL
			GROUP BY time
			ORDER BY time DESC
			LIMIT $1 + 1  -- Get one extra for rate calculation
		),
		rate_calculations AS (
			-- Calculate bytes per second between consecutive measurements
			SELECT 
				t1.time,
				CASE 
					WHEN EXTRACT(EPOCH FROM (t1.time - t2.time)) > 0 
					  AND t1.total_rx_bytes >= t2.total_rx_bytes THEN 
						ROUND((t1.total_rx_bytes - t2.total_rx_bytes) / 
							  EXTRACT(EPOCH FROM (t1.time - t2.time)))
					ELSE 0
				END as rx_bytes_per_sec,
				CASE 
					WHEN EXTRACT(EPOCH FROM (t1.time - t2.time)) > 0 
					  AND t1.total_tx_bytes >= t2.total_tx_bytes THEN 
						ROUND((t1.total_tx_bytes - t2.total_tx_bytes) / 
							  EXTRACT(EPOCH FROM (t1.time - t2.time)))
					ELSE 0
				END as tx_bytes_per_sec
			FROM interface_totals t1
			JOIN interface_totals t2 ON t2.time < t1.time
			WHERE NOT EXISTS (
				SELECT 1 FROM interface_totals t3 
				WHERE t3.time > t2.time AND t3.time < t1.time
			)
		)
		SELECT time, rx_bytes_per_sec, tx_bytes_per_sec
		FROM rate_calculations
		ORDER BY time DESC
		LIMIT $1
	`

	rows, err := dm.GetDB().Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query bandwidth history: %w", err)
	}
	defer rows.Close()

	var history []BandwidthHistoryPoint
	for rows.Next() {
		var point BandwidthHistoryPoint
		err := rows.Scan(&point.Timestamp, &point.RxBytesPerSec, &point.TxBytesPerSec)
		if err != nil {
			return nil, fmt.Errorf("failed to scan bandwidth history row: %w", err)
		}
		history = append(history, point)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating bandwidth history rows: %w", err)
	}

	return history, nil
}
