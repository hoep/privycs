-- ============================================================================
-- OPENVPN AGGREGATION FUNCTIONS
-- ============================================================================
-- Version: 1.0.0
-- Date: 2025-11-28
-- Description: Non-blocking aggregation functions for OpenVPN traffic metrics
-- Pattern: Same as WireGuard/peer_traffic aggregation (timeseries -> 1min -> 5min -> hourly -> daily)
-- ============================================================================

-- ============================================================================
-- 1. TIMESERIES -> 1MIN AGGREGATION (Raw cumulative counters to deltas)
-- ============================================================================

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
    -- Process data from 3 minutes ago to 1 minute ago (completed window only)
    v_window_end := date_trunc('minute', NOW() - INTERVAL '1 minute');
    v_window_start := v_window_end - INTERVAL '2 minutes';

    -- Calculate DELTAS from cumulative counters (same approach as WireGuard)
    -- OpenVPN reports cumulative bytes_received/bytes_sent per client
    INSERT INTO openvpn_traffic_metrics_1min (
        time, agent_id, interface_name, common_name,
        rx_bytes, tx_bytes,
        real_address, virtual_address, is_connected, connected_since
    )
    SELECT
        date_trunc('minute', time) AS time,
        agent_id,
        interface_name,
        common_name,
        -- Calculate delta: max - min within the minute window
        -- This handles counter resets by using GREATEST to avoid negative values
        GREATEST(0, MAX(bytes_received) - MIN(bytes_received)) AS rx_bytes,
        GREATEST(0, MAX(bytes_sent) - MIN(bytes_sent)) AS tx_bytes,
        -- Use the latest values for state fields
        (array_agg(real_address ORDER BY time DESC))[1] AS real_address,
        (array_agg(virtual_address ORDER BY time DESC))[1] AS virtual_address,
        bool_or(is_connected) AS is_connected,
        MAX(connected_since) AS connected_since
    FROM openvpn_traffic_timeseries
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('minute', time), agent_id, interface_name, common_name
    HAVING COUNT(*) > 0
    ON CONFLICT (time, agent_id, interface_name, common_name) DO UPDATE SET
        rx_bytes = openvpn_traffic_metrics_1min.rx_bytes + EXCLUDED.rx_bytes,
        tx_bytes = openvpn_traffic_metrics_1min.tx_bytes + EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected,
        connected_since = GREATEST(openvpn_traffic_metrics_1min.connected_since, EXCLUDED.connected_since);

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_openvpn_traffic_to_1min() IS
'Aggregates OpenVPN raw timeseries traffic data to 1-minute intervals.
Converts cumulative byte counters to deltas (traffic per minute).
Non-blocking: processes only completed time windows.';

-- ============================================================================
-- 2. 1MIN -> 5MIN AGGREGATION
-- ============================================================================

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
    -- Process completed 5-minute windows only
    v_window_end := date_trunc('hour', NOW() - INTERVAL '5 minutes') +
                    INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM (NOW() - INTERVAL '5 minutes')) / 5);
    v_window_start := v_window_end - INTERVAL '10 minutes';

    INSERT INTO openvpn_traffic_metrics_5min (
        time, agent_id, interface_name, common_name,
        rx_bytes, tx_bytes,
        real_address, virtual_address, is_connected, connected_since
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
        MAX(connected_since) AS connected_since
    FROM openvpn_traffic_metrics_1min
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('hour', time) + INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM time) / 5),
             agent_id, interface_name, common_name
    ON CONFLICT (time, agent_id, interface_name, common_name) DO UPDATE SET
        rx_bytes = openvpn_traffic_metrics_5min.rx_bytes + EXCLUDED.rx_bytes,
        tx_bytes = openvpn_traffic_metrics_5min.tx_bytes + EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected,
        connected_since = GREATEST(openvpn_traffic_metrics_5min.connected_since, EXCLUDED.connected_since);

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_openvpn_traffic_1min_to_5min() IS
'Aggregates OpenVPN 1-minute traffic metrics to 5-minute intervals.
Sums traffic deltas within each 5-minute window.
Non-blocking: processes only completed time windows.';

-- ============================================================================
-- 3. 5MIN -> HOURLY AGGREGATION
-- ============================================================================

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
    -- Process completed hourly windows only
    v_window_end := date_trunc('hour', NOW() - INTERVAL '1 hour');
    v_window_start := v_window_end - INTERVAL '2 hours';

    INSERT INTO openvpn_traffic_metrics_hourly (
        time, agent_id, interface_name, common_name,
        rx_bytes, tx_bytes,
        real_address, virtual_address, is_connected, connected_since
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
        MAX(connected_since) AS connected_since
    FROM openvpn_traffic_metrics_5min
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('hour', time), agent_id, interface_name, common_name
    ON CONFLICT (time, agent_id, interface_name, common_name) DO UPDATE SET
        rx_bytes = openvpn_traffic_metrics_hourly.rx_bytes + EXCLUDED.rx_bytes,
        tx_bytes = openvpn_traffic_metrics_hourly.tx_bytes + EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected,
        connected_since = GREATEST(openvpn_traffic_metrics_hourly.connected_since, EXCLUDED.connected_since);

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_openvpn_traffic_5min_to_hourly() IS
'Aggregates OpenVPN 5-minute traffic metrics to hourly intervals.
Sums traffic deltas within each hour.
Non-blocking: processes only completed time windows.';

-- ============================================================================
-- 4. HOURLY -> DAILY AGGREGATION
-- ============================================================================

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
    -- Process yesterday's data (completed day only)
    v_window_end := date_trunc('day', NOW());
    v_window_start := v_window_end - INTERVAL '2 days';

    INSERT INTO openvpn_traffic_metrics_daily (
        time, agent_id, interface_name, common_name,
        rx_bytes, tx_bytes,
        real_address, virtual_address, is_connected, connected_since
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
        MAX(connected_since) AS connected_since
    FROM openvpn_traffic_metrics_hourly
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('day', time), agent_id, interface_name, common_name
    ON CONFLICT (time, agent_id, interface_name, common_name) DO UPDATE SET
        rx_bytes = openvpn_traffic_metrics_daily.rx_bytes + EXCLUDED.rx_bytes,
        tx_bytes = openvpn_traffic_metrics_daily.tx_bytes + EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected,
        connected_since = GREATEST(openvpn_traffic_metrics_daily.connected_since, EXCLUDED.connected_since);

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_openvpn_traffic_hourly_to_daily() IS
'Aggregates OpenVPN hourly traffic metrics to daily intervals.
Sums traffic deltas for each day.
Non-blocking: processes only completed time windows.';

-- ============================================================================
-- 5. INTERFACE METRICS AGGREGATION (Optional - aggregate per-interface stats)
-- ============================================================================

CREATE OR REPLACE FUNCTION aggregate_openvpn_interface_metrics_to_1min()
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

    -- Aggregate interface-level metrics from client timeseries
    INSERT INTO openvpn_interface_metrics_timeseries (
        time, agent_id, interface_name,
        connected_clients, total_clients,
        total_bytes_received, total_bytes_sent
    )
    SELECT
        date_trunc('minute', time) AS time,
        agent_id,
        interface_name,
        COUNT(DISTINCT CASE WHEN is_connected THEN common_name END) AS connected_clients,
        COUNT(DISTINCT common_name) AS total_clients,
        SUM(bytes_received) AS total_bytes_received,
        SUM(bytes_sent) AS total_bytes_sent
    FROM openvpn_traffic_timeseries
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('minute', time), agent_id, interface_name
    ON CONFLICT (time, agent_id, interface_name) DO UPDATE SET
        connected_clients = EXCLUDED.connected_clients,
        total_clients = EXCLUDED.total_clients,
        total_bytes_received = EXCLUDED.total_bytes_received,
        total_bytes_sent = EXCLUDED.total_bytes_sent;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_openvpn_interface_metrics_to_1min() IS
'Aggregates OpenVPN interface-level metrics (connected clients, total traffic).
Provides overview stats per interface without client-level detail.';

-- ============================================================================
-- 6. DATA CLEANUP FUNCTIONS (for retention policy)
-- ============================================================================

CREATE OR REPLACE FUNCTION cleanup_openvpn_traffic_timeseries(retention_hours INTEGER DEFAULT 24)
RETURNS INTEGER AS $$
DECLARE
    v_deleted INTEGER;
BEGIN
    DELETE FROM openvpn_traffic_timeseries
    WHERE time < NOW() - (retention_hours || ' hours')::INTERVAL;
    GET DIAGNOSTICS v_deleted = ROW_COUNT;
    RETURN v_deleted;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION cleanup_openvpn_traffic_1min(retention_days INTEGER DEFAULT 7)
RETURNS INTEGER AS $$
DECLARE
    v_deleted INTEGER;
BEGIN
    DELETE FROM openvpn_traffic_metrics_1min
    WHERE time < NOW() - (retention_days || ' days')::INTERVAL;
    GET DIAGNOSTICS v_deleted = ROW_COUNT;
    RETURN v_deleted;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION cleanup_openvpn_traffic_5min(retention_days INTEGER DEFAULT 30)
RETURNS INTEGER AS $$
DECLARE
    v_deleted INTEGER;
BEGIN
    DELETE FROM openvpn_traffic_metrics_5min
    WHERE time < NOW() - (retention_days || ' days')::INTERVAL;
    GET DIAGNOSTICS v_deleted = ROW_COUNT;
    RETURN v_deleted;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION cleanup_openvpn_traffic_hourly(retention_days INTEGER DEFAULT 90)
RETURNS INTEGER AS $$
DECLARE
    v_deleted INTEGER;
BEGIN
    DELETE FROM openvpn_traffic_metrics_hourly
    WHERE time < NOW() - (retention_days || ' days')::INTERVAL;
    GET DIAGNOSTICS v_deleted = ROW_COUNT;
    RETURN v_deleted;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- VERIFICATION
-- ============================================================================

DO $$
DECLARE
    v_func_count INTEGER;
BEGIN
    SELECT COUNT(*) INTO v_func_count
    FROM pg_proc p
    JOIN pg_namespace n ON p.pronamespace = n.oid
    WHERE n.nspname = 'public'
    AND p.proname LIKE 'aggregate_openvpn%';

    RAISE NOTICE 'OpenVPN aggregation functions created: %', v_func_count;

    IF v_func_count < 5 THEN
        RAISE EXCEPTION 'Expected at least 5 OpenVPN aggregation functions, got %', v_func_count;
    END IF;
END $$;

SELECT 'OpenVPN aggregation functions migration completed successfully' AS status;
