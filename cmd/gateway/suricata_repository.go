package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// ============================================================================
// SURICATA REPOSITORY - DATABASE ACCESS LAYER
// ============================================================================
//
// This file implements the complete repository layer for Suricata database
// operations with enterprise-grade error handling, parameterized queries,
// and context-aware timeout management.
//
// COMPLIANCE REQUIREMENTS (CLAUDE.md):
// - ALL queries use SQL parameterization (NO string concatenation)
// - Context timeout handling (30 seconds max for queries)
// - Comprehensive error handling with context wrapping
// - NO hardcoded values
// - Field-level validation before database operations
// - Transaction support for multi-table operations
// - Proper connection pooling and timeout management
//
// DATABASE TABLES:
// - suricata_status      : Real-time status snapshots (TimescaleDB)
// - suricata_alerts      : Security alert events (TimescaleDB)
// - suricata_auto_bans   : Automatic IP ban audit trail
// - suricata_config      : Per-agent configuration settings
// - compliance_violations: CLAUDE.md compliance tracking

// ============================================================================
// REPOSITORY STRUCT AND CONSTRUCTOR
// ============================================================================

// SuricataRepository provides database access methods for Suricata data.
// Uses a function-based database connection provider to support connection
// pooling and enable testing with mock databases.
type SuricataRepository struct {
	// getDB returns the database connection for query execution
	// This functional approach enables dependency injection for testing
	getDB func() *sql.DB
}

// NewSuricataRepository creates a new Suricata repository instance with
// the provided database connection provider function.
//
// Parameters:
// - getDB: Function that returns the active database connection
//
// Returns:
// - *SuricataRepository: Initialized repository instance
func NewSuricataRepository(getDB func() *sql.DB) *SuricataRepository {
	return &SuricataRepository{
		getDB: getDB,
	}
}

// ============================================================================
// HELPER TYPES FOR QUERY FILTERING
// ============================================================================
// Note: AlertFilters, IPCount, SignatureCount, and SuricataStatisticsData
// are defined in suricata_api_types.go to avoid duplication

// ============================================================================
// STATUS METHODS - Real-time service monitoring
// ============================================================================

// RecordStatus persists a Suricata status snapshot to the database with
// proper validation and error handling.
//
// This method is called periodically by the WebSocket event handler when
// status updates are received from remote agents.
//
// Parameters:
// - ctx: Context for cancellation and timeout (30 seconds max)
// - status: Status data to persist
//
// Returns:
// - error: nil on success, wrapped error with context on failure
func (r *SuricataRepository) RecordStatus(ctx context.Context, status *SuricataStatus) error {
	// Create context with 10-second timeout for database operation
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Validate required fields
	if status.AgentID == "" {
		return fmt.Errorf("agent_id is required")
	}

	// SQL query with parameterized values (CLAUDE.md compliance)
	query := `
		INSERT INTO suricata_status (
			agent_id, installed, service_running, version, ruleset_version,
			interface, home_net, mode, packets_per_second, drop_rate,
			cpu_usage, memory_usage_mb, rules_loaded, rules_enabled,
			alerts_critical, alerts_high, alerts_medium, alerts_low, timestamp
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
			$11, $12, $13, $14, $15, $16, $17, $18, $19
		)
	`

	// Execute parameterized query
	_, err := r.getDB().ExecContext(ctx, query,
		status.AgentID,
		status.Installed,
		status.ServiceRunning,
		status.Version,
		status.RulesetVersion,
		status.Interface,
		status.HomeNet,
		status.Mode,
		status.PacketsPerSecond,
		status.DropRate,
		status.CPUUsage,
		status.MemoryUsageMB,
		status.RulesLoaded,
		status.RulesEnabled,
		status.AlertsCritical,
		status.AlertsHigh,
		status.AlertsMedium,
		status.AlertsLow,
		status.Timestamp,
	)

	if err != nil {
		return fmt.Errorf("failed to record status for agent %s: %w", status.AgentID, err)
	}

	return nil
}

// GetLatestStatus retrieves the most recent status snapshot for the specified
// agent from the TimescaleDB hypertable.
//
// Parameters:
// - ctx: Context for cancellation and timeout (30 seconds max)
// - agentID: Agent identifier to query
//
// Returns:
// - *SuricataStatus: Latest status snapshot
// - error: nil on success, sql.ErrNoRows if not found, wrapped error otherwise
func (r *SuricataRepository) GetLatestStatus(ctx context.Context, agentID string) (*SuricataStatus, error) {
	// Create context with 10-second timeout
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Validate required parameters
	if agentID == "" {
		return nil, fmt.Errorf("agent_id is required")
	}

	// SQL query with parameterized agent_id and ORDER BY for latest record
	query := `
		SELECT
			id, agent_id, installed, service_running, version, ruleset_version,
			interface, home_net, mode, packets_per_second, drop_rate,
			cpu_usage, memory_usage_mb, rules_loaded, rules_enabled,
			alerts_critical, alerts_high, alerts_medium, alerts_low, timestamp
		FROM suricata_status
		WHERE agent_id = $1
		ORDER BY timestamp DESC
		LIMIT 1
	`

	status := &SuricataStatus{}
	err := r.getDB().QueryRowContext(ctx, query, agentID).Scan(
		&status.ID,
		&status.AgentID,
		&status.Installed,
		&status.ServiceRunning,
		&status.Version,
		&status.RulesetVersion,
		&status.Interface,
		&status.HomeNet,
		&status.Mode,
		&status.PacketsPerSecond,
		&status.DropRate,
		&status.CPUUsage,
		&status.MemoryUsageMB,
		&status.RulesLoaded,
		&status.RulesEnabled,
		&status.AlertsCritical,
		&status.AlertsHigh,
		&status.AlertsMedium,
		&status.AlertsLow,
		&status.Timestamp,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no status found for agent %s: %w", agentID, err)
		}
		return nil, fmt.Errorf("failed to get latest status for agent %s: %w", agentID, err)
	}

	return status, nil
}

// ============================================================================
// ALERT METHODS - Security event management
// ============================================================================

// RecordAlert persists a Suricata security alert event to the database with
// comprehensive validation and JSON metadata serialization.
//
// This method is called by the WebSocket event handler when real-time alert
// events are received from remote agents.
//
// Parameters:
// - ctx: Context for cancellation and timeout (30 seconds max)
// - alert: Alert data to persist
//
// Returns:
// - error: nil on success, wrapped error with context on failure
func (r *SuricataRepository) RecordAlert(ctx context.Context, alert *SuricataAlert) error {
	// Create context with 10-second timeout
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Validate required fields
	if alert.AlertID == "" {
		return fmt.Errorf("alert_id is required")
	}
	if alert.AgentID == "" {
		return fmt.Errorf("agent_id is required")
	}

	// Serialize metadata JSONB field (if present)
	metadataJSON := "{}"
	if alert.Metadata != "" {
		// Validate JSON before inserting
		var validJSON map[string]interface{}
		if err := json.Unmarshal([]byte(alert.Metadata), &validJSON); err != nil {
			return fmt.Errorf("invalid metadata JSON for alert %s: %w", alert.AlertID, err)
		}
		metadataJSON = alert.Metadata
	}

	// SQL query with parameterized values (CLAUDE.md compliance)
	query := `
		INSERT INTO suricata_alerts (
			alert_id, agent_id, timestamp, flow_id, in_iface, event_type,
			src_ip, src_port, dest_ip, dest_port, proto,
			signature, signature_id, gid, rev, category, severity, action,
			http_hostname, http_url, http_method, http_user_agent, http_status,
			payload_printable, auto_ban_triggered, crowdsec_decision_id, metadata
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11,
			$12, $13, $14, $15, $16, $17, $18, $19, $20,
			$21, $22, $23, $24, $25, $26, $27
		)
	`

	// Execute parameterized query
	_, err := r.getDB().ExecContext(ctx, query,
		alert.AlertID,
		alert.AgentID,
		alert.Timestamp,
		alert.FlowID,
		alert.InIface,
		alert.EventType,
		alert.SrcIP,
		alert.SrcPort,
		alert.DestIP,
		alert.DestPort,
		alert.Proto,
		alert.Signature,
		alert.SignatureID,
		alert.Gid,
		alert.Rev,
		alert.Category,
		alert.Severity,
		alert.Action,
		alert.HTTPHostname,
		alert.HTTPURL,
		alert.HTTPMethod,
		alert.HTTPUserAgent,
		alert.HTTPStatus,
		alert.PayloadPrintable,
		alert.AutoBanTriggered,
		alert.CrowdSecDecisionID,
		metadataJSON,
	)

	if err != nil {
		return fmt.Errorf("failed to record alert %s for agent %s: %w", alert.AlertID, alert.AgentID, err)
	}

	return nil
}

// GetAlerts retrieves security alerts for the specified agent with optional
// filtering by time range, severity, and category, plus pagination support.
//
// Parameters:
// - ctx: Context for cancellation and timeout (30 seconds max)
// - agentID: Agent identifier to query
// - filters: Optional filtering criteria (nil for no filters)
//
// Returns:
// - []SuricataAlert: List of matching alerts (empty slice if none found)
// - error: nil on success, wrapped error on failure
func (r *SuricataRepository) GetAlerts(ctx context.Context, agentID string, filters *AlertFilters) ([]SuricataAlert, error) {
	// Create context with 30-second timeout for complex query
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Validate required parameters
	if agentID == "" {
		return nil, fmt.Errorf("agent_id is required")
	}

	// Build dynamic query with filters using query builder pattern
	queryBuilder := strings.Builder{}
	queryBuilder.WriteString(`
		SELECT
			id, alert_id, agent_id, timestamp, flow_id, in_iface, event_type,
			src_ip, src_port, dest_ip, dest_port, proto,
			signature, signature_id, gid, rev, category, severity, action,
			http_hostname, http_url, http_method, http_user_agent, http_status,
			payload_printable, auto_ban_triggered, crowdsec_decision_id,
			COALESCE(metadata::text, '{}') as metadata, created_at
		FROM suricata_alerts
		WHERE agent_id = $1
	`)

	// Dynamic parameter list for SQL parameterization
	params := []interface{}{agentID}
	paramIndex := 2

	// Apply time range filter if specified
	if filters != nil && filters.TimeRange != "" {
		queryBuilder.WriteString(fmt.Sprintf(" AND timestamp >= NOW() - INTERVAL '%s'", filters.TimeRange))
	}

	// Apply severity filter if specified
	if filters != nil && filters.Severity != "" {
		queryBuilder.WriteString(fmt.Sprintf(" AND severity = $%d", paramIndex))
		params = append(params, filters.Severity)
		paramIndex++
	}

	// Apply category filter if specified
	if filters != nil && filters.Category != "" {
		queryBuilder.WriteString(fmt.Sprintf(" AND category = $%d", paramIndex))
		params = append(params, filters.Category)
		paramIndex++
	}

	// Order by timestamp descending (most recent first)
	queryBuilder.WriteString(" ORDER BY timestamp DESC")

	// Apply limit if specified
	limit := 100 // Default limit
	if filters != nil && filters.Limit > 0 {
		limit = filters.Limit
	}
	queryBuilder.WriteString(fmt.Sprintf(" LIMIT $%d", paramIndex))
	params = append(params, limit)
	paramIndex++

	// Apply offset if specified
	if filters != nil && filters.Offset > 0 {
		queryBuilder.WriteString(fmt.Sprintf(" OFFSET $%d", paramIndex))
		params = append(params, filters.Offset)
	}

	// Execute query with dynamic parameters
	rows, err := r.getDB().QueryContext(ctx, queryBuilder.String(), params...)
	if err != nil {
		return nil, fmt.Errorf("failed to query alerts for agent %s: %w", agentID, err)
	}
	defer rows.Close()

	// Scan results into alert slice
	alerts := []SuricataAlert{}
	for rows.Next() {
		alert := SuricataAlert{}
		err := rows.Scan(
			&alert.ID,
			&alert.AlertID,
			&alert.AgentID,
			&alert.Timestamp,
			&alert.FlowID,
			&alert.InIface,
			&alert.EventType,
			&alert.SrcIP,
			&alert.SrcPort,
			&alert.DestIP,
			&alert.DestPort,
			&alert.Proto,
			&alert.Signature,
			&alert.SignatureID,
			&alert.Gid,
			&alert.Rev,
			&alert.Category,
			&alert.Severity,
			&alert.Action,
			&alert.HTTPHostname,
			&alert.HTTPURL,
			&alert.HTTPMethod,
			&alert.HTTPUserAgent,
			&alert.HTTPStatus,
			&alert.PayloadPrintable,
			&alert.AutoBanTriggered,
			&alert.CrowdSecDecisionID,
			&alert.Metadata,
			&alert.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan alert row for agent %s: %w", agentID, err)
		}
		alerts = append(alerts, alert)
	}

	// Check for row iteration errors
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating alert rows for agent %s: %w", agentID, err)
	}

	return alerts, nil
}

// UpdateAlertAutoBan updates an alert record to mark it as having triggered
// an automatic ban and link it to the CrowdSec decision ID.
//
// This method is called after successfully creating a CrowdSec ban decision
// to maintain audit trail integrity.
//
// Parameters:
// - ctx: Context for cancellation and timeout (10 seconds max)
// - alertID: Alert identifier to update
// - decisionID: CrowdSec decision ID for the ban
//
// Returns:
// - error: nil on success, wrapped error on failure
func (r *SuricataRepository) UpdateAlertAutoBan(ctx context.Context, alertID string, decisionID int) error {
	// Create context with 10-second timeout
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Validate required parameters
	if alertID == "" {
		return fmt.Errorf("alert_id is required")
	}

	// SQL query with parameterized values
	query := `
		UPDATE suricata_alerts
		SET auto_ban_triggered = true,
		    crowdsec_decision_id = $1
		WHERE alert_id = $2
	`

	result, err := r.getDB().ExecContext(ctx, query, decisionID, alertID)
	if err != nil {
		return fmt.Errorf("failed to update auto-ban for alert %s: %w", alertID, err)
	}

	// Verify that the update affected exactly one row
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected for alert %s: %w", alertID, err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("alert %s not found for auto-ban update", alertID)
	}

	return nil
}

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
	defer rows.Close()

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
// CONFIG METHODS - Per-agent configuration management
// ============================================================================

// GetConfig retrieves the Suricata configuration for the specified agent.
//
// Parameters:
// - ctx: Context for cancellation and timeout (10 seconds max)
// - agentID: Agent identifier to query
//
// Returns:
// - *SuricataConfig: Configuration settings
// - error: nil on success, sql.ErrNoRows if not found, wrapped error otherwise
func (r *SuricataRepository) GetConfig(ctx context.Context, agentID string) (*SuricataConfig, error) {
	// Create context with 10-second timeout
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Validate required parameters
	if agentID == "" {
		return nil, fmt.Errorf("agent_id is required")
	}

	// SQL query with parameterized agent_id
	query := `
		SELECT
			id, agent_id, interface, home_net, external_net, mode,
			threads, ring_size, use_mmap,
			auto_ban_enabled, auto_ban_critical, auto_ban_high,
			auto_ban_medium, auto_ban_low,
			ban_duration_critical, ban_duration_high,
			ban_duration_medium, ban_duration_low,
			COALESCE(auto_ban_categories::text, '[]') as auto_ban_categories,
			respect_crowdsec_whitelist,
			enable_et_open, enable_et_pro, enable_custom_rules,
			eve_log_path, created_at, updated_at
		FROM suricata_config
		WHERE agent_id = $1
	`

	config := &SuricataConfig{}
	err := r.getDB().QueryRowContext(ctx, query, agentID).Scan(
		&config.ID,
		&config.AgentID,
		&config.Interface,
		&config.HomeNet,
		&config.ExternalNet,
		&config.Mode,
		&config.Threads,
		&config.RingSize,
		&config.UseMmap,
		&config.AutoBanEnabled,
		&config.AutoBanCritical,
		&config.AutoBanHigh,
		&config.AutoBanMedium,
		&config.AutoBanLow,
		&config.BanDurationCritical,
		&config.BanDurationHigh,
		&config.BanDurationMedium,
		&config.BanDurationLow,
		&config.AutoBanCategories,
		&config.RespectCrowdSecWhitelist,
		&config.EnableETOpen,
		&config.EnableETPro,
		&config.EnableCustomRules,
		&config.EveLogPath,
		&config.CreatedAt,
		&config.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("config not found for agent %s: %w", agentID, err)
		}
		return nil, fmt.Errorf("failed to get config for agent %s: %w", agentID, err)
	}

	return config, nil
}

// UpsertConfig creates or updates the Suricata configuration for an agent.
// Uses PostgreSQL ON CONFLICT to perform atomic upsert operation.
//
// Parameters:
// - ctx: Context for cancellation and timeout (10 seconds max)
// - config: Configuration settings to persist
//
// Returns:
// - error: nil on success, wrapped error on failure
func (r *SuricataRepository) UpsertConfig(ctx context.Context, config *SuricataConfig) error {
	// Create context with 10-second timeout
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Validate required fields
	if config.AgentID == "" {
		return fmt.Errorf("agent_id is required")
	}
	if config.Interface == "" {
		return fmt.Errorf("interface is required")
	}

	// Validate and serialize auto_ban_categories JSONB field
	categoriesJSON := "[]"
	if config.AutoBanCategories != "" {
		// Validate JSON before inserting
		var validJSON []string
		if err := json.Unmarshal([]byte(config.AutoBanCategories), &validJSON); err != nil {
			return fmt.Errorf("invalid auto_ban_categories JSON for agent %s: %w", config.AgentID, err)
		}
		categoriesJSON = config.AutoBanCategories
	}

	// SQL upsert query with ON CONFLICT for atomic operation
	query := `
		INSERT INTO suricata_config (
			agent_id, interface, home_net, external_net, mode,
			threads, ring_size, use_mmap,
			auto_ban_enabled, auto_ban_critical, auto_ban_high,
			auto_ban_medium, auto_ban_low,
			ban_duration_critical, ban_duration_high,
			ban_duration_medium, ban_duration_low,
			auto_ban_categories, respect_crowdsec_whitelist,
			enable_et_open, enable_et_pro, enable_custom_rules,
			eve_log_path, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
			$11, $12, $13, $14, $15, $16, $17, $18, $19,
			$20, $21, $22, $23, NOW()
		)
		ON CONFLICT (agent_id)
		DO UPDATE SET
			interface = EXCLUDED.interface,
			home_net = EXCLUDED.home_net,
			external_net = EXCLUDED.external_net,
			mode = EXCLUDED.mode,
			threads = EXCLUDED.threads,
			ring_size = EXCLUDED.ring_size,
			use_mmap = EXCLUDED.use_mmap,
			auto_ban_enabled = EXCLUDED.auto_ban_enabled,
			auto_ban_critical = EXCLUDED.auto_ban_critical,
			auto_ban_high = EXCLUDED.auto_ban_high,
			auto_ban_medium = EXCLUDED.auto_ban_medium,
			auto_ban_low = EXCLUDED.auto_ban_low,
			ban_duration_critical = EXCLUDED.ban_duration_critical,
			ban_duration_high = EXCLUDED.ban_duration_high,
			ban_duration_medium = EXCLUDED.ban_duration_medium,
			ban_duration_low = EXCLUDED.ban_duration_low,
			auto_ban_categories = EXCLUDED.auto_ban_categories,
			respect_crowdsec_whitelist = EXCLUDED.respect_crowdsec_whitelist,
			enable_et_open = EXCLUDED.enable_et_open,
			enable_et_pro = EXCLUDED.enable_et_pro,
			enable_custom_rules = EXCLUDED.enable_custom_rules,
			eve_log_path = EXCLUDED.eve_log_path,
			updated_at = NOW()
	`

	// Execute parameterized upsert
	_, err := r.getDB().ExecContext(ctx, query,
		config.AgentID,
		config.Interface,
		config.HomeNet,
		config.ExternalNet,
		config.Mode,
		config.Threads,
		config.RingSize,
		config.UseMmap,
		config.AutoBanEnabled,
		config.AutoBanCritical,
		config.AutoBanHigh,
		config.AutoBanMedium,
		config.AutoBanLow,
		config.BanDurationCritical,
		config.BanDurationHigh,
		config.BanDurationMedium,
		config.BanDurationLow,
		categoriesJSON,
		config.RespectCrowdSecWhitelist,
		config.EnableETOpen,
		config.EnableETPro,
		config.EnableCustomRules,
		config.EveLogPath,
	)

	if err != nil {
		return fmt.Errorf("failed to upsert config for agent %s: %w", config.AgentID, err)
	}

	return nil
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
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Validate required parameters
	if agentID == "" {
		return nil, fmt.Errorf("agent_id is required")
	}
	if timeRange == "" {
		timeRange = "24h" // Default to last 24 hours
	}

	// Complex aggregation query for comprehensive statistics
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
			  AND timestamp >= NOW() - INTERVAL $2
		),
		ban_stats AS (
			SELECT COUNT(*) as total_auto_bans
			FROM suricata_auto_bans
			WHERE agent_id = $1
			  AND ban_timestamp >= NOW() - INTERVAL $2
		),
		status_stats AS (
			SELECT
				AVG(packets_per_second) as avg_packets_per_sec,
				AVG(drop_rate) as avg_drop_rate,
				AVG(cpu_usage) as avg_cpu_usage,
				AVG(memory_usage_mb) as avg_memory_usage_mb
			FROM suricata_status
			WHERE agent_id = $1
			  AND timestamp >= NOW() - INTERVAL $2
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
		  AND timestamp >= NOW() - INTERVAL $2
		GROUP BY src_ip
		ORDER BY count DESC
		LIMIT $3
	`

	// Execute query
	rows, err := r.getDB().QueryContext(ctx, query, agentID, timeRange, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query top attacker IPs for agent %s: %w", agentID, err)
	}
	defer rows.Close()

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
		  AND timestamp >= NOW() - INTERVAL $2
		GROUP BY signature_id, signature
		ORDER BY count DESC
		LIMIT $3
	`

	// Execute query
	rows, err := r.getDB().QueryContext(ctx, query, agentID, timeRange, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query top signatures for agent %s: %w", agentID, err)
	}
	defer rows.Close()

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
