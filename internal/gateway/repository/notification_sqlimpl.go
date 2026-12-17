package repository

import (
	"context"
	"database/sql"
	"time"
)

// NotificationSQL is the production *sql.DB-backed
// NotificationRepository.
type NotificationSQL struct {
	db *sql.DB
}

// NewNotificationSQL returns a NotificationSQL bound to the given
// *sql.DB.
func NewNotificationSQL(db *sql.DB) *NotificationSQL {
	return &NotificationSQL{db: db}
}

// GetThresholdsRow migrated from
// cmd/gateway/notification_threshold_service.go's GetThresholds. SQL
// preserved (31-col projection). The threshold queries take a user ID; an
// empty one means the system-wide row (user_id NULL), the one the checks read.
func (r *NotificationSQL) GetThresholdsRow(ctx context.Context, userID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			id, COALESCE(user_id, ''), preset_name,
			agent_disconnect_threshold_seconds, agent_reconnect_cooldown_seconds,
			agent_flap_protection_enabled, agent_flap_window_seconds, agent_flap_threshold_count,
			vpn_metrics_stale_threshold_seconds, vpn_metrics_failure_count,
			vpn_high_latency_threshold_ms, vpn_packet_loss_threshold_percent,
			cert_warning_days, cert_critical_days, cert_check_interval_hours,
			cpu_warning_threshold_percent, cpu_critical_threshold_percent,
			memory_warning_threshold_percent, memory_critical_threshold_percent,
			disk_warning_threshold_percent, disk_critical_threshold_percent,
			brute_force_attempt_threshold, brute_force_window_minutes,
			notification_cooldown_minutes, min_severity,
			escalation_enabled, escalation_tier2_count, escalation_tier3_count, escalation_window_minutes,
			event_type_overrides, created_at, updated_at
		FROM notification_thresholds
		WHERE user_id IS NOT DISTINCT FROM NULLIF($1, '')
	`, userID)
}

// InsertThresholdsRow migrated from
// cmd/gateway/notification_threshold_service.go's
// CreateDefaultThresholds. SQL preserved verbatim. The 29 values are
// passed as a variadic args slice (the NotificationThresholds struct
// is package-main).
func (r *NotificationSQL) InsertThresholdsRow(ctx context.Context, args ...interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO notification_thresholds (
			user_id, preset_name,
			agent_disconnect_threshold_seconds, agent_reconnect_cooldown_seconds,
			agent_flap_protection_enabled, agent_flap_window_seconds, agent_flap_threshold_count,
			vpn_metrics_stale_threshold_seconds, vpn_metrics_failure_count,
			vpn_high_latency_threshold_ms, vpn_packet_loss_threshold_percent,
			cert_warning_days, cert_critical_days, cert_check_interval_hours,
			cpu_warning_threshold_percent, cpu_critical_threshold_percent,
			memory_warning_threshold_percent, memory_critical_threshold_percent,
			disk_warning_threshold_percent, disk_critical_threshold_percent,
			brute_force_attempt_threshold, brute_force_window_minutes,
			notification_cooldown_minutes, min_severity,
			escalation_enabled, escalation_tier2_count, escalation_tier3_count, escalation_window_minutes,
			event_type_overrides
		) VALUES (
			NULLIF($1, ''), $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20,
			$21, $22, $23, $24, $25, $26, $27, $28, $29
		)
		RETURNING id, created_at, updated_at
	`, args...)
}

// UpdateThresholds migrated from
// cmd/gateway/notification_threshold_service.go's UpdateThresholds.
// SQL preserved verbatim including updated_at = CURRENT_TIMESTAMP.
func (r *NotificationSQL) UpdateThresholds(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE notification_thresholds SET
			preset_name = $2,
			agent_disconnect_threshold_seconds = $3, agent_reconnect_cooldown_seconds = $4,
			agent_flap_protection_enabled = $5, agent_flap_window_seconds = $6, agent_flap_threshold_count = $7,
			vpn_metrics_stale_threshold_seconds = $8, vpn_metrics_failure_count = $9,
			vpn_high_latency_threshold_ms = $10, vpn_packet_loss_threshold_percent = $11,
			cert_warning_days = $12, cert_critical_days = $13, cert_check_interval_hours = $14,
			cpu_warning_threshold_percent = $15, cpu_critical_threshold_percent = $16,
			memory_warning_threshold_percent = $17, memory_critical_threshold_percent = $18,
			disk_warning_threshold_percent = $19, disk_critical_threshold_percent = $20,
			brute_force_attempt_threshold = $21, brute_force_window_minutes = $22,
			notification_cooldown_minutes = $23, min_severity = $24,
			escalation_enabled = $25, escalation_tier2_count = $26, escalation_tier3_count = $27, escalation_window_minutes = $28,
			event_type_overrides = $29,
			updated_at = CURRENT_TIMESTAMP
		WHERE user_id IS NOT DISTINCT FROM NULLIF($1, '')
	`, args...)
	return err
}

// GetFlapTrackerRow migrated from
// cmd/gateway/notification_threshold_service.go's FlappingDetector
// state load. SQL preserved verbatim.
func (r *NotificationSQL) GetFlapTrackerRow(ctx context.Context, userID, sourceID, sourceType string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT source_id, source_type, event_type, state_changes, first_change_at, last_change_at, is_flapping, flap_suppressed_until
		FROM notification_flap_tracker
		WHERE user_id = $1 AND source_id = $2 AND source_type = $3
	`, userID, sourceID, sourceType)
}

// InsertFlapTracker migrated from
// cmd/gateway/notification_threshold_service.go's new-entry branch.
// SQL preserved verbatim including the state_changes=1 literal and the
// $5,$5 dual use of now.
func (r *NotificationSQL) InsertFlapTracker(ctx context.Context, userID, sourceID, sourceType, eventType string, now time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO notification_flap_tracker (user_id, source_id, source_type, event_type, state_changes, first_change_at, last_change_at)
		VALUES ($1, $2, $3, $4, 1, $5, $5)
	`, userID, sourceID, sourceType, eventType, now)
	return err
}

// ResetFlapTracker migrated from
// cmd/gateway/notification_threshold_service.go's window-expiry reset.
// SQL preserved verbatim.
func (r *NotificationSQL) ResetFlapTracker(ctx context.Context, userID, sourceID string, now time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE notification_flap_tracker
		SET state_changes = 1, first_change_at = $3, last_change_at = $3, is_flapping = false, flap_suppressed_until = NULL
		WHERE user_id = $1 AND source_id = $2
	`, userID, sourceID, now)
	return err
}

// UpdateFlapTracker migrated from
// cmd/gateway/notification_threshold_service.go's increment branch.
// SQL preserved verbatim.
func (r *NotificationSQL) UpdateFlapTracker(ctx context.Context, userID, sourceID string, newCount int, now time.Time, isFlapping bool, suppressUntil interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE notification_flap_tracker
		SET state_changes = $3, last_change_at = $4, is_flapping = $5, flap_suppressed_until = $6
		WHERE user_id = $1 AND source_id = $2
	`, userID, sourceID, newCount, now, isFlapping, suppressUntil)
	return err
}

// DeleteFlapTracker migrated from
// cmd/gateway/notification_threshold_service.go's ClearFlappingState.
// SQL preserved verbatim.
func (r *NotificationSQL) DeleteFlapTracker(ctx context.Context, userID, sourceID, sourceType string) error {
	_, err := r.db.ExecContext(ctx, `
		DELETE FROM notification_flap_tracker
		WHERE user_id = $1 AND source_id = $2 AND source_type = $3
	`, userID, sourceID, sourceType)
	return err
}
