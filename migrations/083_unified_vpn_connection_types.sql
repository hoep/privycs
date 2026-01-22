-- ============================================================================
-- UNIFIED VPN CONNECTIONS VIEW UPDATE - Add peer_type and client_type
-- ============================================================================
-- Version: 1.0.0
-- Date: 2026-01-20
-- Description: Updates unified_vpn_connections view to include peer_type
--              for WireGuard peers and client_type for OpenVPN clients.
--              This enables proper icon display in the frontend.
-- Compliance: CLAUDE.md - Clean Architecture, proper documentation
-- Note: New columns added at END to maintain PostgreSQL view compatibility
-- ============================================================================

-- Add peer_type and client_type columns at the END of the view
CREATE OR REPLACE VIEW unified_vpn_connections AS

-- WireGuard Peers
SELECT
    'wireguard'::text AS protocol,
    wp.id,
    wp.interface_id,
    wi.interface_name,
    wi.agent_id,
    COALESCE(wp.peer_name, 'Peer-' || wp.id::text) AS connection_name,
    wp.public_key AS identifier,
    NULL::text AS certificate_cn,
    wp.endpoint,
    wp.allowed_ips AS assigned_networks,
    wp.persistent_keepalive,
    wp.is_connected,
    wp.last_handshake AS last_handshake_time,
    COALESCE(wp.rx_bytes, 0) AS transfer_rx,
    COALESCE(wp.tx_bytes, 0) AS transfer_tx,
    wp.routing_provider_peer_id,
    wp.routing_policy,
    wp.created_at,
    wp.updated_at,
    -- New columns added at end for view compatibility
    COALESCE(wp.peer_type, 'other')::text AS peer_type,
    ''::text AS client_type
FROM wireguard_peers wp
JOIN wireguard_interfaces wi ON wp.interface_id = wi.id

UNION ALL

-- OpenVPN Clients
SELECT
    'openvpn'::text AS protocol,
    oc.id,
    oc.interface_id,
    oi.interface_name,
    oi.agent_id,
    COALESCE(oc.client_name, 'Client-' || oc.id::text) AS connection_name,
    NULL::text AS identifier,
    oc.certificate_cn AS certificate_cn,
    oc.real_address AS endpoint,
    oc.assigned_ip::text AS assigned_networks,
    NULL::integer AS persistent_keepalive,
    COALESCE(oc.is_connected, false) AS is_connected,
    oc.connected_since AS last_handshake_time,
    COALESCE(oc.bytes_received, 0) AS transfer_rx,
    COALESCE(oc.bytes_sent, 0) AS transfer_tx,
    NULL::integer AS routing_provider_peer_id,
    NULL::text AS routing_policy,
    oc.created_at,
    oc.updated_at,
    -- New columns added at end for view compatibility
    ''::text AS peer_type,
    COALESCE(oc.client_type, 'standard')::text AS client_type
FROM openvpn_clients oc
JOIN openvpn_interfaces oi ON oc.interface_id = oi.id;

COMMENT ON VIEW unified_vpn_connections IS 'Protocol-agnostic view of all VPN connections (WireGuard peers + OpenVPN clients) with device/client types';
