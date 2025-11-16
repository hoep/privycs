-- Migration: Create data retention policies table
-- Description: Stores configurable retention periods for different data tables and aggregation tiers
-- Date: 2025-11-15
-- Version: 0.7.2

-- Data Retention Policies Table
CREATE TABLE IF NOT EXISTS data_retention_policies (
    id SERIAL PRIMARY KEY,
    table_name VARCHAR(255) NOT NULL UNIQUE,
    retention_days INTEGER NOT NULL CHECK (retention_days > 0),
    aggregation_tier VARCHAR(50) NOT NULL DEFAULT 'raw',
    enabled BOOLEAN NOT NULL DEFAULT true,
    description TEXT,
    last_cleanup_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT valid_aggregation_tier CHECK (
        aggregation_tier IN ('raw', '1min', '5min', 'hourly', 'daily', 'weekly', 'monthly')
    )
);

-- Index for fast lookups
CREATE INDEX idx_retention_policies_table_name
    ON data_retention_policies (table_name);

CREATE INDEX idx_retention_policies_enabled
    ON data_retention_policies (enabled) WHERE enabled = true;

-- Add comments for documentation
COMMENT ON TABLE data_retention_policies IS 'Configurable retention policies for time-series data tables';
COMMENT ON COLUMN data_retention_policies.table_name IS 'Name of the database table this policy applies to';
COMMENT ON COLUMN data_retention_policies.retention_days IS 'Number of days to retain data before cleanup';
COMMENT ON COLUMN data_retention_policies.aggregation_tier IS 'Data aggregation level: raw, 1min, 5min, hourly, daily, weekly, monthly';
COMMENT ON COLUMN data_retention_policies.enabled IS 'Whether this retention policy is active';
COMMENT ON COLUMN data_retention_policies.description IS 'Human-readable description of what data this table stores';
COMMENT ON COLUMN data_retention_policies.last_cleanup_at IS 'Timestamp of last cleanup execution';
COMMENT ON COLUMN data_retention_policies.created_at IS 'Timestamp when policy was created';
COMMENT ON COLUMN data_retention_policies.updated_at IS 'Timestamp when policy was last updated';

-- Insert default retention policies for existing tables
INSERT INTO data_retention_policies (table_name, retention_days, aggregation_tier, description) VALUES
    -- Site Gateway Latency (raw and aggregated)
    ('site_gateway_latency', 7, 'raw', 'Raw latency measurements between sites and gateway (1 week)'),
    ('site_gateway_latency_1min', 30, '1min', '1-minute aggregated latency data (30 days)'),
    ('site_gateway_latency_5min', 90, '5min', '5-minute aggregated latency data (90 days)'),
    ('site_gateway_latency_hourly', 365, 'hourly', 'Hourly aggregated latency data (1 year)'),
    ('site_gateway_latency_daily', 730, 'daily', 'Daily aggregated latency data (2 years)'),

    -- Peer Metrics (raw and aggregated)
    ('peer_metrics_timeseries', 7, 'raw', 'Raw peer connection metrics (1 week)'),
    ('peer_metrics_1min', 30, '1min', '1-minute aggregated peer metrics (30 days)'),
    ('peer_metrics_5min', 90, '5min', '5-minute aggregated peer metrics (90 days)'),
    ('peer_metrics_hourly', 365, 'hourly', 'Hourly aggregated peer metrics (1 year)'),
    ('peer_metrics_daily', 730, 'daily', 'Daily aggregated peer metrics (2 years)'),

    -- Server Metrics
    ('server_metrics_timeseries', 7, 'raw', 'Raw server resource metrics (1 week)'),
    ('server_metrics_1min', 30, '1min', '1-minute aggregated server metrics (30 days)'),
    ('server_metrics_5min', 90, '5min', '5-minute aggregated server metrics (90 days)'),
    ('server_metrics_hourly', 365, 'hourly', 'Hourly aggregated server metrics (1 year)'),
    ('server_metrics_daily', 730, 'daily', 'Daily aggregated server metrics (2 years)'),

    -- VPN Metrics
    ('vpn_metrics', 30, 'raw', 'VPN connection events and metrics (30 days)'),

    -- Security Events
    ('security_events', 90, 'raw', 'Security events and alerts (90 days)'),
    ('crowdsec_metrics', 90, 'raw', 'CrowdSec security metrics (90 days)'),
    ('suricata_alerts', 90, 'raw', 'Suricata intrusion detection alerts (90 days)'),

    -- Audit Logs (longer retention for compliance)
    ('audit_log', 730, 'raw', 'Audit trail for all system actions (2 years)')
ON CONFLICT (table_name) DO NOTHING;

-- Create storage usage statistics view
CREATE OR REPLACE VIEW v_storage_usage_by_table AS
SELECT
    schemaname,
    tablename,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) AS total_size,
    pg_total_relation_size(schemaname||'.'||tablename) AS total_bytes,
    pg_size_pretty(pg_relation_size(schemaname||'.'||tablename)) AS table_size,
    pg_relation_size(schemaname||'.'||tablename) AS table_bytes,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename) - pg_relation_size(schemaname||'.'||tablename)) AS indexes_size,
    (pg_total_relation_size(schemaname||'.'||tablename) - pg_relation_size(schemaname||'.'||tablename)) AS indexes_bytes
FROM pg_tables
WHERE schemaname NOT IN ('pg_catalog', 'information_schema')
ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC;

COMMENT ON VIEW v_storage_usage_by_table IS 'Database storage usage breakdown by table including indexes';

-- Create retention policy compliance view (shows how much data should be cleaned up)
CREATE OR REPLACE VIEW v_retention_policy_compliance AS
WITH table_counts AS (
    SELECT
        'site_gateway_latency' AS table_name,
        COUNT(*) AS total_rows,
        COUNT(*) FILTER (WHERE timestamp < NOW() - (SELECT retention_days * INTERVAL '1 day' FROM data_retention_policies WHERE table_name = 'site_gateway_latency')) AS rows_to_cleanup,
        MIN(timestamp) AS oldest_record,
        MAX(timestamp) AS newest_record
    FROM site_gateway_latency
    UNION ALL
    SELECT
        'peer_metrics_timeseries',
        COUNT(*),
        COUNT(*) FILTER (WHERE timestamp < NOW() - (SELECT retention_days * INTERVAL '1 day' FROM data_retention_policies WHERE table_name = 'peer_metrics_timeseries')),
        MIN(timestamp),
        MAX(timestamp)
    FROM peer_metrics_timeseries
    UNION ALL
    SELECT
        'server_metrics_timeseries',
        COUNT(*),
        COUNT(*) FILTER (WHERE timestamp < NOW() - (SELECT retention_days * INTERVAL '1 day' FROM data_retention_policies WHERE table_name = 'server_metrics_timeseries')),
        MIN(timestamp),
        MAX(timestamp)
    FROM server_metrics_timeseries
)
SELECT
    tc.table_name,
    drp.retention_days,
    drp.aggregation_tier,
    tc.total_rows,
    tc.rows_to_cleanup,
    ROUND((tc.rows_to_cleanup::DECIMAL / NULLIF(tc.total_rows, 0) * 100), 2) AS cleanup_percentage,
    tc.oldest_record,
    tc.newest_record,
    drp.last_cleanup_at,
    drp.enabled
FROM table_counts tc
JOIN data_retention_policies drp ON tc.table_name = drp.table_name
WHERE drp.enabled = true
ORDER BY tc.rows_to_cleanup DESC;

COMMENT ON VIEW v_retention_policy_compliance IS 'Shows retention policy compliance status and cleanup statistics for each table';

-- Create function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_retention_policy_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger to auto-update updated_at
CREATE TRIGGER trigger_update_retention_policy_timestamp
    BEFORE UPDATE ON data_retention_policies
    FOR EACH ROW
    EXECUTE FUNCTION update_retention_policy_updated_at();

COMMENT ON FUNCTION update_retention_policy_updated_at IS 'Automatically updates the updated_at timestamp when retention policy is modified';

-- Grant permissions (commented out - role may not exist in all environments)
-- GRANT SELECT, INSERT, UPDATE ON data_retention_policies TO privycs_app;
-- GRANT SELECT ON v_storage_usage_by_table TO privycs_app;
-- GRANT SELECT ON v_retention_policy_compliance TO privycs_app;
