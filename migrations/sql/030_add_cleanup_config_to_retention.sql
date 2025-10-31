-- Migration 030: Add Cleanup Configuration to Data Retention Config
-- Purpose: Enable automatic cleanup worker with configurable interval
-- Compliance: CLAUDE.md - Zero Business Logic Removal
-- Created: 2025-10-31

-- Add cleanup fields to existing data_retention_config table
ALTER TABLE data_retention_config
ADD COLUMN IF NOT EXISTS cleanup_enabled BOOLEAN DEFAULT false,
ADD COLUMN IF NOT EXISTS cleanup_interval_hours INTEGER DEFAULT 6;

-- Add validation constraints
ALTER TABLE data_retention_config
ADD CONSTRAINT data_retention_config_cleanup_interval_check
CHECK (cleanup_interval_hours >= 1 AND cleanup_interval_hours <= 168);

-- Update existing records to have cleanup disabled by default
UPDATE data_retention_config
SET cleanup_enabled = false,
    cleanup_interval_hours = 6
WHERE cleanup_enabled IS NULL;

-- Add comment for documentation
COMMENT ON COLUMN data_retention_config.cleanup_enabled IS
'Enable automatic cleanup worker to delete old metrics based on retention periods';

COMMENT ON COLUMN data_retention_config.cleanup_interval_hours IS
'How often to run cleanup worker (1-168 hours, default 6)';

-- Grant permissions to privycs user
GRANT SELECT, UPDATE ON data_retention_config TO privycs;
