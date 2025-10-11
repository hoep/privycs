-- Migration: Add Collections and Scenarios Lists to CrowdSec Metrics
-- Description: Adds JSONB columns to store full lists of collections and scenarios
-- Created: 2025-10-11

-- Add collections_list column (JSONB array of collection objects)
ALTER TABLE crowdsec_metrics
ADD COLUMN IF NOT EXISTS collections_list JSONB DEFAULT '[]'::jsonb;

-- Add scenarios_list column (JSONB array of scenario objects)
ALTER TABLE crowdsec_metrics
ADD COLUMN IF NOT EXISTS scenarios_list JSONB DEFAULT '[]'::jsonb;

-- Comments
COMMENT ON COLUMN crowdsec_metrics.collections_list IS 'Full list of installed CrowdSec collections with metadata';
COMMENT ON COLUMN crowdsec_metrics.scenarios_list IS 'Full list of installed CrowdSec scenarios with metadata';

-- Create indexes for efficient JSONB queries
CREATE INDEX IF NOT EXISTS idx_crowdsec_metrics_collections_list
    ON crowdsec_metrics USING GIN (collections_list);

CREATE INDEX IF NOT EXISTS idx_crowdsec_metrics_scenarios_list
    ON crowdsec_metrics USING GIN (scenarios_list);
