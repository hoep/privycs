-- Migration: 020_complete_aggregation_functions.sql
-- Purpose: Create complete SQL aggregation functions for all metrics tables (3-tier: 1min, 5min, hourly)
-- Created: 2025-10-30
-- Strategy: Complete aggregation infrastructure for automated data retention system

-- ============================================================================
-- CROWDSEC METRICS AGGREGATION FUNCTIONS
-- ============================================================================

-- Aggregate raw crowdsec_metrics_timeseries data to 1-minute intervals
CREATE OR REPLACE FUNCTION aggregate_crowdsec_metrics_to_1min()
RETURNS TABLE(rows_aggregated BIGINT) AS $$
BEGIN
    -- Insert aggregated data into 1-minute table
    INSERT INTO crowdsec_metrics_1min (
        time, server_id,
        events_processed_avg, events_dropped_avg,
        decisions_total_avg, decisions_ban_avg, decisions_captcha_avg,
        scenarios_triggered_avg,
        api_requests_avg, api_errors_avg,
        sample_count
    )
    SELECT
        time_bucket('1 minute', timestamp) AS time,
        server_id,
        AVG(events_processed) AS events_processed_avg,
        AVG(events_dropped) AS events_dropped_avg,
        AVG(decisions_total) AS decisions_total_avg,
        AVG(decisions_ban) AS decisions_ban_avg,
        AVG(decisions_captcha) AS decisions_captcha_avg,
        AVG(scenarios_triggered) AS scenarios_triggered_avg,
        AVG(api_requests) AS api_requests_avg,
        AVG(api_errors) AS api_errors_avg,
        COUNT(*) AS sample_count
    FROM crowdsec_metrics_timeseries
    WHERE timestamp >= NOW() - INTERVAL '2 minutes'
      AND timestamp < NOW() - INTERVAL '1 minute'
    GROUP BY time_bucket('1 minute', timestamp), server_id
    ON CONFLICT (time, server_id) DO UPDATE SET
        events_processed_avg = EXCLUDED.events_processed_avg,
        events_dropped_avg = EXCLUDED.events_dropped_avg,
        decisions_total_avg = EXCLUDED.decisions_total_avg,
        decisions_ban_avg = EXCLUDED.decisions_ban_avg,
        decisions_captcha_avg = EXCLUDED.decisions_captcha_avg,
        scenarios_triggered_avg = EXCLUDED.scenarios_triggered_avg,
        api_requests_avg = EXCLUDED.api_requests_avg,
        api_errors_avg = EXCLUDED.api_errors_avg,
        sample_count = EXCLUDED.sample_count;

    GET DIAGNOSTICS rows_aggregated = ROW_COUNT;
    RETURN QUERY SELECT rows_aggregated;
END;
$$ LANGUAGE plpgsql;

-- Aggregate 1-minute crowdsec_metrics to 5-minute intervals
CREATE OR REPLACE FUNCTION aggregate_crowdsec_metrics_1min_to_5min()
RETURNS TABLE(rows_aggregated BIGINT) AS $$
BEGIN
    INSERT INTO crowdsec_metrics_5min (
        time, server_id,
        events_processed_avg, events_dropped_avg,
        decisions_total_avg, decisions_ban_avg, decisions_captcha_avg,
        scenarios_triggered_avg,
        api_requests_avg, api_errors_avg,
        sample_count
    )
    SELECT
        time_bucket('5 minutes', time) AS time,
        server_id,
        AVG(events_processed_avg) AS events_processed_avg,
        AVG(events_dropped_avg) AS events_dropped_avg,
        AVG(decisions_total_avg) AS decisions_total_avg,
        AVG(decisions_ban_avg) AS decisions_ban_avg,
        AVG(decisions_captcha_avg) AS decisions_captcha_avg,
        AVG(scenarios_triggered_avg) AS scenarios_triggered_avg,
        AVG(api_requests_avg) AS api_requests_avg,
        AVG(api_errors_avg) AS api_errors_avg,
        SUM(sample_count) AS sample_count
    FROM crowdsec_metrics_1min
    WHERE time >= NOW() - INTERVAL '10 minutes'
      AND time < NOW() - INTERVAL '5 minutes'
    GROUP BY time_bucket('5 minutes', time), server_id
    ON CONFLICT (time, server_id) DO UPDATE SET
        events_processed_avg = EXCLUDED.events_processed_avg,
        events_dropped_avg = EXCLUDED.events_dropped_avg,
        decisions_total_avg = EXCLUDED.decisions_total_avg,
        decisions_ban_avg = EXCLUDED.decisions_ban_avg,
        decisions_captcha_avg = EXCLUDED.decisions_captcha_avg,
        scenarios_triggered_avg = EXCLUDED.scenarios_triggered_avg,
        api_requests_avg = EXCLUDED.api_requests_avg,
        api_errors_avg = EXCLUDED.api_errors_avg,
        sample_count = EXCLUDED.sample_count;

    GET DIAGNOSTICS rows_aggregated = ROW_COUNT;
    RETURN QUERY SELECT rows_aggregated;
END;
$$ LANGUAGE plpgsql;

-- Aggregate 5-minute crowdsec_metrics to hourly intervals
CREATE OR REPLACE FUNCTION aggregate_crowdsec_metrics_5min_to_hourly()
RETURNS TABLE(rows_aggregated BIGINT) AS $$
BEGIN
    INSERT INTO crowdsec_metrics_hourly (
        time, server_id,
        events_processed_avg, events_dropped_avg,
        decisions_total_avg, decisions_ban_avg, decisions_captcha_avg,
        scenarios_triggered_avg,
        api_requests_avg, api_errors_avg,
        sample_count
    )
    SELECT
        time_bucket('1 hour', time) AS time,
        server_id,
        AVG(events_processed_avg) AS events_processed_avg,
        AVG(events_dropped_avg) AS events_dropped_avg,
        AVG(decisions_total_avg) AS decisions_total_avg,
        AVG(decisions_ban_avg) AS decisions_ban_avg,
        AVG(decisions_captcha_avg) AS decisions_captcha_avg,
        AVG(scenarios_triggered_avg) AS scenarios_triggered_avg,
        AVG(api_requests_avg) AS api_requests_avg,
        AVG(api_errors_avg) AS api_errors_avg,
        SUM(sample_count) AS sample_count
    FROM crowdsec_metrics_5min
    WHERE time >= NOW() - INTERVAL '2 hours'
      AND time < NOW() - INTERVAL '1 hour'
    GROUP BY time_bucket('1 hour', time), server_id
    ON CONFLICT (time, server_id) DO UPDATE SET
        events_processed_avg = EXCLUDED.events_processed_avg,
        events_dropped_avg = EXCLUDED.events_dropped_avg,
        decisions_total_avg = EXCLUDED.decisions_total_avg,
        decisions_ban_avg = EXCLUDED.decisions_ban_avg,
        decisions_captcha_avg = EXCLUDED.decisions_captcha_avg,
        scenarios_triggered_avg = EXCLUDED.scenarios_triggered_avg,
        api_requests_avg = EXCLUDED.api_requests_avg,
        api_errors_avg = EXCLUDED.api_errors_avg,
        sample_count = EXCLUDED.sample_count;

    GET DIAGNOSTICS rows_aggregated = ROW_COUNT;
    RETURN QUERY SELECT rows_aggregated;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- SERVER METRICS AGGREGATION FUNCTIONS
-- ============================================================================

-- Aggregate raw server_metrics_timeseries to 1-minute intervals
CREATE OR REPLACE FUNCTION aggregate_server_metrics_to_1min()
RETURNS TABLE(rows_aggregated BIGINT) AS $$
BEGIN
    INSERT INTO server_metrics_1min (
        time, server_id,
        cpu_percent_avg, cpu_load1_avg, cpu_load5_avg, cpu_load15_avg,
        memory_percent_avg, memory_used_avg, memory_available_avg,
        disk_percent_avg, disk_used_avg, disk_free_avg,
        network_rx_bytes_sum, network_tx_bytes_sum,
        sample_count
    )
    SELECT
        time_bucket('1 minute', timestamp) AS time,
        server_id,
        AVG(cpu_percent) AS cpu_percent_avg,
        AVG(cpu_load1) AS cpu_load1_avg,
        AVG(cpu_load5) AS cpu_load5_avg,
        AVG(cpu_load15) AS cpu_load15_avg,
        AVG(memory_percent) AS memory_percent_avg,
        AVG(memory_used) AS memory_used_avg,
        AVG(memory_available) AS memory_available_avg,
        AVG(disk_percent) AS disk_percent_avg,
        AVG(disk_used) AS disk_used_avg,
        AVG(disk_free) AS disk_free_avg,
        SUM(network_rx_bytes) AS network_rx_bytes_sum,
        SUM(network_tx_bytes) AS network_tx_bytes_sum,
        COUNT(*) AS sample_count
    FROM server_metrics_timeseries
    WHERE timestamp >= NOW() - INTERVAL '2 minutes'
      AND timestamp < NOW() - INTERVAL '1 minute'
    GROUP BY time_bucket('1 minute', timestamp), server_id
    ON CONFLICT (time, server_id) DO UPDATE SET
        cpu_percent_avg = EXCLUDED.cpu_percent_avg,
        cpu_load1_avg = EXCLUDED.cpu_load1_avg,
        cpu_load5_avg = EXCLUDED.cpu_load5_avg,
        cpu_load15_avg = EXCLUDED.cpu_load15_avg,
        memory_percent_avg = EXCLUDED.memory_percent_avg,
        memory_used_avg = EXCLUDED.memory_used_avg,
        memory_available_avg = EXCLUDED.memory_available_avg,
        disk_percent_avg = EXCLUDED.disk_percent_avg,
        disk_used_avg = EXCLUDED.disk_used_avg,
        disk_free_avg = EXCLUDED.disk_free_avg,
        network_rx_bytes_sum = EXCLUDED.network_rx_bytes_sum,
        network_tx_bytes_sum = EXCLUDED.network_tx_bytes_sum,
        sample_count = EXCLUDED.sample_count;

    GET DIAGNOSTICS rows_aggregated = ROW_COUNT;
    RETURN QUERY SELECT rows_aggregated;
END;
$$ LANGUAGE plpgsql;

-- Aggregate 1-minute server_metrics to 5-minute intervals
CREATE OR REPLACE FUNCTION aggregate_server_metrics_1min_to_5min()
RETURNS TABLE(rows_aggregated BIGINT) AS $$
BEGIN
    INSERT INTO server_metrics_5min (
        time, server_id,
        cpu_percent_avg, cpu_load1_avg, cpu_load5_avg, cpu_load15_avg,
        memory_percent_avg, memory_used_avg, memory_available_avg,
        disk_percent_avg, disk_used_avg, disk_free_avg,
        network_rx_bytes_sum, network_tx_bytes_sum,
        sample_count
    )
    SELECT
        time_bucket('5 minutes', time) AS time,
        server_id,
        AVG(cpu_percent_avg) AS cpu_percent_avg,
        AVG(cpu_load1_avg) AS cpu_load1_avg,
        AVG(cpu_load5_avg) AS cpu_load5_avg,
        AVG(cpu_load15_avg) AS cpu_load15_avg,
        AVG(memory_percent_avg) AS memory_percent_avg,
        AVG(memory_used_avg) AS memory_used_avg,
        AVG(memory_available_avg) AS memory_available_avg,
        AVG(disk_percent_avg) AS disk_percent_avg,
        AVG(disk_used_avg) AS disk_used_avg,
        AVG(disk_free_avg) AS disk_free_avg,
        SUM(network_rx_bytes_sum) AS network_rx_bytes_sum,
        SUM(network_tx_bytes_sum) AS network_tx_bytes_sum,
        SUM(sample_count) AS sample_count
    FROM server_metrics_1min
    WHERE time >= NOW() - INTERVAL '10 minutes'
      AND time < NOW() - INTERVAL '5 minutes'
    GROUP BY time_bucket('5 minutes', time), server_id
    ON CONFLICT (time, server_id) DO UPDATE SET
        cpu_percent_avg = EXCLUDED.cpu_percent_avg,
        cpu_load1_avg = EXCLUDED.cpu_load1_avg,
        cpu_load5_avg = EXCLUDED.cpu_load5_avg,
        cpu_load15_avg = EXCLUDED.cpu_load15_avg,
        memory_percent_avg = EXCLUDED.memory_percent_avg,
        memory_used_avg = EXCLUDED.memory_used_avg,
        memory_available_avg = EXCLUDED.memory_available_avg,
        disk_percent_avg = EXCLUDED.disk_percent_avg,
        disk_used_avg = EXCLUDED.disk_used_avg,
        disk_free_avg = EXCLUDED.disk_free_avg,
        network_rx_bytes_sum = EXCLUDED.network_rx_bytes_sum,
        network_tx_bytes_sum = EXCLUDED.network_tx_bytes_sum,
        sample_count = EXCLUDED.sample_count;

    GET DIAGNOSTICS rows_aggregated = ROW_COUNT;
    RETURN QUERY SELECT rows_aggregated;
END;
$$ LANGUAGE plpgsql;

-- Aggregate 5-minute server_metrics to hourly intervals
CREATE OR REPLACE FUNCTION aggregate_server_metrics_5min_to_hourly()
RETURNS TABLE(rows_aggregated BIGINT) AS $$
BEGIN
    INSERT INTO server_metrics_hourly (
        time, server_id,
        cpu_percent_avg, cpu_load1_avg, cpu_load5_avg, cpu_load15_avg,
        memory_percent_avg, memory_used_avg, memory_available_avg,
        disk_percent_avg, disk_used_avg, disk_free_avg,
        network_rx_bytes_sum, network_tx_bytes_sum,
        sample_count
    )
    SELECT
        time_bucket('1 hour', time) AS time,
        server_id,
        AVG(cpu_percent_avg) AS cpu_percent_avg,
        AVG(cpu_load1_avg) AS cpu_load1_avg,
        AVG(cpu_load5_avg) AS cpu_load5_avg,
        AVG(cpu_load15_avg) AS cpu_load15_avg,
        AVG(memory_percent_avg) AS memory_percent_avg,
        AVG(memory_used_avg) AS memory_used_avg,
        AVG(memory_available_avg) AS memory_available_avg,
        AVG(disk_percent_avg) AS disk_percent_avg,
        AVG(disk_used_avg) AS disk_used_avg,
        AVG(disk_free_avg) AS disk_free_avg,
        SUM(network_rx_bytes_sum) AS network_rx_bytes_sum,
        SUM(network_tx_bytes_sum) AS network_tx_bytes_sum,
        SUM(sample_count) AS sample_count
    FROM server_metrics_5min
    WHERE time >= NOW() - INTERVAL '2 hours'
      AND time < NOW() - INTERVAL '1 hour'
    GROUP BY time_bucket('1 hour', time), server_id
    ON CONFLICT (time, server_id) DO UPDATE SET
        cpu_percent_avg = EXCLUDED.cpu_percent_avg,
        cpu_load1_avg = EXCLUDED.cpu_load1_avg,
        cpu_load5_avg = EXCLUDED.cpu_load5_avg,
        cpu_load15_avg = EXCLUDED.cpu_load15_avg,
        memory_percent_avg = EXCLUDED.memory_percent_avg,
        memory_used_avg = EXCLUDED.memory_used_avg,
        memory_available_avg = EXCLUDED.memory_available_avg,
        disk_percent_avg = EXCLUDED.disk_percent_avg,
        disk_used_avg = EXCLUDED.disk_used_avg,
        disk_free_avg = EXCLUDED.disk_free_avg,
        network_rx_bytes_sum = EXCLUDED.network_rx_bytes_sum,
        network_tx_bytes_sum = EXCLUDED.network_tx_bytes_sum,
        sample_count = EXCLUDED.sample_count;

    GET DIAGNOSTICS rows_aggregated = ROW_COUNT;
    RETURN QUERY SELECT rows_aggregated;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- SECURITY METRICS COMMON AGGREGATION FUNCTIONS
-- ============================================================================

-- Aggregate raw security_metrics_common to 1-minute intervals
CREATE OR REPLACE FUNCTION aggregate_security_metrics_common_to_1min()
RETURNS TABLE(rows_aggregated BIGINT) AS $$
BEGIN
    INSERT INTO security_metrics_common_1min (
        time, server_id,
        total_bans_avg, active_bans_avg, expired_bans_avg,
        firewall_rules_avg, blocked_packets_sum,
        sample_count
    )
    SELECT
        time_bucket('1 minute', timestamp) AS time,
        server_id,
        AVG(total_bans) AS total_bans_avg,
        AVG(active_bans) AS active_bans_avg,
        AVG(expired_bans) AS expired_bans_avg,
        AVG(firewall_rules) AS firewall_rules_avg,
        SUM(blocked_packets) AS blocked_packets_sum,
        COUNT(*) AS sample_count
    FROM security_metrics_common
    WHERE timestamp >= NOW() - INTERVAL '2 minutes'
      AND timestamp < NOW() - INTERVAL '1 minute'
    GROUP BY time_bucket('1 minute', timestamp), server_id
    ON CONFLICT (time, server_id) DO UPDATE SET
        total_bans_avg = EXCLUDED.total_bans_avg,
        active_bans_avg = EXCLUDED.active_bans_avg,
        expired_bans_avg = EXCLUDED.expired_bans_avg,
        firewall_rules_avg = EXCLUDED.firewall_rules_avg,
        blocked_packets_sum = EXCLUDED.blocked_packets_sum,
        sample_count = EXCLUDED.sample_count;

    GET DIAGNOSTICS rows_aggregated = ROW_COUNT;
    RETURN QUERY SELECT rows_aggregated;
END;
$$ LANGUAGE plpgsql;

-- Aggregate 1-minute security_metrics_common to 5-minute intervals
CREATE OR REPLACE FUNCTION aggregate_security_metrics_common_1min_to_5min()
RETURNS TABLE(rows_aggregated BIGINT) AS $$
BEGIN
    INSERT INTO security_metrics_common_5min (
        time, server_id,
        total_bans_avg, active_bans_avg, expired_bans_avg,
        firewall_rules_avg, blocked_packets_sum,
        sample_count
    )
    SELECT
        time_bucket('5 minutes', time) AS time,
        server_id,
        AVG(total_bans_avg) AS total_bans_avg,
        AVG(active_bans_avg) AS active_bans_avg,
        AVG(expired_bans_avg) AS expired_bans_avg,
        AVG(firewall_rules_avg) AS firewall_rules_avg,
        SUM(blocked_packets_sum) AS blocked_packets_sum,
        SUM(sample_count) AS sample_count
    FROM security_metrics_common_1min
    WHERE time >= NOW() - INTERVAL '10 minutes'
      AND time < NOW() - INTERVAL '5 minutes'
    GROUP BY time_bucket('5 minutes', time), server_id
    ON CONFLICT (time, server_id) DO UPDATE SET
        total_bans_avg = EXCLUDED.total_bans_avg,
        active_bans_avg = EXCLUDED.active_bans_avg,
        expired_bans_avg = EXCLUDED.expired_bans_avg,
        firewall_rules_avg = EXCLUDED.firewall_rules_avg,
        blocked_packets_sum = EXCLUDED.blocked_packets_sum,
        sample_count = EXCLUDED.sample_count;

    GET DIAGNOSTICS rows_aggregated = ROW_COUNT;
    RETURN QUERY SELECT rows_aggregated;
END;
$$ LANGUAGE plpgsql;

-- Aggregate 5-minute security_metrics_common to hourly intervals
CREATE OR REPLACE FUNCTION aggregate_security_metrics_common_5min_to_hourly()
RETURNS TABLE(rows_aggregated BIGINT) AS $$
BEGIN
    INSERT INTO security_metrics_common_hourly (
        time, server_id,
        total_bans_avg, active_bans_avg, expired_bans_avg,
        firewall_rules_avg, blocked_packets_sum,
        sample_count
    )
    SELECT
        time_bucket('1 hour', time) AS time,
        server_id,
        AVG(total_bans_avg) AS total_bans_avg,
        AVG(active_bans_avg) AS active_bans_avg,
        AVG(expired_bans_avg) AS expired_bans_avg,
        AVG(firewall_rules_avg) AS firewall_rules_avg,
        SUM(blocked_packets_sum) AS blocked_packets_sum,
        SUM(sample_count) AS sample_count
    FROM security_metrics_common_5min
    WHERE time >= NOW() - INTERVAL '2 hours'
      AND time < NOW() - INTERVAL '1 hour'
    GROUP BY time_bucket('1 hour', time), server_id
    ON CONFLICT (time, server_id) DO UPDATE SET
        total_bans_avg = EXCLUDED.total_bans_avg,
        active_bans_avg = EXCLUDED.active_bans_avg,
        expired_bans_avg = EXCLUDED.expired_bans_avg,
        firewall_rules_avg = EXCLUDED.firewall_rules_avg,
        blocked_packets_sum = EXCLUDED.blocked_packets_sum,
        sample_count = EXCLUDED.sample_count;

    GET DIAGNOSTICS rows_aggregated = ROW_COUNT;
    RETURN QUERY SELECT rows_aggregated;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- SECURITY METRICS SOURCE SPECIFIC AGGREGATION FUNCTIONS
-- ============================================================================

-- Aggregate raw security_metrics_source_specific to 1-minute intervals
CREATE OR REPLACE FUNCTION aggregate_security_metrics_source_to_1min()
RETURNS TABLE(rows_aggregated BIGINT) AS $$
BEGIN
    INSERT INTO security_metrics_source_specific_1min (
        time, server_id, source_ip,
        attack_count_sum, blocked_attempts_sum,
        bytes_transferred_sum,
        sample_count
    )
    SELECT
        time_bucket('1 minute', timestamp) AS time,
        server_id,
        source_ip,
        SUM(attack_count) AS attack_count_sum,
        SUM(blocked_attempts) AS blocked_attempts_sum,
        SUM(bytes_transferred) AS bytes_transferred_sum,
        COUNT(*) AS sample_count
    FROM security_metrics_source_specific
    WHERE timestamp >= NOW() - INTERVAL '2 minutes'
      AND timestamp < NOW() - INTERVAL '1 minute'
    GROUP BY time_bucket('1 minute', timestamp), server_id, source_ip
    ON CONFLICT (time, server_id, source_ip) DO UPDATE SET
        attack_count_sum = EXCLUDED.attack_count_sum,
        blocked_attempts_sum = EXCLUDED.blocked_attempts_sum,
        bytes_transferred_sum = EXCLUDED.bytes_transferred_sum,
        sample_count = EXCLUDED.sample_count;

    GET DIAGNOSTICS rows_aggregated = ROW_COUNT;
    RETURN QUERY SELECT rows_aggregated;
END;
$$ LANGUAGE plpgsql;

-- Aggregate 1-minute security_metrics_source_specific to 5-minute intervals
CREATE OR REPLACE FUNCTION aggregate_security_metrics_source_1min_to_5min()
RETURNS TABLE(rows_aggregated BIGINT) AS $$
BEGIN
    INSERT INTO security_metrics_source_specific_5min (
        time, server_id, source_ip,
        attack_count_sum, blocked_attempts_sum,
        bytes_transferred_sum,
        sample_count
    )
    SELECT
        time_bucket('5 minutes', time) AS time,
        server_id,
        source_ip,
        SUM(attack_count_sum) AS attack_count_sum,
        SUM(blocked_attempts_sum) AS blocked_attempts_sum,
        SUM(bytes_transferred_sum) AS bytes_transferred_sum,
        SUM(sample_count) AS sample_count
    FROM security_metrics_source_specific_1min
    WHERE time >= NOW() - INTERVAL '10 minutes'
      AND time < NOW() - INTERVAL '5 minutes'
    GROUP BY time_bucket('5 minutes', time), server_id, source_ip
    ON CONFLICT (time, server_id, source_ip) DO UPDATE SET
        attack_count_sum = EXCLUDED.attack_count_sum,
        blocked_attempts_sum = EXCLUDED.blocked_attempts_sum,
        bytes_transferred_sum = EXCLUDED.bytes_transferred_sum,
        sample_count = EXCLUDED.sample_count;

    GET DIAGNOSTICS rows_aggregated = ROW_COUNT;
    RETURN QUERY SELECT rows_aggregated;
END;
$$ LANGUAGE plpgsql;

-- Aggregate 5-minute security_metrics_source_specific to hourly intervals
CREATE OR REPLACE FUNCTION aggregate_security_metrics_source_5min_to_hourly()
RETURNS TABLE(rows_aggregated BIGINT) AS $$
BEGIN
    INSERT INTO security_metrics_source_specific_hourly (
        time, server_id, source_ip,
        attack_count_sum, blocked_attempts_sum,
        bytes_transferred_sum,
        sample_count
    )
    SELECT
        time_bucket('1 hour', time) AS time,
        server_id,
        source_ip,
        SUM(attack_count_sum) AS attack_count_sum,
        SUM(blocked_attempts_sum) AS blocked_attempts_sum,
        SUM(bytes_transferred_sum) AS bytes_transferred_sum,
        SUM(sample_count) AS sample_count
    FROM security_metrics_source_specific_5min
    WHERE time >= NOW() - INTERVAL '2 hours'
      AND time < NOW() - INTERVAL '1 hour'
    GROUP BY time_bucket('1 hour', time), server_id, source_ip
    ON CONFLICT (time, server_id, source_ip) DO UPDATE SET
        attack_count_sum = EXCLUDED.attack_count_sum,
        blocked_attempts_sum = EXCLUDED.blocked_attempts_sum,
        bytes_transferred_sum = EXCLUDED.bytes_transferred_sum,
        sample_count = EXCLUDED.sample_count;

    GET DIAGNOSTICS rows_aggregated = ROW_COUNT;
    RETURN QUERY SELECT rows_aggregated;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- NETWORK METRICS AGGREGATION FUNCTIONS (complete chain)
-- ============================================================================

-- Aggregate 1-minute network_metrics to 5-minute intervals
CREATE OR REPLACE FUNCTION aggregate_network_metrics_1min_to_5min()
RETURNS TABLE(rows_aggregated BIGINT) AS $$
BEGIN
    INSERT INTO network_metrics_5min (
        time, server_id,
        rx_bytes_sum, tx_bytes_sum,
        rx_packets_sum, tx_packets_sum,
        rx_errors_sum, tx_errors_sum,
        sample_count
    )
    SELECT
        time_bucket('5 minutes', time) AS time,
        server_id,
        SUM(rx_bytes_sum) AS rx_bytes_sum,
        SUM(tx_bytes_sum) AS tx_bytes_sum,
        SUM(rx_packets_sum) AS rx_packets_sum,
        SUM(tx_packets_sum) AS tx_packets_sum,
        SUM(rx_errors_sum) AS rx_errors_sum,
        SUM(tx_errors_sum) AS tx_errors_sum,
        SUM(sample_count) AS sample_count
    FROM network_metrics_1min
    WHERE time >= NOW() - INTERVAL '10 minutes'
      AND time < NOW() - INTERVAL '5 minutes'
    GROUP BY time_bucket('5 minutes', time), server_id
    ON CONFLICT (time, server_id) DO UPDATE SET
        rx_bytes_sum = EXCLUDED.rx_bytes_sum,
        tx_bytes_sum = EXCLUDED.tx_bytes_sum,
        rx_packets_sum = EXCLUDED.rx_packets_sum,
        tx_packets_sum = EXCLUDED.tx_packets_sum,
        rx_errors_sum = EXCLUDED.rx_errors_sum,
        tx_errors_sum = EXCLUDED.tx_errors_sum,
        sample_count = EXCLUDED.sample_count;

    GET DIAGNOSTICS rows_aggregated = ROW_COUNT;
    RETURN QUERY SELECT rows_aggregated;
END;
$$ LANGUAGE plpgsql;

-- Aggregate 5-minute network_metrics to hourly intervals
CREATE OR REPLACE FUNCTION aggregate_network_metrics_5min_to_hourly()
RETURNS TABLE(rows_aggregated BIGINT) AS $$
BEGIN
    INSERT INTO network_metrics_hourly (
        time, server_id,
        rx_bytes_sum, tx_bytes_sum,
        rx_packets_sum, tx_packets_sum,
        rx_errors_sum, tx_errors_sum,
        sample_count
    )
    SELECT
        time_bucket('1 hour', time) AS time,
        server_id,
        SUM(rx_bytes_sum) AS rx_bytes_sum,
        SUM(tx_bytes_sum) AS tx_bytes_sum,
        SUM(rx_packets_sum) AS rx_packets_sum,
        SUM(tx_packets_sum) AS tx_packets_sum,
        SUM(rx_errors_sum) AS rx_errors_sum,
        SUM(tx_errors_sum) AS tx_errors_sum,
        SUM(sample_count) AS sample_count
    FROM network_metrics_5min
    WHERE time >= NOW() - INTERVAL '2 hours'
      AND time < NOW() - INTERVAL '1 hour'
    GROUP BY time_bucket('1 hour', time), server_id
    ON CONFLICT (time, server_id) DO UPDATE SET
        rx_bytes_sum = EXCLUDED.rx_bytes_sum,
        tx_bytes_sum = EXCLUDED.tx_bytes_sum,
        rx_packets_sum = EXCLUDED.rx_packets_sum,
        tx_packets_sum = EXCLUDED.tx_packets_sum,
        rx_errors_sum = EXCLUDED.rx_errors_sum,
        tx_errors_sum = EXCLUDED.tx_errors_sum,
        sample_count = EXCLUDED.sample_count;

    GET DIAGNOSTICS rows_aggregated = ROW_COUNT;
    RETURN QUERY SELECT rows_aggregated;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- SYSTEM METRICS AGGREGATION FUNCTIONS (complete chain)
-- ============================================================================

-- Aggregate 1-minute system_metrics to 5-minute intervals
CREATE OR REPLACE FUNCTION aggregate_system_metrics_1min_to_5min()
RETURNS TABLE(rows_aggregated BIGINT) AS $$
BEGIN
    INSERT INTO system_metrics_5min (
        time, server_id,
        cpu_percent_avg, memory_percent_avg,
        disk_percent_avg, network_io_sum,
        sample_count
    )
    SELECT
        time_bucket('5 minutes', time) AS time,
        server_id,
        AVG(cpu_percent_avg) AS cpu_percent_avg,
        AVG(memory_percent_avg) AS memory_percent_avg,
        AVG(disk_percent_avg) AS disk_percent_avg,
        SUM(network_io_sum) AS network_io_sum,
        SUM(sample_count) AS sample_count
    FROM system_metrics_1min
    WHERE time >= NOW() - INTERVAL '10 minutes'
      AND time < NOW() - INTERVAL '5 minutes'
    GROUP BY time_bucket('5 minutes', time), server_id
    ON CONFLICT (time, server_id) DO UPDATE SET
        cpu_percent_avg = EXCLUDED.cpu_percent_avg,
        memory_percent_avg = EXCLUDED.memory_percent_avg,
        disk_percent_avg = EXCLUDED.disk_percent_avg,
        network_io_sum = EXCLUDED.network_io_sum,
        sample_count = EXCLUDED.sample_count;

    GET DIAGNOSTICS rows_aggregated = ROW_COUNT;
    RETURN QUERY SELECT rows_aggregated;
END;
$$ LANGUAGE plpgsql;

-- Aggregate 5-minute system_metrics to hourly intervals
CREATE OR REPLACE FUNCTION aggregate_system_metrics_5min_to_hourly()
RETURNS TABLE(rows_aggregated BIGINT) AS $$
BEGIN
    INSERT INTO system_metrics_hourly (
        time, server_id,
        cpu_percent_avg, memory_percent_avg,
        disk_percent_avg, network_io_sum,
        sample_count
    )
    SELECT
        time_bucket('1 hour', time) AS time,
        server_id,
        AVG(cpu_percent_avg) AS cpu_percent_avg,
        AVG(memory_percent_avg) AS memory_percent_avg,
        AVG(disk_percent_avg) AS disk_percent_avg,
        SUM(network_io_sum) AS network_io_sum,
        SUM(sample_count) AS sample_count
    FROM system_metrics_5min
    WHERE time >= NOW() - INTERVAL '2 hours'
      AND time < NOW() - INTERVAL '1 hour'
    GROUP BY time_bucket('1 hour', time), server_id
    ON CONFLICT (time, server_id) DO UPDATE SET
        cpu_percent_avg = EXCLUDED.cpu_percent_avg,
        memory_percent_avg = EXCLUDED.memory_percent_avg,
        disk_percent_avg = EXCLUDED.disk_percent_avg,
        network_io_sum = EXCLUDED.network_io_sum,
        sample_count = EXCLUDED.sample_count;

    GET DIAGNOSTICS rows_aggregated = ROW_COUNT;
    RETURN QUERY SELECT rows_aggregated;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- WIREGUARD METRICS AGGREGATION FUNCTION (complete chain)
-- ============================================================================

-- Aggregate 5-minute wireguard_metrics to hourly intervals
CREATE OR REPLACE FUNCTION aggregate_wireguard_metrics_5min_to_hourly()
RETURNS TABLE(rows_aggregated BIGINT) AS $$
BEGIN
    INSERT INTO wireguard_metrics_hourly (
        time, server_id, interface_name, peer_public_key,
        rx_bytes_sum, tx_bytes_sum,
        latest_handshake_avg, persistent_keepalive_avg,
        endpoint_ip, endpoint_port,
        sample_count
    )
    SELECT
        time_bucket('1 hour', time) AS time,
        server_id,
        interface_name,
        peer_public_key,
        SUM(rx_bytes_sum) AS rx_bytes_sum,
        SUM(tx_bytes_sum) AS tx_bytes_sum,
        MAX(latest_handshake_avg) AS latest_handshake_avg,
        AVG(persistent_keepalive_avg) AS persistent_keepalive_avg,
        (array_agg(endpoint_ip ORDER BY time DESC))[1] AS endpoint_ip,
        (array_agg(endpoint_port ORDER BY time DESC))[1] AS endpoint_port,
        SUM(sample_count) AS sample_count
    FROM wireguard_metrics_5min
    WHERE time >= NOW() - INTERVAL '2 hours'
      AND time < NOW() - INTERVAL '1 hour'
    GROUP BY time_bucket('1 hour', time), server_id, interface_name, peer_public_key
    ON CONFLICT (time, server_id, interface_name, peer_public_key) DO UPDATE SET
        rx_bytes_sum = EXCLUDED.rx_bytes_sum,
        tx_bytes_sum = EXCLUDED.tx_bytes_sum,
        latest_handshake_avg = EXCLUDED.latest_handshake_avg,
        persistent_keepalive_avg = EXCLUDED.persistent_keepalive_avg,
        endpoint_ip = EXCLUDED.endpoint_ip,
        endpoint_port = EXCLUDED.endpoint_port,
        sample_count = EXCLUDED.sample_count;

    GET DIAGNOSTICS rows_aggregated = ROW_COUNT;
    RETURN QUERY SELECT rows_aggregated;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- AGGREGATION SUMMARY
-- ============================================================================

-- Functions Created (17 total):
-- 1. CrowdSec: raw→1min, 1min→5min, 5min→hourly (3 functions)
-- 2. Server: raw→1min, 1min→5min, 5min→hourly (3 functions)
-- 3. Security Common: raw→1min, 1min→5min, 5min→hourly (3 functions)
-- 4. Security Source: raw→1min, 1min→5min, 5min→hourly (3 functions)
-- 5. Network: 1min→5min, 5min→hourly (2 functions - raw→1min already exists)
-- 6. System: 1min→5min, 5min→hourly (2 functions - raw→1min already exists)
-- 7. WireGuard: 5min→hourly (1 function - raw→1min, 1min→5min already exist)

-- Complete aggregation infrastructure for all 8 metrics tables

COMMENT ON FUNCTION aggregate_crowdsec_metrics_to_1min() IS 'Aggregates raw CrowdSec metrics to 1-minute intervals';
COMMENT ON FUNCTION aggregate_crowdsec_metrics_1min_to_5min() IS 'Aggregates 1-minute CrowdSec metrics to 5-minute intervals';
COMMENT ON FUNCTION aggregate_crowdsec_metrics_5min_to_hourly() IS 'Aggregates 5-minute CrowdSec metrics to hourly intervals';

COMMENT ON FUNCTION aggregate_server_metrics_to_1min() IS 'Aggregates raw server metrics to 1-minute intervals';
COMMENT ON FUNCTION aggregate_server_metrics_1min_to_5min() IS 'Aggregates 1-minute server metrics to 5-minute intervals';
COMMENT ON FUNCTION aggregate_server_metrics_5min_to_hourly() IS 'Aggregates 5-minute server metrics to hourly intervals';

COMMENT ON FUNCTION aggregate_security_metrics_common_to_1min() IS 'Aggregates raw security common metrics to 1-minute intervals';
COMMENT ON FUNCTION aggregate_security_metrics_common_1min_to_5min() IS 'Aggregates 1-minute security common metrics to 5-minute intervals';
COMMENT ON FUNCTION aggregate_security_metrics_common_5min_to_hourly() IS 'Aggregates 5-minute security common metrics to hourly intervals';

COMMENT ON FUNCTION aggregate_security_metrics_source_to_1min() IS 'Aggregates raw source-specific security metrics to 1-minute intervals';
COMMENT ON FUNCTION aggregate_security_metrics_source_1min_to_5min() IS 'Aggregates 1-minute source-specific security metrics to 5-minute intervals';
COMMENT ON FUNCTION aggregate_security_metrics_source_5min_to_hourly() IS 'Aggregates 5-minute source-specific security metrics to hourly intervals';

COMMENT ON FUNCTION aggregate_network_metrics_1min_to_5min() IS 'Aggregates 1-minute network metrics to 5-minute intervals';
COMMENT ON FUNCTION aggregate_network_metrics_5min_to_hourly() IS 'Aggregates 5-minute network metrics to hourly intervals';

COMMENT ON FUNCTION aggregate_system_metrics_1min_to_5min() IS 'Aggregates 1-minute system metrics to 5-minute intervals';
COMMENT ON FUNCTION aggregate_system_metrics_5min_to_hourly() IS 'Aggregates 5-minute system metrics to hourly intervals';

COMMENT ON FUNCTION aggregate_wireguard_metrics_5min_to_hourly() IS 'Aggregates 5-minute WireGuard metrics to hourly intervals';
