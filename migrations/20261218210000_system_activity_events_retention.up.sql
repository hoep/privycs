-- system_activity_events had no retention: nothing ever deleted from it, it
-- grew since 2025-10 (about 4 million rows, 3 GB). It gets the same 90 days as
-- the security tables (owner decision 2026-12-18), through the usual
-- data_retention_policies row and a cleanup function the cleanup worker calls.
-- Rows are aged by event_timestamp (the event time; indexed).

INSERT INTO data_retention_policies (table_name, retention_days, aggregation_tier, enabled, description)
SELECT 'system_activity_events', 90, 'raw', true, 'System activity events (90 days)'
WHERE NOT EXISTS (SELECT 1 FROM data_retention_policies WHERE table_name = 'system_activity_events');

CREATE OR REPLACE FUNCTION public.cleanup_system_activity_events()
 RETURNS TABLE(rows_deleted integer, time_taken interval)
 LANGUAGE plpgsql
AS $function$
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

    v_retention_days := resolve_retention_days('system_activity_events', COALESCE(v_fallback_days, 730));

    v_start_time := clock_timestamp();

    IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
        RETURN QUERY SELECT 0, clock_timestamp() - v_start_time;
        RETURN;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_rows_deleted FROM system_activity_events
        WHERE event_timestamp < NOW() - (v_retention_days || ' days')::interval;
    ELSE
        DELETE FROM system_activity_events
        WHERE event_timestamp < NOW() - (v_retention_days || ' days')::interval;
        GET DIAGNOSTICS v_rows_deleted = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_rows_deleted, clock_timestamp() - v_start_time;
END;
$function$;
