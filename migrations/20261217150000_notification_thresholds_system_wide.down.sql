-- Back to per-user thresholds only. The system row is removed; the checks
-- of the earlier version read the oldest admin's row again.
DELETE FROM notification_thresholds WHERE user_id IS NULL;
DROP INDEX IF EXISTS idx_notification_thresholds_system;
ALTER TABLE notification_thresholds ALTER COLUMN user_id SET NOT NULL;
