package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// SURICATA REPOSITORY - DATABASE ACCESS LAYER (CORE CRUD)
// ============================================================================
//
// Core CRUD operations for Suricata database access.
// Statistics: suricata_repository_stats.go
//
// COMPLIANCE (CLAUDE.md): SQL parameterization, context timeouts, no hardcoded values

// SuricataRepository provides database access for Suricata data
type SuricataRepository struct {
	getDB func() *sql.DB // DB connection provider for pooling/testing
}

// NewSuricataRepository creates repository with DB connection provider
func NewSuricataRepository(getDB func() *sql.DB) *SuricataRepository {
	return &SuricataRepository{getDB: getDB}
}

// ============================================================================
// STATUS METHODS
// ============================================================================

// RecordStatus persists Suricata status snapshot to database
// Called by WebSocket handler on agent status updates
func (r *SuricataRepository) RecordStatus(ctx context.Context, status *SuricataStatus) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if status.AgentID == "" {
		return fmt.Errorf("agent_id is required")
	}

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

	_, err := r.getDB().ExecContext(ctx, query,
		status.AgentID, status.Installed, status.ServiceRunning, status.Version, status.RulesetVersion,
		status.Interface, status.HomeNet, status.Mode, status.PacketsPerSecond, status.DropRate,
		status.CPUUsage, status.MemoryUsageMB, status.RulesLoaded, status.RulesEnabled,
		status.AlertsCritical, status.AlertsHigh, status.AlertsMedium, status.AlertsLow, status.Timestamp,
	)

	if err != nil {
		return fmt.Errorf("failed to record status for agent %s: %w", status.AgentID, err)
	}
	return nil
}

// GetLatestStatus retrieves most recent status for agent
func (r *SuricataRepository) GetLatestStatus(ctx context.Context, agentID string) (*SuricataStatus, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if agentID == "" {
		return nil, fmt.Errorf("agent_id is required")
	}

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
		&status.ID, &status.AgentID, &status.Installed, &status.ServiceRunning, &status.Version, &status.RulesetVersion,
		&status.Interface, &status.HomeNet, &status.Mode, &status.PacketsPerSecond, &status.DropRate,
		&status.CPUUsage, &status.MemoryUsageMB, &status.RulesLoaded, &status.RulesEnabled,
		&status.AlertsCritical, &status.AlertsHigh, &status.AlertsMedium, &status.AlertsLow, &status.Timestamp,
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
// ALERT METHODS
// ============================================================================

// RecordAlert persists Suricata security alert to database
// Called by WebSocket handler on agent alert events
// Automatically classifies alert using unified threat taxonomy
func (r *SuricataRepository) RecordAlert(ctx context.Context, alert *SuricataAlert) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if alert.AlertID == "" {
		return fmt.Errorf("alert_id is required")
	}
	if alert.AgentID == "" {
		return fmt.Errorf("agent_id is required")
	}

	// Validate metadata JSON
	metadataJSON := "{}"
	if alert.Metadata != "" {
		var validJSON map[string]interface{}
		if err := json.Unmarshal([]byte(alert.Metadata), &validJSON); err != nil {
			return fmt.Errorf("invalid metadata JSON for alert %s: %w", alert.AlertID, err)
		}
		safe, err := pgSafeJSON(alert.Metadata)
		if err != nil {
			return fmt.Errorf("invalid metadata JSON for alert %s: %w", alert.AlertID, err)
		}
		metadataJSON = safe
	}
	sanitizeAlertText(alert)

	// Classify alert using unified threat taxonomy
	var threatDomain, threatCategoryID, threatCategoryName, threatSubcategoryID, threatSubcategoryName, threatSeverity, mitreTacticID sql.NullString
	var threatPriority sql.NullInt64
	var classificationConfidence sql.NullFloat64
	var classifiedAt sql.NullTime

	if alert.Category != "" {
		taxonomyRepo := NewTaxonomyRepository(r.getDB)
		mapping, err := taxonomyRepo.ClassifySuricataAlert(ctx, alert.Category)
		if err == nil && mapping != nil {
			threatDomain = sql.NullString{String: mapping.ThreatDomain, Valid: true}
			threatCategoryID = sql.NullString{String: mapping.CategoryID, Valid: true}
			threatCategoryName = sql.NullString{String: mapping.CategoryName, Valid: true}
			threatSubcategoryID = sql.NullString{String: mapping.SubcategoryID, Valid: mapping.SubcategoryID != ""}
			threatSubcategoryName = sql.NullString{String: mapping.SubcategoryName, Valid: mapping.SubcategoryName != ""}
			threatSeverity = sql.NullString{String: mapping.Severity, Valid: true}
			threatPriority = sql.NullInt64{Int64: int64(mapping.Priority), Valid: true}
			mitreTacticID = sql.NullString{String: mapping.MitreTacticID, Valid: mapping.MitreTacticID != ""}
			classificationConfidence = sql.NullFloat64{Float64: mapping.Confidence, Valid: true}
			classifiedAt = sql.NullTime{Time: time.Now(), Valid: true}
		}
	}

	query := `
		INSERT INTO suricata_alerts (
			alert_id, agent_id, timestamp, flow_id, in_iface, event_type,
			src_ip, src_port, dest_ip, dest_port, proto,
			signature, signature_id, gid, rev, category, severity, action,
			http_hostname, http_url, http_method, http_user_agent, http_status,
			payload_printable, auto_ban_triggered, crowdsec_decision_id, metadata,
			threat_domain, threat_category_id, threat_category_name, threat_subcategory_id, threat_subcategory_name,
			threat_severity, threat_priority, mitre_tactic_id, classification_confidence, classified_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11,
			$12, $13, $14, $15, $16, $17, $18, $19, $20,
			$21, $22, $23, $24, $25, $26, $27, $28, $29,
			$30, $31, $32, $33, $34, $35, $36, $37
		) ON CONFLICT (alert_id) DO NOTHING
	`

	_, err := r.getDB().ExecContext(ctx, query,
		alert.AlertID, alert.AgentID, alert.Timestamp, alert.FlowID, alert.InIface, alert.EventType,
		alert.SrcIP, alert.SrcPort, alert.DestIP, alert.DestPort, alert.Proto,
		alert.Signature, alert.SignatureID, alert.Gid, alert.Rev, alert.Category, alert.Severity, alert.Action,
		alert.HTTPHostname, alert.HTTPURL, alert.HTTPMethod, alert.HTTPUserAgent, alert.HTTPStatus,
		alert.PayloadPrintable, alert.AutoBanTriggered, alert.CrowdSecDecisionID, metadataJSON,
		threatDomain, threatCategoryID, threatCategoryName, threatSubcategoryID, threatSubcategoryName,
		threatSeverity, threatPriority, mitreTacticID, classificationConfidence, classifiedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to record alert %s for agent %s: %w", alert.AlertID, alert.AgentID, err)
	}
	return nil
}

// suricataTimeRangeInterval maps a time-range token onto the PostgreSQL interval
// literal used in the WHERE clause, and reports whether a time bound applies.
//
// The literal is chosen here instead of interpolating the caller's string into
// the SQL, so the query text cannot depend on what arrived over HTTP. That also
// makes the token set additive: a new range is a case here, and a token nobody
// mapped can no longer reach the database as invalid interval syntax.
//
// ok=false means "no time bound" and the caller omits the clause -- that covers
// both the empty string (no filter requested) and "all" (explicitly unbounded).
func suricataTimeRangeInterval(timeRange string) (string, bool) {
	// The literals are the tokens themselves where PostgreSQL already accepts
	// them, so the emitted SQL is byte-identical to what these queries produced
	// before the mapping was introduced.
	switch timeRange {
	case "1h", "24h", "7d", "30d", "1y":
		return timeRange, true
	case "", "all":
		return "", false
	default:
		// Handlers validate before reaching the repository, so this is a wiring
		// mistake rather than user input. Returning everything unbounded is the
		// safe direction, but it must not pass silently.
		logger.Warning("[Suricata] Unmapped time range %q -- querying without a time bound", timeRange)
		return "", false
	}
}

// GetAlerts retrieves alerts with filtering (time, severity, category) and pagination
func (r *SuricataRepository) GetAlerts(ctx context.Context, agentID string, filters *AlertFilters) ([]SuricataAlert, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if agentID == "" {
		return nil, fmt.Errorf("agent_id is required")
	}

	logger.Trace("GetAlerts called: agentID=%s, filters=%+v", agentID, filters)

	// Build dynamic query with filters
	queryBuilder := strings.Builder{}
	queryBuilder.WriteString(`
		SELECT
			id, alert_id, agent_id, timestamp, flow_id, in_iface, event_type,
			src_ip, src_port, dest_ip, dest_port, proto,
			signature, signature_id, gid, rev, category, severity, action,
			http_hostname, http_url, http_method, http_user_agent, http_status,
			payload_printable, auto_ban_triggered, crowdsec_decision_id,
			COALESCE(metadata::text, '{}') as metadata, created_at,
			threat_domain, threat_category_id, threat_category_name, threat_subcategory_id, threat_subcategory_name,
			threat_severity, threat_priority, mitre_tactic_id, classification_confidence, classified_at
		FROM suricata_alerts
		WHERE agent_id = $1
	`)

	params := []interface{}{agentID}
	paramIndex := 2

	// Apply filters
	if filters != nil {
		if iv, ok := suricataTimeRangeInterval(filters.TimeRange); ok {
			queryBuilder.WriteString(fmt.Sprintf(" AND timestamp >= NOW() - INTERVAL '%s'", iv))
			logger.Trace("Applied TimeRange filter: %s", filters.TimeRange)
		}
	}
	if filters != nil && filters.Severity != "" {
		queryBuilder.WriteString(fmt.Sprintf(" AND severity = $%d", paramIndex))
		params = append(params, filters.Severity)
		logger.Debug("Applied Severity filter: %s", filters.Severity)
		paramIndex++
	}
	if filters != nil && filters.Category != "" {
		queryBuilder.WriteString(fmt.Sprintf(" AND category = $%d", paramIndex))
		params = append(params, filters.Category)
		logger.Debug("Applied Category filter: %s", filters.Category)
		paramIndex++
	}

	queryBuilder.WriteString(" ORDER BY timestamp DESC")

	// Apply pagination only if limit is specified and > 0
	// limit=0 means no limit (get all alerts in time range)
	if filters != nil && filters.Limit > 0 {
		queryBuilder.WriteString(fmt.Sprintf(" LIMIT $%d", paramIndex))
		params = append(params, filters.Limit)
		paramIndex++

		if filters.Offset > 0 {
			queryBuilder.WriteString(fmt.Sprintf(" OFFSET $%d", paramIndex))
			params = append(params, filters.Offset)
		}
	}

	rows, err := r.getDB().QueryContext(ctx, queryBuilder.String(), params...)
	if err != nil {
		return nil, fmt.Errorf("failed to query alerts for agent %s: %w", agentID, err)
	}
	defer func() {
		_ = rows.Close()
	}()

	alerts := []SuricataAlert{}
	for rows.Next() {
		alert := SuricataAlert{}
		err := rows.Scan(
			&alert.ID, &alert.AlertID, &alert.AgentID, &alert.Timestamp, &alert.FlowID, &alert.InIface, &alert.EventType,
			&alert.SrcIP, &alert.SrcPort, &alert.DestIP, &alert.DestPort, &alert.Proto,
			&alert.Signature, &alert.SignatureID, &alert.Gid, &alert.Rev, &alert.Category, &alert.Severity, &alert.Action,
			&alert.HTTPHostname, &alert.HTTPURL, &alert.HTTPMethod, &alert.HTTPUserAgent, &alert.HTTPStatus,
			&alert.PayloadPrintable, &alert.AutoBanTriggered, &alert.CrowdSecDecisionID, &alert.Metadata, &alert.CreatedAt,
			&alert.ThreatDomain, &alert.ThreatCategoryID, &alert.ThreatCategoryName, &alert.ThreatSubcategoryID, &alert.ThreatSubcategoryName,
			&alert.ThreatSeverity, &alert.ThreatPriority, &alert.MitreTacticID, &alert.ClassificationConfidence, &alert.ClassifiedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan alert row for agent %s: %w", agentID, err)
		}
		alerts = append(alerts, alert)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating alert rows for agent %s: %w", agentID, err)
	}

	logger.Trace("GetAlerts returning %d alerts for agent %s", len(alerts), agentID)
	if len(alerts) > 0 {
		logger.Trace("First alert: timestamp=%v, signature=%s", alerts[0].Timestamp, alerts[0].Signature)
		logger.Trace("Last alert: timestamp=%v, signature=%s", alerts[len(alerts)-1].Timestamp, alerts[len(alerts)-1].Signature)
	}

	return alerts, nil
}

// GetAlertStatistics returns aggregated statistics for alerts (counts by severity, total, etc.)
// This is optimized for fast metrics display without loading all alert data
func (r *SuricataRepository) GetAlertStatistics(ctx context.Context, agentID string, filters *AlertFilters) (*SuricataAlertStatistics, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if agentID == "" {
		return nil, fmt.Errorf("agent_id is required")
	}

	// Build query to count alerts by severity
	queryBuilder := strings.Builder{}
	queryBuilder.WriteString(`
		SELECT
			COUNT(*) as total_count,
			COUNT(*) FILTER (WHERE severity = 'critical') as critical_count,
			COUNT(*) FILTER (WHERE severity = 'high') as high_count,
			COUNT(*) FILTER (WHERE severity = 'medium') as medium_count,
			COUNT(*) FILTER (WHERE severity = 'low') as low_count
		FROM suricata_alerts
		WHERE agent_id = $1
	`)

	params := []interface{}{agentID}

	// Apply time range filter if specified
	if filters != nil {
		if iv, ok := suricataTimeRangeInterval(filters.TimeRange); ok {
			queryBuilder.WriteString(fmt.Sprintf(" AND timestamp >= NOW() - INTERVAL '%s'", iv))
		}
	}

	var stats SuricataAlertStatistics
	stats.AgentID = agentID

	err := r.getDB().QueryRowContext(ctx, queryBuilder.String(), params...).Scan(
		&stats.TotalCount,
		&stats.CriticalCount,
		&stats.HighCount,
		&stats.MediumCount,
		&stats.LowCount,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query alert statistics for agent %s: %w", agentID, err)
	}

	logger.Debug("GetAlertStatistics for agent %s: Total=%d, Critical=%d, High=%d, Medium=%d, Low=%d",
		agentID, stats.TotalCount, stats.CriticalCount, stats.HighCount, stats.MediumCount, stats.LowCount)

	return &stats, nil
}

// UpdateAlertAutoBan marks alert as auto-ban triggered and links to CrowdSec decision
func (r *SuricataRepository) UpdateAlertAutoBan(ctx context.Context, alertID string, decisionID int) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if alertID == "" {
		return fmt.Errorf("alert_id is required")
	}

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
// CONFIG METHODS
// ============================================================================

// GetConfig retrieves Suricata configuration for agent
func (r *SuricataRepository) GetConfig(ctx context.Context, agentID string) (*SuricataConfig, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if agentID == "" {
		return nil, fmt.Errorf("agent_id is required")
	}

	query := `
		SELECT
			id, agent_id, interface, home_net, external_net, mode,
			threads, ring_size, use_mmap,
			auto_ban_enabled, auto_ban_critical, auto_ban_high,
			auto_ban_medium, auto_ban_low,
			ban_duration_critical, ban_duration_high,
			ban_duration_medium, ban_duration_low,
			COALESCE(auto_ban_categories::text, '[]') as auto_ban_categories,
			threshold_count, threshold_window,
			respect_crowdsec_whitelist,
			enable_et_open, enable_et_pro, enable_custom_rules,
			eve_log_path, auto_update_enabled, auto_update_frequency,
			auto_update_hour, auto_update_minute,
			created_at, updated_at,
			auto_ban_excluded_categories::text
		FROM suricata_config
		WHERE agent_id = $1
	`

	config := &SuricataConfig{}
	err := r.getDB().QueryRowContext(ctx, query, agentID).Scan(
		&config.ID, &config.AgentID, &config.Interface, &config.HomeNet, &config.ExternalNet, &config.Mode,
		&config.Threads, &config.RingSize, &config.UseMmap,
		&config.AutoBanEnabled, &config.AutoBanCritical, &config.AutoBanHigh, &config.AutoBanMedium, &config.AutoBanLow,
		&config.BanDurationCritical, &config.BanDurationHigh, &config.BanDurationMedium, &config.BanDurationLow,
		&config.AutoBanCategories, &config.ThresholdCount, &config.ThresholdWindow,
		&config.RespectCrowdSecWhitelist,
		&config.EnableETOpen, &config.EnableETPro, &config.EnableCustomRules,
		&config.EveLogPath, &config.AutoUpdateEnabled, &config.AutoUpdateFrequency,
		&config.AutoUpdateHour, &config.AutoUpdateMinute,
		&config.CreatedAt, &config.UpdatedAt,
		&config.AutoBanExcludedCategories,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("config not found for agent %s: %w", agentID, err)
		}
		return nil, fmt.Errorf("failed to get config for agent %s: %w", agentID, err)
	}
	return config, nil
}

// UpsertConfig creates or updates Suricata config using ON CONFLICT
func (r *SuricataRepository) UpsertConfig(ctx context.Context, config *SuricataConfig) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if config.AgentID == "" {
		return fmt.Errorf("agent_id is required")
	}
	if config.Interface == "" {
		return fmt.Errorf("interface is required")
	}

	// Validate auto_ban_categories JSON
	categoriesJSON := "[]"
	if config.AutoBanCategories != "" {
		var validJSON []string
		if err := json.Unmarshal([]byte(config.AutoBanCategories), &validJSON); err != nil {
			return fmt.Errorf("invalid auto_ban_categories JSON for agent %s: %w", config.AgentID, err)
		}
		categoriesJSON = config.AutoBanCategories
	}

	// Validate auto_ban_excluded_categories JSON. Unset resolves to the default
	// rather than to [], so a row created through this path is not left banning
	// categories every other row excludes.
	excludedJSON := defaultAutoBanExcludedCategories
	if config.AutoBanExcludedCategories != "" {
		var validJSON []string
		if err := json.Unmarshal([]byte(config.AutoBanExcludedCategories), &validJSON); err != nil {
			return fmt.Errorf("invalid auto_ban_excluded_categories JSON for agent %s: %w", config.AgentID, err)
		}
		excludedJSON = config.AutoBanExcludedCategories
	}

	query := `
		INSERT INTO suricata_config (
			agent_id, interface, home_net, external_net, mode,
			threads, ring_size, use_mmap,
			auto_ban_enabled, auto_ban_critical, auto_ban_high,
			auto_ban_medium, auto_ban_low,
			ban_duration_critical, ban_duration_high,
			ban_duration_medium, ban_duration_low,
			auto_ban_categories, threshold_count, threshold_window,
			respect_crowdsec_whitelist,
			enable_et_open, enable_et_pro, enable_custom_rules,
			eve_log_path, auto_update_enabled, auto_update_frequency,
			auto_update_hour, auto_update_minute, auto_ban_excluded_categories, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
			$11, $12, $13, $14, $15, $16, $17, $18, $19, $20,
			$21, $22, $23, $24, $25, $26, $27, $28, $29, $30, NOW()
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
			threshold_count = EXCLUDED.threshold_count,
			threshold_window = EXCLUDED.threshold_window,
			respect_crowdsec_whitelist = EXCLUDED.respect_crowdsec_whitelist,
			enable_et_open = EXCLUDED.enable_et_open,
			enable_et_pro = EXCLUDED.enable_et_pro,
			enable_custom_rules = EXCLUDED.enable_custom_rules,
			eve_log_path = EXCLUDED.eve_log_path,
			auto_update_enabled = EXCLUDED.auto_update_enabled,
			auto_update_frequency = EXCLUDED.auto_update_frequency,
			auto_update_hour = EXCLUDED.auto_update_hour,
			auto_update_minute = EXCLUDED.auto_update_minute,
			auto_ban_excluded_categories = EXCLUDED.auto_ban_excluded_categories,
			updated_at = NOW()
	`

	_, err := r.getDB().ExecContext(ctx, query,
		config.AgentID, config.Interface, config.HomeNet, config.ExternalNet, config.Mode,
		config.Threads, config.RingSize, config.UseMmap,
		config.AutoBanEnabled, config.AutoBanCritical, config.AutoBanHigh, config.AutoBanMedium, config.AutoBanLow,
		config.BanDurationCritical, config.BanDurationHigh, config.BanDurationMedium, config.BanDurationLow,
		categoriesJSON, config.ThresholdCount, config.ThresholdWindow,
		config.RespectCrowdSecWhitelist,
		config.EnableETOpen, config.EnableETPro, config.EnableCustomRules, config.EveLogPath,
		config.AutoUpdateEnabled, config.AutoUpdateFrequency,
		config.AutoUpdateHour, config.AutoUpdateMinute, excludedJSON,
	)

	if err != nil {
		return fmt.Errorf("failed to upsert config for agent %s: %w", config.AgentID, err)
	}
	return nil
}
