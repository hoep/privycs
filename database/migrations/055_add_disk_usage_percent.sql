-- Add exact disk usage percentage column to system_metrics_timeseries
-- Previously only GB values were stored (numeric(10,2) = 2 decimal places),
-- causing the frontend to calculate an inaccurate percentage from rounded values.
-- The agent already sends the exact percentage from gopsutil diskInfo.UsedPercent.

ALTER TABLE system_metrics_timeseries
ADD COLUMN IF NOT EXISTS system_disk_usage_percent DECIMAL(5,2) DEFAULT 0;

COMMENT ON COLUMN system_metrics_timeseries.system_disk_usage_percent IS 'Root partition disk usage percentage (exact value from gopsutil)';
