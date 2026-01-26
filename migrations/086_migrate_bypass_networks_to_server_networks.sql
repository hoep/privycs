-- Migration 086: Move bypass_networks to server_networks for non-overlay_clients
--
-- Purpose: peer_bypass_networks should ONLY be used for overlay_clients
-- For routing/server/standard peers, the networks go into wireguard_peers.server_networks
--
-- This migration:
-- 1. Copies aggregated networks from peer_bypass_networks to wireguard_peers.server_networks
--    for all peers where interface_role is NOT 'overlay_clients'
-- 2. Deletes those entries from peer_bypass_networks
-- 3. Keeps overlay_clients bypass_networks intact

-- Step 1: Update server_networks for routing, server, standard, and overlay_providers peers
UPDATE wireguard_peers wp
SET server_networks = subq.networks,
    updated_at = NOW()
FROM (
    SELECT
        pbn.peer_id,
        string_agg(pbn.network::text, ',' ORDER BY pbn.network) as networks
    FROM peer_bypass_networks pbn
    JOIN wireguard_peers wp2 ON pbn.peer_id = wp2.id
    JOIN wireguard_interfaces wi ON wp2.interface_id = wi.id
    WHERE wi.interface_role != 'overlay_clients'
      AND pbn.enabled = true
    GROUP BY pbn.peer_id
) subq
WHERE wp.id = subq.peer_id;

-- Step 2: Delete bypass_networks entries for non-overlay_clients peers
DELETE FROM peer_bypass_networks pbn
USING wireguard_peers wp, wireguard_interfaces wi
WHERE pbn.peer_id = wp.id
  AND wp.interface_id = wi.id
  AND wi.interface_role != 'overlay_clients';

-- Step 3: Add a comment to document the purpose
COMMENT ON TABLE peer_bypass_networks IS 'Bypass networks for overlay_clients ONLY - traffic that should NOT go through VPN exit. For other peer types, use wireguard_peers.server_networks instead.';
