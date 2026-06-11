package main

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/hoep/privycs/pkg/logger"
)

// =============================================================================
// DNS AUDIT OPERATIONS
// =============================================================================

// RecordDNSSyncAudit records a DNS sync event in the audit log
func (r *DNSRepository) RecordDNSSyncAudit(ctx context.Context, agentID string, configID *int, success bool, durationMs int, syncError *string, performedBy *string) error {
	action := "synced"
	if !success {
		action = "sync_failed"
	}

	query := `
		INSERT INTO dns_config_audit (
			agent_id, config_id, action, sync_duration_ms, sync_error, performed_by
		)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.db.ExecContext(ctx, query, agentID, configID, action, durationMs, syncError, performedBy)
	if err != nil {
		return fmt.Errorf("failed to record DNS sync audit: %w", err)
	}
	return nil
}

// GetDNSAuditLog retrieves the audit log for a specific Agent
func (r *DNSRepository) GetDNSAuditLog(ctx context.Context, agentID string, limit int) ([]DNSConfigAudit, error) {
	query := `
		SELECT id, agent_id, config_id, action, old_values, new_values,
			sync_duration_ms, sync_error, performed_by, performed_at, ip_address, user_agent
		FROM dns_config_audit
		WHERE agent_id = $1
		ORDER BY performed_at DESC
		LIMIT $2
	`

	rows, err := r.db.QueryContext(ctx, query, agentID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get DNS audit log: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var auditLogs []DNSConfigAudit
	for rows.Next() {
		var audit DNSConfigAudit
		var configID sql.NullInt32
		var oldValues, newValues []byte
		var syncDurationMs sql.NullInt32
		var syncError, performedBy, ipAddress, userAgent sql.NullString

		err := rows.Scan(
			&audit.ID, &audit.AgentID, &configID, &audit.Action, &oldValues, &newValues,
			&syncDurationMs, &syncError, &performedBy, &audit.PerformedAt, &ipAddress, &userAgent,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan DNS audit log: %w", err)
		}

		// Handle nullable fields
		if configID.Valid {
			configIDInt := int(configID.Int32)
			audit.ConfigID = &configIDInt
		}
		if len(oldValues) > 0 {
			audit.OldValues = oldValues
		}
		if len(newValues) > 0 {
			audit.NewValues = newValues
		}
		if syncDurationMs.Valid {
			syncDurationMsInt := int(syncDurationMs.Int32)
			audit.SyncDurationMs = &syncDurationMsInt
		}
		if syncError.Valid {
			audit.SyncError = &syncError.String
		}
		if performedBy.Valid {
			audit.PerformedBy = &performedBy.String
		}
		if ipAddress.Valid {
			audit.IPAddress = &ipAddress.String
		}
		if userAgent.Valid {
			audit.UserAgent = &userAgent.String
		}

		auditLogs = append(auditLogs, audit)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating DNS audit log: %w", err)
	}

	return auditLogs, nil
}

// GetAllDNSAuditLogs retrieves recent audit logs for all Agents
func (r *DNSRepository) GetAllDNSAuditLogs(ctx context.Context, limit int) ([]DNSConfigAudit, error) {
	query := `
		SELECT id, agent_id, config_id, action, old_values, new_values,
			sync_duration_ms, sync_error, performed_by, performed_at, ip_address, user_agent
		FROM dns_config_audit
		ORDER BY performed_at DESC
		LIMIT $1
	`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get all DNS audit logs: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var auditLogs []DNSConfigAudit
	for rows.Next() {
		var audit DNSConfigAudit
		var configID sql.NullInt32
		var oldValues, newValues []byte
		var syncDurationMs sql.NullInt32
		var syncError, performedBy, ipAddress, userAgent sql.NullString

		err := rows.Scan(
			&audit.ID, &audit.AgentID, &configID, &audit.Action, &oldValues, &newValues,
			&syncDurationMs, &syncError, &performedBy, &audit.PerformedAt, &ipAddress, &userAgent,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan DNS audit log: %w", err)
		}

		// Handle nullable fields
		if configID.Valid {
			configIDInt := int(configID.Int32)
			audit.ConfigID = &configIDInt
		}
		if len(oldValues) > 0 {
			audit.OldValues = oldValues
		}
		if len(newValues) > 0 {
			audit.NewValues = newValues
		}
		if syncDurationMs.Valid {
			syncDurationMsInt := int(syncDurationMs.Int32)
			audit.SyncDurationMs = &syncDurationMsInt
		}
		if syncError.Valid {
			audit.SyncError = &syncError.String
		}
		if performedBy.Valid {
			audit.PerformedBy = &performedBy.String
		}
		if ipAddress.Valid {
			audit.IPAddress = &ipAddress.String
		}
		if userAgent.Valid {
			audit.UserAgent = &userAgent.String
		}

		auditLogs = append(auditLogs, audit)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating all DNS audit logs: %w", err)
	}

	return auditLogs, nil
}
