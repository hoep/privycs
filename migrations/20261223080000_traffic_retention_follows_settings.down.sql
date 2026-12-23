-- Restores the previous functions with their fixed retention periods.

DROP FUNCTION IF EXISTS public.cleanup_openvpn_traffic_timeseries();
DROP FUNCTION IF EXISTS public.cleanup_openvpn_traffic_1min();
DROP FUNCTION IF EXISTS public.cleanup_openvpn_traffic_5min();
DROP FUNCTION IF EXISTS public.cleanup_openvpn_traffic_hourly();
DROP FUNCTION IF EXISTS public.cleanup_ipsec_traffic_timeseries();
DROP FUNCTION IF EXISTS public.cleanup_ipsec_traffic_1min();
DROP FUNCTION IF EXISTS public.cleanup_ipsec_traffic_5min();
DROP FUNCTION IF EXISTS public.cleanup_ipsec_traffic_hourly();

CREATE FUNCTION public.cleanup_openvpn_traffic_timeseries(retention_hours integer DEFAULT 24)
 RETURNS integer
 LANGUAGE plpgsql
AS $function$
DECLARE
    v_deleted INTEGER;
BEGIN
    DELETE FROM openvpn_traffic_timeseries
    WHERE time < NOW() - (retention_hours || ' hours')::INTERVAL;
    GET DIAGNOSTICS v_deleted = ROW_COUNT;
    RETURN v_deleted;
END;
$function$;

CREATE FUNCTION public.cleanup_openvpn_traffic_1min(retention_days integer DEFAULT 7)
 RETURNS integer
 LANGUAGE plpgsql
AS $function$
DECLARE
    v_deleted INTEGER;
BEGIN
    DELETE FROM openvpn_traffic_metrics_1min
    WHERE time < NOW() - (retention_days || ' days')::INTERVAL;
    GET DIAGNOSTICS v_deleted = ROW_COUNT;
    RETURN v_deleted;
END;
$function$;

CREATE FUNCTION public.cleanup_openvpn_traffic_5min(retention_days integer DEFAULT 30)
 RETURNS integer
 LANGUAGE plpgsql
AS $function$
DECLARE
    v_deleted INTEGER;
BEGIN
    DELETE FROM openvpn_traffic_metrics_5min
    WHERE time < NOW() - (retention_days || ' days')::INTERVAL;
    GET DIAGNOSTICS v_deleted = ROW_COUNT;
    RETURN v_deleted;
END;
$function$;

CREATE FUNCTION public.cleanup_openvpn_traffic_hourly(retention_days integer DEFAULT 90)
 RETURNS integer
 LANGUAGE plpgsql
AS $function$
DECLARE
    v_deleted INTEGER;
BEGIN
    DELETE FROM openvpn_traffic_metrics_hourly
    WHERE time < NOW() - (retention_days || ' days')::INTERVAL;
    GET DIAGNOSTICS v_deleted = ROW_COUNT;
    RETURN v_deleted;
END;
$function$;

CREATE FUNCTION public.cleanup_ipsec_traffic_timeseries()
 RETURNS TABLE(rows_deleted integer, time_taken interval)
 LANGUAGE plpgsql
AS $function$
DECLARE
    v_start TIMESTAMPTZ := clock_timestamp();
    v_deleted INTEGER;
BEGIN
    DELETE FROM ipsec_traffic_timeseries
    WHERE time < NOW() - INTERVAL '24 hours';
    GET DIAGNOSTICS v_deleted = ROW_COUNT;
    RETURN QUERY SELECT v_deleted, clock_timestamp() - v_start;
END;
$function$;

CREATE FUNCTION public.cleanup_ipsec_traffic_1min()
 RETURNS TABLE(rows_deleted integer, time_taken interval)
 LANGUAGE plpgsql
AS $function$
DECLARE
    v_start TIMESTAMPTZ := clock_timestamp();
    v_deleted INTEGER;
BEGIN
    DELETE FROM ipsec_traffic_metrics_1min
    WHERE time < NOW() - INTERVAL '7 days';
    GET DIAGNOSTICS v_deleted = ROW_COUNT;
    RETURN QUERY SELECT v_deleted, clock_timestamp() - v_start;
END;
$function$;

CREATE FUNCTION public.cleanup_ipsec_traffic_5min()
 RETURNS TABLE(rows_deleted integer, time_taken interval)
 LANGUAGE plpgsql
AS $function$
DECLARE
    v_start TIMESTAMPTZ := clock_timestamp();
    v_deleted INTEGER;
BEGIN
    DELETE FROM ipsec_traffic_metrics_5min
    WHERE time < NOW() - INTERVAL '30 days';
    GET DIAGNOSTICS v_deleted = ROW_COUNT;
    RETURN QUERY SELECT v_deleted, clock_timestamp() - v_start;
END;
$function$;

CREATE FUNCTION public.cleanup_ipsec_traffic_hourly()
 RETURNS TABLE(rows_deleted integer, time_taken interval)
 LANGUAGE plpgsql
AS $function$
DECLARE
    v_start TIMESTAMPTZ := clock_timestamp();
    v_deleted INTEGER;
BEGIN
    DELETE FROM ipsec_traffic_metrics_hourly
    WHERE time < NOW() - INTERVAL '90 days';
    GET DIAGNOSTICS v_deleted = ROW_COUNT;
    RETURN QUERY SELECT v_deleted, clock_timestamp() - v_start;
END;
$function$;
