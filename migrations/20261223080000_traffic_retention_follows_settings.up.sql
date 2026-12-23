-- The cleanup of OpenVPN and IPSec traffic data ignored the retention settings:
-- it always deleted after 24 hours, 7, 30 and 90 days. The functions now read
-- the settings exactly like their WireGuard counterparts:
--   * raw and 1-minute data: the per-table policy in data_retention_policies,
--     else the general setting
--   * 5-minute and hourly data: the general setting
--   * 0 days means keep forever, and dry_run only counts
--
-- The OpenVPN functions also change their result from a plain integer to
-- (rows_deleted, time_taken) like all others. CREATE OR REPLACE cannot change a
-- result type or drop an argument, hence the DROP.

DROP FUNCTION IF EXISTS public.cleanup_openvpn_traffic_timeseries(integer);
DROP FUNCTION IF EXISTS public.cleanup_openvpn_traffic_1min(integer);
DROP FUNCTION IF EXISTS public.cleanup_openvpn_traffic_5min(integer);
DROP FUNCTION IF EXISTS public.cleanup_openvpn_traffic_hourly(integer);
DROP FUNCTION IF EXISTS public.cleanup_ipsec_traffic_timeseries();
DROP FUNCTION IF EXISTS public.cleanup_ipsec_traffic_1min();
DROP FUNCTION IF EXISTS public.cleanup_ipsec_traffic_5min();
DROP FUNCTION IF EXISTS public.cleanup_ipsec_traffic_hourly();

CREATE FUNCTION public.cleanup_openvpn_traffic_timeseries()
 RETURNS TABLE(rows_deleted integer, time_taken interval)
 LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMPTZ := clock_timestamp();
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT GREATEST(1, raw_retention_hours / 24), COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM public.data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('openvpn_traffic_timeseries', COALESCE(v_fallback_days, 1));

    -- 0 means keep forever.
    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM public.openvpn_traffic_timeseries
        WHERE "time" < NOW() - make_interval(days => v_retention_days);
    ELSE
        DELETE FROM public.openvpn_traffic_timeseries
        WHERE "time" < NOW() - make_interval(days => v_retention_days);
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE FUNCTION public.cleanup_openvpn_traffic_1min()
 RETURNS TABLE(rows_deleted integer, time_taken interval)
 LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMPTZ := clock_timestamp();
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT one_min_retention_days, COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM public.data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('openvpn_traffic_metrics_1min', COALESCE(v_fallback_days, 14));

    -- 0 means keep forever.
    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM public.openvpn_traffic_metrics_1min
        WHERE "time" < NOW() - make_interval(days => v_retention_days);
    ELSE
        DELETE FROM public.openvpn_traffic_metrics_1min
        WHERE "time" < NOW() - make_interval(days => v_retention_days);
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE FUNCTION public.cleanup_openvpn_traffic_5min()
 RETURNS TABLE(rows_deleted integer, time_taken interval)
 LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMPTZ := clock_timestamp();
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT five_min_retention_days, COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM public.data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := COALESCE(v_fallback_days, 90);

    -- 0 means keep forever.
    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM public.openvpn_traffic_metrics_5min
        WHERE "time" < NOW() - make_interval(days => v_retention_days);
    ELSE
        DELETE FROM public.openvpn_traffic_metrics_5min
        WHERE "time" < NOW() - make_interval(days => v_retention_days);
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE FUNCTION public.cleanup_openvpn_traffic_hourly()
 RETURNS TABLE(rows_deleted integer, time_taken interval)
 LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMPTZ := clock_timestamp();
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT hourly_retention_days, COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM public.data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := COALESCE(v_fallback_days, 365);

    -- 0 means keep forever.
    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM public.openvpn_traffic_metrics_hourly
        WHERE "time" < NOW() - make_interval(days => v_retention_days);
    ELSE
        DELETE FROM public.openvpn_traffic_metrics_hourly
        WHERE "time" < NOW() - make_interval(days => v_retention_days);
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE FUNCTION public.cleanup_ipsec_traffic_timeseries()
 RETURNS TABLE(rows_deleted integer, time_taken interval)
 LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMPTZ := clock_timestamp();
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT GREATEST(1, raw_retention_hours / 24), COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM public.data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('ipsec_traffic_timeseries', COALESCE(v_fallback_days, 1));

    -- 0 means keep forever.
    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM public.ipsec_traffic_timeseries
        WHERE "time" < NOW() - make_interval(days => v_retention_days);
    ELSE
        DELETE FROM public.ipsec_traffic_timeseries
        WHERE "time" < NOW() - make_interval(days => v_retention_days);
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE FUNCTION public.cleanup_ipsec_traffic_1min()
 RETURNS TABLE(rows_deleted integer, time_taken interval)
 LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMPTZ := clock_timestamp();
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT one_min_retention_days, COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM public.data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('ipsec_traffic_metrics_1min', COALESCE(v_fallback_days, 14));

    -- 0 means keep forever.
    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM public.ipsec_traffic_metrics_1min
        WHERE "time" < NOW() - make_interval(days => v_retention_days);
    ELSE
        DELETE FROM public.ipsec_traffic_metrics_1min
        WHERE "time" < NOW() - make_interval(days => v_retention_days);
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE FUNCTION public.cleanup_ipsec_traffic_5min()
 RETURNS TABLE(rows_deleted integer, time_taken interval)
 LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMPTZ := clock_timestamp();
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT five_min_retention_days, COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM public.data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := COALESCE(v_fallback_days, 90);

    -- 0 means keep forever.
    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM public.ipsec_traffic_metrics_5min
        WHERE "time" < NOW() - make_interval(days => v_retention_days);
    ELSE
        DELETE FROM public.ipsec_traffic_metrics_5min
        WHERE "time" < NOW() - make_interval(days => v_retention_days);
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE FUNCTION public.cleanup_ipsec_traffic_hourly()
 RETURNS TABLE(rows_deleted integer, time_taken interval)
 LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMPTZ := clock_timestamp();
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT hourly_retention_days, COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM public.data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := COALESCE(v_fallback_days, 365);

    -- 0 means keep forever.
    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM public.ipsec_traffic_metrics_hourly
        WHERE "time" < NOW() - make_interval(days => v_retention_days);
    ELSE
        DELETE FROM public.ipsec_traffic_metrics_hourly
        WHERE "time" < NOW() - make_interval(days => v_retention_days);
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;
