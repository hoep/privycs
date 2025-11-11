// Package services contains application services for data retention.
package services

import (
	"context"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/dataretention/domain/repositories"
)

// TableType represents the aggregation level of a metrics table.
type TableType string

const (
	TableTypeRaw    TableType = "raw"
	TableType1Min   TableType = "1min"
	TableType5Min   TableType = "5min"
	TableTypeHourly TableType = "hourly"
	TableTypeDaily  TableType = "daily"
)

// TableSelection represents the result of table selection logic.
type TableSelection struct {
	TableName   string    // Full table name (e.g., "security_metrics_common_1min")
	TableType   TableType // Aggregation level
	Granularity string    // Human-readable granularity (e.g., "1 minute")
	Available   bool      // Whether data is available for the requested time range
	Reason      string    // Explanation for selection or unavailability
}

// MetricsTableSelector intelligently selects the optimal metrics table
// based on time range and retention configuration.
type MetricsTableSelector struct {
	retentionConfigRepo repositories.RetentionConfigRepository
}

// NewMetricsTableSelector creates a new table selector service.
func NewMetricsTableSelector(retentionConfigRepo repositories.RetentionConfigRepository) *MetricsTableSelector {
	return &MetricsTableSelector{
		retentionConfigRepo: retentionConfigRepo,
	}
}

// SelectTableForTimeRange selects the optimal table for a given time range.
//
// BUSINESS RULES:
// - If automatic cleanup is disabled, always use raw table
// - If dry_run is enabled, apply retention rules (simulate production)
// - Use highest resolution table that still has data
// - Fallback to lower resolution if higher resolution data was deleted
// - Return unavailable if requested time range is beyond retention
//
// FALLBACK STRATEGY:
// 1. Try raw table (highest resolution)
// 2. Try 1min table if raw data deleted
// 3. Try 5min table if 1min data deleted
// 4. Try hourly table if 5min data deleted
// 5. Return unavailable if all data deleted
func (s *MetricsTableSelector) SelectTableForTimeRange(
	ctx context.Context,
	baseTableName string,
	startTime time.Time,
	endTime time.Time,
) (*TableSelection, error) {
	// Get current retention configuration
	config, err := s.retentionConfigRepo.GetActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get retention config: %w", err)
	}

	// If automatic cleanup disabled, always use raw table
	if !config.CleanupEnabled || config.DryRun {
		return &TableSelection{
			TableName:   baseTableName,
			TableType:   TableTypeRaw,
			Granularity: "raw (unaggregated)",
			Available:   true,
			Reason:      "automatic cleanup disabled - using raw table",
		}, nil
	}

	// Calculate data age
	now := time.Now()
	dataAge := now.Sub(startTime)

	// Try tables in order of resolution: raw → 1min → 5min → hourly → daily
	tables := []struct {
		suffix      string
		tableType   TableType
		granularity string
		retention   time.Duration
	}{
		{"", TableTypeRaw, "raw (unaggregated)", config.GetRetentionDuration("raw")},
		{"_1min", TableType1Min, "1 minute", config.GetRetentionDuration("1min")},
		{"_5min", TableType5Min, "5 minutes", config.GetRetentionDuration("5min")},
		{"_hourly", TableTypeHourly, "hourly", config.GetRetentionDuration("hourly")},
		{"_daily", TableTypeDaily, "daily", config.GetRetentionDuration("daily")},
	}

	// Find the highest resolution table that still has data
	for _, table := range tables {
		if dataAge <= table.retention {
			tableName := baseTableName + table.suffix
			return &TableSelection{
				TableName:   tableName,
				TableType:   table.tableType,
				Granularity: table.granularity,
				Available:   true,
				Reason:      fmt.Sprintf("data age %s within %s retention", formatDuration(dataAge), table.granularity),
			}, nil
		}
	}

	// All data deleted - return unavailable
	return &TableSelection{
		TableName:   baseTableName,
		TableType:   TableTypeRaw,
		Granularity: "unavailable",
		Available:   false,
		Reason:      fmt.Sprintf("data age %s exceeds all retention periods", formatDuration(dataAge)),
	}, nil
}

// SelectOptimalTable selects the optimal table considering both availability and query performance.
//
// Unlike SelectTableForTimeRange which prioritizes highest resolution,
// this method considers query performance and may select a lower resolution
// table for large time ranges to improve query speed.
//
// OPTIMIZATION RULES:
// - For time ranges > 7 days: prefer 5min or hourly tables
// - For time ranges > 24 hours: prefer 1min or 5min tables
// - For time ranges < 24 hours: use highest available resolution
func (s *MetricsTableSelector) SelectOptimalTable(
	ctx context.Context,
	baseTableName string,
	startTime time.Time,
	endTime time.Time,
) (*TableSelection, error) {
	// First check what's available
	selection, err := s.SelectTableForTimeRange(ctx, baseTableName, startTime, endTime)
	if err != nil {
		return nil, err
	}

	if !selection.Available {
		return selection, nil
	}

	// Calculate time range span
	timeRange := endTime.Sub(startTime)

	// Get retention config for fallback logic
	config, err := s.retentionConfigRepo.GetActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get retention config: %w", err)
	}

	// OPTIMIZED FOR CHART READABILITY:
	// - 1H: 1min (~60 datapoints)
	// - 1D: 5min (~288 datapoints)
	// - 1W: hourly (~168 datapoints)
	// - 1M: daily (~30 datapoints)
	// - 1Y: daily (~365 datapoints)

	// For month+ queries (1M, 1Y), use daily aggregation for optimal chart readability
	if timeRange >= 30*24*time.Hour {
		// For 1M/1Y queries, use daily (30-365 datapoints)
		if time.Since(startTime) <= config.GetRetentionDuration("daily") {
			return &TableSelection{
				TableName:   baseTableName + "_daily",
				TableType:   TableTypeDaily,
				Granularity: "daily",
				Available:   true,
				Reason:      fmt.Sprintf("optimized for chart readability with very large time range (%s)", formatDuration(timeRange)),
			}, nil
		}
		// Fall back to hourly if daily not available (will be many datapoints but better than nothing)
		if time.Since(startTime) <= config.GetRetentionDuration("hourly") {
			return &TableSelection{
				TableName:   baseTableName + "_hourly",
				TableType:   TableTypeHourly,
				Granularity: "hourly",
				Available:   true,
				Reason:      fmt.Sprintf("fallback for large time range (%s)", formatDuration(timeRange)),
			}, nil
		}
	} else if timeRange >= 7*24*time.Hour {
		// For 1W queries, use hourly (168 datapoints)
		if time.Since(startTime) <= config.GetRetentionDuration("hourly") {
			return &TableSelection{
				TableName:   baseTableName + "_hourly",
				TableType:   TableTypeHourly,
				Granularity: "hourly",
				Available:   true,
				Reason:      fmt.Sprintf("optimized for weekly time range (%s)", formatDuration(timeRange)),
			}, nil
		}
		// Fall back to 5min if hourly not available
		if time.Since(startTime) <= config.GetRetentionDuration("5min") {
			return &TableSelection{
				TableName:   baseTableName + "_5min",
				TableType:   TableType5Min,
				Granularity: "5 minutes",
				Available:   true,
				Reason:      fmt.Sprintf("fallback for weekly time range (%s)", formatDuration(timeRange)),
			}, nil
		}
	} else if timeRange > 1*time.Hour {
		// For 1D queries (and anything between 1H and 1W), use 5min aggregation
		if time.Since(startTime) <= config.GetRetentionDuration("5min") {
			return &TableSelection{
				TableName:   baseTableName + "_5min",
				TableType:   TableType5Min,
				Granularity: "5 minutes",
				Available:   true,
				Reason:      fmt.Sprintf("optimized for daily time range (%s)", formatDuration(timeRange)),
			}, nil
		}
	}

	// For smaller time ranges or when optimization not applicable,
	// return the highest resolution available (from SelectTableForTimeRange)
	return selection, nil
}

// GetTableAvailability returns availability information for all aggregation tiers.
//
// This is useful for frontend to show which time ranges are available
// and display appropriate warnings to users.
func (s *MetricsTableSelector) GetTableAvailability(
	ctx context.Context,
	baseTableName string,
) (map[TableType]time.Duration, error) {
	config, err := s.retentionConfigRepo.GetActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get retention config: %w", err)
	}

	availability := make(map[TableType]time.Duration)

	if !config.CleanupEnabled {
		// If cleanup disabled, all tiers available indefinitely
		availability[TableTypeRaw] = 365 * 24 * time.Hour    // 1 year (effectively infinite)
		availability[TableType1Min] = 365 * 24 * time.Hour   // 1 year
		availability[TableType5Min] = 365 * 24 * time.Hour   // 1 year
		availability[TableTypeHourly] = 365 * 24 * time.Hour // 1 year
		availability[TableTypeDaily] = 365 * 24 * time.Hour  // 1 year
	} else {
		// Return actual retention periods
		availability[TableTypeRaw] = config.GetRetentionDuration("raw")
		availability[TableType1Min] = config.GetRetentionDuration("1min")
		availability[TableType5Min] = config.GetRetentionDuration("5min")
		availability[TableTypeHourly] = config.GetRetentionDuration("hourly")
		availability[TableTypeDaily] = config.GetRetentionDuration("daily")
	}

	return availability, nil
}

// formatDuration formats a duration in human-readable format.
func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%.0fs", d.Seconds())
	}
	if d < time.Hour {
		return fmt.Sprintf("%.0fm", d.Minutes())
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%.1fh", d.Hours())
	}
	return fmt.Sprintf("%.1fd", d.Hours()/24)
}
