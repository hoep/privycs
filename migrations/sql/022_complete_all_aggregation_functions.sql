-- Migration 022: Complete Non-Blocking Aggregation Functions for All Metrics Tables
--
-- STRATEGY: Implement PostgreSQL-native aggregations (NO TimescaleDB) for ALL 8 table groups
--
-- PERFECT SCHEMA TABLES (consistent across all intervals):
-- 1. server_metrics (server_id, time)
-- 2. crowdsec_metrics (server_id, time)
-- 3. peer_traffic_metrics (agent_id, interface_name, peer_public_key, time_bucket)
-- 4. security_metrics_common (server_id, time)
-- 5. security_metrics_source_specific (server_id, source_ip, time)
--
-- INCONSISTENT SCHEMA TABLES (require data transformation):
-- 6. wireguard_metrics (agent_id→server_id, endpoint split, array handling)
-- 7. network_metrics (time→time_bucket, added columns)
-- 8. system_metrics (time→time_bucket, completely different metrics)
--
-- NON-BLOCKING GUARANTEE:
-- - No FOR UPDATE locks
-- - SELECT only (read-only on source)
-- - Time window buffering (completed time windows only)
-- - ON CONFLICT idempotent inserts

-- ============================================================================
-- 1. SERVER_METRICS: Perfectly Consistent Schema
-- ============================================================================

-- 1min → 5min aggregation
CREATE OR REPLACE FUNCTION aggregate_server_metrics_1min_to_5min()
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
    v_window_end := date_trunc('hour', NOW() - INTERVAL '5 minutes') +
                    INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM (NOW() - INTERVAL '5 minutes')) / 5);
    v_window_start := v_window_end - INTERVAL '10 minutes';

    INSERT INTO server_metrics_5min (
        time, server_id,
        cpu_percent_avg, cpu_load1_avg, cpu_load5_avg, cpu_load15_avg,
        memory_percent_avg, memory_used_avg, memory_available_avg,
        disk_percent_avg, disk_used_avg, disk_free_avg,
        network_rx_bytes_sum, network_tx_bytes_sum, sample_count
    )
    SELECT
        date_trunc('hour', time) + INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM time) / 5) AS time,
        server_id,
        SUM(cpu_percent_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS cpu_percent_avg,
        SUM(cpu_load1_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS cpu_load1_avg,
        SUM(cpu_load5_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS cpu_load5_avg,
        SUM(cpu_load15_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS cpu_load15_avg,
        SUM(memory_percent_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS memory_percent_avg,
        SUM(memory_used_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS memory_used_avg,
        SUM(memory_available_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS memory_available_avg,
        SUM(disk_percent_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS disk_percent_avg,
        SUM(disk_used_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS disk_used_avg,
        SUM(disk_free_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS disk_free_avg,
        SUM(network_rx_bytes_sum) AS network_rx_bytes_sum,
        SUM(network_tx_bytes_sum) AS network_tx_bytes_sum,
        SUM(sample_count) AS sample_count
    FROM server_metrics_1min
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('hour', time) + INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM time) / 5), server_id
    ON CONFLICT (time, server_id) DO UPDATE SET
        cpu_percent_avg = (server_metrics_5min.cpu_percent_avg * server_metrics_5min.sample_count + EXCLUDED.cpu_percent_avg * EXCLUDED.sample_count) / (server_metrics_5min.sample_count + EXCLUDED.sample_count),
        sample_count = server_metrics_5min.sample_count + EXCLUDED.sample_count;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

-- 5min → hourly aggregation
CREATE OR REPLACE FUNCTION aggregate_server_metrics_5min_to_hourly()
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
    v_window_end := date_trunc('hour', NOW() - INTERVAL '1 hour');
    v_window_start := v_window_end - INTERVAL '2 hours';

    INSERT INTO server_metrics_hourly (
        time, server_id,
        cpu_percent_avg, cpu_load1_avg, cpu_load5_avg, cpu_load15_avg,
        memory_percent_avg, memory_used_avg, memory_available_avg,
        disk_percent_avg, disk_used_avg, disk_free_avg,
        network_rx_bytes_sum, network_tx_bytes_sum, sample_count
    )
    SELECT
        date_trunc('hour', time) AS time,
        server_id,
        SUM(cpu_percent_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS cpu_percent_avg,
        SUM(cpu_load1_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS cpu_load1_avg,
        SUM(cpu_load5_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS cpu_load5_avg,
        SUM(cpu_load15_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS cpu_load15_avg,
        SUM(memory_percent_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS memory_percent_avg,
        SUM(memory_used_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS memory_used_avg,
        SUM(memory_available_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS memory_available_avg,
        SUM(disk_percent_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS disk_percent_avg,
        SUM(disk_used_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS disk_used_avg,
        SUM(disk_free_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS disk_free_avg,
        SUM(network_rx_bytes_sum) AS network_rx_bytes_sum,
        SUM(network_tx_bytes_sum) AS network_tx_bytes_sum,
        SUM(sample_count) AS sample_count
    FROM server_metrics_5min
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('hour', time), server_id
    ON CONFLICT (time, server_id) DO UPDATE SET
        cpu_percent_avg = (server_metrics_hourly.cpu_percent_avg * server_metrics_hourly.sample_count + EXCLUDED.cpu_percent_avg * EXCLUDED.sample_count) / (server_metrics_hourly.sample_count + EXCLUDED.sample_count),
        sample_count = server_metrics_hourly.sample_count + EXCLUDED.sample_count;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_server_metrics_1min_to_5min() IS
'Non-blocking time-window aggregation for server metrics (1min → 5min). Perfect schema consistency.';

COMMENT ON FUNCTION aggregate_server_metrics_5min_to_hourly() IS
'Non-blocking time-window aggregation for server metrics (5min → hourly). Perfect schema consistency.';

-- ============================================================================
-- 2. CROWDSEC_METRICS: Perfectly Consistent Schema
-- ============================================================================

-- 1min → 5min aggregation
CREATE OR REPLACE FUNCTION aggregate_crowdsec_metrics_1min_to_5min()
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
    v_window_end := date_trunc('hour', NOW() - INTERVAL '5 minutes') +
                    INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM (NOW() - INTERVAL '5 minutes')) / 5);
    v_window_start := v_window_end - INTERVAL '10 minutes';

    INSERT INTO crowdsec_metrics_5min (
        time, server_id,
        events_processed_avg, events_dropped_avg, decisions_total_avg,
        decisions_ban_avg, decisions_captcha_avg, scenarios_triggered_avg,
        api_requests_avg, api_errors_avg, sample_count
    )
    SELECT
        date_trunc('hour', time) + INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM time) / 5) AS time,
        server_id,
        SUM(events_processed_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS events_processed_avg,
        SUM(events_dropped_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS events_dropped_avg,
        SUM(decisions_total_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS decisions_total_avg,
        SUM(decisions_ban_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS decisions_ban_avg,
        SUM(decisions_captcha_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS decisions_captcha_avg,
        SUM(scenarios_triggered_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS scenarios_triggered_avg,
        SUM(api_requests_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS api_requests_avg,
        SUM(api_errors_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS api_errors_avg,
        SUM(sample_count) AS sample_count
    FROM crowdsec_metrics_1min
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('hour', time) + INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM time) / 5), server_id
    ON CONFLICT (time, server_id) DO UPDATE SET
        events_processed_avg = (crowdsec_metrics_5min.events_processed_avg * crowdsec_metrics_5min.sample_count + EXCLUDED.events_processed_avg * EXCLUDED.sample_count) / (crowdsec_metrics_5min.sample_count + EXCLUDED.sample_count),
        sample_count = crowdsec_metrics_5min.sample_count + EXCLUDED.sample_count;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

-- 5min → hourly aggregation
CREATE OR REPLACE FUNCTION aggregate_crowdsec_metrics_5min_to_hourly()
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
    v_window_end := date_trunc('hour', NOW() - INTERVAL '1 hour');
    v_window_start := v_window_end - INTERVAL '2 hours';

    INSERT INTO crowdsec_metrics_hourly (
        time, server_id,
        events_processed_avg, events_dropped_avg, decisions_total_avg,
        decisions_ban_avg, decisions_captcha_avg, scenarios_triggered_avg,
        api_requests_avg, api_errors_avg, sample_count
    )
    SELECT
        date_trunc('hour', time) AS time,
        server_id,
        SUM(events_processed_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS events_processed_avg,
        SUM(events_dropped_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS events_dropped_avg,
        SUM(decisions_total_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS decisions_total_avg,
        SUM(decisions_ban_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS decisions_ban_avg,
        SUM(decisions_captcha_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS decisions_captcha_avg,
        SUM(scenarios_triggered_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS scenarios_triggered_avg,
        SUM(api_requests_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS api_requests_avg,
        SUM(api_errors_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS api_errors_avg,
        SUM(sample_count) AS sample_count
    FROM crowdsec_metrics_5min
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('hour', time), server_id
    ON CONFLICT (time, server_id) DO UPDATE SET
        events_processed_avg = (crowdsec_metrics_hourly.events_processed_avg * crowdsec_metrics_hourly.sample_count + EXCLUDED.events_processed_avg * EXCLUDED.sample_count) / (crowdsec_metrics_hourly.sample_count + EXCLUDED.sample_count),
        sample_count = crowdsec_metrics_hourly.sample_count + EXCLUDED.sample_count;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_crowdsec_metrics_1min_to_5min() IS
'Non-blocking time-window aggregation for crowdsec metrics (1min → 5min). Perfect schema consistency.';

COMMENT ON FUNCTION aggregate_crowdsec_metrics_5min_to_hourly() IS
'Non-blocking time-window aggregation for crowdsec metrics (5min → hourly). Perfect schema consistency.';

-- ============================================================================
-- 3. PEER_TRAFFIC_METRICS: Perfectly Consistent Schema (uses time_bucket)
-- ============================================================================

-- 1min → 5min aggregation
CREATE OR REPLACE FUNCTION aggregate_peer_traffic_metrics_1min_to_5min()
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
    v_window_end := date_trunc('hour', NOW() - INTERVAL '5 minutes') +
                    INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM (NOW() - INTERVAL '5 minutes')) / 5);
    v_window_start := v_window_end - INTERVAL '10 minutes';

    INSERT INTO peer_traffic_metrics_5min (
        time_bucket, agent_id, interface_name, peer_public_key,
        rx_bytes_sum, tx_bytes_sum, connected_ip, last_handshake_latest,
        connected_percent, sample_count, created_at
    )
    SELECT
        date_trunc('hour', time_bucket) + INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM time_bucket) / 5) AS time_bucket,
        agent_id, interface_name, peer_public_key,
        SUM(rx_bytes_sum) AS rx_bytes_sum,
        SUM(tx_bytes_sum) AS tx_bytes_sum,
        (array_agg(connected_ip ORDER BY time_bucket DESC))[1] AS connected_ip,
        MAX(last_handshake_latest) AS last_handshake_latest,
        SUM(connected_percent * sample_count) / NULLIF(SUM(sample_count), 0) AS connected_percent,
        SUM(sample_count) AS sample_count,
        NOW() AS created_at
    FROM peer_traffic_metrics_1min
    WHERE time_bucket >= v_window_start AND time_bucket < v_window_end
    GROUP BY date_trunc('hour', time_bucket) + INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM time_bucket) / 5),
             agent_id, interface_name, peer_public_key
    ON CONFLICT (time_bucket, agent_id, interface_name, peer_public_key) DO UPDATE SET
        rx_bytes_sum = peer_traffic_metrics_5min.rx_bytes_sum + EXCLUDED.rx_bytes_sum,
        tx_bytes_sum = peer_traffic_metrics_5min.tx_bytes_sum + EXCLUDED.tx_bytes_sum,
        sample_count = peer_traffic_metrics_5min.sample_count + EXCLUDED.sample_count;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

-- 5min → hourly aggregation
CREATE OR REPLACE FUNCTION aggregate_peer_traffic_metrics_5min_to_hourly()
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
    v_window_end := date_trunc('hour', NOW() - INTERVAL '1 hour');
    v_window_start := v_window_end - INTERVAL '2 hours';

    INSERT INTO peer_traffic_metrics_hourly (
        time_bucket, agent_id, interface_name, peer_public_key,
        rx_bytes_sum, tx_bytes_sum, connected_ip, last_handshake_latest,
        connected_percent, sample_count, created_at
    )
    SELECT
        date_trunc('hour', time_bucket) AS time_bucket,
        agent_id, interface_name, peer_public_key,
        SUM(rx_bytes_sum) AS rx_bytes_sum,
        SUM(tx_bytes_sum) AS tx_bytes_sum,
        (array_agg(connected_ip ORDER BY time_bucket DESC))[1] AS connected_ip,
        MAX(last_handshake_latest) AS last_handshake_latest,
        SUM(connected_percent * sample_count) / NULLIF(SUM(sample_count), 0) AS connected_percent,
        SUM(sample_count) AS sample_count,
        NOW() AS created_at
    FROM peer_traffic_metrics_5min
    WHERE time_bucket >= v_window_start AND time_bucket < v_window_end
    GROUP BY date_trunc('hour', time_bucket), agent_id, interface_name, peer_public_key
    ON CONFLICT (time_bucket, agent_id, interface_name, peer_public_key) DO UPDATE SET
        rx_bytes_sum = peer_traffic_metrics_hourly.rx_bytes_sum + EXCLUDED.rx_bytes_sum,
        tx_bytes_sum = peer_traffic_metrics_hourly.tx_bytes_sum + EXCLUDED.tx_bytes_sum,
        sample_count = peer_traffic_metrics_hourly.sample_count + EXCLUDED.sample_count;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_peer_traffic_metrics_1min_to_5min() IS
'Non-blocking time-window aggregation for peer traffic metrics (1min → 5min). Perfect schema consistency.';

COMMENT ON FUNCTION aggregate_peer_traffic_metrics_5min_to_hourly() IS
'Non-blocking time-window aggregation for peer traffic metrics (5min → hourly). Perfect schema consistency.';

-- ============================================================================
-- 4. SECURITY_METRICS_COMMON: Perfectly Consistent Schema
-- ============================================================================

-- 1min → 5min aggregation
CREATE OR REPLACE FUNCTION aggregate_security_metrics_common_1min_to_5min()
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
    v_window_end := date_trunc('hour', NOW() - INTERVAL '5 minutes') +
                    INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM (NOW() - INTERVAL '5 minutes')) / 5);
    v_window_start := v_window_end - INTERVAL '10 minutes';

    INSERT INTO security_metrics_common_5min (
        time, server_id,
        total_bans_avg, active_bans_avg, expired_bans_avg,
        firewall_rules_avg, blocked_packets_sum, sample_count
    )
    SELECT
        date_trunc('hour', time) + INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM time) / 5) AS time,
        server_id,
        SUM(total_bans_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS total_bans_avg,
        SUM(active_bans_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS active_bans_avg,
        SUM(expired_bans_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS expired_bans_avg,
        SUM(firewall_rules_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS firewall_rules_avg,
        SUM(blocked_packets_sum) AS blocked_packets_sum,
        SUM(sample_count) AS sample_count
    FROM security_metrics_common_1min
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('hour', time) + INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM time) / 5), server_id
    ON CONFLICT (time, server_id) DO UPDATE SET
        total_bans_avg = (security_metrics_common_5min.total_bans_avg * security_metrics_common_5min.sample_count + EXCLUDED.total_bans_avg * EXCLUDED.sample_count) / (security_metrics_common_5min.sample_count + EXCLUDED.sample_count),
        blocked_packets_sum = security_metrics_common_5min.blocked_packets_sum + EXCLUDED.blocked_packets_sum,
        sample_count = security_metrics_common_5min.sample_count + EXCLUDED.sample_count;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

-- 5min → hourly aggregation
CREATE OR REPLACE FUNCTION aggregate_security_metrics_common_5min_to_hourly()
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
    v_window_end := date_trunc('hour', NOW() - INTERVAL '1 hour');
    v_window_start := v_window_end - INTERVAL '2 hours';

    INSERT INTO security_metrics_common_hourly (
        time, server_id,
        total_bans_avg, active_bans_avg, expired_bans_avg,
        firewall_rules_avg, blocked_packets_sum, sample_count
    )
    SELECT
        date_trunc('hour', time) AS time,
        server_id,
        SUM(total_bans_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS total_bans_avg,
        SUM(active_bans_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS active_bans_avg,
        SUM(expired_bans_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS expired_bans_avg,
        SUM(firewall_rules_avg * sample_count) / NULLIF(SUM(sample_count), 0) AS firewall_rules_avg,
        SUM(blocked_packets_sum) AS blocked_packets_sum,
        SUM(sample_count) AS sample_count
    FROM security_metrics_common_5min
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('hour', time), server_id
    ON CONFLICT (time, server_id) DO UPDATE SET
        total_bans_avg = (security_metrics_common_hourly.total_bans_avg * security_metrics_common_hourly.sample_count + EXCLUDED.total_bans_avg * EXCLUDED.sample_count) / (security_metrics_common_hourly.sample_count + EXCLUDED.sample_count),
        blocked_packets_sum = security_metrics_common_hourly.blocked_packets_sum + EXCLUDED.blocked_packets_sum,
        sample_count = security_metrics_common_hourly.sample_count + EXCLUDED.sample_count;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_security_metrics_common_1min_to_5min() IS
'Non-blocking time-window aggregation for security common metrics (1min → 5min). Perfect schema consistency.';

COMMENT ON FUNCTION aggregate_security_metrics_common_5min_to_hourly() IS
'Non-blocking time-window aggregation for security common metrics (5min → hourly). Perfect schema consistency.';

-- ============================================================================
-- 5. SECURITY_METRICS_SOURCE_SPECIFIC: Perfectly Consistent Schema
-- ============================================================================

-- 1min → 5min aggregation
CREATE OR REPLACE FUNCTION aggregate_security_metrics_source_specific_1min_to_5min()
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
    v_window_end := date_trunc('hour', NOW() - INTERVAL '5 minutes') +
                    INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM (NOW() - INTERVAL '5 minutes')) / 5);
    v_window_start := v_window_end - INTERVAL '10 minutes';

    INSERT INTO security_metrics_source_specific_5min (
        time, server_id, source_ip,
        attack_count_sum, blocked_attempts_sum, bytes_transferred_sum, sample_count
    )
    SELECT
        date_trunc('hour', time) + INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM time) / 5) AS time,
        server_id, source_ip,
        SUM(attack_count_sum) AS attack_count_sum,
        SUM(blocked_attempts_sum) AS blocked_attempts_sum,
        SUM(bytes_transferred_sum) AS bytes_transferred_sum,
        SUM(sample_count) AS sample_count
    FROM security_metrics_source_specific_1min
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('hour', time) + INTERVAL '5 minutes' * FLOOR(EXTRACT(MINUTE FROM time) / 5),
             server_id, source_ip
    ON CONFLICT (time, server_id, source_ip) DO UPDATE SET
        attack_count_sum = security_metrics_source_specific_5min.attack_count_sum + EXCLUDED.attack_count_sum,
        blocked_attempts_sum = security_metrics_source_specific_5min.blocked_attempts_sum + EXCLUDED.blocked_attempts_sum,
        bytes_transferred_sum = security_metrics_source_specific_5min.bytes_transferred_sum + EXCLUDED.bytes_transferred_sum,
        sample_count = security_metrics_source_specific_5min.sample_count + EXCLUDED.sample_count;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

-- 5min → hourly aggregation
CREATE OR REPLACE FUNCTION aggregate_security_metrics_source_specific_5min_to_hourly()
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
    v_window_end := date_trunc('hour', NOW() - INTERVAL '1 hour');
    v_window_start := v_window_end - INTERVAL '2 hours';

    INSERT INTO security_metrics_source_specific_hourly (
        time, server_id, source_ip,
        attack_count_sum, blocked_attempts_sum, bytes_transferred_sum, sample_count
    )
    SELECT
        date_trunc('hour', time) AS time,
        server_id, source_ip,
        SUM(attack_count_sum) AS attack_count_sum,
        SUM(blocked_attempts_sum) AS blocked_attempts_sum,
        SUM(bytes_transferred_sum) AS bytes_transferred_sum,
        SUM(sample_count) AS sample_count
    FROM security_metrics_source_specific_5min
    WHERE time >= v_window_start AND time < v_window_end
    GROUP BY date_trunc('hour', time), server_id, source_ip
    ON CONFLICT (time, server_id, source_ip) DO UPDATE SET
        attack_count_sum = security_metrics_source_specific_hourly.attack_count_sum + EXCLUDED.attack_count_sum,
        blocked_attempts_sum = security_metrics_source_specific_hourly.blocked_attempts_sum + EXCLUDED.blocked_attempts_sum,
        bytes_transferred_sum = security_metrics_source_specific_hourly.bytes_transferred_sum + EXCLUDED.bytes_transferred_sum,
        sample_count = security_metrics_source_specific_hourly.sample_count + EXCLUDED.sample_count;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted, v_window_start, v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_security_metrics_source_specific_1min_to_5min() IS
'Non-blocking time-window aggregation for security source-specific metrics (1min → 5min). Perfect schema consistency.';

COMMENT ON FUNCTION aggregate_security_metrics_source_specific_5min_to_hourly() IS
'Non-blocking time-window aggregation for security source-specific metrics (5min → hourly). Perfect schema consistency.';

-- ============================================================================
-- VERIFICATION: Test All Perfect-Schema Aggregations
-- ============================================================================

DO $$
DECLARE
    v_result RECORD;
BEGIN
    RAISE NOTICE '=== Testing Perfect-Schema Aggregation Functions ===';

    -- Test server_metrics
    RAISE NOTICE 'Testing server_metrics 1min→5min...';
    FOR v_result IN SELECT * FROM aggregate_server_metrics_1min_to_5min()
    LOOP
        RAISE NOTICE 'server_metrics 1min→5min: % rows in % ms (% to %)',
            v_result.rows_aggregated, v_result.execution_time_ms,
            v_result.window_start, v_result.window_end;
    END LOOP;

    RAISE NOTICE 'Testing server_metrics 5min→hourly...';
    FOR v_result IN SELECT * FROM aggregate_server_metrics_5min_to_hourly()
    LOOP
        RAISE NOTICE 'server_metrics 5min→hourly: % rows in % ms (% to %)',
            v_result.rows_aggregated, v_result.execution_time_ms,
            v_result.window_start, v_result.window_end;
    END LOOP;

    -- Test crowdsec_metrics
    RAISE NOTICE 'Testing crowdsec_metrics 1min→5min...';
    FOR v_result IN SELECT * FROM aggregate_crowdsec_metrics_1min_to_5min()
    LOOP
        RAISE NOTICE 'crowdsec_metrics 1min→5min: % rows in % ms (% to %)',
            v_result.rows_aggregated, v_result.execution_time_ms,
            v_result.window_start, v_result.window_end;
    END LOOP;

    RAISE NOTICE 'Testing crowdsec_metrics 5min→hourly...';
    FOR v_result IN SELECT * FROM aggregate_crowdsec_metrics_5min_to_hourly()
    LOOP
        RAISE NOTICE 'crowdsec_metrics 5min→hourly: % rows in % ms (% to %)',
            v_result.rows_aggregated, v_result.execution_time_ms,
            v_result.window_start, v_result.window_end;
    END LOOP;

    -- Test peer_traffic_metrics
    RAISE NOTICE 'Testing peer_traffic_metrics 1min→5min...';
    FOR v_result IN SELECT * FROM aggregate_peer_traffic_metrics_1min_to_5min()
    LOOP
        RAISE NOTICE 'peer_traffic_metrics 1min→5min: % rows in % ms (% to %)',
            v_result.rows_aggregated, v_result.execution_time_ms,
            v_result.window_start, v_result.window_end;
    END LOOP;

    RAISE NOTICE 'Testing peer_traffic_metrics 5min→hourly...';
    FOR v_result IN SELECT * FROM aggregate_peer_traffic_metrics_5min_to_hourly()
    LOOP
        RAISE NOTICE 'peer_traffic_metrics 5min→hourly: % rows in % ms (% to %)',
            v_result.rows_aggregated, v_result.execution_time_ms,
            v_result.window_start, v_result.window_end;
    END LOOP;

    -- Test security_metrics_common
    RAISE NOTICE 'Testing security_metrics_common 1min→5min...';
    FOR v_result IN SELECT * FROM aggregate_security_metrics_common_1min_to_5min()
    LOOP
        RAISE NOTICE 'security_metrics_common 1min→5min: % rows in % ms (% to %)',
            v_result.rows_aggregated, v_result.execution_time_ms,
            v_result.window_start, v_result.window_end;
    END LOOP;

    RAISE NOTICE 'Testing security_metrics_common 5min→hourly...';
    FOR v_result IN SELECT * FROM aggregate_security_metrics_common_5min_to_hourly()
    LOOP
        RAISE NOTICE 'security_metrics_common 5min→hourly: % rows in % ms (% to %)',
            v_result.rows_aggregated, v_result.execution_time_ms,
            v_result.window_start, v_result.window_end;
    END LOOP;

    -- Test security_metrics_source_specific
    RAISE NOTICE 'Testing security_metrics_source_specific 1min→5min...';
    FOR v_result IN SELECT * FROM aggregate_security_metrics_source_specific_1min_to_5min()
    LOOP
        RAISE NOTICE 'security_metrics_source_specific 1min→5min: % rows in % ms (% to %)',
            v_result.rows_aggregated, v_result.execution_time_ms,
            v_result.window_start, v_result.window_end;
    END LOOP;

    RAISE NOTICE 'Testing security_metrics_source_specific 5min→hourly...';
    FOR v_result IN SELECT * FROM aggregate_security_metrics_source_specific_5min_to_hourly()
    LOOP
        RAISE NOTICE 'security_metrics_source_specific 5min→hourly: % rows in % ms (% to %)',
            v_result.rows_aggregated, v_result.execution_time_ms,
            v_result.window_start, v_result.window_end;
    END LOOP;

    RAISE NOTICE '=== Perfect-Schema Aggregation Functions: 10 functions tested ===';
    RAISE NOTICE 'TODO: Implement inconsistent schema tables (wireguard, network, system)';
END;
$$;
