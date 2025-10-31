-- Fix aggregation cleanup functions - use 'time' column instead of 'time_bucket'
-- Migration: 034_fix_aggregation_cleanup_functions.sql
-- Purpose: Fix SQL error in aggregation cleanup functions

-- Peer Traffic 1-Min Aggregates
CREATE OR REPLACE FUNCTION cleanup_peer_traffic_1min()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    SELECT one_min_retention_days, COALESCE(dry_run, false)
    INTO retention_days, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 7;
        is_dry_run := false;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format('SELECT COUNT(*) FROM peer_traffic_metrics_1min WHERE time < NOW() - INTERVAL ''%s days''', retention_days)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM peer_traffic_metrics_1min WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

-- Peer Traffic 5-Min Aggregates
CREATE OR REPLACE FUNCTION cleanup_peer_traffic_5min()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    SELECT five_min_retention_days, COALESCE(dry_run, false)
    INTO retention_days, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 30;
        is_dry_run := false;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format('SELECT COUNT(*) FROM peer_traffic_metrics_5min WHERE time < NOW() - INTERVAL ''%s days''', retention_days)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM peer_traffic_metrics_5min WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

-- Peer Traffic Hourly Aggregates
CREATE OR REPLACE FUNCTION cleanup_peer_traffic_hourly()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    SELECT hourly_retention_days, COALESCE(dry_run, false)
    INTO retention_days, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 365;
        is_dry_run := false;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format('SELECT COUNT(*) FROM peer_traffic_metrics_hourly WHERE time < NOW() - INTERVAL ''%s days''', retention_days)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM peer_traffic_metrics_hourly WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

-- WireGuard 1-Min Aggregates
CREATE OR REPLACE FUNCTION cleanup_wireguard_1min()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    SELECT one_min_retention_days, COALESCE(dry_run, false)
    INTO retention_days, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 7;
        is_dry_run := false;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format('SELECT COUNT(*) FROM wireguard_metrics_1min WHERE time < NOW() - INTERVAL ''%s days''', retention_days)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM wireguard_metrics_1min WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

-- WireGuard 5-Min Aggregates
CREATE OR REPLACE FUNCTION cleanup_wireguard_5min()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    SELECT five_min_retention_days, COALESCE(dry_run, false)
    INTO retention_days, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 30;
        is_dry_run := false;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format('SELECT COUNT(*) FROM wireguard_metrics_5min WHERE time < NOW() - INTERVAL ''%s days''', retention_days)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM wireguard_metrics_5min WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

-- WireGuard Hourly Aggregates
CREATE OR REPLACE FUNCTION cleanup_wireguard_hourly()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    SELECT hourly_retention_days, COALESCE(dry_run, false)
    INTO retention_days, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 365;
        is_dry_run := false;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format('SELECT COUNT(*) FROM wireguard_metrics_hourly WHERE time < NOW() - INTERVAL ''%s days''', retention_days)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM wireguard_metrics_hourly WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

-- Network 1-Min Aggregates
CREATE OR REPLACE FUNCTION cleanup_network_1min()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    SELECT one_min_retention_days, COALESCE(dry_run, false)
    INTO retention_days, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 7;
        is_dry_run := false;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format('SELECT COUNT(*) FROM network_metrics_1min WHERE time < NOW() - INTERVAL ''%s days''', retention_days)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM network_metrics_1min WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

-- Network 5-Min Aggregates
CREATE OR REPLACE FUNCTION cleanup_network_5min()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    SELECT five_min_retention_days, COALESCE(dry_run, false)
    INTO retention_days, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 30;
        is_dry_run := false;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format('SELECT COUNT(*) FROM network_metrics_5min WHERE time < NOW() - INTERVAL ''%s days''', retention_days)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM network_metrics_5min WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

-- Network Hourly Aggregates
CREATE OR REPLACE FUNCTION cleanup_network_hourly()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    SELECT hourly_retention_days, COALESCE(dry_run, false)
    INTO retention_days, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 365;
        is_dry_run := false;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format('SELECT COUNT(*) FROM network_metrics_hourly WHERE time < NOW() - INTERVAL ''%s days''', retention_days)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM network_metrics_hourly WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

-- System 1-Min Aggregates
CREATE OR REPLACE FUNCTION cleanup_system_1min()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    SELECT one_min_retention_days, COALESCE(dry_run, false)
    INTO retention_days, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 7;
        is_dry_run := false;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format('SELECT COUNT(*) FROM system_metrics_1min WHERE time < NOW() - INTERVAL ''%s days''', retention_days)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM system_metrics_1min WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

-- System 5-Min Aggregates
CREATE OR REPLACE FUNCTION cleanup_system_5min()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    SELECT five_min_retention_days, COALESCE(dry_run, false)
    INTO retention_days, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 30;
        is_dry_run := false;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format('SELECT COUNT(*) FROM system_metrics_5min WHERE time < NOW() - INTERVAL ''%s days''', retention_days)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM system_metrics_5min WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

-- System Hourly Aggregates
CREATE OR REPLACE FUNCTION cleanup_system_hourly()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    SELECT hourly_retention_days, COALESCE(dry_run, false)
    INTO retention_days, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 365;
        is_dry_run := false;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format('SELECT COUNT(*) FROM system_metrics_hourly WHERE time < NOW() - INTERVAL ''%s days''', retention_days)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM system_metrics_hourly WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;
