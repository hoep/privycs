-- Migration: Split peer networks for proper Site-to-Site VPN configuration
-- Version: 052
-- Date: 2025-11-07
-- Description: Add separate fields for networks behind server and networks behind peer

-- Add new network columns
ALTER TABLE wireguard_peers
ADD COLUMN IF NOT EXISTS peer_networks TEXT,
ADD COLUMN IF NOT EXISTS server_networks TEXT;

-- Add comments for documentation
COMMENT ON COLUMN wireguard_peers.peer_networks IS 'Networks behind this peer (for server-side config AllowedIPs). Example: 192.168.9.0/24,10.10.10.0/24 - these are routed BY the peer';
COMMENT ON COLUMN wireguard_peers.server_networks IS 'Networks behind the server (for peer-side config AllowedIPs). Example: 10.100.0.0/16,172.16.0.0/12 - these are routed BY the server';

-- Migrate existing router peers: allowed_ips → peer_networks
UPDATE wireguard_peers
SET peer_networks = allowed_ips
WHERE peer_type = 'router'
  AND peer_networks IS NULL;

-- For client peers, keep allowed_ips as is (they usually want 0.0.0.0/0)
-- No migration needed for client type
