-- Migration 033: Add Dry Run Support to Cleanup Functions
-- Purpose: Modify cleanup functions to support dry run mode (simulate without deleting)
-- Compliance: CLAUDE.md - Testing and validation before production execution
-- Created: 2025-10-31

-- ============================================================================
-- PEER TRAFFIC CLEANUP FUNCTIONS WITH DRY RUN
-- ============================================================================

CREATE OR REPLACE FUNCTION cleanup_peer_traffic_raw()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_hours INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    -- Read current retention policy dynamically including dry_run flag
    SELECT raw_retention_hours, COALESCE(dry_run, false)
    INTO retention_hours, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    -- Default to 6 hours if no config found
    IF retention_hours IS NULL THEN
        retention_hours := 6;
        is_dry_run := false;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        -- Dry run: count rows that would be deleted
        EXECUTE format('SELECT COUNT(*) FROM peer_traffic_metrics WHERE timestamp < NOW() - INTERVAL ''%s hours''', retention_hours)
        INTO rows_removed;
    ELSE
        -- Normal run: actually delete rows
        EXECUTE format('DELETE FROM peer_traffic_metrics WHERE timestamp < NOW() - INTERVAL ''%s hours''', retention_hours);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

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
        EXECUTE format('SELECT COUNT(*) FROM peer_traffic_metrics_1min WHERE time_bucket < NOW() - INTERVAL ''%s days''', retention_days)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM peer_traffic_metrics_1min WHERE time_bucket < NOW() - INTERVAL ''%s days''', retention_days);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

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
        EXECUTE format('SELECT COUNT(*) FROM peer_traffic_metrics_5min WHERE time_bucket < NOW() - INTERVAL ''%s days''', retention_days)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM peer_traffic_metrics_5min WHERE time_bucket < NOW() - INTERVAL ''%s days''', retention_days);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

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
        EXECUTE format('SELECT COUNT(*) FROM peer_traffic_metrics_hourly WHERE time_bucket < NOW() - INTERVAL ''%s days''', retention_days)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM peer_traffic_metrics_hourly WHERE time_bucket < NOW() - INTERVAL ''%s days''', retention_days);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- WIREGUARD CLEANUP FUNCTIONS WITH DRY RUN
-- ============================================================================

CREATE OR REPLACE FUNCTION cleanup_wireguard_raw()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_hours INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    SELECT raw_retention_hours, COALESCE(dry_run, false)
    INTO retention_hours, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_hours IS NULL THEN
        retention_hours := 24;
        is_dry_run := false;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format('SELECT COUNT(*) FROM wireguard_metrics_timeseries WHERE time < NOW() - INTERVAL ''%s hours''', retention_hours)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM wireguard_metrics_timeseries WHERE time < NOW() - INTERVAL ''%s hours''', retention_hours);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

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

-- ============================================================================
-- NETWORK CLEANUP FUNCTIONS WITH DRY RUN
-- ============================================================================

CREATE OR REPLACE FUNCTION cleanup_network_raw()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_hours INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    SELECT raw_retention_hours, COALESCE(dry_run, false)
    INTO retention_hours, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_hours IS NULL THEN
        retention_hours := 24;
        is_dry_run := false;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format('SELECT COUNT(*) FROM network_metrics_timeseries WHERE time < NOW() - INTERVAL ''%s hours''', retention_hours)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM network_metrics_timeseries WHERE time < NOW() - INTERVAL ''%s hours''', retention_hours);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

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

-- ============================================================================
-- SYSTEM CLEANUP FUNCTIONS WITH DRY RUN
-- ============================================================================

CREATE OR REPLACE FUNCTION cleanup_system_raw()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_hours INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    SELECT raw_retention_hours, COALESCE(dry_run, false)
    INTO retention_hours, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_hours IS NULL THEN
        retention_hours := 24;
        is_dry_run := false;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format('SELECT COUNT(*) FROM system_metrics_timeseries WHERE time < NOW() - INTERVAL ''%s hours''', retention_hours)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM system_metrics_timeseries WHERE time < NOW() - INTERVAL ''%s hours''', retention_hours);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$$ LANGUAGE plpgsql;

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
