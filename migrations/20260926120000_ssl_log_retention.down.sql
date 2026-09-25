-- Removes retention for the SSL observability tables. They grow without bound again.
--
-- The policy rows are removed only if they still carry the values this migration
-- inserted, so a period an operator changed afterwards is not silently discarded.

DROP FUNCTION IF EXISTS public.cleanup_ssl_events();
DROP FUNCTION IF EXISTS public.cleanup_ssl_deployment_logs();
DROP FUNCTION IF EXISTS public.cleanup_ssl_health_metrics();

DELETE FROM data_retention_policies
WHERE (table_name = 'ssl_events'          AND retention_days = 365)
   OR (table_name = 'ssl_deployment_logs' AND retention_days = 90)
   OR (table_name = 'ssl_health_metrics'  AND retention_days = 30);
