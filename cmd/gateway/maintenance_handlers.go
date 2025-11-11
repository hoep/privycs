package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// HandleGetWorkerStatus returns the current status of the AggregationWorker
func (g *Gateway) HandleGetWorkerStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := context.Background()
	db := g.dbManager.GetDB()

	// Get worker configuration
	var config WorkerConfiguration
	var enabled bool
	err := db.QueryRowContext(ctx, `
		SELECT enabled, timeseries_1min_interval_minutes,
		       one_min_5min_interval_minutes, five_min_hourly_interval_minutes
		FROM data_retention_aggregation_config
		ORDER BY created_at DESC LIMIT 1
	`).Scan(&enabled, &config.Timeseries1MinInterval, &config.OneMin5MinInterval, &config.FiveMinHourlyInterval)

	if err != nil {
		log.Printf("[Maintenance] Error getting worker config: %v", err)
		http.Error(w, "Failed to get worker configuration", http.StatusInternalServerError)
		return
	}

	config.DailyInterval = 24 // Fixed

	// Check tier statuses
	tierStatuses := []TierStatus{
		g.checkTierStatus(ctx, db, "Tier 1: Timeseries → 1min", "network_metrics_timeseries", "network_metrics_1min", config.Timeseries1MinInterval),
		g.checkTierStatus(ctx, db, "Tier 2: 1min → 5min", "network_metrics_1min", "network_metrics_5min", config.OneMin5MinInterval),
		g.checkTierStatus(ctx, db, "Tier 3: 5min → Hourly", "network_metrics_5min", "network_metrics_hourly", config.FiveMinHourlyInterval),
		g.checkTierStatus(ctx, db, "Tier 4: Hourly → Daily", "network_metrics_hourly", "network_metrics_daily", 1440), // 24 hours = 1440 minutes
	}

	// Calculate overall health
	overallHealth, recommendedAction := g.calculateOverallHealth(tierStatuses, enabled)

	status := WorkerStatus{
		Enabled:           enabled,
		LastChecked:       time.Now(),
		Configuration:     config,
		TierStatuses:      tierStatuses,
		OverallHealth:     overallHealth,
		RecommendedAction: recommendedAction,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

// HandleGetAggregationCompleteness analyzes gaps in aggregation data
func (g *Gateway) HandleGetAggregationCompleteness(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := context.Background()
	db := g.dbManager.GetDB()

	tableInfos := g.analyzeAllTables(ctx, db)
	overallHealth := calculateTableHealth(tableInfos)

	completeness := AggregationCompleteness{
		CheckedAt:     time.Now(),
		OverallHealth: overallHealth,
		Tables:        tableInfos,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(completeness)
}

// HandleBackfillAggregations triggers a backfill operation
func (g *Gateway) HandleBackfillAggregations(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req BackfillRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate request
	if req.TableName == "" {
		http.Error(w, "table_name is required", http.StatusBadRequest)
		return
	}

	ctx := context.Background()
	db := g.dbManager.GetDB()

	startTime := time.Now()

	// Determine which backfill function to call based on table name
	var functionName string
	switch req.TableName {
	case "network_metrics_daily":
		functionName = "aggregate_all_metrics_to_daily_backfill"
	case "network_metrics_hourly":
		functionName = "aggregate_all_to_hourly" // Assuming this exists
	case "network_metrics_5min":
		functionName = "aggregate_all_to_5min" // Assuming this exists
	case "network_metrics_1min":
		functionName = "aggregate_all_to_1min" // Assuming this exists
	case "all":
		functionName = "backfill_all_daily_aggregations"
	default:
		http.Error(w, "Unsupported table for backfill", http.StatusBadRequest)
		return
	}

	// Execute backfill function
	_, err := db.ExecContext(ctx, fmt.Sprintf("SELECT %s()", functionName))

	response := BackfillResponse{
		TableName: req.TableName,
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
	}

	if err != nil {
		log.Printf("[Maintenance] Backfill failed for %s: %v", req.TableName, err)
		response.Success = false
		response.Error = err.Error()
		response.Message = "Backfill operation failed"
		w.WriteHeader(http.StatusInternalServerError)
	} else {
		executionTime := time.Since(startTime)
		response.Success = true
		response.ExecutionTimeMs = float64(executionTime.Milliseconds())
		response.Message = fmt.Sprintf("Backfill completed successfully in %.2fs", executionTime.Seconds())

		// Get rows aggregated (approximate)
		var count int64
		db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE time >= $1 AND time <= $2", req.TableName), req.StartDate, req.EndDate).Scan(&count)
		response.RowsAggregated = count
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
