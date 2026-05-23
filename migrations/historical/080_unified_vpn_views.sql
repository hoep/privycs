-- ============================================================================
-- UNIFIED VPN VIEWS MIGRATION
-- ============================================================================
-- Version: 1.0.0
-- Date: 2026-01-10
-- Description: Creates unified views for protocol-agnostic VPN interface
--              and connection management across WireGuard and OpenVPN.
-- Compliance: CLAUDE.md - Clean Architecture, proper indexes, no hardcoded values
-- Reference: Unified_Architecture.md, Unified_Architecture_Implementation.md
-- ============================================================================

-- ============================================================================
-- PART 1: UNIFIED VPN INTERFACES VIEW
-- ============================================================================
-- This view provides a protocol-agnostic view of all VPN interfaces.
-- Used by the unified API to query interfaces regardless of protocol.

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
    wi.status,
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
    oi.server_network::text AS server_network,
    COALESCE(array_to_string(oi.push_dns, ','), '') AS dns_servers,
    NULL::integer AS mtu,
    oi.ca_id IS NOT NULL AS has_private_key,
    NULL::text AS public_key,
    oi.status,
    oi.overlay_provider_interface_id,
    oi.overlay_routing_policy,
    COALESCE(oi.autostart, false) AS autostart,
    (SELECT COUNT(*) FROM openvpn_clients oc WHERE oc.interface_id = oi.id) AS connection_count,
    (SELECT COUNT(*) FROM openvpn_clients oc WHERE oc.interface_id = oi.id AND oc.is_connected = true) AS connected_count,
    oi.created_at,
    oi.updated_at
FROM openvpn_interfaces oi;

COMMENT ON VIEW unified_vpn_interfaces IS 'Protocol-agnostic view of all VPN interfaces (WireGuard + OpenVPN)';

-- ============================================================================
-- PART 2: UNIFIED VPN CONNECTIONS VIEW
-- ============================================================================
-- This view provides a protocol-agnostic view of all VPN connections.
-- Combines WireGuard peers and OpenVPN clients into a single queryable view.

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
    wp.updated_at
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
    oc.updated_at
FROM openvpn_clients oc
JOIN openvpn_interfaces oi ON oc.interface_id = oi.id;

COMMENT ON VIEW unified_vpn_connections IS 'Protocol-agnostic view of all VPN connections (WireGuard peers + OpenVPN clients)';

-- ============================================================================
-- PART 3: PERFORMANCE INDEXES
-- ============================================================================
-- Add indexes to optimize unified view queries.

-- WireGuard Interface Indexes
CREATE INDEX IF NOT EXISTS idx_wi_agent_id ON wireguard_interfaces(agent_id);
CREATE INDEX IF NOT EXISTS idx_wi_status ON wireguard_interfaces(status);
CREATE INDEX IF NOT EXISTS idx_wi_role ON wireguard_interfaces(interface_role);
CREATE INDEX IF NOT EXISTS idx_wi_autostart ON wireguard_interfaces(autostart) WHERE autostart = true;

-- OpenVPN Interface Indexes
CREATE INDEX IF NOT EXISTS idx_oi_agent_id ON openvpn_interfaces(agent_id);
CREATE INDEX IF NOT EXISTS idx_oi_status ON openvpn_interfaces(status);
CREATE INDEX IF NOT EXISTS idx_oi_role ON openvpn_interfaces(interface_role);
CREATE INDEX IF NOT EXISTS idx_oi_autostart ON openvpn_interfaces(autostart) WHERE autostart = true;

-- WireGuard Peer Indexes
CREATE INDEX IF NOT EXISTS idx_wp_connected ON wireguard_peers(is_connected);
CREATE INDEX IF NOT EXISTS idx_wp_interface_connected ON wireguard_peers(interface_id, is_connected);

-- OpenVPN Client Indexes
CREATE INDEX IF NOT EXISTS idx_oc_connected ON openvpn_clients(is_connected);
CREATE INDEX IF NOT EXISTS idx_oc_interface_connected ON openvpn_clients(interface_id, is_connected);

-- ============================================================================
-- PART 4: HELPER FUNCTIONS
-- ============================================================================
-- Helper functions for unified operations.

-- Function to get interface count statistics
CREATE OR REPLACE FUNCTION get_unified_vpn_interface_stats()
RETURNS TABLE (
    total_interfaces bigint,
    active_interfaces bigint,
    wireguard_count bigint,
    openvpn_count bigint,
    total_connections bigint,
    connected_connections bigint
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        COUNT(*)::bigint AS total_interfaces,
        COUNT(*) FILTER (WHERE status = 'active')::bigint AS active_interfaces,
        COUNT(*) FILTER (WHERE protocol = 'wireguard')::bigint AS wireguard_count,
        COUNT(*) FILTER (WHERE protocol = 'openvpn')::bigint AS openvpn_count,
        SUM(connection_count)::bigint AS total_connections,
        SUM(connected_count)::bigint AS connected_connections
    FROM unified_vpn_interfaces;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION get_unified_vpn_interface_stats() IS 'Returns aggregate statistics for all VPN interfaces';
