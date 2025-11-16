-- Migration: Create backfill_gap functions for site_gateway_latency aggregation tables
-- Purpose: Enable gap-filling for historical site latency data in continuous aggregates
-- Pattern: Matches existing system_metrics backfill_gap functions
-- Author: Privycs Infrastructure Team
-- Date: 2025-11-16

-- ============================================================================
-- FUNCTION: backfill_gap_site_gateway_latency_1min
-- ============================================================================
-- Purpose: Backfill gaps in 1-minute aggregates from raw site_gateway_latency data
-- Source: site_gateway_latency (raw measurements)
-- Target: site_gateway_latency_1min
-- ============================================================================

CREATE OR REPLACE FUNCTION backfill_gap_site_gateway_latency_1min(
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

    INSERT INTO site_gateway_latency_1min (
        time, agent_id, gateway_id, hostname,
        latency_ms_avg, latency_ms_min, latency_ms_max,
        latency_ms_p50, latency_ms_p95, latency_ms_p99,
        jitter_ms_avg,
        packet_loss_percent_avg, packet_loss_percent_max,
        packets_sent_sum, packets_received_sum,
        measurement_count, successful_measurements, failed_measurements, success_rate,
        measurement_duration_ms_avg, protocol, gateway_endpoint
    )
    SELECT
        time_bucket('1 minute'::INTERVAL, timestamp) AS time,
        agent_id,
        gateway_id,
        MAX(hostname) AS hostname,

        -- Latency aggregates
        AVG(latency_ms) AS latency_ms_avg,
        MIN(latency_ms) AS latency_ms_min,
        MAX(latency_ms) AS latency_ms_max,
        PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY latency_ms) AS latency_ms_p50,
        PERCENTILE_CONT(0.95) WITHIN GROUP (ORDER BY latency_ms) AS latency_ms_p95,
        PERCENTILE_CONT(0.99) WITHIN GROUP (ORDER BY latency_ms) AS latency_ms_p99,
        AVG(jitter_ms) AS jitter_ms_avg,

        -- Packet loss aggregates
        AVG(packet_loss_percent) AS packet_loss_percent_avg,
        MAX(packet_loss_percent) AS packet_loss_percent_max,
        SUM(packets_sent) AS packets_sent_sum,
        SUM(packets_received) AS packets_received_sum,

        -- Quality metrics
        COUNT(*) AS measurement_count,
        SUM(CASE WHEN measurement_success THEN 1 ELSE 0 END) AS successful_measurements,
        SUM(CASE WHEN NOT measurement_success THEN 1 ELSE 0 END) AS failed_measurements,
        (SUM(CASE WHEN measurement_success THEN 1 ELSE 0 END)::FLOAT / NULLIF(COUNT(*), 0) * 100) AS success_rate,

        -- Measurement details
        AVG(measurement_duration_ms) AS measurement_duration_ms_avg,
        MODE() WITHIN GROUP (ORDER BY protocol) AS protocol,
        MAX(gateway_endpoint) AS gateway_endpoint

    FROM site_gateway_latency
    WHERE timestamp >= p_start_time
      AND timestamp < p_end_time
      AND measurement_success = true
    GROUP BY time_bucket('1 minute'::INTERVAL, timestamp), agent_id, gateway_id
    ON CONFLICT (time, agent_id, gateway_id) DO UPDATE SET
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_min = EXCLUDED.latency_ms_min,
        latency_ms_max = EXCLUDED.latency_ms_max,
        latency_ms_p50 = EXCLUDED.latency_ms_p50,
        latency_ms_p95 = EXCLUDED.latency_ms_p95,
        latency_ms_p99 = EXCLUDED.latency_ms_p99,
        jitter_ms_avg = EXCLUDED.jitter_ms_avg,
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg,
        packet_loss_percent_max = EXCLUDED.packet_loss_percent_max,
        packets_sent_sum = EXCLUDED.packets_sent_sum,
        packets_received_sum = EXCLUDED.packets_received_sum,
        measurement_count = EXCLUDED.measurement_count,
        successful_measurements = EXCLUDED.successful_measurements,
        failed_measurements = EXCLUDED.failed_measurements,
        success_rate = EXCLUDED.success_rate,
        measurement_duration_ms_avg = EXCLUDED.measurement_duration_ms_avg;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$function$;

COMMENT ON FUNCTION backfill_gap_site_gateway_latency_1min IS 'Backfill gaps in site_gateway_latency_1min aggregations from raw data for specified time range';

-- ============================================================================
-- FUNCTION: backfill_gap_site_gateway_latency_5min
-- ============================================================================
-- Purpose: Backfill gaps in 5-minute aggregates from 1-minute data
-- Source: site_gateway_latency_1min
-- Target: site_gateway_latency_5min
-- ============================================================================

CREATE OR REPLACE FUNCTION backfill_gap_site_gateway_latency_5min(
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

    INSERT INTO site_gateway_latency_5min (
        time, agent_id, gateway_id, hostname,
        latency_ms_avg, latency_ms_min, latency_ms_max,
        latency_ms_p50, latency_ms_p95, latency_ms_p99,
        jitter_ms_avg,
        packet_loss_percent_avg, packet_loss_percent_max,
        packets_sent_sum, packets_received_sum,
        measurement_count, successful_measurements, failed_measurements, success_rate,
        measurement_duration_ms_avg, protocol, gateway_endpoint
    )
    SELECT
        time_bucket('5 minutes'::INTERVAL, time) AS time,
        agent_id,
        gateway_id,
        MAX(hostname) AS hostname,

        AVG(latency_ms_avg) AS latency_ms_avg,
        MIN(latency_ms_min) AS latency_ms_min,
        MAX(latency_ms_max) AS latency_ms_max,
        AVG(latency_ms_p50) AS latency_ms_p50,
        AVG(latency_ms_p95) AS latency_ms_p95,
        AVG(latency_ms_p99) AS latency_ms_p99,
        AVG(jitter_ms_avg) AS jitter_ms_avg,

        AVG(packet_loss_percent_avg) AS packet_loss_percent_avg,
        MAX(packet_loss_percent_max) AS packet_loss_percent_max,
        SUM(packets_sent_sum) AS packets_sent_sum,
        SUM(packets_received_sum) AS packets_received_sum,

        SUM(measurement_count) AS measurement_count,
        SUM(successful_measurements) AS successful_measurements,
        SUM(failed_measurements) AS failed_measurements,
        AVG(success_rate) AS success_rate,

        AVG(measurement_duration_ms_avg) AS measurement_duration_ms_avg,
        MODE() WITHIN GROUP (ORDER BY protocol) AS protocol,
        MAX(gateway_endpoint) AS gateway_endpoint

    FROM site_gateway_latency_1min
    WHERE time >= p_start_time
      AND time < p_end_time
    GROUP BY time_bucket('5 minutes'::INTERVAL, time), agent_id, gateway_id
    ON CONFLICT (time, agent_id, gateway_id) DO UPDATE SET
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_min = EXCLUDED.latency_ms_min,
        latency_ms_max = EXCLUDED.latency_ms_max,
        latency_ms_p50 = EXCLUDED.latency_ms_p50,
        latency_ms_p95 = EXCLUDED.latency_ms_p95,
        latency_ms_p99 = EXCLUDED.latency_ms_p99,
        jitter_ms_avg = EXCLUDED.jitter_ms_avg,
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg,
        packet_loss_percent_max = EXCLUDED.packet_loss_percent_max,
        packets_sent_sum = EXCLUDED.packets_sent_sum,
        packets_received_sum = EXCLUDED.packets_received_sum,
        measurement_count = EXCLUDED.measurement_count,
        successful_measurements = EXCLUDED.successful_measurements,
        failed_measurements = EXCLUDED.failed_measurements,
        success_rate = EXCLUDED.success_rate,
        measurement_duration_ms_avg = EXCLUDED.measurement_duration_ms_avg;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$function$;

COMMENT ON FUNCTION backfill_gap_site_gateway_latency_5min IS 'Backfill gaps in site_gateway_latency_5min aggregations from 1-minute data for specified time range';

-- ============================================================================
-- FUNCTION: backfill_gap_site_gateway_latency_hourly
-- ============================================================================
-- Purpose: Backfill gaps in hourly aggregates from 5-minute data
-- Source: site_gateway_latency_5min
-- Target: site_gateway_latency_hourly
-- ============================================================================

CREATE OR REPLACE FUNCTION backfill_gap_site_gateway_latency_hourly(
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

    INSERT INTO site_gateway_latency_hourly (
        time, agent_id, gateway_id, hostname,
        latency_ms_avg, latency_ms_min, latency_ms_max,
        latency_ms_p50, latency_ms_p95, latency_ms_p99,
        jitter_ms_avg,
        packet_loss_percent_avg, packet_loss_percent_max,
        packets_sent_sum, packets_received_sum,
        measurement_count, successful_measurements, failed_measurements, success_rate,
        sla_latency_100ms_percent, sla_latency_200ms_percent, sla_latency_300ms_percent,
        sla_packet_loss_1pct_percent,
        measurement_duration_ms_avg, protocol, gateway_endpoint
    )
    SELECT
        time_bucket('1 hour'::INTERVAL, time) AS time,
        agent_id,
        gateway_id,
        MAX(hostname) AS hostname,

        AVG(latency_ms_avg) AS latency_ms_avg,
        MIN(latency_ms_min) AS latency_ms_min,
        MAX(latency_ms_max) AS latency_ms_max,
        AVG(latency_ms_p50) AS latency_ms_p50,
        AVG(latency_ms_p95) AS latency_ms_p95,
        AVG(latency_ms_p99) AS latency_ms_p99,
        AVG(jitter_ms_avg) AS jitter_ms_avg,

        AVG(packet_loss_percent_avg) AS packet_loss_percent_avg,
        MAX(packet_loss_percent_max) AS packet_loss_percent_max,
        SUM(packets_sent_sum) AS packets_sent_sum,
        SUM(packets_received_sum) AS packets_received_sum,

        SUM(measurement_count) AS measurement_count,
        SUM(successful_measurements) AS successful_measurements,
        SUM(failed_measurements) AS failed_measurements,
        AVG(success_rate) AS success_rate,

        -- SLA Compliance calculations
        SUM(CASE WHEN latency_ms_avg < 100 THEN measurement_count ELSE 0 END)::FLOAT / NULLIF(SUM(measurement_count), 0) * 100 AS sla_latency_100ms_percent,
        SUM(CASE WHEN latency_ms_avg < 200 THEN measurement_count ELSE 0 END)::FLOAT / NULLIF(SUM(measurement_count), 0) * 100 AS sla_latency_200ms_percent,
        SUM(CASE WHEN latency_ms_avg < 300 THEN measurement_count ELSE 0 END)::FLOAT / NULLIF(SUM(measurement_count), 0) * 100 AS sla_latency_300ms_percent,
        SUM(CASE WHEN packet_loss_percent_avg < 1 THEN measurement_count ELSE 0 END)::FLOAT / NULLIF(SUM(measurement_count), 0) * 100 AS sla_packet_loss_1pct_percent,

        AVG(measurement_duration_ms_avg) AS measurement_duration_ms_avg,
        MODE() WITHIN GROUP (ORDER BY protocol) AS protocol,
        MAX(gateway_endpoint) AS gateway_endpoint

    FROM site_gateway_latency_5min
    WHERE time >= p_start_time
      AND time < p_end_time
    GROUP BY time_bucket('1 hour'::INTERVAL, time), agent_id, gateway_id
    ON CONFLICT (time, agent_id, gateway_id) DO UPDATE SET
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_min = EXCLUDED.latency_ms_min,
        latency_ms_max = EXCLUDED.latency_ms_max,
        latency_ms_p50 = EXCLUDED.latency_ms_p50,
        latency_ms_p95 = EXCLUDED.latency_ms_p95,
        latency_ms_p99 = EXCLUDED.latency_ms_p99,
        jitter_ms_avg = EXCLUDED.jitter_ms_avg,
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg,
        packet_loss_percent_max = EXCLUDED.packet_loss_percent_max,
        packets_sent_sum = EXCLUDED.packets_sent_sum,
        packets_received_sum = EXCLUDED.packets_received_sum,
        measurement_count = EXCLUDED.measurement_count,
        successful_measurements = EXCLUDED.successful_measurements,
        failed_measurements = EXCLUDED.failed_measurements,
        success_rate = EXCLUDED.success_rate,
        sla_latency_100ms_percent = EXCLUDED.sla_latency_100ms_percent,
        sla_latency_200ms_percent = EXCLUDED.sla_latency_200ms_percent,
        sla_latency_300ms_percent = EXCLUDED.sla_latency_300ms_percent,
        sla_packet_loss_1pct_percent = EXCLUDED.sla_packet_loss_1pct_percent,
        measurement_duration_ms_avg = EXCLUDED.measurement_duration_ms_avg;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$function$;

COMMENT ON FUNCTION backfill_gap_site_gateway_latency_hourly IS 'Backfill gaps in site_gateway_latency_hourly aggregations from 5-minute data with SLA compliance metrics';

-- ============================================================================
-- FUNCTION: backfill_gap_site_gateway_latency_daily
-- ============================================================================
-- Purpose: Backfill gaps in daily aggregates from hourly data
-- Source: site_gateway_latency_hourly
-- Target: site_gateway_latency_daily
-- ============================================================================

CREATE OR REPLACE FUNCTION backfill_gap_site_gateway_latency_daily(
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

    INSERT INTO site_gateway_latency_daily (
        time, agent_id, gateway_id, hostname,
        latency_ms_avg, latency_ms_min, latency_ms_max,
        latency_ms_p50, latency_ms_p95, latency_ms_p99,
        jitter_ms_avg,
        packet_loss_percent_avg, packet_loss_percent_max,
        packets_sent_sum, packets_received_sum,
        measurement_count, successful_measurements, failed_measurements, success_rate,
        sla_latency_100ms_percent, sla_latency_200ms_percent, sla_latency_300ms_percent,
        sla_packet_loss_1pct_percent,
        uptime_percent, avg_availability, incidents_count,
        measurement_duration_ms_avg, protocol, gateway_endpoint
    )
    SELECT
        DATE(time_bucket('1 day'::INTERVAL, time)) AS time,
        agent_id,
        gateway_id,
        MAX(hostname) AS hostname,

        AVG(latency_ms_avg) AS latency_ms_avg,
        MIN(latency_ms_min) AS latency_ms_min,
        MAX(latency_ms_max) AS latency_ms_max,
        AVG(latency_ms_p50) AS latency_ms_p50,
        AVG(latency_ms_p95) AS latency_ms_p95,
        AVG(latency_ms_p99) AS latency_ms_p99,
        AVG(jitter_ms_avg) AS jitter_ms_avg,

        AVG(packet_loss_percent_avg) AS packet_loss_percent_avg,
        MAX(packet_loss_percent_max) AS packet_loss_percent_max,
        SUM(packets_sent_sum) AS packets_sent_sum,
        SUM(packets_received_sum) AS packets_received_sum,

        SUM(measurement_count) AS measurement_count,
        SUM(successful_measurements) AS successful_measurements,
        SUM(failed_measurements) AS failed_measurements,
        AVG(success_rate) AS success_rate,

        AVG(sla_latency_100ms_percent) AS sla_latency_100ms_percent,
        AVG(sla_latency_200ms_percent) AS sla_latency_200ms_percent,
        AVG(sla_latency_300ms_percent) AS sla_latency_300ms_percent,
        AVG(sla_packet_loss_1pct_percent) AS sla_packet_loss_1pct_percent,

        -- Daily quality metrics
        (COUNT(*)::FLOAT / 24 * 100) AS uptime_percent,  -- % of hours with measurements
        AVG(success_rate) AS avg_availability,
        SUM(CASE WHEN latency_ms_avg > 300 OR packet_loss_percent_avg > 5 THEN 1 ELSE 0 END) AS incidents_count,

        AVG(measurement_duration_ms_avg) AS measurement_duration_ms_avg,
        MODE() WITHIN GROUP (ORDER BY protocol) AS protocol,
        MAX(gateway_endpoint) AS gateway_endpoint

    FROM site_gateway_latency_hourly
    WHERE time >= p_start_time
      AND time < p_end_time
    GROUP BY DATE(time_bucket('1 day'::INTERVAL, time)), agent_id, gateway_id
    ON CONFLICT (time, agent_id, gateway_id) DO UPDATE SET
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_min = EXCLUDED.latency_ms_min,
        latency_ms_max = EXCLUDED.latency_ms_max,
        latency_ms_p50 = EXCLUDED.latency_ms_p50,
        latency_ms_p95 = EXCLUDED.latency_ms_p95,
        latency_ms_p99 = EXCLUDED.latency_ms_p99,
        jitter_ms_avg = EXCLUDED.jitter_ms_avg,
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg,
        packet_loss_percent_max = EXCLUDED.packet_loss_percent_max,
        packets_sent_sum = EXCLUDED.packets_sent_sum,
        packets_received_sum = EXCLUDED.packets_received_sum,
        measurement_count = EXCLUDED.measurement_count,
        successful_measurements = EXCLUDED.successful_measurements,
        failed_measurements = EXCLUDED.failed_measurements,
        success_rate = EXCLUDED.success_rate,
        sla_latency_100ms_percent = EXCLUDED.sla_latency_100ms_percent,
        sla_latency_200ms_percent = EXCLUDED.sla_latency_200ms_percent,
        sla_latency_300ms_percent = EXCLUDED.sla_latency_300ms_percent,
        sla_packet_loss_1pct_percent = EXCLUDED.sla_packet_loss_1pct_percent,
        uptime_percent = EXCLUDED.uptime_percent,
        avg_availability = EXCLUDED.avg_availability,
        incidents_count = EXCLUDED.incidents_count,
        measurement_duration_ms_avg = EXCLUDED.measurement_duration_ms_avg;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$function$;

COMMENT ON FUNCTION backfill_gap_site_gateway_latency_daily IS 'Backfill gaps in site_gateway_latency_daily aggregations from hourly data with uptime and incident tracking';

-- ============================================================================
-- MIGRATION VERIFICATION
-- ============================================================================

DO $$
DECLARE
    function_count INTEGER;
BEGIN
    -- Count created backfill_gap functions
    SELECT COUNT(*) INTO function_count
    FROM pg_proc p
    JOIN pg_namespace n ON p.pronamespace = n.oid
    WHERE n.nspname = 'public'
      AND p.proname LIKE 'backfill_gap_site_gateway_latency_%';

    RAISE NOTICE 'Migration 052 completed successfully:';
    RAISE NOTICE '  - Backfill gap functions created: %', function_count;
    RAISE NOTICE '  - Ready for gap-filling operations in maintenance view';
END $$;
