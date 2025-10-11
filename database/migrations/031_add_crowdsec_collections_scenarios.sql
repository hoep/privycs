-- Migration: Add Collections and Scenarios Counts to CrowdSec Metrics
-- Description: Adds collections_count and scenarios_count columns to track installed CrowdSec components
-- Created: 2025-10-11

-- Add collections_count column
ALTER TABLE crowdsec_metrics
ADD COLUMN IF NOT EXISTS collections_count INTEGER NOT NULL DEFAULT 0;

-- Add scenarios_count column
ALTER TABLE crowdsec_metrics
ADD COLUMN IF NOT EXISTS scenarios_count INTEGER NOT NULL DEFAULT 0;

-- Comments
COMMENT ON COLUMN crowdsec_metrics.collections_count IS 'Number of installed CrowdSec collections';
COMMENT ON COLUMN crowdsec_metrics.scenarios_count IS 'Number of installed CrowdSec scenarios';
