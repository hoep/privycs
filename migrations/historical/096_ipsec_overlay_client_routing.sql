-- ============================================================================
-- Migration 096: IPSec Overlay Client Routing
-- ============================================================================
-- Extends the cross-protocol overlay routing system (migration 067) to support
-- IPSec/IKEv2 clients alongside WireGuard and OpenVPN.
--
-- Changes:
--   1. Extend peer_routing_rules with ipsec_connection_id + ipsec_overlay_exit_id
--   2. Update client_protocol CHECK to include 'ipsec'
--   3. Create ipsec_bypass_networks table (split tunneling per connection)
--   4. Recreate unified_client_routing_rules view with IPSec UNION
--   5. Update get_client_routing_assignment() to handle IPSec
--   6. Update find_clients_on_unhealthy_exits() to handle IPSec
-- ============================================================================

-- ============================================================================
-- PART 1: EXTEND peer_routing_rules FOR IPSEC CLIENTS
-- ============================================================================

-- Add ipsec_connection_id column (FK to ipsec_connections)
ALTER TABLE peer_routing_rules
    ADD COLUMN IF NOT EXISTS ipsec_connection_id INTEGER;

-- Add ipsec_overlay_exit_id column (FK to ipsec_overlay_exits for exit target)
ALTER TABLE peer_routing_rules
    ADD COLUMN IF NOT EXISTS ipsec_overlay_exit_id INTEGER;

-- Add FK constraint for ipsec_connection_id
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'peer_routing_rules_ipsec_connection_fkey'
    ) THEN
        ALTER TABLE peer_routing_rules
            ADD CONSTRAINT peer_routing_rules_ipsec_connection_fkey
            FOREIGN KEY (ipsec_connection_id) REFERENCES ipsec_connections(id) ON DELETE CASCADE;
    END IF;
END $$;

-- Add FK constraint for ipsec_overlay_exit_id
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'peer_routing_rules_ipsec_exit_fkey'
    ) THEN
        ALTER TABLE peer_routing_rules
            ADD CONSTRAINT peer_routing_rules_ipsec_exit_fkey
            FOREIGN KEY (ipsec_overlay_exit_id) REFERENCES ipsec_overlay_exits(id) ON DELETE SET NULL;
    END IF;
END $$;

-- Update client_protocol CHECK constraint to include 'ipsec'
-- Drop old constraint, then add new one
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.check_constraints
        WHERE constraint_name = 'peer_routing_rules_client_protocol_check'
    ) THEN
        ALTER TABLE peer_routing_rules DROP CONSTRAINT peer_routing_rules_client_protocol_check;
    END IF;
    ALTER TABLE peer_routing_rules
        ADD CONSTRAINT peer_routing_rules_client_protocol_check
        CHECK (client_protocol IN ('wireguard', 'openvpn', 'ipsec'));
END $$;

-- Indexes for IPSec lookups
CREATE INDEX IF NOT EXISTS idx_peer_routing_rules_ipsec_connection
    ON peer_routing_rules(ipsec_connection_id)
    WHERE ipsec_connection_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_peer_routing_rules_ipsec_exit
    ON peer_routing_rules(ipsec_overlay_exit_id)
    WHERE ipsec_overlay_exit_id IS NOT NULL;

COMMENT ON COLUMN peer_routing_rules.ipsec_connection_id IS 'Reference to IPSec connection for overlay client routing';
COMMENT ON COLUMN peer_routing_rules.ipsec_overlay_exit_id IS 'IPSec overlay exit to route traffic through';

-- ============================================================================
-- PART 2: CREATE ipsec_bypass_networks TABLE (split tunneling)
-- ============================================================================

CREATE TABLE IF NOT EXISTS ipsec_bypass_networks (
    id SERIAL PRIMARY KEY,
    connection_id INTEGER NOT NULL REFERENCES ipsec_connections(id) ON DELETE CASCADE,
    network CIDR NOT NULL,
    description VARCHAR(255),
    enabled BOOLEAN DEFAULT true,
    priority INTEGER DEFAULT 100,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    CONSTRAINT ipsec_bypass_network_unique UNIQUE(connection_id, network)
);

CREATE INDEX IF NOT EXISTS idx_ipsec_bypass_networks_connection
    ON ipsec_bypass_networks(connection_id);

CREATE INDEX IF NOT EXISTS idx_ipsec_bypass_networks_enabled
    ON ipsec_bypass_networks(connection_id, enabled)
    WHERE enabled = true;

COMMENT ON TABLE ipsec_bypass_networks IS 'Per-connection bypass networks for IPSec split tunneling';

-- ============================================================================
-- PART 3: RECREATE unified_client_routing_rules VIEW WITH IPSEC
-- ============================================================================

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
        WHEN r.ipsec_overlay_exit_id IS NOT NULL THEN 'ipsec'
        ELSE NULL
    END AS exit_protocol,
    COALESCE(r.routing_provider_peer_id, r.openvpn_exit_id, r.ipsec_overlay_exit_id) AS exit_id,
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
        WHEN r.ipsec_overlay_exit_id IS NOT NULL THEN 'ipsec'
        ELSE NULL
    END AS exit_protocol,
    COALESCE(r.routing_provider_peer_id, r.openvpn_exit_id, r.ipsec_overlay_exit_id) AS exit_id,
    r.round_robin_region,
    r.round_robin_interval_seconds,
    r.enabled,
    r.created_at,
    r.updated_at
FROM peer_routing_rules r
JOIN openvpn_clients c ON r.openvpn_client_id = c.id
JOIN openvpn_interfaces oi ON c.interface_id = oi.id
WHERE r.openvpn_client_id IS NOT NULL
  AND r.client_protocol = 'openvpn'

UNION ALL

-- IPSec clients with routing rules
SELECT
    'ipsec'::VARCHAR(20) AS client_protocol,
    r.ipsec_connection_id AS client_id,
    ic.connection_name AS client_name,
    ic.virtual_ip AS client_network,
    ii.agent_id,
    ii.interface_name AS client_interface_name,
    r.routing_policy,
    r.protocol_preference,
    CASE
        WHEN r.routing_provider_peer_id IS NOT NULL THEN 'wireguard'
        WHEN r.openvpn_exit_id IS NOT NULL THEN 'openvpn'
        WHEN r.ipsec_overlay_exit_id IS NOT NULL THEN 'ipsec'
        ELSE NULL
    END AS exit_protocol,
    COALESCE(r.routing_provider_peer_id, r.openvpn_exit_id, r.ipsec_overlay_exit_id) AS exit_id,
    r.round_robin_region,
    r.round_robin_interval_seconds,
    r.enabled,
    r.created_at,
    r.updated_at
FROM peer_routing_rules r
JOIN ipsec_connections ic ON r.ipsec_connection_id = ic.id
JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
WHERE r.ipsec_connection_id IS NOT NULL
  AND r.client_protocol = 'ipsec';

COMMENT ON VIEW unified_client_routing_rules IS 'Unified view of routing rules for WireGuard, OpenVPN, and IPSec clients';

-- ============================================================================
-- PART 4: UPDATE get_client_routing_assignment() FOR IPSEC
-- ============================================================================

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
            WHEN r.exit_protocol = 'ipsec' THEN ie.exit_name
            ELSE NULL::VARCHAR(255)
        END AS exit_name,
        r.routing_policy,
        CASE
            WHEN r.exit_protocol = 'wireguard' THEN wp.network_namespace
            WHEN r.exit_protocol = 'openvpn' THEN oe.network_namespace
            WHEN r.exit_protocol = 'ipsec' THEN ie.network_namespace
            ELSE NULL::VARCHAR(255)
        END AS namespace,
        CASE
            WHEN r.exit_protocol = 'wireguard' THEN wp.veth_host
            WHEN r.exit_protocol = 'openvpn' THEN oe.veth_host
            WHEN r.exit_protocol = 'ipsec' THEN ie.veth_host
            ELSE NULL::VARCHAR(20)
        END AS veth_host,
        CASE
            WHEN r.exit_protocol = 'wireguard' THEN wp.veth_namespace
            WHEN r.exit_protocol = 'openvpn' THEN oe.veth_namespace
            WHEN r.exit_protocol = 'ipsec' THEN ie.veth_namespace
            ELSE NULL::VARCHAR(20)
        END AS veth_ns
    FROM unified_client_routing_rules r
    LEFT JOIN wireguard_peers wp ON r.exit_protocol = 'wireguard' AND r.exit_id = wp.id
    LEFT JOIN openvpn_overlay_exits oe ON r.exit_protocol = 'openvpn' AND r.exit_id = oe.id
    LEFT JOIN ipsec_overlay_exits ie ON r.exit_protocol = 'ipsec' AND r.exit_id = ie.id
    WHERE r.client_id = p_client_id
      AND r.client_protocol = p_client_protocol
      AND r.enabled = true
    LIMIT 1;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION get_client_routing_assignment IS 'Returns current routing assignment for a client (WireGuard, OpenVPN, or IPSec)';

-- ============================================================================
-- PART 5: UPDATE find_clients_on_unhealthy_exits() FOR IPSEC
-- ============================================================================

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
      AND (oe.health_status = 'unhealthy' OR oe.is_active = false)

    UNION ALL

    -- IPSec clients on unhealthy WireGuard exits
    SELECT
        'ipsec'::VARCHAR(20) AS client_protocol,
        r.ipsec_connection_id AS client_id,
        ic.connection_name AS client_name,
        ii.agent_id,
        'wireguard'::VARCHAR(20) AS current_exit_protocol,
        r.routing_provider_peer_id AS current_exit_id,
        ep.peer_name AS current_exit_name,
        r.routing_policy,
        r.protocol_preference
    FROM peer_routing_rules r
    JOIN ipsec_connections ic ON r.ipsec_connection_id = ic.id
    JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
    JOIN wireguard_peers ep ON r.routing_provider_peer_id = ep.id
    WHERE r.enabled = true
      AND r.client_protocol = 'ipsec'
      AND r.routing_provider_peer_id IS NOT NULL
      AND (ep.health_status = 'unhealthy' OR ep.is_connected = false)

    UNION ALL

    -- IPSec clients on unhealthy OpenVPN exits
    SELECT
        'ipsec'::VARCHAR(20) AS client_protocol,
        r.ipsec_connection_id AS client_id,
        ic.connection_name AS client_name,
        ii.agent_id,
        'openvpn'::VARCHAR(20) AS current_exit_protocol,
        r.openvpn_exit_id AS current_exit_id,
        oe.exit_name AS current_exit_name,
        r.routing_policy,
        r.protocol_preference
    FROM peer_routing_rules r
    JOIN ipsec_connections ic ON r.ipsec_connection_id = ic.id
    JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
    JOIN openvpn_overlay_exits oe ON r.openvpn_exit_id = oe.id
    WHERE r.enabled = true
      AND r.client_protocol = 'ipsec'
      AND r.openvpn_exit_id IS NOT NULL
      AND (oe.health_status = 'unhealthy' OR oe.is_active = false)

    UNION ALL

    -- IPSec clients on unhealthy IPSec exits
    SELECT
        'ipsec'::VARCHAR(20) AS client_protocol,
        r.ipsec_connection_id AS client_id,
        ic.connection_name AS client_name,
        ii.agent_id,
        'ipsec'::VARCHAR(20) AS current_exit_protocol,
        r.ipsec_overlay_exit_id AS current_exit_id,
        ie.exit_name AS current_exit_name,
        r.routing_policy,
        r.protocol_preference
    FROM peer_routing_rules r
    JOIN ipsec_connections ic ON r.ipsec_connection_id = ic.id
    JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
    JOIN ipsec_overlay_exits ie ON r.ipsec_overlay_exit_id = ie.id
    WHERE r.enabled = true
      AND r.client_protocol = 'ipsec'
      AND r.ipsec_overlay_exit_id IS NOT NULL
      AND (ie.health_status = 'unhealthy' OR ie.is_active = false)

    UNION ALL

    -- WireGuard clients on unhealthy IPSec exits
    SELECT
        'wireguard'::VARCHAR(20) AS client_protocol,
        r.peer_id AS client_id,
        p.peer_name AS client_name,
        i.agent_id,
        'ipsec'::VARCHAR(20) AS current_exit_protocol,
        r.ipsec_overlay_exit_id AS current_exit_id,
        ie.exit_name AS current_exit_name,
        r.routing_policy,
        r.protocol_preference
    FROM peer_routing_rules r
    JOIN wireguard_peers p ON r.peer_id = p.id
    JOIN wireguard_interfaces i ON p.interface_id = i.id
    JOIN ipsec_overlay_exits ie ON r.ipsec_overlay_exit_id = ie.id
    WHERE r.enabled = true
      AND r.ipsec_overlay_exit_id IS NOT NULL
      AND (ie.health_status = 'unhealthy' OR ie.is_active = false)

    UNION ALL

    -- OpenVPN clients on unhealthy IPSec exits
    SELECT
        'openvpn'::VARCHAR(20) AS client_protocol,
        r.openvpn_client_id AS client_id,
        c.client_name,
        oi.agent_id,
        'ipsec'::VARCHAR(20) AS current_exit_protocol,
        r.ipsec_overlay_exit_id AS current_exit_id,
        ie.exit_name AS current_exit_name,
        r.routing_policy,
        r.protocol_preference
    FROM peer_routing_rules r
    JOIN openvpn_clients c ON r.openvpn_client_id = c.id
    JOIN openvpn_interfaces oi ON c.interface_id = oi.id
    JOIN ipsec_overlay_exits ie ON r.ipsec_overlay_exit_id = ie.id
    WHERE r.enabled = true
      AND r.client_protocol = 'openvpn'
      AND r.ipsec_overlay_exit_id IS NOT NULL
      AND (ie.health_status = 'unhealthy' OR ie.is_active = false);
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION find_clients_on_unhealthy_exits IS 'Finds all clients (WG/OVPN/IPSec) currently routed through unhealthy exits';

-- ============================================================================
-- PART 6: GRANT PERMISSIONS
-- ============================================================================

GRANT SELECT ON unified_client_routing_rules TO privycs;
GRANT SELECT, INSERT, UPDATE, DELETE ON ipsec_bypass_networks TO privycs;
GRANT USAGE, SELECT ON SEQUENCE ipsec_bypass_networks_id_seq TO privycs;
GRANT EXECUTE ON FUNCTION get_client_routing_assignment(INTEGER, VARCHAR) TO privycs;
GRANT EXECUTE ON FUNCTION find_clients_on_unhealthy_exits() TO privycs;

-- ============================================================================
-- PART 7: VERIFICATION
-- ============================================================================

DO $$
DECLARE
    v_col_count INTEGER;
    v_view_exists BOOLEAN;
    v_table_exists BOOLEAN;
    v_func_count INTEGER;
BEGIN
    -- Verify new columns in peer_routing_rules
    SELECT COUNT(*) INTO v_col_count
    FROM information_schema.columns
    WHERE table_name = 'peer_routing_rules'
      AND column_name IN ('ipsec_connection_id', 'ipsec_overlay_exit_id');

    IF v_col_count < 2 THEN
        RAISE EXCEPTION 'Missing columns in peer_routing_rules. Expected 2, got %', v_col_count;
    END IF;

    -- Verify ipsec_bypass_networks table
    SELECT EXISTS (
        SELECT 1 FROM information_schema.tables
        WHERE table_name = 'ipsec_bypass_networks'
    ) INTO v_table_exists;

    IF NOT v_table_exists THEN
        RAISE EXCEPTION 'ipsec_bypass_networks table not created';
    END IF;

    -- Verify unified view
    SELECT EXISTS (
        SELECT 1 FROM information_schema.views
        WHERE table_name = 'unified_client_routing_rules'
    ) INTO v_view_exists;

    IF NOT v_view_exists THEN
        RAISE EXCEPTION 'unified_client_routing_rules view not found';
    END IF;

    -- Verify functions
    SELECT COUNT(*) INTO v_func_count
    FROM information_schema.routines
    WHERE routine_name IN ('get_client_routing_assignment', 'find_clients_on_unhealthy_exits');

    IF v_func_count < 2 THEN
        RAISE EXCEPTION 'Missing functions. Expected 2, got %', v_func_count;
    END IF;

    RAISE NOTICE 'Migration 096: IPSec overlay client routing completed successfully';
    RAISE NOTICE '  - peer_routing_rules: ipsec_connection_id + ipsec_overlay_exit_id columns added';
    RAISE NOTICE '  - ipsec_bypass_networks table created';
    RAISE NOTICE '  - unified_client_routing_rules view updated with IPSec UNION';
    RAISE NOTICE '  - get_client_routing_assignment() updated for IPSec';
    RAISE NOTICE '  - find_clients_on_unhealthy_exits() updated for IPSec';
END $$;
