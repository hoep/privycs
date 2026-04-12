package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"time"
)

// CreateDecision inserts a new decision into the database
// Automatically classifies decision using unified threat taxonomy
func (r *CrowdSecRepository) CreateDecision(decision *CrowdSecDecision) error {
	var durationInterval *string
	if decision.Duration != nil {
		interval := decision.Duration.String()
		durationInterval = &interval
	}

	// Handle empty json.RawMessage - PostgreSQL needs NULL, not empty byte slice
	var metadataValue interface{} = decision.Metadata
	if len(decision.Metadata) == 0 {
		metadataValue = nil // Send NULL instead of empty byte slice
	}

	// Classify decision using unified threat taxonomy
	var threatDomain, threatCategoryID, threatCategoryName, threatSubcategoryID, threatSubcategoryName, threatSeverity, mitreTacticID sql.NullString
	var threatPriority sql.NullInt64
	var classificationConfidence sql.NullFloat64
	var classifiedAt sql.NullTime

	if decision.Scenario != nil && *decision.Scenario != "" {
		taxonomyRepo := NewTaxonomyRepository(r.getDB)
		ctx := context.Background()
		mapping, err := taxonomyRepo.ClassifyCrowdSecDecision(ctx, *decision.Scenario)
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
		INSERT INTO crowdsec_decisions (
			agent_id, decision_id, ip_address, cidr_range, decision_type, origin,
			scenario, scope, value, duration, expires_at,
			reason, metadata, created_by, is_active,
			threat_domain, threat_category_id, threat_category_name,
			threat_subcategory_id, threat_subcategory_name,
			threat_severity, threat_priority, mitre_tactic_id,
			classification_confidence, classified_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25)
		RETURNING id, created_at, updated_at`

	// Debug: Log what we're about to insert
	fmt.Printf("[DEBUG] CreateDecision - IP: %s, CIDR: %v, Type: %s, Origin: %s, ThreatDomain: %v, Subcategory: %v\n",
		decision.IPAddress.String(), decision.CIDRRange, decision.DecisionType, decision.Origin, threatDomain.String, threatSubcategoryName.String)

	err := r.getDB().QueryRowContext(context.Background(),
		query,
		decision.AgentID,
		decision.DecisionID,
		decision.IPAddress.String(),
		decision.CIDRRange,
		decision.DecisionType,
		decision.Origin,
		decision.Scenario,
		decision.Scope,
		decision.Value,
		durationInterval,
		decision.ExpiresAt,
		decision.Reason,
		metadataValue,
		decision.CreatedBy,
		decision.IsActive,
		threatDomain,
		threatCategoryID,
		threatCategoryName,
		threatSubcategoryID,
		threatSubcategoryName,
		threatSeverity,
		threatPriority,
		mitreTacticID,
		classificationConfidence,
		classifiedAt,
	).Scan(&decision.ID, &decision.CreatedAt, &decision.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create CrowdSec decision: %w", err)
	}

	return nil
}

// GetActiveDecisions retrieves all active decisions for an agent
func (r *CrowdSecRepository) GetActiveDecisions(agentID string) ([]CrowdSecDecision, error) {
	query := `
		SELECT
			id, agent_id, decision_id, ip_address, cidr_range, decision_type, origin,
			scenario, scope, value, duration, created_at, expires_at,
			deleted_at, is_active, reason, metadata, created_by, updated_at,
			threat_domain, threat_category_id, threat_category_name, threat_severity,
			threat_priority, mitre_tactic_id, classification_confidence, classified_at
		FROM crowdsec_decisions
		WHERE agent_id = $1 AND is_active = TRUE
		ORDER BY created_at DESC`

	rows, err := r.getDB().QueryContext(context.Background(), query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query active decisions: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var decisions []CrowdSecDecision
	for rows.Next() {
		var d CrowdSecDecision
		var ipStr string
		var durationStr *string
		var metadataBytes []byte

		err := rows.Scan(
			&d.ID, &d.AgentID, &d.DecisionID, &ipStr, &d.CIDRRange, &d.DecisionType, &d.Origin,
			&d.Scenario, &d.Scope, &d.Value, &durationStr, &d.CreatedAt, &d.ExpiresAt,
			&d.DeletedAt, &d.IsActive, &d.Reason, &metadataBytes, &d.CreatedBy, &d.UpdatedAt,
			&d.ThreatDomain, &d.ThreatCategoryID, &d.ThreatCategoryName, &d.ThreatSeverity,
			&d.ThreatPriority, &d.MitreTacticID, &d.ClassificationConfidence, &d.ClassifiedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan decision: %w", err)
		}

		d.IPAddress = net.ParseIP(ipStr)
		if durationStr != nil {
			duration, _ := time.ParseDuration(*durationStr)
			d.Duration = &duration
		}

		// Convert NULL-safe byte slice to json.RawMessage
		if len(metadataBytes) > 0 {
			d.Metadata = json.RawMessage(metadataBytes)
		}

		decisions = append(decisions, d)
	}

	return decisions, nil
}

// GetActiveDecisionsPaginated retrieves active decisions with pagination and time filter
func (r *CrowdSecRepository) GetActiveDecisionsPaginated(agentID string, limit int, offset int, timeRangeHours int) ([]CrowdSecDecision, int, error) {
	// Build time filter condition
	timeFilter := ""
	args := []interface{}{agentID}
	argIndex := 2

	if timeRangeHours > 0 {
		timeFilter = fmt.Sprintf(" AND created_at >= NOW() - INTERVAL '%d hours'", timeRangeHours)
	}

	// Count total matching rows
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM crowdsec_decisions
		WHERE agent_id = $1 AND is_active = TRUE
		AND (expires_at IS NULL OR expires_at > NOW())%s`, timeFilter)

	var totalCount int
	if err := r.getDB().QueryRowContext(context.Background(), countQuery, agentID).Scan(&totalCount); err != nil {
		return nil, 0, fmt.Errorf("failed to count decisions: %w", err)
	}

	// Query with pagination — manual bans always included (sorted first)
	// This ensures permanent/manual bans are never pushed out by the LIMIT
	query := fmt.Sprintf(`
		SELECT
			id, agent_id, decision_id, ip_address, cidr_range, decision_type, origin,
			scenario, scope, value, duration, created_at, expires_at,
			deleted_at, is_active, reason, metadata, created_by, updated_at,
			threat_domain, threat_category_id, threat_category_name, threat_severity,
			threat_priority, mitre_tactic_id, classification_confidence, classified_at
		FROM crowdsec_decisions
		WHERE agent_id = $1 AND is_active = TRUE
		AND (expires_at IS NULL OR expires_at > NOW())%s
		ORDER BY CASE WHEN origin = 'manual' THEN 0 ELSE 1 END, created_at DESC
		LIMIT $%d OFFSET $%d`, timeFilter, argIndex, argIndex+1)

	args = append(args, limit, offset)

	rows, err := r.getDB().QueryContext(context.Background(), query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query active decisions: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var decisions []CrowdSecDecision
	for rows.Next() {
		var d CrowdSecDecision
		var ipStr string
		var durationStr *string
		var metadataBytes []byte

		err := rows.Scan(
			&d.ID, &d.AgentID, &d.DecisionID, &ipStr, &d.CIDRRange, &d.DecisionType, &d.Origin,
			&d.Scenario, &d.Scope, &d.Value, &durationStr, &d.CreatedAt, &d.ExpiresAt,
			&d.DeletedAt, &d.IsActive, &d.Reason, &metadataBytes, &d.CreatedBy, &d.UpdatedAt,
			&d.ThreatDomain, &d.ThreatCategoryID, &d.ThreatCategoryName, &d.ThreatSeverity,
			&d.ThreatPriority, &d.MitreTacticID, &d.ClassificationConfidence, &d.ClassifiedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan decision: %w", err)
		}

		d.IPAddress = net.ParseIP(ipStr)
		if durationStr != nil {
			duration, _ := time.ParseDuration(*durationStr)
			d.Duration = &duration
		}

		// Convert NULL-safe byte slice to json.RawMessage
		if len(metadataBytes) > 0 {
			d.Metadata = json.RawMessage(metadataBytes)
		}

		decisions = append(decisions, d)
	}

	return decisions, totalCount, nil
}

// GetDecisionByIP retrieves a decision for a specific IP
func (r *CrowdSecRepository) GetDecisionByIP(agentID string, ipAddress net.IP) (*CrowdSecDecision, error) {
	query := `
		SELECT
			id, agent_id, decision_id, ip_address, decision_type, origin,
			scenario, scope, value, duration, created_at, expires_at,
			deleted_at, is_active, reason, metadata, created_by, updated_at
		FROM crowdsec_decisions
		WHERE agent_id = $1 AND ip_address = $2 AND is_active = TRUE
		ORDER BY created_at DESC
		LIMIT 1`

	var d CrowdSecDecision
	var ipStr string
	var durationStr *string
	var metadataBytes []byte

	err := r.getDB().QueryRowContext(context.Background(), query, agentID, ipAddress.String()).Scan(
		&d.ID, &d.AgentID, &d.DecisionID, &ipStr, &d.DecisionType, &d.Origin,
		&d.Scenario, &d.Scope, &d.Value, &durationStr, &d.CreatedAt, &d.ExpiresAt,
		&d.DeletedAt, &d.IsActive, &d.Reason, &metadataBytes, &d.CreatedBy, &d.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil // No active decision found
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get decision by IP: %w", err)
	}

	// Convert NULL-safe byte slice to json.RawMessage
	if len(metadataBytes) > 0 {
		d.Metadata = json.RawMessage(metadataBytes)
	}

	d.IPAddress = net.ParseIP(ipStr)
	if durationStr != nil {
		duration, _ := time.ParseDuration(*durationStr)
		d.Duration = &duration
	}

	return &d, nil
}

// DeleteDecision soft-deletes a decision (marks as inactive)
func (r *CrowdSecRepository) DeleteDecision(agentID string, ipAddress net.IP) error {
	query := `
		UPDATE crowdsec_decisions
		SET is_active = FALSE, deleted_at = NOW(), updated_at = NOW()
		WHERE agent_id = $1 AND ip_address = $2 AND is_active = TRUE`

	result, err := r.getDB().ExecContext(context.Background(), query, agentID, ipAddress.String())
	if err != nil {
		return fmt.Errorf("failed to delete decision: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("no active decision found for IP %s", ipAddress.String())
	}

	return nil
}

// GetExpiredDecisions returns decisions that are expired (for broadcasting before deletion)
func (r *CrowdSecRepository) GetExpiredDecisions() ([]CrowdSecDecision, error) {
	query := `
		SELECT id, agent_id, decision_id, ip_address, decision_type, origin, scenario, scope,
		       value, duration, created_at, expires_at, deleted_at, is_active, reason, metadata, created_by, updated_at
		FROM crowdsec_decisions
		WHERE is_active = true
		  AND expires_at IS NOT NULL
		  AND expires_at <= NOW()
		ORDER BY expires_at ASC`

	rows, err := r.getDB().QueryContext(context.Background(), query)
	if err != nil {
		return nil, fmt.Errorf("failed to query expired decisions: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var decisions []CrowdSecDecision
	for rows.Next() {
		var d CrowdSecDecision
		var ipStr string
		var durationStr *string
		var metadataBytes []byte

		err := rows.Scan(
			&d.ID, &d.AgentID, &d.DecisionID, &ipStr, &d.DecisionType, &d.Origin,
			&d.Scenario, &d.Scope, &d.Value, &durationStr, &d.CreatedAt, &d.ExpiresAt,
			&d.DeletedAt, &d.IsActive, &d.Reason, &metadataBytes, &d.CreatedBy, &d.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan expired decision: %w", err)
		}

		// Parse IP address
		if ip := net.ParseIP(ipStr); ip != nil {
			d.IPAddress = ip
		}

		// Parse duration
		if durationStr != nil {
			if duration, err := time.ParseDuration(*durationStr); err == nil {
				d.Duration = &duration
			}
		}

		// Convert NULL-safe byte slice to json.RawMessage
		if len(metadataBytes) > 0 {
			d.Metadata = json.RawMessage(metadataBytes)
		}

		decisions = append(decisions, d)
	}

	return decisions, nil
}

// ExpireDecisions marks expired decisions as inactive
func (r *CrowdSecRepository) ExpireDecisions() error {
	query := `SELECT expire_crowdsec_decisions()`
	_, err := r.getDB().ExecContext(context.Background(), query)
	if err != nil {
		return fmt.Errorf("failed to expire decisions: %w", err)
	}
	return nil
}

// UpsertDecision inserts or updates a decision (manual upsert for partial index compatibility)
func (r *CrowdSecRepository) UpsertDecision(decision *CrowdSecDecision) error {
	// First, try to find existing active decision for this IP
	var existingID int64
	var existingCreatedAt time.Time
	var existingOrigin string

	query := `SELECT id, created_at, origin FROM crowdsec_decisions
	          WHERE agent_id = $1 AND ip_address = $2 AND is_active = true LIMIT 1`

	err := r.getDB().QueryRowContext(context.Background(), query, decision.AgentID, decision.IPAddress.String()).Scan(&existingID, &existingCreatedAt, &existingOrigin)

	if err == nil {
		// Found existing active decision - update it
		// PRESERVE origin='manual' - don't overwrite manual bans with origin from CrowdSec CLI
		originToUse := decision.Origin
		if existingOrigin == "manual" {
			originToUse = "manual"
		}

		updateQuery := `
			UPDATE crowdsec_decisions SET
				decision_id = $1,
				decision_type = $2,
				origin = $3,
				scenario = $4,
				scope = $5,
				value = $6,
				duration = $7,
				expires_at = $8,
				updated_at = NOW()
			WHERE id = $9
			RETURNING updated_at`

		var durationInterval *string
		if decision.Duration != nil {
			interval := decision.Duration.String()
			durationInterval = &interval
		}

		err = r.getDB().QueryRowContext(context.Background(),
			updateQuery,
			decision.DecisionID,
			decision.DecisionType,
			originToUse,
			decision.Scenario,
			decision.Scope,
			decision.Value,
			durationInterval,
			decision.ExpiresAt,
			existingID,
		).Scan(&decision.UpdatedAt)

		if err != nil {
			return fmt.Errorf("failed to update existing decision: %w", err)
		}

		decision.ID = existingID
		decision.CreatedAt = existingCreatedAt
		return nil
	}

	// No existing active decision - insert new one
	return r.CreateDecision(decision)
}

// CreateAlert inserts a new CrowdSec alert into the database with automatic taxonomy classification
// Uses ON CONFLICT to prevent duplicate alerts based on alert_id
// Classifies alerts using crowdsec_taxonomy_mapping for unified threat taxonomy
func (r *CrowdSecRepository) CreateAlert(alert *CrowdSecAlert) error {
	// Step 1: Classify alert using unified threat taxonomy
	var threatDomain, threatCategoryID, threatCategoryName, threatSubcategoryID, threatSubcategoryName, threatSeverity, mitreTacticID sql.NullString
	var threatPriority sql.NullInt64
	var classificationConfidence sql.NullFloat64
	var classifiedAt sql.NullTime

	if alert.Scenario != "" {
		taxonomyRepo := NewTaxonomyRepository(r.getDB)
		ctx := context.Background()
		mapping, err := taxonomyRepo.ClassifyCrowdSecDecision(ctx, alert.Scenario)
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

			log.Printf("[TAXONOMY] Classified CrowdSec alert: scenario=%s → %s/%s/%s (confidence=%.2f)",
				alert.Scenario, mapping.ThreatDomain, mapping.CategoryName, mapping.SubcategoryName, mapping.Confidence)
		} else if err != nil {
			log.Printf("[TAXONOMY] Warning: Failed to classify CrowdSec alert scenario '%s': %v", alert.Scenario, err)
		}
	}

	// Step 2: Insert alert with taxonomy fields
	query := `
		INSERT INTO crowdsec_alerts (
			agent_id, alert_id, scenario, message, ip_address,
			events_count, capacity, leakspeed, simulated,
			starts_at, stops_at, metadata, decisions,
			threat_domain, threat_category_id, threat_category_name,
			threat_subcategory_id, threat_subcategory_name,
			threat_severity, threat_priority, mitre_tactic_id,
			classification_confidence, classified_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23)
		ON CONFLICT (agent_id, alert_id) DO NOTHING
		RETURNING id, created_at`

	var ipStr *string
	if alert.IPAddress != nil {
		ip := alert.IPAddress.String()
		ipStr = &ip
	}

	err := r.getDB().QueryRowContext(context.Background(),
		query,
		alert.AgentID,
		alert.AlertID,
		alert.Scenario,
		alert.Message,
		ipStr,
		alert.EventsCount,
		alert.Capacity,
		alert.Leakspeed,
		alert.Simulated,
		alert.StartsAt,
		alert.StopsAt,
		alert.Metadata,
		alert.Decisions,
		threatDomain,
		threatCategoryID,
		threatCategoryName,
		threatSubcategoryID,
		threatSubcategoryName,
		threatSeverity,
		threatPriority,
		mitreTacticID,
		classificationConfidence,
		classifiedAt,
	).Scan(&alert.ID, &alert.CreatedAt)

	if err != nil {
		// If no rows returned, it means the alert already exists (ON CONFLICT DO NOTHING)
		// This is not an error, just a duplicate that we skip
		if err == sql.ErrNoRows {
			return nil
		}
		return fmt.Errorf("failed to create CrowdSec alert: %w", err)
	}

	return nil
}

// GetAlerts retrieves recent alerts for an agent with taxonomy classification
func (r *CrowdSecRepository) GetAlerts(agentID string, limit int) ([]CrowdSecAlert, error) {
	query := `
		SELECT
			id, agent_id, alert_id, scenario, message, ip_address,
			events_count, capacity, leakspeed, simulated, created_at,
			starts_at, stops_at, metadata, decisions,
			threat_domain, threat_category_id, threat_category_name,
			threat_subcategory_id, threat_subcategory_name,
			threat_severity, threat_priority, mitre_tactic_id,
			classification_confidence, classified_at
		FROM crowdsec_alerts
		WHERE agent_id = $1
		ORDER BY created_at DESC
		LIMIT $2`

	rows, err := r.getDB().QueryContext(context.Background(), query, agentID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query alerts: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var alerts []CrowdSecAlert
	for rows.Next() {
		var a CrowdSecAlert
		var ipStr *string

		// Use sql.Null types for nullable taxonomy fields
		var threatDomain, threatCategoryID, threatCategoryName sql.NullString
		var threatSubcategoryID, threatSubcategoryName sql.NullString
		var threatSeverity, mitreTacticID sql.NullString
		var threatPriority sql.NullInt64
		var classificationConfidence sql.NullFloat64
		var classifiedAt sql.NullTime

		err := rows.Scan(
			&a.ID, &a.AgentID, &a.AlertID, &a.Scenario, &a.Message, &ipStr,
			&a.EventsCount, &a.Capacity, &a.Leakspeed, &a.Simulated, &a.CreatedAt,
			&a.StartsAt, &a.StopsAt, &a.Metadata, &a.Decisions,
			&threatDomain, &threatCategoryID, &threatCategoryName,
			&threatSubcategoryID, &threatSubcategoryName,
			&threatSeverity, &threatPriority, &mitreTacticID,
			&classificationConfidence, &classifiedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan alert: %w", err)
		}

		// Convert IP address
		if ipStr != nil {
			ip := net.ParseIP(*ipStr)
			a.IPAddress = &ip
		}

		// Convert taxonomy fields from sql.Null types to pointers
		if threatDomain.Valid {
			a.ThreatDomain = &threatDomain.String
		}
		if threatCategoryID.Valid {
			a.ThreatCategoryID = &threatCategoryID.String
		}
		if threatCategoryName.Valid {
			a.ThreatCategoryName = &threatCategoryName.String
		}
		if threatSubcategoryID.Valid {
			a.ThreatSubcategoryID = &threatSubcategoryID.String
		}
		if threatSubcategoryName.Valid {
			a.ThreatSubcategoryName = &threatSubcategoryName.String
		}
		if threatSeverity.Valid {
			a.ThreatSeverity = &threatSeverity.String
		}
		if threatPriority.Valid {
			priority := int(threatPriority.Int64)
			a.ThreatPriority = &priority
		}
		if mitreTacticID.Valid {
			a.MitreTacticID = &mitreTacticID.String
		}
		if classificationConfidence.Valid {
			a.ClassificationConfidence = &classificationConfidence.Float64
		}
		if classifiedAt.Valid {
			a.ClassifiedAt = &classifiedAt.Time
		}

		alerts = append(alerts, a)
	}

	return alerts, nil
}

// GetAlertStatistics retrieves lightweight alert count statistics (COUNT-only query)
// optimized for fast metrics display without loading full alert data.
// Supports time_range filtering for dashboard metrics.
func (r *CrowdSecRepository) GetAlertStatistics(agentID string, timeRange string) (*CrowdSecAlertStatistics, error) {
	query := `
		SELECT
			COUNT(*) as total_count,
			COUNT(*) FILTER (WHERE created_at >= NOW() - INTERVAL '1 hour') as last_hour,
			COUNT(*) FILTER (WHERE created_at >= NOW() - INTERVAL '24 hours') as last_24h
		FROM crowdsec_alerts
		WHERE agent_id = $1`

	// Add time range filter if specified (convert to PostgreSQL INTERVAL format)
	params := []interface{}{agentID}
	if timeRange != "" {
		// Convert shorthand (1h, 24h, 7d) to PostgreSQL INTERVAL format
		query += fmt.Sprintf(" AND created_at >= NOW() - INTERVAL '%s'", timeRange)
	}

	stats := &CrowdSecAlertStatistics{AgentID: agentID}
	err := r.getDB().QueryRowContext(context.Background(), query, params...).Scan(
		&stats.TotalCount,
		&stats.LastHour,
		&stats.Last24h,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query alert statistics: %w", err)
	}

	return stats, nil
}

// GetDecisionStatistics retrieves lightweight decision count statistics (COUNT-only query)
// optimized for fast ban metrics display without loading full decision data.
// Supports time_range filtering for dashboard metrics.
func (r *CrowdSecRepository) GetDecisionStatistics(agentID string, timeRange string) (*CrowdSecDecisionStatistics, error) {
	query := `
		SELECT
			COUNT(*) as total_count,
			COUNT(*) FILTER (WHERE is_active = TRUE) as active_count,
			COUNT(*) FILTER (WHERE is_active = FALSE) as expired_count,
			COUNT(*) FILTER (WHERE origin = 'manual' AND is_active = TRUE) as manual_count,
			COUNT(*) FILTER (WHERE origin IN ('capi', 'list') AND is_active = TRUE) as community_count,
			COUNT(*) FILTER (WHERE decision_type = 'ban') as ban_count
		FROM crowdsec_decisions
		WHERE agent_id = $1`

	// Add time range filter if specified (convert to PostgreSQL INTERVAL format)
	params := []interface{}{agentID}
	if timeRange != "" {
		// Convert shorthand (1h, 24h, 7d) to PostgreSQL INTERVAL format
		query += fmt.Sprintf(" AND created_at >= NOW() - INTERVAL '%s'", timeRange)
	}

	stats := &CrowdSecDecisionStatistics{AgentID: agentID}
	err := r.getDB().QueryRowContext(context.Background(), query, params...).Scan(
		&stats.TotalCount,
		&stats.ActiveCount,
		&stats.ExpiredCount,
		&stats.ManualCount,
		&stats.CommunityCount,
		&stats.BanCount,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query decision statistics: %w", err)
	}

	return stats, nil
}

// GetStatistics retrieves aggregated CrowdSec statistics for an agent
func (r *CrowdSecRepository) GetStatistics(agentID string) (*CrowdSecStatistics, error) {
	stats := &CrowdSecStatistics{}

	// Get decision counts
	query := `
		SELECT
			COUNT(*) as total,
			COUNT(*) FILTER (WHERE is_active = TRUE) as active,
			COUNT(*) FILTER (WHERE is_active = FALSE) as expired,
			COUNT(*) FILTER (WHERE origin = 'manual' AND is_active = TRUE) as manual,
			COUNT(*) FILTER (WHERE origin IN ('capi', 'list') AND is_active = TRUE) as community,
			COUNT(*) FILTER (WHERE created_at >= NOW() - INTERVAL '24 hours' AND is_active = TRUE) as last_24h,
			COUNT(*) FILTER (WHERE created_at >= NOW() - INTERVAL '1 hour' AND is_active = TRUE) as last_hour
		FROM crowdsec_decisions
		WHERE agent_id = $1`

	err := r.getDB().QueryRowContext(context.Background(), query, agentID).Scan(
		&stats.TotalDecisions,
		&stats.ActiveDecisions,
		&stats.ExpiredDecisions,
		&stats.ManualBlocks,
		&stats.CommunityBlocks,
		&stats.Last24hBlocks,
		&stats.LastHourBlocks,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get decision statistics: %w", err)
	}

	// Get most blocked IPs
	ipQuery := `
		SELECT ip_address::text
		FROM crowdsec_decisions
		WHERE agent_id = $1 AND is_active = TRUE
		GROUP BY ip_address
		ORDER BY COUNT(*) DESC
		LIMIT 10`

	rows, err := r.getDB().QueryContext(context.Background(), ipQuery, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get most blocked IPs: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	for rows.Next() {
		var ip string
		if err := rows.Scan(&ip); err != nil {
			continue
		}
		stats.MostBlockedIPs = append(stats.MostBlockedIPs, ip)
	}

	// Get top scenarios
	scenarioQuery := `
		SELECT scenario
		FROM crowdsec_decisions
		WHERE agent_id = $1 AND is_active = TRUE AND scenario IS NOT NULL
		GROUP BY scenario
		ORDER BY COUNT(*) DESC
		LIMIT 5`

	rows, err = r.getDB().QueryContext(context.Background(), scenarioQuery, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get top scenarios: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	for rows.Next() {
		var scenario string
		if err := rows.Scan(&scenario); err != nil {
			continue
		}
		stats.TopScenarios = append(stats.TopScenarios, scenario)
	}

	// Get latest metrics
	metricsQuery := `
		SELECT
			bouncer_mode,
			service_running,
			ipset_size_v4,
			ipset_size_v6,
			collections_count,
			scenarios_count,
			collections_list,
			scenarios_list,
			time
		FROM crowdsec_metrics
		WHERE agent_id = $1
		ORDER BY time DESC
		LIMIT 1`

	var bouncerMode *string
	var collectionsListBytes []byte
	var scenariosListBytes []byte

	err = r.getDB().QueryRowContext(context.Background(), metricsQuery, agentID).Scan(
		&bouncerMode,
		&stats.ServiceRunning,
		&stats.IPSetSizeV4,
		&stats.IPSetSizeV6,
		&stats.CollectionsCount,
		&stats.ScenariosCount,
		&collectionsListBytes,
		&scenariosListBytes,
		&stats.LastUpdate,
	)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to get latest metrics: %w", err)
	}

	if bouncerMode != nil {
		stats.BouncerMode = *bouncerMode
	}

	// Convert NULL-safe byte slices to json.RawMessage
	if len(collectionsListBytes) > 0 {
		stats.CollectionsList = json.RawMessage(collectionsListBytes)
	}
	if len(scenariosListBytes) > 0 {
		stats.ScenariosList = json.RawMessage(scenariosListBytes)
	}

	// Use ActiveDecisions count for ActiveBans (includes manual + crowdsec + all origins)
	stats.ActiveBans = stats.ActiveDecisions

	return stats, nil
}
