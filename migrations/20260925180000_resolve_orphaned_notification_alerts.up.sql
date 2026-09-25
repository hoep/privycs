-- Close the notification rows that could never be closed.
--
-- logNotificationEvent wrote every dispatched notification into
-- system_alerts_history with no alert_id and with resolved defaulting to false.
-- Both were defects, fixed in the same release:
--
--   * No alert_id meant the row had no identity. Acknowledge and resolve both key
--     on alert_id, so these rows could never be closed by any means the product
--     offers. Reading them failed outright as well -- SystemAlert.AlertID is a Go
--     string and scanning a NULL aborts the query -- so GetActiveAlerts returned
--     500 for months. Nothing noticed because no part of the interface calls it.
--
--   * resolved = false meant a dispatched notification was recorded as an OPEN
--     condition. Recovery notifications, which exist to report that a problem is
--     over, became permanently active alerts.
--
-- Measured before this ran: 17105 rows in the table, 7376 with no alert_id, 7303
-- of those still marked unresolved, the oldest from 2025-12-22.
--
-- These rows are closed here rather than deleted. They are a genuine record of
-- notifications that were sent, and GetAlertHistory does not filter on resolved, so
-- the history stays complete; only the active-alert list stops carrying them.
--
-- WHAT THIS TOUCHES, precisely: rows with no alert_id that are still unresolved.
-- A row without an identity cannot have been created by CreateAlert, which always
-- supplies one, so this cannot close a real alert. resolution_method records the
-- backfill so the down migration can reverse exactly these rows and no others.

UPDATE system_alerts_history
SET resolved = TRUE,
    resolved_at = COALESCE(resolved_at, created_at),
    resolution_method = 'backfill_20260925_orphaned_notification'
WHERE alert_id IS NULL
  AND resolved = FALSE;
