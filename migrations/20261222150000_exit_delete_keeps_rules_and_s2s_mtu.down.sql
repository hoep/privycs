-- Reverses 20261222150000.
ALTER TABLE site_to_site_links
    DROP COLUMN IF EXISTS mtu,
    DROP COLUMN IF EXISTS persistent_keepalive;

ALTER TABLE peer_routing_rules DROP CONSTRAINT IF EXISTS peer_routing_rules_routing_provider_peer_id_fkey;
ALTER TABLE peer_routing_rules ADD CONSTRAINT peer_routing_rules_routing_provider_peer_id_fkey
    FOREIGN KEY (routing_provider_peer_id) REFERENCES wireguard_peers(id) ON DELETE CASCADE;
