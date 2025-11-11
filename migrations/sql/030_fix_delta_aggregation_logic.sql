-- Migration: Fix delta calculation for cumulative counters in metrics aggregation
-- Version: 0.7.1.162
-- Description: Replaces SUM() with proper DELTA calculation (MAX-MIN) to handle counter resets
--
-- CRITICAL FIX: Network metrics (rx_bytes, tx_bytes) are CUMULATIVE COUNTERS that reset
-- on service restart. Previous aggregation used SUM() causing 10x data inflation.
--
-- Counter resets found: 11 in 7 days
-- Impact: wgRouter1 showed 19 GB (wrong) vs 1.77 GB (correct)

-- ============================================================================
-- FIXED: 1min → 5min aggregation with DELTA logic
-- ============================================================================
CREATE OR REPLACE FUNCTION aggregate_network_1min_to_5min()
RETURNS TABLE(rows_aggregated bigint, window_start timestamptz, window_end timestamptz, execution_time_ms numeric)
LANGUAGE plpgsql AS $$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_window_start TIMESTAMPTZ;
    v_window_end TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();

    -- Calculate time windows with 5-minute safety buffer
    v_window_end := date_trunc('hour', NOW()) +
                    INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM NOW() - INTERVAL '5 minutes') / 5);
    v_window_start := v_window_end - INTERVAL '30 minutes';

    INSERT INTO network_metrics_5min (
        time, agent_id, interface_name,
        rx_bytes, tx_bytes, rx_packets, tx_packets,
        interface_status, interface_speed_mbps, system_uptime_seconds
    )
    SELECT
        date_trunc('hour', time) + INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM time) / 5) AS time,
        agent_id, interface_name,
        -- DELTA calculation: MAX - MIN per 5min window (handles counter resets)
        GREATEST(0, MAX(rx_bytes) - MIN(rx_bytes)) AS rx_bytes,
        GREATEST(0, MAX(tx_bytes) - MIN(tx_bytes)) AS tx_bytes,
        GREATEST(0, MAX(rx_packets) - MIN(rx_packets)) AS rx_packets,
        GREATEST(0, MAX(tx_packets) - MIN(tx_packets)) AS tx_packets,
        MODE() WITHIN GROUP (ORDER BY interface_status) AS interface_status,
        MAX(interface_speed_mbps) AS interface_speed_mbps,
        MAX(system_uptime_seconds) AS system_uptime_seconds
    FROM network_metrics_1min
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY
        date_trunc('hour', time) + INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM time) / 5),
        agent_id, interface_name
    ON CONFLICT (time, agent_id, interface_name) DO UPDATE SET
        rx_bytes = EXCLUDED.rx_bytes,
        tx_bytes = EXCLUDED.tx_bytes,
        rx_packets = EXCLUDED.rx_packets,
        tx_packets = EXCLUDED.tx_packets,
        interface_status = EXCLUDED.interface_status,
        interface_speed_mbps = EXCLUDED.interface_speed_mbps,
        system_uptime_seconds = EXCLUDED.system_uptime_seconds;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;

    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$;

COMMENT ON FUNCTION aggregate_network_1min_to_5min() IS 'Aggregates network metrics from 1min to 5min using DELTA calculation (MAX-MIN) to handle counter resets correctly';

-- ============================================================================
-- FIXED: 5min → hourly with SUM of deltas
-- ============================================================================
CREATE OR REPLACE FUNCTION aggregate_network_5min_to_hourly()
RETURNS TABLE(rows_aggregated bigint, window_start timestamptz, window_end timestamptz, execution_time_ms numeric)
LANGUAGE plpgsql AS $$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_window_start TIMESTAMPTZ;
    v_window_end TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();

    v_window_end := date_trunc('hour', NOW() - INTERVAL '1 hour');
    v_window_start := v_window_end - INTERVAL '6 hours';

    INSERT INTO network_metrics_hourly (
        time, agent_id, interface_name,
        rx_bytes, tx_bytes, rx_packets, tx_packets,
        interface_status, interface_speed_mbps, system_uptime_seconds
    )
    SELECT
        date_trunc('hour', time) AS time,
        agent_id, interface_name,
        -- SUM the deltas (5min table now contains deltas, not cumulative counters)
        SUM(rx_bytes) AS rx_bytes,
        SUM(tx_bytes) AS tx_bytes,
        SUM(rx_packets) AS rx_packets,
        SUM(tx_packets) AS tx_packets,
        MODE() WITHIN GROUP (ORDER BY interface_status) AS interface_status,
        MAX(interface_speed_mbps) AS interface_speed_mbps,
        MAX(system_uptime_seconds) AS system_uptime_seconds
    FROM network_metrics_5min
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('hour', time), agent_id, interface_name
    ON CONFLICT (time, agent_id, interface_name) DO UPDATE SET
        rx_bytes = EXCLUDED.rx_bytes,
        tx_bytes = EXCLUDED.tx_bytes,
        rx_packets = EXCLUDED.rx_packets,
        tx_packets = EXCLUDED.tx_packets,
        interface_status = EXCLUDED.interface_status,
        interface_speed_mbps = EXCLUDED.interface_speed_mbps,
        system_uptime_seconds = EXCLUDED.system_uptime_seconds;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;

    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$;

COMMENT ON FUNCTION aggregate_network_5min_to_hourly() IS 'Aggregates 5min deltas to hourly using SUM (5min table contains deltas after v0.7.1.162 fix)';

-- ============================================================================
-- Note: Full data backfill required after this migration
-- ============================================================================
-- Run manually after migration:
--
-- TRUNCATE network_metrics_5min, network_metrics_hourly, network_metrics_daily;
--
-- -- Backfill 5min with delta logic (takes ~30 seconds)
-- INSERT INTO network_metrics_5min (...)
-- SELECT ... GREATEST(0, MAX(rx_bytes) - MIN(rx_bytes)) ... FROM network_metrics_1min ...
--
-- -- Backfill hourly and daily
-- INSERT INTO network_metrics_hourly (...) SELECT ... SUM(...) FROM network_metrics_5min ...
-- INSERT INTO network_metrics_daily (...) SELECT ... SUM(...) FROM network_metrics_hourly ...
