-- Migration: Create daily aggregation tables for all metrics types
-- Version: 0.6.3.50
-- Description: Adds daily aggregation tier for improved performance on 1M/1Y time ranges

-- ============================================================================
-- SECURITY METRICS DAILY TABLES
-- ============================================================================

-- Security Metrics Common (CrowdSec + Suricata combined)
CREATE TABLE IF NOT EXISTS security_metrics_common_daily (
    time TIMESTAMPTZ NOT NULL,
    agent_id TEXT NOT NULL,
    source TEXT NOT NULL,
    alerts_generated INTEGER,
    events_processed_total BIGINT,
    events_processed_ok BIGINT,
    events_processed_failed BIGINT,
    processing_success_rate NUMERIC(5,2),
    memory_usage_mb INTEGER,
    cpu_usage_percent NUMERIC(5,2),
    active_threats INTEGER,
    block_decisions_total INTEGER,
    collection_duration_ms INTEGER,
    PRIMARY KEY (time, agent_id, source)
);

CREATE INDEX IF NOT EXISTS idx_security_common_daily_agent_time
    ON security_metrics_common_daily (agent_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_security_common_daily_source_time
    ON security_metrics_common_daily (source, time DESC);

-- Security Metrics Source Specific
CREATE TABLE IF NOT EXISTS security_metrics_source_specific_daily (
    time TIMESTAMPTZ NOT NULL,
    agent_id TEXT NOT NULL,
    source TEXT NOT NULL,
    decisions_added INTEGER,
    decisions_deleted INTEGER,
    drop_rate NUMERIC(5,2),
    avg_event_processing_time_ms INTEGER,
    parser_hits INTEGER,
    scenarios_triggered INTEGER,
    PRIMARY KEY (time, agent_id, source)
);

CREATE INDEX IF NOT EXISTS idx_security_source_daily_agent_time
    ON security_metrics_source_specific_daily (agent_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_security_source_daily_source_time
    ON security_metrics_source_specific_daily (source, time DESC);

-- CrowdSec Metrics
CREATE TABLE IF NOT EXISTS crowdsec_metrics_daily (
    time TIMESTAMPTZ NOT NULL,
    agent_id TEXT NOT NULL,
    alerts_total INTEGER,
    decisions_active INTEGER,
    decisions_total INTEGER,
    local_api_decisions_count INTEGER,
    parsers_count INTEGER,
    scenarios_count INTEGER,
    alerts_rate NUMERIC(10,2),
    machine_id TEXT,
    version TEXT,
    PRIMARY KEY (time, agent_id)
);

CREATE INDEX IF NOT EXISTS idx_crowdsec_daily_agent_time
    ON crowdsec_metrics_daily (agent_id, time DESC);

-- ============================================================================
-- NETWORK METRICS DAILY TABLES
-- ============================================================================

-- Network Metrics
CREATE TABLE IF NOT EXISTS network_metrics_daily (
    time TIMESTAMPTZ NOT NULL,
    agent_id TEXT NOT NULL,
    interface_name TEXT NOT NULL,
    bytes_sent BIGINT,
    bytes_recv BIGINT,
    packets_sent BIGINT,
    packets_recv BIGINT,
    errors_in INTEGER,
    errors_out INTEGER,
    drops_in INTEGER,
    drops_out INTEGER,
    PRIMARY KEY (time, agent_id, interface_name)
);

CREATE INDEX IF NOT EXISTS idx_network_daily_agent_time
    ON network_metrics_daily (agent_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_network_daily_interface_time
    ON network_metrics_daily (interface_name, time DESC);

-- ============================================================================
-- PEER TRAFFIC METRICS DAILY TABLES
-- ============================================================================

-- Peer Traffic Metrics
CREATE TABLE IF NOT EXISTS peer_traffic_metrics_daily (
    time TIMESTAMPTZ NOT NULL,
    server_id TEXT NOT NULL,
    peer_public_key TEXT NOT NULL,
    interface_name TEXT NOT NULL,
    transfer_rx BIGINT,
    transfer_tx BIGINT,
    latest_handshake TIMESTAMPTZ,
    PRIMARY KEY (time, server_id, peer_public_key, interface_name)
);

CREATE INDEX IF NOT EXISTS idx_peer_traffic_daily_server_time
    ON peer_traffic_metrics_daily (server_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_peer_traffic_daily_peer_time
    ON peer_traffic_metrics_daily (peer_public_key, time DESC);
CREATE INDEX IF NOT EXISTS idx_peer_traffic_daily_interface_time
    ON peer_traffic_metrics_daily (interface_name, time DESC);

-- ============================================================================
-- SERVER METRICS DAILY TABLES
-- ============================================================================

-- Server Metrics
CREATE TABLE IF NOT EXISTS server_metrics_daily (
    time TIMESTAMPTZ NOT NULL,
    server_id TEXT NOT NULL,
    interface_name TEXT NOT NULL,
    peers_connected INTEGER,
    peers_total INTEGER,
    transfer_rx BIGINT,
    transfer_tx BIGINT,
    avg_latency_ms NUMERIC(10,2),
    PRIMARY KEY (time, server_id, interface_name)
);

CREATE INDEX IF NOT EXISTS idx_server_daily_server_time
    ON server_metrics_daily (server_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_server_daily_interface_time
    ON server_metrics_daily (interface_name, time DESC);

-- ============================================================================
-- SYSTEM METRICS DAILY TABLES
-- ============================================================================

-- System Metrics
CREATE TABLE IF NOT EXISTS system_metrics_daily (
    time TIMESTAMPTZ NOT NULL,
    agent_id TEXT NOT NULL,
    cpu_usage_percent NUMERIC(5,2),
    memory_usage_percent NUMERIC(5,2),
    memory_available_mb BIGINT,
    memory_total_mb BIGINT,
    disk_usage_percent NUMERIC(5,2),
    disk_available_gb BIGINT,
    disk_total_gb BIGINT,
    load_average_1m NUMERIC(10,2),
    load_average_5m NUMERIC(10,2),
    load_average_15m NUMERIC(10,2),
    PRIMARY KEY (time, agent_id)
);

CREATE INDEX IF NOT EXISTS idx_system_daily_agent_time
    ON system_metrics_daily (agent_id, time DESC);

-- ============================================================================
-- WIREGUARD METRICS DAILY TABLES
-- ============================================================================

-- WireGuard Metrics
CREATE TABLE IF NOT EXISTS wireguard_metrics_daily (
    time TIMESTAMPTZ NOT NULL,
    server_id TEXT NOT NULL,
    interface_name TEXT NOT NULL,
    peers_count INTEGER,
    total_rx BIGINT,
    total_tx BIGINT,
    listen_port INTEGER,
    PRIMARY KEY (time, server_id, interface_name)
);

CREATE INDEX IF NOT EXISTS idx_wireguard_daily_server_time
    ON wireguard_metrics_daily (server_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_wireguard_daily_interface_time
    ON wireguard_metrics_daily (interface_name, time DESC);

-- ============================================================================
-- AGGREGATION FUNCTIONS
-- ============================================================================

-- Function to aggregate security_metrics_common from hourly to daily
CREATE OR REPLACE FUNCTION aggregate_security_metrics_common_to_daily()
RETURNS void AS $$
BEGIN
    INSERT INTO security_metrics_common_daily (
        time, agent_id, source,
        alerts_generated, events_processed_total, events_processed_ok, events_processed_failed,
        processing_success_rate, memory_usage_mb, cpu_usage_percent,
        active_threats, block_decisions_total, collection_duration_ms
    )
    SELECT
        date_trunc('day', time) as time,
        agent_id,
        source,
        SUM(alerts_generated) as alerts_generated,
        SUM(events_processed_total) as events_processed_total,
        SUM(events_processed_ok) as events_processed_ok,
        SUM(events_processed_failed) as events_processed_failed,
        AVG(processing_success_rate) as processing_success_rate,
        AVG(memory_usage_mb) as memory_usage_mb,
        AVG(cpu_usage_percent) as cpu_usage_percent,
        MAX(active_threats) as active_threats,
        SUM(block_decisions_total) as block_decisions_total,
        AVG(collection_duration_ms) as collection_duration_ms
    FROM security_metrics_common_hourly
    WHERE time >= date_trunc('day', NOW() - INTERVAL '1 day')
      AND time < date_trunc('day', NOW())
    GROUP BY date_trunc('day', time), agent_id, source
    ON CONFLICT (time, agent_id, source) DO UPDATE SET
        alerts_generated = EXCLUDED.alerts_generated,
        events_processed_total = EXCLUDED.events_processed_total,
        events_processed_ok = EXCLUDED.events_processed_ok,
        events_processed_failed = EXCLUDED.events_processed_failed,
        processing_success_rate = EXCLUDED.processing_success_rate,
        memory_usage_mb = EXCLUDED.memory_usage_mb,
        cpu_usage_percent = EXCLUDED.cpu_usage_percent,
        active_threats = EXCLUDED.active_threats,
        block_decisions_total = EXCLUDED.block_decisions_total,
        collection_duration_ms = EXCLUDED.collection_duration_ms;
END;
$$ LANGUAGE plpgsql;

-- Function to aggregate all metrics types to daily
CREATE OR REPLACE FUNCTION aggregate_all_metrics_to_daily()
RETURNS void AS $$
BEGIN
    -- Security Metrics Common
    PERFORM aggregate_security_metrics_common_to_daily();

    -- Network Metrics
    INSERT INTO network_metrics_daily (
        time, agent_id, interface_name,
        bytes_sent, bytes_recv, packets_sent, packets_recv,
        errors_in, errors_out, drops_in, drops_out
    )
    SELECT
        date_trunc('day', time) as time,
        agent_id, interface_name,
        SUM(bytes_sent), SUM(bytes_recv), SUM(packets_sent), SUM(packets_recv),
        SUM(errors_in), SUM(errors_out), SUM(drops_in), SUM(drops_out)
    FROM network_metrics_hourly
    WHERE time >= date_trunc('day', NOW() - INTERVAL '1 day')
      AND time < date_trunc('day', NOW())
    GROUP BY date_trunc('day', time), agent_id, interface_name
    ON CONFLICT (time, agent_id, interface_name) DO UPDATE SET
        bytes_sent = EXCLUDED.bytes_sent,
        bytes_recv = EXCLUDED.bytes_recv,
        packets_sent = EXCLUDED.packets_sent,
        packets_recv = EXCLUDED.packets_recv,
        errors_in = EXCLUDED.errors_in,
        errors_out = EXCLUDED.errors_out,
        drops_in = EXCLUDED.drops_in,
        drops_out = EXCLUDED.drops_out;

    -- Peer Traffic Metrics
    INSERT INTO peer_traffic_metrics_daily (
        time, server_id, peer_public_key, interface_name,
        transfer_rx, transfer_tx, latest_handshake
    )
    SELECT
        date_trunc('day', time) as time,
        server_id, peer_public_key, interface_name,
        SUM(transfer_rx), SUM(transfer_tx), MAX(latest_handshake)
    FROM peer_traffic_metrics_hourly
    WHERE time >= date_trunc('day', NOW() - INTERVAL '1 day')
      AND time < date_trunc('day', NOW())
    GROUP BY date_trunc('day', time), server_id, peer_public_key, interface_name
    ON CONFLICT (time, server_id, peer_public_key, interface_name) DO UPDATE SET
        transfer_rx = EXCLUDED.transfer_rx,
        transfer_tx = EXCLUDED.transfer_tx,
        latest_handshake = EXCLUDED.latest_handshake;

    -- Server Metrics
    INSERT INTO server_metrics_daily (
        time, server_id, interface_name,
        peers_connected, peers_total, transfer_rx, transfer_tx, avg_latency_ms
    )
    SELECT
        date_trunc('day', time) as time,
        server_id, interface_name,
        AVG(peers_connected)::INTEGER, AVG(peers_total)::INTEGER,
        SUM(transfer_rx), SUM(transfer_tx), AVG(avg_latency_ms)
    FROM server_metrics_hourly
    WHERE time >= date_trunc('day', NOW() - INTERVAL '1 day')
      AND time < date_trunc('day', NOW())
    GROUP BY date_trunc('day', time), server_id, interface_name
    ON CONFLICT (time, server_id, interface_name) DO UPDATE SET
        peers_connected = EXCLUDED.peers_connected,
        peers_total = EXCLUDED.peers_total,
        transfer_rx = EXCLUDED.transfer_rx,
        transfer_tx = EXCLUDED.transfer_tx,
        avg_latency_ms = EXCLUDED.avg_latency_ms;

    -- System Metrics
    INSERT INTO system_metrics_daily (
        time, agent_id,
        cpu_usage_percent, memory_usage_percent, memory_available_mb, memory_total_mb,
        disk_usage_percent, disk_available_gb, disk_total_gb,
        load_average_1m, load_average_5m, load_average_15m
    )
    SELECT
        date_trunc('day', time) as time,
        agent_id,
        AVG(cpu_usage_percent), AVG(memory_usage_percent),
        AVG(memory_available_mb)::BIGINT, AVG(memory_total_mb)::BIGINT,
        AVG(disk_usage_percent), AVG(disk_available_gb)::BIGINT, AVG(disk_total_gb)::BIGINT,
        AVG(load_average_1m), AVG(load_average_5m), AVG(load_average_15m)
    FROM system_metrics_hourly
    WHERE time >= date_trunc('day', NOW() - INTERVAL '1 day')
      AND time < date_trunc('day', NOW())
    GROUP BY date_trunc('day', time), agent_id
    ON CONFLICT (time, agent_id) DO UPDATE SET
        cpu_usage_percent = EXCLUDED.cpu_usage_percent,
        memory_usage_percent = EXCLUDED.memory_usage_percent,
        memory_available_mb = EXCLUDED.memory_available_mb,
        memory_total_mb = EXCLUDED.memory_total_mb,
        disk_usage_percent = EXCLUDED.disk_usage_percent,
        disk_available_gb = EXCLUDED.disk_available_gb,
        disk_total_gb = EXCLUDED.disk_total_gb,
        load_average_1m = EXCLUDED.load_average_1m,
        load_average_5m = EXCLUDED.load_average_5m,
        load_average_15m = EXCLUDED.load_average_15m;

    -- WireGuard Metrics
    INSERT INTO wireguard_metrics_daily (
        time, server_id, interface_name,
        peers_count, total_rx, total_tx, listen_port
    )
    SELECT
        date_trunc('day', time) as time,
        server_id, interface_name,
        AVG(peers_count)::INTEGER, SUM(total_rx), SUM(total_tx), MAX(listen_port)
    FROM wireguard_metrics_hourly
    WHERE time >= date_trunc('day', NOW() - INTERVAL '1 day')
      AND time < date_trunc('day', NOW())
    GROUP BY date_trunc('day', time), server_id, interface_name
    ON CONFLICT (time, server_id, interface_name) DO UPDATE SET
        peers_count = EXCLUDED.peers_count,
        total_rx = EXCLUDED.total_rx,
        total_tx = EXCLUDED.total_tx,
        listen_port = EXCLUDED.listen_port;

    RAISE NOTICE 'Daily aggregation completed for all metrics types';
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- COMMENTS
-- ============================================================================

COMMENT ON TABLE security_metrics_common_daily IS 'Daily aggregation of security metrics (CrowdSec + Suricata combined) from hourly data';
COMMENT ON TABLE network_metrics_daily IS 'Daily aggregation of network interface metrics from hourly data';
COMMENT ON TABLE peer_traffic_metrics_daily IS 'Daily aggregation of WireGuard peer traffic from hourly data';
COMMENT ON TABLE server_metrics_daily IS 'Daily aggregation of VPN server metrics from hourly data';
COMMENT ON TABLE system_metrics_daily IS 'Daily aggregation of system resource metrics from hourly data';
COMMENT ON TABLE wireguard_metrics_daily IS 'Daily aggregation of WireGuard interface metrics from hourly data';

COMMENT ON FUNCTION aggregate_all_metrics_to_daily() IS 'Aggregates all metrics types from hourly to daily tier. Run daily via cron at midnight.';
