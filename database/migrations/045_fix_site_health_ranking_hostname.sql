-- Migration 045: Fix site health ranking to show agent hostname instead of gateway hostname
-- Purpose: Join to agent_configurations instead of non-existent servers table
-- Author: Claude Code
-- Date: 2025-11-15

-- Drop and recreate view with correct join
DROP VIEW IF EXISTS v_site_health_ranking CASCADE;

-- Recreate view: Site health ranking with system metrics
CREATE VIEW v_site_health_ranking AS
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
        memory_used_percent as memory_usage_percent,  -- FIX: Use correct column name
        time as metrics_timestamp  -- FIX: Column is named 'time' not 'timestamp'
    FROM system_metrics_timeseries  -- FIX: Use system_metrics_timeseries instead of server_metrics_timeseries
    ORDER BY agent_id, time DESC
),
latest_vpn_metrics AS (
    SELECT DISTINCT ON (agent_id, interface_name)
        agent_id,
        connected_peers as active_connections,
        total_peers,
        time as vpn_timestamp
    FROM wireguard_metrics_timeseries
    ORDER BY agent_id, interface_name, time DESC
)
SELECT
    l.agent_id,
    l.gateway_id,
    COALESCE(ac.agent_hostname, l.agent_id) as hostname,  -- Use agent hostname, fallback to agent_id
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
LEFT JOIN agent_configurations ac ON ac.agent_id = l.agent_id  -- FIX: Join to agent_configurations instead of servers
LEFT JOIN latest_system_metrics sm ON sm.agent_id = l.agent_id
LEFT JOIN latest_vpn_metrics vm ON vm.agent_id = l.agent_id;

COMMENT ON VIEW v_site_health_ranking IS 'Agent health ranking based on Gateway connectivity quality - combines latency, system metrics, and VPN load';

-- Migration completed successfully
SELECT 'Migration 045 completed: Fixed site health ranking to show agent hostname and use correct metrics tables' as status;
