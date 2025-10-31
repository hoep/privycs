package main

import (
	"context"
	"log"
	"sync"
	"time"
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

// Start begins the periodic aggregation process with dynamic configuration.
func (w *AggregationWorker) Start() {
	log.Println("[AggregationWorker] Starting (configuration-controlled)")

	// Check if enabled in database
	enabled, intervals := w.loadConfigFromDatabase()
	if !enabled {
		log.Println("[AggregationWorker] DISABLED in configuration - worker will monitor for config changes")
	}

	// Ticker for timeseries → 1min (configurable)
	ticker1min := time.NewTicker(time.Duration(intervals[0]) * time.Minute)
	defer ticker1min.Stop()

	// Ticker for 1min → 5min (configurable)
	ticker5min := time.NewTicker(time.Duration(intervals[1]) * time.Minute)
	defer ticker5min.Stop()

	// Ticker for 5min → hourly (configurable)
	tickerHourly := time.NewTicker(time.Duration(intervals[2]) * time.Minute)
	defer tickerHourly.Stop()

	// Ticker to check config changes (every 30 seconds)
	configCheckTicker := time.NewTicker(30 * time.Second)
	defer configCheckTicker.Stop()

	for {
		select {
		case <-ticker1min.C:
			if enabled, _ = w.loadConfigFromDatabase(); enabled {
				w.runTimeseries1MinAggregations()
			}

		case <-ticker5min.C:
			if enabled, _ = w.loadConfigFromDatabase(); enabled {
				w.run1Min5MinAggregations()
			}

		case <-tickerHourly.C:
			if enabled, _ = w.loadConfigFromDatabase(); enabled {
				w.run5MinHourlyAggregations()
			}

		case <-configCheckTicker.C:
			newEnabled, newIntervals := w.loadConfigFromDatabase()
			if newEnabled != enabled {
				enabled = newEnabled
				if enabled {
					log.Println("[AggregationWorker] ENABLED via configuration change")
				} else {
					log.Println("[AggregationWorker] DISABLED via configuration change")
				}
			}
			// Update intervals if changed
			if intervals[0] != newIntervals[0] || intervals[1] != newIntervals[1] || intervals[2] != newIntervals[2] {
				log.Printf("[AggregationWorker] Intervals updated: 1min=%dm, 5min=%dm, hourly=%dm",
					newIntervals[0], newIntervals[1], newIntervals[2])
				intervals = newIntervals
				// Recreate tickers with new intervals
				ticker1min.Reset(time.Duration(intervals[0]) * time.Minute)
				ticker5min.Reset(time.Duration(intervals[1]) * time.Minute)
				tickerHourly.Reset(time.Duration(intervals[2]) * time.Minute)
			}

		case <-w.stopChan:
			log.Println("[AggregationWorker] Stopped")
			return
		}
	}
}

// loadConfigFromDatabase loads the aggregation worker configuration from database.
// Returns (enabled, [timeseries_1min_interval, one_min_5min_interval, five_min_hourly_interval])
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

	log.Println("[AggregationWorker] Running timeseries → 1min aggregations...")

	// WireGuard aggregation
	var wgRows int64
	var wgStart, wgEnd time.Time
	var wgExecTime float64
	err := db.QueryRowContext(ctx, "SELECT * FROM aggregate_wireguard_to_1min()").
		Scan(&wgRows, &wgStart, &wgEnd, &wgExecTime)
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: WireGuard aggregation failed: %v", err)
	} else {
		log.Printf("[AggregationWorker] WireGuard: %d rows in %.2fms", wgRows, wgExecTime)
	}

	// Network aggregation
	var netRows int64
	var netStart, netEnd time.Time
	var netExecTime float64
	err = db.QueryRowContext(ctx, "SELECT * FROM aggregate_network_to_1min()").
		Scan(&netRows, &netStart, &netEnd, &netExecTime)
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: Network aggregation failed: %v", err)
	} else {
		log.Printf("[AggregationWorker] Network: %d rows in %.2fms", netRows, netExecTime)
	}

	// System aggregation
	var sysRows int64
	var sysStart, sysEnd time.Time
	var sysExecTime float64
	err = db.QueryRowContext(ctx, "SELECT * FROM aggregate_system_to_1min()").
		Scan(&sysRows, &sysStart, &sysEnd, &sysExecTime)
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: System aggregation failed: %v", err)
	} else {
		log.Printf("[AggregationWorker] System: %d rows in %.2fms", sysRows, sysExecTime)
	}

	log.Printf("[AggregationWorker] Timeseries→1min completed: WG=%d, Net=%d, Sys=%d",
		wgRows, netRows, sysRows)
}

// run1Min5MinAggregations runs all 1min → 5min aggregation functions.
func (w *AggregationWorker) run1Min5MinAggregations() {
	ctx := context.Background()
	db := w.gateway.dbManager.GetDB()

	log.Println("[AggregationWorker] Running 1min → 5min aggregations...")

	// WireGuard 1min → 5min
	var wgRows int64
	var wgStart, wgEnd time.Time
	var wgExecTime float64
	err := db.QueryRowContext(ctx, "SELECT * FROM aggregate_wireguard_1min_to_5min()").
		Scan(&wgRows, &wgStart, &wgEnd, &wgExecTime)
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: WireGuard 1min→5min failed: %v", err)
	} else {
		log.Printf("[AggregationWorker] WireGuard 1min→5min: %d rows in %.2fms", wgRows, wgExecTime)
	}

	// Network 1min → 5min
	var netRows int64
	var netStart, netEnd time.Time
	var netExecTime float64
	err = db.QueryRowContext(ctx, "SELECT * FROM aggregate_network_1min_to_5min()").
		Scan(&netRows, &netStart, &netEnd, &netExecTime)
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: Network 1min→5min failed: %v", err)
	} else {
		log.Printf("[AggregationWorker] Network 1min→5min: %d rows in %.2fms", netRows, netExecTime)
	}

	// System 1min → 5min
	var sysRows int64
	var sysStart, sysEnd time.Time
	var sysExecTime float64
	err = db.QueryRowContext(ctx, "SELECT * FROM aggregate_system_1min_to_5min()").
		Scan(&sysRows, &sysStart, &sysEnd, &sysExecTime)
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: System 1min→5min failed: %v", err)
	} else {
		log.Printf("[AggregationWorker] System 1min→5min: %d rows in %.2fms", sysRows, sysExecTime)
	}

	log.Printf("[AggregationWorker] 1min→5min completed: WG=%d, Net=%d, Sys=%d",
		wgRows, netRows, sysRows)
}

// run5MinHourlyAggregations runs all 5min → hourly aggregation functions.
func (w *AggregationWorker) run5MinHourlyAggregations() {
	ctx := context.Background()
	db := w.gateway.dbManager.GetDB()

	log.Println("[AggregationWorker] Running 5min → hourly aggregations...")

	// WireGuard 5min → hourly
	var wgRows int64
	var wgStart, wgEnd time.Time
	var wgExecTime float64
	err := db.QueryRowContext(ctx, "SELECT * FROM aggregate_wireguard_5min_to_hourly()").
		Scan(&wgRows, &wgStart, &wgEnd, &wgExecTime)
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: WireGuard 5min→hourly failed: %v", err)
	} else {
		log.Printf("[AggregationWorker] WireGuard 5min→hourly: %d rows in %.2fms", wgRows, wgExecTime)
	}

	// Network 5min → hourly
	var netRows int64
	var netStart, netEnd time.Time
	var netExecTime float64
	err = db.QueryRowContext(ctx, "SELECT * FROM aggregate_network_5min_to_hourly()").
		Scan(&netRows, &netStart, &netEnd, &netExecTime)
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: Network 5min→hourly failed: %v", err)
	} else {
		log.Printf("[AggregationWorker] Network 5min→hourly: %d rows in %.2fms", netRows, netExecTime)
	}

	// System 5min → hourly
	var sysRows int64
	var sysStart, sysEnd time.Time
	var sysExecTime float64
	err = db.QueryRowContext(ctx, "SELECT * FROM aggregate_system_5min_to_hourly()").
		Scan(&sysRows, &sysStart, &sysEnd, &sysExecTime)
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: System 5min→hourly failed: %v", err)
	} else {
		log.Printf("[AggregationWorker] System 5min→hourly: %d rows in %.2fms", sysRows, sysExecTime)
	}

	log.Printf("[AggregationWorker] 5min→hourly completed: WG=%d, Net=%d, Sys=%d",
		wgRows, netRows, sysRows)
}
