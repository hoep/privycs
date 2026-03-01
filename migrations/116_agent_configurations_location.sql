-- Add location column to agent_configurations for multi-site tracking
ALTER TABLE agent_configurations ADD COLUMN IF NOT EXISTS location VARCHAR(255) DEFAULT '';
-- Add agent_version column if missing (used during enrollment)
ALTER TABLE agent_configurations ADD COLUMN IF NOT EXISTS agent_version VARCHAR(50) DEFAULT '';
