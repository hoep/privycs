-- Traffic rollups.
--
-- network: the step from one to five minutes stored the spread between the
-- minutes instead of their sum, so every chart longer than an hour showed a
-- fraction of the traffic; and an interface with a counter below 10 MB had its
-- whole counter stored as traffic again every minute.
-- OpenVPN and IPSec: a sample a minute has no difference within the minute, so
-- the rollup was empty, and the later steps added a window that they had
-- already counted.
--
-- Every step now stores the traffic of its period and overwrites the row.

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
    v_window_start := v_window_end - INTERVAL '5 minutes';

    INSERT INTO network_metrics_1min (
        time, agent_id, interface_name,
        rx_bytes, tx_bytes, rx_packets, tx_packets,
        interface_status, interface_speed_mbps, system_uptime_seconds
    )
    SELECT
        date_trunc('minute', time) AS time,
        agent_id,
        interface_name,

        SUM(rx_bytes_inc) AS rx_bytes,
        SUM(tx_bytes_inc) AS tx_bytes,
        SUM(rx_packets_inc) AS rx_packets,
        SUM(tx_packets_inc) AS tx_packets,

        MODE() WITHIN GROUP (ORDER BY interface_status) AS interface_status,
        MAX(interface_speed_mbps) AS interface_speed_mbps,
        MAX(system_uptime_seconds) AS system_uptime_seconds
    FROM (
        SELECT *,
            CASE WHEN rx_bytes < LAG(rx_bytes) OVER w THEN rx_bytes ELSE COALESCE(rx_bytes - LAG(rx_bytes) OVER w, 0) END AS rx_bytes_inc,
            CASE WHEN tx_bytes < LAG(tx_bytes) OVER w THEN tx_bytes ELSE COALESCE(tx_bytes - LAG(tx_bytes) OVER w, 0) END AS tx_bytes_inc,
            CASE WHEN rx_packets < LAG(rx_packets) OVER w THEN rx_packets ELSE COALESCE(rx_packets - LAG(rx_packets) OVER w, 0) END AS rx_packets_inc,
            CASE WHEN tx_packets < LAG(tx_packets) OVER w THEN tx_packets ELSE COALESCE(tx_packets - LAG(tx_packets) OVER w, 0) END AS tx_packets_inc
        FROM network_metrics_timeseries
        WHERE time >= v_window_start - INTERVAL '5 minutes' AND time < v_window_end
        WINDOW w AS (PARTITION BY agent_id, interface_name ORDER BY time)
    ) samples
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
    v_window_end := date_trunc('hour', NOW() - INTERVAL '5 minutes') + 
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
        SUM(rx_bytes) AS rx_bytes,
        SUM(tx_bytes) AS tx_bytes,
        SUM(rx_packets) AS rx_packets,
        SUM(tx_packets) AS tx_packets,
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
    v_window_start := v_window_end - INTERVAL '5 minutes';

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
        SUM(bytes_received_inc) AS rx_bytes,
        SUM(bytes_sent_inc) AS tx_bytes,
        (array_agg(real_address ORDER BY time DESC))[1] AS real_address,
        (array_agg(virtual_address ORDER BY time DESC))[1] AS virtual_address,
        bool_or(is_connected) AS is_connected,
        MAX(connected_since) AS connected_since,
        AVG(latency_ms) FILTER (WHERE latency_ms IS NOT NULL) AS latency_ms_avg,
        MAX(latency_ms) FILTER (WHERE latency_ms IS NOT NULL) AS latency_ms_max,
        AVG(packet_loss_percent) FILTER (WHERE packet_loss_percent IS NOT NULL) AS packet_loss_percent_avg
    FROM (
        SELECT *,
            CASE WHEN bytes_received < LAG(bytes_received) OVER w THEN bytes_received ELSE COALESCE(bytes_received - LAG(bytes_received) OVER w, 0) END AS bytes_received_inc,
            CASE WHEN bytes_sent < LAG(bytes_sent) OVER w THEN bytes_sent ELSE COALESCE(bytes_sent - LAG(bytes_sent) OVER w, 0) END AS bytes_sent_inc
        FROM openvpn_traffic_timeseries
        WHERE time >= v_window_start - INTERVAL '5 minutes' AND time < v_window_end
        WINDOW w AS (PARTITION BY agent_id, interface_name, common_name ORDER BY time)
    ) samples
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('minute', time), agent_id, interface_name, common_name
    HAVING COUNT(*) > 0
    ON CONFLICT (time, agent_id, interface_name, common_name) DO UPDATE SET
        rx_bytes = EXCLUDED.rx_bytes,
        tx_bytes = EXCLUDED.tx_bytes,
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
        rx_bytes = EXCLUDED.rx_bytes,
        tx_bytes = EXCLUDED.tx_bytes,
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
        rx_bytes = EXCLUDED.rx_bytes,
        tx_bytes = EXCLUDED.tx_bytes,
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
        rx_bytes = EXCLUDED.rx_bytes,
        tx_bytes = EXCLUDED.tx_bytes,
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
    v_window_start := v_window_end - INTERVAL '5 minutes';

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
        SUM(bytes_in_inc) AS rx_bytes,
        SUM(bytes_out_inc) AS tx_bytes,
        (array_agg(remote_id ORDER BY time DESC))[1] AS remote_id,
        (array_agg(virtual_ip ORDER BY time DESC))[1] AS virtual_ip,
        (array_agg(remote_address ORDER BY time DESC))[1] AS remote_address,
        bool_or(is_connected) AS is_connected,
        AVG(latency_ms) FILTER (WHERE latency_ms IS NOT NULL) AS latency_ms_avg,
        MAX(latency_ms) FILTER (WHERE latency_ms IS NOT NULL) AS latency_ms_max,
        AVG(packet_loss_percent) FILTER (WHERE packet_loss_percent IS NOT NULL) AS packet_loss_percent_avg
    FROM (
        SELECT *,
            CASE WHEN bytes_in < LAG(bytes_in) OVER w THEN bytes_in ELSE COALESCE(bytes_in - LAG(bytes_in) OVER w, 0) END AS bytes_in_inc,
            CASE WHEN bytes_out < LAG(bytes_out) OVER w THEN bytes_out ELSE COALESCE(bytes_out - LAG(bytes_out) OVER w, 0) END AS bytes_out_inc
        FROM ipsec_traffic_timeseries
        WHERE time >= v_window_start - INTERVAL '5 minutes' AND time < v_window_end
        WINDOW w AS (PARTITION BY agent_id, interface_name, connection_name ORDER BY time)
    ) samples
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('minute', time), agent_id, interface_name, connection_name
    HAVING COUNT(*) > 0
    ON CONFLICT (time, agent_id, interface_name, connection_name) DO UPDATE SET
        rx_bytes = EXCLUDED.rx_bytes,
        tx_bytes = EXCLUDED.tx_bytes,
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
        rx_bytes = EXCLUDED.rx_bytes,
        tx_bytes = EXCLUDED.tx_bytes,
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
        rx_bytes = EXCLUDED.rx_bytes,
        tx_bytes = EXCLUDED.tx_bytes,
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
        rx_bytes = EXCLUDED.rx_bytes,
        tx_bytes = EXCLUDED.tx_bytes,
        is_connected = EXCLUDED.is_connected,
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_max = GREATEST(ipsec_traffic_metrics_daily.latency_ms_max, EXCLUDED.latency_ms_max),
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$;
