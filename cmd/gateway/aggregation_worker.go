package main

import (
	"context"
	"database/sql"
	"runtime/debug"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// AggregationWorker periodically runs aggregation functions for metrics data retention.
type AggregationWorker struct {
	gateway  *Gateway
	stopChan chan struct{}
	mu       sync.RWMutex
}

// NewAggregationWorker creates a new aggregation worker.
func NewAggregationWorker(gateway *Gateway) *AggregationWorker {
	return &AggregationWorker{
		gateway:  gateway,
		stopChan: make(chan struct{}),
	}
}

// Start begins the periodic aggregation process with dynamic configuration and time-aligned tickers.
func (w *AggregationWorker) Start() {
	logger.Info("[AggregationWorker] Starting (configuration-controlled with time-aligned tickers)")

	// Check if enabled in database
	enabled, intervals := w.loadConfigFromDatabase()
	if !enabled {
		logger.Info("[AggregationWorker] DISABLED in configuration - worker will monitor for config changes")
	} else {
		logger.Info("[AggregationWorker] ENABLED - Intervals: timeseries→1min=%dm, 1min→5min=%dm, 5min→hourly=%dm",
			intervals[0], intervals[1], intervals[2])
	}

	// Run catch-up aggregations on startup if enabled (async to not delay ticker start)
	if enabled {
		go w.runStartupCatchUp()
	}

	// Calculate time until next aligned tick for each interval
	delay1min := calculateNextAlignedTick(intervals[0])
	delay5min := calculateNextAlignedTick(intervals[1])
	delayHourly := calculateNextAlignedTick(intervals[2])
	delayDaily := calculateNextMidnight()

	logger.Info("[AggregationWorker] Initial delays - 1min: %v, 5min: %v, hourly: %v, daily: %v",
		delay1min.Round(time.Second), delay5min.Round(time.Second),
		delayHourly.Round(time.Second), delayDaily.Round(time.Second))

	// Create tickers that fire at aligned intervals
	ticker1min := time.NewTimer(delay1min)
	ticker5min := time.NewTimer(delay5min)
	tickerHourly := time.NewTimer(delayHourly)
	tickerDaily := time.NewTimer(delayDaily)

	defer ticker1min.Stop()
	defer ticker5min.Stop()
	defer tickerHourly.Stop()
	defer tickerDaily.Stop()

	// Ticker to check config changes (every 30 seconds)
	configCheckTicker := time.NewTicker(30 * time.Second)
	defer configCheckTicker.Stop()

	for {
		select {
		case <-ticker1min.C:
			if enabled, _ = w.loadConfigFromDatabase(); enabled {
				w.runWithPanicRecovery("timeseries→1min", w.runTimeseries1MinAggregations)
			}
			// Reset to next aligned interval
			ticker1min.Reset(time.Duration(intervals[0]) * time.Minute)

		case <-ticker5min.C:
			if enabled, _ = w.loadConfigFromDatabase(); enabled {
				w.runWithPanicRecovery("1min→5min", w.run1Min5MinAggregations)
			}
			// Reset to next aligned interval
			ticker5min.Reset(time.Duration(intervals[1]) * time.Minute)

		case <-tickerHourly.C:
			if enabled, _ = w.loadConfigFromDatabase(); enabled {
				w.runWithPanicRecovery("5min→hourly", w.run5MinHourlyAggregations)
			}
			// Reset to next aligned interval
			tickerHourly.Reset(time.Duration(intervals[2]) * time.Minute)

		case <-tickerDaily.C:
			if enabled, _ = w.loadConfigFromDatabase(); enabled {
				w.runWithPanicRecovery("hourly→daily", w.runHourlyDailyAggregations)
			}
			// Reset to next midnight
			tickerDaily.Reset(24 * time.Hour)

		case <-configCheckTicker.C:
			newEnabled, newIntervals := w.loadConfigFromDatabase()
			if newEnabled != enabled {
				enabled = newEnabled
				if enabled {
					logger.Info("[AggregationWorker] ENABLED via configuration change")
				} else {
					logger.Info("[AggregationWorker] DISABLED via configuration change")
				}
			}
			// Update intervals if changed
			if intervals != newIntervals {
				logger.Info("[AggregationWorker] Intervals updated: 1min=%dm→%dm, 5min=%dm→%dm, hourly=%dm→%dm",
					intervals[0], newIntervals[0], intervals[1], newIntervals[1], intervals[2], newIntervals[2])
				intervals = newIntervals
				// Recalculate aligned tickers
				ticker1min.Reset(calculateNextAlignedTick(intervals[0]))
				ticker5min.Reset(calculateNextAlignedTick(intervals[1]))
				tickerHourly.Reset(calculateNextAlignedTick(intervals[2]))
			}

		case <-w.stopChan:
			logger.Info("[AggregationWorker] Stopped")
			return
		}
	}
}

// runWithPanicRecovery wraps aggregation execution with panic recovery.
func (w *AggregationWorker) runWithPanicRecovery(tierName string, fn func()) {
	defer func() {
		if r := recover(); r != nil {
			logger.Info("[AggregationWorker] PANIC RECOVERED in %s aggregation: %v", tierName, r)
			logger.Info("[AggregationWorker] Stack trace:\n%s", debug.Stack())
		}
	}()

	startTime := time.Now()
	logger.Info("[AggregationWorker] Starting %s aggregation at %s", tierName, startTime.Format("15:04:05"))

	fn()

	duration := time.Since(startTime)
	logger.Info("[AggregationWorker] Completed %s aggregation in %v", tierName, duration.Round(time.Millisecond))
}

// calculateNextAlignedTick calculates delay until next time-aligned tick.
func calculateNextAlignedTick(intervalMinutes int) time.Duration {
	now := time.Now()
	currentMinute := now.Minute()
	currentSecond := now.Second()

	// Calculate next aligned minute mark
	nextMinuteMark := ((currentMinute / intervalMinutes) + 1) * intervalMinutes

	// Handle hour boundary
	var delay time.Duration
	if nextMinuteMark >= 60 {
		// Next mark is in the next hour
		minutesUntilNextHour := 60 - currentMinute
		delay = time.Duration(minutesUntilNextHour)*time.Minute - time.Duration(currentSecond)*time.Second
	} else {
		// Next mark is in current hour
		minutesToNext := nextMinuteMark - currentMinute
		delay = time.Duration(minutesToNext)*time.Minute - time.Duration(currentSecond)*time.Second
	}

	// Add small buffer to ensure we're past the boundary
	delay += 2 * time.Second

	return delay
}

// calculateNextMidnight calculates delay until next midnight.
func calculateNextMidnight() time.Duration {
	now := time.Now()
	tomorrow := now.Add(24 * time.Hour)
	nextMidnight := time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 0, 0, 0, 0, now.Location())
	return time.Until(nextMidnight)
}

// runStartupCatchUp runs all aggregation levels on startup to fill any gaps.
// This prevents data gaps when the gateway was down for any period of time.
// The aggregation functions are idempotent - they only aggregate data that hasn't been aggregated yet.
func (w *AggregationWorker) runStartupCatchUp() {
	logger.Info("[AggregationWorker] STARTUP CATCH-UP: Running all aggregation levels to fill any gaps...")

	startTime := time.Now()

	// Run all aggregation levels in order (dependencies: timeseries→1min→5min→hourly→daily)
	// Each level depends on the previous level having data, so run in sequence

	// Level 1: timeseries → 1min (catches up any raw metrics not yet aggregated)
	logger.Info("[AggregationWorker] CATCH-UP [1/4]: timeseries → 1min")
	w.runWithPanicRecovery("timeseries→1min (catch-up)", w.runTimeseries1MinAggregations)

	// Level 2: 1min → 5min
	logger.Info("[AggregationWorker] CATCH-UP [2/4]: 1min → 5min")
	w.runWithPanicRecovery("1min→5min (catch-up)", w.run1Min5MinAggregations)

	// Level 3: 5min → hourly
	logger.Info("[AggregationWorker] CATCH-UP [3/4]: 5min → hourly")
	w.runWithPanicRecovery("5min→hourly (catch-up)", w.run5MinHourlyAggregations)

	// Level 4: hourly → daily (the most important one - only runs at midnight normally)
	logger.Info("[AggregationWorker] CATCH-UP [4/4]: hourly → daily")
	w.runWithPanicRecovery("hourly→daily (catch-up)", w.runHourlyDailyAggregations)

	duration := time.Since(startTime)
	logger.Info("[AggregationWorker] STARTUP CATCH-UP: Completed all aggregation levels in %v", duration.Round(time.Millisecond))
}

// loadConfigFromDatabase loads the aggregation worker configuration from database.
func (w *AggregationWorker) loadConfigFromDatabase() (bool, [3]int) {
	ctx := context.Background()
	db := w.gateway.dbManager.GetDB()

	var enabled bool
	var interval1min, interval5min, intervalHourly int

	query := `
		SELECT enabled, timeseries_1min_interval_minutes, one_min_5min_interval_minutes, five_min_hourly_interval_minutes
		FROM data_retention_aggregation_config
		WHERE enabled = true
		ORDER BY created_at DESC
		LIMIT 1
	`

	err := db.QueryRowContext(ctx, query).Scan(&enabled, &interval1min, &interval5min, &intervalHourly)
	if err != nil {
		// No active config or error - default to disabled with default intervals
		return false, [3]int{2, 5, 60}
	}

	return enabled, [3]int{interval1min, interval5min, intervalHourly}
}

// Stop gracefully stops the worker.
func (w *AggregationWorker) Stop() {
	close(w.stopChan)
}

// runTimeseries1MinAggregations runs all timeseries → 1min aggregation functions.
func (w *AggregationWorker) runTimeseries1MinAggregations() {
	ctx := context.Background()
	db := w.gateway.dbManager.GetDB()

	logger.Info("[AggregationWorker] Running timeseries → 1min aggregations...")

	var totalRows int64
	totalRows += w.runAggregation(ctx, db, "WireGuard", "aggregate_wireguard_to_1min()")
	totalRows += w.runAggregation(ctx, db, "Network", "aggregate_network_to_1min()")
	totalRows += w.runAggregation(ctx, db, "System", "aggregate_system_to_1min()")
	totalRows += w.runAggregation(ctx, db, "Server", "aggregate_server_to_1min()")
	totalRows += w.runAggregation(ctx, db, "Peer Traffic", "aggregate_peer_traffic_to_1min()")
	totalRows += w.runAggregation(ctx, db, "CrowdSec", "aggregate_crowdsec_to_1min()")
	totalRows += w.runAggregation(ctx, db, "Security Common", "aggregate_security_common_to_1min()")
	totalRows += w.runAggregation(ctx, db, "Security Source", "aggregate_security_source_to_1min()")
	totalRows += w.runSiteLatencyAggregation(ctx, db, "Site Latency", "aggregate_site_latency_1min()")
	// OpenVPN Traffic Aggregation
	totalRows += w.runAggregation(ctx, db, "OpenVPN Traffic", "aggregate_openvpn_traffic_to_1min()")
	totalRows += w.runAggregation(ctx, db, "OpenVPN Interface", "aggregate_openvpn_interface_metrics_to_1min()")
	// IPSec Traffic Aggregation
	totalRows += w.runAggregation(ctx, db, "IPSec Traffic", "aggregate_ipsec_traffic_to_1min()")
	// Fragmentation Metrics
	totalRows += w.runAggregation(ctx, db, "Fragmentation", "aggregate_fragmentation_to_1min()")
	// Traffic Flows
	totalRows += w.runAggregation(ctx, db, "Traffic Flows", "aggregate_traffic_flows_to_1min()")

	logger.Info("[AggregationWorker] Timeseries→1min completed: %d total rows aggregated", totalRows)
}

// run1Min5MinAggregations runs all 1min → 5min aggregation functions.
func (w *AggregationWorker) run1Min5MinAggregations() {
	ctx := context.Background()
	db := w.gateway.dbManager.GetDB()

	logger.Info("[AggregationWorker] Running 1min → 5min aggregations...")

	var totalRows int64
	totalRows += w.runAggregation(ctx, db, "WireGuard 1min→5min", "aggregate_wireguard_1min_to_5min()")
	totalRows += w.runAggregation(ctx, db, "Network 1min→5min", "aggregate_network_1min_to_5min()")
	totalRows += w.runAggregation(ctx, db, "System 1min→5min", "aggregate_system_1min_to_5min()")
	totalRows += w.runAggregation(ctx, db, "Server 1min→5min", "aggregate_server_1min_to_5min()")
	totalRows += w.runAggregation(ctx, db, "Peer Traffic 1min→5min", "aggregate_peer_traffic_metrics_1min_to_5min()")
	totalRows += w.runAggregation(ctx, db, "CrowdSec 1min→5min", "aggregate_crowdsec_metrics_1min_to_5min()")
	totalRows += w.runAggregation(ctx, db, "Security Common 1min→5min", "aggregate_security_metrics_common_1min_to_5min()")
	totalRows += w.runAggregation(ctx, db, "Security Source 1min→5min", "aggregate_security_metrics_source_specific_1min_to_5min()")
	totalRows += w.runSiteLatencyAggregation(ctx, db, "Site Latency 1min→5min", "aggregate_site_latency_5min()")
	// OpenVPN Traffic Aggregation
	totalRows += w.runAggregation(ctx, db, "OpenVPN Traffic 1min→5min", "aggregate_openvpn_traffic_1min_to_5min()")
	// IPSec Traffic Aggregation
	totalRows += w.runAggregation(ctx, db, "IPSec Traffic 1min→5min", "aggregate_ipsec_traffic_1min_to_5min()")
	// Fragmentation Metrics
	totalRows += w.runAggregation(ctx, db, "Fragmentation 1min→5min", "aggregate_fragmentation_1min_to_5min()")
	// Traffic Flows
	totalRows += w.runAggregation(ctx, db, "Traffic Flows 1min→5min", "aggregate_traffic_flows_1min_to_5min()")

	logger.Info("[AggregationWorker] 1min→5min completed: %d total rows aggregated", totalRows)
}

// run5MinHourlyAggregations runs all 5min → hourly aggregation functions.
func (w *AggregationWorker) run5MinHourlyAggregations() {
	ctx := context.Background()
	db := w.gateway.dbManager.GetDB()

	logger.Info("[AggregationWorker] Running 5min → hourly aggregations...")

	var totalRows int64
	totalRows += w.runAggregation(ctx, db, "WireGuard 5min→hourly", "aggregate_wireguard_5min_to_hourly()")
	totalRows += w.runAggregation(ctx, db, "Network 5min→hourly", "aggregate_network_5min_to_hourly()")
	totalRows += w.runAggregation(ctx, db, "System 5min→hourly", "aggregate_system_5min_to_hourly()")
	totalRows += w.runAggregation(ctx, db, "Server 5min→hourly", "aggregate_server_5min_to_hourly()")
	totalRows += w.runAggregation(ctx, db, "Peer Traffic 5min→hourly", "aggregate_peer_traffic_metrics_5min_to_hourly()")
	totalRows += w.runAggregation(ctx, db, "CrowdSec 5min→hourly", "aggregate_crowdsec_metrics_5min_to_hourly()")
	totalRows += w.runAggregation(ctx, db, "Security Common 5min→hourly", "aggregate_security_metrics_common_5min_to_hourly()")
	totalRows += w.runAggregation(ctx, db, "Security Source 5min→hourly", "aggregate_security_metrics_source_specific_5min_to_hourly()")
	totalRows += w.runSiteLatencyAggregation(ctx, db, "Site Latency 5min→hourly", "aggregate_site_latency_hourly()")
	// Connected Clients: timeseries → hourly (runs with hourly aggregations)
	totalRows += w.runAggregation(ctx, db, "Connected Clients→hourly", "aggregate_connected_clients_to_hourly()")
	// Connected Clients: hourly → 12hourly
	totalRows += w.runAggregation(ctx, db, "Connected Clients→12hourly", "aggregate_connected_clients_hourly_to_12hourly()")
	// OpenVPN Traffic Aggregation
	totalRows += w.runAggregation(ctx, db, "OpenVPN Traffic 5min→hourly", "aggregate_openvpn_traffic_5min_to_hourly()")
	// IPSec Traffic Aggregation
	totalRows += w.runAggregation(ctx, db, "IPSec Traffic 5min→hourly", "aggregate_ipsec_traffic_5min_to_hourly()")
	// Fragmentation Metrics
	totalRows += w.runAggregation(ctx, db, "Fragmentation 5min→hourly", "aggregate_fragmentation_5min_to_hourly()")
	// Traffic Flows
	totalRows += w.runAggregation(ctx, db, "Traffic Flows 5min→hourly", "aggregate_traffic_flows_5min_to_hourly()")

	logger.Info("[AggregationWorker] 5min→hourly completed: %d total rows aggregated", totalRows)
}

// runHourlyDailyAggregations runs all hourly → daily aggregation functions.
func (w *AggregationWorker) runHourlyDailyAggregations() {
	ctx := context.Background()
	db := w.gateway.dbManager.GetDB()

	logger.Info("[AggregationWorker] Running hourly → daily aggregations...")

	err := repository.NewMetricsSQL(db).RunDailyMetricsAggregation(ctx)
	if err != nil {
		logger.Info("[AggregationWorker] ERROR: Daily aggregation failed: %v", err)
		return
	}

	// Site latency daily aggregation (separate call)
	w.runSiteLatencyAggregation(ctx, db, "Site Latency hourly→daily", "aggregate_site_latency_daily()")

	// Connected Clients: hourly → daily
	w.runAggregation(ctx, db, "Connected Clients→daily", "aggregate_connected_clients_hourly_to_daily()")

	// Peer Traffic: hourly → daily
	w.runAggregation(ctx, db, "Peer Traffic→daily", "aggregate_peer_traffic_metrics_hourly_to_daily()")

	// OpenVPN Traffic: hourly → daily
	w.runAggregation(ctx, db, "OpenVPN Traffic→daily", "aggregate_openvpn_traffic_hourly_to_daily()")

	// IPSec Traffic: hourly → daily
	w.runAggregation(ctx, db, "IPSec Traffic→daily", "aggregate_ipsec_traffic_hourly_to_daily()")

	// WireGuard: hourly → daily (added by migration 001 — was the missing call
	// that left wireguard_metrics_daily empty despite 6+ months of hourly data).
	w.runAggregation(ctx, db, "WireGuard→daily", "aggregate_wireguard_hourly_to_daily()")

	// System: hourly → daily (added by migration 001 — system_metrics_daily
	// stopped being written on 2025-12-07 when the previous call disappeared).
	w.runAggregation(ctx, db, "System→daily", "aggregate_system_hourly_to_daily()")

	// CrowdSec Metrics: hourly → daily (added by migration 001 — same
	// 2025-12-07 break-date as system_metrics_daily, same root cause).
	w.runAggregation(ctx, db, "CrowdSec Metrics→daily", "aggregate_crowdsec_metrics_hourly_to_daily()")

	logger.Info("[AggregationWorker] Daily aggregation completed successfully")
}

// runAggregation executes a single aggregation function with detailed logging.
func (w *AggregationWorker) runAggregation(ctx context.Context, db *sql.DB, name, sqlFunc string) int64 {
	var rows int64
	var start, end time.Time
	var execTime float64

	startTime := time.Now()
	// #nosec G201 -- sqlFunc is from hardcoded function list in run*Aggregations(), not user input
	// Try 4-column scan first (rows, window_start, window_end, exec_time_ms).
	// Some aggregation functions (e.g. fragmentation) return only 2 columns (rows, time_taken).
	err := db.QueryRowContext(ctx, "SELECT * FROM "+sqlFunc).Scan(&rows, &start, &end, &execTime)
	if err != nil {
		// Retry with 2-column scan for functions that return (rows_inserted, time_taken)
		var timeTaken string
		err2 := db.QueryRowContext(ctx, "SELECT * FROM "+sqlFunc).Scan(&rows, &timeTaken)
		if err2 != nil {
			duration := time.Since(startTime)
			logger.Info("[AggregationWorker] ERROR: %s failed after %v: %v", name, duration.Round(time.Millisecond), err)
			return 0
		}
		start = time.Now()
		end = time.Now()
	}
	duration := time.Since(startTime)

	logger.Info("[AggregationWorker] SUCCESS: %s - %d rows, window: %s → %s, db_time: %.2fms, total: %v",
		name, rows, start.Format("15:04"), end.Format("15:04"), execTime, duration.Round(time.Millisecond))

	return rows
}

// runSiteLatencyAggregation executes site latency aggregation functions (void return type).
// Site latency aggregation functions return void, unlike other metrics which return row counts.
func (w *AggregationWorker) runSiteLatencyAggregation(ctx context.Context, db *sql.DB, name, sqlFunc string) int64 {
	startTime := time.Now()
	// #nosec G202 -- sqlFunc is from hardcoded aggregationFunctions list, not user input
	_, err := db.ExecContext(ctx, "SELECT "+sqlFunc)
	duration := time.Since(startTime)

	if err != nil {
		logger.Info("[AggregationWorker] ERROR: %s failed after %v: %v", name, duration.Round(time.Millisecond), err)
		return 0
	}

	// Query for row count in aggregation table to log
	var rows int64
	tableSuffix := ""
	if name == "Site Latency" {
		tableSuffix = "_1min"
	} else if name == "Site Latency 1min→5min" {
		tableSuffix = "_5min"
	} else if name == "Site Latency 5min→hourly" {
		tableSuffix = "_hourly"
	} else if name == "Site Latency hourly→daily" {
		tableSuffix = "_daily"
	}

	if tableSuffix != "" {
		_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM site_gateway_latency"+tableSuffix).Scan(&rows)
	}

	logger.Info("[AggregationWorker] SUCCESS: %s - completed, total rows: %d, exec_time: %v",
		name, rows, duration.Round(time.Millisecond))

	return rows
}
