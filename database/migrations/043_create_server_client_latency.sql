-- Migration: Create server_client_latency table
-- Description: Stores latency measurements between agents and gateway servers for intelligent server selection
-- Date: 2025-11-14
-- Version: 0.7.1.232

-- Server Client Latency Table
CREATE TABLE IF NOT EXISTS server_client_latency (
    timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    agent_id VARCHAR(255) NOT NULL,
    server_id VARCHAR(255) NOT NULL,
    hostname VARCHAR(255) NOT NULL DEFAULT 'unknown',

    -- Latency Metrics
    latency_ms DECIMAL(10,3) NOT NULL CHECK (latency_ms >= 0),
    min_latency_ms DECIMAL(10,3) DEFAULT NULL,
    max_latency_ms DECIMAL(10,3) DEFAULT NULL,
    avg_latency_ms DECIMAL(10,3) DEFAULT NULL,
    jitter_ms DECIMAL(10,3) DEFAULT 0.0,

    -- Connection Quality Metrics
    packet_loss_percent DECIMAL(5,2) DEFAULT 0.0 CHECK (packet_loss_percent >= 0 AND packet_loss_percent <= 100),
    packets_sent INTEGER DEFAULT 0,
    packets_received INTEGER DEFAULT 0,

    -- Measurement Metadata
    measurement_type VARCHAR(50) NOT NULL DEFAULT 'icmp_ping',
    measurement_duration_ms INTEGER DEFAULT 0,
    measurement_success BOOLEAN NOT NULL DEFAULT true,
    error_message TEXT,

    -- Network Information
    server_endpoint VARCHAR(255),
    protocol VARCHAR(10) DEFAULT 'icmp',

    PRIMARY KEY (timestamp, agent_id, server_id)
);

-- Indexes for efficient querying
CREATE INDEX idx_server_client_latency_agent_time
    ON server_client_latency (agent_id, timestamp DESC);

CREATE INDEX idx_server_client_latency_server_time
    ON server_client_latency (server_id, timestamp DESC);

CREATE INDEX idx_server_client_latency_time
    ON server_client_latency (timestamp DESC);

CREATE INDEX idx_server_client_latency_latency
    ON server_client_latency (latency_ms);

CREATE INDEX idx_server_client_latency_agent_server
    ON server_client_latency (agent_id, server_id, timestamp DESC);

-- Hypertable for time-series data (if using TimescaleDB)
-- SELECT create_hypertable('server_client_latency', 'timestamp', if_not_exists => TRUE);

-- Retention policy (optional - keep 30 days of data)
-- SELECT add_retention_policy('server_client_latency', INTERVAL '30 days', if_not_exists => TRUE);

-- Add comments for documentation
COMMENT ON TABLE server_client_latency IS 'Stores latency measurements between agents and gateway servers for intelligent routing and load balancing';
COMMENT ON COLUMN server_client_latency.timestamp IS 'Timestamp when latency measurement was taken';
COMMENT ON COLUMN server_client_latency.agent_id IS 'Unique identifier for the agent performing measurement';
COMMENT ON COLUMN server_client_latency.server_id IS 'Unique identifier for the target gateway server';
COMMENT ON COLUMN server_client_latency.hostname IS 'Hostname of the target server';
COMMENT ON COLUMN server_client_latency.latency_ms IS 'Round-trip latency in milliseconds';
COMMENT ON COLUMN server_client_latency.min_latency_ms IS 'Minimum latency observed in measurement window';
COMMENT ON COLUMN server_client_latency.max_latency_ms IS 'Maximum latency observed in measurement window';
COMMENT ON COLUMN server_client_latency.avg_latency_ms IS 'Average latency over measurement window';
COMMENT ON COLUMN server_client_latency.jitter_ms IS 'Latency variance (jitter) in milliseconds';
COMMENT ON COLUMN server_client_latency.packet_loss_percent IS 'Percentage of packets lost during measurement';
COMMENT ON COLUMN server_client_latency.packets_sent IS 'Number of packets sent during measurement';
COMMENT ON COLUMN server_client_latency.packets_received IS 'Number of packets successfully received';
COMMENT ON COLUMN server_client_latency.measurement_type IS 'Type of measurement: icmp_ping, http_ping, tcp_connect, udp_probe';
COMMENT ON COLUMN server_client_latency.measurement_duration_ms IS 'Total duration of measurement in milliseconds';
COMMENT ON COLUMN server_client_latency.measurement_success IS 'Whether measurement completed successfully';
COMMENT ON COLUMN server_client_latency.error_message IS 'Error details if measurement failed';
COMMENT ON COLUMN server_client_latency.server_endpoint IS 'Server endpoint used for measurement (IP:port)';
COMMENT ON COLUMN server_client_latency.protocol IS 'Network protocol used: icmp, http, tcp, udp';

-- Create aggregated view for latest latency by agent and server
CREATE OR REPLACE VIEW v_latest_server_latency AS
SELECT DISTINCT ON (agent_id, server_id)
    agent_id,
    server_id,
    hostname,
    timestamp,
    latency_ms,
    avg_latency_ms,
    jitter_ms,
    packet_loss_percent,
    measurement_success
FROM server_client_latency
ORDER BY agent_id, server_id, timestamp DESC;

COMMENT ON VIEW v_latest_server_latency IS 'Latest latency measurement for each agent-server pair';

-- Create aggregated view for server health ranking
CREATE OR REPLACE VIEW v_server_health_ranking AS
WITH latest_latency AS (
    SELECT DISTINCT ON (agent_id, server_id)
        agent_id,
        server_id,
        hostname,
        latency_ms,
        packet_loss_percent
    FROM server_client_latency
    WHERE timestamp >= NOW() - INTERVAL '5 minutes'
        AND measurement_success = true
    ORDER BY agent_id, server_id, timestamp DESC
),
latest_server_metrics AS (
    SELECT DISTINCT ON (server_id)
        server_id,
        hostname,
        cpu_usage_percent,
        memory_usage_percent,
        vpn_active_connections,
        vpn_total_peers
    FROM server_metrics_timeseries
    WHERE timestamp >= NOW() - INTERVAL '5 minutes'
    ORDER BY server_id, timestamp DESC
)
SELECT
    ll.agent_id,
    ll.server_id,
    ll.hostname,
    ll.latency_ms,
    ll.packet_loss_percent,
    sm.cpu_usage_percent,
    sm.memory_usage_percent,
    sm.vpn_active_connections,
    sm.vpn_total_peers,
    -- Weighted health score (0-100, lower is better)
    -- Latency: 40%, CPU: 20%, Memory: 20%, Connection load: 10%, Packet loss: 10%
    (
        (LEAST(ll.latency_ms / 2.0, 100) * 0.40) +
        (sm.cpu_usage_percent * 0.20) +
        (sm.memory_usage_percent * 0.20) +
        (CASE WHEN sm.vpn_total_peers > 0
            THEN (sm.vpn_active_connections::DECIMAL / sm.vpn_total_peers * 100) * 0.10
            ELSE 0 END) +
        (ll.packet_loss_percent * 0.10)
    ) AS health_score
FROM latest_latency ll
LEFT JOIN latest_server_metrics sm ON ll.server_id = sm.server_id
ORDER BY health_score ASC;

COMMENT ON VIEW v_server_health_ranking IS 'Server health ranking based on weighted score combining latency, resource usage, and connection load';

-- Grant permissions (commented out - role may not exist in all environments)
-- GRANT SELECT, INSERT, UPDATE, DELETE ON server_client_latency TO privycs_app;
-- GRANT SELECT ON v_latest_server_latency TO privycs_app;
-- GRANT SELECT ON v_server_health_ranking TO privycs_app;
