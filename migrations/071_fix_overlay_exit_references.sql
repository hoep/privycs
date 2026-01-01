-- ============================================================================
-- FIX OVERLAY EXIT REFERENCES MIGRATION
-- ============================================================================
-- Version: 1.0.0
-- Date: 2026-01-01
-- Description: Corrects Migration 070 to reference wireguard_peers instead of
--              the obsolete overlay_providers table for WireGuard exits.
--              WireGuard exits ARE wireguard_peers on interfaces with
--              interface_role = 'overlay_providers'.
-- Compliance: CLAUDE.md - Clean Architecture, proper indexes, no hardcoded values
-- ============================================================================

BEGIN;

-- ============================================================================
-- PART 1: DROP INCORRECT VIEWS AND FUNCTIONS
-- ============================================================================
-- These were created in Migration 070 with wrong table references

DROP VIEW IF EXISTS overlay_interface_exit_assignments CASCADE;
DROP VIEW IF EXISTS unified_provider_exits CASCADE;
DROP FUNCTION IF EXISTS get_provider_interface_exits(INTEGER, VARCHAR, BOOLEAN, BOOLEAN) CASCADE;
DROP FUNCTION IF EXISTS get_exit_provider_interfaces(VARCHAR, VARCHAR) CASCADE;

-- ============================================================================
-- PART 2: UPDATE COMMENTS ON JUNCTION TABLE
-- ============================================================================
-- Correct the comment to reflect actual architecture

COMMENT ON COLUMN overlay_provider_interface_exits.exit_id IS
    'ID of the exit: wireguard_peers.id for WireGuard, openvpn_overlay_exits.id for OpenVPN (based on exit_vpn_type)';

-- ============================================================================
-- PART 3: CORRECTED VIEW FOR UNIFIED EXIT LISTING
-- ============================================================================
-- Uses wireguard_peers (the ACTUAL WireGuard exit storage) instead of overlay_providers

CREATE OR REPLACE VIEW unified_provider_exits AS
-- WireGuard exits (peers on overlay_providers interfaces)
SELECT
    'wireguard'::VARCHAR(20) AS exit_vpn_type,
    p.id::VARCHAR(36) AS exit_id,
    p.peer_name AS exit_name,
    COALESCE(p.provider_country_code, p.country_code) AS country_code,
    p.provider_city AS city,
    p.endpoint AS endpoint,
    p.health_status,
    p.latency_ms::INTEGER AS latency_ms,
    p.interface_id AS direct_interface_id,
    'wireguard'::VARCHAR(20) AS direct_interface_type,
    wi.interface_name AS direct_interface_name,
    wi.agent_id AS direct_agent_id,
    p.network_namespace,
    p.created_at,
    p.updated_at
FROM wireguard_peers p
JOIN wireguard_interfaces wi ON p.interface_id = wi.id
WHERE wi.interface_role = 'overlay_providers'

UNION ALL

-- OpenVPN exits
SELECT
    'openvpn'::VARCHAR(20) AS exit_vpn_type,
    oe.id::VARCHAR(36) AS exit_id,
    oe.exit_name,
    oe.country_code,
    oe.city,
    CONCAT(oe.server_hostname, ':', oe.port) AS endpoint,
    oe.health_status,
    oe.latency_ms::INTEGER AS latency_ms,
    oe.interface_id AS direct_interface_id,
    'openvpn'::VARCHAR(20) AS direct_interface_type,
    oi.interface_name AS direct_interface_name,
    oi.agent_id AS direct_agent_id,
    oe.network_namespace,
    oe.created_at,
    oe.updated_at
FROM openvpn_overlay_exits oe
LEFT JOIN openvpn_interfaces oi ON oe.interface_id = oi.id;

COMMENT ON VIEW unified_provider_exits IS
    'Unified view of all overlay exits (WireGuard peers and OpenVPN exits) with their direct interface assignments. WireGuard exits are wireguard_peers on overlay_providers interfaces.';

-- ============================================================================
-- PART 4: CORRECTED VIEW FOR INTERFACE-EXIT ASSIGNMENTS
-- ============================================================================
-- Shows all m:n assignments with correct table references

CREATE OR REPLACE VIEW overlay_interface_exit_assignments AS
SELECT
    a.id AS assignment_id,
    a.interface_id,
    a.interface_vpn_type,
    CASE
        WHEN a.interface_vpn_type = 'wireguard' THEN wi.interface_name
        WHEN a.interface_vpn_type = 'openvpn' THEN oi.interface_name
    END AS interface_name,
    CASE
        WHEN a.interface_vpn_type = 'wireguard' THEN wi.agent_id
        WHEN a.interface_vpn_type = 'openvpn' THEN oi.agent_id
    END AS agent_id,
    a.exit_id,
    a.exit_vpn_type,
    CASE
        WHEN a.exit_vpn_type = 'wireguard' THEN wp.peer_name
        WHEN a.exit_vpn_type = 'openvpn' THEN oe.exit_name
    END AS exit_name,
    CASE
        WHEN a.exit_vpn_type = 'wireguard' THEN COALESCE(wp.provider_country_code, wp.country_code)
        WHEN a.exit_vpn_type = 'openvpn' THEN oe.country_code
    END AS country_code,
    CASE
        WHEN a.exit_vpn_type = 'wireguard' THEN wp.health_status
        WHEN a.exit_vpn_type = 'openvpn' THEN oe.health_status
    END AS health_status,
    CASE
        WHEN a.exit_vpn_type = 'wireguard' THEN wp.latency_ms::INTEGER
        WHEN a.exit_vpn_type = 'openvpn' THEN oe.latency_ms::INTEGER
    END AS latency_ms,
    a.priority,
    a.weight,
    a.enabled,
    a.created_at,
    a.updated_at
FROM overlay_provider_interface_exits a
LEFT JOIN wireguard_interfaces wi ON a.interface_vpn_type = 'wireguard' AND a.interface_id = wi.id
LEFT JOIN openvpn_interfaces oi ON a.interface_vpn_type = 'openvpn' AND a.interface_id = oi.id
-- CORRECTED: Use wireguard_peers instead of overlay_providers for WireGuard exits
LEFT JOIN wireguard_peers wp ON a.exit_vpn_type = 'wireguard' AND a.exit_id = wp.id::VARCHAR(36)
LEFT JOIN openvpn_overlay_exits oe ON a.exit_vpn_type = 'openvpn' AND a.exit_id = oe.id::VARCHAR(36);

COMMENT ON VIEW overlay_interface_exit_assignments IS
    'View of all m:n assignments between provider interfaces and exits. WireGuard exits reference wireguard_peers table.';

-- ============================================================================
-- PART 5: CORRECTED FUNCTION TO GET EXITS FOR PROVIDER INTERFACE
-- ============================================================================

CREATE OR REPLACE FUNCTION get_provider_interface_exits(
    p_interface_id INTEGER,
    p_interface_vpn_type VARCHAR(20),
    p_only_enabled BOOLEAN DEFAULT true,
    p_only_healthy BOOLEAN DEFAULT false
) RETURNS TABLE (
    exit_id VARCHAR(36),
    exit_vpn_type VARCHAR(20),
    exit_name VARCHAR(255),
    country_code VARCHAR(2),
    endpoint VARCHAR(255),
    health_status VARCHAR(50),
    latency_ms INTEGER,
    priority INTEGER,
    weight INTEGER,
    network_namespace VARCHAR(255)
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        a.exit_id,
        a.exit_vpn_type,
        CASE
            -- CORRECTED: Use wireguard_peers instead of overlay_providers
            WHEN a.exit_vpn_type = 'wireguard' THEN wp.peer_name
            WHEN a.exit_vpn_type = 'openvpn' THEN oe.exit_name
        END::VARCHAR(255) AS exit_name,
        CASE
            WHEN a.exit_vpn_type = 'wireguard' THEN COALESCE(wp.provider_country_code, wp.country_code)
            WHEN a.exit_vpn_type = 'openvpn' THEN oe.country_code
        END::VARCHAR(2) AS country_code,
        CASE
            WHEN a.exit_vpn_type = 'wireguard' THEN wp.endpoint
            WHEN a.exit_vpn_type = 'openvpn' THEN CONCAT(oe.server_hostname, ':', oe.port)
        END::VARCHAR(255) AS endpoint,
        CASE
            WHEN a.exit_vpn_type = 'wireguard' THEN wp.health_status
            WHEN a.exit_vpn_type = 'openvpn' THEN oe.health_status
        END::VARCHAR(50) AS health_status,
        CASE
            WHEN a.exit_vpn_type = 'wireguard' THEN wp.latency_ms::INTEGER
            WHEN a.exit_vpn_type = 'openvpn' THEN oe.latency_ms::INTEGER
        END AS latency_ms,
        a.priority,
        a.weight,
        CASE
            WHEN a.exit_vpn_type = 'wireguard' THEN wp.network_namespace
            WHEN a.exit_vpn_type = 'openvpn' THEN oe.network_namespace
        END AS network_namespace
    FROM overlay_provider_interface_exits a
    -- CORRECTED: Use wireguard_peers instead of overlay_providers
    LEFT JOIN wireguard_peers wp ON a.exit_vpn_type = 'wireguard' AND a.exit_id = wp.id::VARCHAR(36)
    LEFT JOIN openvpn_overlay_exits oe ON a.exit_vpn_type = 'openvpn' AND a.exit_id = oe.id::VARCHAR(36)
    WHERE a.interface_id = p_interface_id
      AND a.interface_vpn_type = p_interface_vpn_type
      AND (NOT p_only_enabled OR a.enabled = true)
      AND (NOT p_only_healthy OR (
          (a.exit_vpn_type = 'wireguard' AND wp.health_status = 'healthy') OR
          (a.exit_vpn_type = 'openvpn' AND oe.health_status = 'healthy')
      ))
    ORDER BY a.priority ASC, a.weight DESC, latency_ms ASC NULLS LAST;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION get_provider_interface_exits IS
    'Returns all exits assigned to a provider interface. WireGuard exits are from wireguard_peers table.';

-- ============================================================================
-- PART 6: CORRECTED FUNCTION TO GET INTERFACES FOR EXIT
-- ============================================================================

CREATE OR REPLACE FUNCTION get_exit_provider_interfaces(
    p_exit_id VARCHAR(36),
    p_exit_vpn_type VARCHAR(20)
) RETURNS TABLE (
    interface_id INTEGER,
    interface_vpn_type VARCHAR(20),
    interface_name VARCHAR(255),
    agent_id VARCHAR(255),
    priority INTEGER,
    weight INTEGER,
    enabled BOOLEAN
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        a.interface_id,
        a.interface_vpn_type,
        CASE
            WHEN a.interface_vpn_type = 'wireguard' THEN wi.interface_name
            WHEN a.interface_vpn_type = 'openvpn' THEN oi.interface_name
        END::VARCHAR(255) AS interface_name,
        CASE
            WHEN a.interface_vpn_type = 'wireguard' THEN wi.agent_id
            WHEN a.interface_vpn_type = 'openvpn' THEN oi.agent_id
        END::VARCHAR(255) AS agent_id,
        a.priority,
        a.weight,
        a.enabled
    FROM overlay_provider_interface_exits a
    LEFT JOIN wireguard_interfaces wi ON a.interface_vpn_type = 'wireguard' AND a.interface_id = wi.id
    LEFT JOIN openvpn_interfaces oi ON a.interface_vpn_type = 'openvpn' AND a.interface_id = oi.id
    WHERE a.exit_id = p_exit_id
      AND a.exit_vpn_type = p_exit_vpn_type
    ORDER BY a.interface_vpn_type, interface_name;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION get_exit_provider_interfaces IS
    'Returns all provider interfaces that have a specific exit assigned';

-- ============================================================================
-- PART 7: GRANT PERMISSIONS
-- ============================================================================

GRANT SELECT ON unified_provider_exits TO privycs;
GRANT SELECT ON overlay_interface_exit_assignments TO privycs;
GRANT EXECUTE ON FUNCTION get_provider_interface_exits(INTEGER, VARCHAR, BOOLEAN, BOOLEAN) TO privycs;
GRANT EXECUTE ON FUNCTION get_exit_provider_interfaces(VARCHAR, VARCHAR) TO privycs;

-- ============================================================================
-- PART 8: VERIFICATION
-- ============================================================================

DO $$
DECLARE
    v_wg_exit_count INTEGER;
    v_ovpn_exit_count INTEGER;
BEGIN
    -- Count WireGuard exits from view (should match wireguard_peers count)
    SELECT COUNT(*) INTO v_wg_exit_count
    FROM unified_provider_exits
    WHERE exit_vpn_type = 'wireguard';

    -- Count OpenVPN exits from view
    SELECT COUNT(*) INTO v_ovpn_exit_count
    FROM unified_provider_exits
    WHERE exit_vpn_type = 'openvpn';

    RAISE NOTICE 'Migration 071_fix_overlay_exit_references completed successfully';
    RAISE NOTICE 'WireGuard exits in unified view: % (from wireguard_peers)', v_wg_exit_count;
    RAISE NOTICE 'OpenVPN exits in unified view: % (from openvpn_overlay_exits)', v_ovpn_exit_count;
    RAISE NOTICE 'Corrected: Views and functions now reference wireguard_peers instead of overlay_providers';
END $$;

COMMIT;

SELECT 'Migration 071_fix_overlay_exit_references completed successfully' AS status;
