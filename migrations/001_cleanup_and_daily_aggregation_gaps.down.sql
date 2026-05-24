-- 001_cleanup_and_daily_aggregation_gaps.down.sql
--
-- Reverses 001_cleanup_and_daily_aggregation_gaps.up.sql:
--   - Drops the 7 new functions (5x cleanup_crowdsec_metrics_*,
--     cleanup_service_health_history, aggregate_wireguard_hourly_to_daily).
--   - Removes the 3 new policy rows.
--
-- Idempotent (IF EXISTS / WHERE table_name IN). Does NOT delete any
-- timeseries / aggregated data.

BEGIN;

DROP FUNCTION IF EXISTS public.aggregate_crowdsec_metrics_hourly_to_daily();
DROP FUNCTION IF EXISTS public.aggregate_system_hourly_to_daily();
DROP FUNCTION IF EXISTS public.aggregate_wireguard_hourly_to_daily();
DROP FUNCTION IF EXISTS public.cleanup_service_health_history();
DROP FUNCTION IF EXISTS public.cleanup_crowdsec_metrics_daily();
DROP FUNCTION IF EXISTS public.cleanup_crowdsec_metrics_hourly();
DROP FUNCTION IF EXISTS public.cleanup_crowdsec_metrics_5min();
DROP FUNCTION IF EXISTS public.cleanup_crowdsec_metrics_1min();
DROP FUNCTION IF EXISTS public.cleanup_crowdsec_metrics_raw();

DELETE FROM data_retention_policies
WHERE table_name IN (
    'crowdsec_metrics_hourly',
    'crowdsec_metrics_daily',
    'service_health_history'
);

COMMIT;
