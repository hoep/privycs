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

	// Ticker for hourly → daily (runs once per day at midnight)
	tickerDaily := time.NewTicker(24 * time.Hour)
	defer tickerDaily.Stop()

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

		case <-tickerDaily.C:
			if enabled, _ = w.loadConfigFromDatabase(); enabled {
				w.runHourlyDailyAggregations()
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

	// Server aggregation
	var srvRows int64
	var srvStart, srvEnd time.Time
	var srvExecTime float64
	err = db.QueryRowContext(ctx, "SELECT * FROM aggregate_server_to_1min()").
		Scan(&srvRows, &srvStart, &srvEnd, &srvExecTime)
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: Server aggregation failed: %v", err)
	} else {
		log.Printf("[AggregationWorker] Server: %d rows in %.2fms", srvRows, srvExecTime)
	}

	// Peer Traffic aggregation
	var ptRows int64
	var ptStart, ptEnd time.Time
	var ptExecTime float64
	err = db.QueryRowContext(ctx, "SELECT * FROM aggregate_peer_traffic_to_1min()").
		Scan(&ptRows, &ptStart, &ptEnd, &ptExecTime)
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: Peer Traffic aggregation failed: %v", err)
	} else {
		log.Printf("[AggregationWorker] Peer Traffic: %d rows in %.2fms", ptRows, ptExecTime)
	}

	// CrowdSec aggregation
	var csRows int64
	var csStart, csEnd time.Time
	var csExecTime float64
	err = db.QueryRowContext(ctx, "SELECT * FROM aggregate_crowdsec_to_1min()").
		Scan(&csRows, &csStart, &csEnd, &csExecTime)
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: CrowdSec aggregation failed: %v", err)
	} else {
		log.Printf("[AggregationWorker] CrowdSec: %d rows in %.2fms", csRows, csExecTime)
	}

	// Security Common aggregation
	var scRows int64
	var scStart, scEnd time.Time
	var scExecTime float64
	err = db.QueryRowContext(ctx, "SELECT * FROM aggregate_security_common_to_1min()").
		Scan(&scRows, &scStart, &scEnd, &scExecTime)
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: Security Common aggregation failed: %v", err)
	} else {
		log.Printf("[AggregationWorker] Security Common: %d rows in %.2fms", scRows, scExecTime)
	}

	// Security Source Specific aggregation
	var ssRows int64
	var ssStart, ssEnd time.Time
	var ssExecTime float64
	err = db.QueryRowContext(ctx, "SELECT * FROM aggregate_security_source_to_1min()").
		Scan(&ssRows, &ssStart, &ssEnd, &ssExecTime)
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: Security Source aggregation failed: %v", err)
	} else {
		log.Printf("[AggregationWorker] Security Source: %d rows in %.2fms", ssRows, ssExecTime)
	}

	log.Printf("[AggregationWorker] Timeseries→1min completed: WG=%d, Net=%d, Sys=%d, Srv=%d, PT=%d, CS=%d, SC=%d, SS=%d",
		wgRows, netRows, sysRows, srvRows, ptRows, csRows, scRows, ssRows)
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

	// Server 1min → 5min
	var srvRows int64
	var srvStart, srvEnd time.Time
	var srvExecTime float64
	err = db.QueryRowContext(ctx, "SELECT * FROM aggregate_server_1min_to_5min()").
		Scan(&srvRows, &srvStart, &srvEnd, &srvExecTime)
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: Server 1min→5min failed: %v", err)
	} else {
		log.Printf("[AggregationWorker] Server 1min→5min: %d rows in %.2fms", srvRows, srvExecTime)
	}

	// Peer Traffic 1min → 5min
	var ptRows int64
	var ptStart, ptEnd time.Time
	var ptExecTime float64
	err = db.QueryRowContext(ctx, "SELECT * FROM aggregate_peer_traffic_metrics_1min_to_5min()").
		Scan(&ptRows, &ptStart, &ptEnd, &ptExecTime)
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: Peer Traffic 1min→5min failed: %v", err)
	} else {
		log.Printf("[AggregationWorker] Peer Traffic 1min→5min: %d rows in %.2fms", ptRows, ptExecTime)
	}

	// CrowdSec 1min → 5min
	var csRows int64
	var csStart, csEnd time.Time
	var csExecTime float64
	err = db.QueryRowContext(ctx, "SELECT * FROM aggregate_crowdsec_metrics_1min_to_5min()").
		Scan(&csRows, &csStart, &csEnd, &csExecTime)
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: CrowdSec 1min→5min failed: %v", err)
	} else {
		log.Printf("[AggregationWorker] CrowdSec 1min→5min: %d rows in %.2fms", csRows, csExecTime)
	}

	// Security Common 1min → 5min
	var scRows int64
	var scStart, scEnd time.Time
	var scExecTime float64
	err = db.QueryRowContext(ctx, "SELECT * FROM aggregate_security_metrics_common_1min_to_5min()").
		Scan(&scRows, &scStart, &scEnd, &scExecTime)
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: Security Common 1min→5min failed: %v", err)
	} else {
		log.Printf("[AggregationWorker] Security Common 1min→5min: %d rows in %.2fms", scRows, scExecTime)
	}

	// Security Source Specific 1min → 5min
	var ssRows int64
	var ssStart, ssEnd time.Time
	var ssExecTime float64
	err = db.QueryRowContext(ctx, "SELECT * FROM aggregate_security_metrics_source_specific_1min_to_5min()").
		Scan(&ssRows, &ssStart, &ssEnd, &ssExecTime)
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: Security Source 1min→5min failed: %v", err)
	} else {
		log.Printf("[AggregationWorker] Security Source 1min→5min: %d rows in %.2fms", ssRows, ssExecTime)
	}

	log.Printf("[AggregationWorker] 1min→5min completed: WG=%d, Net=%d, Sys=%d, Srv=%d, PT=%d, CS=%d, SC=%d, SS=%d",
		wgRows, netRows, sysRows, srvRows, ptRows, csRows, scRows, ssRows)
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

	// Server 5min → hourly
	var srvRows int64
	var srvStart, srvEnd time.Time
	var srvExecTime float64
	err = db.QueryRowContext(ctx, "SELECT * FROM aggregate_server_5min_to_hourly()").
		Scan(&srvRows, &srvStart, &srvEnd, &srvExecTime)
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: Server 5min→hourly failed: %v", err)
	} else {
		log.Printf("[AggregationWorker] Server 5min→hourly: %d rows in %.2fms", srvRows, srvExecTime)
	}

	// Peer Traffic 5min → hourly
	var ptRows int64
	var ptStart, ptEnd time.Time
	var ptExecTime float64
	err = db.QueryRowContext(ctx, "SELECT * FROM aggregate_peer_traffic_metrics_5min_to_hourly()").
		Scan(&ptRows, &ptStart, &ptEnd, &ptExecTime)
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: Peer Traffic 5min→hourly failed: %v", err)
	} else {
		log.Printf("[AggregationWorker] Peer Traffic 5min→hourly: %d rows in %.2fms", ptRows, ptExecTime)
	}

	// CrowdSec 5min → hourly
	var csRows int64
	var csStart, csEnd time.Time
	var csExecTime float64
	err = db.QueryRowContext(ctx, "SELECT * FROM aggregate_crowdsec_metrics_5min_to_hourly()").
		Scan(&csRows, &csStart, &csEnd, &csExecTime)
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: CrowdSec 5min→hourly failed: %v", err)
	} else {
		log.Printf("[AggregationWorker] CrowdSec 5min→hourly: %d rows in %.2fms", csRows, csExecTime)
	}

	// Security Common 5min → hourly
	var scRows int64
	var scStart, scEnd time.Time
	var scExecTime float64
	err = db.QueryRowContext(ctx, "SELECT * FROM aggregate_security_metrics_common_5min_to_hourly()").
		Scan(&scRows, &scStart, &scEnd, &scExecTime)
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: Security Common 5min→hourly failed: %v", err)
	} else {
		log.Printf("[AggregationWorker] Security Common 5min→hourly: %d rows in %.2fms", scRows, scExecTime)
	}

	// Security Source Specific 5min → hourly
	var ssRows int64
	var ssStart, ssEnd time.Time
	var ssExecTime float64
	err = db.QueryRowContext(ctx, "SELECT * FROM aggregate_security_metrics_source_specific_5min_to_hourly()").
		Scan(&ssRows, &ssStart, &ssEnd, &ssExecTime)
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: Security Source 5min→hourly failed: %v", err)
	} else {
		log.Printf("[AggregationWorker] Security Source 5min→hourly: %d rows in %.2fms", ssRows, ssExecTime)
	}

	log.Printf("[AggregationWorker] 5min→hourly completed: WG=%d, Net=%d, Sys=%d, Srv=%d, PT=%d, CS=%d, SC=%d, SS=%d",
		wgRows, netRows, sysRows, srvRows, ptRows, csRows, scRows, ssRows)
}

// runHourlyDailyAggregations runs all hourly → daily aggregation functions.
func (w *AggregationWorker) runHourlyDailyAggregations() {
	ctx := context.Background()
	db := w.gateway.dbManager.GetDB()

	log.Println("[AggregationWorker] Running hourly → daily aggregations...")

	// Call the aggregate_all_metrics_to_daily() function which handles all metrics types
	_, err := db.ExecContext(ctx, "SELECT aggregate_all_metrics_to_daily()")
	if err != nil {
		log.Printf("[AggregationWorker] ERROR: Daily aggregation failed: %v", err)
		return
	}

	log.Println("[AggregationWorker] Daily aggregation completed successfully for all metrics types")
}
