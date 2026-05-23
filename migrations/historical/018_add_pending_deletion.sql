-- Migration 018: Add pending_deletion column and unique IP constraint
-- Date: 2025-11-08
-- Purpose: Implement two-phase commit for peer deletion and prevent duplicate IPs

-- Add pending_deletion column for two-phase commit
ALTER TABLE wireguard_peers
ADD COLUMN IF NOT EXISTS pending_deletion BOOLEAN DEFAULT false;

-- Create index for fast lookup of peers pending deletion
CREATE INDEX IF NOT EXISTS idx_wireguard_peers_pending_deletion
ON wireguard_peers(pending_deletion)
WHERE pending_deletion = true;

-- Add unique constraint for wg_interface_ip per interface
-- This prevents duplicate IP addresses within the same interface
CREATE UNIQUE INDEX IF NOT EXISTS idx_wireguard_peers_unique_ip_per_interface
ON wireguard_peers (interface_id, wg_interface_ip)
WHERE wg_interface_ip IS NOT NULL
  AND wg_interface_ip != '';

-- Add CHECK constraint for valid CIDR notation
-- Supports single IP or dual-stack (IPv4,IPv6)
ALTER TABLE wireguard_peers
DROP CONSTRAINT IF EXISTS chk_wg_interface_ip_cidr;

ALTER TABLE wireguard_peers
ADD CONSTRAINT chk_wg_interface_ip_cidr
CHECK (
    wg_interface_ip IS NULL
    OR wg_interface_ip = ''
    OR wg_interface_ip ~ '^([0-9]{1,3}\.){3}[0-9]{1,3}/[0-9]{1,2}$'
    OR wg_interface_ip ~ '^([0-9a-fA-F:]+)/[0-9]{1,3}$'
    OR wg_interface_ip ~ '^([0-9]{1,3}\.){3}[0-9]{1,3}/[0-9]{1,2},\s*([0-9a-fA-F:]+)/[0-9]{1,3}$'
);

-- Add comment for documentation
COMMENT ON COLUMN wireguard_peers.pending_deletion IS 'Two-phase commit flag: true = deletion requested, waiting for agent confirmation';
COMMENT ON INDEX idx_wireguard_peers_unique_ip_per_interface IS 'Prevents duplicate wg_interface_ip within same interface';
