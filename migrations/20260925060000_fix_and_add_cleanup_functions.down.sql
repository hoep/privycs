-- Reverses the cleanup-function repair.
--
-- The six added functions are dropped. The four repaired ones are restored to the
-- broken form they had before -- referencing columns that do not exist in
-- data_retention_config -- because a down migration has to return the schema to
-- the state the previous version expects, not to a better one. They will resume
-- failing on every cleanup cycle, which is what they did before.

DROP FUNCTION IF EXISTS public.cleanup_security_metrics_common_1min();
DROP FUNCTION IF EXISTS public.cleanup_security_metrics_common_5min();
DROP FUNCTION IF EXISTS public.cleanup_security_metrics_source_specific_1min();
DROP FUNCTION IF EXISTS public.cleanup_security_metrics_source_specific_5min();
DROP FUNCTION IF EXISTS public.cleanup_server_metrics_1min();
DROP FUNCTION IF EXISTS public.cleanup_server_metrics_5min();

CREATE OR REPLACE FUNCTION public.cleanup_site_gateway_latency_1min()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT COALESCE(aggregated_1min_retention_days, 7), COALESCE(dry_run, false)
    INTO v_retention_days, v_dry_run
    FROM data_retention_config WHERE enabled = true LIMIT 1;
    IF v_retention_days IS NULL THEN
        v_retention_days := 7;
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
    SELECT COALESCE(aggregated_5min_retention_days, 30), COALESCE(dry_run, false)
    INTO v_retention_days, v_dry_run
    FROM data_retention_config WHERE enabled = true LIMIT 1;
    IF v_retention_days IS NULL THEN
        v_retention_days := 30;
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
    SELECT COALESCE(aggregated_hourly_retention_days, 90), COALESCE(dry_run, false)
    INTO v_retention_days, v_dry_run
    FROM data_retention_config WHERE enabled = true LIMIT 1;
    IF v_retention_days IS NULL THEN
        v_retention_days := 90;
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
    SELECT COALESCE(aggregated_daily_retention_days, 365), COALESCE(dry_run, false)
    INTO v_retention_days, v_dry_run
    FROM data_retention_config WHERE enabled = true LIMIT 1;
    IF v_retention_days IS NULL THEN
        v_retention_days := 365;
    END IF;
    v_start_time := clock_timestamp();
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
