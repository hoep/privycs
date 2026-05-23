-- Migration: Add user_id column to wireguard_peers for user assignment
-- Version: 047
-- Date: 2025-10-24
-- Description: Adds user_id foreign key to wireguard_peers table to support peer-to-user assignment

-- Add user_id column to wireguard_peers
ALTER TABLE wireguard_peers
ADD COLUMN user_id TEXT REFERENCES users(id) ON DELETE SET NULL;

-- Create index for faster user_id lookups
CREATE INDEX idx_wireguard_peers_user_id ON wireguard_peers(user_id);

-- Add comment
COMMENT ON COLUMN wireguard_peers.user_id IS 'Optional user assignment for peer ownership tracking';
