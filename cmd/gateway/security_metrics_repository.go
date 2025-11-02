package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// ============================================================================
// SECURITY METRICS REPOSITORY - Database operations (Gateway-only)
// ============================================================================
//
// This repository handles all database operations for security metrics.
// Only the Gateway writes/reads from database - Agents send via WebSocket.
//
// COMPLIANCE: CLAUDE.md
// - Context timeout handling (30s max)
// - Parameterized queries (NO string concatenation)
// - Comprehensive error handling
// - NO hardcoded values

// SecurityMetricsRepository handles database operations for security metrics
type SecurityMetricsRepository struct {
	getDB func() *sql.DB
}

// NewSecurityMetricsRepository creates a new security metrics repository
func NewSecurityMetricsRepository(getDB func() *sql.DB) *SecurityMetricsRepository {
	return &SecurityMetricsRepository{getDB: getDB}
}

// ============================================================================
// WRITE OPERATIONS - Store metrics (called by Gateway after normalization)
// ============================================================================

// StoreCommonMetrics stores normalized common metrics
func (r *SecurityMetricsRepository) StoreCommonMetrics(
	ctx context.Context,
	metrics *SecurityMetricsCommon,
) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if metrics == nil {
		return fmt.Errorf("metrics cannot be nil")
	}
	if metrics.AgentID == "" {
		return fmt.Errorf("agent_id is required")
	}
	if metrics.Source == "" {
		return fmt.Errorf("source is required")
	}

	query := `
		INSERT INTO security_metrics_common (
			timestamp, agent_id, source,
			alerts_generated, events_processed_total, events_processed_ok,
			events_processed_failed, processing_success_rate,
			memory_usage_mb, cpu_usage_percent,
			active_threats, block_decisions_total, collection_duration_ms
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (timestamp, agent_id, source) DO UPDATE SET
			alerts_generated = EXCLUDED.alerts_generated,
			events_processed_total = EXCLUDED.events_processed_total,
			events_processed_ok = EXCLUDED.events_processed_ok,
			events_processed_failed = EXCLUDED.events_processed_failed,
			processing_success_rate = EXCLUDED.processing_success_rate,
			memory_usage_mb = EXCLUDED.memory_usage_mb,
			cpu_usage_percent = EXCLUDED.cpu_usage_percent,
			active_threats = EXCLUDED.active_threats,
			block_decisions_total = EXCLUDED.block_decisions_total,
			collection_duration_ms = EXCLUDED.collection_duration_ms
	`

	_, err := r.getDB().ExecContext(ctx, query,
		metrics.Timestamp,
		metrics.AgentID,
		metrics.Source,
		metrics.AlertsGenerated,
		metrics.EventsProcessedTotal,
		metrics.EventsProcessedOK,
		metrics.EventsProcessedFailed,
		metrics.ProcessingSuccessRate,
		metrics.MemoryUsageMB,
		metrics.CPUUsagePercent,
		metrics.ActiveThreats,
		metrics.BlockDecisionsTotal,
		metrics.CollectionDurationMS,
	)

	if err != nil {
		return fmt.Errorf("failed to store common metrics for %s/%s: %w",
			metrics.AgentID, metrics.Source, err)
	}

	return nil
}

// StoreSourceSpecificMetrics stores source-specific metrics with full data
func (r *SecurityMetricsRepository) StoreSourceSpecificMetrics(
	ctx context.Context,
	timestamp time.Time,
	agentID string,
	source string,
	metricsData json.RawMessage,
) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if agentID == "" {
		return fmt.Errorf("agent_id is required")
	}
	if source == "" {
		return fmt.Errorf("source is required")
	}
	if len(metricsData) == 0 {
		return fmt.Errorf("metrics_data is required")
	}

	query := `
		INSERT INTO security_metrics_source_specific (
			timestamp, agent_id, source, metrics_data
		) VALUES ($1, $2, $3, $4)
		ON CONFLICT (timestamp, agent_id, source) DO UPDATE SET
			metrics_data = EXCLUDED.metrics_data
	`

	_, err := r.getDB().ExecContext(ctx, query,
		timestamp, agentID, source, metricsData,
	)

	if err != nil {
		return fmt.Errorf("failed to store source-specific metrics for %s/%s: %w",
			agentID, source, err)
	}

	return nil
}

// ============================================================================
// READ OPERATIONS - Query metrics for analytics and dashboards
// ============================================================================

// GetLatestCommonMetrics retrieves the most recent common metrics for an agent
func (r *SecurityMetricsRepository) GetLatestCommonMetrics(
	ctx context.Context,
	agentID string,
	source string,
) (*SecurityMetricsCommon, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if agentID == "" {
		return nil, fmt.Errorf("agent_id is required")
	}

	query := `
		SELECT
			id, timestamp, agent_id, source,
			alerts_generated, events_processed_total, events_processed_ok,
			events_processed_failed, processing_success_rate,
			memory_usage_mb, cpu_usage_percent,
			active_threats, block_decisions_total,
			collection_duration_ms, created_at
		FROM security_metrics_common
		WHERE agent_id = $1
	`
	args := []interface{}{agentID}

	if source != "" {
		query += " AND source = $2"
		args = append(args, source)
	}

	query += " ORDER BY timestamp DESC LIMIT 1"

	metrics := &SecurityMetricsCommon{}
	err := r.getDB().QueryRowContext(ctx, query, args...).Scan(
		&metrics.ID,
		&metrics.Timestamp,
		&metrics.AgentID,
		&metrics.Source,
		&metrics.AlertsGenerated,
		&metrics.EventsProcessedTotal,
		&metrics.EventsProcessedOK,
		&metrics.EventsProcessedFailed,
		&metrics.ProcessingSuccessRate,
		&metrics.MemoryUsageMB,
		&metrics.CPUUsagePercent,
		&metrics.ActiveThreats,
		&metrics.BlockDecisionsTotal,
		&metrics.CollectionDurationMS,
		&metrics.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get latest common metrics for %s: %w", agentID, err)
	}

	return metrics, nil
}

// GetCommonMetricsHistory retrieves common metrics within a time range
func (r *SecurityMetricsRepository) GetCommonMetricsHistory(
	ctx context.Context,
	agentID string,
	source string,
	from time.Time,
	to time.Time,
) ([]SecurityMetricsCommon, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if agentID == "" {
		return nil, fmt.Errorf("agent_id is required")
	}

	query := `
		SELECT
			id, timestamp, agent_id, source,
			alerts_generated, events_processed_total, events_processed_ok,
			events_processed_failed, processing_success_rate,
			memory_usage_mb, cpu_usage_percent,
			active_threats, block_decisions_total,
			collection_duration_ms, created_at
		FROM security_metrics_common
		WHERE agent_id = $1
		  AND timestamp >= $2
		  AND timestamp <= $3
	`
	args := []interface{}{agentID, from, to}

	if source != "" {
		query += " AND source = $4"
		args = append(args, source)
	}

	query += " ORDER BY timestamp ASC"

	rows, err := r.getDB().QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query common metrics history: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	var metrics []SecurityMetricsCommon
	for rows.Next() {
		m := SecurityMetricsCommon{}
		err := rows.Scan(
			&m.ID, &m.Timestamp, &m.AgentID, &m.Source,
			&m.AlertsGenerated, &m.EventsProcessedTotal, &m.EventsProcessedOK,
			&m.EventsProcessedFailed, &m.ProcessingSuccessRate,
			&m.MemoryUsageMB, &m.CPUUsagePercent,
			&m.ActiveThreats, &m.BlockDecisionsTotal,
			&m.CollectionDurationMS, &m.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan common metrics row: %w", err)
		}
		metrics = append(metrics, m)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating common metrics rows: %w", err)
	}

	return metrics, nil
}

// GetSourceSpecificMetrics retrieves source-specific metrics for an agent
func (r *SecurityMetricsRepository) GetSourceSpecificMetrics(
	ctx context.Context,
	agentID string,
	source string,
	from time.Time,
	to time.Time,
) ([]SecurityMetricsSourceSpecific, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if agentID == "" {
		return nil, fmt.Errorf("agent_id is required")
	}
	if source == "" {
		return nil, fmt.Errorf("source is required")
	}

	query := `
		SELECT id, timestamp, agent_id, source, metrics_data, created_at
		FROM security_metrics_source_specific
		WHERE agent_id = $1 AND source = $2
		  AND timestamp >= $3 AND timestamp <= $4
		ORDER BY timestamp ASC
	`

	rows, err := r.getDB().QueryContext(ctx, query, agentID, source, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to query source-specific metrics: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	var metrics []SecurityMetricsSourceSpecific
	for rows.Next() {
		m := SecurityMetricsSourceSpecific{}
		err := rows.Scan(&m.ID, &m.Timestamp, &m.AgentID, &m.Source, &m.MetricsData, &m.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan source-specific metrics row: %w", err)
		}
		metrics = append(metrics, m)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating source-specific metrics rows: %w", err)
	}

	return metrics, nil
}

// ============================================================================
// BAN STATISTICS - Get ban counts from actual ban tables
// ============================================================================

// BanStatistic represents ban count for a time bucket and source
type BanStatistic struct {
	Timestamp time.Time `json:"timestamp"`
	Source    string    `json:"source"` // "crowdsec" or "suricata"
	BanCount  int       `json:"ban_count"`
}

// GetBanStatistics retrieves ban creation statistics from crowdsec_decisions and suricata_auto_bans tables
func (r *SecurityMetricsRepository) GetBanStatistics(
	ctx context.Context,
	agentID string,
	from time.Time,
	to time.Time,
	bucketInterval string, // e.g., "5 minutes", "1 hour", "12 hours", "1 day"
) ([]BanStatistic, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var stats []BanStatistic

	// Query CrowdSec bans (exclude Suricata-triggered bans to avoid double-counting)
	crowdsecQuery := `
		SELECT
			date_trunc($1, created_at) as time_bucket,
			COUNT(*) as ban_count
		FROM crowdsec_decisions
		WHERE agent_id = $2
			AND created_at >= $3
			AND created_at <= $4
			AND origin != 'suricata'
		GROUP BY time_bucket
		ORDER BY time_bucket ASC
	`

	rows, err := r.getDB().QueryContext(ctx, crowdsecQuery, bucketInterval, agentID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to query CrowdSec ban statistics: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var timestamp time.Time
		var count int
		if err := rows.Scan(&timestamp, &count); err != nil {
			return nil, fmt.Errorf("failed to scan CrowdSec ban row: %w", err)
		}
		stats = append(stats, BanStatistic{
			Timestamp: timestamp,
			Source:    "crowdsec",
			BanCount:  count,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating CrowdSec ban rows: %w", err)
	}

	// Query Suricata bans
	suricataQuery := `
		SELECT
			date_trunc($1, ban_timestamp) as time_bucket,
			COUNT(*) as ban_count
		FROM suricata_auto_bans
		WHERE agent_id = $2
			AND ban_timestamp >= $3
			AND ban_timestamp <= $4
		GROUP BY time_bucket
		ORDER BY time_bucket ASC
	`

	rows2, err := r.getDB().QueryContext(ctx, suricataQuery, bucketInterval, agentID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to query Suricata ban statistics: %w", err)
	}
	defer rows2.Close()

	for rows2.Next() {
		var timestamp time.Time
		var count int
		if err := rows2.Scan(&timestamp, &count); err != nil {
			return nil, fmt.Errorf("failed to scan Suricata ban row: %w", err)
		}
		stats = append(stats, BanStatistic{
			Timestamp: timestamp,
			Source:    "suricata",
			BanCount:  count,
		})
	}

	if err := rows2.Err(); err != nil {
		return nil, fmt.Errorf("error iterating Suricata ban rows: %w", err)
	}

	return stats, nil
}

// GetBanReleaseStatistics returns ban expiration/release statistics from actual ban tables
func (r *SecurityMetricsRepository) GetBanReleaseStatistics(
	ctx context.Context,
	agentID string,
	from time.Time,
	to time.Time,
	bucketInterval string, // e.g., "5 minutes", "1 hour", "12 hours", "1 day"
) ([]BanStatistic, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var stats []BanStatistic

	// Query CrowdSec ban releases (exclude Suricata-triggered bans to avoid double-counting)
	// Filter by expires_at field
	crowdsecQuery := `
		SELECT
			date_trunc($1, expires_at) as time_bucket,
			COUNT(*) as ban_count
		FROM crowdsec_decisions
		WHERE agent_id = $2
			AND expires_at >= $3
			AND expires_at <= $4
			AND origin != 'suricata'
			AND expires_at IS NOT NULL
		GROUP BY time_bucket
		ORDER BY time_bucket ASC
	`

	rows, err := r.getDB().QueryContext(ctx, crowdsecQuery, bucketInterval, agentID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to query CrowdSec ban release statistics: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var timestamp time.Time
		var count int
		if err := rows.Scan(&timestamp, &count); err != nil {
			return nil, fmt.Errorf("failed to scan CrowdSec ban release row: %w", err)
		}
		stats = append(stats, BanStatistic{
			Timestamp: timestamp,
			Source:    "crowdsec",
			BanCount:  count,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating CrowdSec ban release rows: %w", err)
	}

	// Query Suricata ban releases
	// Calculate expiry time as ban_timestamp + ban_duration interval
	suricataQuery := `
		SELECT
			date_trunc($1, ban_timestamp + ban_duration::interval) as time_bucket,
			COUNT(*) as ban_count
		FROM suricata_auto_bans
		WHERE agent_id = $2
			AND ban_timestamp + ban_duration::interval >= $3
			AND ban_timestamp + ban_duration::interval <= $4
		GROUP BY time_bucket
		ORDER BY time_bucket ASC
	`

	rows2, err := r.getDB().QueryContext(ctx, suricataQuery, bucketInterval, agentID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to query Suricata ban release statistics: %w", err)
	}
	defer rows2.Close()

	for rows2.Next() {
		var timestamp time.Time
		var count int
		if err := rows2.Scan(&timestamp, &count); err != nil {
			return nil, fmt.Errorf("failed to scan Suricata ban release row: %w", err)
		}
		stats = append(stats, BanStatistic{
			Timestamp: timestamp,
			Source:    "suricata",
			BanCount:  count,
		})
	}

	if err := rows2.Err(); err != nil {
		return nil, fmt.Errorf("error iterating Suricata ban release rows: %w", err)
	}

	return stats, nil
}
