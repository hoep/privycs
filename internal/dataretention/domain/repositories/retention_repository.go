// Package repositories defines repository interfaces for data retention domain.
//
// COMPLIANCE: CLAUDE.md - Clean Architecture
// - Repositories defined as interfaces in domain layer
// - Implementation details belong to infrastructure layer
// - Dependency rule: Domain does not depend on infrastructure
package repositories

import (
	"context"
	"database/sql"
	"time"

	"github.com/hoep/privycs/internal/dataretention/domain/entities"
)

// RetentionConfigRepository defines the interface for retention configuration persistence.
//
// This repository follows the Repository Pattern from Domain-Driven Design.
// The interface is defined in the domain layer, but implementations are in infrastructure.
//
// COMPLIANCE: CLAUDE.md
// - Interface segregation principle
// - Dependency inversion principle
// - Clean separation of concerns
type RetentionConfigRepository interface {
	// Create creates a new retention configuration.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - config: The retention configuration to create
	//
	// Returns:
	//   - error: Database error or validation error
	Create(ctx context.Context, config *entities.RetentionConfig) error

	// GetActive retrieves the currently active retention configuration.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//
	// Returns:
	//   - *entities.RetentionConfig: Active configuration
	//   - error: Database error or ErrNotFound if no active config
	GetActive(ctx context.Context) (*entities.RetentionConfig, error)

	// GetByID retrieves a retention configuration by ID.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - id: Configuration ID
	//
	// Returns:
	//   - *entities.RetentionConfig: Configuration
	//   - error: Database error or ErrNotFound
	GetByID(ctx context.Context, id int64) (*entities.RetentionConfig, error)

	// GetByPreset retrieves all configurations with a specific preset.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - preset: The preset to filter by
	//
	// Returns:
	//   - []*entities.RetentionConfig: List of configurations
	//   - error: Database error
	GetByPreset(ctx context.Context, preset entities.Preset) ([]*entities.RetentionConfig, error)

	// Update updates an existing retention configuration.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - config: The configuration to update
	//
	// Returns:
	//   - error: Database error or validation error
	Update(ctx context.Context, config *entities.RetentionConfig) error

	// Delete deletes a retention configuration.
	//
	// Note: Active configurations cannot be deleted.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - id: Configuration ID
	//
	// Returns:
	//   - error: Database error or business rule violation
	Delete(ctx context.Context, id int64) error

	// GetHistory retrieves configuration change history.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - limit: Maximum number of records to return
	//
	// Returns:
	//   - []*entities.RetentionConfig: Configuration history
	//   - error: Database error
	GetHistory(ctx context.Context, limit int) ([]*entities.RetentionConfig, error)

	// GetDB returns the underlying database connection.
	// This is used for operations that need direct SQL access.
	//
	// Returns:
	//   - *sql.DB: Database connection
	GetDB() *sql.DB
}

// TableConfigRepository defines the interface for table-specific configuration persistence.
type TableConfigRepository interface {
	// Create creates a new table configuration.
	Create(ctx context.Context, config *entities.TableConfig) error

	// GetByTableName retrieves configuration for a specific table.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - tableName: The table to retrieve configuration for
	//
	// Returns:
	//   - *entities.TableConfig: Table configuration
	//   - error: Database error or ErrNotFound
	GetByTableName(ctx context.Context, tableName entities.TableName) (*entities.TableConfig, error)

	// GetAll retrieves all table configurations.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//
	// Returns:
	//   - []*entities.TableConfig: All table configurations
	//   - error: Database error
	GetAll(ctx context.Context) ([]*entities.TableConfig, error)

	// GetEnabled retrieves all enabled table configurations.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//
	// Returns:
	//   - []*entities.TableConfig: Enabled table configurations
	//   - error: Database error
	GetEnabled(ctx context.Context) ([]*entities.TableConfig, error)

	// Update updates an existing table configuration.
	Update(ctx context.Context, config *entities.TableConfig) error

	// UpdateSize updates the current and estimated size for a table.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - tableName: The table to update
	//   - currentMB: Current size in megabytes
	//   - estimatedMB: Estimated size with retention
	//
	// Returns:
	//   - error: Database error
	UpdateSize(ctx context.Context, tableName entities.TableName, currentMB, estimatedMB int) error

	// Delete deletes a table configuration.
	Delete(ctx context.Context, tableName entities.TableName) error
}

// JobLogRepository defines the interface for job execution log persistence.
type JobLogRepository interface {
	// Create creates a new job log entry.
	Create(ctx context.Context, log *entities.JobLog) error

	// GetByID retrieves a job log by ID.
	GetByID(ctx context.Context, id int64) (*entities.JobLog, error)

	// GetRecent retrieves recent job executions.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - limit: Maximum number of records to return
	//
	// Returns:
	//   - []*entities.JobLog: Recent job logs
	//   - error: Database error
	GetRecent(ctx context.Context, limit int) ([]*entities.JobLog, error)

	// GetByType retrieves job logs by type.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - jobType: Type to filter by
	//   - limit: Maximum number of records
	//
	// Returns:
	//   - []*entities.JobLog: Filtered job logs
	//   - error: Database error
	GetByType(ctx context.Context, jobType entities.JobType, limit int) ([]*entities.JobLog, error)

	// GetByStatus retrieves job logs by status.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - status: Status to filter by
	//   - limit: Maximum number of records
	//
	// Returns:
	//   - []*entities.JobLog: Filtered job logs
	//   - error: Database error
	GetByStatus(ctx context.Context, status entities.JobStatus, limit int) ([]*entities.JobLog, error)

	// GetByTimeRange retrieves job logs within a time range.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - startTime: Start of time range
	//   - endTime: End of time range
	//
	// Returns:
	//   - []*entities.JobLog: Job logs in time range
	//   - error: Database error
	GetByTimeRange(ctx context.Context, startTime, endTime time.Time) ([]*entities.JobLog, error)

	// GetFailedJobs retrieves all failed job executions.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - since: Time threshold (jobs failed since this time)
	//   - limit: Maximum number of records
	//
	// Returns:
	//   - []*entities.JobLog: Failed job logs
	//   - error: Database error
	GetFailedJobs(ctx context.Context, since time.Time, limit int) ([]*entities.JobLog, error)

	// GetRunningJobs retrieves all currently running jobs.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//
	// Returns:
	//   - []*entities.JobLog: Running job logs
	//   - error: Database error
	GetRunningJobs(ctx context.Context) ([]*entities.JobLog, error)

	// Update updates an existing job log.
	//
	// This is typically used to mark a job as completed/failed.
	Update(ctx context.Context, log *entities.JobLog) error

	// GetSuccessRate calculates the success rate for a job type.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - jobType: Type to calculate success rate for
	//   - since: Time threshold (jobs since this time)
	//
	// Returns:
	//   - float64: Success rate as percentage (0-100)
	//   - error: Database error
	GetSuccessRate(ctx context.Context, jobType entities.JobType, since time.Time) (float64, error)
}

// StorageHistoryRepository defines the interface for storage snapshot persistence.
type StorageHistoryRepository interface {
	// Create creates a new storage snapshot.
	Create(ctx context.Context, snapshot *StorageSnapshot) error

	// GetByDate retrieves a storage snapshot for a specific date.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - date: The date to retrieve snapshot for
	//
	// Returns:
	//   - *StorageSnapshot: Storage snapshot
	//   - error: Database error or ErrNotFound
	GetByDate(ctx context.Context, date time.Time) (*StorageSnapshot, error)

	// GetLatest retrieves the most recent storage snapshot.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//
	// Returns:
	//   - *StorageSnapshot: Latest snapshot
	//   - error: Database error or ErrNotFound
	GetLatest(ctx context.Context) (*StorageSnapshot, error)

	// GetTrend retrieves storage snapshots for a date range.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - startDate: Start of date range
	//   - endDate: End of date range
	//
	// Returns:
	//   - []*StorageSnapshot: Storage snapshots in range
	//   - error: Database error
	GetTrend(ctx context.Context, startDate, endDate time.Time) ([]*StorageSnapshot, error)

	// GetLast30Days retrieves storage snapshots for the last 30 days.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//
	// Returns:
	//   - []*StorageSnapshot: Last 30 days of snapshots
	//   - error: Database error
	GetLast30Days(ctx context.Context) ([]*StorageSnapshot, error)
}

// SnapshotConfigRepository defines the interface for snapshot configuration persistence.
//
// This repository manages the configuration for automated storage snapshots.
//
// COMPLIANCE: CLAUDE.md
// - Interface segregation principle
// - Clean separation of concerns
type SnapshotConfigRepository interface {
	// GetActive retrieves the currently active snapshot configuration.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//
	// Returns:
	//   - *entities.SnapshotConfig: Active configuration
	//   - error: Database error or ErrNotFound if no active config
	GetActive(ctx context.Context) (*entities.SnapshotConfig, error)

	// Update updates the snapshot interval.
	//
	// This creates a new configuration and disables the old one.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - config: The new configuration to apply
	//
	// Returns:
	//   - error: Database error or validation error
	Update(ctx context.Context, config *entities.SnapshotConfig) error

	// GetHistory retrieves configuration change history.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - limit: Maximum number of records to return
	//
	// Returns:
	//   - []*entities.SnapshotConfig: Configuration history
	//   - error: Database error
	GetHistory(ctx context.Context, limit int) ([]*entities.SnapshotConfig, error)
}

// StorageSnapshot represents a daily storage size snapshot.
//
// This is a domain entity for storage history tracking.
type StorageSnapshot struct {
	ID               int64                  `json:"id"`
	SnapshotDate     time.Time              `json:"snapshot_date"`
	TotalSizeBytes   int64                  `json:"total_size_bytes"`
	TotalSizeMB      int                    `json:"total_size_mb"`
	RawSizeBytes     int64                  `json:"raw_size_bytes"`
	OneMinSizeBytes  int64                  `json:"one_min_size_bytes"`
	FiveMinSizeBytes int64                  `json:"five_min_size_bytes"`
	HourlySizeBytes  int64                  `json:"hourly_size_bytes"`
	DailySizeBytes   int64                  `json:"daily_size_bytes"`
	PerTableSizes    map[string]interface{} `json:"per_table_sizes"`
	ActivePreset     string                 `json:"active_preset"`
	ActiveConfig     map[string]interface{} `json:"active_config"`
	CreatedAt        time.Time              `json:"created_at"`
}

// GetTierSize returns the size for a specific tier in megabytes.
func (ss *StorageSnapshot) GetTierSize(tier string) int {
	switch tier {
	case "raw":
		return int(ss.RawSizeBytes / 1048576)
	case "1min":
		return int(ss.OneMinSizeBytes / 1048576)
	case "5min":
		return int(ss.FiveMinSizeBytes / 1048576)
	case "hourly":
		return int(ss.HourlySizeBytes / 1048576)
	case "daily":
		return int(ss.DailySizeBytes / 1048576)
	default:
		return 0
	}
}

// CalculateReduction calculates storage reduction compared to another snapshot.
//
// Parameters:
//   - previous: Previous snapshot to compare against
//
// Returns:
//   - savedMB: Storage saved in megabytes
//   - savingsPercent: Savings as percentage
func (ss *StorageSnapshot) CalculateReduction(previous *StorageSnapshot) (savedMB int, savingsPercent float64) {
	if previous == nil || previous.TotalSizeMB == 0 {
		return 0, 0
	}

	savedMB = previous.TotalSizeMB - ss.TotalSizeMB
	savingsPercent = float64(savedMB) / float64(previous.TotalSizeMB) * 100

	return
}
