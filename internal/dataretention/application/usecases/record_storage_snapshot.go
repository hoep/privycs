// Package usecases contains application business logic.
package usecases

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/dataretention/domain/repositories"
)

// RecordStorageSnapshotUseCase records current storage usage snapshot.
//
// SAFETY: READ-ONLY operation - no data deletion
// - Queries table sizes from PostgreSQL
// - Saves snapshot to storage history
// - Used for trend analysis and monitoring
type RecordStorageSnapshotUseCase struct {
	storageHistoryRepo repositories.StorageHistoryRepository
	retentionRepo      repositories.RetentionConfigRepository
	db                 *sql.DB
}

// NewRecordStorageSnapshotUseCase creates a new use case.
func NewRecordStorageSnapshotUseCase(
	storageHistoryRepo repositories.StorageHistoryRepository,
	retentionRepo repositories.RetentionConfigRepository,
	db *sql.DB,
) *RecordStorageSnapshotUseCase {
	return &RecordStorageSnapshotUseCase{
		storageHistoryRepo: storageHistoryRepo,
		retentionRepo:      retentionRepo,
		db:                 db,
	}
}

// GetDB returns the database connection for repository operations.
func (uc *RecordStorageSnapshotUseCase) GetDB() *sql.DB {
	return uc.db
}

// RecordStorageSnapshotOutput represents snapshot result.
type RecordStorageSnapshotOutput struct {
	SnapshotID       int                    `json:"snapshot_id"`
	SnapshotDate     string                 `json:"snapshot_date"`
	TotalSizeMB      float64                `json:"total_size_mb"`
	RawSizeMB        float64                `json:"raw_size_mb"`
	OneMinSizeMB     float64                `json:"one_min_size_mb"`
	FiveMinSizeMB    float64                `json:"five_min_size_mb"`
	HourlySizeMB     float64                `json:"hourly_size_mb"`
	DailySizeMB      float64                `json:"daily_size_mb"`
	PerTableSizes    map[string]interface{} `json:"per_table_sizes"`
	ActivePreset     string                 `json:"active_preset"`
	RecordedAt       time.Time              `json:"recorded_at"`
	TablesQueried    []string               `json:"tables_queried"`
}

// Execute records a storage snapshot.
func (uc *RecordStorageSnapshotUseCase) Execute(ctx context.Context) (*RecordStorageSnapshotOutput, error) {
	// Get active retention config
	activeConfig, err := uc.retentionRepo.GetActive(ctx)
	if err != nil {
		// If no config, use empty preset
		activeConfig = nil
	}

	// Query table sizes from PostgreSQL
	tableSizes, err := uc.queryTableSizes(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to query table sizes: %w", err)
	}

	// Calculate totals across all tracked tables - DYNAMIC
	var totalBytes int64
	var rawBytes, oneMinBytes, fiveMinBytes, hourlyBytes, dailyBytes int64

	tablesQueried := make([]string, 0, len(tableSizes))

	// Dynamically classify tables by suffix
	for tableName, sizeBytes := range tableSizes {
		tablesQueried = append(tablesQueried, tableName)
		totalBytes += sizeBytes

		// Classify by suffix (check longer suffixes first)
		if len(tableName) > 7 && tableName[len(tableName)-7:] == "_hourly" {
			hourlyBytes += sizeBytes
		} else if len(tableName) > 6 && tableName[len(tableName)-6:] == "_daily" {
			dailyBytes += sizeBytes
		} else if len(tableName) > 5 && tableName[len(tableName)-5:] == "_5min" {
			fiveMinBytes += sizeBytes
		} else if len(tableName) > 5 && tableName[len(tableName)-5:] == "_1min" {
			oneMinBytes += sizeBytes
		} else {
			// No suffix = raw data (includes _timeseries suffix)
			rawBytes += sizeBytes
		}
	}

	// Create snapshot
	now := time.Now()
	snapshot := &repositories.StorageSnapshot{
		SnapshotDate:      now.Truncate(24 * time.Hour), // Truncate to date
		TotalSizeBytes:    totalBytes,
		RawSizeBytes:      rawBytes,
		OneMinSizeBytes:   oneMinBytes,
		FiveMinSizeBytes:  fiveMinBytes,
		HourlySizeBytes:   hourlyBytes,
		DailySizeBytes:    dailyBytes,
		PerTableSizes:     uc.formatPerTableSizes(tableSizes),
		ActivePreset:      uc.getActivePreset(activeConfig),
		ActiveConfig:      uc.formatActiveConfig(activeConfig),
	}

	// Save to database
	if err := uc.storageHistoryRepo.Create(ctx, snapshot); err != nil {
		return nil, fmt.Errorf("failed to save snapshot: %w", err)
	}

	// Build output
	return &RecordStorageSnapshotOutput{
		SnapshotID:       int(snapshot.ID),
		SnapshotDate:     snapshot.SnapshotDate.Format("2006-01-02"),
		TotalSizeMB:      float64(totalBytes) / 1024 / 1024,
		RawSizeMB:        float64(rawBytes) / 1024 / 1024,
		OneMinSizeMB:     float64(oneMinBytes) / 1024 / 1024,
		FiveMinSizeMB:    float64(fiveMinBytes) / 1024 / 1024,
		HourlySizeMB:     float64(hourlyBytes) / 1024 / 1024,
		DailySizeMB:      float64(dailyBytes) / 1024 / 1024,
		PerTableSizes:    snapshot.PerTableSizes,
		ActivePreset:     snapshot.ActivePreset,
		RecordedAt:       snapshot.CreatedAt,
		TablesQueried:    tablesQueried, // Dynamically collected table names
	}, nil
}

// queryTableSizes queries actual table sizes from PostgreSQL - DYNAMIC.
func (uc *RecordStorageSnapshotUseCase) queryTableSizes(ctx context.Context) (map[string]int64, error) {
	query := `
		SELECT
			tablename AS table_name,
			pg_total_relation_size('public.' || tablename) AS size_bytes
		FROM pg_tables
		WHERE schemaname = 'public'
		AND (
			tablename LIKE '%metrics%'
			OR tablename LIKE '%traffic%'
			OR tablename LIKE '%latency%'
		)
		AND tablename NOT LIKE '%\_old' ESCAPE '\'
		AND tablename NOT LIKE '%\_backup' ESCAPE '\'
		ORDER BY tablename
	`

	rows, err := uc.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sizes := make(map[string]int64)

	for rows.Next() {
		var tableName string
		var sizeBytes int64

		if err := rows.Scan(&tableName, &sizeBytes); err != nil {
			return nil, err
		}

		sizes[tableName] = sizeBytes
	}

	return sizes, rows.Err()
}

// formatPerTableSizes formats table sizes for JSON storage.
func (uc *RecordStorageSnapshotUseCase) formatPerTableSizes(sizes map[string]int64) map[string]interface{} {
	result := make(map[string]interface{})

	for table, sizeBytes := range sizes {
		result[table] = map[string]interface{}{
			"size_bytes": sizeBytes,
			"size_mb":    float64(sizeBytes) / 1024 / 1024,
		}
	}

	return result
}

// getActivePreset returns active preset name or empty string.
func (uc *RecordStorageSnapshotUseCase) getActivePreset(config interface{}) string {
	if config == nil {
		return ""
	}
	// Type assertion would go here if config is typed
	return ""
}

// formatActiveConfig formats config for JSON storage.
func (uc *RecordStorageSnapshotUseCase) formatActiveConfig(config interface{}) map[string]interface{} {
	if config == nil {
		return map[string]interface{}{}
	}
	// Format config as needed
	return map[string]interface{}{}
}
