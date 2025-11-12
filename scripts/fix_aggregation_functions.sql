-- ================================================================================================
-- PRIVYCS METRICS AGGREGATION FIX
-- ================================================================================================
-- Problem: Aggregation functions use MAX() on cumulative counter snapshots, which gives wrong
--          values when WireGuard peers reconnect and counters reset.
-- Solution: Convert aggregated tables to store DELTAS instead of SNAPSHOTS.
--           1min: Calculate deltas with counter reset detection (LAG window function)
--           5min/hourly: SUM deltas instead of MAX snapshots
-- ================================================================================================

-- ================================================================================================
-- 1. PEER TRAFFIC METRICS AGGREGATION
-- ================================================================================================

-- Drop old function
DROP FUNCTION IF EXISTS public.aggregate_peer_traffic_to_1min();

-- Create new 1min aggregation with counter reset detection
CREATE OR REPLACE FUNCTION public.aggregate_peer_traffic_to_1min()
RETURNS TABLE(rows_aggregated bigint, window_start timestamp with time zone, window_end timestamp with time zone, execution_time_ms numeric)
LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_window_start TIMESTAMPTZ;
    v_window_end TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();
    v_window_end := date_trunc('minute', NOW() - INTERVAL '1 minute');
    v_window_start := v_window_end - INTERVAL '2 minutes';

    -- Aggregate raw peer_traffic_metrics to 1min table with counter reset detection
    -- Use LAG window function to calculate deltas, detecting counter resets
    INSERT INTO peer_traffic_metrics_1min (
        time, agent_id, interface_name, peer_public_key,
        rx_bytes, tx_bytes,
        connected_ip, last_handshake, is_connected
    )
    WITH ordered_data AS (
        SELECT
            timestamp,
            agent_id,
            interface_name,
            peer_public_key,
            rx_bytes,
            tx_bytes,
            connected_ip,
            last_handshake,
            is_connected,
            LAG(rx_bytes) OVER (PARTITION BY agent_id, interface_name, peer_public_key ORDER BY timestamp) as prev_rx,
            LAG(tx_bytes) OVER (PARTITION BY agent_id, interface_name, peer_public_key ORDER BY timestamp) as prev_tx
        FROM peer_traffic_metrics
        WHERE timestamp >= v_window_start AND timestamp < v_window_end
    ),
    delta_data AS (
        SELECT
            date_trunc('minute', timestamp) AS time,
            agent_id,
            interface_name,
            peer_public_key,
            -- Calculate delta with counter reset detection
            CASE
                WHEN prev_rx IS NULL THEN 0  -- First record in window
                WHEN rx_bytes < prev_rx THEN rx_bytes  -- Counter reset detected
                ELSE rx_bytes - prev_rx  -- Normal delta
            END AS rx_delta,
            CASE
                WHEN prev_tx IS NULL THEN 0  -- First record in window
                WHEN tx_bytes < prev_tx THEN tx_bytes  -- Counter reset detected
                ELSE tx_bytes - prev_tx  -- Normal delta
            END AS tx_delta,
            connected_ip,
            last_handshake,
            is_connected,
            ROW_NUMBER() OVER (PARTITION BY date_trunc('minute', timestamp), agent_id, interface_name, peer_public_key ORDER BY timestamp DESC) as rn
        FROM ordered_data
    )
    SELECT
        time,
        agent_id,
        interface_name,
        peer_public_key,
        SUM(rx_delta) AS rx_bytes,  -- Sum all deltas in the minute
        SUM(tx_delta) AS tx_bytes,  -- Sum all deltas in the minute
        (array_agg(connected_ip ORDER BY rn))[1] AS connected_ip,  -- Latest value
        MAX(last_handshake) AS last_handshake,  -- Latest handshake
        (array_agg(is_connected ORDER BY rn))[1] AS is_connected  -- Latest connection status
    FROM delta_data
    GROUP BY time, agent_id, interface_name, peer_public_key
    ON CONFLICT (time, agent_id, interface_name, peer_public_key) DO UPDATE SET
        rx_bytes = EXCLUDED.rx_bytes,
        tx_bytes = EXCLUDED.tx_bytes,
        connected_ip = EXCLUDED.connected_ip,
        last_handshake = EXCLUDED.last_handshake,
        is_connected = EXCLUDED.is_connected;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$function$;

-- ================================================================================================

-- Drop old function
DROP FUNCTION IF EXISTS public.aggregate_peer_traffic_metrics_1min_to_5min();

-- Create new 5min aggregation using SUM on deltas
CREATE OR REPLACE FUNCTION public.aggregate_peer_traffic_metrics_1min_to_5min()
RETURNS TABLE(rows_aggregated bigint, window_start timestamp with time zone, window_end timestamp with time zone, execution_time_ms numeric)
LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_window_start TIMESTAMPTZ;
    v_window_end TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();

    -- Calculate 5-minute windows (last 10 minutes)
    v_window_end := date_trunc('hour', NOW()) +
                    (FLOOR(EXTRACT(MINUTE FROM NOW()) / 5) * INTERVAL '5 minutes');
    v_window_start := v_window_end - INTERVAL '10 minutes';

    -- Aggregate 1min → 5min using SUM (since 1min now stores deltas)
    INSERT INTO peer_traffic_metrics_5min (
        time, agent_id, interface_name, peer_public_key,
        rx_bytes, tx_bytes,
        connected_ip, last_handshake, is_connected
    )
    SELECT
        date_trunc('hour', time) + (FLOOR(EXTRACT(MINUTE FROM time) / 5) * INTERVAL '5 minutes') AS time,
        agent_id,
        interface_name,
        peer_public_key,
        SUM(rx_bytes) AS rx_bytes,  -- Changed from MAX to SUM (deltas)
        SUM(tx_bytes) AS tx_bytes,  -- Changed from MAX to SUM (deltas)
        (array_agg(connected_ip ORDER BY time DESC))[1] AS connected_ip,
        MAX(last_handshake) AS last_handshake,
        (array_agg(is_connected ORDER BY time DESC))[1] AS is_connected
    FROM peer_traffic_metrics_1min
    WHERE time >= v_window_start
      AND time < v_window_end
    GROUP BY date_trunc('hour', time) + (FLOOR(EXTRACT(MINUTE FROM time) / 5) * INTERVAL '5 minutes'),
             agent_id, interface_name, peer_public_key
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
$function$;

-- ================================================================================================

-- Drop old function
DROP FUNCTION IF EXISTS public.aggregate_peer_traffic_metrics_5min_to_hourly();

-- Create new hourly aggregation using SUM on deltas
CREATE OR REPLACE FUNCTION public.aggregate_peer_traffic_metrics_5min_to_hourly()
RETURNS TABLE(rows_aggregated bigint, window_start timestamp with time zone, window_end timestamp with time zone, execution_time_ms numeric)
LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_window_start TIMESTAMPTZ;
    v_window_end TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();

    -- Calculate hourly windows (last 2 complete hours)
    v_window_end := date_trunc('hour', NOW());
    v_window_start := v_window_end - INTERVAL '2 hours';

    -- Aggregate 5min → hourly using SUM (since 5min now stores deltas)
    INSERT INTO peer_traffic_metrics_hourly (
        time, agent_id, interface_name, peer_public_key,
        rx_bytes, tx_bytes,
        connected_ip, last_handshake, is_connected
    )
    SELECT
        date_trunc('hour', time) AS time,
        agent_id,
        interface_name,
        peer_public_key,
        SUM(rx_bytes) AS rx_bytes,  -- Changed from MAX to SUM (deltas)
        SUM(tx_bytes) AS tx_bytes,  -- Changed from MAX to SUM (deltas)
        (array_agg(connected_ip ORDER BY time DESC))[1] AS connected_ip,
        MAX(last_handshake) AS last_handshake,
        (array_agg(is_connected ORDER BY time DESC))[1] AS is_connected
    FROM peer_traffic_metrics_5min
    WHERE time >= v_window_start
      AND time < v_window_end
    GROUP BY date_trunc('hour', time), agent_id, interface_name, peer_public_key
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
$function$;

-- ================================================================================================
-- 2. SECURITY METRICS COMMON AGGREGATION (events_processed counters)
-- ================================================================================================

-- Drop old function
DROP FUNCTION IF EXISTS public.aggregate_security_common_to_1min();

-- Create new 1min aggregation with counter reset detection
CREATE OR REPLACE FUNCTION public.aggregate_security_common_to_1min()
RETURNS TABLE(rows_aggregated bigint, window_start timestamp with time zone, window_end timestamp with time zone, execution_time_ms numeric)
LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_window_start TIMESTAMPTZ;
    v_window_end TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();
    v_window_end := date_trunc('minute', NOW() - INTERVAL '1 minute');
    v_window_start := v_window_end - INTERVAL '2 minutes';

    -- Aggregate raw security_metrics_common to 1min table with counter reset detection
    INSERT INTO security_metrics_common_1min (
        time, agent_id, source,
        alerts_generated,
        events_processed_total, events_processed_ok, events_processed_failed,
        processing_success_rate, memory_usage_mb, cpu_usage_percent,
        active_threats, block_decisions_total, collection_duration_ms
    )
    WITH ordered_data AS (
        SELECT
            timestamp,
            agent_id,
            source,
            alerts_generated,
            events_processed_total,
            events_processed_ok,
            events_processed_failed,
            processing_success_rate,
            memory_usage_mb,
            cpu_usage_percent,
            active_threats,
            block_decisions_total,
            collection_duration_ms,
            LAG(events_processed_total) OVER (PARTITION BY agent_id, source ORDER BY timestamp) as prev_total,
            LAG(events_processed_ok) OVER (PARTITION BY agent_id, source ORDER BY timestamp) as prev_ok,
            LAG(events_processed_failed) OVER (PARTITION BY agent_id, source ORDER BY timestamp) as prev_failed
        FROM security_metrics_common
        WHERE timestamp >= v_window_start AND timestamp < v_window_end
    ),
    delta_data AS (
        SELECT
            date_trunc('minute', timestamp) AS time,
            agent_id,
            source,
            alerts_generated,
            -- Calculate delta with counter reset detection for events_processed_total
            CASE
                WHEN prev_total IS NULL THEN 0
                WHEN events_processed_total < prev_total THEN events_processed_total
                ELSE events_processed_total - prev_total
            END AS events_total_delta,
            -- Calculate delta with counter reset detection for events_processed_ok
            CASE
                WHEN prev_ok IS NULL THEN 0
                WHEN events_processed_ok < prev_ok THEN events_processed_ok
                ELSE events_processed_ok - prev_ok
            END AS events_ok_delta,
            -- Calculate delta with counter reset detection for events_processed_failed
            CASE
                WHEN prev_failed IS NULL THEN 0
                WHEN events_processed_failed < prev_failed THEN events_processed_failed
                ELSE events_processed_failed - prev_failed
            END AS events_failed_delta,
            processing_success_rate,
            memory_usage_mb,
            cpu_usage_percent,
            active_threats,
            block_decisions_total,
            collection_duration_ms,
            ROW_NUMBER() OVER (PARTITION BY date_trunc('minute', timestamp), agent_id, source ORDER BY timestamp DESC) as rn
        FROM ordered_data
    )
    SELECT
        time,
        agent_id,
        source,
        MAX(alerts_generated) AS alerts_generated,  -- Gauge: take latest
        SUM(events_total_delta) AS events_processed_total,  -- Counter: sum deltas
        SUM(events_ok_delta) AS events_processed_ok,  -- Counter: sum deltas
        SUM(events_failed_delta) AS events_processed_failed,  -- Counter: sum deltas
        AVG(processing_success_rate) AS processing_success_rate,  -- Gauge: average
        AVG(memory_usage_mb) AS memory_usage_mb,  -- Gauge: average
        AVG(cpu_usage_percent) AS cpu_usage_percent,  -- Gauge: average
        MAX(active_threats) AS active_threats,  -- Gauge: take latest
        MAX(block_decisions_total) AS block_decisions_total,  -- Gauge: take latest
        AVG(collection_duration_ms) AS collection_duration_ms  -- Gauge: average
    FROM delta_data
    GROUP BY time, agent_id, source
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

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$function$;

-- ================================================================================================

-- Drop old function
DROP FUNCTION IF EXISTS public.aggregate_security_metrics_common_1min_to_5min();

-- Create new 5min aggregation using SUM on deltas
CREATE OR REPLACE FUNCTION public.aggregate_security_metrics_common_1min_to_5min()
RETURNS TABLE(rows_aggregated bigint, window_start timestamp with time zone, window_end timestamp with time zone, execution_time_ms numeric)
LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_window_start TIMESTAMPTZ;
    v_window_end TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();

    v_window_end := date_trunc('hour', NOW()) +
                    (FLOOR(EXTRACT(MINUTE FROM NOW()) / 5) * INTERVAL '5 minutes');
    v_window_start := v_window_end - INTERVAL '10 minutes';

    INSERT INTO security_metrics_common_5min (
        time, agent_id, source,
        alerts_generated,
        events_processed_total, events_processed_ok, events_processed_failed,
        processing_success_rate, memory_usage_mb, cpu_usage_percent,
        active_threats, block_decisions_total, collection_duration_ms
    )
    SELECT
        date_trunc('hour', time) + (FLOOR(EXTRACT(MINUTE FROM time) / 5) * INTERVAL '5 minutes') AS time,
        agent_id,
        source,
        MAX(alerts_generated) AS alerts_generated,  -- Gauge: take max
        SUM(events_processed_total) AS events_processed_total,  -- Changed from MAX to SUM (deltas)
        SUM(events_processed_ok) AS events_processed_ok,  -- Changed from MAX to SUM (deltas)
        SUM(events_processed_failed) AS events_processed_failed,  -- Changed from MAX to SUM (deltas)
        AVG(processing_success_rate) AS processing_success_rate,  -- Gauge: average
        AVG(memory_usage_mb) AS memory_usage_mb,  -- Gauge: average
        AVG(cpu_usage_percent) AS cpu_usage_percent,  -- Gauge: average
        MAX(active_threats) AS active_threats,  -- Gauge: take max
        MAX(block_decisions_total) AS block_decisions_total,  -- Gauge: take max
        AVG(collection_duration_ms) AS collection_duration_ms  -- Gauge: average
    FROM security_metrics_common_1min
    WHERE time >= v_window_start
      AND time < v_window_end
    GROUP BY date_trunc('hour', time) + (FLOOR(EXTRACT(MINUTE FROM time) / 5) * INTERVAL '5 minutes'),
             agent_id, source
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

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;

    RETURN QUERY SELECT
        v_rows_inserted,
        v_window_start,
        v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$function$;

-- ================================================================================================
-- SUMMARY
-- ================================================================================================
-- Modified functions:
-- 1. aggregate_peer_traffic_to_1min - Now calculates deltas with reset detection
-- 2. aggregate_peer_traffic_metrics_1min_to_5min - Changed MAX → SUM
-- 3. aggregate_peer_traffic_metrics_5min_to_hourly - Changed MAX → SUM
-- 4. aggregate_security_common_to_1min - Now calculates deltas with reset detection
-- 5. aggregate_security_metrics_common_1min_to_5min - Changed MAX → SUM (for counters)
-- ================================================================================================
