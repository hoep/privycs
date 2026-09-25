-- data_retention_policies becomes the authority for how long data is kept.
--
-- The database held two retention systems that disagreed, and only one of them was
-- read. data_retention_config carries one global row per tier (raw 24 hours, 1min
-- 14 days, 5min 90 days, hourly 730 days, non-aggregated 730 days), and every
-- cleanup function read it. data_retention_policies carries one row per table with
-- its own number, 46 of them, all marked enabled -- and nothing read most of them.
--
-- That is why suricata_alerts held 344 days of data while its policy row said 90:
-- cleanup_suricata_alerts took non_aggregated_retention_days, which is 730.
--
-- Eight functions already read the policy table -- cleanup_agent_logs, the five
-- crowdsec_metrics tiers, cleanup_old_security_metrics and
-- cleanup_service_health_history. This migration finishes the job for the other
-- twenty-six, using the same lookup they use, behind one helper so the pattern
-- exists once rather than twenty-six times.
--
-- Precedence after this: the table's own policy row if one exists and is enabled,
-- otherwise the tier default from data_retention_config, which keeps behaviour
-- identical for any table with no policy row.
--
-- POLICY VALUES WERE ALIGNED, AND THAT MATTERS
-- --------------------------------------------
-- Taken literally, the switch would have grown the database rather than shrunk it.
-- The policy rows for the raw and 1min tiers were LONGER than what has actually
-- been in force: raw 7 days against 24 hours, 1min 30 days against 14. Measured on
-- the live database, peer_traffic_metrics alone writes 3.3 GB a day, so 7-day raw
-- retention across the raw tier meant roughly 43 GB where 12 GB sits today -- an
-- increase of about 31 GB on a disk with 46 GB free.
--
-- Those rows had never been load-bearing, so their numbers had never been
-- reviewed. This migration sets them to the values that have actually been in
-- force, which makes the switch behaviour-neutral for those tiers and makes the
-- policy table finally truthful about what the system does. suricata_alerts keeps
-- its 90 days, which is the one change that was wanted: 2464177 of 10374164 rows,
-- about 4.3 GB.
--
-- Raising raw retention to 7 days is now a single UPDATE on this table. It costs
-- about 31 GB.

-- ---------------------------------------------------------------------------
-- 1. One lookup, in one place
-- ---------------------------------------------------------------------------

CREATE OR REPLACE FUNCTION public.resolve_retention_days(
    p_table text,
    p_fallback_days integer
) RETURNS integer
LANGUAGE sql STABLE AS $function$
    SELECT COALESCE(
        (SELECT drp.retention_days
           FROM data_retention_policies drp
          WHERE drp.table_name = p_table
            AND drp.enabled = true
          ORDER BY drp.updated_at DESC NULLS LAST, drp.id DESC
          LIMIT 1),
        p_fallback_days
    );
$function$;

COMMENT ON FUNCTION public.resolve_retention_days(text, integer) IS
'Retention in days for one table: its data_retention_policies row when enabled, else the caller''s tier default from data_retention_config.';

-- ---------------------------------------------------------------------------
-- 2. The twenty-six functions that still read the global config directly
-- ---------------------------------------------------------------------------

CREATE OR REPLACE FUNCTION public.cleanup_agent_health_status()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT non_aggregated_retention_days, COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('agent_health_status', COALESCE(v_fallback_days, 730));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM agent_health_status
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM agent_health_status
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_crowdsec_decisions()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT non_aggregated_retention_days, COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('crowdsec_decisions', COALESCE(v_fallback_days, 730));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM crowdsec_decisions
        WHERE "created_at" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM crowdsec_decisions
        WHERE "created_at" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_fragmentation_1min()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT one_min_retention_days, COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('fragmentation_metrics_1min', COALESCE(v_fallback_days, 14));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM fragmentation_metrics_1min
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM fragmentation_metrics_1min
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_fragmentation_raw()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT GREATEST(1, raw_retention_hours / 24), COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('fragmentation_metrics_timeseries', COALESCE(v_fallback_days, 1));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM fragmentation_metrics_timeseries
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM fragmentation_metrics_timeseries
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_ipsec_connection_events()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT non_aggregated_retention_days, COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('ipsec_connection_events', COALESCE(v_fallback_days, 730));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM ipsec_connection_events
        WHERE "created_at" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM ipsec_connection_events
        WHERE "created_at" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_ipsec_interface_metrics_timeseries()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT GREATEST(1, raw_retention_hours / 24), COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('ipsec_interface_metrics_timeseries', COALESCE(v_fallback_days, 1));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM ipsec_interface_metrics_timeseries
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM ipsec_interface_metrics_timeseries
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_network_1min()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT one_min_retention_days, COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('network_metrics_1min', COALESCE(v_fallback_days, 14));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM network_metrics_1min
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM network_metrics_1min
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_network_raw()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT GREATEST(1, raw_retention_hours / 24), COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('network_metrics_timeseries', COALESCE(v_fallback_days, 1));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM network_metrics_timeseries
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM network_metrics_timeseries
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_openvpn_client_events()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT non_aggregated_retention_days, COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('openvpn_client_events', COALESCE(v_fallback_days, 730));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM openvpn_client_events
        WHERE "created_at" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM openvpn_client_events
        WHERE "created_at" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_openvpn_interface_metrics_timeseries()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT GREATEST(1, raw_retention_hours / 24), COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('openvpn_interface_metrics_timeseries', COALESCE(v_fallback_days, 1));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM openvpn_interface_metrics_timeseries
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM openvpn_interface_metrics_timeseries
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_peer_traffic_1min()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT one_min_retention_days, COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('peer_traffic_metrics_1min', COALESCE(v_fallback_days, 14));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM peer_traffic_metrics_1min
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM peer_traffic_metrics_1min
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_peer_traffic_raw()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT GREATEST(1, raw_retention_hours / 24), COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('peer_traffic_metrics', COALESCE(v_fallback_days, 1));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM peer_traffic_metrics
        WHERE "timestamp" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM peer_traffic_metrics
        WHERE "timestamp" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_security_metrics_common_1min()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT one_min_retention_days, COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('security_metrics_common_1min', COALESCE(v_fallback_days, 14));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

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

CREATE OR REPLACE FUNCTION public.cleanup_security_metrics_source_specific_1min()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT one_min_retention_days, COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('security_metrics_source_specific_1min', COALESCE(v_fallback_days, 14));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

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

CREATE OR REPLACE FUNCTION public.cleanup_server_metrics_1min()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT one_min_retention_days, COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('server_metrics_1min', COALESCE(v_fallback_days, 14));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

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

CREATE OR REPLACE FUNCTION public.cleanup_site_gateway_latency_1min()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT one_min_retention_days, COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('site_gateway_latency_1min', COALESCE(v_fallback_days, 14));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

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

CREATE OR REPLACE FUNCTION public.cleanup_site_gateway_latency_raw()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT GREATEST(1, raw_retention_hours / 24), COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('site_gateway_latency', COALESCE(v_fallback_days, 1));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM site_gateway_latency
        WHERE "timestamp" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM site_gateway_latency
        WHERE "timestamp" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_suricata_alerts()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT non_aggregated_retention_days, COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('suricata_alerts', COALESCE(v_fallback_days, 730));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM suricata_alerts
        WHERE "timestamp" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM suricata_alerts
        WHERE "timestamp" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_suricata_auto_bans()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT non_aggregated_retention_days, COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('suricata_auto_bans', COALESCE(v_fallback_days, 730));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM suricata_auto_bans
        WHERE "ban_timestamp" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM suricata_auto_bans
        WHERE "ban_timestamp" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_system_1min()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT one_min_retention_days, COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('system_metrics_1min', COALESCE(v_fallback_days, 14));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM system_metrics_1min
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM system_metrics_1min
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_system_raw()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT GREATEST(1, raw_retention_hours / 24), COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('system_metrics_timeseries', COALESCE(v_fallback_days, 1));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM system_metrics_timeseries
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM system_metrics_timeseries
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_traffic_flows_1min()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT one_min_retention_days, COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('traffic_flows_1min', COALESCE(v_fallback_days, 14));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM traffic_flows_1min
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM traffic_flows_1min
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_traffic_flows_raw()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT GREATEST(1, raw_retention_hours / 24), COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('traffic_flows_timeseries', COALESCE(v_fallback_days, 1));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM traffic_flows_timeseries
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM traffic_flows_timeseries
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_wireguard_1min()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT one_min_retention_days, COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('wireguard_metrics_1min', COALESCE(v_fallback_days, 14));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM wireguard_metrics_1min
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM wireguard_metrics_1min
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_wireguard_peer_events()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT non_aggregated_retention_days, COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('wireguard_peer_events', COALESCE(v_fallback_days, 730));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM wireguard_peer_events
        WHERE "created_at" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM wireguard_peer_events
        WHERE "created_at" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_wireguard_raw()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_rows_deleted INTEGER := 0;
    v_retention_days INTEGER;
    v_fallback_days INTEGER;
    v_dry_run BOOLEAN;
BEGIN
    SELECT GREATEST(1, raw_retention_hours / 24), COALESCE(dry_run, false)
    INTO v_fallback_days, v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    v_retention_days := resolve_retention_days('wireguard_metrics_timeseries', COALESCE(v_fallback_days, 1));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM wireguard_metrics_timeseries
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM wireguard_metrics_timeseries
        WHERE "time" < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

-- ---------------------------------------------------------------------------
-- 3. Align the policy rows that were never load-bearing
-- ---------------------------------------------------------------------------
--
-- These rows now govern, so their numbers have to be the ones the operator
-- actually runs on rather than values nobody had reason to review. Only rows that
-- would have LENGTHENED retention are touched; anything shorter than what was in
-- force is left alone, which is how suricata_alerts keeps its 90 days.
--
-- raw tier: 24 hours has been in force. 7 days across this tier was about +31 GB.
UPDATE data_retention_policies
SET retention_days = 1,
    description = COALESCE(description || ' | ', '') ||
        'aligned to the 24h raw retention actually in force when data_retention_policies became authoritative',
    updated_at = NOW()
WHERE enabled = true
  AND aggregation_tier = 'raw'
  AND retention_days > 1
  AND table_name IN (
    'network_metrics_timeseries', 'openvpn_interface_metrics_timeseries',
    'openvpn_traffic_timeseries', 'peer_metrics_timeseries', 'peer_traffic_metrics',
    'security_metrics_common', 'security_metrics_source_specific',
    'server_metrics_timeseries', 'site_gateway_latency', 'system_metrics_timeseries',
    'wireguard_metrics_timeseries'
  );

-- 1min tier: 14 days has been in force.
UPDATE data_retention_policies
SET retention_days = 14,
    description = COALESCE(description || ' | ', '') ||
        'aligned to the 14d 1min retention actually in force when data_retention_policies became authoritative',
    updated_at = NOW()
WHERE enabled = true
  AND aggregation_tier = '1min'
  AND retention_days > 14;
