package main

import (
	"context"
	"github.com/hoep/privycs/pkg/logger"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/dataretention/application/usecases"
	"github.com/hoep/privycs/internal/dataretention/domain/repositories"
	"github.com/hoep/privycs/internal/dataretention/infrastructure/persistence"
)

// StorageSnapshotWorker periodically records storage snapshots with dynamic interval reconfiguration.
type StorageSnapshotWorker struct {
	gateway            *Gateway
	interval           time.Duration
	stopChan           chan struct{}
	reconfigChan       chan time.Duration
	mu                 sync.RWMutex
	snapshotConfigRepo repositories.SnapshotConfigRepository
}

// NewStorageSnapshotWorker creates a new snapshot worker.
// The initial interval parameter is ignored - interval is loaded from database.
func NewStorageSnapshotWorker(gateway *Gateway, _ time.Duration) *StorageSnapshotWorker {
	db := gateway.dbManager.GetDB()
	snapshotConfigRepo := persistence.NewPostgresSnapshotConfigRepository(db)

	return &StorageSnapshotWorker{
		gateway:            gateway,
		interval:           60 * time.Minute, // Default fallback
		stopChan:           make(chan struct{}),
		reconfigChan:       make(chan time.Duration, 1),
		snapshotConfigRepo: snapshotConfigRepo,
	}
}

// Start begins the periodic snapshot recording with dynamic reconfiguration.
func (w *StorageSnapshotWorker) Start() {
	// Load initial interval from database
	w.loadIntervalFromDatabase()

	logger.Info("[StorageSnapshotWorker] Starting with interval: %v", w.getInterval())

	// Check if we need an initial snapshot and get time until next snapshot
	timeUntilNext := w.checkAndRecordInitialSnapshot()

	// Start ticker with time until next snapshot (not full interval!)
	// This ensures first snapshot happens at the correct time
	ticker := time.NewTicker(timeUntilNext)
	defer ticker.Stop()

	// Start configuration monitoring goroutine
	go w.monitorConfiguration()

	firstTick := true
	for {
		select {
		case <-ticker.C:
			w.recordSnapshot()

			// After first tick, reset to regular interval
			if firstTick {
				ticker.Stop()
				ticker = time.NewTicker(w.getInterval())
				firstTick = false
			}

		case newInterval := <-w.reconfigChan:
			// Reconfigure ticker with new interval
			ticker.Stop()
			ticker = time.NewTicker(newInterval)
			firstTick = false
			logger.Info("[StorageSnapshotWorker] Reconfigured with new interval: %v", newInterval)

		case <-w.stopChan:
			logger.Info("[StorageSnapshotWorker] Stopped")
			return
		}
	}
}

// Stop gracefully stops the worker.
func (w *StorageSnapshotWorker) Stop() {
	close(w.stopChan)
}

// getInterval returns the current interval (thread-safe).
func (w *StorageSnapshotWorker) getInterval() time.Duration {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.interval
}

// setInterval updates the current interval (thread-safe).
func (w *StorageSnapshotWorker) setInterval(interval time.Duration) {
	w.mu.Lock()
	w.interval = interval
	w.mu.Unlock()
}

// loadIntervalFromDatabase loads the snapshot interval from database configuration.
func (w *StorageSnapshotWorker) loadIntervalFromDatabase() {
	ctx := context.Background()
	config, err := w.snapshotConfigRepo.GetActive(ctx)
	if err != nil {
		logger.Info("[StorageSnapshotWorker] WARNING: Failed to load interval from database: %v. Using default 60 minutes.", err)
		return
	}

	newInterval := time.Duration(config.IntervalMinutes) * time.Minute
	w.setInterval(newInterval)
	logger.Info("[StorageSnapshotWorker] Loaded interval from database: %v (%d minutes)", newInterval, config.IntervalMinutes)
}

// monitorConfiguration polls the database for configuration changes.
func (w *StorageSnapshotWorker) monitorConfiguration() {
	// Check for configuration changes every 30 seconds
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	lastKnownInterval := w.getInterval()

	for {
		select {
		case <-ticker.C:
			ctx := context.Background()
			config, err := w.snapshotConfigRepo.GetActive(ctx)
			if err != nil {
				logger.Info("[StorageSnapshotWorker] WARNING: Failed to check configuration: %v", err)
				continue
			}

			newInterval := time.Duration(config.IntervalMinutes) * time.Minute
			if newInterval != lastKnownInterval {
				logger.Info("[StorageSnapshotWorker] Configuration changed: %v -> %v", lastKnownInterval, newInterval)
				w.setInterval(newInterval)
				lastKnownInterval = newInterval

				// Signal main loop to reconfigure ticker
				select {
				case w.reconfigChan <- newInterval:
					// Successfully sent reconfiguration signal
				default:
					// Channel buffer full (shouldn't happen with buffer size 1)
					logger.Info("[StorageSnapshotWorker] WARNING: Reconfiguration channel full")
				}
			}

		case <-w.stopChan:
			return
		}
	}
}

// checkAndRecordInitialSnapshot checks if a snapshot is needed on startup based on last snapshot in storage_history.
// Returns the duration until the next snapshot should occur.
func (w *StorageSnapshotWorker) checkAndRecordInitialSnapshot() time.Duration {
	ctx := context.Background()
	db := w.gateway.dbManager.GetDB()

	// Get the current interval from config
	config, err := w.snapshotConfigRepo.GetActive(ctx)
	if err != nil {
		logger.Info("[StorageSnapshotWorker] WARNING: Failed to get interval config: %v. Using default interval.", err)
		return w.getInterval()
	}

	interval := time.Duration(config.IntervalMinutes) * time.Minute

	// Query the most recent snapshot from storage_history
	var lastSnapshotTime *time.Time
	query := "SELECT created_at FROM data_retention_storage_history ORDER BY created_at DESC LIMIT 1"
	err = db.QueryRowContext(ctx, query).Scan(&lastSnapshotTime)

	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			logger.Info("[StorageSnapshotWorker] No previous snapshot found. Recording initial snapshot.")
			w.recordSnapshot()
			// Next snapshot in full interval
			return interval
		}
		logger.Info("[StorageSnapshotWorker] WARNING: Failed to query last snapshot time: %v. Using default interval.", err)
		return interval
	}

	// Calculate if we need a snapshot now
	timeSinceLastSnapshot := time.Since(*lastSnapshotTime)

	if timeSinceLastSnapshot >= interval {
		logger.Info("[StorageSnapshotWorker] Last snapshot was %v ago (interval: %v). Recording snapshot now.",
			timeSinceLastSnapshot.Round(time.Second), interval)
		w.recordSnapshot()
		// Next snapshot in full interval
		return interval
	} else {
		nextSnapshot := interval - timeSinceLastSnapshot
		logger.Info("[StorageSnapshotWorker] Last snapshot was %v ago. Next snapshot in %v.",
			timeSinceLastSnapshot.Round(time.Second), nextSnapshot.Round(time.Second))
		// Return time until next snapshot
		return nextSnapshot
	}
}

// recordSnapshot records a single storage snapshot.
func (w *StorageSnapshotWorker) recordSnapshot() {
	ctx := context.Background()
	db := w.gateway.dbManager.GetDB()

	// Initialize repositories
	storageHistoryRepo := persistence.NewPostgresStorageHistoryRepository(db)
	retentionRepo := persistence.NewPostgresRetentionConfigRepository(db)

	// Create use case
	useCase := usecases.NewRecordStorageSnapshotUseCase(
		storageHistoryRepo,
		retentionRepo,
		db,
	)

	// Execute snapshot recording
	output, err := useCase.Execute(ctx)
	if err != nil {
		logger.Info("[StorageSnapshotWorker] ERROR: Failed to record snapshot: %v", err)
		return
	}

	logger.Info("[StorageSnapshotWorker] ✓ Snapshot recorded: ID=%d, Total=%.2f GB, Raw=%.2f GB, 1Min=%.2f MB",
		output.SnapshotID,
		output.TotalSizeMB/1024,
		output.RawSizeMB/1024,
		output.OneMinSizeMB,
	)
}
