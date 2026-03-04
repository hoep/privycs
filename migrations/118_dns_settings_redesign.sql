-- Migration 118: DNS Settings Redesign - Multi-Suffix + Global Forwarders + Per-Agent DNS Mode
-- Extends global_dns_settings with multiple domain suffixes and upstream forwarders.
-- Adds dns_server_mode to agent_configurations for Privycs DNS vs Custom DNS selection.

-- Add multi-suffix support (JSONB array of domain suffixes)
ALTER TABLE global_dns_settings
ADD COLUMN IF NOT EXISTS domain_suffixes JSONB NOT NULL DEFAULT '["privycs.internal"]';

-- Add global upstream forward servers (JSONB array of IP addresses)
ALTER TABLE global_dns_settings
ADD COLUMN IF NOT EXISTS upstream_forward_servers JSONB NOT NULL DEFAULT '[]';

-- Backfill domain_suffixes from existing domain_suffix column
UPDATE global_dns_settings
SET domain_suffixes = jsonb_build_array(domain_suffix)
WHERE id = 1 AND domain_suffix IS NOT NULL AND domain_suffix != '';

-- Add dns_server_mode to agent_configurations
-- 'privycs' = use agent's own CoreDNS (agent IP as DNS for VPN clients)
-- 'custom'  = use dns_ipv4_primary/secondary as-is (manual DNS servers)
ALTER TABLE agent_configurations
ADD COLUMN IF NOT EXISTS dns_server_mode VARCHAR(20) NOT NULL DEFAULT 'custom';
