-- Puts the moved WireGuard routing rules back on the interface they had
-- before 20261222220000.

UPDATE public.peer_routing_rules prr
SET server_interface_id = fix.old_server_interface_id,
    updated_at = NOW()
FROM public.peer_routing_rules_iface_fix_20261222 fix
WHERE prr.id = fix.rule_id;

DROP TABLE IF EXISTS public.peer_routing_rules_iface_fix_20261222;
