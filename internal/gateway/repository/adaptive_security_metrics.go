package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/hoep/privycs/internal/dataretention/application/services"
	"github.com/hoep/privycs/internal/dataretention/domain/repositories"
)

// AdaptiveSecurityMetricsRepository provides adaptive table selection for security metrics queries.
//
// This repository automatically selects the optimal table (raw, 1min, 5min, hourly)
// based on the requested time range and current retention configuration.
type AdaptiveSecurityMetricsRepository struct {
	db            *sql.DB
	tableSelector *services.MetricsTableSelector
}

// NewAdaptiveSecurityMetricsRepository creates a new adaptive repository.
func NewAdaptiveSecurityMetricsRepository(db *sql.DB, retentionConfigRepo repositories.RetentionConfigRepository) *AdaptiveSecurityMetricsRepository {
	return &AdaptiveSecurityMetricsRepository{
		db:            db,
		tableSelector: services.NewMetricsTableSelector(retentionConfigRepo),
	}
}

// SecurityMetricsCommonResult represents aggregated security metrics.
// IMPORTANT: Field names must match frontend expectations from SecurityAnalyticsTab.vue
// Frontend expects: alerts_generated, events_processed_total, events_processed_ok, events_processed_failed, etc.
type SecurityMetricsCommonResult struct {
	Timestamp             time.Time `json:"timestamp"`
	AlertsGenerated       int64     `json:"alerts_generated"`
	ActiveThreats         int64     `json:"active_threats"`
	BlockDecisionsTotal   int64     `json:"block_decisions_total"`
	EventsProcessedTotal  int64     `json:"events_processed_total"`
	EventsProcessedOk     int64     `json:"events_processed_ok"`
	EventsProcessedFailed int64     `json:"events_processed_failed"`
	ProcessingSuccessRate float64   `json:"processing_success_rate"`
	MemoryUsageMb         int64     `json:"memory_usage_mb"`
	CpuUsagePercent       float64   `json:"cpu_usage_percent"`
	CollectionDurationMs  int64     `json:"collection_duration_ms"`
}

// GetSecurityMetricsCommon retrieves common security metrics with adaptive table selection.
//
// ADAPTIVE APPROACH:
// - ALL metrics (alerts_generated, active_threats, events_processed_*, memory, cpu) are available in aggregated tables
// - Automatically selects optimal table (raw, 1min, 5min, hourly) based on time range and retention config
//
// This ensures optimal query performance by using aggregated data when available.
func (r *AdaptiveSecurityMetricsRepository) GetSecurityMetricsCommon(
	ctx context.Context,
	startTime time.Time,
	endTime time.Time,
	agentID *string,
	source *string,
) ([]SecurityMetricsCommonResult, *services.TableSelection, error) {
	// Select optimal table for ban/firewall metrics (these exist in aggregated tables)
	selection, err := r.tableSelector.SelectOptimalTable(ctx, "security_metrics_common", startTime, endTime)
	if err != nil {
		return nil, nil, fmt.Errorf("table selection failed: %w", err)
	}

	if !selection.Available {
		logger.Debug("Table selection: %s - %s", selection.TableName, selection.Reason)
		return []SecurityMetricsCommonResult{}, selection, nil
	}

	logger.Debug("Query from: %s (type: %s)", selection.TableName, selection.TableType)

	var results []SecurityMetricsCommonResult

	if selection.TableType == services.TableTypeRaw {
		// RAW table - query with 'timestamp' column
		results, err = r.queryRawMetrics(ctx, startTime, endTime, agentID, source)
		if err != nil {
			return nil, selection, fmt.Errorf("raw metrics query failed: %w", err)
		}
	} else {
		// AGGREGATED table - query with 'time' column
		results, err = r.queryAggregatedMetrics(ctx, startTime, endTime, agentID, source, selection)
		if err != nil {
			return nil, selection, fmt.Errorf("aggregated metrics query failed: %w", err)
		}
	}

	logger.Debug("Query returned %d rows (table: %s, type: %s)", len(results), selection.TableName, selection.TableType)

	return results, selection, nil
}

// queryRawMetrics queries all metrics from raw tables (all metrics available)
// Returns CUMULATIVE values - frontend will calculate deltas
func (r *AdaptiveSecurityMetricsRepository) queryRawMetrics(
	ctx context.Context,
	startTime time.Time,
	endTime time.Time,
	agentID *string,
	source *string,
) ([]SecurityMetricsCommonResult, error) {
	query := `
		SELECT
			date_trunc('minute', timestamp) as timestamp,
			MAX(alerts_generated) - MIN(alerts_generated) as alerts_generated,
			MAX(active_threats) as active_threats,
			MAX(block_decisions_total) as block_decisions_total,
			MAX(events_processed_total) - MIN(events_processed_total) as events_processed_total,
			MAX(events_processed_ok) - MIN(events_processed_ok) as events_processed_ok,
			MAX(events_processed_failed) - MIN(events_processed_failed) as events_processed_failed,
			AVG(processing_success_rate) as processing_success_rate,
			AVG(memory_usage_mb) as memory_usage_mb,
			AVG(cpu_usage_percent) as cpu_usage_percent,
			AVG(collection_duration_ms) as collection_duration_ms
		FROM security_metrics_common
		WHERE timestamp >= $1 AND timestamp <= $2`

	params := []interface{}{startTime, endTime}
	paramIdx := 3

	if agentID != nil {
		query += fmt.Sprintf(" AND agent_id = $%d", paramIdx)
		params = append(params, *agentID)
		paramIdx++
	}

	if source != nil {
		// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
		query += fmt.Sprintf(" AND source = $%d", paramIdx)
		params = append(params, *source)
	}

	query += " GROUP BY date_trunc('minute', timestamp) ORDER BY timestamp ASC"

	rows, err := r.db.QueryContext(ctx, query, params...)

	if err != nil {
		return nil, fmt.Errorf("query execution failed: %w", err)
	}
	defer rows.Close()

	return r.scanMetricsRows(rows)
}

// queryAggregatedMetrics queries all metrics from aggregated tables (all metrics available)
// Returns CUMULATIVE values - frontend will calculate deltas
func (r *AdaptiveSecurityMetricsRepository) queryAggregatedMetrics(
	ctx context.Context,
	startTime time.Time,
	endTime time.Time,
	agentID *string,
	source *string,
	selection *services.TableSelection,
) ([]SecurityMetricsCommonResult, error) {
	// ALL metrics available in aggregated tables with same field names as raw tables
	// IMPORTANT: Aggregated tables already contain deltas (MAX-MIN per aggregation period)
	// For single-row-per-bucket tables, just select the values directly
	// #nosec G201 -- table name comes from validated TableSelector enum, not user input
	query := fmt.Sprintf(`
		SELECT
			time as timestamp,
			alerts_generated,
			active_threats,
			block_decisions_total,
			events_processed_total,
			events_processed_ok,
			events_processed_failed,
			processing_success_rate,
			memory_usage_mb,
			cpu_usage_percent,
			collection_duration_ms
		FROM %s
		WHERE time >= $1 AND time <= $2`, selection.TableName)

	params := []interface{}{startTime, endTime}
	paramIdx := 3

	if agentID != nil {
		query += fmt.Sprintf(" AND agent_id = $%d", paramIdx)
		params = append(params, *agentID)
		paramIdx++
	}

	if source != nil {
		query += fmt.Sprintf(" AND source = $%d", paramIdx)
		params = append(params, *source)
	}

	query += " ORDER BY time ASC"

	rows, err := r.db.QueryContext(ctx, query, params...)

	if err != nil {
		return nil, fmt.Errorf("query execution failed: %w", err)
	}
	defer rows.Close()

	return r.scanMetricsRows(rows)
}

// scanMetricsRows scans result rows into SecurityMetricsCommonResult structs
func (r *AdaptiveSecurityMetricsRepository) scanMetricsRows(rows *sql.Rows) ([]SecurityMetricsCommonResult, error) {
	var results []SecurityMetricsCommonResult
	for rows.Next() {
		var result SecurityMetricsCommonResult
		var memoryUsageMb sql.NullFloat64
		var cpuUsagePercent sql.NullFloat64
		var processingSuccessRate sql.NullFloat64
		var collectionDurationMs sql.NullFloat64

		err := rows.Scan(
			&result.Timestamp,
			&result.AlertsGenerated,
			&result.ActiveThreats,
			&result.BlockDecisionsTotal,
			&result.EventsProcessedTotal,
			&result.EventsProcessedOk,
			&result.EventsProcessedFailed,
			&processingSuccessRate,
			&memoryUsageMb,
			&cpuUsagePercent,
			&collectionDurationMs,
		)
		if err != nil {
			return nil, fmt.Errorf("row scan failed: %w", err)
		}

		// Convert nullable floats
		if memoryUsageMb.Valid {
			result.MemoryUsageMb = int64(memoryUsageMb.Float64)
		}
		if cpuUsagePercent.Valid {
			result.CpuUsagePercent = cpuUsagePercent.Float64
		}
		if processingSuccessRate.Valid {
			result.ProcessingSuccessRate = processingSuccessRate.Float64
		}
		if collectionDurationMs.Valid {
			result.CollectionDurationMs = int64(collectionDurationMs.Float64)
		}

		results = append(results, result)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	return results, nil
}

// GetTableAvailability returns retention information for security metrics tables.
func (r *AdaptiveSecurityMetricsRepository) GetTableAvailability(ctx context.Context) (map[string]interface{}, error) {
	commonAvailability, err := r.tableSelector.GetTableAvailability(ctx, "security_metrics_common")
	if err != nil {
		return nil, fmt.Errorf("failed to get common metrics availability: %w", err)
	}

	return map[string]interface{}{
		"common": map[string]interface{}{
			"raw":    commonAvailability[services.TableTypeRaw].String(),
			"1min":   commonAvailability[services.TableType1Min].String(),
			"5min":   commonAvailability[services.TableType5Min].String(),
			"hourly": commonAvailability[services.TableTypeHourly].String(),
		},
	}, nil
}
