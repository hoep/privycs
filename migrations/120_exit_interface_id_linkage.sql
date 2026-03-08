-- ============================================================================
-- EXIT INTERFACE ID LINKAGE MIGRATION
-- ============================================================================
-- Version: 1.0.0
-- Date: 2026-03-08
-- Description: Adds interface_id to ipsec_overlay_exits table to match the
--              pattern used by openvpn_overlay_exits. Updates the
--              unified_provider_exits view to include IPSec exits.
--              Backfills interface_id for all existing exits.
-- ============================================================================

BEGIN;

-- ============================================================================
-- PART 1: Add interface_id to ipsec_overlay_exits
-- ============================================================================

ALTER TABLE ipsec_overlay_exits
ADD COLUMN IF NOT EXISTS interface_id INTEGER REFERENCES ipsec_interfaces(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_ipsec_exits_interface_id
ON ipsec_overlay_exits (interface_id) WHERE interface_id IS NOT NULL;

COMMENT ON COLUMN ipsec_overlay_exits.interface_id IS
    'FK to ipsec_interfaces with interface_role=overlay_providers. Auto-resolved from provider agent_id on creation.';

-- ============================================================================
-- PART 2: Backfill interface_id for existing OpenVPN exits
-- ============================================================================

UPDATE openvpn_overlay_exits e
SET interface_id = oi.id
FROM openvpn_overlay_providers p
JOIN openvpn_interfaces oi ON oi.agent_id = p.agent_id AND oi.interface_role = 'overlay_providers'
WHERE e.provider_id = p.id
  AND e.interface_id IS NULL;

-- ============================================================================
-- PART 3: Backfill interface_id for existing IPSec exits
-- ============================================================================

UPDATE ipsec_overlay_exits e
SET interface_id = ii.id
FROM ipsec_overlay_providers p
JOIN ipsec_interfaces ii ON ii.agent_id = p.agent_id AND ii.interface_role = 'overlay_providers'
WHERE e.provider_id = p.id
  AND e.interface_id IS NULL;

-- ============================================================================
-- PART 4: Update unified_provider_exits view to include IPSec exits
-- ============================================================================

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

-- OpenVPN exits (with fallback through provider for interface resolution)
SELECT
    'openvpn'::VARCHAR(20) AS exit_vpn_type,
    oe.id::VARCHAR(36) AS exit_id,
    oe.exit_name,
    oe.country_code,
    oe.city,
    CONCAT(oe.server_hostname, ':', oe.port) AS endpoint,
    oe.health_status,
    oe.latency_ms::INTEGER AS latency_ms,
    COALESCE(oe.interface_id, oi_fallback.id) AS direct_interface_id,
    'openvpn'::VARCHAR(20) AS direct_interface_type,
    COALESCE(oi.interface_name, oi_fallback.interface_name) AS direct_interface_name,
    COALESCE(oi.agent_id, oi_fallback.agent_id) AS direct_agent_id,
    oe.network_namespace,
    oe.created_at,
    oe.updated_at
FROM openvpn_overlay_exits oe
LEFT JOIN openvpn_interfaces oi ON oe.interface_id = oi.id
LEFT JOIN openvpn_overlay_providers op ON oe.provider_id = op.id
LEFT JOIN openvpn_interfaces oi_fallback ON op.agent_id = oi_fallback.agent_id AND oi_fallback.interface_role = 'overlay_providers'

UNION ALL

-- IPSec exits (with fallback through provider for interface resolution)
SELECT
    'ipsec'::VARCHAR(20) AS exit_vpn_type,
    ie.id::VARCHAR(36) AS exit_id,
    ie.exit_name,
    ie.country_code,
    ie.city,
    CONCAT(ie.server_hostname, ':', ie.server_port) AS endpoint,
    ie.health_status,
    ie.latency_ms::INTEGER AS latency_ms,
    COALESCE(ie.interface_id, ii_fallback.id) AS direct_interface_id,
    'ipsec'::VARCHAR(20) AS direct_interface_type,
    COALESCE(ii.interface_name, ii_fallback.interface_name) AS direct_interface_name,
    COALESCE(ii.agent_id, ii_fallback.agent_id) AS direct_agent_id,
    ie.network_namespace,
    ie.created_at,
    ie.updated_at
FROM ipsec_overlay_exits ie
LEFT JOIN ipsec_interfaces ii ON ie.interface_id = ii.id
LEFT JOIN ipsec_overlay_providers ip ON ie.provider_id = ip.id
LEFT JOIN ipsec_interfaces ii_fallback ON ip.agent_id = ii_fallback.agent_id AND ii_fallback.interface_role = 'overlay_providers';

COMMENT ON VIEW unified_provider_exits IS
    'Unified view of all overlay exits (WireGuard, OpenVPN, and IPSec) with their direct interface assignments. Includes provider-based fallback for interface resolution.';

-- ============================================================================
-- PART 5: Grant permissions
-- ============================================================================

GRANT SELECT ON unified_provider_exits TO privycs;

-- ============================================================================
-- PART 6: Verification
-- ============================================================================

DO $$
DECLARE
    v_wg_count INTEGER;
    v_ovpn_count INTEGER;
    v_ipsec_count INTEGER;
    v_ovpn_with_iface INTEGER;
    v_ipsec_with_iface INTEGER;
BEGIN
    SELECT COUNT(*) INTO v_wg_count FROM unified_provider_exits WHERE exit_vpn_type = 'wireguard';
    SELECT COUNT(*) INTO v_ovpn_count FROM unified_provider_exits WHERE exit_vpn_type = 'openvpn';
    SELECT COUNT(*) INTO v_ipsec_count FROM unified_provider_exits WHERE exit_vpn_type = 'ipsec';
    SELECT COUNT(*) INTO v_ovpn_with_iface FROM openvpn_overlay_exits WHERE interface_id IS NOT NULL;
    SELECT COUNT(*) INTO v_ipsec_with_iface FROM ipsec_overlay_exits WHERE interface_id IS NOT NULL;

    RAISE NOTICE 'Migration 120_exit_interface_id_linkage completed';
    RAISE NOTICE 'Unified view: % WireGuard, % OpenVPN, % IPSec exits', v_wg_count, v_ovpn_count, v_ipsec_count;
    RAISE NOTICE 'OpenVPN exits with interface_id: %', v_ovpn_with_iface;
    RAISE NOTICE 'IPSec exits with interface_id: %', v_ipsec_with_iface;
END $$;

COMMIT;
