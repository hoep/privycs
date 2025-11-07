-- Migration: Add WireGuard interface IP field to wireguard_peers table
-- Version: 051
-- Date: 2025-11-07
-- Description: Add wg_interface_ip field for proper router peer configuration

-- Add WireGuard interface IP column
ALTER TABLE wireguard_peers
ADD COLUMN IF NOT EXISTS wg_interface_ip TEXT;

-- Add comment for documentation
COMMENT ON COLUMN wireguard_peers.wg_interface_ip IS 'WireGuard interface IP address for this peer (e.g., 10.100.10.50/32). Used as [Interface] Address in client config. For client peers, can be derived from allowed_ips. For router peers, this is the peers own WireGuard IP.';

-- For existing peers, try to populate from allowed_ips for client-type peers
-- This is best-effort - router peers will need manual configuration
UPDATE wireguard_peers
SET wg_interface_ip = split_part(allowed_ips, ',', 1)
WHERE peer_type = 'client'
  AND wg_interface_ip IS NULL
  AND allowed_ips LIKE '%/%';
