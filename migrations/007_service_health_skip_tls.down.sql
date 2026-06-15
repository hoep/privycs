-- 007_service_health_skip_tls.down.sql
--
-- Revert per-service "Skip TLS verification" health-check toggle.

BEGIN;

ALTER TABLE services
    DROP COLUMN IF EXISTS health_check_skip_tls;

COMMIT;
