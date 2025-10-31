package main

import (
	"context"
	"database/sql"
	"log"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// CleanupWorker handles automated data retention cleanup
type CleanupWorker struct {
	gateway  *Gateway
	stopChan chan struct{}
}

// NewCleanupWorker creates a new cleanup worker
func NewCleanupWorker(gateway *Gateway) *CleanupWorker {
	return &CleanupWorker{
		gateway:  gateway,
		stopChan: make(chan struct{}),
	}
}

// Start begins the periodic cleanup process reading config from data_retention_config
func (w *CleanupWorker) Start() {
	log.Println("[CleanupWorker] Starting (configuration-controlled)")

	// Load initial config
	enabled, intervalHours := w.loadConfigFromDatabase()
	if !enabled {
		log.Println("[CleanupWorker] DISABLED in configuration - worker will monitor for config changes")
	}

	// Dynamic ticker based on config
	ticker := time.NewTicker(time.Duration(intervalHours) * time.Hour)
	defer ticker.Stop()

	// Config check ticker (every 30 seconds)
	configCheckTicker := time.NewTicker(30 * time.Second)
	defer configCheckTicker.Stop()

	for {
		select {
		case <-ticker.C:
			enabled, intervalHours = w.loadConfigFromDatabase()
			if enabled {
				w.runCleanup()
			}

		case <-configCheckTicker.C:
			newEnabled, newIntervalHours := w.loadConfigFromDatabase()
			log.Printf("[CleanupWorker] Config check: enabled=%v, interval=%dh", newEnabled, newIntervalHours)
			if newEnabled != enabled {
				enabled = newEnabled
				if enabled {
					log.Println("[CleanupWorker] ENABLED via configuration change")
				} else {
					log.Println("[CleanupWorker] DISABLED via configuration change")
				}
			}
			// Check if interval changed
			if newIntervalHours != intervalHours {
				log.Printf("[CleanupWorker] Interval changed from %dh to %dh\n",
					intervalHours, newIntervalHours)
				intervalHours = newIntervalHours
				ticker.Reset(time.Duration(intervalHours) * time.Hour)
			}

		case <-w.stopChan:
			log.Println("[CleanupWorker] Stopped")
			return
		}
	}
}

// Stop gracefully stops the worker
func (w *CleanupWorker) Stop() {
	close(w.stopChan)
}

// loadConfigFromDatabase loads cleanup configuration from data_retention_config
func (w *CleanupWorker) loadConfigFromDatabase() (bool, int) {
	ctx := context.Background()
	db := w.gateway.dbManager.GetDB()

	query := `
		SELECT
			COALESCE(cleanup_enabled, false) as cleanup_enabled,
			COALESCE(cleanup_interval_hours, 6) as cleanup_interval_hours
		FROM data_retention_config
		WHERE enabled = true
		ORDER BY created_at DESC
		LIMIT 1
	`

	var enabled bool
	var intervalHours int

	err := db.QueryRowContext(ctx, query).Scan(&enabled, &intervalHours)
	if err != nil {
		if err == sql.ErrNoRows {
			// Return default config if none exists
			return false, 6
		}
		logger.Error("Failed to load cleanup config: %v", err)
		return false, 6
	}

	return enabled, intervalHours
}

// runCleanup executes all cleanup functions
func (w *CleanupWorker) runCleanup() {
	log.Println("[CleanupWorker] Starting cleanup cycle")
	startTime := time.Now()

	ctx := context.Background()
	db := w.gateway.dbManager.GetDB()

	totalRowsDeleted := 0

	// Cleanup functions to call (16 total)
	cleanupFunctions := []string{
		// Peer Traffic (4)
		"cleanup_peer_traffic_raw",
		"cleanup_peer_traffic_1min",
		"cleanup_peer_traffic_5min",
		"cleanup_peer_traffic_hourly",
		// WireGuard (4)
		"cleanup_wireguard_raw",
		"cleanup_wireguard_1min",
		"cleanup_wireguard_5min",
		"cleanup_wireguard_hourly",
		// Network (4)
		"cleanup_network_raw",
		"cleanup_network_1min",
		"cleanup_network_5min",
		"cleanup_network_hourly",
		// System (4)
		"cleanup_system_raw",
		"cleanup_system_1min",
		"cleanup_system_5min",
		"cleanup_system_hourly",
	}

	for _, fn := range cleanupFunctions {
		rowsDeleted := w.callCleanupFunction(ctx, db, fn)
		totalRowsDeleted += rowsDeleted
	}

	duration := time.Since(startTime)
	log.Printf("[CleanupWorker] Cleanup cycle completed: %d rows deleted in %v\n",
		totalRowsDeleted, duration)
}

// callCleanupFunction calls a specific cleanup function and returns rows deleted
func (w *CleanupWorker) callCleanupFunction(ctx context.Context, db *sql.DB, functionName string) int {
	query := "SELECT * FROM " + functionName + "()"

	var rowsDeleted int
	var timeTaken string

	err := db.QueryRowContext(ctx, query).Scan(&rowsDeleted, &timeTaken)
	if err != nil {
		logger.Error("Failed to call %s: %v", functionName, err)
		return 0
	}

	if rowsDeleted > 0 {
		log.Printf("[CleanupWorker] %s: deleted %d rows (took %s)\n",
			functionName, rowsDeleted, timeTaken)
	}

	return rowsDeleted
}
