-- Migration 044: Rename server_client_latency to site_gateway_latency
-- Purpose: Fix terminology - measures Site/Agent connectivity TO Gateway server
-- Author: Claude Code
-- Date: 2025-11-14

-- Drop existing views that depend on the table
DROP MATERIALIZED VIEW IF EXISTS v_server_health_ranking CASCADE;
DROP VIEW IF EXISTS v_latest_server_latency CASCADE;

-- Rename the main table
ALTER TABLE server_client_latency RENAME TO site_gateway_latency;

-- Rename indexes
ALTER INDEX idx_server_client_latency_agent_server RENAME TO idx_site_gateway_latency_agent_site;
ALTER INDEX idx_server_client_latency_timestamp RENAME TO idx_site_gateway_latency_timestamp;
ALTER INDEX idx_server_client_latency_agent_timestamp RENAME TO idx_site_gateway_latency_agent_timestamp;

-- Rename columns for clarity
ALTER TABLE site_gateway_latency RENAME COLUMN server_id TO gateway_id;
ALTER TABLE site_gateway_latency RENAME COLUMN server_endpoint TO gateway_endpoint;

-- Add comment to table explaining what it measures
COMMENT ON TABLE site_gateway_latency IS 'Network latency measurements from Sites (Agents) TO Gateway server - measures Agent→Gateway connectivity quality';
COMMENT ON COLUMN site_gateway_latency.agent_id IS 'VPN Site/Agent ID performing the measurement';
COMMENT ON COLUMN site_gateway_latency.gateway_id IS 'Gateway server ID being measured (e.g., gateway.privycs.com)';
COMMENT ON COLUMN site_gateway_latency.hostname IS 'Gateway hostname';
COMMENT ON COLUMN site_gateway_latency.latency_ms IS 'Round-trip latency in milliseconds';
COMMENT ON COLUMN site_gateway_latency.packet_loss_percent IS 'Packet loss percentage (0-100)';
COMMENT ON COLUMN site_gateway_latency.measurement_type IS 'Measurement method: icmp_ping or tcp_connect';

-- Recreate view: Latest latency per agent
CREATE OR REPLACE VIEW v_latest_site_gateway_latency AS
SELECT DISTINCT ON (agent_id, gateway_id)
    agent_id,
    gateway_id,
    hostname,
    latency_ms,
    min_latency_ms,
    max_latency_ms,
    avg_latency_ms,
    jitter_ms,
    packet_loss_percent,
    packets_sent,
    packets_received,
    measurement_type,
    measurement_success,
    gateway_endpoint,
    protocol,
    timestamp
FROM site_gateway_latency
WHERE measurement_success = true
ORDER BY agent_id, gateway_id, timestamp DESC;

COMMENT ON VIEW v_latest_site_gateway_latency IS 'Latest successful latency measurement for each Site→Gateway pair';

-- Recreate materialized view: Site health ranking with system metrics
CREATE MATERIALIZED VIEW v_site_health_ranking AS
WITH latest_latency AS (
    SELECT DISTINCT ON (agent_id, gateway_id)
        agent_id,
        gateway_id,
        latency_ms,
        packet_loss_percent,
        timestamp as latency_timestamp
    FROM site_gateway_latency
    WHERE measurement_success = true
    ORDER BY agent_id, gateway_id, timestamp DESC
),
latest_system_metrics AS (
    SELECT DISTINCT ON (agent_id)
        agent_id,
        cpu_usage_percent,
        memory_usage_percent,
        timestamp as metrics_timestamp
    FROM agent_system_metrics
    ORDER BY agent_id, timestamp DESC
),
latest_vpn_metrics AS (
    SELECT DISTINCT ON (agent_id)
        agent_id,
        active_connections,
        total_peers,
        timestamp as vpn_timestamp
    FROM agent_vpn_metrics
    ORDER BY agent_id, timestamp DESC
)
SELECT
    l.agent_id,
    l.gateway_id,
    s.hostname,
    l.latency_ms,
    l.packet_loss_percent,
    COALESCE(sm.cpu_usage_percent, 0) as cpu_usage_percent,
    COALESCE(sm.memory_usage_percent, 0) as memory_usage_percent,
    COALESCE(vm.active_connections, 0) as vpn_active_connections,
    COALESCE(vm.total_peers, 0) as vpn_total_peers,
    -- Weighted health score calculation (lower is better)
    -- Formula: Latency(40%) + CPU(20%) + Memory(20%) + Connections(10%) + PacketLoss(10%)
    (
        (l.latency_ms / 2.0) * 0.40 +                                    -- Latency score (normalized)
        COALESCE(sm.cpu_usage_percent, 0) * 0.20 +                      -- CPU score
        COALESCE(sm.memory_usage_percent, 0) * 0.20 +                   -- Memory score
        CASE
            WHEN COALESCE(vm.total_peers, 0) > 0
            THEN (COALESCE(vm.active_connections, 0)::float / vm.total_peers * 100) * 0.10
            ELSE 0
        END +                                                             -- Connection load score
        l.packet_loss_percent * 0.10                                     -- Packet loss score
    ) as health_score,
    -- Connection quality status
    CASE
        WHEN l.latency_ms < 50 AND l.packet_loss_percent < 1 AND COALESCE(sm.cpu_usage_percent, 0) < 70 THEN 'optimal'
        WHEN l.latency_ms < 100 AND l.packet_loss_percent < 3 AND COALESCE(sm.cpu_usage_percent, 0) < 85 THEN 'good'
        WHEN l.latency_ms < 200 AND l.packet_loss_percent < 10 THEN 'degraded'
        ELSE 'poor'
    END as status,
    -- Ranking position (1 = best)
    RANK() OVER (PARTITION BY l.gateway_id ORDER BY
        (l.latency_ms / 2.0) * 0.40 +
        COALESCE(sm.cpu_usage_percent, 0) * 0.20 +
        COALESCE(sm.memory_usage_percent, 0) * 0.20 +
        CASE
            WHEN COALESCE(vm.total_peers, 0) > 0
            THEN (COALESCE(vm.active_connections, 0)::float / vm.total_peers * 100) * 0.10
            ELSE 0
        END +
        l.packet_loss_percent * 0.10
    ASC) as rank,
    l.latency_timestamp,
    COALESCE(sm.metrics_timestamp, l.latency_timestamp) as last_updated
FROM latest_latency l
LEFT JOIN servers s ON s.id = l.agent_id
LEFT JOIN latest_system_metrics sm ON sm.agent_id = l.agent_id
LEFT JOIN latest_vpn_metrics vm ON vm.agent_id = l.agent_id
ORDER BY rank ASC;

COMMENT ON MATERIALIZED VIEW v_site_health_ranking IS 'Site health ranking based on Gateway connectivity quality - combines latency, system metrics, and VPN load';

-- Create index on materialized view for fast lookups
CREATE INDEX idx_site_health_ranking_agent ON v_site_health_ranking(agent_id);
CREATE INDEX idx_site_health_ranking_gateway ON v_site_health_ranking(gateway_id);
CREATE INDEX idx_site_health_ranking_rank ON v_site_health_ranking(rank);

-- Note: No role grants - roles vary by environment
-- GRANT SELECT ON site_gateway_latency TO privycs_app;
-- GRANT SELECT ON v_latest_site_gateway_latency TO privycs_app;
-- GRANT SELECT ON v_site_health_ranking TO privycs_app;

-- Migration completed successfully
SELECT 'Migration 044 completed: Renamed server_client_latency to site_gateway_latency with correct terminology' as status;
