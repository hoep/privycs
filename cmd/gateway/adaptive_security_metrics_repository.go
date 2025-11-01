package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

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
	Timestamp              time.Time `json:"timestamp"`
	AlertsGenerated        int64     `json:"alerts_generated"`
	ActiveThreats          int64     `json:"active_threats"`
	BlockDecisionsTotal    int64     `json:"block_decisions_total"`
	EventsProcessedTotal   int64     `json:"events_processed_total"`
	EventsProcessedOk      int64     `json:"events_processed_ok"`
	EventsProcessedFailed  int64     `json:"events_processed_failed"`
	ProcessingSuccessRate  float64   `json:"processing_success_rate"`
	MemoryUsageMb          int64     `json:"memory_usage_mb"`
	CpuUsagePercent        float64   `json:"cpu_usage_percent"`
	CollectionDurationMs   int64     `json:"collection_duration_ms"`
}

// GetSecurityMetricsCommon retrieves common security metrics with HYBRID adaptive table selection.
//
// HYBRID APPROACH:
// - Ban/Firewall metrics (alerts_generated, active_threats, block_decisions_total) → use adaptive selection (aggregated tables available)
// - Event processing/resource metrics (events_processed_*, memory, cpu) → always use raw tables (only available in raw)
//
// This ensures we only use aggregated tables when they actually contain the requested metrics.
func (r *AdaptiveSecurityMetricsRepository) GetSecurityMetricsCommon(
	ctx context.Context,
	startTime time.Time,
	endTime time.Time,
	agentID *string,
) ([]SecurityMetricsCommonResult, *services.TableSelection, error) {
	// Select optimal table for ban/firewall metrics (these exist in aggregated tables)
	selection, err := r.tableSelector.SelectOptimalTable(ctx, "security_metrics_common", startTime, endTime)
	if err != nil {
		return nil, nil, fmt.Errorf("table selection failed: %w", err)
	}

	if !selection.Available {
		log.Printf("[DEBUG] Table selection: %s - %s", selection.TableName, selection.Reason)
		return []SecurityMetricsCommonResult{}, selection, nil
	}

	log.Printf("[DEBUG] HYBRID APPROACH - Ban metrics from: %s (type: %s), Event metrics from: raw tables", selection.TableName, selection.TableType)

	var results []SecurityMetricsCommonResult

	if selection.TableType == services.TableTypeRaw {
		// RAW tables have ALL metrics - single query
		results, err = r.queryRawMetrics(ctx, startTime, endTime, agentID)
		if err != nil {
			return nil, selection, fmt.Errorf("raw metrics query failed: %w", err)
		}
	} else {
		// AGGREGATED tables - HYBRID approach: combine ban metrics from aggregated + event metrics from raw
		results, err = r.queryHybridMetrics(ctx, startTime, endTime, agentID, selection)
		if err != nil {
			return nil, selection, fmt.Errorf("hybrid metrics query failed: %w", err)
		}
	}

	log.Printf("[DEBUG] Query returned %d rows (table: %s, type: %s)", len(results), selection.TableName, selection.TableType)

	return results, selection, nil
}

// queryRawMetrics queries all metrics from raw tables (all metrics available)
func (r *AdaptiveSecurityMetricsRepository) queryRawMetrics(
	ctx context.Context,
	startTime time.Time,
	endTime time.Time,
	agentID *string,
) ([]SecurityMetricsCommonResult, error) {
	query := `
		SELECT
			date_trunc('minute', timestamp) as timestamp,
			SUM(alerts_generated) as alerts_generated,
			SUM(active_threats) as active_threats,
			SUM(block_decisions_total) as block_decisions_total,
			SUM(events_processed_total) as events_processed_total,
			SUM(events_processed_ok) as events_processed_ok,
			SUM(events_processed_failed) as events_processed_failed,
			AVG(processing_success_rate) as processing_success_rate,
			AVG(memory_usage_mb) as memory_usage_mb,
			AVG(cpu_usage_percent) as cpu_usage_percent,
			AVG(collection_duration_ms) as collection_duration_ms
		FROM security_metrics_common
		WHERE timestamp >= $1 AND timestamp <= $2`

	if agentID != nil {
		query += " AND agent_id = $3"
	}

	query += " GROUP BY timestamp ORDER BY timestamp ASC"

	var rows *sql.Rows
	var err error
	if agentID != nil {
		rows, err = r.db.QueryContext(ctx, query, startTime, endTime, *agentID)
	} else {
		rows, err = r.db.QueryContext(ctx, query, startTime, endTime)
	}

	if err != nil {
		return nil, fmt.Errorf("query execution failed: %w", err)
	}
	defer rows.Close()

	return r.scanMetricsRows(rows)
}

// queryHybridMetrics combines ban metrics from aggregated tables + event metrics from raw tables
func (r *AdaptiveSecurityMetricsRepository) queryHybridMetrics(
	ctx context.Context,
	startTime time.Time,
	endTime time.Time,
	agentID *string,
	selection *services.TableSelection,
) ([]SecurityMetricsCommonResult, error) {
	// Query 1: Ban/firewall metrics from AGGREGATED table
	banQuery := fmt.Sprintf(`
		SELECT
			time as timestamp,
			CAST(SUM(total_bans_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS BIGINT) as alerts_generated,
			CAST(SUM(active_bans_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS BIGINT) as active_threats,
			SUM(blocked_packets_sum) as block_decisions_total
		FROM %s
		WHERE time >= $1 AND time <= $2`, selection.TableName)

	if agentID != nil {
		banQuery += " AND server_id = $3"
	}

	banQuery += " GROUP BY time ORDER BY time ASC"

	// Query 2: Event processing/resource metrics from RAW table
	eventQuery := `
		SELECT
			date_trunc('minute', timestamp) as timestamp,
			SUM(events_processed_total) as events_processed_total,
			SUM(events_processed_ok) as events_processed_ok,
			SUM(events_processed_failed) as events_processed_failed,
			AVG(processing_success_rate) as processing_success_rate,
			AVG(memory_usage_mb) as memory_usage_mb,
			AVG(cpu_usage_percent) as cpu_usage_percent,
			AVG(collection_duration_ms) as collection_duration_ms
		FROM security_metrics_common
		WHERE timestamp >= $1 AND timestamp <= $2`

	if agentID != nil {
		eventQuery += " AND agent_id = $3"
	}

	eventQuery += " GROUP BY timestamp ORDER BY timestamp ASC"

	// Execute both queries
	var banRows, eventRows *sql.Rows
	var err error

	if agentID != nil {
		banRows, err = r.db.QueryContext(ctx, banQuery, startTime, endTime, *agentID)
	} else {
		banRows, err = r.db.QueryContext(ctx, banQuery, startTime, endTime)
	}
	if err != nil {
		return nil, fmt.Errorf("ban metrics query failed: %w", err)
	}
	defer banRows.Close()

	if agentID != nil {
		eventRows, err = r.db.QueryContext(ctx, eventQuery, startTime, endTime, *agentID)
	} else {
		eventRows, err = r.db.QueryContext(ctx, eventQuery, startTime, endTime)
	}
	if err != nil {
		return nil, fmt.Errorf("event metrics query failed: %w", err)
	}
	defer eventRows.Close()

	// Parse ban metrics
	banMetrics := make(map[time.Time]*SecurityMetricsCommonResult)
	for banRows.Next() {
		var timestamp time.Time
		var alertsGenerated, activeThreats, blockDecisions sql.NullInt64

		err := banRows.Scan(&timestamp, &alertsGenerated, &activeThreats, &blockDecisions)
		if err != nil {
			return nil, fmt.Errorf("ban row scan failed: %w", err)
		}

		result := &SecurityMetricsCommonResult{Timestamp: timestamp}
		if alertsGenerated.Valid {
			result.AlertsGenerated = alertsGenerated.Int64
		}
		if activeThreats.Valid {
			result.ActiveThreats = activeThreats.Int64
		}
		if blockDecisions.Valid {
			result.BlockDecisionsTotal = blockDecisions.Int64
		}

		banMetrics[timestamp] = result
	}

	// Parse event metrics and merge with ban metrics
	for eventRows.Next() {
		var timestamp time.Time
		var eventsTotal, eventsOk, eventsFailed sql.NullInt64
		var successRate, memoryMb, cpuPercent, durationMs sql.NullFloat64

		err := eventRows.Scan(&timestamp, &eventsTotal, &eventsOk, &eventsFailed, &successRate, &memoryMb, &cpuPercent, &durationMs)
		if err != nil {
			return nil, fmt.Errorf("event row scan failed: %w", err)
		}

		// Get or create result for this timestamp
		result, exists := banMetrics[timestamp]
		if !exists {
			result = &SecurityMetricsCommonResult{Timestamp: timestamp}
			banMetrics[timestamp] = result
		}

		// Add event metrics
		if eventsTotal.Valid {
			result.EventsProcessedTotal = eventsTotal.Int64
		}
		if eventsOk.Valid {
			result.EventsProcessedOk = eventsOk.Int64
		}
		if eventsFailed.Valid {
			result.EventsProcessedFailed = eventsFailed.Int64
		}
		if successRate.Valid {
			result.ProcessingSuccessRate = successRate.Float64
		}
		if memoryMb.Valid {
			result.MemoryUsageMb = int64(memoryMb.Float64)
		}
		if cpuPercent.Valid {
			result.CpuUsagePercent = cpuPercent.Float64
		}
		if durationMs.Valid {
			result.CollectionDurationMs = int64(durationMs.Float64)
		}
	}

	// Convert map to sorted slice
	var results []SecurityMetricsCommonResult
	for _, result := range banMetrics {
		results = append(results, *result)
	}

	// Sort by timestamp
	// (Simple bubble sort since we expect small datasets)
	for i := 0; i < len(results)-1; i++ {
		for j := i + 1; j < len(results); j++ {
			if results[i].Timestamp.After(results[j].Timestamp) {
				results[i], results[j] = results[j], results[i]
			}
		}
	}

	log.Printf("[DEBUG] Hybrid query merged %d ban datapoints with event metrics", len(results))

	return results, nil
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
