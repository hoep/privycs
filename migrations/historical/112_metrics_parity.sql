-- ============================================================================
-- Migration 112: VPN Metrics Parity
-- ============================================================================
-- Purpose: Bring OpenVPN and IPSec to full parity with WireGuard metrics.
--          Add latency/packet_loss to raw and aggregated tables, create
--          IPSec interface-level timeseries, add event audit tables for
--          WireGuard and IPSec, update aggregation functions, and add
--          all missing cleanup functions.
-- Date: 2026-02-27
-- ============================================================================

-- ============================================================================
-- PHASE 1A: Add latency/packet_loss columns to raw timeseries tables
-- ============================================================================

ALTER TABLE openvpn_traffic_timeseries
  ADD COLUMN IF NOT EXISTS latency_ms DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS packet_loss_percent DOUBLE PRECISION;

ALTER TABLE ipsec_traffic_timeseries
  ADD COLUMN IF NOT EXISTS latency_ms DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS packet_loss_percent DOUBLE PRECISION;

-- ============================================================================
-- PHASE 1B: Add latency/packet_loss columns to aggregation tables
-- ============================================================================

-- OpenVPN aggregation tables (4)
ALTER TABLE openvpn_traffic_metrics_1min
  ADD COLUMN IF NOT EXISTS latency_ms_avg DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS latency_ms_max DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS packet_loss_percent_avg DOUBLE PRECISION;

ALTER TABLE openvpn_traffic_metrics_5min
  ADD COLUMN IF NOT EXISTS latency_ms_avg DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS latency_ms_max DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS packet_loss_percent_avg DOUBLE PRECISION;

ALTER TABLE openvpn_traffic_metrics_hourly
  ADD COLUMN IF NOT EXISTS latency_ms_avg DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS latency_ms_max DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS packet_loss_percent_avg DOUBLE PRECISION;

ALTER TABLE openvpn_traffic_metrics_daily
  ADD COLUMN IF NOT EXISTS latency_ms_avg DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS latency_ms_max DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS packet_loss_percent_avg DOUBLE PRECISION;

-- IPSec aggregation tables (4)
ALTER TABLE ipsec_traffic_metrics_1min
  ADD COLUMN IF NOT EXISTS latency_ms_avg DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS latency_ms_max DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS packet_loss_percent_avg DOUBLE PRECISION;

ALTER TABLE ipsec_traffic_metrics_5min
  ADD COLUMN IF NOT EXISTS latency_ms_avg DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS latency_ms_max DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS packet_loss_percent_avg DOUBLE PRECISION;

ALTER TABLE ipsec_traffic_metrics_hourly
  ADD COLUMN IF NOT EXISTS latency_ms_avg DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS latency_ms_max DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS packet_loss_percent_avg DOUBLE PRECISION;

ALTER TABLE ipsec_traffic_metrics_daily
  ADD COLUMN IF NOT EXISTS latency_ms_avg DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS latency_ms_max DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS packet_loss_percent_avg DOUBLE PRECISION;

-- ============================================================================
-- PHASE 1C: Create IPSec interface-level timeseries table
-- ============================================================================

CREATE TABLE IF NOT EXISTS ipsec_interface_metrics_timeseries (
    time TIMESTAMPTZ NOT NULL,
    agent_id VARCHAR(255) NOT NULL,
    interface_name VARCHAR(255) NOT NULL,
    connected_clients INTEGER DEFAULT 0,
    total_clients INTEGER DEFAULT 0,
    total_bytes_in BIGINT DEFAULT 0,
    total_bytes_out BIGINT DEFAULT 0,
    avg_latency_ms DOUBLE PRECISION,
    avg_packet_loss_percent DOUBLE PRECISION,
    PRIMARY KEY (time, agent_id, interface_name)
);

CREATE INDEX IF NOT EXISTS idx_ipsec_iface_metrics_agent
  ON ipsec_interface_metrics_timeseries(agent_id, time DESC);

-- ============================================================================
-- PHASE 1D: Create event audit tables
-- ============================================================================

-- WireGuard peer events (mirrors openvpn_client_events)
CREATE TABLE IF NOT EXISTS wireguard_peer_events (
    id SERIAL PRIMARY KEY,
    event_id UUID DEFAULT gen_random_uuid(),

    -- Peer identification
    peer_id INTEGER REFERENCES wireguard_peers(id) ON DELETE SET NULL,
    interface_id INTEGER REFERENCES wireguard_interfaces(id) ON DELETE SET NULL,
    interface_name VARCHAR(255) NOT NULL,
    agent_id VARCHAR(255) NOT NULL,
    peer_name VARCHAR(255),
    public_key VARCHAR(255),

    -- Event details
    event_type VARCHAR(50) NOT NULL,

    -- Connection info
    endpoint_ip VARCHAR(255),
    allowed_ips TEXT,

    -- Traffic at event time
    bytes_received BIGINT DEFAULT 0,
    bytes_sent BIGINT DEFAULT 0,
    latency_ms DOUBLE PRECISION,

    -- Session info
    connected_since TIMESTAMP WITH TIME ZONE,
    duration_seconds INTEGER,
    disconnect_reason VARCHAR(255),

    -- Timestamp
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    CONSTRAINT wireguard_peer_event_type_check CHECK (
        event_type IN ('connected', 'disconnected', 'reconnected', 'handshake_timeout')
    )
);

CREATE INDEX IF NOT EXISTS idx_wg_peer_events_peer ON wireguard_peer_events(peer_id);
CREATE INDEX IF NOT EXISTS idx_wg_peer_events_interface ON wireguard_peer_events(interface_id);
CREATE INDEX IF NOT EXISTS idx_wg_peer_events_time ON wireguard_peer_events(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_wg_peer_events_type ON wireguard_peer_events(event_type);

-- IPSec connection events (same pattern)
CREATE TABLE IF NOT EXISTS ipsec_connection_events (
    id SERIAL PRIMARY KEY,
    event_id UUID DEFAULT gen_random_uuid(),

    -- Connection identification
    connection_id INTEGER REFERENCES ipsec_connections(id) ON DELETE SET NULL,
    interface_id INTEGER REFERENCES ipsec_interfaces(id) ON DELETE SET NULL,
    interface_name VARCHAR(255) NOT NULL,
    agent_id VARCHAR(255) NOT NULL,
    remote_id VARCHAR(255),
    connection_name VARCHAR(255),

    -- Event details
    event_type VARCHAR(50) NOT NULL,

    -- Connection info
    remote_address VARCHAR(255),
    virtual_ip VARCHAR(255),

    -- Traffic at event time
    bytes_in BIGINT DEFAULT 0,
    bytes_out BIGINT DEFAULT 0,
    latency_ms DOUBLE PRECISION,

    -- Session info
    connected_since TIMESTAMP WITH TIME ZONE,
    duration_seconds INTEGER,
    disconnect_reason VARCHAR(255),

    -- Timestamp
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    CONSTRAINT ipsec_conn_event_type_check CHECK (
        event_type IN ('connected', 'disconnected', 'reconnected', 'auth_failed', 'sa_expired')
    )
);

CREATE INDEX IF NOT EXISTS idx_ipsec_conn_events_conn ON ipsec_connection_events(connection_id);
CREATE INDEX IF NOT EXISTS idx_ipsec_conn_events_interface ON ipsec_connection_events(interface_id);
CREATE INDEX IF NOT EXISTS idx_ipsec_conn_events_time ON ipsec_connection_events(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_ipsec_conn_events_type ON ipsec_connection_events(event_type);

-- ============================================================================
-- PHASE 1E: Update aggregation functions to include latency/packet_loss
-- ============================================================================

-- OpenVPN: timeseries -> 1min
CREATE OR REPLACE FUNCTION aggregate_openvpn_traffic_to_1min()
RETURNS TABLE(
    rows_aggregated BIGINT,
    window_start TIMESTAMPTZ,
    window_end TIMESTAMPTZ,
    execution_time_ms NUMERIC
) AS $$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_window_start TIMESTAMPTZ;
    v_window_end TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();
    v_window_end := date_trunc('minute', NOW() - INTERVAL '1 minute');
    v_window_start := v_window_end - INTERVAL '2 minutes';

    INSERT INTO openvpn_traffic_metrics_1min (
        time, agent_id, interface_name, common_name,
        rx_bytes, tx_bytes,
        real_address, virtual_address, is_connected, connected_since,
        latency_ms_avg, latency_ms_max, packet_loss_percent_avg
    )
    SELECT
        date_trunc('minute', time) AS time,
        agent_id,
        interface_name,
        common_name,
        GREATEST(0, MAX(bytes_received) - MIN(bytes_received)) AS rx_bytes,
        GREATEST(0, MAX(bytes_sent) - MIN(bytes_sent)) AS tx_bytes,
        (array_agg(real_address ORDER BY time DESC))[1] AS real_address,
        (array_agg(virtual_address ORDER BY time DESC))[1] AS virtual_address,
        bool_or(is_connected) AS is_connected,
        MAX(connected_since) AS connected_since,
        AVG(latency_ms) FILTER (WHERE latency_ms IS NOT NULL) AS latency_ms_avg,
        MAX(latency_ms) FILTER (WHERE latency_ms IS NOT NULL) AS latency_ms_max,
        AVG(packet_loss_percent) FILTER (WHERE packet_loss_percent IS NOT NULL) AS packet_loss_percent_avg
    FROM openvpn_traffic_timeseries
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('minute', time), agent_id, interface_name, common_name
    HAVING COUNT(*) > 0
    ON CONFLICT (time, agent_id, interface_name, common_name) DO UPDATE SET
        rx_bytes = openvpn_traffic_metrics_1min.rx_bytes + EXCLUDED.rx_bytes,
        tx_bytes = openvpn_traffic_metrics_1min.tx_bytes + EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected,
        connected_since = GREATEST(openvpn_traffic_metrics_1min.connected_since, EXCLUDED.connected_since),
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_max = GREATEST(openvpn_traffic_metrics_1min.latency_ms_max, EXCLUDED.latency_ms_max),
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

-- OpenVPN: 1min -> 5min
CREATE OR REPLACE FUNCTION aggregate_openvpn_traffic_1min_to_5min()
RETURNS TABLE(
    rows_aggregated BIGINT,
    window_start TIMESTAMPTZ,
    window_end TIMESTAMPTZ,
    execution_time_ms NUMERIC
) AS $$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_window_start TIMESTAMPTZ;
    v_window_end TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();
    v_window_end := date_trunc('hour', NOW() - INTERVAL '5 minutes') +
                    INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM (NOW() - INTERVAL '5 minutes')) / 5);
    v_window_start := v_window_end - INTERVAL '10 minutes';

    INSERT INTO openvpn_traffic_metrics_5min (
        time, agent_id, interface_name, common_name,
        rx_bytes, tx_bytes,
        real_address, virtual_address, is_connected, connected_since,
        latency_ms_avg, latency_ms_max, packet_loss_percent_avg
    )
    SELECT
        date_trunc('hour', time) + INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM time) / 5) AS time,
        agent_id,
        interface_name,
        common_name,
        SUM(rx_bytes) AS rx_bytes,
        SUM(tx_bytes) AS tx_bytes,
        (array_agg(real_address ORDER BY time DESC))[1] AS real_address,
        (array_agg(virtual_address ORDER BY time DESC))[1] AS virtual_address,
        bool_or(is_connected) AS is_connected,
        MAX(connected_since) AS connected_since,
        AVG(latency_ms_avg) FILTER (WHERE latency_ms_avg IS NOT NULL) AS latency_ms_avg,
        MAX(latency_ms_max) FILTER (WHERE latency_ms_max IS NOT NULL) AS latency_ms_max,
        AVG(packet_loss_percent_avg) FILTER (WHERE packet_loss_percent_avg IS NOT NULL) AS packet_loss_percent_avg
    FROM openvpn_traffic_metrics_1min
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('hour', time) + INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM time) / 5),
             agent_id, interface_name, common_name
    ON CONFLICT (time, agent_id, interface_name, common_name) DO UPDATE SET
        rx_bytes = openvpn_traffic_metrics_5min.rx_bytes + EXCLUDED.rx_bytes,
        tx_bytes = openvpn_traffic_metrics_5min.tx_bytes + EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected,
        connected_since = GREATEST(openvpn_traffic_metrics_5min.connected_since, EXCLUDED.connected_since),
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_max = GREATEST(openvpn_traffic_metrics_5min.latency_ms_max, EXCLUDED.latency_ms_max),
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

-- OpenVPN: 5min -> hourly
CREATE OR REPLACE FUNCTION aggregate_openvpn_traffic_5min_to_hourly()
RETURNS TABLE(
    rows_aggregated BIGINT,
    window_start TIMESTAMPTZ,
    window_end TIMESTAMPTZ,
    execution_time_ms NUMERIC
) AS $$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_window_start TIMESTAMPTZ;
    v_window_end TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();
    v_window_end := date_trunc('hour', NOW() - INTERVAL '1 hour');
    v_window_start := v_window_end - INTERVAL '2 hours';

    INSERT INTO openvpn_traffic_metrics_hourly (
        time, agent_id, interface_name, common_name,
        rx_bytes, tx_bytes,
        real_address, virtual_address, is_connected, connected_since,
        latency_ms_avg, latency_ms_max, packet_loss_percent_avg
    )
    SELECT
        date_trunc('hour', time) AS time,
        agent_id,
        interface_name,
        common_name,
        SUM(rx_bytes) AS rx_bytes,
        SUM(tx_bytes) AS tx_bytes,
        (array_agg(real_address ORDER BY time DESC))[1] AS real_address,
        (array_agg(virtual_address ORDER BY time DESC))[1] AS virtual_address,
        bool_or(is_connected) AS is_connected,
        MAX(connected_since) AS connected_since,
        AVG(latency_ms_avg) FILTER (WHERE latency_ms_avg IS NOT NULL) AS latency_ms_avg,
        MAX(latency_ms_max) FILTER (WHERE latency_ms_max IS NOT NULL) AS latency_ms_max,
        AVG(packet_loss_percent_avg) FILTER (WHERE packet_loss_percent_avg IS NOT NULL) AS packet_loss_percent_avg
    FROM openvpn_traffic_metrics_5min
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('hour', time), agent_id, interface_name, common_name
    ON CONFLICT (time, agent_id, interface_name, common_name) DO UPDATE SET
        rx_bytes = openvpn_traffic_metrics_hourly.rx_bytes + EXCLUDED.rx_bytes,
        tx_bytes = openvpn_traffic_metrics_hourly.tx_bytes + EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected,
        connected_since = GREATEST(openvpn_traffic_metrics_hourly.connected_since, EXCLUDED.connected_since),
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_max = GREATEST(openvpn_traffic_metrics_hourly.latency_ms_max, EXCLUDED.latency_ms_max),
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

-- OpenVPN: hourly -> daily
CREATE OR REPLACE FUNCTION aggregate_openvpn_traffic_hourly_to_daily()
RETURNS TABLE(
    rows_aggregated BIGINT,
    window_start TIMESTAMPTZ,
    window_end TIMESTAMPTZ,
    execution_time_ms NUMERIC
) AS $$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_window_start TIMESTAMPTZ;
    v_window_end TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();
    v_window_end := date_trunc('day', NOW());
    v_window_start := v_window_end - INTERVAL '2 days';

    INSERT INTO openvpn_traffic_metrics_daily (
        time, agent_id, interface_name, common_name,
        rx_bytes, tx_bytes,
        real_address, virtual_address, is_connected, connected_since,
        latency_ms_avg, latency_ms_max, packet_loss_percent_avg
    )
    SELECT
        date_trunc('day', time) AS time,
        agent_id,
        interface_name,
        common_name,
        SUM(rx_bytes) AS rx_bytes,
        SUM(tx_bytes) AS tx_bytes,
        (array_agg(real_address ORDER BY time DESC))[1] AS real_address,
        (array_agg(virtual_address ORDER BY time DESC))[1] AS virtual_address,
        bool_or(is_connected) AS is_connected,
        MAX(connected_since) AS connected_since,
        AVG(latency_ms_avg) FILTER (WHERE latency_ms_avg IS NOT NULL) AS latency_ms_avg,
        MAX(latency_ms_max) FILTER (WHERE latency_ms_max IS NOT NULL) AS latency_ms_max,
        AVG(packet_loss_percent_avg) FILTER (WHERE packet_loss_percent_avg IS NOT NULL) AS packet_loss_percent_avg
    FROM openvpn_traffic_metrics_hourly
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('day', time), agent_id, interface_name, common_name
    ON CONFLICT (time, agent_id, interface_name, common_name) DO UPDATE SET
        rx_bytes = openvpn_traffic_metrics_daily.rx_bytes + EXCLUDED.rx_bytes,
        tx_bytes = openvpn_traffic_metrics_daily.tx_bytes + EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected,
        connected_since = GREATEST(openvpn_traffic_metrics_daily.connected_since, EXCLUDED.connected_since),
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_max = GREATEST(openvpn_traffic_metrics_daily.latency_ms_max, EXCLUDED.latency_ms_max),
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

-- IPSec: timeseries -> 1min (reference: migrations/100_ipsec_aggregation_functions.sql)
CREATE OR REPLACE FUNCTION aggregate_ipsec_traffic_to_1min()
RETURNS TABLE(
    rows_aggregated BIGINT,
    window_start TIMESTAMPTZ,
    window_end TIMESTAMPTZ,
    execution_time_ms NUMERIC
) AS $$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_window_start TIMESTAMPTZ;
    v_window_end TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();
    v_window_end := date_trunc('minute', NOW() - INTERVAL '1 minute');
    v_window_start := v_window_end - INTERVAL '2 minutes';

    INSERT INTO ipsec_traffic_metrics_1min (
        time, agent_id, interface_name, connection_name,
        rx_bytes, tx_bytes,
        remote_id, virtual_ip, remote_address, is_connected,
        latency_ms_avg, latency_ms_max, packet_loss_percent_avg
    )
    SELECT
        date_trunc('minute', time) AS time,
        agent_id,
        interface_name,
        connection_name,
        GREATEST(0, MAX(bytes_in) - MIN(bytes_in)) AS rx_bytes,
        GREATEST(0, MAX(bytes_out) - MIN(bytes_out)) AS tx_bytes,
        (array_agg(remote_id ORDER BY time DESC))[1] AS remote_id,
        (array_agg(virtual_ip ORDER BY time DESC))[1] AS virtual_ip,
        (array_agg(remote_address ORDER BY time DESC))[1] AS remote_address,
        bool_or(is_connected) AS is_connected,
        AVG(latency_ms) FILTER (WHERE latency_ms IS NOT NULL) AS latency_ms_avg,
        MAX(latency_ms) FILTER (WHERE latency_ms IS NOT NULL) AS latency_ms_max,
        AVG(packet_loss_percent) FILTER (WHERE packet_loss_percent IS NOT NULL) AS packet_loss_percent_avg
    FROM ipsec_traffic_timeseries
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('minute', time), agent_id, interface_name, connection_name
    HAVING COUNT(*) > 0
    ON CONFLICT (time, agent_id, interface_name, connection_name) DO UPDATE SET
        rx_bytes = ipsec_traffic_metrics_1min.rx_bytes + EXCLUDED.rx_bytes,
        tx_bytes = ipsec_traffic_metrics_1min.tx_bytes + EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected,
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_max = GREATEST(ipsec_traffic_metrics_1min.latency_ms_max, EXCLUDED.latency_ms_max),
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

-- IPSec: 1min -> 5min
CREATE OR REPLACE FUNCTION aggregate_ipsec_traffic_1min_to_5min()
RETURNS TABLE(
    rows_aggregated BIGINT,
    window_start TIMESTAMPTZ,
    window_end TIMESTAMPTZ,
    execution_time_ms NUMERIC
) AS $$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_window_start TIMESTAMPTZ;
    v_window_end TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();
    v_window_end := date_trunc('hour', NOW() - INTERVAL '5 minutes') +
                    INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM (NOW() - INTERVAL '5 minutes')) / 5);
    v_window_start := v_window_end - INTERVAL '10 minutes';

    INSERT INTO ipsec_traffic_metrics_5min (
        time, agent_id, interface_name, connection_name,
        rx_bytes, tx_bytes,
        remote_id, virtual_ip, remote_address, is_connected,
        latency_ms_avg, latency_ms_max, packet_loss_percent_avg
    )
    SELECT
        date_trunc('hour', time) + INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM time) / 5) AS time,
        agent_id,
        interface_name,
        connection_name,
        SUM(rx_bytes) AS rx_bytes,
        SUM(tx_bytes) AS tx_bytes,
        (array_agg(remote_id ORDER BY time DESC))[1] AS remote_id,
        (array_agg(virtual_ip ORDER BY time DESC))[1] AS virtual_ip,
        (array_agg(remote_address ORDER BY time DESC))[1] AS remote_address,
        bool_or(is_connected) AS is_connected,
        AVG(latency_ms_avg) FILTER (WHERE latency_ms_avg IS NOT NULL) AS latency_ms_avg,
        MAX(latency_ms_max) FILTER (WHERE latency_ms_max IS NOT NULL) AS latency_ms_max,
        AVG(packet_loss_percent_avg) FILTER (WHERE packet_loss_percent_avg IS NOT NULL) AS packet_loss_percent_avg
    FROM ipsec_traffic_metrics_1min
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('hour', time) + INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM time) / 5),
             agent_id, interface_name, connection_name
    ON CONFLICT (time, agent_id, interface_name, connection_name) DO UPDATE SET
        rx_bytes = ipsec_traffic_metrics_5min.rx_bytes + EXCLUDED.rx_bytes,
        tx_bytes = ipsec_traffic_metrics_5min.tx_bytes + EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected,
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_max = GREATEST(ipsec_traffic_metrics_5min.latency_ms_max, EXCLUDED.latency_ms_max),
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

-- IPSec: 5min -> hourly
CREATE OR REPLACE FUNCTION aggregate_ipsec_traffic_5min_to_hourly()
RETURNS TABLE(
    rows_aggregated BIGINT,
    window_start TIMESTAMPTZ,
    window_end TIMESTAMPTZ,
    execution_time_ms NUMERIC
) AS $$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_window_start TIMESTAMPTZ;
    v_window_end TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();
    v_window_end := date_trunc('hour', NOW() - INTERVAL '1 hour');
    v_window_start := v_window_end - INTERVAL '2 hours';

    INSERT INTO ipsec_traffic_metrics_hourly (
        time, agent_id, interface_name, connection_name,
        rx_bytes, tx_bytes,
        remote_id, virtual_ip, remote_address, is_connected,
        latency_ms_avg, latency_ms_max, packet_loss_percent_avg
    )
    SELECT
        date_trunc('hour', time) AS time,
        agent_id,
        interface_name,
        connection_name,
        SUM(rx_bytes) AS rx_bytes,
        SUM(tx_bytes) AS tx_bytes,
        (array_agg(remote_id ORDER BY time DESC))[1] AS remote_id,
        (array_agg(virtual_ip ORDER BY time DESC))[1] AS virtual_ip,
        (array_agg(remote_address ORDER BY time DESC))[1] AS remote_address,
        bool_or(is_connected) AS is_connected,
        AVG(latency_ms_avg) FILTER (WHERE latency_ms_avg IS NOT NULL) AS latency_ms_avg,
        MAX(latency_ms_max) FILTER (WHERE latency_ms_max IS NOT NULL) AS latency_ms_max,
        AVG(packet_loss_percent_avg) FILTER (WHERE packet_loss_percent_avg IS NOT NULL) AS packet_loss_percent_avg
    FROM ipsec_traffic_metrics_5min
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('hour', time), agent_id, interface_name, connection_name
    ON CONFLICT (time, agent_id, interface_name, connection_name) DO UPDATE SET
        rx_bytes = ipsec_traffic_metrics_hourly.rx_bytes + EXCLUDED.rx_bytes,
        tx_bytes = ipsec_traffic_metrics_hourly.tx_bytes + EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected,
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_max = GREATEST(ipsec_traffic_metrics_hourly.latency_ms_max, EXCLUDED.latency_ms_max),
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

-- IPSec: hourly -> daily
CREATE OR REPLACE FUNCTION aggregate_ipsec_traffic_hourly_to_daily()
RETURNS TABLE(
    rows_aggregated BIGINT,
    window_start TIMESTAMPTZ,
    window_end TIMESTAMPTZ,
    execution_time_ms NUMERIC
) AS $$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_window_start TIMESTAMPTZ;
    v_window_end TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();
    v_window_end := date_trunc('day', NOW());
    v_window_start := v_window_end - INTERVAL '2 days';

    INSERT INTO ipsec_traffic_metrics_daily (
        time, agent_id, interface_name, connection_name,
        rx_bytes, tx_bytes,
        remote_id, virtual_ip, remote_address, is_connected,
        latency_ms_avg, latency_ms_max, packet_loss_percent_avg
    )
    SELECT
        date_trunc('day', time) AS time,
        agent_id,
        interface_name,
        connection_name,
        SUM(rx_bytes) AS rx_bytes,
        SUM(tx_bytes) AS tx_bytes,
        (array_agg(remote_id ORDER BY time DESC))[1] AS remote_id,
        (array_agg(virtual_ip ORDER BY time DESC))[1] AS virtual_ip,
        (array_agg(remote_address ORDER BY time DESC))[1] AS remote_address,
        bool_or(is_connected) AS is_connected,
        AVG(latency_ms_avg) FILTER (WHERE latency_ms_avg IS NOT NULL) AS latency_ms_avg,
        MAX(latency_ms_max) FILTER (WHERE latency_ms_max IS NOT NULL) AS latency_ms_max,
        AVG(packet_loss_percent_avg) FILTER (WHERE packet_loss_percent_avg IS NOT NULL) AS packet_loss_percent_avg
    FROM ipsec_traffic_metrics_hourly
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('day', time), agent_id, interface_name, connection_name
    ON CONFLICT (time, agent_id, interface_name, connection_name) DO UPDATE SET
        rx_bytes = ipsec_traffic_metrics_daily.rx_bytes + EXCLUDED.rx_bytes,
        tx_bytes = ipsec_traffic_metrics_daily.tx_bytes + EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected,
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_max = GREATEST(ipsec_traffic_metrics_daily.latency_ms_max, EXCLUDED.latency_ms_max),
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- PHASE 1F: Create ALL missing cleanup functions
-- ============================================================================
-- Pattern: Returns TABLE(rows_deleted INTEGER, time_taken INTERVAL)
--          Reads retention from data_retention_config, supports dry_run mode

-- 1. cleanup_openvpn_interface_metrics_timeseries (raw_retention_hours)
CREATE OR REPLACE FUNCTION cleanup_openvpn_interface_metrics_timeseries()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_hours INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    SELECT raw_retention_hours, COALESCE(dry_run, false)
    INTO retention_hours, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_hours IS NULL THEN
        retention_hours := 6;
        is_dry_run := false;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format('SELECT COUNT(*) FROM openvpn_interface_metrics_timeseries WHERE time < NOW() - INTERVAL ''%s hours''', retention_hours)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM openvpn_interface_metrics_timeseries WHERE time < NOW() - INTERVAL ''%s hours''', retention_hours);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

-- 2. cleanup_ipsec_interface_metrics_timeseries (raw_retention_hours)
CREATE OR REPLACE FUNCTION cleanup_ipsec_interface_metrics_timeseries()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_hours INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    SELECT raw_retention_hours, COALESCE(dry_run, false)
    INTO retention_hours, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_hours IS NULL THEN
        retention_hours := 6;
        is_dry_run := false;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format('SELECT COUNT(*) FROM ipsec_interface_metrics_timeseries WHERE time < NOW() - INTERVAL ''%s hours''', retention_hours)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM ipsec_interface_metrics_timeseries WHERE time < NOW() - INTERVAL ''%s hours''', retention_hours);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

-- 3. cleanup_security_metrics_common_daily (daily_retention_days)
CREATE OR REPLACE FUNCTION cleanup_security_metrics_common_daily()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    SELECT daily_retention_days, COALESCE(dry_run, false)
    INTO retention_days, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 365;
        is_dry_run := false;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format('SELECT COUNT(*) FROM security_metrics_common_daily WHERE time < NOW() - INTERVAL ''%s days''', retention_days)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM security_metrics_common_daily WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

-- 4. cleanup_security_metrics_source_specific_daily (daily_retention_days)
CREATE OR REPLACE FUNCTION cleanup_security_metrics_source_specific_daily()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    SELECT daily_retention_days, COALESCE(dry_run, false)
    INTO retention_days, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 365;
        is_dry_run := false;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format('SELECT COUNT(*) FROM security_metrics_source_specific_daily WHERE time < NOW() - INTERVAL ''%s days''', retention_days)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM security_metrics_source_specific_daily WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

-- 5. cleanup_openvpn_client_events (non_aggregated_retention_days, default 90)
CREATE OR REPLACE FUNCTION cleanup_openvpn_client_events()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    SELECT non_aggregated_retention_days, COALESCE(dry_run, false)
    INTO retention_days, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 90;
        is_dry_run := false;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format('SELECT COUNT(*) FROM openvpn_client_events WHERE created_at < NOW() - INTERVAL ''%s days''', retention_days)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM openvpn_client_events WHERE created_at < NOW() - INTERVAL ''%s days''', retention_days);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

-- 6. cleanup_wireguard_peer_events (non_aggregated_retention_days, default 90)
CREATE OR REPLACE FUNCTION cleanup_wireguard_peer_events()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    SELECT non_aggregated_retention_days, COALESCE(dry_run, false)
    INTO retention_days, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 90;
        is_dry_run := false;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format('SELECT COUNT(*) FROM wireguard_peer_events WHERE created_at < NOW() - INTERVAL ''%s days''', retention_days)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM wireguard_peer_events WHERE created_at < NOW() - INTERVAL ''%s days''', retention_days);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

-- 7. cleanup_ipsec_connection_events (non_aggregated_retention_days, default 90)
CREATE OR REPLACE FUNCTION cleanup_ipsec_connection_events()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    SELECT non_aggregated_retention_days, COALESCE(dry_run, false)
    INTO retention_days, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 90;
        is_dry_run := false;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format('SELECT COUNT(*) FROM ipsec_connection_events WHERE created_at < NOW() - INTERVAL ''%s days''', retention_days)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM ipsec_connection_events WHERE created_at < NOW() - INTERVAL ''%s days''', retention_days);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- PERMISSIONS: Grant access to application user on new tables
-- ============================================================================

DO $$
BEGIN
    -- Grant permissions to the privycs application user
    EXECUTE 'GRANT ALL ON TABLE ipsec_interface_metrics_timeseries TO privycs';
    EXECUTE 'GRANT ALL ON TABLE wireguard_peer_events TO privycs';
    EXECUTE 'GRANT ALL ON TABLE ipsec_connection_events TO privycs';
    EXECUTE 'GRANT USAGE, SELECT ON SEQUENCE wireguard_peer_events_id_seq TO privycs';
    EXECUTE 'GRANT USAGE, SELECT ON SEQUENCE ipsec_connection_events_id_seq TO privycs';
EXCEPTION WHEN OTHERS THEN
    RAISE NOTICE 'Permission grants skipped (user may not exist): %', SQLERRM;
END $$;

-- ============================================================================
-- VERIFICATION
-- ============================================================================

DO $$
DECLARE
    v_col_count INTEGER;
    v_table_count INTEGER;
    v_func_count INTEGER;
BEGIN
    -- Verify latency columns added to raw timeseries
    SELECT COUNT(*) INTO v_col_count
    FROM information_schema.columns
    WHERE table_name IN ('openvpn_traffic_timeseries', 'ipsec_traffic_timeseries')
    AND column_name IN ('latency_ms', 'packet_loss_percent');
    RAISE NOTICE 'Latency/packet_loss columns in raw timeseries: % (expected 4)', v_col_count;

    -- Verify new tables created
    SELECT COUNT(*) INTO v_table_count
    FROM pg_tables
    WHERE schemaname = 'public'
    AND tablename IN ('ipsec_interface_metrics_timeseries', 'wireguard_peer_events', 'ipsec_connection_events');
    RAISE NOTICE 'New tables created: % (expected 3)', v_table_count;

    -- Verify cleanup functions created
    SELECT COUNT(*) INTO v_func_count
    FROM pg_proc p
    JOIN pg_namespace n ON p.pronamespace = n.oid
    WHERE n.nspname = 'public'
    AND p.proname IN (
        'cleanup_openvpn_interface_metrics_timeseries',
        'cleanup_ipsec_interface_metrics_timeseries',
        'cleanup_security_metrics_common_daily',
        'cleanup_security_metrics_source_specific_daily',
        'cleanup_openvpn_client_events',
        'cleanup_wireguard_peer_events',
        'cleanup_ipsec_connection_events'
    );
    RAISE NOTICE 'New cleanup functions created: % (expected 7)', v_func_count;

    IF v_col_count < 4 OR v_table_count < 3 OR v_func_count < 7 THEN
        RAISE EXCEPTION 'Migration 112 verification failed: cols=%, tables=%, funcs=%', v_col_count, v_table_count, v_func_count;
    END IF;
END $$;

SELECT 'Migration 112: VPN Metrics Parity completed successfully' AS status;
