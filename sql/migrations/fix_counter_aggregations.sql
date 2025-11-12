-- ============================================================================
-- FIX: Counter-based Aggregation Functions (Cumulative → Delta)
-- ============================================================================
-- Issue: timeseries → 1min aggregations use MAX() instead of MAX()-MIN()
-- Impact: All downstream aggregations (5min, hourly, daily) are incorrect
-- Fix: Calculate deltas instead of storing cumulative counter values
-- ============================================================================

-- 1. FIX: aggregate_network_to_1min
-- ============================================================================
CREATE OR REPLACE FUNCTION aggregate_network_to_1min()
RETURNS TABLE(rows_aggregated BIGINT, window_start TIMESTAMPTZ, window_end TIMESTAMPTZ, execution_time_ms NUMERIC)
LANGUAGE plpgsql
AS $$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_window_start TIMESTAMPTZ;
    v_window_end TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();

    -- Calculate time windows with 1-minute safety buffer
    v_window_end := date_trunc('minute', NOW() - INTERVAL '1 minute');
    v_window_start := v_window_end - INTERVAL '2 minutes';

    INSERT INTO network_metrics_1min (
        time,
        agent_id,
        interface_name,
        rx_bytes,
        tx_bytes,
        rx_packets,
        tx_packets,
        interface_status,
        interface_speed_mbps,
        system_uptime_seconds
    )
    SELECT
        date_trunc('minute', time) AS time,
        agent_id,
        interface_name,

        -- FIX: Calculate delta instead of storing cumulative counter
        GREATEST(0, MAX(rx_bytes) - MIN(rx_bytes)) AS rx_bytes,
        GREATEST(0, MAX(tx_bytes) - MIN(tx_bytes)) AS tx_bytes,
        GREATEST(0, MAX(rx_packets) - MIN(rx_packets)) AS rx_packets,
        GREATEST(0, MAX(tx_packets) - MIN(tx_packets)) AS tx_packets,

        MODE() WITHIN GROUP (ORDER BY interface_status) AS interface_status,
        MAX(interface_speed_mbps) AS interface_speed_mbps,
        MAX(system_uptime_seconds) AS system_uptime_seconds
    FROM network_metrics_timeseries
    WHERE time >= v_window_start
      AND time < v_window_end
    GROUP BY
        date_trunc('minute', time),
        agent_id,
        interface_name
    ON CONFLICT (time, agent_id, interface_name)
    DO UPDATE SET
        rx_bytes = EXCLUDED.rx_bytes,
        tx_bytes = EXCLUDED.tx_bytes,
        rx_packets = EXCLUDED.rx_packets,
        tx_packets = EXCLUDED.tx_packets,
        interface_status = EXCLUDED.interface_status,
        interface_speed_mbps = EXCLUDED.interface_speed_mbps,
        system_uptime_seconds = EXCLUDED.system_uptime_seconds;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;

    RETURN QUERY SELECT
        v_rows_inserted,
        v_window_start,
        v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$;

-- 2. FIX: aggregate_wireguard_to_1min
-- ============================================================================
CREATE OR REPLACE FUNCTION aggregate_wireguard_to_1min()
RETURNS TABLE(rows_aggregated BIGINT, window_start TIMESTAMPTZ, window_end TIMESTAMPTZ, execution_time_ms NUMERIC)
LANGUAGE plpgsql
AS $$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_window_start TIMESTAMPTZ;
    v_window_end TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();

    -- Calculate time windows with 1-minute safety buffer
    v_window_end := date_trunc('minute', NOW() - INTERVAL '1 minute');
    v_window_start := v_window_end - INTERVAL '2 minutes';

    INSERT INTO wireguard_metrics_1min (
        time,
        agent_id,
        interface_name,
        peer_public_key,
        rx_bytes,
        tx_bytes,
        rx_rate_bytes_per_sec,
        tx_rate_bytes_per_sec,
        latency_ms,
        last_handshake_seconds_ago,
        connected_peers,
        total_peers,
        packet_loss_percent
    )
    SELECT
        date_trunc('minute', time) AS time,
        agent_id,
        interface_name,
        COALESCE(peer_public_key, '') AS peer_public_key,

        -- FIX: Calculate delta instead of storing cumulative counter
        GREATEST(0, MAX(rx_bytes) - MIN(rx_bytes)) AS rx_bytes,
        GREATEST(0, MAX(tx_bytes) - MIN(tx_bytes)) AS tx_bytes,

        AVG(rx_rate_bytes_per_sec)::BIGINT AS rx_rate_bytes_per_sec,
        AVG(tx_rate_bytes_per_sec)::BIGINT AS tx_rate_bytes_per_sec,
        AVG(latency_ms) AS latency_ms,
        MIN(last_handshake_seconds_ago) AS last_handshake_seconds_ago,
        MAX(connected_peers) AS connected_peers,
        MAX(total_peers) AS total_peers,
        MAX(packet_loss_percent) AS packet_loss_percent
    FROM wireguard_metrics_timeseries
    WHERE time >= v_window_start
      AND time < v_window_end
    GROUP BY
        date_trunc('minute', time),
        agent_id,
        interface_name,
        COALESCE(peer_public_key, '')
    ON CONFLICT (time, agent_id, interface_name, peer_public_key)
    DO UPDATE SET
        rx_bytes = EXCLUDED.rx_bytes,
        tx_bytes = EXCLUDED.tx_bytes,
        rx_rate_bytes_per_sec = EXCLUDED.rx_rate_bytes_per_sec,
        tx_rate_bytes_per_sec = EXCLUDED.tx_rate_bytes_per_sec,
        latency_ms = EXCLUDED.latency_ms,
        last_handshake_seconds_ago = EXCLUDED.last_handshake_seconds_ago,
        connected_peers = EXCLUDED.connected_peers,
        total_peers = EXCLUDED.total_peers,
        packet_loss_percent = EXCLUDED.packet_loss_percent;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;

    RETURN QUERY SELECT
        v_rows_inserted,
        v_window_start,
        v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$;

-- 3. FIX: aggregate_system_to_1min
-- ============================================================================
CREATE OR REPLACE FUNCTION aggregate_system_to_1min()
RETURNS TABLE(rows_aggregated BIGINT, window_start TIMESTAMPTZ, window_end TIMESTAMPTZ, execution_time_ms NUMERIC)
LANGUAGE plpgsql
AS $$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_window_start TIMESTAMPTZ;
    v_window_end TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();
    v_window_end := date_trunc('minute', NOW() - INTERVAL '1 minute');
    v_window_start := v_window_end - INTERVAL '2 minutes';

    INSERT INTO system_metrics_1min (
        time, agent_id,
        cpu_usage_percent, cpu_cores,
        memory_total_bytes, memory_used_bytes, memory_available_bytes, memory_used_percent,
        network_total_rx_bytes, network_total_tx_bytes, network_active_connections, network_interfaces_count,
        vpn_active_connections, vpn_total_peers, vpn_interfaces_count,
        system_uptime_seconds, system_load_avg_1m, system_load_avg_5m, system_load_avg_15m, system_processes,
        system_os_name, system_os_version, system_kernel_version, system_architecture,
        system_cpu_model, system_cpu_cores_physical, system_cpu_threads_logical, system_primary_interface,
        system_root_disk_usage_gb, system_root_disk_total_gb
    )
    SELECT
        date_trunc('minute', time) AS time,
        agent_id,

        AVG(cpu_usage_percent) AS cpu_usage_percent,
        MAX(cpu_cores) AS cpu_cores,

        MAX(memory_total_bytes) AS memory_total_bytes,
        AVG(memory_used_bytes)::BIGINT AS memory_used_bytes,
        MAX(memory_available_bytes) AS memory_available_bytes,
        AVG(memory_used_percent) AS memory_used_percent,

        -- FIX: Calculate delta instead of storing cumulative counter
        GREATEST(0, MAX(network_total_rx_bytes) - MIN(network_total_rx_bytes)) AS network_total_rx_bytes,
        GREATEST(0, MAX(network_total_tx_bytes) - MIN(network_total_tx_bytes)) AS network_total_tx_bytes,

        AVG(network_active_connections)::INTEGER AS network_active_connections,
        MAX(network_interfaces_count) AS network_interfaces_count,

        AVG(vpn_active_connections)::INTEGER AS vpn_active_connections,
        MAX(vpn_total_peers) AS vpn_total_peers,
        MAX(vpn_interfaces_count) AS vpn_interfaces_count,

        MAX(system_uptime_seconds) AS system_uptime_seconds,
        AVG(system_load_avg_1m) AS system_load_avg_1m,
        AVG(system_load_avg_5m) AS system_load_avg_5m,
        AVG(system_load_avg_15m) AS system_load_avg_15m,
        AVG(system_processes)::INTEGER AS system_processes,

        MODE() WITHIN GROUP (ORDER BY system_os_name) AS system_os_name,
        MODE() WITHIN GROUP (ORDER BY system_os_version) AS system_os_version,
        MODE() WITHIN GROUP (ORDER BY system_kernel_version) AS system_kernel_version,
        MODE() WITHIN GROUP (ORDER BY system_architecture) AS system_architecture,
        MODE() WITHIN GROUP (ORDER BY system_cpu_model) AS system_cpu_model,
        MAX(system_cpu_cores_physical) AS system_cpu_cores_physical,
        MAX(system_cpu_threads_logical) AS system_cpu_threads_logical,
        MODE() WITHIN GROUP (ORDER BY system_primary_interface) AS system_primary_interface,

        AVG(system_root_disk_usage_gb) AS system_root_disk_usage_gb,
        MAX(system_root_disk_total_gb) AS system_root_disk_total_gb
    FROM system_metrics_timeseries
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('minute', time), agent_id
    ON CONFLICT (time, agent_id) DO UPDATE SET
        cpu_usage_percent = EXCLUDED.cpu_usage_percent,
        cpu_cores = EXCLUDED.cpu_cores,
        memory_total_bytes = EXCLUDED.memory_total_bytes,
        memory_used_bytes = EXCLUDED.memory_used_bytes,
        memory_available_bytes = EXCLUDED.memory_available_bytes,
        memory_used_percent = EXCLUDED.memory_used_percent,
        network_total_rx_bytes = EXCLUDED.network_total_rx_bytes,
        network_total_tx_bytes = EXCLUDED.network_total_tx_bytes,
        network_active_connections = EXCLUDED.network_active_connections,
        network_interfaces_count = EXCLUDED.network_interfaces_count,
        vpn_active_connections = EXCLUDED.vpn_active_connections,
        vpn_total_peers = EXCLUDED.vpn_total_peers,
        vpn_interfaces_count = EXCLUDED.vpn_interfaces_count,
        system_uptime_seconds = EXCLUDED.system_uptime_seconds,
        system_load_avg_1m = EXCLUDED.system_load_avg_1m,
        system_load_avg_5m = EXCLUDED.system_load_avg_5m,
        system_load_avg_15m = EXCLUDED.system_load_avg_15m,
        system_processes = EXCLUDED.system_processes,
        system_os_name = EXCLUDED.system_os_name,
        system_os_version = EXCLUDED.system_os_version,
        system_kernel_version = EXCLUDED.system_kernel_version,
        system_architecture = EXCLUDED.system_architecture,
        system_cpu_model = EXCLUDED.system_cpu_model,
        system_cpu_cores_physical = EXCLUDED.system_cpu_cores_physical,
        system_cpu_threads_logical = EXCLUDED.system_cpu_threads_logical,
        system_primary_interface = EXCLUDED.system_primary_interface,
        system_root_disk_usage_gb = EXCLUDED.system_root_disk_usage_gb,
        system_root_disk_total_gb = EXCLUDED.system_root_disk_total_gb;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;

    RETURN QUERY SELECT
        v_rows_inserted,
        v_window_start,
        v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$;

-- 4. FIX: aggregate_peer_traffic_to_1min
-- ============================================================================
CREATE OR REPLACE FUNCTION aggregate_peer_traffic_to_1min()
RETURNS TABLE(rows_aggregated BIGINT, window_start TIMESTAMPTZ, window_end TIMESTAMPTZ, execution_time_ms NUMERIC)
LANGUAGE plpgsql
AS $$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_window_start TIMESTAMPTZ;
    v_window_end TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();

    -- Calculate time windows (last 2 complete minutes)
    v_window_end := date_trunc('minute', NOW() - INTERVAL '1 minute');
    v_window_start := v_window_end - INTERVAL '2 minutes';

    INSERT INTO peer_traffic_metrics_1min (
        time, agent_id, interface_name, peer_public_key,
        rx_bytes, tx_bytes,
        connected_ip, last_handshake, is_connected
    )
    SELECT
        date_trunc('minute', timestamp) AS time,
        agent_id,
        interface_name,
        peer_public_key,

        -- FIX: Calculate delta instead of storing cumulative counter
        GREATEST(0, MAX(rx_bytes) - MIN(rx_bytes)) AS rx_bytes,
        GREATEST(0, MAX(tx_bytes) - MIN(tx_bytes)) AS tx_bytes,

        (array_agg(connected_ip ORDER BY timestamp DESC))[1] AS connected_ip,
        MAX(last_handshake) AS last_handshake,
        (array_agg(is_connected ORDER BY timestamp DESC))[1] AS is_connected
    FROM peer_traffic_metrics
    WHERE timestamp >= v_window_start
      AND timestamp < v_window_end
    GROUP BY date_trunc('minute', timestamp), agent_id, interface_name, peer_public_key
    ON CONFLICT (time, agent_id, interface_name, peer_public_key) DO UPDATE SET
        rx_bytes = EXCLUDED.rx_bytes,
        tx_bytes = EXCLUDED.tx_bytes,
        connected_ip = EXCLUDED.connected_ip,
        last_handshake = EXCLUDED.last_handshake,
        is_connected = EXCLUDED.is_connected;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;

    RETURN QUERY SELECT
        v_rows_inserted,
        v_window_start,
        v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$;

-- ============================================================================
-- VERIFICATION QUERIES
-- ============================================================================
-- Run these after backfill to verify correct data:

-- 1. Compare raw timeseries delta vs 1min aggregated data
-- SELECT
--     date_trunc('minute', time) as minute,
--     SUM(rx_bytes_delta) as timeseries_rx_delta
-- FROM (
--     SELECT time,
--            GREATEST(0, rx_bytes - LAG(rx_bytes) OVER (PARTITION BY agent_id, interface_name ORDER BY time)) as rx_bytes_delta
--     FROM network_metrics_timeseries
--     WHERE time >= NOW() - INTERVAL '1 hour'
-- ) deltas
-- GROUP BY minute
-- ORDER BY minute DESC;

-- 2. Check for reasonable values (should be KB/MB range, not GB/TB)
-- SELECT
--     time,
--     rx_bytes / 1024.0 / 1024.0 as rx_mb,
--     tx_bytes / 1024.0 / 1024.0 as tx_mb
-- FROM network_metrics_1min
-- WHERE time >= NOW() - INTERVAL '1 hour'
-- ORDER BY time DESC
-- LIMIT 20;
