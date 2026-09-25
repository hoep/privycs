-- Removes the SSL observability schema.
--
-- The code that reads and writes these objects stays in place, so afterwards the
-- certificate health dashboard, per-domain health metrics and service status answer
-- 500 again, and the thirty-five event and deployment-log write sites resume
-- discarding their data -- they use `_, _ = ExecContext(...)`, so the failure is
-- silent.
--
-- Dropped in dependency order: ssl_service_deployments references ssl_certificates,
-- and the view reads both.

DROP VIEW IF EXISTS ssl_dashboard;
DROP TABLE IF EXISTS ssl_service_deployments;
DROP TABLE IF EXISTS ssl_health_metrics;
DROP TABLE IF EXISTS ssl_deployment_logs;
DROP TABLE IF EXISTS ssl_events;
DROP TABLE IF EXISTS ssl_certificates;
