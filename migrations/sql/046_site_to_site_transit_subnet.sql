-- Migration 046: Site-to-Site Transit Subnet
-- Stores the dedicated transit tunnel /30 allocated for each site-to-site link.
-- A routing WireGuard interface must use a dedicated transit IP (not the LAN
-- subnet) as its Address, otherwise the interface claims the LAN and traffic
-- never enters the tunnel.

ALTER TABLE site_to_site_links ADD COLUMN IF NOT EXISTS transit_subnet TEXT;
