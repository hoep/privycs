-- ============================================================================
-- IPSEC AGGREGATION FUNCTIONS
-- ============================================================================
-- Version: 1.0.0
-- Date: 2026-02-08
-- Description: Non-blocking aggregation functions for IPSec traffic metrics
-- Pattern: Same as OpenVPN (timeseries -> 1min -> 5min -> hourly -> daily)
-- ============================================================================

-- ============================================================================
-- 1. TIMESERIES -> 1MIN AGGREGATION (Raw cumulative counters to deltas)
-- ============================================================================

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
    -- Process data from 3 minutes ago to 1 minute ago (completed window only)
    v_window_end := date_trunc('minute', NOW() - INTERVAL '1 minute');
    v_window_start := v_window_end - INTERVAL '2 minutes';

    -- Calculate DELTAS from cumulative counters (same approach as OpenVPN)
    -- strongSwan reports cumulative bytes_in/bytes_out per child SA
    INSERT INTO ipsec_traffic_metrics_1min (
        time, agent_id, interface_name, connection_name,
        rx_bytes, tx_bytes,
        remote_id, virtual_ip, remote_address, is_connected
    )
    SELECT
        date_trunc('minute', time) AS time,
        agent_id,
        interface_name,
        connection_name,
        -- Calculate delta: max - min within the minute window
        -- GREATEST to avoid negative values on counter resets
        GREATEST(0, MAX(bytes_in) - MIN(bytes_in)) AS rx_bytes,
        GREATEST(0, MAX(bytes_out) - MIN(bytes_out)) AS tx_bytes,
        -- Use the latest values for state fields
        (array_agg(remote_id ORDER BY time DESC))[1] AS remote_id,
        (array_agg(virtual_ip ORDER BY time DESC))[1] AS virtual_ip,
        (array_agg(remote_address ORDER BY time DESC))[1] AS remote_address,
        bool_or(is_connected) AS is_connected
    FROM ipsec_traffic_timeseries
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('minute', time), agent_id, interface_name, connection_name
    HAVING COUNT(*) > 0
    ON CONFLICT (time, agent_id, interface_name, connection_name) DO UPDATE SET
        rx_bytes = ipsec_traffic_metrics_1min.rx_bytes + EXCLUDED.rx_bytes,
        tx_bytes = ipsec_traffic_metrics_1min.tx_bytes + EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_ipsec_traffic_to_1min() IS
'Aggregates IPSec raw timeseries traffic data to 1-minute intervals.
Converts cumulative byte counters to deltas (traffic per minute).
Non-blocking: processes only completed time windows.';

-- ============================================================================
-- 2. 1MIN -> 5MIN AGGREGATION
-- ============================================================================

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
    -- Process completed 5-minute windows only
    v_window_end := date_trunc('hour', NOW() - INTERVAL '5 minutes') +
                    INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM (NOW() - INTERVAL '5 minutes')) / 5);
    v_window_start := v_window_end - INTERVAL '10 minutes';

    INSERT INTO ipsec_traffic_metrics_5min (
        time, agent_id, interface_name, connection_name,
        rx_bytes, tx_bytes,
        remote_id, virtual_ip, remote_address, is_connected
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
        bool_or(is_connected) AS is_connected
    FROM ipsec_traffic_metrics_1min
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('hour', time) + INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM time) / 5),
             agent_id, interface_name, connection_name
    ON CONFLICT (time, agent_id, interface_name, connection_name) DO UPDATE SET
        rx_bytes = ipsec_traffic_metrics_5min.rx_bytes + EXCLUDED.rx_bytes,
        tx_bytes = ipsec_traffic_metrics_5min.tx_bytes + EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_ipsec_traffic_1min_to_5min() IS
'Aggregates IPSec 1-minute traffic metrics to 5-minute intervals.
Sums traffic deltas within each 5-minute window.
Non-blocking: processes only completed time windows.';

-- ============================================================================
-- 3. 5MIN -> HOURLY AGGREGATION
-- ============================================================================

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
    -- Process completed hourly windows only
    v_window_end := date_trunc('hour', NOW() - INTERVAL '1 hour');
    v_window_start := v_window_end - INTERVAL '2 hours';

    INSERT INTO ipsec_traffic_metrics_hourly (
        time, agent_id, interface_name, connection_name,
        rx_bytes, tx_bytes,
        remote_id, virtual_ip, remote_address, is_connected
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
        bool_or(is_connected) AS is_connected
    FROM ipsec_traffic_metrics_5min
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('hour', time), agent_id, interface_name, connection_name
    ON CONFLICT (time, agent_id, interface_name, connection_name) DO UPDATE SET
        rx_bytes = ipsec_traffic_metrics_hourly.rx_bytes + EXCLUDED.rx_bytes,
        tx_bytes = ipsec_traffic_metrics_hourly.tx_bytes + EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_ipsec_traffic_5min_to_hourly() IS
'Aggregates IPSec 5-minute traffic metrics to hourly intervals.
Sums traffic deltas within each hour.
Non-blocking: processes only completed time windows.';

-- ============================================================================
-- 4. HOURLY -> DAILY AGGREGATION
-- ============================================================================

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
    -- Process yesterday's data (completed day only)
    v_window_end := date_trunc('day', NOW());
    v_window_start := v_window_end - INTERVAL '2 days';

    INSERT INTO ipsec_traffic_metrics_daily (
        time, agent_id, interface_name, connection_name,
        rx_bytes, tx_bytes,
        remote_id, virtual_ip, remote_address, is_connected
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
        bool_or(is_connected) AS is_connected
    FROM ipsec_traffic_metrics_hourly
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('day', time), agent_id, interface_name, connection_name
    ON CONFLICT (time, agent_id, interface_name, connection_name) DO UPDATE SET
        rx_bytes = ipsec_traffic_metrics_daily.rx_bytes + EXCLUDED.rx_bytes,
        tx_bytes = ipsec_traffic_metrics_daily.tx_bytes + EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_ipsec_traffic_hourly_to_daily() IS
'Aggregates IPSec hourly traffic metrics to daily intervals.
Sums traffic deltas for each day.
Non-blocking: processes only completed time windows.';

-- ============================================================================
-- 5. DATA CLEANUP FUNCTIONS (for retention policy)
-- ============================================================================

-- Cleanup functions use hardcoded retention defaults.
-- Global retention is managed by the preset system in data_retention_config.

CREATE OR REPLACE FUNCTION cleanup_ipsec_traffic_timeseries()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    v_start TIMESTAMPTZ := clock_timestamp();
    v_deleted INTEGER;
BEGIN
    DELETE FROM ipsec_traffic_timeseries
    WHERE time < NOW() - INTERVAL '24 hours';
    GET DIAGNOSTICS v_deleted = ROW_COUNT;
    RETURN QUERY SELECT v_deleted, clock_timestamp() - v_start;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION cleanup_ipsec_traffic_1min()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    v_start TIMESTAMPTZ := clock_timestamp();
    v_deleted INTEGER;
BEGIN
    DELETE FROM ipsec_traffic_metrics_1min
    WHERE time < NOW() - INTERVAL '7 days';
    GET DIAGNOSTICS v_deleted = ROW_COUNT;
    RETURN QUERY SELECT v_deleted, clock_timestamp() - v_start;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION cleanup_ipsec_traffic_5min()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    v_start TIMESTAMPTZ := clock_timestamp();
    v_deleted INTEGER;
BEGIN
    DELETE FROM ipsec_traffic_metrics_5min
    WHERE time < NOW() - INTERVAL '30 days';
    GET DIAGNOSTICS v_deleted = ROW_COUNT;
    RETURN QUERY SELECT v_deleted, clock_timestamp() - v_start;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION cleanup_ipsec_traffic_hourly()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    v_start TIMESTAMPTZ := clock_timestamp();
    v_deleted INTEGER;
BEGIN
    DELETE FROM ipsec_traffic_metrics_hourly
    WHERE time < NOW() - INTERVAL '90 days';
    GET DIAGNOSTICS v_deleted = ROW_COUNT;
    RETURN QUERY SELECT v_deleted, clock_timestamp() - v_start;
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
    AND p.proname LIKE 'aggregate_ipsec%';

    RAISE NOTICE 'IPSec aggregation functions created: %', v_func_count;

    IF v_func_count < 4 THEN
        RAISE EXCEPTION 'Expected at least 4 IPSec aggregation functions, got %', v_func_count;
    END IF;
END $$;

SELECT 'IPSec aggregation functions migration completed successfully' AS status;
