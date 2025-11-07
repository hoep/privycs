-- Migration: Add DNS server configuration columns to agent_configurations table
-- Version: 050
-- Date: 2025-11-07
-- Description: Add DNS server fields (IPv4 and IPv6) for WireGuard peer configuration

-- Add DNS server columns to agent_configurations table
ALTER TABLE agent_configurations
ADD COLUMN IF NOT EXISTS dns_ipv4_primary TEXT,
ADD COLUMN IF NOT EXISTS dns_ipv4_secondary TEXT,
ADD COLUMN IF NOT EXISTS dns_ipv6_primary TEXT,
ADD COLUMN IF NOT EXISTS dns_ipv6_secondary TEXT;

-- Add comment for documentation
COMMENT ON COLUMN agent_configurations.dns_ipv4_primary IS 'Primary IPv4 DNS server for WireGuard peer configurations';
COMMENT ON COLUMN agent_configurations.dns_ipv4_secondary IS 'Secondary IPv4 DNS server for WireGuard peer configurations';
COMMENT ON COLUMN agent_configurations.dns_ipv6_primary IS 'Primary IPv6 DNS server for WireGuard peer configurations (optional)';
COMMENT ON COLUMN agent_configurations.dns_ipv6_secondary IS 'Secondary IPv6 DNS server for WireGuard peer configurations (optional)';
