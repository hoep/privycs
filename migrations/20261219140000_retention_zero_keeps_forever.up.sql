-- A retention of 0 days means keep forever, as the settings page states for
-- the daily tier. Seven hourly cleanups and the two daily security-metric
-- cleanups instead deleted every row older than NOW() - 0 days, i.e. all of
-- them; cleanup_fragmentation_hourly turned 0 into 365. All ten now return
-- without deleting when the period is 0 or less.
--
-- daily_retention_days was never written by the gateway (the repository left
-- the column out), so every row holds the column default 0 and the daily
-- security metrics were emptied on each run. Rows that follow a preset get
-- that preset's value. Minimal and Balanced also defined hourly as 0, which
-- now means keep forever; their rows get the new preset hourly values.

CREATE OR REPLACE FUNCTION public.cleanup_peer_traffic_hourly()
 RETURNS TABLE(rows_deleted integer, time_taken interval)
 LANGUAGE plpgsql
AS $function$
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

    -- 0 means keep forever: there is nothing to delete.
    IF retention_days <= 0 THEN
        RETURN QUERY SELECT 0, interval '0';
        RETURN;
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
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_wireguard_hourly()
 RETURNS TABLE(rows_deleted integer, time_taken interval)
 LANGUAGE plpgsql
AS $function$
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

    -- 0 means keep forever: there is nothing to delete.
    IF retention_days <= 0 THEN
        RETURN QUERY SELECT 0, interval '0';
        RETURN;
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
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_network_hourly()
 RETURNS TABLE(rows_deleted integer, time_taken interval)
 LANGUAGE plpgsql
AS $function$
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

    -- 0 means keep forever: there is nothing to delete.
    IF retention_days <= 0 THEN
        RETURN QUERY SELECT 0, interval '0';
        RETURN;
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
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_system_hourly()
 RETURNS TABLE(rows_deleted integer, time_taken interval)
 LANGUAGE plpgsql
AS $function$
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

    -- 0 means keep forever: there is nothing to delete.
    IF retention_days <= 0 THEN
        RETURN QUERY SELECT 0, interval '0';
        RETURN;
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
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_site_gateway_latency_hourly()
 RETURNS TABLE(rows_deleted integer, time_taken interval)
 LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT hourly_retention_days, COALESCE(dry_run, false)
    INTO v_retention_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF v_retention_days IS NULL THEN
        v_retention_days := 730;
        v_dry_run := false;
    END IF;

    -- 0 means keep forever: there is nothing to delete.
    IF v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, interval '0';
        RETURN;
    END IF;

    v_start_time := clock_timestamp();

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM site_gateway_latency_hourly
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM site_gateway_latency_hourly
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_traffic_flows_hourly()
 RETURNS TABLE(rows_deleted integer, time_taken interval)
 LANGUAGE plpgsql
AS $function$
DECLARE
    start_ts TIMESTAMPTZ := clock_timestamp();
    deleted INT := 0;
    retention_days INT;
BEGIN
    SELECT COALESCE(t.hourly_retention_days, c.hourly_retention_days, 365)
    INTO retention_days
    FROM data_retention_config c
    LEFT JOIN data_retention_table_config t ON t.table_name = 'traffic_flows_timeseries'
    WHERE c.enabled = true ORDER BY c.created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN retention_days := 365; END IF;

    -- 0 means keep forever: there is nothing to delete.
    IF retention_days <= 0 THEN
        RETURN QUERY SELECT 0, interval '0';
        RETURN;
    END IF;

    DELETE FROM traffic_flows_hourly
    WHERE time < NOW() - make_interval(days => retention_days);

    GET DIAGNOSTICS deleted = ROW_COUNT;
    RETURN QUERY SELECT deleted, clock_timestamp() - start_ts;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_posture_report_history()
 RETURNS TABLE(rows_deleted integer, time_taken interval)
 LANGUAGE plpgsql
AS $function$
DECLARE
    start_ts TIMESTAMPTZ := clock_timestamp();
    deleted INT := 0;
    retention_days INT;
BEGIN
    SELECT COALESCE(t.hourly_retention_days, c.hourly_retention_days, 90)
    INTO retention_days
    FROM data_retention_config c
    LEFT JOIN data_retention_table_config t ON t.table_name = 'posture_report_history'
    WHERE c.enabled = true ORDER BY c.created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN retention_days := 90; END IF;

    -- 0 means keep forever: there is nothing to delete.
    IF retention_days <= 0 THEN
        RETURN QUERY SELECT 0, interval '0';
        RETURN;
    END IF;

    DELETE FROM posture_report_history
    WHERE time < NOW() - make_interval(days => retention_days);

    GET DIAGNOSTICS deleted = ROW_COUNT;
    RETURN QUERY SELECT deleted, clock_timestamp() - start_ts;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_fragmentation_hourly()
 RETURNS TABLE(rows_deleted integer, time_taken interval)
 LANGUAGE plpgsql
AS $function$
DECLARE
    start_ts TIMESTAMPTZ := clock_timestamp();
    deleted INT := 0;
    retention_days INT;
BEGIN
    SELECT COALESCE(c.hourly_retention_days, 365)
    INTO retention_days
    FROM data_retention_config c WHERE c.enabled = true ORDER BY c.created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN retention_days := 365; END IF;

    -- 0 means keep forever: there is nothing to delete.
    IF retention_days <= 0 THEN
        RETURN QUERY SELECT 0, interval '0';
        RETURN;
    END IF;

    DELETE FROM fragmentation_metrics_hourly
    WHERE time < NOW() - make_interval(days => retention_days);
    GET DIAGNOSTICS deleted = ROW_COUNT;
    RETURN QUERY SELECT deleted, clock_timestamp() - start_ts;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_security_metrics_common_daily()
 RETURNS TABLE(rows_deleted integer, time_taken interval)
 LANGUAGE plpgsql
AS $function$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    SELECT daily_retention_days, COALESCE(dry_run, false)
    INTO retention_days, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 365;
        is_dry_run := false;
    END IF;

    -- 0 means keep forever: there is nothing to delete.
    IF retention_days <= 0 THEN
        RETURN QUERY SELECT 0, interval '0';
        RETURN;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format('SELECT COUNT(*) FROM security_metrics_common_daily WHERE time < NOW() - INTERVAL ''%s days''', retention_days)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM security_metrics_common_daily WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_security_metrics_source_specific_daily()
 RETURNS TABLE(rows_deleted integer, time_taken interval)
 LANGUAGE plpgsql
AS $function$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    retention_days INTEGER;
    is_dry_run BOOLEAN;
BEGIN
    SELECT daily_retention_days, COALESCE(dry_run, false)
    INTO retention_days, is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN
        retention_days := 365;
        is_dry_run := false;
    END IF;

    -- 0 means keep forever: there is nothing to delete.
    IF retention_days <= 0 THEN
        RETURN QUERY SELECT 0, interval '0';
        RETURN;
    END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format('SELECT COUNT(*) FROM security_metrics_source_specific_daily WHERE time < NOW() - INTERVAL ''%s days''', retention_days)
        INTO rows_removed;
    ELSE
        EXECUTE format('DELETE FROM security_metrics_source_specific_daily WHERE time < NOW() - INTERVAL ''%s days''', retention_days);
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$function$;

UPDATE data_retention_config
SET daily_retention_days = CASE preset
        WHEN 'minimal_storage' THEN 365
        WHEN 'balanced' THEN 730
        WHEN 'compliance_365' THEN 730
        WHEN 'extended_730' THEN 1825
    END
WHERE enabled = true
  AND preset IN ('minimal_storage', 'balanced', 'compliance_365', 'extended_730')
  AND COALESCE(daily_retention_days, 0) = 0;

UPDATE data_retention_config
SET hourly_retention_days = CASE preset
        WHEN 'minimal_storage' THEN 30
        WHEN 'balanced' THEN 90
    END
WHERE enabled = true
  AND preset IN ('minimal_storage', 'balanced')
  AND hourly_retention_days = 0;
