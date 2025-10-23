-- Migration: Add route discovery tracking to networks table
-- Purpose: Track which networks were auto-discovered from agents vs manually created
-- Date: 2025-01-23

-- Add discovered_by_agent column to networks table
ALTER TABLE networks
ADD COLUMN discovered_by_agent VARCHAR(255);

-- Add index for faster queries by discovering agent
CREATE INDEX idx_networks_discovered_by_agent ON networks(discovered_by_agent)
WHERE discovered_by_agent IS NOT NULL;

-- Add comment
COMMENT ON COLUMN networks.discovered_by_agent IS 'Agent ID that discovered this network (NULL if manually created)';

-- Update existing rows (all manually created before this migration)
UPDATE networks SET discovered_by_agent = NULL;

COMMIT;
