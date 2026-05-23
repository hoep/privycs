-- ============================================================================
-- FIX UNIFIED VPN INTERFACES VIEW - ADD IPSEC
-- ============================================================================
-- Version: 1.0.0
-- Date: 2026-01-31
-- Description: Recreates unified_vpn_interfaces to include IPSec with correct columns
-- ============================================================================

-- Drop and recreate the unified_vpn_interfaces view
DROP VIEW IF EXISTS unified_vpn_interfaces CASCADE;

CREATE OR REPLACE VIEW unified_vpn_interfaces AS
-- WireGuard Interfaces
SELECT
    'wireguard'::text AS protocol,
    wi.id,
    wi.agent_id,
    wi.interface_name,
    COALESCE(wi.interface_type, 'server')::text AS interface_type,
    COALESCE(wi.interface_role, wi.interface_type)::text AS interface_role,
    COALESCE(wi.interface_mode, 'server')::text AS interface_mode,
    wi.listen_port,
    wi.address AS network_address,
    NULL::text AS server_network,
    wi.dns AS dns_servers,
    wi.mtu,
    wi.private_key_encrypted IS NOT NULL AS has_private_key,
    wi.public_key,
    CASE
        WHEN wi.interface_role = 'overlay_providers' THEN
            CASE
                WHEN EXISTS (
                    SELECT 1 FROM wireguard_peers wp
                    WHERE wp.interface_id = wi.id
                    AND wp.network_namespace IS NOT NULL
                    AND wp.network_namespace <> ''
                ) THEN 'active'
                ELSE 'inactive'
            END
        ELSE wi.status
    END AS status,
    wi.overlay_provider_interface_id,
    wi.overlay_routing_policy,
    COALESCE(wi.autostart, false) AS autostart,
    (SELECT COUNT(*) FROM wireguard_peers wp WHERE wp.interface_id = wi.id) AS connection_count,
    (SELECT COUNT(*) FROM wireguard_peers wp WHERE wp.interface_id = wi.id AND wp.is_connected = true) AS connected_count,
    wi.created_at,
    wi.updated_at
FROM wireguard_interfaces wi

UNION ALL

-- OpenVPN Interfaces
SELECT
    'openvpn'::text AS protocol,
    oi.id,
    oi.agent_id,
    oi.interface_name,
    COALESCE(oi.interface_type, 'server')::text AS interface_type,
    COALESCE(oi.interface_role, 'server')::text AS interface_role,
    COALESCE(oi.interface_mode, 'server')::text AS interface_mode,
    oi.listen_port,
    NULL::text AS network_address,
    oi.server_network,
    COALESCE(array_to_string(oi.push_dns, ','), '') AS dns_servers,
    NULL::integer AS mtu,
    oi.ca_id IS NOT NULL AS has_private_key,
    NULL::text AS public_key,
    CASE
        WHEN oi.interface_role = 'overlay_providers' THEN
            CASE
                WHEN EXISTS (
                    SELECT 1 FROM openvpn_overlay_exits ooe
                    JOIN openvpn_overlay_providers oop ON oop.id = ooe.provider_id
                    WHERE oop.agent_id = oi.agent_id
                    AND ooe.network_namespace IS NOT NULL
                    AND ooe.network_namespace <> ''
                ) THEN 'active'
                ELSE 'inactive'
            END
        ELSE oi.status
    END AS status,
    oi.overlay_provider_interface_id,
    oi.overlay_routing_policy,
    COALESCE(oi.autostart, false) AS autostart,
    CASE
        WHEN oi.interface_role = 'overlay_providers' THEN
            (SELECT COUNT(*) FROM openvpn_overlay_exits ooe
             JOIN openvpn_overlay_providers oop ON oop.id = ooe.provider_id
             WHERE oop.agent_id = oi.agent_id AND oop.name LIKE oi.interface_name || '%')
        ELSE
            (SELECT COUNT(*) FROM openvpn_clients oc WHERE oc.interface_id = oi.id)
    END AS connection_count,
    CASE
        WHEN oi.interface_role = 'overlay_providers' THEN
            (SELECT COUNT(*) FROM openvpn_overlay_exits ooe
             JOIN openvpn_overlay_providers oop ON oop.id = ooe.provider_id
             WHERE oop.agent_id = oi.agent_id AND oop.name LIKE oi.interface_name || '%' AND ooe.is_active = true)
        ELSE
            (SELECT COUNT(*) FROM openvpn_clients oc WHERE oc.interface_id = oi.id AND oc.is_connected = true)
    END AS connected_count,
    oi.created_at,
    oi.updated_at
FROM openvpn_interfaces oi

UNION ALL

-- IPSec Interfaces (NEW)
SELECT
    'ipsec'::text AS protocol,
    ii.id,
    ii.agent_id,
    ii.interface_name,
    COALESCE(ii.interface_type, 'roadwarrior')::text AS interface_type,
    COALESCE(ii.interface_role, 'server')::text AS interface_role,
    COALESCE(ii.interface_mode, 'ikev2')::text AS interface_mode,
    ii.listen_port,
    COALESCE(ii.address::text, ii.virtual_ip_pool::text) AS network_address,
    NULL::text AS server_network,
    COALESCE(array_to_string(ii.push_dns, ','), '') AS dns_servers,
    NULL::integer AS mtu,
    ii.psk_encrypted IS NOT NULL OR ii.local_key_encrypted IS NOT NULL AS has_private_key,
    NULL::text AS public_key,
    ii.status,
    ii.overlay_provider_interface_id,
    ii.overlay_routing_policy,
    COALESCE(ii.autostart, false) AS autostart,
    (SELECT COUNT(*) FROM ipsec_connections c WHERE c.interface_id = ii.id) AS connection_count,
    (SELECT COUNT(*) FROM ipsec_connections c WHERE c.interface_id = ii.id AND c.is_connected = true) AS connected_count,
    ii.created_at,
    ii.updated_at
FROM ipsec_interfaces ii;

COMMENT ON VIEW unified_vpn_interfaces IS 'Unified view of all VPN interfaces (WireGuard, OpenVPN, IPSec)';

-- Grant access
GRANT SELECT ON unified_vpn_interfaces TO privycs;
