-- WireGuard client routing rules must point at the CLIENT's interface
-- (server_interface_id = wireguard_peers.interface_id). Rules written by older
-- code in 2026-05/06 point at the provider interface (overlay_providers)
-- instead. The peer-connected handler resolves the provider through the
-- rule's interface, found none, and logged "Failed to select geo-optimized
-- exit: sql: no rows" on every connect: geo re-selection never ran for those
-- clients (their assigned exit kept working).
--
-- Only rules whose interface is exactly the provider of the peer's own
-- interface are moved, and only when the peer has no other rule on its own
-- interface (unique key server_interface_id, peer_id). The old value is kept
-- for the down migration.

CREATE TABLE IF NOT EXISTS public.peer_routing_rules_iface_fix_20261222 (
    rule_id                 integer PRIMARY KEY,
    old_server_interface_id integer NOT NULL
);

INSERT INTO public.peer_routing_rules_iface_fix_20261222 (rule_id, old_server_interface_id)
SELECT prr.id, prr.server_interface_id
FROM public.peer_routing_rules prr
JOIN public.wireguard_peers p ON p.id = prr.peer_id
JOIN public.wireguard_interfaces ci ON ci.id = p.interface_id
JOIN public.wireguard_interfaces si ON si.id = prr.server_interface_id
WHERE prr.peer_id IS NOT NULL
  AND prr.server_interface_id <> p.interface_id
  AND si.interface_role = 'overlay_providers'
  AND ci.overlay_provider_interface_id = prr.server_interface_id
  AND NOT EXISTS (
      SELECT 1 FROM public.peer_routing_rules other
      WHERE other.peer_id = prr.peer_id
        AND other.server_interface_id = p.interface_id)
ON CONFLICT (rule_id) DO NOTHING;

UPDATE public.peer_routing_rules prr
SET server_interface_id = p.interface_id,
    updated_at = NOW()
FROM public.peer_routing_rules_iface_fix_20261222 fix, public.wireguard_peers p
WHERE prr.id = fix.rule_id
  AND p.id = prr.peer_id;
