package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/lib/pq"
)

// AlertSeverity represents the severity level of an alert
type AlertSeverity string

const (
	SeverityInfo     AlertSeverity = "info"
	SeveritySuccess  AlertSeverity = "success"
	SeverityWarning  AlertSeverity = "warning"
	SeverityCritical AlertSeverity = "critical"
)

// SystemAlert represents a system alert
type SystemAlert struct {
	ID               int64           `json:"id"`
	AlertID          string          `json:"alert_id"`
	AlertType        string          `json:"alert_type"`
	Severity         AlertSeverity   `json:"severity"`
	Category         string          `json:"category"`
	Title            string          `json:"title"`
	Message          string          `json:"message"`
	MetricValue      *float64        `json:"metric_value,omitempty"`
	ThresholdValue   *float64        `json:"threshold_value,omitempty"`
	CreatedAt        time.Time       `json:"created_at"`
	AcknowledgedAt   *time.Time      `json:"acknowledged_at,omitempty"`
	ResolvedAt       *time.Time      `json:"resolved_at,omitempty"`
	Resolved         bool            `json:"resolved"`
	ResolutionMethod *string         `json:"resolution_method,omitempty"`
	ResolvedBy       *string         `json:"resolved_by,omitempty"`
	ServerID         *string         `json:"server_id,omitempty"`
	AgentID          *string         `json:"agent_id,omitempty"`
	Hostname         *string         `json:"hostname,omitempty"`
	ActionsAvailable json.RawMessage `json:"actions_available,omitempty"`
	ActionsTaken     json.RawMessage `json:"actions_taken,omitempty"`
	Metadata         json.RawMessage `json:"metadata,omitempty"`
	CooldownUntil    *time.Time      `json:"cooldown_until,omitempty"`
	NotificationSent bool            `json:"notification_sent"`
}

// AlertStatistics represents aggregated alert statistics
type AlertStatistics struct {
	Last24h        int `json:"last_24h"`
	LastHour       int `json:"last_hour"`
	ActiveCritical int `json:"active_critical"`
	ActiveWarning  int `json:"active_warning"`
	Resolved24h    int `json:"resolved_24h"`
	TotalAlerts    int `json:"total_alerts"`
	ActiveAlerts   int `json:"active_alerts"`
}

// AlertsRepository handles database operations for alerts
type AlertsRepository struct {
	getDB func() *sql.DB // Function to get database connection from pool
}

// NewAlertsRepository creates a new alerts repository
func NewAlertsRepository(getDB func() *sql.DB) *AlertsRepository {
	return &AlertsRepository{getDB: getDB}
}

// CreateAlert inserts a new alert into the database
func (r *AlertsRepository) CreateAlert(ctx context.Context, alert *SystemAlert) error {
	query := `
		INSERT INTO system_alerts_history (
			alert_id, alert_type, severity, category, title, message,
			metric_value, threshold_value, server_id, agent_id, hostname,
			actions_available, metadata, cooldown_until, notification_sent
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		RETURNING id, created_at`

	err := r.getDB().QueryRowContext(ctx,
		query,
		alert.AlertID,
		alert.AlertType,
		alert.Severity,
		alert.Category,
		alert.Title,
		alert.Message,
		alert.MetricValue,
		alert.ThresholdValue,
		alert.ServerID,
		alert.AgentID,
		alert.Hostname,
		alert.ActionsAvailable,
		alert.Metadata,
		alert.CooldownUntil,
		alert.NotificationSent,
	).Scan(&alert.ID, &alert.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create alert: %w", err)
	}

	return nil
}

// AcknowledgeAlert marks an alert as acknowledged
func (r *AlertsRepository) AcknowledgeAlert(ctx context.Context, alertID string, acknowledgedBy string) error {
	query := `
		UPDATE system_alerts_history
		SET acknowledged_at = CURRENT_TIMESTAMP
		WHERE alert_id = $1 AND acknowledged_at IS NULL`

	result, err := r.getDB().ExecContext(ctx, query, alertID)
	if err != nil {
		return fmt.Errorf("failed to acknowledge alert: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("alert not found or already acknowledged: %s", alertID)
	}

	return nil
}

// ResolveAlert marks an alert as resolved
func (r *AlertsRepository) ResolveAlert(ctx context.Context, alertID string, method string, resolvedBy string) error {
	query := `
		UPDATE system_alerts_history
		SET
			resolved = TRUE,
			resolved_at = CURRENT_TIMESTAMP,
			resolution_method = $2,
			resolved_by = $3
		WHERE alert_id = $1 AND resolved = FALSE`

	result, err := r.getDB().ExecContext(ctx, query, alertID, method, resolvedBy)
	if err != nil {
		return fmt.Errorf("failed to resolve alert: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("alert not found or already resolved: %s", alertID)
	}

	return nil
}

// GetActiveAlerts retrieves all active (unresolved) alerts
func (r *AlertsRepository) GetActiveAlerts(ctx context.Context) ([]*SystemAlert, error) {
	// Three columns in this table hold NULLs that the Go types cannot represent, and
	// any one of them fails the whole query rather than one row:
	//
	//   alert_id           7376 of 17105 rows -- scanned into a string
	//   actions_available  7401 of 17105 rows -- scanned into json.RawMessage
	//   actions_taken     17105 of 17105 rows -- scanned into json.RawMessage
	//
	// All were written by logNotificationEvent, which supplied neither. This endpoint
	// returned 500 for months and GetAlertHistory failed for EVERY row, because
	// actions_taken is NULL in all of them. Nothing noticed: no part of the interface
	// calls these endpoints.
	//
	// COALESCE in the query rather than nullable Go types: the empty values ('' and
	// '{}') are what those fields mean when absent, the JSON shape the API returns
	// stays unchanged, and no caller has to learn a new nil case. Existing non-NULL
	// actions_available values are already '{}'.
	query := `
		SELECT
			id, COALESCE(alert_id, ''), alert_type, severity, category, title, message,
			metric_value, threshold_value, created_at, acknowledged_at,
			server_id, agent_id, hostname,
			COALESCE(actions_available, '{}'::jsonb), COALESCE(metadata, '{}'::jsonb)
		FROM system_alerts_history
		WHERE resolved = FALSE
		ORDER BY
			CASE severity
				WHEN 'critical' THEN 1
				WHEN 'warning' THEN 2
				ELSE 3
			END,
			created_at DESC`

	rows, err := r.getDB().QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get active alerts: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	var alerts []*SystemAlert
	for rows.Next() {
		alert := &SystemAlert{}
		err := rows.Scan(
			&alert.ID,
			&alert.AlertID,
			&alert.AlertType,
			&alert.Severity,
			&alert.Category,
			&alert.Title,
			&alert.Message,
			&alert.MetricValue,
			&alert.ThresholdValue,
			&alert.CreatedAt,
			&alert.AcknowledgedAt,
			&alert.ServerID,
			&alert.AgentID,
			&alert.Hostname,
			&alert.ActionsAvailable,
			&alert.Metadata,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan alert: %w", err)
		}
		alerts = append(alerts, alert)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to get active alerts: %w", err)
	}

	return alerts, nil
}

// AlertHistoryCount is the number of stored alerts of one severity and category.
type AlertHistoryCount struct {
	Severity string `json:"severity"`
	Category string `json:"category"`
	Count    int    `json:"count"`
}

// CountAlertHistory counts the stored alerts of the last hours.
func (r *AlertsRepository) CountAlertHistory(ctx context.Context, hours int) ([]AlertHistoryCount, error) {
	rows, err := r.getDB().QueryContext(ctx, `
		SELECT COALESCE(severity, ''), COALESCE(category, ''), COUNT(*)
		FROM system_alerts_history
		WHERE created_at > NOW() - make_interval(hours => $1)
		GROUP BY 1, 2`, hours)
	if err != nil {
		return nil, fmt.Errorf("failed to count the alert history: %w", err)
	}
	defer func() { _ = rows.Close() }()
	counts := []AlertHistoryCount{}
	for rows.Next() {
		var c AlertHistoryCount
		if err := rows.Scan(&c.Severity, &c.Category, &c.Count); err != nil {
			return nil, fmt.Errorf("failed to count the alert history: %w", err)
		}
		counts = append(counts, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to count the alert history: %w", err)
	}
	return counts, nil
}

// GetAlertHistory retrieves one page of the alert history with optional filters
func (r *AlertsRepository) GetAlertHistory(ctx context.Context, hours int, category string, severity string, limit, offset int) ([]*SystemAlert, error) {
	// COALESCE for the same three columns as GetActiveAlerts, plus actions_taken,
	// which this query also selects and which is NULL in every row of the table.
	query := `
		SELECT
			id, COALESCE(alert_id, ''), alert_type, severity, category, title, message,
			metric_value, threshold_value, created_at, acknowledged_at,
			resolved_at, resolved, resolution_method, resolved_by,
			server_id, agent_id, hostname,
			COALESCE(actions_available, '{}'::jsonb), COALESCE(actions_taken, '{}'::jsonb),
			COALESCE(metadata, '{}'::jsonb)
		FROM system_alerts_history
		WHERE created_at > CURRENT_TIMESTAMP - INTERVAL '%d hours'`

	args := []interface{}{}
	argCount := 0

	// Build dynamic query
	baseQuery := fmt.Sprintf(query, hours)

	if category != "" {
		argCount++
		baseQuery += fmt.Sprintf(" AND category = $%d", argCount)
		args = append(args, category)
	}

	if severity != "" {
		argCount++
		baseQuery += fmt.Sprintf(" AND severity = $%d", argCount)
		args = append(args, severity)
	}

	baseQuery += fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d OFFSET $%d", argCount+1, argCount+2)
	args = append(args, limit, offset)

	rows, err := r.getDB().QueryContext(ctx, baseQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get alert history: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	var alerts []*SystemAlert
	for rows.Next() {
		alert := &SystemAlert{}
		err := rows.Scan(
			&alert.ID,
			&alert.AlertID,
			&alert.AlertType,
			&alert.Severity,
			&alert.Category,
			&alert.Title,
			&alert.Message,
			&alert.MetricValue,
			&alert.ThresholdValue,
			&alert.CreatedAt,
			&alert.AcknowledgedAt,
			&alert.ResolvedAt,
			&alert.Resolved,
			&alert.ResolutionMethod,
			&alert.ResolvedBy,
			&alert.ServerID,
			&alert.AgentID,
			&alert.Hostname,
			&alert.ActionsAvailable,
			&alert.ActionsTaken,
			&alert.Metadata,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan alert: %w", err)
		}
		alerts = append(alerts, alert)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to get alert history: %w", err)
	}

	return alerts, nil
}

// GetAlertStatistics retrieves aggregated alert statistics
func (r *AlertsRepository) GetAlertStatistics(ctx context.Context) (*AlertStatistics, error) {
	query := `
		SELECT
			last_24h, last_hour, active_critical, active_warning,
			resolved_24h, total_alerts, active_alerts
		FROM alert_statistics`

	stats := &AlertStatistics{}
	err := r.getDB().QueryRowContext(ctx, query).Scan(
		&stats.Last24h,
		&stats.LastHour,
		&stats.ActiveCritical,
		&stats.ActiveWarning,
		&stats.Resolved24h,
		&stats.TotalAlerts,
		&stats.ActiveAlerts,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get alert statistics: %w", err)
	}

	return stats, nil
}

// AutoResolveOldAlerts resolves alerts older than 24 hours (except critical)
func (r *AlertsRepository) AutoResolveOldAlerts(ctx context.Context) error {
	_, err := r.getDB().ExecContext(ctx, "SELECT auto_resolve_old_alerts()")
	if err != nil {
		return fmt.Errorf("failed to auto-resolve old alerts: %w", err)
	}
	return nil
}

// ResolveServerAlerts closes the open alerts of the given types of one server.
func (r *AlertsRepository) ResolveServerAlerts(ctx context.Context, serverID string, alertTypes ...string) error {
	_, err := r.getDB().ExecContext(ctx, `
		UPDATE system_alerts_history
		SET resolved = TRUE, resolved_at = CURRENT_TIMESTAMP, resolution_method = 'recovered'
		WHERE server_id = $1 AND alert_type = ANY($2) AND resolved = FALSE`, serverID, pq.Array(alertTypes))
	return err
}

// CheckAlertCooldown checks if an alert type is in cooldown for the server the
// alert is about (nil: the gateway itself). An outage of one site must not
// keep that of another from being stored.
func (r *AlertsRepository) CheckAlertCooldown(ctx context.Context, alertType string, serverID *string) (bool, error) {
	query := `
		SELECT COUNT(*)
		FROM system_alerts_history
		WHERE alert_type = $1
		AND server_id IS NOT DISTINCT FROM $2
		AND cooldown_until > CURRENT_TIMESTAMP
		AND resolved = FALSE`

	var count int
	err := r.getDB().QueryRowContext(ctx, query, alertType, serverID).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("failed to check cooldown: %w", err)
	}

	return count > 0, nil
}
