// Package http provides HTTP handlers for data retention storage operations.
package http

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/hoep/privycs/internal/dataretention/application/usecases"
	"github.com/hoep/privycs/internal/dataretention/domain/entities"
	"github.com/hoep/privycs/internal/dataretention/domain/repositories"
	"github.com/hoep/privycs/internal/dataretention/infrastructure/persistence"
)

// StorageHandler handles storage history endpoints.
type StorageHandler struct {
	recordSnapshotUseCase *usecases.RecordStorageSnapshotUseCase
	snapshotConfigRepo    repositories.SnapshotConfigRepository
	db                    *sql.DB
}

// NewStorageHandler creates a new storage handler.
func NewStorageHandler(db *sql.DB) *StorageHandler {
	storageHistoryRepo := persistence.NewPostgresStorageHistoryRepository(db)
	retentionRepo := persistence.NewPostgresRetentionConfigRepository(db)
	snapshotConfigRepo := persistence.NewPostgresSnapshotConfigRepository(db)

	return &StorageHandler{
		recordSnapshotUseCase: usecases.NewRecordStorageSnapshotUseCase(
			storageHistoryRepo,
			retentionRepo,
			db,
		),
		snapshotConfigRepo: snapshotConfigRepo,
		db:                 db,
	}
}

// RecordSnapshot records a storage snapshot.
//
// POST /api/v1/data-retention/storage/snapshot
//
// Response:
//
//	{
//	  "snapshot_id": 123,
//	  "snapshot_date": "2025-10-30",
//	  "total_size_mb": 15234.56,
//	  "raw_size_mb": 12000.00,
//	  "one_min_size_mb": 2000.00,
//	  "five_min_size_mb": 800.00,
//	  "hourly_size_mb": 434.56,
//	  "per_table_sizes": {
//	    "agent_metrics": {"size_bytes": 12582912000, "size_mb": 12000.00},
//	    "agent_metrics_1min": {"size_bytes": 2097152000, "size_mb": 2000.00}
//	  },
//	  "active_preset": "balanced_90",
//	  "recorded_at": "2025-10-30T10:30:00Z",
//	  "tables_queried": ["agent_metrics", "agent_metrics_1min", "agent_metrics_5min", "agent_metrics_hourly"]
//	}
func (h *StorageHandler) RecordSnapshot(w http.ResponseWriter, r *http.Request) {
	// Handle CORS preflight
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Execute use case
	output, err := h.recordSnapshotUseCase.Execute(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(output)
}

// GetStorageHistory returns storage history for trend analysis.
//
// GET /api/v1/data-retention/storage/history?days=30
//
// Response:
//
//	{
//	  "snapshots": [
//	    {
//	      "snapshot_id": 123,
//	      "snapshot_date": "2025-10-30",
//	      "total_size_mb": 15234.56,
//	      "raw_size_mb": 12000.00,
//	      "one_min_size_mb": 2000.00,
//	      "five_min_size_mb": 800.00,
//	      "hourly_size_mb": 434.56,
//	      "active_preset": "balanced_90",
//	      "recorded_at": "2025-10-30T10:30:00Z",
//	      "per_table_sizes": {
//	        "peer_traffic_metrics": {
//	          "current_size_mb": 8400,
//	          "raw_size_mb": 7000,
//	          "one_min_size_mb": 1000,
//	          "five_min_size_mb": 400,
//	          "target_size_mb": 1400,
//	          "savings_mb": 7000,
//	          "savings_percent": 83.3
//	        }
//	      }
//	    }
//	  ],
//	  "trend": {
//	    "growth_rate_mb_per_day": 500.00,
//	    "projected_size_7days_mb": 18734.56,
//	    "projected_size_30days_mb": 30234.56
//	  }
//	}
func (h *StorageHandler) GetStorageHistory(w http.ResponseWriter, r *http.Request) {
	// Handle CORS preflight
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Get last 30 days of snapshots
	storageHistoryRepo := persistence.NewPostgresStorageHistoryRepository(h.recordSnapshotUseCase.GetDB())
	snapshots, err := storageHistoryRepo.GetLast30Days(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Calculate trend if we have data
	var trend map[string]interface{}
	if len(snapshots) >= 2 {
		// Calculate growth rate from first to last snapshot
		firstSnapshot := snapshots[0]
		lastSnapshot := snapshots[len(snapshots)-1]

		totalGrowth := float64(lastSnapshot.TotalSizeBytes - firstSnapshot.TotalSizeBytes)
		growthRateMBPerDay := (totalGrowth / 1024 / 1024) / float64(len(snapshots))

		currentSizeMB := float64(lastSnapshot.TotalSizeBytes) / 1024 / 1024

		trend = map[string]interface{}{
			"growth_rate_mb_per_day":   growthRateMBPerDay,
			"projected_size_7days_mb":  currentSizeMB + (growthRateMBPerDay * 7),
			"projected_size_30days_mb": currentSizeMB + (growthRateMBPerDay * 30),
			"current_size_mb":          currentSizeMB,
			"days_analyzed":            len(snapshots),
		}
	}

	// Convert snapshots to response format with enhanced per-table breakdown
	snapshotResponses := make([]map[string]interface{}, len(snapshots))
	for i, snapshot := range snapshots {
		// Calculate per-table breakdown with Target based on retention policy
		perTableBreakdown := h.calculatePerTableBreakdown(snapshot)

		snapshotResponses[i] = map[string]interface{}{
			"snapshot_id":      snapshot.ID,
			"snapshot_date":    snapshot.SnapshotDate,
			"total_size_mb":    float64(snapshot.TotalSizeBytes) / 1024 / 1024,
			"raw_size_mb":      float64(snapshot.RawSizeBytes) / 1024 / 1024,
			"one_min_size_mb":  float64(snapshot.OneMinSizeBytes) / 1024 / 1024,
			"five_min_size_mb": float64(snapshot.FiveMinSizeBytes) / 1024 / 1024,
			"hourly_size_mb":   float64(snapshot.HourlySizeBytes) / 1024 / 1024,
			"daily_size_mb":    float64(snapshot.DailySizeBytes) / 1024 / 1024,
			"active_preset":    snapshot.ActivePreset,
			"recorded_at":      snapshot.CreatedAt,
			"per_table_sizes":  perTableBreakdown,
		}
	}

	// Build response
	response := map[string]interface{}{
		"snapshots": snapshotResponses,
	}
	if trend != nil {
		response["trend"] = trend
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// calculatePerTableBreakdown calculates detailed per-table storage with Target calculations.
func (h *StorageHandler) calculatePerTableBreakdown(snapshot *repositories.StorageSnapshot) map[string]interface{} {
	result := make(map[string]interface{})

	// Get per-table sizes from snapshot
	perTableSizes := snapshot.PerTableSizes
	if perTableSizes == nil {
		return result
	}

	// Group tables by base name
	tableGroups := h.groupTablesByBaseName(perTableSizes)

	// Calculate breakdown for each table group
	for baseName, tables := range tableGroups {
		currentSizeMB := 0.0
		rawSizeMB := 0.0
		oneMinSizeMB := 0.0
		fiveMinSizeMB := 0.0
		hourlySizeMB := 0.0
		dailySizeMB := 0.0

		// Sum up sizes from all table types
		if rawTable, ok := tables["raw"].(map[string]interface{}); ok {
			if sizeMB, ok := rawTable["size_mb"].(float64); ok {
				rawSizeMB = sizeMB
				currentSizeMB += sizeMB
			}
		}
		if oneMinTable, ok := tables["1min"].(map[string]interface{}); ok {
			if sizeMB, ok := oneMinTable["size_mb"].(float64); ok {
				oneMinSizeMB = sizeMB
				currentSizeMB += sizeMB
			}
		}
		if fiveMinTable, ok := tables["5min"].(map[string]interface{}); ok {
			if sizeMB, ok := fiveMinTable["size_mb"].(float64); ok {
				fiveMinSizeMB = sizeMB
				currentSizeMB += sizeMB
			}
		}
		if hourlyTable, ok := tables["hourly"].(map[string]interface{}); ok {
			if sizeMB, ok := hourlyTable["size_mb"].(float64); ok {
				hourlySizeMB = sizeMB
				currentSizeMB += sizeMB
			}
		}
		if dailyTable, ok := tables["daily"].(map[string]interface{}); ok {
			if sizeMB, ok := dailyTable["size_mb"].(float64); ok {
				dailySizeMB = sizeMB
				currentSizeMB += sizeMB
			}
		}

		// Calculate Target: Raw data will be deleted, all aggregates remain
		targetSizeMB := oneMinSizeMB + fiveMinSizeMB + hourlySizeMB + dailySizeMB
		savingsMB := currentSizeMB - targetSizeMB
		savingsPercent := 0.0
		if currentSizeMB > 0 {
			savingsPercent = (savingsMB / currentSizeMB) * 100
		}

		result[baseName] = map[string]interface{}{
			"current_size_mb":  currentSizeMB,
			"raw_size_mb":      rawSizeMB,
			"one_min_size_mb":  oneMinSizeMB,
			"five_min_size_mb": fiveMinSizeMB,
			"hourly_size_mb":   hourlySizeMB,
			"daily_size_mb":    dailySizeMB,
			"target_size_mb":   targetSizeMB,
			"savings_mb":       savingsMB,
			"savings_percent":  savingsPercent,
		}
	}

	return result
}

// groupTablesByBaseName groups raw and aggregate tables by their base name.
func (h *StorageHandler) groupTablesByBaseName(perTableSizes map[string]interface{}) map[string]map[string]interface{} {
	groups := make(map[string]map[string]interface{})

	for tableName, tableData := range perTableSizes {
		baseName := tableName
		tableType := "raw"

		// Detect table type by suffix (check longest suffixes first)
		switch {
		case len(tableName) > 11 && tableName[len(tableName)-11:] == "_timeseries":
			baseName = tableName[:len(tableName)-11]
			tableType = "raw"
		case len(tableName) > 7 && tableName[len(tableName)-7:] == "_hourly":
			baseName = tableName[:len(tableName)-7]
			tableType = "hourly"
		case len(tableName) > 6 && tableName[len(tableName)-6:] == "_daily":
			baseName = tableName[:len(tableName)-6]
			tableType = "daily"
		case len(tableName) > 5 && tableName[len(tableName)-5:] == "_5min":
			baseName = tableName[:len(tableName)-5]
			tableType = "5min"
		case len(tableName) > 5 && tableName[len(tableName)-5:] == "_1min":
			baseName = tableName[:len(tableName)-5]
			tableType = "1min"
		}

		// Initialize group if needed
		if _, ok := groups[baseName]; !ok {
			groups[baseName] = make(map[string]interface{})
		}

		groups[baseName][tableType] = tableData
	}

	return groups
}

// GetSnapshotConfig returns the active snapshot configuration.
//
// GET /api/v1/data-retention/storage/snapshot-config
//
// Response:
//
//	{
//	  "interval_minutes": 60,
//	  "enabled": true,
//	  "updated_at": "2025-10-30T10:30:00Z",
//	  "updated_by": "admin"
//	}
func (h *StorageHandler) GetSnapshotConfig(w http.ResponseWriter, r *http.Request) {
	// Handle CORS preflight
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Get active configuration
	config, err := h.snapshotConfigRepo.GetActive(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Get last snapshot time
	var lastSnapshotAt *time.Time
	var nextSnapshotAt *time.Time

	row := h.db.QueryRowContext(r.Context(),
		"SELECT created_at FROM data_retention_storage_history ORDER BY created_at DESC LIMIT 1")
	var lastSnapshot time.Time
	if err := row.Scan(&lastSnapshot); err == nil {
		lastSnapshotAt = &lastSnapshot
		// Calculate next snapshot time
		if config.Enabled {
			nextSnapshot := lastSnapshot.Add(time.Duration(config.IntervalMinutes) * time.Minute)
			nextSnapshotAt = &nextSnapshot
		}
	} else if err.Error() != "sql: no rows in result set" {
		// Log error for debugging (but don't fail the request)
		// Log unexpected errors but continue
		_ = err // Suppress unused variable warning
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"interval_minutes": config.IntervalMinutes,
		"enabled":          config.Enabled,
		"updated_at":       config.UpdatedAt,
		"updated_by":       config.UpdatedBy,
		"change_reason":    config.ChangeReason,
		"last_snapshot_at": lastSnapshotAt,
		"next_snapshot_at": nextSnapshotAt,
	})
}

// UpdateSnapshotConfig updates the snapshot interval.
//
// PUT /api/v1/data-retention/storage/snapshot-config
//
// Request:
//
//	{
//	  "interval_minutes": 30,
//	  "updated_by": "admin",
//	  "change_reason": "Increase snapshot frequency for testing"
//	}
//
// Response:
//
//	{
//	  "success": true,
//	  "message": "Snapshot interval updated successfully",
//	  "old_interval": 60,
//	  "new_interval": 30
//	}
func (h *StorageHandler) UpdateSnapshotConfig(w http.ResponseWriter, r *http.Request) {
	// Handle CORS preflight
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Parse request body
	var req struct {
		IntervalMinutes int    `json:"interval_minutes"`
		Enabled         *bool  `json:"enabled,omitempty"` // Optional: allow enabling/disabling
		UpdatedBy       string `json:"updated_by"`
		ChangeReason    string `json:"change_reason"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	req.UpdatedBy = actorOr(r, req.UpdatedBy)

	// Get old configuration
	oldConfig, _ := h.snapshotConfigRepo.GetActive(r.Context())
	oldInterval := 0
	oldEnabled := false
	if oldConfig != nil {
		oldInterval = oldConfig.IntervalMinutes
		oldEnabled = oldConfig.Enabled
	}

	// Create new configuration
	newConfig, err := entities.NewSnapshotConfig(
		req.IntervalMinutes,
		req.UpdatedBy,
		req.ChangeReason,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Set enabled state if provided, otherwise keep old state
	if req.Enabled != nil {
		newConfig.Enabled = *req.Enabled
	} else if oldConfig != nil {
		newConfig.Enabled = oldConfig.Enabled
	}

	// Update configuration
	if err := h.snapshotConfigRepo.Update(r.Context(), newConfig); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":       true,
		"message":       "Snapshot configuration updated successfully",
		"old_interval":  oldInterval,
		"new_interval":  newConfig.IntervalMinutes,
		"old_enabled":   oldEnabled,
		"new_enabled":   newConfig.Enabled,
		"change_reason": newConfig.ChangeReason,
	})
}
