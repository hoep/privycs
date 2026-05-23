-- ============================================================================
-- IPSEC UNIFIED VIEWS INTEGRATION
-- ============================================================================
-- Version: 1.0.0
-- Date: 2026-01-30
-- Description: Extends unified VPN views to include IPSec protocol
--              Enables cross-protocol queries and routing
-- Dependencies: 080_unified_vpn_views.sql, 087_ipsec_tables.sql
-- ============================================================================

BEGIN;

-- ============================================================================
-- PART 1: EXTEND UNIFIED_VPN_INTERFACES VIEW
-- ============================================================================
-- Add IPSec interfaces to the unified interface view

DROP VIEW IF EXISTS unified_vpn_interfaces CASCADE;

CREATE OR REPLACE VIEW unified_vpn_interfaces AS
-- ═══════════════════════════════════════════════════════════
-- WireGuard Interfaces
-- ═══════════════════════════════════════════════════════════
SELECT
    'wireguard'::VARCHAR(20) AS protocol,
    wi.id,
    wi.agent_id,
    wi.interface_name,
    wi.interface_type::TEXT,
    COALESCE(wi.interface_role, 'server')::TEXT AS interface_role,
    NULL::TEXT AS interface_mode,
    wi.listen_port,
    wi.address::TEXT AS network_address,
    NULL::TEXT AS server_network,
    wi.dns::TEXT AS dns_servers,
    wi.mtu,
    wi.private_key IS NOT NULL AS has_private_key,
    wi.public_key,
    wi.status,
    wi.overlay_provider_interface_id,
    wi.overlay_routing_policy,
    wi.autostart,
    (SELECT COUNT(*) FROM wireguard_peers p WHERE p.interface_id = wi.id) AS connection_count,
    (SELECT COUNT(*) FROM wireguard_peers p WHERE p.interface_id = wi.id AND p.is_connected = true) AS connected_count,
    wi.created_at,
    wi.updated_at
FROM wireguard_interfaces wi

UNION ALL

-- ═══════════════════════════════════════════════════════════
-- OpenVPN Interfaces
-- ═══════════════════════════════════════════════════════════
SELECT
    'openvpn'::VARCHAR(20) AS protocol,
    oi.id,
    oi.agent_id,
    oi.interface_name,
    oi.interface_type::TEXT,
    COALESCE(oi.interface_role, 'server')::TEXT AS interface_role,
    oi.interface_mode::TEXT,
    oi.port AS listen_port,
    oi.network_address::TEXT,
    oi.server_network::TEXT,
    array_to_string(oi.push_dns, ',') AS dns_servers,
    oi.mtu,
    oi.server_key_encrypted IS NOT NULL AS has_private_key,
    NULL::TEXT AS public_key,
    oi.status,
    oi.overlay_provider_interface_id,
    oi.overlay_routing_policy,
    oi.autostart,
    (SELECT COUNT(*) FROM openvpn_clients c WHERE c.interface_id = oi.id) AS connection_count,
    (SELECT COUNT(*) FROM openvpn_clients c WHERE c.interface_id = oi.id AND c.is_connected = true) AS connected_count,
    oi.created_at,
    oi.updated_at
FROM openvpn_interfaces oi

UNION ALL

-- ═══════════════════════════════════════════════════════════
-- IPSec Interfaces (NEW)
-- ═══════════════════════════════════════════════════════════
SELECT
    'ipsec'::VARCHAR(20) AS protocol,
    ii.id,
    ii.agent_id,
    ii.interface_name,
    ii.interface_type::TEXT,
    COALESCE(ii.interface_role, 'server')::TEXT AS interface_role,
    ii.interface_mode::TEXT,
    ii.listen_port,
    ii.virtual_ip_pool::TEXT AS network_address,
    NULL::TEXT AS server_network,
    array_to_string(ii.push_dns, ',') AS dns_servers,
    NULL::INTEGER AS mtu,
    ii.local_key_encrypted IS NOT NULL AS has_private_key,
    NULL::TEXT AS public_key,
    ii.status,
    ii.overlay_provider_interface_id,
    ii.overlay_routing_policy,
    ii.autostart,
    (SELECT COUNT(*) FROM ipsec_connections c WHERE c.interface_id = ii.id) AS connection_count,
    (SELECT COUNT(*) FROM ipsec_connections c WHERE c.interface_id = ii.id AND c.is_connected = true) AS connected_count,
    ii.created_at,
    ii.updated_at
FROM ipsec_interfaces ii;

COMMENT ON VIEW unified_vpn_interfaces IS 'Unified view of all VPN interfaces (WireGuard, OpenVPN, IPSec)';

-- ============================================================================
-- PART 2: EXTEND UNIFIED_VPN_CONNECTIONS VIEW
-- ============================================================================
-- Add IPSec connections to the unified connections view

DROP VIEW IF EXISTS unified_vpn_connections CASCADE;

CREATE OR REPLACE VIEW unified_vpn_connections AS
-- ═══════════════════════════════════════════════════════════
-- WireGuard Peers
-- ═══════════════════════════════════════════════════════════
SELECT
    'wireguard'::VARCHAR(20) AS protocol,
    wp.id,
    wp.interface_id,
    wi.interface_name,
    wi.agent_id,
    wp.peer_name AS connection_name,
    wp.public_key AS identifier,
    NULL::TEXT AS certificate_cn,
    wp.endpoint,
    array_to_string(wp.allowed_ips, ',') AS assigned_networks,
    wp.is_connected,
    wp.last_handshake AS last_handshake_time,
    wp.transfer_rx,
    wp.transfer_tx,
    wp.peer_type,
    NULL::TEXT AS client_type,
    COALESCE(wi.interface_role, 'server')::TEXT AS interface_role,
    wp.user_id,
    wp.created_at,
    wp.updated_at
FROM wireguard_peers wp
JOIN wireguard_interfaces wi ON wp.interface_id = wi.id

UNION ALL

-- ═══════════════════════════════════════════════════════════
-- OpenVPN Clients
-- ═══════════════════════════════════════════════════════════
SELECT
    'openvpn'::VARCHAR(20) AS protocol,
    oc.id,
    oc.interface_id,
    oi.interface_name,
    oi.agent_id,
    oc.client_name AS connection_name,
    oc.common_name AS identifier,
    oc.common_name AS certificate_cn,
    oc.real_address AS endpoint,
    array_to_string(oc.assigned_networks, ',') AS assigned_networks,
    oc.is_connected,
    oc.connected_since AS last_handshake_time,
    oc.bytes_received AS transfer_rx,
    oc.bytes_sent AS transfer_tx,
    NULL::TEXT AS peer_type,
    oc.client_type,
    COALESCE(oi.interface_role, 'server')::TEXT AS interface_role,
    oc.user_id,
    oc.created_at,
    oc.updated_at
FROM openvpn_clients oc
JOIN openvpn_interfaces oi ON oc.interface_id = oi.id

UNION ALL

-- ═══════════════════════════════════════════════════════════
-- IPSec Connections (NEW)
-- ═══════════════════════════════════════════════════════════
SELECT
    'ipsec'::VARCHAR(20) AS protocol,
    ic.id,
    ic.interface_id,
    ii.interface_name,
    ii.agent_id,
    ic.connection_name,
    ic.remote_id AS identifier,
    NULL::TEXT AS certificate_cn,
    ic.remote_address AS endpoint,
    array_to_string(ic.remote_ts, ',') AS assigned_networks,
    ic.is_connected,
    ic.connected_since AS last_handshake_time,
    ic.bytes_in AS transfer_rx,
    ic.bytes_out AS transfer_tx,
    NULL::TEXT AS peer_type,
    ii.interface_type AS client_type,
    COALESCE(ii.interface_role, 'server')::TEXT AS interface_role,
    ic.user_id,
    ic.created_at,
    ic.updated_at
FROM ipsec_connections ic
JOIN ipsec_interfaces ii ON ic.interface_id = ii.id;

COMMENT ON VIEW unified_vpn_connections IS 'Unified view of all VPN connections (WireGuard peers, OpenVPN clients, IPSec connections)';

-- ============================================================================
-- PART 3: EXTEND UNIFIED_OVERLAY_EXITS VIEW
-- ============================================================================
-- Add IPSec overlay exits to the unified exit points view

DROP VIEW IF EXISTS unified_overlay_exits CASCADE;

CREATE OR REPLACE VIEW unified_overlay_exits AS
-- ═══════════════════════════════════════════════════════════
-- WireGuard Exits (from wireguard_peers on overlay_providers interfaces)
-- ═══════════════════════════════════════════════════════════
SELECT
    'wireguard'::VARCHAR(20) AS exit_type,
    p.id AS exit_id,
    i.agent_id,
    p.peer_name AS exit_name,
    p.endpoint AS server_hostname,
    i.interface_name AS provider_name,
    COALESCE(p.provider_country_code, p.country_code) AS country_code,
    p.provider_city AS city,
    p.latency_ms,
    p.health_status,
    CASE WHEN p.is_connected THEN true ELSE false END AS is_active,
    p.network_namespace,
    p.last_handshake AS last_connected_at,
    NULL::INTEGER AS weight,
    r.region_code,
    r.region_name
FROM wireguard_peers p
JOIN wireguard_interfaces i ON p.interface_id = i.id
LEFT JOIN overlay_exit_regions r ON COALESCE(p.provider_country_code, p.country_code) = ANY(r.country_codes)
WHERE i.interface_role = 'overlay_providers'

UNION ALL

-- ═══════════════════════════════════════════════════════════
-- OpenVPN Exits
-- ═══════════════════════════════════════════════════════════
SELECT
    'openvpn'::VARCHAR(20) AS exit_type,
    e.id AS exit_id,
    pr.agent_id,
    e.exit_name,
    e.server_hostname,
    pr.name AS provider_name,
    e.country_code,
    e.city,
    e.latency_ms,
    e.health_status,
    e.is_active,
    e.network_namespace,
    e.last_connected_at,
    e.weight,
    r.region_code,
    r.region_name
FROM openvpn_overlay_exits e
JOIN openvpn_overlay_providers pr ON e.provider_id = pr.id
LEFT JOIN overlay_exit_regions r ON e.country_code = ANY(r.country_codes)
WHERE pr.enabled = true

UNION ALL

-- ═══════════════════════════════════════════════════════════
-- IPSec Exits (NEW)
-- ═══════════════════════════════════════════════════════════
SELECT
    'ipsec'::VARCHAR(20) AS exit_type,
    ie.id AS exit_id,
    ip.agent_id,
    ie.exit_name,
    ie.server_hostname,
    ip.name AS provider_name,
    ie.country_code,
    ie.city,
    ie.latency_ms,
    ie.health_status,
    ie.is_active,
    ie.network_namespace,
    ie.last_connected_at,
    ie.weight,
    r.region_code,
    r.region_name
FROM ipsec_overlay_exits ie
JOIN ipsec_overlay_providers ip ON ie.provider_id = ip.id
LEFT JOIN overlay_exit_regions r ON ie.country_code = ANY(r.country_codes)
WHERE ip.enabled = true;

COMMENT ON VIEW unified_overlay_exits IS 'Unified view of all VPN overlay exits (WireGuard, OpenVPN, IPSec)';

-- ============================================================================
-- PART 4: ADD IPSEC TO OVERLAY EXIT HISTORY
-- ============================================================================
-- Ensure IPSec events can be logged to history

-- Check if exit_type column has a constraint and update it
DO $$
BEGIN
    -- Try to add 'ipsec' to exit_type if there's a check constraint
    -- This handles both existing constraints and new installations
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'overlay_exit_history'
        AND column_name = 'exit_type'
    ) THEN
        -- Attempt to update constraint to include ipsec
        -- If no constraint exists, this is a no-op
        ALTER TABLE overlay_exit_history
            DROP CONSTRAINT IF EXISTS overlay_exit_history_exit_type_check;

        ALTER TABLE overlay_exit_history
            ADD CONSTRAINT overlay_exit_history_exit_type_check
            CHECK (exit_type IN ('wireguard', 'openvpn', 'ipsec'));

        RAISE NOTICE 'Updated overlay_exit_history exit_type constraint to include ipsec';
    END IF;
EXCEPTION
    WHEN OTHERS THEN
        RAISE NOTICE 'Could not update overlay_exit_history constraint: %', SQLERRM;
END $$;

-- ============================================================================
-- PART 5: HELPER FUNCTIONS
-- ============================================================================

-- Function to get exit count by protocol
CREATE OR REPLACE FUNCTION get_exit_counts_by_protocol(p_agent_id VARCHAR DEFAULT NULL)
RETURNS TABLE (
    protocol VARCHAR(20),
    total_count BIGINT,
    active_count BIGINT,
    healthy_count BIGINT
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        e.exit_type AS protocol,
        COUNT(*)::BIGINT AS total_count,
        COUNT(*) FILTER (WHERE e.is_active = true)::BIGINT AS active_count,
        COUNT(*) FILTER (WHERE e.health_status = 'healthy')::BIGINT AS healthy_count
    FROM unified_overlay_exits e
    WHERE p_agent_id IS NULL OR e.agent_id = p_agent_id
    GROUP BY e.exit_type
    ORDER BY e.exit_type;
END;
$$ LANGUAGE plpgsql STABLE;

COMMENT ON FUNCTION get_exit_counts_by_protocol IS 'Returns exit point counts grouped by protocol';

-- Function to get interface count by protocol
CREATE OR REPLACE FUNCTION get_interface_counts_by_protocol(p_agent_id VARCHAR DEFAULT NULL)
RETURNS TABLE (
    protocol VARCHAR(20),
    total_count BIGINT,
    active_count BIGINT,
    connection_count BIGINT
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        i.protocol,
        COUNT(*)::BIGINT AS total_count,
        COUNT(*) FILTER (WHERE i.status = 'active')::BIGINT AS active_count,
        SUM(i.connection_count)::BIGINT AS connection_count
    FROM unified_vpn_interfaces i
    WHERE p_agent_id IS NULL OR i.agent_id = p_agent_id
    GROUP BY i.protocol
    ORDER BY i.protocol;
END;
$$ LANGUAGE plpgsql STABLE;

COMMENT ON FUNCTION get_interface_counts_by_protocol IS 'Returns interface counts grouped by protocol';

-- ============================================================================
-- PART 6: VERIFICATION
-- ============================================================================

DO $$
DECLARE
    view_count INTEGER;
BEGIN
    -- Verify views exist
    SELECT COUNT(*) INTO view_count
    FROM information_schema.views
    WHERE table_schema = 'public'
    AND table_name IN ('unified_vpn_interfaces', 'unified_vpn_connections', 'unified_overlay_exits');

    IF view_count < 3 THEN
        RAISE EXCEPTION 'Expected 3 unified views, found %', view_count;
    END IF;

    -- Verify IPSec is included in unified_overlay_exits
    IF NOT EXISTS (
        SELECT 1 FROM pg_catalog.pg_views
        WHERE viewname = 'unified_overlay_exits'
        AND definition LIKE '%ipsec%'
    ) THEN
        RAISE EXCEPTION 'IPSec not found in unified_overlay_exits view definition';
    END IF;

    RAISE NOTICE 'Unified views verified: % views with IPSec support', view_count;
END $$;

COMMIT;

SELECT 'Migration 088_ipsec_unified_views.sql completed successfully' AS status;
