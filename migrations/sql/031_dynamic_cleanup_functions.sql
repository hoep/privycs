-- Migration 031: Dynamic Cleanup Functions for All Metrics Tables
-- Purpose: Create cleanup functions that read retention periods from data_retention_config
-- Compliance: CLAUDE.md - Dynamic configuration, no hardcoded values
-- Created: 2025-10-31

-- ============================================================================
-- PEER TRAFFIC CLEANUP FUNCTIONS (modify existing to be dynamic)
-- ============================================================================

CREATE OR REPLACE FUNCTION cleanup_peer_traffic_raw()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_hours INTEGER;
BEGIN
    -- Read current retention policy dynamically
    SELECT raw_retention_hours INTO retention_hours
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    -- Default to 6 hours if no config found
    IF retention_hours IS NULL THEN
        retention_hours := 6;
    END IF;

    start_time := clock_timestamp();
    EXECUTE format('DELETE FROM peer_traffic_metrics WHERE timestamp < NOW() - INTERVAL ''%s hours''', retention_hours);
    GET DIAGNOSTICS rows_removed = ROW_COUNT;
    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION cleanup_peer_traffic_1min()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
BEGIN
    SELECT one_min_retention_days INTO retention_days
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 7;
    END IF;

    start_time := clock_timestamp();
    EXECUTE format('DELETE FROM peer_traffic_metrics_1min WHERE time_bucket < NOW() - INTERVAL ''%s days''', retention_days);
    GET DIAGNOSTICS rows_removed = ROW_COUNT;
    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION cleanup_peer_traffic_5min()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
BEGIN
    SELECT five_min_retention_days INTO retention_days
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 30;
    END IF;

    start_time := clock_timestamp();
    EXECUTE format('DELETE FROM peer_traffic_metrics_5min WHERE time_bucket < NOW() - INTERVAL ''%s days''', retention_days);
    GET DIAGNOSTICS rows_removed = ROW_COUNT;
    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION cleanup_peer_traffic_hourly()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
BEGIN
    SELECT hourly_retention_days INTO retention_days
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 365;
    END IF;

    start_time := clock_timestamp();
    EXECUTE format('DELETE FROM peer_traffic_metrics_hourly WHERE time_bucket < NOW() - INTERVAL ''%s days''', retention_days);
    GET DIAGNOSTICS rows_removed = ROW_COUNT;
    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- WIREGUARD CLEANUP FUNCTIONS (new)
-- ============================================================================

CREATE OR REPLACE FUNCTION cleanup_wireguard_raw()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_hours INTEGER;
BEGIN
    SELECT raw_retention_hours INTO retention_hours
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_hours IS NULL THEN
        retention_hours := 24;
    END IF;

    start_time := clock_timestamp();
    EXECUTE format('DELETE FROM wireguard_metrics_timeseries WHERE time < NOW() - INTERVAL ''%s hours''', retention_hours);
    GET DIAGNOSTICS rows_removed = ROW_COUNT;
    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION cleanup_wireguard_1min()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
BEGIN
    SELECT one_min_retention_days INTO retention_days
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 7;
    END IF;

    start_time := clock_timestamp();
    EXECUTE format('DELETE FROM wireguard_metrics_1min WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
    GET DIAGNOSTICS rows_removed = ROW_COUNT;
    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION cleanup_wireguard_5min()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
BEGIN
    SELECT five_min_retention_days INTO retention_days
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 30;
    END IF;

    start_time := clock_timestamp();
    EXECUTE format('DELETE FROM wireguard_metrics_5min WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
    GET DIAGNOSTICS rows_removed = ROW_COUNT;
    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION cleanup_wireguard_hourly()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
BEGIN
    SELECT hourly_retention_days INTO retention_days
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 365;
    END IF;

    start_time := clock_timestamp();
    EXECUTE format('DELETE FROM wireguard_metrics_hourly WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
    GET DIAGNOSTICS rows_removed = ROW_COUNT;
    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- NETWORK CLEANUP FUNCTIONS (new)
-- ============================================================================

CREATE OR REPLACE FUNCTION cleanup_network_raw()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_hours INTEGER;
BEGIN
    SELECT raw_retention_hours INTO retention_hours
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_hours IS NULL THEN
        retention_hours := 24;
    END IF;

    start_time := clock_timestamp();
    EXECUTE format('DELETE FROM network_metrics_timeseries WHERE time < NOW() - INTERVAL ''%s hours''', retention_hours);
    GET DIAGNOSTICS rows_removed = ROW_COUNT;
    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION cleanup_network_1min()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
BEGIN
    SELECT one_min_retention_days INTO retention_days
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 7;
    END IF;

    start_time := clock_timestamp();
    EXECUTE format('DELETE FROM network_metrics_1min WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
    GET DIAGNOSTICS rows_removed = ROW_COUNT;
    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION cleanup_network_5min()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
BEGIN
    SELECT five_min_retention_days INTO retention_days
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 30;
    END IF;

    start_time := clock_timestamp();
    EXECUTE format('DELETE FROM network_metrics_5min WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
    GET DIAGNOSTICS rows_removed = ROW_COUNT;
    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION cleanup_network_hourly()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
BEGIN
    SELECT hourly_retention_days INTO retention_days
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 365;
    END IF;

    start_time := clock_timestamp();
    EXECUTE format('DELETE FROM network_metrics_hourly WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
    GET DIAGNOSTICS rows_removed = ROW_COUNT;
    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- SYSTEM CLEANUP FUNCTIONS (new)
-- ============================================================================

CREATE OR REPLACE FUNCTION cleanup_system_raw()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_hours INTEGER;
BEGIN
    SELECT raw_retention_hours INTO retention_hours
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_hours IS NULL THEN
        retention_hours := 24;
    END IF;

    start_time := clock_timestamp();
    EXECUTE format('DELETE FROM system_metrics_timeseries WHERE time < NOW() - INTERVAL ''%s hours''', retention_hours);
    GET DIAGNOSTICS rows_removed = ROW_COUNT;
    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION cleanup_system_1min()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
BEGIN
    SELECT one_min_retention_days INTO retention_days
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 7;
    END IF;

    start_time := clock_timestamp();
    EXECUTE format('DELETE FROM system_metrics_1min WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
    GET DIAGNOSTICS rows_removed = ROW_COUNT;
    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION cleanup_system_5min()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
BEGIN
    SELECT five_min_retention_days INTO retention_days
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 30;
    END IF;

    start_time := clock_timestamp();
    EXECUTE format('DELETE FROM system_metrics_5min WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
    GET DIAGNOSTICS rows_removed = ROW_COUNT;
    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION cleanup_system_hourly()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
BEGIN
    SELECT hourly_retention_days INTO retention_days
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 365;
    END IF;

    start_time := clock_timestamp();
    EXECUTE format('DELETE FROM system_metrics_hourly WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
    GET DIAGNOSTICS rows_removed = ROW_COUNT;
    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

-- Grant execute permissions to privycs user
GRANT EXECUTE ON FUNCTION cleanup_peer_traffic_raw() TO privycs;
GRANT EXECUTE ON FUNCTION cleanup_peer_traffic_1min() TO privycs;
GRANT EXECUTE ON FUNCTION cleanup_peer_traffic_5min() TO privycs;
GRANT EXECUTE ON FUNCTION cleanup_peer_traffic_hourly() TO privycs;
GRANT EXECUTE ON FUNCTION cleanup_wireguard_raw() TO privycs;
GRANT EXECUTE ON FUNCTION cleanup_wireguard_1min() TO privycs;
GRANT EXECUTE ON FUNCTION cleanup_wireguard_5min() TO privycs;
GRANT EXECUTE ON FUNCTION cleanup_wireguard_hourly() TO privycs;
GRANT EXECUTE ON FUNCTION cleanup_network_raw() TO privycs;
GRANT EXECUTE ON FUNCTION cleanup_network_1min() TO privycs;
GRANT EXECUTE ON FUNCTION cleanup_network_5min() TO privycs;
GRANT EXECUTE ON FUNCTION cleanup_network_hourly() TO privycs;
GRANT EXECUTE ON FUNCTION cleanup_system_raw() TO privycs;
GRANT EXECUTE ON FUNCTION cleanup_system_1min() TO privycs;
GRANT EXECUTE ON FUNCTION cleanup_system_5min() TO privycs;
GRANT EXECUTE ON FUNCTION cleanup_system_hourly() TO privycs;
