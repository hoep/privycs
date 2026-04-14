-- Add excluded_networks column to peer_templates table
-- Excluded networks are routed via the client's local gateway, bypassing the VPN tunnel entirely

ALTER TABLE peer_templates ADD COLUMN IF NOT EXISTS excluded_networks TEXT[] DEFAULT '{}';

COMMENT ON COLUMN peer_templates.excluded_networks IS 'Networks routed via the client local gateway, bypassing the VPN tunnel entirely (for full tunnel peers)';
