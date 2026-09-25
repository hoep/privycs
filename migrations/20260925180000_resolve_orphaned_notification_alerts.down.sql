-- Reopens exactly the rows the up migration closed.
--
-- resolution_method carries the marker the up migration wrote, so this reverses
-- those rows and nothing else -- not a real alert that was resolved since, and not a
-- notification row written after the code fix, which sets resolution_method to
-- 'notification_dispatched'.
--
-- Be aware of what this restores: rows with no alert_id marked unresolved, which
-- means an active-alert list carrying dispatched notifications that no operation can
-- ever close.

UPDATE system_alerts_history
SET resolved = FALSE,
    resolved_at = NULL,
    resolution_method = NULL
WHERE resolution_method = 'backfill_20260925_orphaned_notification';
