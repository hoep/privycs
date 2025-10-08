-- Migration: Remove UFW data from firewall_config module
-- Date: 2025-10-08
-- Description: Clean up UFW-related data from agent_config_modules table

-- Update firewall_config modules to remove UFW data
UPDATE agent_config_modules
SET
    desired_state = jsonb_build_object(
        'mode', 'iptables',
        'iptables', COALESCE(desired_state->'iptables', '{"ipv4_rules": [], "ipv6_rules": []}'::jsonb)
    ),
    applied_state = jsonb_build_object(
        'mode', 'iptables',
        'iptables', COALESCE(applied_state->'iptables', '{"ipv4_rules": [], "ipv6_rules": []}'::jsonb)
    ),
    updated_at = NOW()
WHERE module_name = 'firewall_config';

-- Verify cleanup
SELECT
    agent_id,
    module_name,
    desired_state,
    applied_state,
    updated_at
FROM agent_config_modules
WHERE module_name = 'firewall_config';
