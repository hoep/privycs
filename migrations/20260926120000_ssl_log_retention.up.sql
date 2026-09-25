-- Retention for the SSL observability tables.
--
-- 20260926080000 created ssl_events, ssl_deployment_logs and ssl_health_metrics and
-- gave them no retention at all -- no policy row, no cleanup function. Thirty-five
-- write sites feed the first two and the hourly sweep feeds the third, so they grow
-- without bound. This closes that gap in the pattern every other table uses:
-- data_retention_policies decides (it became the authority in 20260925090000), and a
-- cleanup function reads it through resolve_retention_days.
--
-- The periods, and why:
--
--   ssl_events            365 days  Certificate lifecycle history. Let's Encrypt
--                                   renews roughly every 60 days, so a year keeps six
--                                   renewal cycles -- enough to see whether renewals
--                                   have been failing, which is the question this
--                                   history exists to answer.
--   ssl_deployment_logs    90 days  Step-by-step progress of individual operations.
--                                   Useful while diagnosing a recent failure, not
--                                   afterwards; the outcome is also in ssl_events.
--   ssl_health_metrics     30 days  A time series sampled hourly. The dashboard reads
--                                   at most the last day of it.
--
-- ON CONFLICT DO NOTHING: if an operator has already set a period for one of these
-- tables, it stands. The same values are the functions' fallbacks, so behaviour is the
-- same whether or not the policy rows exist.

INSERT INTO data_retention_policies (table_name, retention_days, aggregation_tier, enabled, description)
VALUES
    ('ssl_events',          365, 'raw', true,
     'Certificate lifecycle history; a year keeps about six renewal cycles'),
    ('ssl_deployment_logs',  90, 'raw', true,
     'Per-operation progress logs; outcomes are also kept in ssl_events'),
    ('ssl_health_metrics',   30, 'raw', true,
     'Hourly certificate health samples; the dashboard reads at most one day')
ON CONFLICT (table_name) DO NOTHING;

-- The three functions follow the shape of the other cleanup functions exactly:
-- dry_run from data_retention_config, retention through resolve_retention_days,
-- TABLE(rows_deleted, time_taken) so the worker reports them like the rest.

CREATE OR REPLACE FUNCTION public.cleanup_ssl_events()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time     TIMESTAMP;
    v_rows_deleted   INTEGER := 0;
    v_retention_days INTEGER;
    v_dry_run        BOOLEAN;
BEGIN
    v_start_time := clock_timestamp();

    SELECT COALESCE(dry_run, false) INTO v_dry_run
    FROM data_retention_config WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;
    IF v_dry_run IS NULL THEN
        v_dry_run := true;
    END IF;

    v_retention_days := resolve_retention_days('ssl_events', 365);
    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM ssl_events
        WHERE created_at < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM ssl_events
        WHERE created_at < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_ssl_deployment_logs()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time     TIMESTAMP;
    v_rows_deleted   INTEGER := 0;
    v_retention_days INTEGER;
    v_dry_run        BOOLEAN;
BEGIN
    v_start_time := clock_timestamp();

    SELECT COALESCE(dry_run, false) INTO v_dry_run
    FROM data_retention_config WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;
    IF v_dry_run IS NULL THEN
        v_dry_run := true;
    END IF;

    v_retention_days := resolve_retention_days('ssl_deployment_logs', 90);
    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM ssl_deployment_logs
        WHERE created_at < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM ssl_deployment_logs
        WHERE created_at < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_ssl_health_metrics()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time     TIMESTAMP;
    v_rows_deleted   INTEGER := 0;
    v_retention_days INTEGER;
    v_dry_run        BOOLEAN;
BEGIN
    v_start_time := clock_timestamp();

    SELECT COALESCE(dry_run, false) INTO v_dry_run
    FROM data_retention_config WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;
    IF v_dry_run IS NULL THEN
        v_dry_run := true;
    END IF;

    v_retention_days := resolve_retention_days('ssl_health_metrics', 30);
    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM ssl_health_metrics
        WHERE check_timestamp < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM ssl_health_metrics
        WHERE check_timestamp < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;
