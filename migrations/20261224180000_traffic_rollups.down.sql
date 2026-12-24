-- Restores the rollup functions of the baseline.

CREATE OR REPLACE FUNCTION public.aggregate_network_to_1min() RETURNS TABLE(rows_aggregated bigint, window_start timestamp with time zone, window_end timestamp with time zone, execution_time_ms numeric)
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

    INSERT INTO network_metrics_1min (
        time, agent_id, interface_name,
        rx_bytes, tx_bytes, rx_packets, tx_packets,
        interface_status, interface_speed_mbps, system_uptime_seconds
    )
    SELECT
        date_trunc('minute', time) AS time,
        agent_id,
        interface_name,

        -- Counter reset detection: If MIN < 10MB, use last value (traffic after reset)
        CASE
            WHEN MIN(rx_bytes) < 10000000 THEN
                (array_agg(rx_bytes ORDER BY time DESC))[1]
            ELSE
                GREATEST(0, MAX(rx_bytes) - MIN(rx_bytes))
        END AS rx_bytes,

        CASE
            WHEN MIN(tx_bytes) < 10000000 THEN
                (array_agg(tx_bytes ORDER BY time DESC))[1]
            ELSE
                GREATEST(0, MAX(tx_bytes) - MIN(tx_bytes))
        END AS tx_bytes,

        CASE
            WHEN MIN(rx_packets) < 100000 THEN
                (array_agg(rx_packets ORDER BY time DESC))[1]
            ELSE
                GREATEST(0, MAX(rx_packets) - MIN(rx_packets))
        END AS rx_packets,

        CASE
            WHEN MIN(tx_packets) < 100000 THEN
                (array_agg(tx_packets ORDER BY time DESC))[1]
            ELSE
                GREATEST(0, MAX(tx_packets) - MIN(tx_packets))
        END AS tx_packets,

        MODE() WITHIN GROUP (ORDER BY interface_status) AS interface_status,
        MAX(interface_speed_mbps) AS interface_speed_mbps,
        MAX(system_uptime_seconds) AS system_uptime_seconds
    FROM network_metrics_timeseries
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('minute', time), agent_id, interface_name
    ON CONFLICT (time, agent_id, interface_name) DO UPDATE SET
        rx_bytes = EXCLUDED.rx_bytes,
        tx_bytes = EXCLUDED.tx_bytes,
        rx_packets = EXCLUDED.rx_packets,
        tx_packets = EXCLUDED.tx_packets;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$;

CREATE OR REPLACE FUNCTION public.aggregate_network_1min_to_5min() RETURNS TABLE(rows_aggregated bigint, window_start timestamp with time zone, window_end timestamp with time zone, execution_time_ms numeric)
    LANGUAGE plpgsql
    AS $$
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

CREATE OR REPLACE FUNCTION public.aggregate_openvpn_traffic_to_1min() RETURNS TABLE(rows_aggregated bigint, window_start timestamp with time zone, window_end timestamp with time zone, execution_time_ms numeric)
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
$$;

CREATE OR REPLACE FUNCTION public.aggregate_openvpn_traffic_1min_to_5min() RETURNS TABLE(rows_aggregated bigint, window_start timestamp with time zone, window_end timestamp with time zone, execution_time_ms numeric)
    LANGUAGE plpgsql
    AS $$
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
$$;

CREATE OR REPLACE FUNCTION public.aggregate_openvpn_traffic_5min_to_hourly() RETURNS TABLE(rows_aggregated bigint, window_start timestamp with time zone, window_end timestamp with time zone, execution_time_ms numeric)
    LANGUAGE plpgsql
    AS $$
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
$$;

CREATE OR REPLACE FUNCTION public.aggregate_openvpn_traffic_hourly_to_daily() RETURNS TABLE(rows_aggregated bigint, window_start timestamp with time zone, window_end timestamp with time zone, execution_time_ms numeric)
    LANGUAGE plpgsql
    AS $$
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
$$;

CREATE OR REPLACE FUNCTION public.aggregate_ipsec_traffic_to_1min() RETURNS TABLE(rows_aggregated bigint, window_start timestamp with time zone, window_end timestamp with time zone, execution_time_ms numeric)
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
$$;

CREATE OR REPLACE FUNCTION public.aggregate_ipsec_traffic_1min_to_5min() RETURNS TABLE(rows_aggregated bigint, window_start timestamp with time zone, window_end timestamp with time zone, execution_time_ms numeric)
    LANGUAGE plpgsql
    AS $$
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
$$;

CREATE OR REPLACE FUNCTION public.aggregate_ipsec_traffic_5min_to_hourly() RETURNS TABLE(rows_aggregated bigint, window_start timestamp with time zone, window_end timestamp with time zone, execution_time_ms numeric)
    LANGUAGE plpgsql
    AS $$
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
$$;

CREATE OR REPLACE FUNCTION public.aggregate_ipsec_traffic_hourly_to_daily() RETURNS TABLE(rows_aggregated bigint, window_start timestamp with time zone, window_end timestamp with time zone, execution_time_ms numeric)
    LANGUAGE plpgsql
    AS $$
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
$$;
