-- Migration: Create SLA alerting system
-- Description: SLA threshold monitoring and real-time alerting infrastructure
-- Date: 2025-11-15
-- Version: 0.7.3

-- SLA Rules Table
CREATE TABLE IF NOT EXISTS sla_rules (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    metric_type VARCHAR(50) NOT NULL, -- latency, packet_loss, cpu, memory, connection_count
    metric_table VARCHAR(255) NOT NULL, -- which table to monitor
    threshold_value DECIMAL(10,3) NOT NULL,
    comparison_operator VARCHAR(10) NOT NULL DEFAULT '>', -- >, <, >=, <=, =, !=
    duration_seconds INTEGER NOT NULL DEFAULT 60, -- how long threshold must be exceeded
    severity VARCHAR(20) NOT NULL DEFAULT 'warning', -- critical, warning, info
    enabled BOOLEAN NOT NULL DEFAULT true,
    notification_channels TEXT[], -- email, webhook, slack
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by VARCHAR(255),

    CONSTRAINT valid_metric_type CHECK (
        metric_type IN ('latency', 'packet_loss', 'cpu', 'memory', 'connection_count', 'jitter', 'uptime')
    ),
    CONSTRAINT valid_comparison CHECK (
        comparison_operator IN ('>', '<', '>=', '<=', '=', '!=')
    ),
    CONSTRAINT valid_severity CHECK (
        severity IN ('critical', 'warning', 'info')
    )
);

-- SLA Alert History Table
CREATE TABLE IF NOT EXISTS sla_alerts (
    id SERIAL PRIMARY KEY,
    sla_rule_id INTEGER NOT NULL REFERENCES sla_rules(id) ON DELETE CASCADE,
    triggered_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at TIMESTAMPTZ,
    status VARCHAR(20) NOT NULL DEFAULT 'active', -- active, resolved, acknowledged
    metric_value DECIMAL(10,3) NOT NULL,
    threshold_value DECIMAL(10,3) NOT NULL,
    affected_entity VARCHAR(255), -- server_id, agent_id, etc.
    alert_message TEXT NOT NULL,
    notification_sent BOOLEAN NOT NULL DEFAULT false,
    notification_sent_at TIMESTAMPTZ,
    acknowledged_by VARCHAR(255),
    acknowledged_at TIMESTAMPTZ,
    resolution_notes TEXT,

    CONSTRAINT valid_status CHECK (
        status IN ('active', 'resolved', 'acknowledged', 'suppressed')
    )
);

-- SLA Notification Log Table
CREATE TABLE IF NOT EXISTS sla_notification_log (
    id SERIAL PRIMARY KEY,
    alert_id INTEGER NOT NULL REFERENCES sla_alerts(id) ON DELETE CASCADE,
    channel VARCHAR(50) NOT NULL, -- email, webhook, slack
    recipient VARCHAR(255) NOT NULL,
    sent_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    success BOOLEAN NOT NULL,
    error_message TEXT,
    response_code INTEGER,
    response_body TEXT
);

-- SLA Configuration Table
CREATE TABLE IF NOT EXISTS sla_config (
    id SERIAL PRIMARY KEY,
    config_key VARCHAR(255) NOT NULL UNIQUE,
    config_value TEXT NOT NULL,
    description TEXT,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_by VARCHAR(255)
);

-- Indexes for efficient querying
CREATE INDEX idx_sla_rules_enabled ON sla_rules (enabled) WHERE enabled = true;
CREATE INDEX idx_sla_rules_metric_type ON sla_rules (metric_type);
CREATE INDEX idx_sla_alerts_rule_id ON sla_alerts (sla_rule_id);
CREATE INDEX idx_sla_alerts_status ON sla_alerts (status);
CREATE INDEX idx_sla_alerts_triggered_at ON sla_alerts (triggered_at DESC);
CREATE INDEX idx_sla_alerts_active ON sla_alerts (sla_rule_id, status) WHERE status = 'active';
CREATE INDEX idx_sla_notification_log_alert_id ON sla_notification_log (alert_id);
CREATE INDEX idx_sla_notification_log_sent_at ON sla_notification_log (sent_at DESC);

-- Comments for documentation
COMMENT ON TABLE sla_rules IS 'Configurable SLA monitoring rules with threshold-based alerting';
COMMENT ON TABLE sla_alerts IS 'History of triggered SLA alerts and their resolution status';
COMMENT ON TABLE sla_notification_log IS 'Audit trail of alert notifications sent';
COMMENT ON TABLE sla_config IS 'Global SLA system configuration (email, webhook endpoints, etc.)';

-- Insert default SLA rules
INSERT INTO sla_rules (name, description, metric_type, metric_table, threshold_value, comparison_operator, duration_seconds, severity, notification_channels) VALUES
    ('High Latency Alert', 'Alert when latency exceeds 100ms for 2 minutes', 'latency', 'site_gateway_latency', 100.0, '>', 120, 'warning', ARRAY['email']),
    ('Critical Latency Alert', 'Alert when latency exceeds 200ms for 1 minute', 'latency', 'site_gateway_latency', 200.0, '>', 60, 'critical', ARRAY['email', 'webhook']),
    ('High Packet Loss', 'Alert when packet loss exceeds 5% for 5 minutes', 'packet_loss', 'site_gateway_latency', 5.0, '>', 300, 'warning', ARRAY['email']),
    ('Critical Packet Loss', 'Alert when packet loss exceeds 15%', 'packet_loss', 'site_gateway_latency', 15.0, '>', 60, 'critical', ARRAY['email', 'webhook']),
    ('High CPU Usage', 'Alert when CPU usage exceeds 80% for 5 minutes', 'cpu', 'server_metrics_timeseries', 80.0, '>', 300, 'warning', ARRAY['email']),
    ('Critical CPU Usage', 'Alert when CPU usage exceeds 95%', 'cpu', 'server_metrics_timeseries', 95.0, '>', 60, 'critical', ARRAY['email', 'webhook']),
    ('High Memory Usage', 'Alert when memory usage exceeds 85% for 5 minutes', 'memory', 'server_metrics_timeseries', 85.0, '>', 300, 'warning', ARRAY['email']),
    ('Critical Memory Usage', 'Alert when memory usage exceeds 95%', 'memory', 'server_metrics_timeseries', 95.0, '>', 60, 'critical', ARRAY['email', 'webhook'])
ON CONFLICT DO NOTHING;

-- Insert default SLA configuration
INSERT INTO sla_config (config_key, config_value, description) VALUES
    ('email_recipients', '[]', 'JSON array of email addresses for alert notifications'),
    ('webhook_url', '', 'Webhook URL for alert notifications'),
    ('slack_webhook_url', '', 'Slack webhook URL for alert notifications'),
    ('check_interval_seconds', '60', 'How often to check SLA thresholds (in seconds)'),
    ('alert_cooldown_seconds', '300', 'Minimum time between repeat alerts for same rule (5 minutes)'),
    ('auto_resolve_duration_seconds', '600', 'Auto-resolve alerts if threshold not exceeded for this duration (10 minutes)')
ON CONFLICT (config_key) DO NOTHING;

-- Create view for active alerts
CREATE OR REPLACE VIEW v_active_sla_alerts AS
SELECT
    a.id AS alert_id,
    a.triggered_at,
    a.status,
    a.metric_value,
    a.threshold_value,
    a.affected_entity,
    a.alert_message,
    a.notification_sent,
    r.id AS rule_id,
    r.name AS rule_name,
    r.severity,
    r.metric_type,
    r.comparison_operator,
    r.notification_channels,
    EXTRACT(EPOCH FROM (NOW() - a.triggered_at)) AS duration_seconds
FROM sla_alerts a
JOIN sla_rules r ON a.sla_rule_id = r.id
WHERE a.status IN ('active', 'acknowledged')
ORDER BY
    CASE r.severity
        WHEN 'critical' THEN 1
        WHEN 'warning' THEN 2
        WHEN 'info' THEN 3
    END,
    a.triggered_at DESC;

COMMENT ON VIEW v_active_sla_alerts IS 'Currently active and acknowledged SLA alerts with enriched rule information';

-- Create function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_sla_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create triggers
CREATE TRIGGER trigger_sla_rules_updated_at
    BEFORE UPDATE ON sla_rules
    FOR EACH ROW
    EXECUTE FUNCTION update_sla_updated_at();

CREATE TRIGGER trigger_sla_config_updated_at
    BEFORE UPDATE ON sla_config
    FOR EACH ROW
    EXECUTE FUNCTION update_sla_updated_at();

-- Grant permissions (commented out - role may not exist in all environments)
-- GRANT SELECT, INSERT, UPDATE ON sla_rules TO privycs_app;
-- GRANT SELECT, INSERT, UPDATE ON sla_alerts TO privycs_app;
-- GRANT SELECT, INSERT ON sla_notification_log TO privycs_app;
-- GRANT SELECT, UPDATE ON sla_config TO privycs_app;
-- GRANT SELECT ON v_active_sla_alerts TO privycs_app;
