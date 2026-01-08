-- Migration 075: Add config_file_mtime column to openvpn_interfaces
-- This column tracks the modification time of the config file for change detection

ALTER TABLE openvpn_interfaces
    ADD COLUMN IF NOT EXISTS config_file_mtime BIGINT;

-- Add index for efficient queries
CREATE INDEX IF NOT EXISTS idx_openvpn_interfaces_config_mtime ON openvpn_interfaces(agent_id, config_file_mtime);

-- Add persist_key and persist_tun columns for config sync
ALTER TABLE openvpn_interfaces
    ADD COLUMN IF NOT EXISTS persist_key BOOLEAN DEFAULT true,
    ADD COLUMN IF NOT EXISTS persist_tun BOOLEAN DEFAULT true;
