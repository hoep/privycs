-- Migration 019: Agent Public Endpoint Configuration
-- Description: Adds IPv4, IPv6 and FQDN endpoint fields for agent WireGuard configuration
-- Version: 0.6.2.1
-- Date: 2025-10-03

-- ============================================================================
-- EXTEND AGENT CONFIGURATION WITH PUBLIC ENDPOINTS
-- ============================================================================

-- Add dedicated fields for IPv4, IPv6 and FQDN endpoints
ALTER TABLE agent_configurations
ADD COLUMN IF NOT EXISTS public_ipv4 VARCHAR(45),
ADD COLUMN IF NOT EXISTS public_ipv6 VARCHAR(45),
ADD COLUMN IF NOT EXISTS public_fqdn VARCHAR(255),
ADD COLUMN IF NOT EXISTS endpoint_preference VARCHAR(20) DEFAULT 'auto'; -- auto, ipv4, ipv6, fqdn

-- Create index for endpoint lookups
CREATE INDEX IF NOT EXISTS idx_agent_configs_endpoints ON agent_configurations(agent_id, public_ipv4, public_ipv6, public_fqdn);

-- Migrate existing agent_public_ip to public_ipv4 if it looks like IPv4
UPDATE agent_configurations
SET public_ipv4 = agent_public_ip
WHERE agent_public_ip IS NOT NULL
  AND agent_public_ip ~ '^[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}$';

-- Migrate existing agent_public_ip to public_ipv6 if it looks like IPv6
UPDATE agent_configurations
SET public_ipv6 = agent_public_ip
WHERE agent_public_ip IS NOT NULL
  AND agent_public_ip ~ ':';

COMMENT ON COLUMN agent_configurations.public_ipv4 IS 'Public IPv4 address for WireGuard endpoint configuration';
COMMENT ON COLUMN agent_configurations.public_ipv6 IS 'Public IPv6 address for WireGuard endpoint configuration';
COMMENT ON COLUMN agent_configurations.public_fqdn IS 'Public FQDN for WireGuard endpoint configuration';
COMMENT ON COLUMN agent_configurations.endpoint_preference IS 'Preferred endpoint type: auto, ipv4, ipv6, fqdn';
