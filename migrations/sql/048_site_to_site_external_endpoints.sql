-- 048: site-to-site external (non-agent) endpoints
-- A link side may now be an external device (a standard WireGuard router, or a
-- FRITZ!Box) instead of a Privycs agent. For an external side there is no agent to
-- deploy to; instead we store the device's WireGuard identity + address so the
-- agent side can add it as a peer, and so we can (re)generate or ingest its .conf.
--
-- endpoint_type: 'agent' (default, existing behaviour) | 'standard' | 'fritzbox'
-- public_key:    the device's WireGuard public key (peer on the agent side)
-- endpoint:      the device's reachable endpoint (FQDN/IP:port) when it LISTENS
-- device_address: the device's [Interface] Address — a tunnel /32 for 'standard',
--                 the box's OWN LAN IP (e.g. 192.168.178.1/24) for 'fritzbox'
-- private_key_encrypted: the device keypair we generated (encrypted), so the
--                 downloadable .conf can be re-rendered; NULL when the config was
--                 ingested (device keeps its own private key).

ALTER TABLE site_to_site_links ADD COLUMN IF NOT EXISTS site_a_endpoint_type TEXT DEFAULT 'agent';
ALTER TABLE site_to_site_links ADD COLUMN IF NOT EXISTS site_a_public_key TEXT;
ALTER TABLE site_to_site_links ADD COLUMN IF NOT EXISTS site_a_endpoint TEXT;
ALTER TABLE site_to_site_links ADD COLUMN IF NOT EXISTS site_a_device_address TEXT;
ALTER TABLE site_to_site_links ADD COLUMN IF NOT EXISTS site_a_private_key_encrypted TEXT;

ALTER TABLE site_to_site_links ADD COLUMN IF NOT EXISTS site_b_endpoint_type TEXT DEFAULT 'agent';
ALTER TABLE site_to_site_links ADD COLUMN IF NOT EXISTS site_b_public_key TEXT;
ALTER TABLE site_to_site_links ADD COLUMN IF NOT EXISTS site_b_endpoint TEXT;
ALTER TABLE site_to_site_links ADD COLUMN IF NOT EXISTS site_b_device_address TEXT;
ALTER TABLE site_to_site_links ADD COLUMN IF NOT EXISTS site_b_private_key_encrypted TEXT;
