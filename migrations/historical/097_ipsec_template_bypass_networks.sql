-- Add bypass_networks column to IPSec connection templates
-- Matches the pattern used by OpenVPN client templates for overlay_clients interfaces

ALTER TABLE ipsec_connection_templates
    ADD COLUMN IF NOT EXISTS bypass_networks TEXT[] DEFAULT '{}';
