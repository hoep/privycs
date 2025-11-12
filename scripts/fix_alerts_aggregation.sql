-- ================================================================================================
-- FIX ALERTS AGGREGATION - COUNTERS vs GAUGES
-- ================================================================================================
-- alerts_generated: COUNTER (cumulative total) → needs delta with reset detection
-- block_decisions_total: COUNTER (cumulative total) → needs delta with reset detection
-- active_threats: GAUGE (current value) → use MAX
-- ================================================================================================

-- Drop and recreate 1min aggregation with proper counter handling
DROP FUNCTION IF EXISTS public.aggregate_security_common_to_1min();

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
            -- LAG for all COUNTERS (cumulative fields)
            LAG(alerts_generated) OVER (PARTITION BY agent_id, source ORDER BY timestamp) as prev_alerts,
            LAG(events_processed_total) OVER (PARTITION BY agent_id, source ORDER BY timestamp) as prev_total,
            LAG(events_processed_ok) OVER (PARTITION BY agent_id, source ORDER BY timestamp) as prev_ok,
            LAG(events_processed_failed) OVER (PARTITION BY agent_id, source ORDER BY timestamp) as prev_failed,
            LAG(block_decisions_total) OVER (PARTITION BY agent_id, source ORDER BY timestamp) as prev_blocks
        FROM security_metrics_common
        WHERE timestamp >= v_window_start AND timestamp < v_window_end
    ),
    delta_data AS (
        SELECT
            date_trunc('minute', timestamp) AS time,
            agent_id,
            source,
            -- COUNTER: alerts_generated (delta with reset detection)
            CASE
                WHEN prev_alerts IS NULL THEN 0
                WHEN alerts_generated < prev_alerts THEN alerts_generated
                ELSE alerts_generated - prev_alerts
            END AS alerts_delta,
            -- COUNTER: events_processed_total (delta with reset detection)
            CASE
                WHEN prev_total IS NULL THEN 0
                WHEN events_processed_total < prev_total THEN events_processed_total
                ELSE events_processed_total - prev_total
            END AS events_total_delta,
            -- COUNTER: events_processed_ok (delta with reset detection)
            CASE
                WHEN prev_ok IS NULL THEN 0
                WHEN events_processed_ok < prev_ok THEN events_processed_ok
                ELSE events_processed_ok - prev_ok
            END AS events_ok_delta,
            -- COUNTER: events_processed_failed (delta with reset detection)
            CASE
                WHEN prev_failed IS NULL THEN 0
                WHEN events_processed_failed < prev_failed THEN events_processed_failed
                ELSE events_processed_failed - prev_failed
            END AS events_failed_delta,
            -- COUNTER: block_decisions_total (delta with reset detection)
            CASE
                WHEN prev_blocks IS NULL THEN 0
                WHEN block_decisions_total < prev_blocks THEN block_decisions_total
                ELSE block_decisions_total - prev_blocks
            END AS blocks_delta,
            -- GAUGES: current values (not counters)
            processing_success_rate,
            memory_usage_mb,
            cpu_usage_percent,
            active_threats,  -- GAUGE: current active threats
            collection_duration_ms,
            ROW_NUMBER() OVER (PARTITION BY date_trunc('minute', timestamp), agent_id, source ORDER BY timestamp DESC) as rn
        FROM ordered_data
    )
    SELECT
        time,
        agent_id,
        source,
        SUM(alerts_delta) AS alerts_generated,  -- COUNTER: sum deltas
        SUM(events_total_delta) AS events_processed_total,  -- COUNTER: sum deltas
        SUM(events_ok_delta) AS events_processed_ok,  -- COUNTER: sum deltas
        SUM(events_failed_delta) AS events_processed_failed,  -- COUNTER: sum deltas
        AVG(processing_success_rate) AS processing_success_rate,  -- GAUGE: average
        AVG(memory_usage_mb) AS memory_usage_mb,  -- GAUGE: average
        AVG(cpu_usage_percent) AS cpu_usage_percent,  -- GAUGE: average
        MAX(active_threats) AS active_threats,  -- GAUGE: take latest
        SUM(blocks_delta) AS block_decisions_total,  -- COUNTER: sum deltas
        AVG(collection_duration_ms) AS collection_duration_ms  -- GAUGE: average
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

-- Drop and recreate 5min aggregation with proper counter handling
DROP FUNCTION IF EXISTS public.aggregate_security_metrics_common_1min_to_5min();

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
        SUM(alerts_generated) AS alerts_generated,  -- COUNTER: sum deltas
        SUM(events_processed_total) AS events_processed_total,  -- COUNTER: sum deltas
        SUM(events_processed_ok) AS events_processed_ok,  -- COUNTER: sum deltas
        SUM(events_processed_failed) AS events_processed_failed,  -- COUNTER: sum deltas
        AVG(processing_success_rate) AS processing_success_rate,  -- GAUGE: average
        AVG(memory_usage_mb) AS memory_usage_mb,  -- GAUGE: average
        AVG(cpu_usage_percent) AS cpu_usage_percent,  -- GAUGE: average
        MAX(active_threats) AS active_threats,  -- GAUGE: take max
        SUM(block_decisions_total) AS block_decisions_total,  -- COUNTER: sum deltas
        AVG(collection_duration_ms) AS collection_duration_ms  -- GAUGE: average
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
-- Modified fields:
-- - alerts_generated: Changed from MAX (gauge) to SUM deltas (counter)
-- - block_decisions_total: Changed from MAX (gauge) to SUM deltas (counter)
-- - active_threats: Kept as MAX (gauge) - correct
-- ================================================================================================
