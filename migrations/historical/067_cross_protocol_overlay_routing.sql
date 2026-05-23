-- ============================================================================
-- CROSS-PROTOCOL OVERLAY ROUTING MIGRATION
-- ============================================================================
-- Version: 0.7.4
-- Date: 2025-12-26
-- Description: Enables cross-protocol overlay routing between WireGuard and
--              OpenVPN. Allows OpenVPN clients to route through WireGuard
--              exits and vice versa.
-- Compliance: CLAUDE.md - No hardcoded values, proper constraints, indexes
-- ============================================================================

BEGIN;

-- ============================================================================
-- PART 1: EXTEND OPENVPN_INTERFACES FOR OVERLAY PROVIDER LINKING
-- ============================================================================
-- When an OpenVPN interface has interface_role='overlay_clients', it needs
-- to reference an overlay provider interface (WireGuard or OpenVPN) for routing.

-- Add overlay_provider_interface_id - references the provider interface
-- This is protocol-agnostic; the vpn_type column determines which table to query
ALTER TABLE openvpn_interfaces
    ADD COLUMN IF NOT EXISTS overlay_provider_interface_id INTEGER;

-- Add overlay_provider_vpn_type - specifies the protocol of the provider
ALTER TABLE openvpn_interfaces
    ADD COLUMN IF NOT EXISTS overlay_provider_vpn_type VARCHAR(20);

-- Add overlay_routing_policy - how to select exits from the provider
ALTER TABLE openvpn_interfaces
    ADD COLUMN IF NOT EXISTS overlay_routing_policy VARCHAR(50) DEFAULT 'manual';

-- Add constraints for new columns
DO $$
BEGIN
    -- Check constraint for vpn_type
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.check_constraints
        WHERE constraint_name = 'openvpn_interfaces_overlay_vpn_type_check'
    ) THEN
        ALTER TABLE openvpn_interfaces
            ADD CONSTRAINT openvpn_interfaces_overlay_vpn_type_check
            CHECK (overlay_provider_vpn_type IS NULL OR overlay_provider_vpn_type IN ('wireguard', 'openvpn'));
    END IF;

    -- Check constraint for routing policy
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.check_constraints
        WHERE constraint_name = 'openvpn_interfaces_overlay_routing_policy_check'
    ) THEN
        ALTER TABLE openvpn_interfaces
            ADD CONSTRAINT openvpn_interfaces_overlay_routing_policy_check
            CHECK (overlay_routing_policy IN ('manual', 'geo', 'lowest_latency', 'round_robin'));
    END IF;
END $$;

-- Index for efficient overlay provider lookups
CREATE INDEX IF NOT EXISTS idx_openvpn_interfaces_overlay_provider
    ON openvpn_interfaces(overlay_provider_interface_id)
    WHERE overlay_provider_interface_id IS NOT NULL;

-- Index for finding all overlay client interfaces
CREATE INDEX IF NOT EXISTS idx_openvpn_interfaces_overlay_clients
    ON openvpn_interfaces(agent_id, interface_role)
    WHERE interface_role = 'overlay_clients';

COMMENT ON COLUMN openvpn_interfaces.overlay_provider_interface_id IS 'ID of the overlay provider interface (WireGuard or OpenVPN) for routing';
COMMENT ON COLUMN openvpn_interfaces.overlay_provider_vpn_type IS 'Protocol type of the overlay provider: wireguard or openvpn';
COMMENT ON COLUMN openvpn_interfaces.overlay_routing_policy IS 'Exit selection policy: manual, geo, lowest_latency, round_robin';

-- ============================================================================
-- PART 2: EXTEND PEER_ROUTING_RULES FOR OPENVPN CLIENTS
-- ============================================================================
-- The peer_routing_rules table currently only supports WireGuard peers (peer_id).
-- We need to add support for OpenVPN clients as routing sources.

-- Add openvpn_client_id - references OpenVPN client for routing rules
ALTER TABLE peer_routing_rules
    ADD COLUMN IF NOT EXISTS openvpn_client_id INTEGER;

-- Add client_protocol - specifies the protocol of the client (source)
ALTER TABLE peer_routing_rules
    ADD COLUMN IF NOT EXISTS client_protocol VARCHAR(20) DEFAULT 'wireguard';

-- Add foreign key constraint for openvpn_client_id
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'peer_routing_rules_openvpn_client_fkey'
    ) THEN
        ALTER TABLE peer_routing_rules
            ADD CONSTRAINT peer_routing_rules_openvpn_client_fkey
            FOREIGN KEY (openvpn_client_id) REFERENCES openvpn_clients(id) ON DELETE CASCADE;
    END IF;
END $$;

-- Add check constraint for client_protocol
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.check_constraints
        WHERE constraint_name = 'peer_routing_rules_client_protocol_check'
    ) THEN
        ALTER TABLE peer_routing_rules
            ADD CONSTRAINT peer_routing_rules_client_protocol_check
            CHECK (client_protocol IN ('wireguard', 'openvpn'));
    END IF;
END $$;

-- Index for OpenVPN client routing rule lookups
CREATE INDEX IF NOT EXISTS idx_peer_routing_rules_openvpn_client
    ON peer_routing_rules(openvpn_client_id)
    WHERE openvpn_client_id IS NOT NULL;

-- Index for client protocol filtering
CREATE INDEX IF NOT EXISTS idx_peer_routing_rules_client_protocol
    ON peer_routing_rules(client_protocol);

COMMENT ON COLUMN peer_routing_rules.openvpn_client_id IS 'Reference to OpenVPN client for cross-protocol routing (v0.7.4)';
COMMENT ON COLUMN peer_routing_rules.client_protocol IS 'Protocol of the client: wireguard or openvpn (v0.7.4)';

-- ============================================================================
-- PART 3: CREATE UNIFIED CLIENT ROUTING VIEW
-- ============================================================================
-- This view provides a unified way to query routing rules for both
-- WireGuard and OpenVPN clients.

CREATE OR REPLACE VIEW unified_client_routing_rules AS
-- WireGuard clients with routing rules
SELECT
    'wireguard'::VARCHAR(20) AS client_protocol,
    r.peer_id AS client_id,
    p.peer_name AS client_name,
    p.allowed_ips AS client_network,
    i.agent_id,
    i.interface_name AS client_interface_name,
    r.routing_policy,
    r.protocol_preference,
    CASE
        WHEN r.routing_provider_peer_id IS NOT NULL THEN 'wireguard'
        WHEN r.openvpn_exit_id IS NOT NULL THEN 'openvpn'
        ELSE NULL
    END AS exit_protocol,
    COALESCE(r.routing_provider_peer_id, r.openvpn_exit_id) AS exit_id,
    r.round_robin_region,
    r.round_robin_interval_seconds,
    r.enabled,
    r.created_at,
    r.updated_at
FROM peer_routing_rules r
JOIN wireguard_peers p ON r.peer_id = p.id
JOIN wireguard_interfaces i ON p.interface_id = i.id
WHERE r.peer_id IS NOT NULL
  AND (r.client_protocol = 'wireguard' OR r.client_protocol IS NULL)

UNION ALL

-- OpenVPN clients with routing rules
SELECT
    'openvpn'::VARCHAR(20) AS client_protocol,
    r.openvpn_client_id AS client_id,
    c.client_name,
    c.assigned_ip::TEXT AS client_network,
    oi.agent_id,
    oi.interface_name AS client_interface_name,
    r.routing_policy,
    r.protocol_preference,
    CASE
        WHEN r.routing_provider_peer_id IS NOT NULL THEN 'wireguard'
        WHEN r.openvpn_exit_id IS NOT NULL THEN 'openvpn'
        ELSE NULL
    END AS exit_protocol,
    COALESCE(r.routing_provider_peer_id, r.openvpn_exit_id) AS exit_id,
    r.round_robin_region,
    r.round_robin_interval_seconds,
    r.enabled,
    r.created_at,
    r.updated_at
FROM peer_routing_rules r
JOIN openvpn_clients c ON r.openvpn_client_id = c.id
JOIN openvpn_interfaces oi ON c.interface_id = oi.id
WHERE r.openvpn_client_id IS NOT NULL
  AND r.client_protocol = 'openvpn';

COMMENT ON VIEW unified_client_routing_rules IS 'Unified view of routing rules for both WireGuard and OpenVPN clients';

-- ============================================================================
-- PART 4: CREATE CROSS-PROTOCOL ROUTING FUNCTION
-- ============================================================================
-- Helper function to get routing assignment for a client (any protocol)

CREATE OR REPLACE FUNCTION get_client_routing_assignment(
    p_client_id INTEGER,
    p_client_protocol VARCHAR(20)
) RETURNS TABLE (
    exit_protocol VARCHAR(20),
    exit_id INTEGER,
    exit_name VARCHAR(255),
    routing_policy VARCHAR(50),
    namespace VARCHAR(255),
    veth_host VARCHAR(20),
    veth_ns VARCHAR(20)
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        r.exit_protocol,
        r.exit_id,
        CASE
            WHEN r.exit_protocol = 'wireguard' THEN wp.peer_name
            WHEN r.exit_protocol = 'openvpn' THEN oe.exit_name
            ELSE NULL::VARCHAR(255)
        END AS exit_name,
        r.routing_policy,
        CASE
            WHEN r.exit_protocol = 'wireguard' THEN wp.network_namespace
            WHEN r.exit_protocol = 'openvpn' THEN oe.network_namespace
            ELSE NULL::VARCHAR(255)
        END AS namespace,
        CASE
            WHEN r.exit_protocol = 'wireguard' THEN wp.veth_host
            WHEN r.exit_protocol = 'openvpn' THEN oe.veth_host
            ELSE NULL::VARCHAR(20)
        END AS veth_host,
        CASE
            WHEN r.exit_protocol = 'wireguard' THEN wp.veth_namespace
            WHEN r.exit_protocol = 'openvpn' THEN oe.veth_namespace
            ELSE NULL::VARCHAR(20)
        END AS veth_ns
    FROM unified_client_routing_rules r
    LEFT JOIN wireguard_peers wp ON r.exit_protocol = 'wireguard' AND r.exit_id = wp.id
    LEFT JOIN openvpn_overlay_exits oe ON r.exit_protocol = 'openvpn' AND r.exit_id = oe.id
    WHERE r.client_id = p_client_id
      AND r.client_protocol = p_client_protocol
      AND r.enabled = true
    LIMIT 1;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION get_client_routing_assignment IS 'Returns current routing assignment for a client (WireGuard or OpenVPN)';

-- ============================================================================
-- PART 5: CREATE UNHEALTHY EXIT CLIENT FINDER
-- ============================================================================
-- Function to find clients on unhealthy exits for rerouting

CREATE OR REPLACE FUNCTION find_clients_on_unhealthy_exits()
RETURNS TABLE (
    client_protocol VARCHAR(20),
    client_id INTEGER,
    client_name VARCHAR(255),
    agent_id VARCHAR(255),
    current_exit_protocol VARCHAR(20),
    current_exit_id INTEGER,
    current_exit_name VARCHAR(255),
    routing_policy VARCHAR(50),
    protocol_preference VARCHAR(20)
) AS $$
BEGIN
    RETURN QUERY
    -- WireGuard clients on unhealthy WireGuard exits
    SELECT
        'wireguard'::VARCHAR(20) AS client_protocol,
        r.peer_id AS client_id,
        p.peer_name AS client_name,
        i.agent_id,
        'wireguard'::VARCHAR(20) AS current_exit_protocol,
        r.routing_provider_peer_id AS current_exit_id,
        ep.peer_name AS current_exit_name,
        r.routing_policy,
        r.protocol_preference
    FROM peer_routing_rules r
    JOIN wireguard_peers p ON r.peer_id = p.id
    JOIN wireguard_interfaces i ON p.interface_id = i.id
    JOIN wireguard_peers ep ON r.routing_provider_peer_id = ep.id
    WHERE r.enabled = true
      AND r.routing_provider_peer_id IS NOT NULL
      AND (ep.health_status = 'unhealthy' OR ep.is_connected = false)

    UNION ALL

    -- WireGuard clients on unhealthy OpenVPN exits
    SELECT
        'wireguard'::VARCHAR(20) AS client_protocol,
        r.peer_id AS client_id,
        p.peer_name AS client_name,
        i.agent_id,
        'openvpn'::VARCHAR(20) AS current_exit_protocol,
        r.openvpn_exit_id AS current_exit_id,
        oe.exit_name AS current_exit_name,
        r.routing_policy,
        r.protocol_preference
    FROM peer_routing_rules r
    JOIN wireguard_peers p ON r.peer_id = p.id
    JOIN wireguard_interfaces i ON p.interface_id = i.id
    JOIN openvpn_overlay_exits oe ON r.openvpn_exit_id = oe.id
    WHERE r.enabled = true
      AND r.openvpn_exit_id IS NOT NULL
      AND (oe.health_status = 'unhealthy' OR oe.is_active = false)

    UNION ALL

    -- OpenVPN clients on unhealthy WireGuard exits
    SELECT
        'openvpn'::VARCHAR(20) AS client_protocol,
        r.openvpn_client_id AS client_id,
        c.client_name,
        oi.agent_id,
        'wireguard'::VARCHAR(20) AS current_exit_protocol,
        r.routing_provider_peer_id AS current_exit_id,
        ep.peer_name AS current_exit_name,
        r.routing_policy,
        r.protocol_preference
    FROM peer_routing_rules r
    JOIN openvpn_clients c ON r.openvpn_client_id = c.id
    JOIN openvpn_interfaces oi ON c.interface_id = oi.id
    JOIN wireguard_peers ep ON r.routing_provider_peer_id = ep.id
    WHERE r.enabled = true
      AND r.client_protocol = 'openvpn'
      AND r.routing_provider_peer_id IS NOT NULL
      AND (ep.health_status = 'unhealthy' OR ep.is_connected = false)

    UNION ALL

    -- OpenVPN clients on unhealthy OpenVPN exits
    SELECT
        'openvpn'::VARCHAR(20) AS client_protocol,
        r.openvpn_client_id AS client_id,
        c.client_name,
        oi.agent_id,
        'openvpn'::VARCHAR(20) AS current_exit_protocol,
        r.openvpn_exit_id AS current_exit_id,
        oe.exit_name AS current_exit_name,
        r.routing_policy,
        r.protocol_preference
    FROM peer_routing_rules r
    JOIN openvpn_clients c ON r.openvpn_client_id = c.id
    JOIN openvpn_interfaces oi ON c.interface_id = oi.id
    JOIN openvpn_overlay_exits oe ON r.openvpn_exit_id = oe.id
    WHERE r.enabled = true
      AND r.client_protocol = 'openvpn'
      AND r.openvpn_exit_id IS NOT NULL
      AND (oe.health_status = 'unhealthy' OR oe.is_active = false);
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION find_clients_on_unhealthy_exits IS 'Finds all clients (WG/OVPN) currently routed through unhealthy exits';

-- ============================================================================
-- PART 6: GRANT PERMISSIONS
-- ============================================================================

GRANT SELECT ON unified_client_routing_rules TO privycs;
GRANT EXECUTE ON FUNCTION get_client_routing_assignment(INTEGER, VARCHAR) TO privycs;
GRANT EXECUTE ON FUNCTION find_clients_on_unhealthy_exits() TO privycs;

-- ============================================================================
-- PART 7: VERIFICATION
-- ============================================================================

DO $$
DECLARE
    v_col_count INTEGER;
    v_view_exists BOOLEAN;
    v_func_count INTEGER;
BEGIN
    -- Check new columns in openvpn_interfaces
    SELECT COUNT(*) INTO v_col_count
    FROM information_schema.columns
    WHERE table_name = 'openvpn_interfaces'
      AND column_name IN ('overlay_provider_interface_id', 'overlay_provider_vpn_type', 'overlay_routing_policy');

    IF v_col_count < 3 THEN
        RAISE EXCEPTION 'Missing columns in openvpn_interfaces. Expected 3, got %', v_col_count;
    END IF;

    -- Check new columns in peer_routing_rules
    SELECT COUNT(*) INTO v_col_count
    FROM information_schema.columns
    WHERE table_name = 'peer_routing_rules'
      AND column_name IN ('openvpn_client_id', 'client_protocol');

    IF v_col_count < 2 THEN
        RAISE EXCEPTION 'Missing columns in peer_routing_rules. Expected 2, got %', v_col_count;
    END IF;

    -- Check view exists
    SELECT EXISTS (
        SELECT 1 FROM information_schema.views
        WHERE table_name = 'unified_client_routing_rules'
    ) INTO v_view_exists;

    IF NOT v_view_exists THEN
        RAISE EXCEPTION 'View unified_client_routing_rules not found';
    END IF;

    -- Check functions exist
    SELECT COUNT(*) INTO v_func_count
    FROM information_schema.routines
    WHERE routine_schema = 'public'
      AND routine_name IN ('get_client_routing_assignment', 'find_clients_on_unhealthy_exits');

    IF v_func_count < 2 THEN
        RAISE EXCEPTION 'Missing functions. Expected 2, got %', v_func_count;
    END IF;

    RAISE NOTICE 'Cross-protocol overlay routing migration completed successfully';
    RAISE NOTICE 'New columns in openvpn_interfaces: 3';
    RAISE NOTICE 'New columns in peer_routing_rules: 2';
    RAISE NOTICE 'New view: unified_client_routing_rules';
    RAISE NOTICE 'New functions: get_client_routing_assignment, find_clients_on_unhealthy_exits';
END $$;

COMMIT;

SELECT 'Migration 067_cross_protocol_overlay_routing completed successfully' AS status;
