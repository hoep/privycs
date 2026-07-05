-- Seed an ENABLED data-retention aggregation config on a FRESH install so the
-- dashboard metric rollups (network_metrics_1min/5min/hourly/daily, etc.)
-- populate out of the box.
--
-- The AggregationWorker reads data_retention_aggregation_config and stays idle
-- while no `enabled = true` row exists. Fresh installs had no such row, so the
-- rollup tables were never filled and the dashboard bandwidth chart stayed blank
-- even though raw metrics (network_metrics_timeseries) were being collected.
--
-- Fires ONLY when the table is completely empty, so existing installs -- including
-- ones where an operator deliberately toggled aggregation OFF under /maintenance
-- (which leaves a non-empty table with no enabled row) -- are left untouched.
INSERT INTO data_retention_aggregation_config
    (enabled, timeseries_1min_interval_minutes, one_min_5min_interval_minutes,
     five_min_hourly_interval_minutes, updated_by, change_reason)
SELECT true, 2, 5, 60, 'system',
       'default-enabled on fresh install (migration 20260705193744)'
WHERE NOT EXISTS (SELECT 1 FROM data_retention_aggregation_config);
