-- Add ruleset_version column to suricata_status table
-- This column stores the version identifier of the installed ET Open ruleset
-- (typically a date like "2025-10-16" or version string from suricata-update cache)

ALTER TABLE suricata_status
ADD COLUMN IF NOT EXISTS ruleset_version VARCHAR(100) DEFAULT 'unknown';

-- Create index for efficient queries by ruleset version
CREATE INDEX IF NOT EXISTS idx_suricata_status_ruleset_version
ON suricata_status(ruleset_version, timestamp DESC);

-- Update existing records to have 'unknown' instead of NULL
UPDATE suricata_status
SET ruleset_version = 'unknown'
WHERE ruleset_version IS NULL;
