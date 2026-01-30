-- Migration: 089_overlay_provider_dynamic_status.sql
-- Description: Update unified_vpn_interfaces view to calculate status dynamically
--              for overlay_providers interfaces (both WireGuard and OpenVPN)
-- Date: 2026-01-30
--
-- Overlay provider interfaces are virtual interfaces that should show:
-- - 'active' if any exit points exist (peers with network_namespace for WireGuard,
--   overlay_exits for OpenVPN)
-- - 'inactive' if no exit points exist
--
-- This replaces the static status that was set during start/stop operations

-- Drop and recreate the unified_vpn_interfaces view with dynamic status calculation
DROP VIEW IF EXISTS unified_vpn_interfaces CASCADE;

CREATE OR REPLACE VIEW unified_vpn_interfaces AS
-- WireGuard interfaces with dynamic status for overlay_providers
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
    (wi.private_key_encrypted IS NOT NULL) AS has_private_key,
    wi.public_key,
    -- Dynamic status calculation for overlay_providers
    CASE
        WHEN wi.interface_role = 'overlay_providers' THEN
            CASE
                WHEN EXISTS (
                    SELECT 1 FROM wireguard_peers wp
                    WHERE wp.interface_id = wi.id
                    AND wp.network_namespace IS NOT NULL
                    AND wp.network_namespace != ''
                ) THEN 'active'::varchar
                ELSE 'inactive'::varchar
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

-- OpenVPN interfaces with dynamic status for overlay_providers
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
    (oi.ca_id IS NOT NULL) AS has_private_key,
    NULL::text AS public_key,
    -- Dynamic status calculation for overlay_providers
    CASE
        WHEN oi.interface_role = 'overlay_providers' THEN
            CASE
                WHEN EXISTS (
                    SELECT 1 FROM openvpn_overlay_exits ooe
                    JOIN openvpn_overlay_providers oop ON oop.id = ooe.provider_id
                    WHERE oop.agent_id = oi.agent_id
                    AND ooe.network_namespace IS NOT NULL
                    AND ooe.network_namespace != ''
                ) THEN 'active'::varchar
                ELSE 'inactive'::varchar
            END
        ELSE oi.status
    END AS status,
    oi.overlay_provider_interface_id,
    oi.overlay_routing_policy,
    COALESCE(oi.autostart, false) AS autostart,
    -- Connection count based on interface role
    CASE
        WHEN oi.interface_role = 'overlay_providers' THEN (
            SELECT COUNT(*) FROM openvpn_overlay_exits ooe
            JOIN openvpn_overlay_providers oop ON oop.id = ooe.provider_id
            WHERE oop.agent_id = oi.agent_id
            AND oop.name LIKE oi.interface_name || '%'
        )
        ELSE (SELECT COUNT(*) FROM openvpn_clients oc WHERE oc.interface_id = oi.id)
    END AS connection_count,
    -- Connected count based on interface role
    CASE
        WHEN oi.interface_role = 'overlay_providers' THEN (
            SELECT COUNT(*) FROM openvpn_overlay_exits ooe
            JOIN openvpn_overlay_providers oop ON oop.id = ooe.provider_id
            WHERE oop.agent_id = oi.agent_id
            AND oop.name LIKE oi.interface_name || '%'
            AND ooe.is_active = true
        )
        ELSE (SELECT COUNT(*) FROM openvpn_clients oc WHERE oc.interface_id = oi.id AND oc.is_connected = true)
    END AS connected_count,
    oi.created_at,
    oi.updated_at
FROM openvpn_interfaces oi;

-- Add helpful comment to the view
COMMENT ON VIEW unified_vpn_interfaces IS
'Unified view of all VPN interfaces (WireGuard and OpenVPN).
Status is calculated dynamically for overlay_providers interfaces based on exit point existence.';

-- Grant permissions on the view to all relevant roles
GRANT SELECT ON unified_vpn_interfaces TO privycs;
GRANT SELECT ON unified_vpn_interfaces TO privycs_user;
GRANT SELECT ON unified_vpn_interfaces TO PUBLIC;

-- Verify the change works
DO $$
DECLARE
    wg_overlay_status varchar;
BEGIN
    -- Check if WireGuard overlay_providers interface exists and has correct status
    SELECT status INTO wg_overlay_status
    FROM unified_vpn_interfaces
    WHERE protocol = 'wireguard'
    AND interface_role = 'overlay_providers'
    LIMIT 1;

    IF wg_overlay_status IS NOT NULL THEN
        RAISE NOTICE 'WireGuard overlay_providers interface status: %', wg_overlay_status;
    END IF;
END $$;
