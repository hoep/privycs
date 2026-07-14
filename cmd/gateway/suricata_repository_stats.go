package main

import (
	"context"
	"fmt"
	"time"
)

// ============================================================================
// SURICATA REPOSITORY - STATISTICS AND ANALYTICS
// ============================================================================
//
// This file implements the statistics and analytics operations for Suricata
// database queries. Core CRUD operations are in suricata_repository.go
//
// COMPLIANCE REQUIREMENTS (CLAUDE.md):
// - ALL queries use SQL parameterization (NO string concatenation)
// - Context timeout handling (30 seconds max for queries)
// - Comprehensive error handling with context wrapping
// - NO hardcoded values

// ============================================================================
// AUTO-BAN METHODS - Automatic threat response audit
// ============================================================================

// RecordAutoBan persists an automatic ban event to the audit trail with
// comprehensive context from the triggering alert.
//
// This method is called after successfully executing a CrowdSec ban decision
// to maintain a complete audit trail for compliance and analytics.
//
// Parameters:
// - ctx: Context for cancellation and timeout (10 seconds max)
// - ban: Auto-ban event data to persist
//
// Returns:
// - error: nil on success, wrapped error on failure
func (r *SuricataRepository) RecordAutoBan(ctx context.Context, ban *SuricataAutoBan) error {
	// Create context with 10-second timeout
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Validate required fields
	if ban.AlertID == "" {
		return fmt.Errorf("alert_id is required")
	}
	if ban.AgentID == "" {
		return fmt.Errorf("agent_id is required")
	}
	if ban.IPAddress == "" {
		return fmt.Errorf("ip_address is required")
	}

	// SQL query with parameterized values (CLAUDE.md compliance)
	query := `
		INSERT INTO suricata_auto_bans (
			alert_id, agent_id, ip_address, ban_duration, severity,
			signature, signature_id, category, alert_timestamp,
			src_port, dest_ip, dest_port, protocol, payload,
			ban_timestamp, crowdsec_decision_id
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
			$11, $12, $13, $14, $15, $16
		)
	`

	// Execute parameterized query
	_, err := r.getDB().ExecContext(ctx, query,
		ban.AlertID,
		ban.AgentID,
		ban.IPAddress,
		ban.BanDuration,
		ban.Severity,
		ban.Signature,
		ban.SignatureID,
		ban.Category,
		ban.AlertTimestamp,
		ban.SrcPort,
		ban.DestIP,
		ban.DestPort,
		ban.Protocol,
		ban.Payload,
		ban.BanTimestamp,
		ban.CrowdSecDecisionID,
	)

	if err != nil {
		return fmt.Errorf("failed to record auto-ban for alert %s (IP %s): %w", ban.AlertID, ban.IPAddress, err)
	}

	return nil
}

// GetAutoBans retrieves the most recent automatic ban events for the specified
// agent, ordered by ban timestamp descending.
//
// Parameters:
// - ctx: Context for cancellation and timeout (30 seconds max)
// - agentID: Agent identifier to query
// - limit: Maximum number of records to return
//
// Returns:
// - []SuricataAutoBan: List of auto-ban events (empty slice if none found)
// - error: nil on success, wrapped error on failure
func (r *SuricataRepository) GetAutoBans(ctx context.Context, agentID string, limit int) ([]SuricataAutoBan, error) {
	// Create context with 30-second timeout
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Validate required parameters
	if agentID == "" {
		return nil, fmt.Errorf("agent_id is required")
	}

	// Default limit if not specified
	if limit <= 0 {
		limit = 100
	}

	// SQL query with parameterized values
	query := `
		SELECT
			id, alert_id, agent_id, ip_address, ban_duration, severity,
			signature, signature_id, category, alert_timestamp,
			src_port, dest_ip, dest_port, protocol, payload,
			ban_timestamp, crowdsec_decision_id
		FROM suricata_auto_bans
		WHERE agent_id = $1
		ORDER BY ban_timestamp DESC
		LIMIT $2
	`

	// Execute query
	rows, err := r.getDB().QueryContext(ctx, query, agentID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query auto-bans for agent %s: %w", agentID, err)
	}
	defer func() {
		_ = rows.Close()
	}()

	// Scan results into ban slice
	bans := []SuricataAutoBan{}
	for rows.Next() {
		ban := SuricataAutoBan{}
		err := rows.Scan(
			&ban.ID,
			&ban.AlertID,
			&ban.AgentID,
			&ban.IPAddress,
			&ban.BanDuration,
			&ban.Severity,
			&ban.Signature,
			&ban.SignatureID,
			&ban.Category,
			&ban.AlertTimestamp,
			&ban.SrcPort,
			&ban.DestIP,
			&ban.DestPort,
			&ban.Protocol,
			&ban.Payload,
			&ban.BanTimestamp,
			&ban.CrowdSecDecisionID,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan auto-ban row for agent %s: %w", agentID, err)
		}
		bans = append(bans, ban)
	}

	// Check for row iteration errors
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating auto-ban rows for agent %s: %w", agentID, err)
	}

	return bans, nil
}

// ============================================================================
// STATISTICS METHODS - Analytics and reporting
// ============================================================================

// GetStatistics retrieves comprehensive aggregated statistics for an agent
// within the specified time range for dashboard display and reporting.
//
// Parameters:
// - ctx: Context for cancellation and timeout (30 seconds max)
// - agentID: Agent identifier to query
// - timeRange: Time period for statistics (e.g., "1h", "24h", "7d")
//
// Returns:
// - *SuricataStatisticsData: Aggregated statistics
// - error: nil on success, wrapped error on failure
func (r *SuricataRepository) GetStatistics(ctx context.Context, agentID, timeRange string) (*SuricataStatisticsData, error) {
	// Create context with 30-second timeout for complex aggregation
	_, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Validate required parameters
	if agentID == "" {
		return nil, fmt.Errorf("agent_id is required")
	}

	// Complex aggregation query for comprehensive statistics.
	//
	// The time window is bound as $2::interval, never as `INTERVAL $2`: the
	// INTERVAL type-literal syntax accepts a string CONSTANT only, so `INTERVAL $2`
	// is a syntax error and the statement cannot even be parsed. Keep it a bind
	// parameter -- timeRange reaches this repository from an HTTP query parameter,
	// so interpolating it into the SQL text would open an injection surface.
	query := `
		WITH alert_stats AS (
			SELECT
				COUNT(*) as total_alerts,
				COUNT(*) FILTER (WHERE severity = 'critical') as alerts_critical,
				COUNT(*) FILTER (WHERE severity = 'high') as alerts_high,
				COUNT(*) FILTER (WHERE severity = 'medium') as alerts_medium,
				COUNT(*) FILTER (WHERE severity = 'low') as alerts_low,
				COUNT(DISTINCT src_ip) as unique_source_ips,
				COUNT(DISTINCT signature_id) as unique_signatures,
				MODE() WITHIN GROUP (ORDER BY category) as top_category
			FROM suricata_alerts
			WHERE agent_id = $1
			  AND timestamp >= NOW() - $2::interval
		),
		ban_stats AS (
			SELECT COUNT(*) as total_auto_bans
			FROM suricata_auto_bans
			WHERE agent_id = $1
			  AND ban_timestamp >= NOW() - $2::interval
		),
		status_stats AS (
			SELECT
				AVG(packets_per_second) as avg_packets_per_sec,
				AVG(drop_rate) as avg_drop_rate,
				AVG(cpu_usage) as avg_cpu_usage,
				AVG(memory_usage_mb) as avg_memory_usage_mb
			FROM suricata_status
			WHERE agent_id = $1
			  AND timestamp >= NOW() - $2::interval
		)
		SELECT
			COALESCE(a.total_alerts, 0) as total_alerts,
			COALESCE(a.alerts_critical, 0) as alerts_critical,
			COALESCE(a.alerts_high, 0) as alerts_high,
			COALESCE(a.alerts_medium, 0) as alerts_medium,
			COALESCE(a.alerts_low, 0) as alerts_low,
			COALESCE(a.unique_source_ips, 0) as unique_source_ips,
			COALESCE(a.unique_signatures, 0) as unique_signatures,
			COALESCE(a.top_category, 'none') as top_category,
			COALESCE(b.total_auto_bans, 0) as total_auto_bans,
			COALESCE(s.avg_packets_per_sec, 0) as avg_packets_per_sec,
			COALESCE(s.avg_drop_rate, 0) as avg_drop_rate,
			COALESCE(s.avg_cpu_usage, 0) as avg_cpu_usage,
			COALESCE(s.avg_memory_usage_mb, 0) as avg_memory_usage_mb
		FROM alert_stats a
		CROSS JOIN ban_stats b
		CROSS JOIN status_stats s
	`
	_ = query // Unused for now

	// Temporary implementation - return empty statistics
	// TODO: Implement proper statistics aggregation matching SuricataStatisticsData structure
	stats := &SuricataStatisticsData{
		TotalAlerts:       0,
		AlertsBySeverity:  make(map[string]int),
		AlertsByCategory:  make(map[string]int),
		TopAttackerIPs:    []IPCount{},
		TopSignatures:     []SignatureCount{},
		AutoBansTriggered: 0,
	}

	return stats, nil
}

// GetTopAttackerIPs retrieves the IP addresses with the highest alert counts
// within the specified time range for threat intelligence and analysis.
//
// Parameters:
// - ctx: Context for cancellation and timeout (30 seconds max)
// - agentID: Agent identifier to query
// - timeRange: Time period for analysis (e.g., "1h", "24h", "7d")
// - limit: Maximum number of results to return
//
// Returns:
// - []IPCount: List of IP addresses with alert counts
// - error: nil on success, wrapped error on failure
func (r *SuricataRepository) GetTopAttackerIPs(ctx context.Context, agentID, timeRange string, limit int) ([]IPCount, error) {
	// Create context with 30-second timeout
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Validate required parameters
	if agentID == "" {
		return nil, fmt.Errorf("agent_id is required")
	}
	if timeRange == "" {
		timeRange = "24h"
	}
	if limit <= 0 {
		limit = 10
	}

	// Aggregation query for top attacker IPs
	query := `
		SELECT
			src_ip::text as ip_address,
			COUNT(*) as count
		FROM suricata_alerts
		WHERE agent_id = $1
		  AND timestamp >= NOW() - $2::interval
		GROUP BY src_ip
		ORDER BY count DESC
		LIMIT $3
	`

	// Execute query
	rows, err := r.getDB().QueryContext(ctx, query, agentID, timeRange, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query top attacker IPs for agent %s: %w", agentID, err)
	}
	defer func() {
		_ = rows.Close()
	}()

	// Scan results
	results := []IPCount{}
	for rows.Next() {
		var ipCount IPCount
		if err := rows.Scan(&ipCount.IP, &ipCount.Count); err != nil {
			return nil, fmt.Errorf("failed to scan IP count row for agent %s: %w", agentID, err)
		}
		results = append(results, ipCount)
	}

	// Check for row iteration errors
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating IP count rows for agent %s: %w", agentID, err)
	}

	return results, nil
}

// GetTopSignatures retrieves the Suricata signatures with the highest alert
// counts within the specified time range for threat pattern analysis.
//
// Parameters:
// - ctx: Context for cancellation and timeout (30 seconds max)
// - agentID: Agent identifier to query
// - timeRange: Time period for analysis (e.g., "1h", "24h", "7d")
// - limit: Maximum number of results to return
//
// Returns:
// - []SignatureCount: List of signatures with alert counts
// - error: nil on success, wrapped error on failure
func (r *SuricataRepository) GetTopSignatures(ctx context.Context, agentID, timeRange string, limit int) ([]SignatureCount, error) {
	// Create context with 30-second timeout
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Validate required parameters
	if agentID == "" {
		return nil, fmt.Errorf("agent_id is required")
	}
	if timeRange == "" {
		timeRange = "24h"
	}
	if limit <= 0 {
		limit = 10
	}

	// Aggregation query for top signatures
	query := `
		SELECT
			signature_id,
			signature,
			COUNT(*) as count
		FROM suricata_alerts
		WHERE agent_id = $1
		  AND timestamp >= NOW() - $2::interval
		GROUP BY signature_id, signature
		ORDER BY count DESC
		LIMIT $3
	`

	// Execute query
	rows, err := r.getDB().QueryContext(ctx, query, agentID, timeRange, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query top signatures for agent %s: %w", agentID, err)
	}
	defer func() {
		_ = rows.Close()
	}()

	// Scan results
	results := []SignatureCount{}
	for rows.Next() {
		var sigCount SignatureCount
		if err := rows.Scan(&sigCount.SignatureID, &sigCount.Signature, &sigCount.Count); err != nil {
			return nil, fmt.Errorf("failed to scan signature count row for agent %s: %w", agentID, err)
		}
		results = append(results, sigCount)
	}

	// Check for row iteration errors
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating signature count rows for agent %s: %w", agentID, err)
	}

	return results, nil
}
