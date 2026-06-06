-- 005_tv_device_enrollment.down.sql
-- Reverses 005_tv_device_enrollment.up.sql.

BEGIN;

DROP INDEX IF EXISTS idx_tv_device_codes_expires_at;
DROP INDEX IF EXISTS idx_tv_device_codes_user_code_live;
DROP TABLE IF EXISTS tv_device_codes;

COMMIT;
