-- Make the alert statistics count, and make auto-resolution exist.
--
-- Reported by the operator: /alerts/active returned 9729 alerts in 4.3 MB, all with
-- resolved false and reaching back to October 2025, while /alerts/statistics reported
-- 0 active alerts from the same table. Two separate causes, both of them absent
-- implementation rather than broken logic.
--
-- 1. alert_statistics was a stub. Its entire definition was
--
--        SELECT 0 AS last_24h, 0 AS last_hour, 0 AS active_critical,
--               0 AS active_warning, 0 AS resolved_24h, 0 AS total_alerts,
--               0 AS active_alerts;
--
--    -- seven hardcoded zeros. It never read system_alerts_history, so
--    /alerts/statistics has always reported "nothing is wrong" regardless of the
--    contents of the table. That is the more dangerous of the two: an endpoint that
--    errors gets noticed, one that confidently answers zero does not.
--
-- 2. auto_resolve_old_alerts() did not exist at all. AlertsRepository calls
--    SELECT auto_resolve_old_alerts() and POST /api/v1/alerts/auto-resolve is routed
--    to it, so that endpoint failed with "function does not exist" -- and nothing
--    else resolved anything, which is why alerts from October 2025 were still open.
--    Nothing calls it on a schedule either; the cleanup worker is wired to it in the
--    same commit.
--
-- The resolution rule follows the contract the Go comment already stated: alerts
-- older than 24 hours are closed, except critical ones, which stay open until a
-- person deals with them. Rows are marked, not deleted, so the history stays intact
-- and GetAlertHistory keeps showing them.

-- ---------------------------------------------------------------------------
-- 1. Statistics that count
-- ---------------------------------------------------------------------------

CREATE OR REPLACE VIEW alert_statistics AS
SELECT
    count(*) FILTER (WHERE created_at > NOW() - INTERVAL '24 hours')::integer
        AS last_24h,
    count(*) FILTER (WHERE created_at > NOW() - INTERVAL '1 hour')::integer
        AS last_hour,
    count(*) FILTER (WHERE resolved = FALSE AND severity = 'critical')::integer
        AS active_critical,
    count(*) FILTER (WHERE resolved = FALSE AND severity = 'warning')::integer
        AS active_warning,
    count(*) FILTER (WHERE resolved = TRUE
                       AND resolved_at > NOW() - INTERVAL '24 hours')::integer
        AS resolved_24h,
    count(*)::integer AS total_alerts,
    count(*) FILTER (WHERE resolved = FALSE)::integer AS active_alerts
FROM system_alerts_history;

COMMENT ON VIEW alert_statistics IS
'Counts over system_alerts_history for /api/v1/alerts/statistics. Replaced a stub that returned seven hardcoded zeros and therefore always reported no active alerts.';

-- ---------------------------------------------------------------------------
-- 2. Auto-resolution that exists
-- ---------------------------------------------------------------------------

CREATE OR REPLACE FUNCTION public.auto_resolve_old_alerts()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_resolved INTEGER := 0;
    v_dry_run BOOLEAN;
BEGIN
    v_start_time := clock_timestamp();

    -- Honours the same dry_run switch as every other cleanup function, so a dry run
    -- of the worker does not silently close alerts.
    SELECT COALESCE(dry_run, false) INTO v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF v_dry_run IS NULL THEN
        v_dry_run := true;
    END IF;

    IF v_dry_run THEN
        SELECT count(*) INTO v_resolved
        FROM system_alerts_history
        WHERE resolved = FALSE
          AND severity <> 'critical'
          AND created_at < NOW() - INTERVAL '24 hours';
    ELSE
        -- resolution_method records who closed it, which is what distinguishes these
        -- from an operator acknowledging an alert by hand.
        UPDATE system_alerts_history
        SET resolved = TRUE,
            resolved_at = NOW(),
            resolution_method = 'auto_resolved_after_24h'
        WHERE resolved = FALSE
          AND severity <> 'critical'
          AND created_at < NOW() - INTERVAL '24 hours';
        GET DIAGNOSTICS v_resolved = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT v_resolved, clock_timestamp() - v_start_time;
END;
$function$;

COMMENT ON FUNCTION public.auto_resolve_old_alerts() IS
'Closes non-critical alerts older than 24 hours. Critical alerts stay open for a person. Returns the number closed so the cleanup worker can report it.';
