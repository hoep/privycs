-- ============================================================================
-- SHIELD-PROVIDER LINKS MIGRATION
-- ============================================================================
-- Version: 1.0.0
-- Date: 2025-12-27
-- Description: Creates infrastructure for linking Shield interfaces to Provider
--              tunnels. Supports all 4 protocol combinations:
--              - WireGuard Shield → WireGuard Provider
--              - WireGuard Shield → OpenVPN Provider
--              - OpenVPN Shield → WireGuard Provider
--              - OpenVPN Shield → OpenVPN Provider
-- Compliance: CLAUDE.md - Clean Architecture, proper indexes, parameterized queries
-- ============================================================================

BEGIN;

-- ============================================================================
-- PART 1: OVERLAY SHIELD-PROVIDER LINKS TABLE
-- ============================================================================
-- Central table for tracking Shield-Provider routing configurations
-- Gateway creates these links, Agent executes the routing commands

CREATE TABLE IF NOT EXISTS overlay_shield_provider_links (
    id SERIAL PRIMARY KEY,

    -- ═══════════════════════════════════════════════════════════
    -- Shield Interface (Client-facing interface)
    -- ═══════════════════════════════════════════════════════════
    shield_interface_id INTEGER NOT NULL,
    shield_interface_type VARCHAR(20) NOT NULL
        CHECK (shield_interface_type IN ('wireguard', 'openvpn')),
    shield_interface_name VARCHAR(255) NOT NULL,
    shield_agent_id VARCHAR(255) NOT NULL,
    shield_client_subnet VARCHAR(50) NOT NULL,  -- e.g., "10.100.113.0/24" or "10.8.0.0/24"

    -- ═══════════════════════════════════════════════════════════
    -- Provider (VPN Exit Tunnel)
    -- ═══════════════════════════════════════════════════════════
    provider_type VARCHAR(20) NOT NULL
        CHECK (provider_type IN ('wireguard', 'openvpn')),
    provider_agent_id VARCHAR(255) NOT NULL,

    -- WireGuard Provider (when provider_type = 'wireguard')
    provider_wg_peer_id INTEGER REFERENCES wireguard_peers(id) ON DELETE SET NULL,
    provider_wg_interface_id INTEGER REFERENCES wireguard_interfaces(id) ON DELETE SET NULL,

    -- OpenVPN Provider (when provider_type = 'openvpn')
    provider_ovpn_exit_id INTEGER REFERENCES openvpn_overlay_exits(id) ON DELETE SET NULL,
    provider_ovpn_provider_id INTEGER REFERENCES openvpn_overlay_providers(id) ON DELETE SET NULL,

    -- ═══════════════════════════════════════════════════════════
    -- Namespace & Veth Configuration (computed from provider)
    -- ═══════════════════════════════════════════════════════════
    provider_namespace VARCHAR(255) NOT NULL,
    provider_veth_host VARCHAR(50) NOT NULL,     -- v0-{id} (WG) or v0-ovpn-{id} (OVPN)
    provider_veth_ns VARCHAR(50) NOT NULL,       -- v1-{id} (WG) or v1-ovpn-{id} (OVPN)
    provider_veth_host_ip VARCHAR(50) NOT NULL,  -- 10.200.x.x (WG) or 10.201.x.x (OVPN)
    provider_veth_ns_ip VARCHAR(50) NOT NULL,
    provider_tunnel_device VARCHAR(20) NOT NULL, -- 'wg0' (WG) or 'tun0' (OVPN)

    -- ═══════════════════════════════════════════════════════════
    -- Routing Configuration
    -- ═══════════════════════════════════════════════════════════
    routing_table_base INTEGER DEFAULT 6000
        CHECK (routing_table_base >= 6000 AND routing_table_base < 7000),
    routing_priority INTEGER DEFAULT 100
        CHECK (routing_priority >= 1 AND routing_priority <= 32766),

    -- ═══════════════════════════════════════════════════════════
    -- Status & Health
    -- ═══════════════════════════════════════════════════════════
    link_status VARCHAR(20) DEFAULT 'pending'
        CHECK (link_status IN ('pending', 'activating', 'active', 'error', 'deactivating', 'inactive')),
    last_error TEXT,
    routing_rules_count INTEGER DEFAULT 0,
    nat_rules_count INTEGER DEFAULT 0,
    return_routes_count INTEGER DEFAULT 0,

    -- ═══════════════════════════════════════════════════════════
    -- Timestamps
    -- ═══════════════════════════════════════════════════════════
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    activated_at TIMESTAMP WITH TIME ZONE,
    deactivated_at TIMESTAMP WITH TIME ZONE,

    -- ═══════════════════════════════════════════════════════════
    -- Constraints
    -- ═══════════════════════════════════════════════════════════
    -- Ensure unique shield-to-provider combination
    CONSTRAINT unique_shield_provider UNIQUE (shield_interface_id, shield_interface_type, provider_namespace),

    -- Validate WireGuard provider references
    CONSTRAINT valid_wg_provider CHECK (
        provider_type != 'wireguard' OR (provider_wg_peer_id IS NOT NULL AND provider_wg_interface_id IS NOT NULL)
    ),

    -- Validate OpenVPN provider references
    CONSTRAINT valid_ovpn_provider CHECK (
        provider_type != 'openvpn' OR provider_ovpn_exit_id IS NOT NULL
    )
);

-- ============================================================================
-- PART 2: INDEXES
-- ============================================================================

CREATE INDEX IF NOT EXISTS idx_ospl_shield ON overlay_shield_provider_links(shield_interface_id, shield_interface_type);
CREATE INDEX IF NOT EXISTS idx_ospl_provider_wg ON overlay_shield_provider_links(provider_wg_peer_id) WHERE provider_type = 'wireguard';
CREATE INDEX IF NOT EXISTS idx_ospl_provider_ovpn ON overlay_shield_provider_links(provider_ovpn_exit_id) WHERE provider_type = 'openvpn';
CREATE INDEX IF NOT EXISTS idx_ospl_status ON overlay_shield_provider_links(link_status);
CREATE INDEX IF NOT EXISTS idx_ospl_agent ON overlay_shield_provider_links(shield_agent_id);
CREATE INDEX IF NOT EXISTS idx_ospl_provider_agent ON overlay_shield_provider_links(provider_agent_id);
CREATE INDEX IF NOT EXISTS idx_ospl_active ON overlay_shield_provider_links(link_status) WHERE link_status = 'active';

-- ============================================================================
-- PART 3: UNIFIED OVERLAY PROVIDERS VIEW
-- ============================================================================
-- View combining WireGuard and OpenVPN providers with veth configuration
-- Used by API to list available providers for shield linking

CREATE OR REPLACE VIEW v_overlay_providers AS
-- WireGuard Providers (peers on overlay_providers interfaces)
SELECT
    'wireguard'::VARCHAR(20) AS provider_type,
    p.id AS provider_id,
    p.peer_name AS provider_name,
    p.network_namespace AS namespace,
    CONCAT('v0-', p.id) AS veth_host,
    CONCAT('v1-', p.id) AS veth_ns,
    -- Calculate veth IPs based on peer ID (10.200.x.1/30 and 10.200.x.2/30)
    CONCAT('10.200.', (p.id % 255), '.1/30') AS veth_host_ip,
    CONCAT('10.200.', (p.id % 255), '.2/30') AS veth_ns_ip,
    'wg0'::VARCHAR(20) AS tunnel_device,
    i.agent_id,
    i.interface_name,
    COALESCE(p.provider_country_code, p.country_code) AS country_code,
    p.provider_city AS city,
    p.latency_ms,
    p.health_status,
    CASE WHEN p.is_connected THEN true ELSE false END AS is_active,
    p.last_handshake AS last_connected_at
FROM wireguard_peers p
JOIN wireguard_interfaces i ON p.interface_id = i.id
WHERE i.interface_role = 'overlay_providers'
  AND p.network_namespace IS NOT NULL

UNION ALL

-- OpenVPN Providers (exits with namespaces)
SELECT
    'openvpn'::VARCHAR(20) AS provider_type,
    e.id AS provider_id,
    e.exit_name AS provider_name,
    COALESCE(e.network_namespace, CONCAT('ns-ovpn-', e.exit_name)) AS namespace,
    COALESCE(e.veth_host, CONCAT('v0-ovpn-', e.id)) AS veth_host,
    COALESCE(e.veth_namespace, CONCAT('v1-ovpn-', e.id)) AS veth_ns,
    -- Calculate veth IPs based on exit ID (10.201.x.1/30 and 10.201.x.2/30)
    COALESCE(
        CONCAT(split_part(e.veth_subnet::TEXT, '/', 1)),
        CONCAT('10.201.', (e.id % 255), '.1/30')
    ) AS veth_host_ip,
    CONCAT('10.201.', (e.id % 255), '.2/30') AS veth_ns_ip,
    'tun0'::VARCHAR(20) AS tunnel_device,
    pr.agent_id,
    CONCAT('ovpn-', pr.name) AS interface_name,
    e.country_code,
    e.city,
    e.latency_ms,
    e.health_status,
    e.is_active,
    e.last_connected_at
FROM openvpn_overlay_exits e
JOIN openvpn_overlay_providers pr ON e.provider_id = pr.id
WHERE e.is_active = true
   OR e.network_namespace IS NOT NULL;

COMMENT ON VIEW v_overlay_providers IS 'Unified view of WireGuard and OpenVPN overlay providers for shield linking';

-- ============================================================================
-- PART 4: SHIELD INTERFACES VIEW
-- ============================================================================
-- View combining WireGuard and OpenVPN shield interfaces

CREATE OR REPLACE VIEW v_shield_interfaces AS
-- WireGuard Shield Interfaces (overlay_clients)
SELECT
    'wireguard'::VARCHAR(20) AS interface_type,
    i.id AS interface_id,
    i.interface_name,
    i.agent_id,
    i.address AS client_subnet,  -- Extract subnet from interface address
    i.overlay_provider_interface_id,
    i.overlay_routing_policy,
    i.autostart,
    CASE WHEN i.status = 'active' THEN true ELSE false END AS is_active
FROM wireguard_interfaces i
WHERE i.interface_role = 'overlay_clients'

UNION ALL

-- OpenVPN Shield Interfaces (overlay_clients)
SELECT
    'openvpn'::VARCHAR(20) AS interface_type,
    c.id AS interface_id,
    c.interface_name,
    c.agent_id,
    c.network_address::TEXT AS client_subnet,
    c.routing_provider_id AS overlay_provider_interface_id,
    c.routing_policy AS overlay_routing_policy,
    c.autostart,
    c.is_running AS is_active
FROM openvpn_overlay_clients c
WHERE c.enabled = true;

COMMENT ON VIEW v_shield_interfaces IS 'Unified view of WireGuard and OpenVPN shield interfaces (overlay_clients)';

-- ============================================================================
-- PART 5: UPDATED_AT TRIGGER
-- ============================================================================

CREATE OR REPLACE FUNCTION update_shield_provider_link_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trigger_ospl_updated_at ON overlay_shield_provider_links;
CREATE TRIGGER trigger_ospl_updated_at
    BEFORE UPDATE ON overlay_shield_provider_links
    FOR EACH ROW EXECUTE FUNCTION update_shield_provider_link_timestamp();

-- ============================================================================
-- PART 6: HELPER FUNCTIONS
-- ============================================================================

-- Function to get the next available routing table number
CREATE OR REPLACE FUNCTION get_next_routing_table_number()
RETURNS INTEGER AS $$
DECLARE
    v_max_table INTEGER;
BEGIN
    SELECT COALESCE(MAX(routing_table_base), 5999) INTO v_max_table
    FROM overlay_shield_provider_links;

    -- Return next available, capped at 6999
    RETURN LEAST(v_max_table + 1, 6999);
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION get_next_routing_table_number IS 'Returns next available routing table number in 6000-6999 range';

-- Function to check if a link is valid for a given shield interface
CREATE OR REPLACE FUNCTION validate_shield_provider_link(
    p_shield_type VARCHAR(20),
    p_shield_id INTEGER,
    p_provider_type VARCHAR(20),
    p_provider_id INTEGER
) RETURNS TABLE (
    is_valid BOOLEAN,
    error_message TEXT,
    shield_subnet VARCHAR(50),
    provider_namespace VARCHAR(255)
) AS $$
DECLARE
    v_shield_exists BOOLEAN;
    v_provider_exists BOOLEAN;
    v_shield_subnet VARCHAR(50);
    v_provider_namespace VARCHAR(255);
BEGIN
    -- Check shield interface exists
    IF p_shield_type = 'wireguard' THEN
        SELECT EXISTS(
            SELECT 1 FROM wireguard_interfaces
            WHERE id = p_shield_id AND interface_role = 'overlay_clients'
        ), address INTO v_shield_exists, v_shield_subnet
        FROM wireguard_interfaces WHERE id = p_shield_id;
    ELSE
        SELECT EXISTS(
            SELECT 1 FROM openvpn_overlay_clients WHERE id = p_shield_id
        ), network_address::TEXT INTO v_shield_exists, v_shield_subnet
        FROM openvpn_overlay_clients WHERE id = p_shield_id;
    END IF;

    IF NOT v_shield_exists THEN
        RETURN QUERY SELECT false, 'Shield interface not found', NULL::VARCHAR(50), NULL::VARCHAR(255);
        RETURN;
    END IF;

    -- Check provider exists
    IF p_provider_type = 'wireguard' THEN
        SELECT EXISTS(
            SELECT 1 FROM wireguard_peers p
            JOIN wireguard_interfaces i ON p.interface_id = i.id
            WHERE p.id = p_provider_id
              AND i.interface_role = 'overlay_providers'
              AND p.network_namespace IS NOT NULL
        ), network_namespace INTO v_provider_exists, v_provider_namespace
        FROM wireguard_peers WHERE id = p_provider_id;
    ELSE
        SELECT EXISTS(
            SELECT 1 FROM openvpn_overlay_exits WHERE id = p_provider_id
        ), COALESCE(network_namespace, CONCAT('ns-ovpn-', exit_name)) INTO v_provider_exists, v_provider_namespace
        FROM openvpn_overlay_exits WHERE id = p_provider_id;
    END IF;

    IF NOT v_provider_exists THEN
        RETURN QUERY SELECT false, 'Provider not found or no namespace configured', v_shield_subnet, NULL::VARCHAR(255);
        RETURN;
    END IF;

    RETURN QUERY SELECT true, NULL::TEXT, v_shield_subnet, v_provider_namespace;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION validate_shield_provider_link IS 'Validates shield-provider link configuration before creation';

-- ============================================================================
-- PART 7: PERMISSIONS
-- ============================================================================

GRANT SELECT, INSERT, UPDATE, DELETE ON overlay_shield_provider_links TO privycs;
GRANT USAGE, SELECT ON SEQUENCE overlay_shield_provider_links_id_seq TO privycs;
GRANT SELECT ON v_overlay_providers TO privycs;
GRANT SELECT ON v_shield_interfaces TO privycs;
GRANT EXECUTE ON FUNCTION get_next_routing_table_number() TO privycs;
GRANT EXECUTE ON FUNCTION validate_shield_provider_link(VARCHAR, INTEGER, VARCHAR, INTEGER) TO privycs;

-- ============================================================================
-- PART 8: TABLE AND COLUMN COMMENTS
-- ============================================================================

COMMENT ON TABLE overlay_shield_provider_links IS 'Links Shield interfaces to Provider tunnels for overlay routing';
COMMENT ON COLUMN overlay_shield_provider_links.shield_interface_type IS 'Type of shield: wireguard or openvpn';
COMMENT ON COLUMN overlay_shield_provider_links.provider_type IS 'Type of provider tunnel: wireguard or openvpn';
COMMENT ON COLUMN overlay_shield_provider_links.provider_namespace IS 'Linux network namespace of provider (ns-{name} or ns-ovpn-{name})';
COMMENT ON COLUMN overlay_shield_provider_links.provider_tunnel_device IS 'Tunnel device in namespace: wg0 for WireGuard, tun0 for OpenVPN';
COMMENT ON COLUMN overlay_shield_provider_links.routing_table_base IS 'Linux routing table number (6000-6999 range)';
COMMENT ON COLUMN overlay_shield_provider_links.link_status IS 'Current status: pending, activating, active, error, deactivating, inactive';

-- ============================================================================
-- PART 9: VERIFICATION
-- ============================================================================

DO $$
DECLARE
    v_table_exists BOOLEAN;
    v_view_providers_exists BOOLEAN;
    v_view_shields_exists BOOLEAN;
    v_index_count INTEGER;
BEGIN
    -- Check table
    SELECT EXISTS(
        SELECT 1 FROM information_schema.tables
        WHERE table_schema = 'public' AND table_name = 'overlay_shield_provider_links'
    ) INTO v_table_exists;

    -- Check views
    SELECT EXISTS(
        SELECT 1 FROM information_schema.views
        WHERE table_schema = 'public' AND table_name = 'v_overlay_providers'
    ) INTO v_view_providers_exists;

    SELECT EXISTS(
        SELECT 1 FROM information_schema.views
        WHERE table_schema = 'public' AND table_name = 'v_shield_interfaces'
    ) INTO v_view_shields_exists;

    -- Count indexes
    SELECT COUNT(*) INTO v_index_count
    FROM pg_indexes
    WHERE tablename = 'overlay_shield_provider_links'
      AND schemaname = 'public';

    RAISE NOTICE 'Shield-Provider Links table created: %', v_table_exists;
    RAISE NOTICE 'v_overlay_providers view created: %', v_view_providers_exists;
    RAISE NOTICE 'v_shield_interfaces view created: %', v_view_shields_exists;
    RAISE NOTICE 'Indexes created: %', v_index_count;

    IF NOT v_table_exists THEN
        RAISE EXCEPTION 'overlay_shield_provider_links table not created';
    END IF;

    IF NOT v_view_providers_exists THEN
        RAISE EXCEPTION 'v_overlay_providers view not created';
    END IF;
END $$;

COMMIT;

SELECT 'Shield-Provider Links migration completed successfully' AS status;
