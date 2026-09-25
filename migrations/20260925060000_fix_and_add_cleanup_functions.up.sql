-- Cleanup functions: repair four that fail on every run, add six that never existed.
--
-- Found while tracing disk usage at 81 percent. Two distinct faults, both silent
-- in the sense that the data simply never aged out:
--
-- 1. The four site_gateway_latency tier functions read columns that do not exist
--    in data_retention_config -- aggregated_1min_retention_days and friends, where
--    the table has one_min_retention_days, five_min_retention_days,
--    hourly_retention_days and daily_retention_days. plpgsql resolves column names
--    at execution, so this was never a syntax error: every cleanup cycle logged
--    "column ... does not exist" and moved on. site_gateway_latency_1min held
--    1171152 of 1270357 rows past its 14-day retention.
--
--    Those four functions were wrong twice over: they also filtered on a column
--    named "bucket", which none of the four tables has -- the timestamp column is
--    "time". Fixing only the retention column would have swapped one
--    does-not-exist error for another, which is what a trial run inside a
--    transaction caught and reading the code did not.
--
-- 2. security_metrics_common, security_metrics_source_specific and server_metrics
--    have 1min and 5min rollups with no cleanup function at all. Their daily
--    variants have one; the tiers below it were never written. Together those six
--    tables held about 1.6 GB, almost all of it past retention.
--
-- All ten functions follow the existing sibling pattern exactly: retention and the
-- dry_run flag come from the newest enabled data_retention_config row, dry_run
-- counts instead of deleting, and the result is (rows_deleted, time_taken) so the
-- worker reports them like the rest.
--
-- NOTE on the daily tier: daily_retention_days is 0 in the live configuration. A
-- retention of zero days would delete the entire table, which is certainly not
-- what a zero means here, so the daily function treats zero and NULL alike as
-- "keep everything" and reports nothing deleted. The tier functions above it have
-- no such guard because their retentions are 14, 90 and 730.

-- ---------------------------------------------------------------------------
-- 1. Repair the site_gateway_latency tier functions
-- ---------------------------------------------------------------------------

CREATE OR REPLACE FUNCTION public.cleanup_site_gateway_latency_1min()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT one_min_retention_days, COALESCE(dry_run, false)
    INTO v_retention_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF v_retention_days IS NULL THEN
        v_retention_days := 14;
        v_dry_run := false;
    END IF;

    v_start_time := clock_timestamp();

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM site_gateway_latency_1min
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM site_gateway_latency_1min
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_site_gateway_latency_5min()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT five_min_retention_days, COALESCE(dry_run, false)
    INTO v_retention_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF v_retention_days IS NULL THEN
        v_retention_days := 90;
        v_dry_run := false;
    END IF;

    v_start_time := clock_timestamp();

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM site_gateway_latency_5min
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM site_gateway_latency_5min
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_site_gateway_latency_hourly()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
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

CREATE OR REPLACE FUNCTION public.cleanup_site_gateway_latency_daily()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    v_start_time := clock_timestamp();

    SELECT daily_retention_days, COALESCE(dry_run, false)
    INTO v_retention_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    -- Zero is the live value and cannot mean "delete everything": the daily tier
    -- is the longest-lived summary there is. Zero and NULL both mean keep.
    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM site_gateway_latency_daily
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM site_gateway_latency_daily
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

-- ---------------------------------------------------------------------------
-- 2. Add the six rollup tiers that had no cleanup function
-- ---------------------------------------------------------------------------
--
-- server_metrics_1min and _5min carry their timestamp in a column literally named
-- "timestamp", which is a reserved word and is quoted throughout.

CREATE OR REPLACE FUNCTION public.cleanup_security_metrics_common_1min()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT one_min_retention_days, COALESCE(dry_run, false)
    INTO v_retention_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF v_retention_days IS NULL THEN
        v_retention_days := 14;
        v_dry_run := false;
    END IF;

    v_start_time := clock_timestamp();

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM security_metrics_common_1min
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM security_metrics_common_1min
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_security_metrics_common_5min()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT five_min_retention_days, COALESCE(dry_run, false)
    INTO v_retention_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF v_retention_days IS NULL THEN
        v_retention_days := 90;
        v_dry_run := false;
    END IF;

    v_start_time := clock_timestamp();

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM security_metrics_common_5min
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM security_metrics_common_5min
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_security_metrics_source_specific_1min()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT one_min_retention_days, COALESCE(dry_run, false)
    INTO v_retention_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF v_retention_days IS NULL THEN
        v_retention_days := 14;
        v_dry_run := false;
    END IF;

    v_start_time := clock_timestamp();

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM security_metrics_source_specific_1min
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM security_metrics_source_specific_1min
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_security_metrics_source_specific_5min()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT five_min_retention_days, COALESCE(dry_run, false)
    INTO v_retention_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF v_retention_days IS NULL THEN
        v_retention_days := 90;
        v_dry_run := false;
    END IF;

    v_start_time := clock_timestamp();

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM security_metrics_source_specific_5min
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM security_metrics_source_specific_5min
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_server_metrics_1min()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT one_min_retention_days, COALESCE(dry_run, false)
    INTO v_retention_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF v_retention_days IS NULL THEN
        v_retention_days := 14;
        v_dry_run := false;
    END IF;

    v_start_time := clock_timestamp();

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM server_metrics_1min
        WHERE "timestamp" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM server_metrics_1min
        WHERE "timestamp" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_server_metrics_5min()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT five_min_retention_days, COALESCE(dry_run, false)
    INTO v_retention_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF v_retention_days IS NULL THEN
        v_retention_days := 90;
        v_dry_run := false;
    END IF;

    v_start_time := clock_timestamp();

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM server_metrics_5min
        WHERE "timestamp" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM server_metrics_5min
        WHERE "timestamp" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;
