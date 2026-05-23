-- Migration: 055_overlay_autostart.sql
-- Description: Add overlay namespace autostart and config tracking fields
-- Date: 2025-11-23

-- Add autostart field to wireguard_peers for overlay namespace management
ALTER TABLE wireguard_peers
ADD COLUMN IF NOT EXISTS overlay_autostart BOOLEAN DEFAULT false;

-- Add config hash for detecting configuration changes
ALTER TABLE wireguard_peers
ADD COLUMN IF NOT EXISTS overlay_config_hash VARCHAR(64);

-- Add last sync timestamp from agent
ALTER TABLE wireguard_peers
ADD COLUMN IF NOT EXISTS overlay_last_sync TIMESTAMP WITH TIME ZONE;

-- Add namespace status tracking
ALTER TABLE wireguard_peers
ADD COLUMN IF NOT EXISTS overlay_namespace_status VARCHAR(20) DEFAULT 'inactive';

-- Create index for quick lookup of autostart peers per agent
CREATE INDEX IF NOT EXISTS idx_peers_overlay_autostart
ON wireguard_peers (interface_id, overlay_autostart)
WHERE overlay_autostart = true;

-- Add comment for documentation
COMMENT ON COLUMN wireguard_peers.overlay_autostart IS 'Whether this peer namespace should auto-start when agent boots';
COMMENT ON COLUMN wireguard_peers.overlay_config_hash IS 'SHA256 hash of WireGuard config for change detection';
COMMENT ON COLUMN wireguard_peers.overlay_last_sync IS 'Last time agent synced namespace status to gateway';
COMMENT ON COLUMN wireguard_peers.overlay_namespace_status IS 'Current namespace status: inactive, starting, active, error, stopping';
