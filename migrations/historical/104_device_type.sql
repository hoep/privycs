-- Migration 104: Add device_type to ipsec_connections
-- Unifies device type handling across all VPN protocols (WireGuard, OpenVPN, IPSec)

-- Add device_type column to ipsec_connections (matches wireguard_peers.peer_type / openvpn_clients.client_type)
ALTER TABLE ipsec_connections ADD COLUMN IF NOT EXISTS device_type VARCHAR(50) DEFAULT 'mobile';

-- Add index for filtering by device type
CREATE INDEX IF NOT EXISTS idx_ipsec_connections_device_type ON ipsec_connections(device_type);
