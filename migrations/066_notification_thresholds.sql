-- Migration 066: Notification Threshold Configuration
-- Enables per-user configurable notification thresholds for alert triggers
-- Includes presets (relaxed, balanced, aggressive) and flap protection

BEGIN;

-- Notification thresholds table for per-user configuration
CREATE TABLE IF NOT EXISTS notification_thresholds (
    id SERIAL PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL REFERENCES users(id) ON DELETE CASCADE,

    -- Preset selection (null means custom configuration)
    preset_name TEXT DEFAULT 'balanced', -- 'relaxed', 'balanced', 'aggressive', 'custom'

    -- Agent connectivity thresholds
    agent_disconnect_threshold_seconds INTEGER NOT NULL DEFAULT 60,
    agent_reconnect_cooldown_seconds INTEGER NOT NULL DEFAULT 300,
    agent_flap_protection_enabled BOOLEAN NOT NULL DEFAULT true,
    agent_flap_window_seconds INTEGER NOT NULL DEFAULT 300, -- 5 minute window
    agent_flap_threshold_count INTEGER NOT NULL DEFAULT 3, -- 3 state changes = flapping

    -- VPN metrics thresholds
    vpn_metrics_stale_threshold_seconds INTEGER NOT NULL DEFAULT 60,
    vpn_metrics_failure_count INTEGER NOT NULL DEFAULT 3,
    vpn_high_latency_threshold_ms INTEGER NOT NULL DEFAULT 200,
    vpn_packet_loss_threshold_percent INTEGER NOT NULL DEFAULT 10,

    -- Certificate thresholds
    cert_warning_days INTEGER NOT NULL DEFAULT 30,
    cert_critical_days INTEGER NOT NULL DEFAULT 7,
    cert_check_interval_hours INTEGER NOT NULL DEFAULT 24,

    -- System resource thresholds
    cpu_warning_threshold_percent INTEGER NOT NULL DEFAULT 90,
    cpu_critical_threshold_percent INTEGER NOT NULL DEFAULT 95,
    memory_warning_threshold_percent INTEGER NOT NULL DEFAULT 90,
    memory_critical_threshold_percent INTEGER NOT NULL DEFAULT 95,
    disk_warning_threshold_percent INTEGER NOT NULL DEFAULT 85,
    disk_critical_threshold_percent INTEGER NOT NULL DEFAULT 95,

    -- Security thresholds
    brute_force_attempt_threshold INTEGER NOT NULL DEFAULT 5,
    brute_force_window_minutes INTEGER NOT NULL DEFAULT 15,

    -- General notification settings
    notification_cooldown_minutes INTEGER NOT NULL DEFAULT 15,
    min_severity TEXT NOT NULL DEFAULT 'warning', -- 'info', 'warning', 'critical'

    -- Escalation settings
    escalation_enabled BOOLEAN NOT NULL DEFAULT true,
    escalation_tier2_count INTEGER NOT NULL DEFAULT 3, -- events in window for tier 2
    escalation_tier3_count INTEGER NOT NULL DEFAULT 5, -- events in window for tier 3
    escalation_window_minutes INTEGER NOT NULL DEFAULT 15,

    -- Per-event-type overrides (JSON)
    -- Example: {"agent_disconnected": {"enabled": true, "cooldown_minutes": 30}}
    event_type_overrides JSONB NOT NULL DEFAULT '{}',

    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Unique constraint: one threshold config per user
CREATE UNIQUE INDEX IF NOT EXISTS idx_notification_thresholds_user
    ON notification_thresholds(user_id);

-- Index for preset queries
CREATE INDEX IF NOT EXISTS idx_notification_thresholds_preset
    ON notification_thresholds(preset_name);

-- Flap detection tracking table
CREATE TABLE IF NOT EXISTS notification_flap_tracker (
    id SERIAL PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    source_id TEXT NOT NULL, -- agent_id, interface_id, etc.
    source_type TEXT NOT NULL, -- 'agent', 'vpn_interface', 'certificate'
    event_type TEXT NOT NULL,
    state_changes INTEGER NOT NULL DEFAULT 0,
    first_change_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_change_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_flapping BOOLEAN NOT NULL DEFAULT false,
    flap_suppressed_until TIMESTAMP WITH TIME ZONE,

    UNIQUE(user_id, source_id, source_type)
);

-- Index for flap lookups
CREATE INDEX IF NOT EXISTS idx_flap_tracker_lookup
    ON notification_flap_tracker(user_id, source_id, source_type);

-- Index for cleanup of old flap records
CREATE INDEX IF NOT EXISTS idx_flap_tracker_last_change
    ON notification_flap_tracker(last_change_at);

-- Notification event history for escalation tracking
CREATE TABLE IF NOT EXISTS notification_event_history (
    id SERIAL PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    event_type TEXT NOT NULL,
    source_id TEXT NOT NULL,
    severity TEXT NOT NULL,
    escalation_tier INTEGER NOT NULL DEFAULT 1,
    occurred_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    notification_sent BOOLEAN NOT NULL DEFAULT false,
    suppressed_reason TEXT -- 'cooldown', 'flapping', 'min_severity', 'disabled'
);

-- Index for escalation window queries
CREATE INDEX IF NOT EXISTS idx_event_history_escalation
    ON notification_event_history(user_id, event_type, source_id, occurred_at DESC);

-- Index for cleanup
CREATE INDEX IF NOT EXISTS idx_event_history_occurred
    ON notification_event_history(occurred_at);

-- Function to get effective threshold value with preset defaults
CREATE OR REPLACE FUNCTION get_threshold_preset_defaults(preset TEXT)
RETURNS JSONB AS $$
BEGIN
    CASE preset
        WHEN 'relaxed' THEN
            RETURN jsonb_build_object(
                'agent_disconnect_threshold_seconds', 120,
                'agent_reconnect_cooldown_seconds', 600,
                'agent_flap_window_seconds', 600,
                'agent_flap_threshold_count', 5,
                'vpn_metrics_stale_threshold_seconds', 120,
                'vpn_metrics_failure_count', 5,
                'vpn_high_latency_threshold_ms', 300,
                'vpn_packet_loss_threshold_percent', 15,
                'cert_warning_days', 14,
                'cert_critical_days', 3,
                'cpu_warning_threshold_percent', 95,
                'memory_warning_threshold_percent', 95,
                'disk_warning_threshold_percent', 90,
                'brute_force_attempt_threshold', 10,
                'notification_cooldown_minutes', 30,
                'escalation_tier2_count', 5,
                'escalation_tier3_count', 8
            );
        WHEN 'aggressive' THEN
            RETURN jsonb_build_object(
                'agent_disconnect_threshold_seconds', 30,
                'agent_reconnect_cooldown_seconds', 120,
                'agent_flap_window_seconds', 180,
                'agent_flap_threshold_count', 2,
                'vpn_metrics_stale_threshold_seconds', 30,
                'vpn_metrics_failure_count', 2,
                'vpn_high_latency_threshold_ms', 100,
                'vpn_packet_loss_threshold_percent', 5,
                'cert_warning_days', 60,
                'cert_critical_days', 14,
                'cpu_warning_threshold_percent', 80,
                'memory_warning_threshold_percent', 80,
                'disk_warning_threshold_percent', 75,
                'brute_force_attempt_threshold', 3,
                'notification_cooldown_minutes', 5,
                'escalation_tier2_count', 2,
                'escalation_tier3_count', 3
            );
        ELSE -- 'balanced' is default
            RETURN jsonb_build_object(
                'agent_disconnect_threshold_seconds', 60,
                'agent_reconnect_cooldown_seconds', 300,
                'agent_flap_window_seconds', 300,
                'agent_flap_threshold_count', 3,
                'vpn_metrics_stale_threshold_seconds', 60,
                'vpn_metrics_failure_count', 3,
                'vpn_high_latency_threshold_ms', 200,
                'vpn_packet_loss_threshold_percent', 10,
                'cert_warning_days', 30,
                'cert_critical_days', 7,
                'cpu_warning_threshold_percent', 90,
                'memory_warning_threshold_percent', 90,
                'disk_warning_threshold_percent', 85,
                'brute_force_attempt_threshold', 5,
                'notification_cooldown_minutes', 15,
                'escalation_tier2_count', 3,
                'escalation_tier3_count', 5
            );
    END CASE;
END;
$$ LANGUAGE plpgsql IMMUTABLE;

-- Function to apply preset to user thresholds
CREATE OR REPLACE FUNCTION apply_notification_preset(p_user_id VARCHAR(255), p_preset TEXT)
RETURNS VOID AS $$
DECLARE
    v_defaults JSONB;
BEGIN
    v_defaults := get_threshold_preset_defaults(p_preset);

    INSERT INTO notification_thresholds (
        user_id, preset_name,
        agent_disconnect_threshold_seconds, agent_reconnect_cooldown_seconds,
        agent_flap_window_seconds, agent_flap_threshold_count,
        vpn_metrics_stale_threshold_seconds, vpn_metrics_failure_count,
        vpn_high_latency_threshold_ms, vpn_packet_loss_threshold_percent,
        cert_warning_days, cert_critical_days,
        cpu_warning_threshold_percent, memory_warning_threshold_percent,
        disk_warning_threshold_percent, brute_force_attempt_threshold,
        notification_cooldown_minutes, escalation_tier2_count, escalation_tier3_count
    ) VALUES (
        p_user_id, p_preset,
        (v_defaults->>'agent_disconnect_threshold_seconds')::INTEGER,
        (v_defaults->>'agent_reconnect_cooldown_seconds')::INTEGER,
        (v_defaults->>'agent_flap_window_seconds')::INTEGER,
        (v_defaults->>'agent_flap_threshold_count')::INTEGER,
        (v_defaults->>'vpn_metrics_stale_threshold_seconds')::INTEGER,
        (v_defaults->>'vpn_metrics_failure_count')::INTEGER,
        (v_defaults->>'vpn_high_latency_threshold_ms')::INTEGER,
        (v_defaults->>'vpn_packet_loss_threshold_percent')::INTEGER,
        (v_defaults->>'cert_warning_days')::INTEGER,
        (v_defaults->>'cert_critical_days')::INTEGER,
        (v_defaults->>'cpu_warning_threshold_percent')::INTEGER,
        (v_defaults->>'memory_warning_threshold_percent')::INTEGER,
        (v_defaults->>'disk_warning_threshold_percent')::INTEGER,
        (v_defaults->>'brute_force_attempt_threshold')::INTEGER,
        (v_defaults->>'notification_cooldown_minutes')::INTEGER,
        (v_defaults->>'escalation_tier2_count')::INTEGER,
        (v_defaults->>'escalation_tier3_count')::INTEGER
    )
    ON CONFLICT (user_id) DO UPDATE SET
        preset_name = p_preset,
        agent_disconnect_threshold_seconds = (v_defaults->>'agent_disconnect_threshold_seconds')::INTEGER,
        agent_reconnect_cooldown_seconds = (v_defaults->>'agent_reconnect_cooldown_seconds')::INTEGER,
        agent_flap_window_seconds = (v_defaults->>'agent_flap_window_seconds')::INTEGER,
        agent_flap_threshold_count = (v_defaults->>'agent_flap_threshold_count')::INTEGER,
        vpn_metrics_stale_threshold_seconds = (v_defaults->>'vpn_metrics_stale_threshold_seconds')::INTEGER,
        vpn_metrics_failure_count = (v_defaults->>'vpn_metrics_failure_count')::INTEGER,
        vpn_high_latency_threshold_ms = (v_defaults->>'vpn_high_latency_threshold_ms')::INTEGER,
        vpn_packet_loss_threshold_percent = (v_defaults->>'vpn_packet_loss_threshold_percent')::INTEGER,
        cert_warning_days = (v_defaults->>'cert_warning_days')::INTEGER,
        cert_critical_days = (v_defaults->>'cert_critical_days')::INTEGER,
        cpu_warning_threshold_percent = (v_defaults->>'cpu_warning_threshold_percent')::INTEGER,
        memory_warning_threshold_percent = (v_defaults->>'memory_warning_threshold_percent')::INTEGER,
        disk_warning_threshold_percent = (v_defaults->>'disk_warning_threshold_percent')::INTEGER,
        brute_force_attempt_threshold = (v_defaults->>'brute_force_attempt_threshold')::INTEGER,
        notification_cooldown_minutes = (v_defaults->>'notification_cooldown_minutes')::INTEGER,
        escalation_tier2_count = (v_defaults->>'escalation_tier2_count')::INTEGER,
        escalation_tier3_count = (v_defaults->>'escalation_tier3_count')::INTEGER,
        updated_at = CURRENT_TIMESTAMP;
END;
$$ LANGUAGE plpgsql;

-- Cleanup function for old event history (keeps 7 days)
CREATE OR REPLACE FUNCTION cleanup_notification_event_history()
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    DELETE FROM notification_event_history
    WHERE occurred_at < CURRENT_TIMESTAMP - INTERVAL '7 days';
    GET DIAGNOSTICS deleted_count = ROW_COUNT;

    -- Also cleanup stale flap tracker entries
    DELETE FROM notification_flap_tracker
    WHERE last_change_at < CURRENT_TIMESTAMP - INTERVAL '1 day';

    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

-- Trigger to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_notification_thresholds_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_notification_thresholds_updated ON notification_thresholds;
CREATE TRIGGER trg_notification_thresholds_updated
    BEFORE UPDATE ON notification_thresholds
    FOR EACH ROW
    EXECUTE FUNCTION update_notification_thresholds_timestamp();

-- Grant permissions to application roles
GRANT SELECT, INSERT, UPDATE, DELETE ON notification_thresholds TO privycs_app_write;
GRANT SELECT, INSERT, UPDATE, DELETE ON notification_flap_tracker TO privycs_app_write;
GRANT SELECT, INSERT, UPDATE, DELETE ON notification_event_history TO privycs_app_write;
GRANT USAGE, SELECT ON SEQUENCE notification_thresholds_id_seq TO privycs_app_write;
GRANT USAGE, SELECT ON SEQUENCE notification_flap_tracker_id_seq TO privycs_app_write;
GRANT USAGE, SELECT ON SEQUENCE notification_event_history_id_seq TO privycs_app_write;

-- Read-only access
GRANT SELECT ON notification_thresholds TO privycs_app_read;
GRANT SELECT ON notification_flap_tracker TO privycs_app_read;
GRANT SELECT ON notification_event_history TO privycs_app_read;

COMMIT;
