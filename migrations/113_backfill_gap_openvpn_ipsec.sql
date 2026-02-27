-- Migration 113: Create backfill_gap functions for OpenVPN and IPSec aggregation tables
-- Purpose: Enable gap-filling for OpenVPN and IPSec traffic metrics in the maintenance UI
-- Pattern: Matches existing backfill_gap functions (e.g., site_gateway_latency)

-- ============================================================================
-- OPENVPN BACKFILL GAP FUNCTIONS
-- ============================================================================

-- backfill_gap_openvpn_traffic_metrics_1min: timeseries -> 1min
CREATE OR REPLACE FUNCTION backfill_gap_openvpn_traffic_metrics_1min(
    p_start_time TIMESTAMPTZ,
    p_end_time TIMESTAMPTZ
)
RETURNS TABLE(rows_aggregated BIGINT, execution_time_ms NUMERIC)
LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();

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
    WHERE time >= p_start_time AND time < p_end_time
    GROUP BY date_trunc('minute', time), agent_id, interface_name, common_name
    HAVING COUNT(*) > 0
    ON CONFLICT (time, agent_id, interface_name, common_name) DO UPDATE SET
        rx_bytes = EXCLUDED.rx_bytes,
        tx_bytes = EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected,
        connected_since = GREATEST(openvpn_traffic_metrics_1min.connected_since, EXCLUDED.connected_since),
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_max = EXCLUDED.latency_ms_max,
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$function$;

-- backfill_gap_openvpn_traffic_metrics_5min: 1min -> 5min
CREATE OR REPLACE FUNCTION backfill_gap_openvpn_traffic_metrics_5min(
    p_start_time TIMESTAMPTZ,
    p_end_time TIMESTAMPTZ
)
RETURNS TABLE(rows_aggregated BIGINT, execution_time_ms NUMERIC)
LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();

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
    WHERE time >= p_start_time AND time < p_end_time
    GROUP BY date_trunc('hour', time) + INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM time) / 5),
             agent_id, interface_name, common_name
    ON CONFLICT (time, agent_id, interface_name, common_name) DO UPDATE SET
        rx_bytes = EXCLUDED.rx_bytes,
        tx_bytes = EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected,
        connected_since = GREATEST(openvpn_traffic_metrics_5min.connected_since, EXCLUDED.connected_since),
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_max = EXCLUDED.latency_ms_max,
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$function$;

-- backfill_gap_openvpn_traffic_metrics_hourly: 5min -> hourly
CREATE OR REPLACE FUNCTION backfill_gap_openvpn_traffic_metrics_hourly(
    p_start_time TIMESTAMPTZ,
    p_end_time TIMESTAMPTZ
)
RETURNS TABLE(rows_aggregated BIGINT, execution_time_ms NUMERIC)
LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();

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
    WHERE time >= p_start_time AND time < p_end_time
    GROUP BY date_trunc('hour', time), agent_id, interface_name, common_name
    ON CONFLICT (time, agent_id, interface_name, common_name) DO UPDATE SET
        rx_bytes = EXCLUDED.rx_bytes,
        tx_bytes = EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected,
        connected_since = GREATEST(openvpn_traffic_metrics_hourly.connected_since, EXCLUDED.connected_since),
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_max = EXCLUDED.latency_ms_max,
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$function$;

-- backfill_gap_openvpn_traffic_metrics_daily: hourly -> daily
CREATE OR REPLACE FUNCTION backfill_gap_openvpn_traffic_metrics_daily(
    p_start_time TIMESTAMPTZ,
    p_end_time TIMESTAMPTZ
)
RETURNS TABLE(rows_aggregated BIGINT, execution_time_ms NUMERIC)
LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();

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
    WHERE time >= p_start_time AND time < p_end_time
    GROUP BY date_trunc('day', time), agent_id, interface_name, common_name
    ON CONFLICT (time, agent_id, interface_name, common_name) DO UPDATE SET
        rx_bytes = EXCLUDED.rx_bytes,
        tx_bytes = EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected,
        connected_since = GREATEST(openvpn_traffic_metrics_daily.connected_since, EXCLUDED.connected_since),
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_max = EXCLUDED.latency_ms_max,
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$function$;

-- ============================================================================
-- IPSEC BACKFILL GAP FUNCTIONS
-- ============================================================================

-- backfill_gap_ipsec_traffic_metrics_1min: timeseries -> 1min
CREATE OR REPLACE FUNCTION backfill_gap_ipsec_traffic_metrics_1min(
    p_start_time TIMESTAMPTZ,
    p_end_time TIMESTAMPTZ
)
RETURNS TABLE(rows_aggregated BIGINT, execution_time_ms NUMERIC)
LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();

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
    WHERE time >= p_start_time AND time < p_end_time
    GROUP BY date_trunc('minute', time), agent_id, interface_name, connection_name
    HAVING COUNT(*) > 0
    ON CONFLICT (time, agent_id, interface_name, connection_name) DO UPDATE SET
        rx_bytes = EXCLUDED.rx_bytes,
        tx_bytes = EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected,
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_max = EXCLUDED.latency_ms_max,
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$function$;

-- backfill_gap_ipsec_traffic_metrics_5min: 1min -> 5min
CREATE OR REPLACE FUNCTION backfill_gap_ipsec_traffic_metrics_5min(
    p_start_time TIMESTAMPTZ,
    p_end_time TIMESTAMPTZ
)
RETURNS TABLE(rows_aggregated BIGINT, execution_time_ms NUMERIC)
LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();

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
    WHERE time >= p_start_time AND time < p_end_time
    GROUP BY date_trunc('hour', time) + INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM time) / 5),
             agent_id, interface_name, connection_name
    ON CONFLICT (time, agent_id, interface_name, connection_name) DO UPDATE SET
        rx_bytes = EXCLUDED.rx_bytes,
        tx_bytes = EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected,
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_max = EXCLUDED.latency_ms_max,
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$function$;

-- backfill_gap_ipsec_traffic_metrics_hourly: 5min -> hourly
CREATE OR REPLACE FUNCTION backfill_gap_ipsec_traffic_metrics_hourly(
    p_start_time TIMESTAMPTZ,
    p_end_time TIMESTAMPTZ
)
RETURNS TABLE(rows_aggregated BIGINT, execution_time_ms NUMERIC)
LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();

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
    WHERE time >= p_start_time AND time < p_end_time
    GROUP BY date_trunc('hour', time), agent_id, interface_name, connection_name
    ON CONFLICT (time, agent_id, interface_name, connection_name) DO UPDATE SET
        rx_bytes = EXCLUDED.rx_bytes,
        tx_bytes = EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected,
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_max = EXCLUDED.latency_ms_max,
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$function$;

-- backfill_gap_ipsec_traffic_metrics_daily: hourly -> daily
CREATE OR REPLACE FUNCTION backfill_gap_ipsec_traffic_metrics_daily(
    p_start_time TIMESTAMPTZ,
    p_end_time TIMESTAMPTZ
)
RETURNS TABLE(rows_aggregated BIGINT, execution_time_ms NUMERIC)
LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();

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
    WHERE time >= p_start_time AND time < p_end_time
    GROUP BY date_trunc('day', time), agent_id, interface_name, connection_name
    ON CONFLICT (time, agent_id, interface_name, connection_name) DO UPDATE SET
        rx_bytes = EXCLUDED.rx_bytes,
        tx_bytes = EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected,
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_max = EXCLUDED.latency_ms_max,
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$function$;

-- ============================================================================
-- VERIFICATION
-- ============================================================================
DO $$
DECLARE
    function_count INTEGER;
BEGIN
    SELECT COUNT(*) INTO function_count
    FROM pg_proc p
    JOIN pg_namespace n ON p.pronamespace = n.oid
    WHERE n.nspname = 'public'
      AND (p.proname LIKE 'backfill_gap_openvpn_traffic_metrics_%'
           OR p.proname LIKE 'backfill_gap_ipsec_traffic_metrics_%');

    RAISE NOTICE 'Migration 113 completed successfully:';
    RAISE NOTICE '  - Backfill gap functions created: %', function_count;

    IF function_count < 8 THEN
        RAISE WARNING 'Expected 8 backfill gap functions, found %', function_count;
    END IF;
END $$;
