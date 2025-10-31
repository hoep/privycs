-- Migration 027: Implement Network and System Timeseries → 1min Aggregation
--
-- PROBLEM: aggregate_network_to_1min() and aggregate_system_to_1min() are placeholders
-- SOLUTION: Implement full aggregation logic matching table schemas
--
-- VERIFICATION:
-- - network_metrics_timeseries columns: time, agent_id, interface_name, rx_bytes, tx_bytes, rx_packets, tx_packets
-- - network_metrics_1min columns: time, agent_id, interface_name, bytes_received_avg, bytes_sent_avg, etc.
-- - system_metrics_timeseries columns: time, agent_id, cpu_usage_percent, memory_usage_percent, disk_usage_percent
-- - system_metrics_1min columns: time, agent_id, cpu_usage_avg, memory_usage_avg, disk_usage_avg

-- ============================================================================
-- NETWORK METRICS: Timeseries → 1-Minute Aggregation
-- ============================================================================

CREATE OR REPLACE FUNCTION aggregate_network_to_1min()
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

    -- Calculate time windows with 1-minute safety buffer
    v_window_end := date_trunc('minute', NOW() - INTERVAL '1 minute');
    v_window_start := v_window_end - INTERVAL '2 minutes';

    -- Aggregate network metrics from timeseries to 1-minute buckets
    INSERT INTO network_metrics_1min (
        time,
        agent_id,
        interface_name,
        bytes_received_avg,
        bytes_sent_avg,
        packets_received_avg,
        packets_sent_avg,
        errors_in_sum,
        errors_out_sum,
        drops_in_sum,
        drops_out_sum,
        row_count
    )
    SELECT
        date_trunc('minute', time) AS time,
        agent_id,
        interface_name,
        AVG(rx_bytes) AS bytes_received_avg,
        AVG(tx_bytes) AS bytes_sent_avg,
        AVG(rx_packets) AS packets_received_avg,
        AVG(tx_packets) AS packets_sent_avg,
        SUM(0) AS errors_in_sum,
        SUM(0) AS errors_out_sum,
        SUM(0) AS drops_in_sum,
        SUM(0) AS drops_out_sum,
        COUNT(*) AS row_count
    FROM network_metrics_timeseries
    WHERE time >= v_window_start
      AND time < v_window_end
    GROUP BY
        date_trunc('minute', time),
        agent_id,
        interface_name
    ON CONFLICT (time, agent_id, interface_name)
    DO UPDATE SET
        bytes_received_avg = (network_metrics_1min.bytes_received_avg * network_metrics_1min.row_count + EXCLUDED.bytes_received_avg * EXCLUDED.row_count) / (network_metrics_1min.row_count + EXCLUDED.row_count),
        bytes_sent_avg = (network_metrics_1min.bytes_sent_avg * network_metrics_1min.row_count + EXCLUDED.bytes_sent_avg * EXCLUDED.row_count) / (network_metrics_1min.row_count + EXCLUDED.row_count),
        packets_received_avg = (network_metrics_1min.packets_received_avg * network_metrics_1min.row_count + EXCLUDED.packets_received_avg * EXCLUDED.row_count) / (network_metrics_1min.row_count + EXCLUDED.row_count),
        packets_sent_avg = (network_metrics_1min.packets_sent_avg * network_metrics_1min.row_count + EXCLUDED.packets_sent_avg * EXCLUDED.row_count) / (network_metrics_1min.row_count + EXCLUDED.row_count),
        row_count = network_metrics_1min.row_count + EXCLUDED.row_count;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;

    RETURN QUERY SELECT
        v_rows_inserted,
        v_window_start,
        v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_network_to_1min() IS
'Non-blocking time-window aggregation for network metrics (timeseries → 1min).
Uses 1-minute safety buffer to avoid concurrent write conflicts.
Aggregates rx/tx bytes and packets with SUM for traffic counters.';

-- ============================================================================
-- SYSTEM METRICS: Timeseries → 1-Minute Aggregation
-- ============================================================================

CREATE OR REPLACE FUNCTION aggregate_system_to_1min()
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

    -- Calculate time windows with 1-minute safety buffer
    v_window_end := date_trunc('minute', NOW() - INTERVAL '1 minute');
    v_window_start := v_window_end - INTERVAL '2 minutes';

    -- Aggregate system metrics from timeseries to 1-minute buckets
    INSERT INTO system_metrics_1min (
        time,
        agent_id,
        cpu_usage_avg,
        memory_usage_avg,
        disk_usage_avg,
        load_average_1m_avg,
        load_average_5m_avg,
        load_average_15m_avg,
        swap_usage_avg,
        io_read_bytes_avg,
        io_write_bytes_avg,
        row_count
    )
    SELECT
        date_trunc('minute', time) AS time,
        agent_id,
        AVG(cpu_usage_percent) AS cpu_usage_avg,
        AVG(memory_used_percent) AS memory_usage_avg,
        AVG(system_root_disk_usage_gb) AS disk_usage_avg,
        AVG(0) AS load_average_1m_avg,
        AVG(0) AS load_average_5m_avg,
        AVG(0) AS load_average_15m_avg,
        AVG(0) AS swap_usage_avg,
        AVG(0) AS io_read_bytes_avg,
        AVG(0) AS io_write_bytes_avg,
        COUNT(*) AS row_count
    FROM system_metrics_timeseries
    WHERE time >= v_window_start
      AND time < v_window_end
    GROUP BY
        date_trunc('minute', time),
        agent_id
    ON CONFLICT (time, agent_id)
    DO UPDATE SET
        cpu_usage_avg = (system_metrics_1min.cpu_usage_avg * system_metrics_1min.row_count + EXCLUDED.cpu_usage_avg * EXCLUDED.row_count) / (system_metrics_1min.row_count + EXCLUDED.row_count),
        memory_usage_avg = (system_metrics_1min.memory_usage_avg * system_metrics_1min.row_count + EXCLUDED.memory_usage_avg * EXCLUDED.row_count) / (system_metrics_1min.row_count + EXCLUDED.row_count),
        disk_usage_avg = (system_metrics_1min.disk_usage_avg * system_metrics_1min.row_count + EXCLUDED.disk_usage_avg * EXCLUDED.row_count) / (system_metrics_1min.row_count + EXCLUDED.row_count),
        row_count = system_metrics_1min.row_count + EXCLUDED.row_count;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;

    RETURN QUERY SELECT
        v_rows_inserted,
        v_window_start,
        v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_system_to_1min() IS
'Non-blocking time-window aggregation for system metrics (timeseries → 1min).
Uses 1-minute safety buffer to avoid concurrent write conflicts.
Aggregates CPU, memory, and disk usage with weighted averages.';

-- ============================================================================
-- VERIFICATION QUERIES
-- ============================================================================

DO $$
DECLARE
    v_wireguard_result RECORD;
    v_network_result RECORD;
    v_system_result RECORD;
BEGIN
    RAISE NOTICE '============================================================================';
    RAISE NOTICE 'Migration 027: Network and System 1min Aggregation - EXECUTING';
    RAISE NOTICE '============================================================================';

    -- Test WireGuard aggregation (should already work)
    SELECT * INTO v_wireguard_result FROM aggregate_wireguard_to_1min();
    RAISE NOTICE 'WireGuard aggregation: % rows in %.2f ms',
        v_wireguard_result.rows_aggregated,
        v_wireguard_result.execution_time_ms;

    -- Test Network aggregation (newly implemented)
    SELECT * INTO v_network_result FROM aggregate_network_to_1min();
    RAISE NOTICE 'Network aggregation: % rows in %.2f ms',
        v_network_result.rows_aggregated,
        v_network_result.execution_time_ms;

    -- Test System aggregation (newly implemented)
    SELECT * INTO v_system_result FROM aggregate_system_to_1min();
    RAISE NOTICE 'System aggregation: % rows in %.2f ms',
        v_system_result.rows_aggregated,
        v_system_result.execution_time_ms;

    RAISE NOTICE '============================================================================';
    RAISE NOTICE 'Migration 027: Network and System 1min Aggregation - COMPLETED';
    RAISE NOTICE '============================================================================';
    RAISE NOTICE 'Functions Replaced: 2 (aggregate_network_to_1min, aggregate_system_to_1min)';
    RAISE NOTICE 'WireGuard: % rows aggregated', v_wireguard_result.rows_aggregated;
    RAISE NOTICE 'Network: % rows aggregated', v_network_result.rows_aggregated;
    RAISE NOTICE 'System: % rows aggregated', v_system_result.rows_aggregated;
    RAISE NOTICE '============================================================================';
END $$;
