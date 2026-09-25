-- Restores the stub statistics view and removes auto-resolution.
--
-- A down migration returns the schema to what the previous version expects, not to
-- something better. Be aware of what that means here: alert_statistics goes back to
-- reporting seven hardcoded zeros, so /alerts/statistics will again claim there are
-- no active alerts however many there are, and nothing will resolve an alert, so the
-- active list grows without bound.
--
-- Alerts closed by auto_resolve_old_alerts() are NOT reopened. They carry
-- resolution_method 'auto_resolved_after_24h' if you want to find or reverse them,
-- but reopening them wholesale would restore a list of year-old alerts that the
-- previous version had no way to close.

DROP FUNCTION IF EXISTS public.auto_resolve_old_alerts();

CREATE OR REPLACE VIEW alert_statistics AS
SELECT 0 AS last_24h,
       0 AS last_hour,
       0 AS active_critical,
       0 AS active_warning,
       0 AS resolved_24h,
       0 AS total_alerts,
       0 AS active_alerts;
