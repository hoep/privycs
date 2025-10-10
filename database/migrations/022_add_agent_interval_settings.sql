-- Migration: Add agent-specific monitoring interval settings
-- Purpose: Allow per-agent configuration of metrics collection, monitoring, and reporting intervals
-- Date: 2025-10-09

-- Add interval columns to agent_configurations table
ALTER TABLE agent_configurations
ADD COLUMN IF NOT EXISTS metrics_collection_interval VARCHAR(20) DEFAULT '2s',
ADD COLUMN IF NOT EXISTS wireguard_monitor_interval VARCHAR(20) DEFAULT '2s',
ADD COLUMN IF NOT EXISTS crowdsec_report_interval VARCHAR(20) DEFAULT '5m',
ADD COLUMN IF NOT EXISTS firewall_drift_check_interval VARCHAR(20) DEFAULT '30s';

-- Add comments for documentation
COMMENT ON COLUMN agent_configurations.metrics_collection_interval IS 'Interval for collecting system metrics (CPU, RAM, disk). Default: 2s';
COMMENT ON COLUMN agent_configurations.wireguard_monitor_interval IS 'Interval for monitoring WireGuard configuration changes. Default: 2s';
COMMENT ON COLUMN agent_configurations.crowdsec_report_interval IS 'Interval for reporting CrowdSec alerts and decisions to gateway. Default: 5m';
COMMENT ON COLUMN agent_configurations.firewall_drift_check_interval IS 'Interval for checking firewall configuration drift. Default: 30s';

-- Update existing agents with default values from privycs.json
-- These defaults match the current hardcoded values
UPDATE agent_configurations
SET
    metrics_collection_interval = '2s',
    wireguard_monitor_interval = '2s',
    crowdsec_report_interval = '5m',
    firewall_drift_check_interval = '30s'
WHERE metrics_collection_interval IS NULL;

-- Create index for efficient querying by agent_id (already exists, but ensures it)
-- This is important for Gateway lookups when sending config to agents
CREATE INDEX IF NOT EXISTS idx_agent_configs_intervals
ON agent_configurations(agent_id, metrics_collection_interval, crowdsec_report_interval);
