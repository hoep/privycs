-- Migration: 056_interface_autostart.sql
-- Description: Add autostart column to wireguard_interfaces for automatic interface startup on system boot
-- Date: 2025-11-23

-- Add autostart column to wireguard_interfaces
ALTER TABLE wireguard_interfaces
ADD COLUMN IF NOT EXISTS autostart BOOLEAN DEFAULT false;

-- Add systemd_enabled to track if systemd service is enabled
ALTER TABLE wireguard_interfaces
ADD COLUMN IF NOT EXISTS systemd_enabled BOOLEAN DEFAULT false;

-- Create index for quick lookup of autostart interfaces per agent
CREATE INDEX IF NOT EXISTS idx_interfaces_autostart
ON wireguard_interfaces (agent_id, autostart)
WHERE autostart = true;

-- Add comment for documentation
COMMENT ON COLUMN wireguard_interfaces.autostart IS 'Whether this interface should auto-start when agent/system boots';
COMMENT ON COLUMN wireguard_interfaces.systemd_enabled IS 'Whether systemd service (wg-quick@) is enabled for this interface';
