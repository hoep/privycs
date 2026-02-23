-- Add peer_networks to connections (networks behind the remote peer, becomes remote_ts)
ALTER TABLE ipsec_connections
    ADD COLUMN IF NOT EXISTS peer_networks TEXT[] DEFAULT '{}';

-- Add server_networks to connections (per-client server networks, overrides interface push_routes)
ALTER TABLE ipsec_connections
    ADD COLUMN IF NOT EXISTS server_networks TEXT[] DEFAULT '{}';

-- Add peer_networks and push_routes to connection templates
ALTER TABLE ipsec_connection_templates
    ADD COLUMN IF NOT EXISTS peer_networks TEXT[] DEFAULT '{}';

ALTER TABLE ipsec_connection_templates
    ADD COLUMN IF NOT EXISTS push_routes TEXT[] DEFAULT '{}';
