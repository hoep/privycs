-- 0.9.6.57
--
-- 1. Deleting a WireGuard exit deleted every client routing rule that used
--    it (ON DELETE CASCADE), geo and latency policies included. The rule now
--    stays with no exit, as rules without an exit already do (13 on prod
--    at the time), and keeps its policy.
ALTER TABLE peer_routing_rules DROP CONSTRAINT IF EXISTS peer_routing_rules_routing_provider_peer_id_fkey;
ALTER TABLE peer_routing_rules ADD CONSTRAINT peer_routing_rules_routing_provider_peer_id_fkey
    FOREIGN KEY (routing_provider_peer_id) REFERENCES wireguard_peers(id) ON DELETE SET NULL;

-- 2. A site-to-site link's MTU and keepalive were not stored, so every edit
--    redeployed with 1420/25 (a lowered MTU against a PMTU blackhole was
--    lost on rename).
ALTER TABLE site_to_site_links
    ADD COLUMN IF NOT EXISTS mtu integer,
    ADD COLUMN IF NOT EXISTS persistent_keepalive integer;
