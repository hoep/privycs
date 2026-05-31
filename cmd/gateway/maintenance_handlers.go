package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
	"net/http"
	"time"
)

// HandleGetWorkerStatus returns the current status of the AggregationWorker
func (g *Gateway) HandleGetWorkerStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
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
		logger.Info("[Maintenance] Error getting worker config: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get worker configuration", nil)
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
	_ = json.NewEncoder(w).Encode(status)
}

// HandleGetAggregationCompleteness analyzes gaps in aggregation data
func (g *Gateway) HandleGetAggregationCompleteness(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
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
	_ = json.NewEncoder(w).Encode(completeness)
}

// HandleBackfillAggregations triggers a backfill operation
func (g *Gateway) HandleBackfillAggregations(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
		return
	}

	var req BackfillRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate request
	if req.TableName == "" {
		respondWithError(w, http.StatusBadRequest, "table_name is required", nil)
		return
	}

	ctx := context.Background()
	db := g.dbManager.GetDB()

	startTime := time.Now()

	// Execute backfill based on table name
	var rowsAggregated int64
	var err error

	switch req.TableName {
	case "network_metrics_daily":
		// Run daily aggregation (core metrics + OpenVPN + IPSec)
		err = repository.NewMetricsSQL(db).RunDailyMetricsAggregation(ctx)
		if err == nil {
			_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM network_metrics_daily WHERE time >= NOW() - INTERVAL '7 days'").Scan(&rowsAggregated)
		}
		// Also run OpenVPN and IPSec daily aggregations
		for _, funcName := range []string{"aggregate_openvpn_traffic_hourly_to_daily", "aggregate_ipsec_traffic_hourly_to_daily"} {
			var rows int64
			var startTime, endTime time.Time
			var execTime float64
			queryErr := db.QueryRowContext(ctx, fmt.Sprintf("SELECT * FROM %s()", funcName)).
				Scan(&rows, &startTime, &endTime, &execTime)
			if queryErr != nil {
				logger.Info("[Maintenance] Warning: %s failed: %v", funcName, queryErr)
			} else {
				logger.Info("[Maintenance] %s: %d rows in %.2fms", funcName, rows, execTime)
				rowsAggregated += rows
			}
		}

	case "network_metrics_hourly":
		// Run individual 5min→hourly aggregations (safer than aggregate_all)
		// Use force functions if requested (no safety window)
		var aggregationFuncs []string
		if req.Force {
			logger.Info("[Maintenance] Running FORCE 5min→hourly aggregations (no safety window)")
			aggregationFuncs = []string{
				"aggregate_network_5min_to_hourly_force",
				"aggregate_wireguard_5min_to_hourly_force",
				"aggregate_system_5min_to_hourly_force",
				"aggregate_peer_traffic_metrics_5min_to_hourly_force",
				"aggregate_crowdsec_metrics_5min_to_hourly_force",
				"aggregate_security_metrics_common_5min_to_hourly_force",
				"aggregate_security_metrics_source_specific_5min_to_hourly_force",
				"aggregate_openvpn_traffic_5min_to_hourly",
				"aggregate_ipsec_traffic_5min_to_hourly",
			}
		} else {
			logger.Info("[Maintenance] Running 5min→hourly aggregations individually")
			aggregationFuncs = []string{
				"aggregate_network_5min_to_hourly",
				"aggregate_wireguard_5min_to_hourly",
				"aggregate_system_5min_to_hourly",
				"aggregate_peer_traffic_metrics_5min_to_hourly",
				"aggregate_crowdsec_metrics_5min_to_hourly",
				"aggregate_security_metrics_common_5min_to_hourly",
				"aggregate_security_metrics_source_specific_5min_to_hourly",
				"aggregate_openvpn_traffic_5min_to_hourly",
				"aggregate_ipsec_traffic_5min_to_hourly",
			}
		}

		for _, funcName := range aggregationFuncs {
			var rows int64
			var startTime, endTime time.Time
			var execTime float64

			queryErr := db.QueryRowContext(ctx, fmt.Sprintf("SELECT * FROM %s()", funcName)).
				Scan(&rows, &startTime, &endTime, &execTime)

			if queryErr != nil {
				logger.Info("[Maintenance] Warning: %s failed: %v", funcName, queryErr)
				// Continue with other functions
			} else {
				logger.Info("[Maintenance] %s: %d rows in %.2fms", funcName, rows, execTime)
				rowsAggregated += rows
			}
		}

	case "network_metrics_5min":
		// Run individual 1min→5min aggregations (safer than aggregate_all)
		logger.Info("[Maintenance] Running 1min→5min aggregations individually")

		aggregationFuncs := []string{
			"aggregate_network_1min_to_5min",
			"aggregate_wireguard_1min_to_5min",
			"aggregate_system_1min_to_5min",
			"aggregate_peer_traffic_metrics_1min_to_5min",
			"aggregate_crowdsec_metrics_1min_to_5min",
			"aggregate_security_metrics_common_1min_to_5min",
			"aggregate_security_metrics_source_specific_1min_to_5min",
			"aggregate_openvpn_traffic_1min_to_5min",
			"aggregate_ipsec_traffic_1min_to_5min",
		}

		for _, funcName := range aggregationFuncs {
			var rows int64
			var startTime, endTime time.Time
			var execTime float64

			queryErr := db.QueryRowContext(ctx, fmt.Sprintf("SELECT * FROM %s()", funcName)).
				Scan(&rows, &startTime, &endTime, &execTime)

			if queryErr != nil {
				logger.Info("[Maintenance] Warning: %s failed: %v", funcName, queryErr)
				// Continue with other functions
			} else {
				logger.Info("[Maintenance] %s: %d rows in %.2fms", funcName, rows, execTime)
				rowsAggregated += rows
			}
		}

	case "network_metrics_1min":
		// Run individual timeseries→1min aggregations (safer than aggregate_all)
		logger.Info("[Maintenance] Running timeseries→1min aggregations individually")

		aggregationFuncs := []string{
			"aggregate_network_to_1min",
			"aggregate_wireguard_to_1min",
			"aggregate_system_to_1min",
			"aggregate_peer_traffic_to_1min",
			"aggregate_crowdsec_to_1min",
			"aggregate_security_common_to_1min",
			"aggregate_security_source_to_1min",
			"aggregate_openvpn_traffic_to_1min",
			"aggregate_ipsec_traffic_to_1min",
		}

		for _, funcName := range aggregationFuncs {
			var rows int64
			var startTime, endTime time.Time
			var execTime float64

			queryErr := db.QueryRowContext(ctx, fmt.Sprintf("SELECT * FROM %s()", funcName)).
				Scan(&rows, &startTime, &endTime, &execTime)

			if queryErr != nil {
				logger.Info("[Maintenance] Warning: %s failed: %v", funcName, queryErr)
				// Continue with other functions
			} else {
				logger.Info("[Maintenance] %s: %d rows in %.2fms", funcName, rows, execTime)
				rowsAggregated += rows
			}
		}

	case "all":
		// Run all aggregations sequentially
		logger.Info("[Maintenance] Running full backfill: timeseries→1min→5min→hourly→daily")
		_, err = db.ExecContext(ctx, "SELECT aggregate_all_to_1min()")
		if err == nil {
			_, err = db.ExecContext(ctx, "SELECT aggregate_all_1min_to_5min()")
		}
		if err == nil {
			_, err = db.ExecContext(ctx, "SELECT aggregate_all_5min_to_hourly()")
		}
		if err == nil {
			err = repository.NewMetricsSQL(db).RunDailyMetricsAggregation(ctx)
		}

	default:
		respondWithError(w, http.StatusBadRequest, "Unsupported table for backfill", nil)
		return
	}

	executionTime := time.Since(startTime)

	response := BackfillResponse{
		TableName: req.TableName,
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
	}

	if err != nil {
		logger.Info("[Maintenance] Backfill failed for %s: %v", req.TableName, err)
		response.Success = false
		response.Error = err.Error()
		response.Message = "Backfill operation failed"
		w.WriteHeader(http.StatusInternalServerError)
	} else {
		logger.Info("[Maintenance] Backfill completed for %s: %d rows in %.2fs", req.TableName, rowsAggregated, executionTime.Seconds())
		response.Success = true
		response.ExecutionTimeMs = float64(executionTime.Milliseconds())
		response.RowsAggregated = rowsAggregated
		response.Message = fmt.Sprintf("Backfill completed successfully: %d rows aggregated in %.2fs", rowsAggregated, executionTime.Seconds())
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// HandleBackfillGap backfills a specific gap in aggregation data
func (g *Gateway) HandleBackfillGap(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
		return
	}

	var req GapBackfillRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate request
	if req.TableName == "" {
		respondWithError(w, http.StatusBadRequest, "table_name is required", nil)
		return
	}
	if req.StartTime.IsZero() || req.EndTime.IsZero() {
		respondWithError(w, http.StatusBadRequest, "start_time and end_time are required", nil)
		return
	}
	if req.EndTime.Before(req.StartTime) {
		respondWithError(w, http.StatusBadRequest, "end_time must be after start_time", nil)
		return
	}

	ctx := context.Background()
	db := g.dbManager.GetDB()

	startTime := time.Now()

	// Determine the gap backfill function to call
	funcName := fmt.Sprintf("backfill_gap_%s", req.TableName)

	var rowsAggregated int64
	var execTimeMs float64

	logger.Info("[Maintenance] Gap backfill for %s: %s to %s using %s",
		req.TableName, req.StartTime.Format(time.RFC3339), req.EndTime.Format(time.RFC3339), funcName)

	// Call the gap backfill function
	err := db.QueryRowContext(ctx,
		fmt.Sprintf("SELECT * FROM %s($1, $2)", funcName),
		req.StartTime, req.EndTime,
	).Scan(&rowsAggregated, &execTimeMs)

	executionTime := time.Since(startTime)

	response := BackfillResponse{
		TableName:       req.TableName,
		StartDate:       req.StartTime,
		EndDate:         req.EndTime,
		RowsAggregated:  rowsAggregated,
		ExecutionTimeMs: execTimeMs,
	}

	if err != nil {
		logger.Info("[Maintenance] Gap backfill failed for %s: %v", req.TableName, err)
		response.Success = false
		response.Error = err.Error()
		response.Message = fmt.Sprintf("Gap backfill failed: %s", err.Error())
		w.WriteHeader(http.StatusInternalServerError)
	} else {
		logger.Info("[Maintenance] Gap backfill completed for %s: %d rows in %.2fs",
			req.TableName, rowsAggregated, executionTime.Seconds())
		response.Success = true
		response.Message = fmt.Sprintf("Gap backfilled successfully: %d rows aggregated in %.2fms",
			rowsAggregated, execTimeMs)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}
