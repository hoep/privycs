-- Notification thresholds become one system-wide setting. The checks always
-- used the thresholds of the oldest admin for everyone; the row with
-- user_id NULL is now the only one they read, and it starts with exactly
-- those values, so what is in effect does not change. Per-user rows stay
-- as they were and are no longer read.
ALTER TABLE notification_thresholds ALTER COLUMN user_id DROP NOT NULL;

-- At most one system row (the unique index on user_id allows any number of
-- NULLs).
CREATE UNIQUE INDEX IF NOT EXISTS idx_notification_thresholds_system
    ON notification_thresholds ((user_id IS NULL)) WHERE user_id IS NULL;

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
    event_type_overrides, created_at, updated_at
)
SELECT
    NULL, t.preset_name,
    t.agent_disconnect_threshold_seconds, t.agent_reconnect_cooldown_seconds,
    t.agent_flap_protection_enabled, t.agent_flap_window_seconds, t.agent_flap_threshold_count,
    t.vpn_metrics_stale_threshold_seconds, t.vpn_metrics_failure_count,
    t.vpn_high_latency_threshold_ms, t.vpn_packet_loss_threshold_percent,
    t.cert_warning_days, t.cert_critical_days, t.cert_check_interval_hours,
    t.cpu_warning_threshold_percent, t.cpu_critical_threshold_percent,
    t.memory_warning_threshold_percent, t.memory_critical_threshold_percent,
    t.disk_warning_threshold_percent, t.disk_critical_threshold_percent,
    t.brute_force_attempt_threshold, t.brute_force_window_minutes,
    t.notification_cooldown_minutes, t.min_severity,
    t.escalation_enabled, t.escalation_tier2_count, t.escalation_tier3_count, t.escalation_window_minutes,
    t.event_type_overrides, NOW(), NOW()
FROM notification_thresholds t
WHERE t.user_id = (SELECT id FROM users WHERE role = 'admin' ORDER BY created_at ASC LIMIT 1)
  AND NOT EXISTS (SELECT 1 FROM notification_thresholds WHERE user_id IS NULL);
-- Without such a row the gateway creates the system row with its defaults on
-- first use, as it did for users before.
