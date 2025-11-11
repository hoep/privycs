-- Migration: Enhanced daily aggregation to include Security Metrics
-- Version: 0.7.1.163
-- Description: Extends daily aggregation to automatically backfill both Network and Security metrics

-- ============================================================================
-- ENHANCED DAILY AGGREGATION FUNCTION (Network + Security)
-- ============================================================================
CREATE OR REPLACE FUNCTION aggregate_all_metrics_to_daily_backfill()
RETURNS void AS $$
DECLARE
    last_network_daily TIMESTAMPTZ;
    last_security_daily TIMESTAMPTZ;
    network_start TIMESTAMPTZ;
    security_start TIMESTAMPTZ;
BEGIN
    -- Find last aggregated dates
    SELECT MAX(time) INTO last_network_daily FROM network_metrics_daily;
    SELECT MAX(time) INTO last_security_daily FROM security_metrics_common_daily;

    -- Calculate start dates (default to 60 days ago if no data)
    IF last_network_daily IS NULL THEN
        network_start := date_trunc('day', NOW() - INTERVAL '60 days');
    ELSE
        network_start := last_network_daily + INTERVAL '1 day';
    END IF;

    IF last_security_daily IS NULL THEN
        security_start := date_trunc('day', NOW() - INTERVAL '60 days');
    ELSE
        security_start := last_security_daily + INTERVAL '1 day';
    END IF;

    -- Network Metrics (hourly contains deltas after v0.7.1.162 fix)
    INSERT INTO network_metrics_daily (
        time, agent_id, interface_name,
        rx_bytes, tx_bytes, rx_packets, tx_packets,
        interface_status, interface_speed_mbps, system_uptime_seconds
    )
    SELECT
        date_trunc('day', time) as time,
        agent_id, interface_name,
        SUM(rx_bytes), SUM(tx_bytes), SUM(rx_packets), SUM(tx_packets),
        MAX(interface_status), MAX(interface_speed_mbps), MAX(system_uptime_seconds)
    FROM network_metrics_hourly
    WHERE time >= network_start AND time < date_trunc('day', NOW())
    GROUP BY date_trunc('day', time), agent_id, interface_name
    ON CONFLICT (time, agent_id, interface_name) DO UPDATE SET
        rx_bytes = EXCLUDED.rx_bytes, tx_bytes = EXCLUDED.tx_bytes,
        rx_packets = EXCLUDED.rx_packets, tx_packets = EXCLUDED.tx_packets,
        interface_status = EXCLUDED.interface_status,
        interface_speed_mbps = EXCLUDED.interface_speed_mbps,
        system_uptime_seconds = EXCLUDED.system_uptime_seconds;

    -- Security Metrics Common (hourly contains deltas for counters, snapshots for states)
    INSERT INTO security_metrics_common_daily (
        time, agent_id, source,
        alerts_generated, events_processed_total, events_processed_ok, events_processed_failed,
        processing_success_rate, memory_usage_mb, cpu_usage_percent,
        active_threats, block_decisions_total, collection_duration_ms
    )
    SELECT
        date_trunc('day', time) as time,
        agent_id, source,
        SUM(alerts_generated), SUM(events_processed_total), SUM(events_processed_ok), SUM(events_processed_failed),
        AVG(processing_success_rate), AVG(memory_usage_mb)::INTEGER, AVG(cpu_usage_percent),
        MAX(active_threats), MAX(block_decisions_total), AVG(collection_duration_ms)::INTEGER
    FROM security_metrics_common_hourly
    WHERE time >= security_start AND time < date_trunc('day', NOW())
    GROUP BY date_trunc('day', time), agent_id, source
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

    RAISE NOTICE 'Daily aggregation completed - Network: % to %, Security: % to %',
        network_start, date_trunc('day', NOW()),
        security_start, date_trunc('day', NOW());
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_all_metrics_to_daily_backfill() IS 'Aggregates ALL missing daily data (Network + Security) from hourly tables. Auto-backfills gaps. Run daily via cron at 00:05.';

-- ============================================================================
-- VERIFICATION QUERY
-- ============================================================================
-- Run after migration to verify completeness:
--
-- SELECT
--     'NETWORK' as type,
--     (SELECT COUNT(DISTINCT date_trunc('day', time)) FROM network_metrics_hourly) as hourly_days,
--     (SELECT COUNT(DISTINCT time::date) FROM network_metrics_daily) as daily_days
-- UNION ALL
-- SELECT
--     'SECURITY' as type,
--     (SELECT COUNT(DISTINCT date_trunc('day', time)) FROM security_metrics_common_hourly) as hourly_days,
--     (SELECT COUNT(DISTINCT time::date) FROM security_metrics_common_daily) as daily_days;
--
-- Expected result: hourly_days = daily_days for both types
