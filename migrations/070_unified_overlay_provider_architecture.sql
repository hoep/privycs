-- ============================================================================
-- UNIFIED OVERLAY PROVIDER ARCHITECTURE MIGRATION
-- ============================================================================
-- Version: 1.0.0
-- Date: 2026-01-01
-- Description: Unifies WireGuard and OpenVPN overlay provider architecture.
--              Creates m:n relationship between Provider Interfaces and Exits.
--              Enables same exit to be assigned to multiple provider interfaces.
-- Compliance: CLAUDE.md - Clean Architecture, proper indexes, no hardcoded values
-- ============================================================================

BEGIN;

-- ============================================================================
-- PART 1: OVERLAY PROVIDER INTERFACE EXITS (m:n Junction Table)
-- ============================================================================
-- This table creates a many-to-many relationship between Provider Interfaces
-- and Exit endpoints. Allows:
-- - One exit assigned to multiple provider interfaces
-- - Cross-protocol assignments (WireGuard exit in OpenVPN provider pool)
-- - Different priorities/weights per assignment

CREATE TABLE IF NOT EXISTS overlay_provider_interface_exits (
    id SERIAL PRIMARY KEY,

    -- ═══════════════════════════════════════════════════════════
    -- Provider Interface (virtual container)
    -- ═══════════════════════════════════════════════════════════
    interface_id INTEGER NOT NULL,
    interface_vpn_type VARCHAR(20) NOT NULL
        CHECK (interface_vpn_type IN ('wireguard', 'openvpn')),

    -- ═══════════════════════════════════════════════════════════
    -- Exit Endpoint
    -- Note: exit_id is VARCHAR to accommodate both UUID (WireGuard) and INTEGER (OpenVPN)
    -- ═══════════════════════════════════════════════════════════
    exit_id VARCHAR(36) NOT NULL,
    exit_vpn_type VARCHAR(20) NOT NULL
        CHECK (exit_vpn_type IN ('wireguard', 'openvpn')),

    -- ═══════════════════════════════════════════════════════════
    -- Assignment Configuration
    -- ═══════════════════════════════════════════════════════════
    priority INTEGER DEFAULT 100
        CHECK (priority >= 1 AND priority <= 1000),
    weight INTEGER DEFAULT 100
        CHECK (weight >= 0 AND weight <= 1000),
    enabled BOOLEAN DEFAULT true,

    -- ═══════════════════════════════════════════════════════════
    -- Metadata
    -- ═══════════════════════════════════════════════════════════
    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by VARCHAR(255),

    -- ═══════════════════════════════════════════════════════════
    -- Constraints
    -- ═══════════════════════════════════════════════════════════
    -- Unique assignment per interface-exit combination
    CONSTRAINT unique_interface_exit_assignment
        UNIQUE (interface_id, interface_vpn_type, exit_id, exit_vpn_type)
);

-- Add comments
COMMENT ON TABLE overlay_provider_interface_exits IS
    'm:n junction table for assigning exits to provider interfaces. Allows same exit in multiple pools.';
COMMENT ON COLUMN overlay_provider_interface_exits.interface_id IS
    'ID of the provider interface (wireguard_interfaces.id or openvpn_interfaces.id based on interface_vpn_type)';
COMMENT ON COLUMN overlay_provider_interface_exits.interface_vpn_type IS
    'VPN protocol of the provider interface: wireguard or openvpn';
COMMENT ON COLUMN overlay_provider_interface_exits.exit_id IS
    'ID of the exit (overlay_providers.id for WG or openvpn_overlay_exits.id for OVPN based on exit_vpn_type)';
COMMENT ON COLUMN overlay_provider_interface_exits.exit_vpn_type IS
    'VPN protocol of the exit endpoint: wireguard or openvpn';
COMMENT ON COLUMN overlay_provider_interface_exits.priority IS
    'Priority for exit selection (lower = higher priority). Default 100.';
COMMENT ON COLUMN overlay_provider_interface_exits.weight IS
    'Weight for load balancing. Higher weight = more traffic. Default 100.';

-- ============================================================================
-- PART 2: INDEXES FOR PERFORMANCE
-- ============================================================================

-- Index for querying exits by provider interface
CREATE INDEX IF NOT EXISTS idx_opie_interface
    ON overlay_provider_interface_exits(interface_id, interface_vpn_type);

-- Index for querying interfaces by exit
CREATE INDEX IF NOT EXISTS idx_opie_exit
    ON overlay_provider_interface_exits(exit_id, exit_vpn_type);

-- Index for enabled assignments only
CREATE INDEX IF NOT EXISTS idx_opie_enabled
    ON overlay_provider_interface_exits(interface_id, interface_vpn_type, enabled)
    WHERE enabled = true;

-- Index for priority-based selection
CREATE INDEX IF NOT EXISTS idx_opie_priority
    ON overlay_provider_interface_exits(interface_id, interface_vpn_type, priority, weight)
    WHERE enabled = true;

-- ============================================================================
-- PART 3: ADD INTERFACE_ID TO OVERLAY_PROVIDERS (WireGuard Exits)
-- ============================================================================
-- For backward compatibility, we add interface_id to overlay_providers
-- This allows direct FK relationship for simple use cases

ALTER TABLE overlay_providers
    ADD COLUMN IF NOT EXISTS interface_id INTEGER;

-- Add FK constraint (references wireguard_interfaces with role=overlay_providers)
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'overlay_providers_interface_id_fkey'
    ) THEN
        ALTER TABLE overlay_providers
            ADD CONSTRAINT overlay_providers_interface_id_fkey
            FOREIGN KEY (interface_id) REFERENCES wireguard_interfaces(id) ON DELETE SET NULL;
    END IF;
END $$;

-- Index for interface lookups
CREATE INDEX IF NOT EXISTS idx_overlay_providers_interface_id
    ON overlay_providers(interface_id)
    WHERE interface_id IS NOT NULL;

COMMENT ON COLUMN overlay_providers.interface_id IS
    'Optional direct FK to wireguard_interfaces for simple 1:n relationship. Use overlay_provider_interface_exits for m:n.';

-- ============================================================================
-- PART 4: ADD INTERFACE_ID TO OPENVPN_OVERLAY_EXITS
-- ============================================================================
-- For OpenVPN exits, add direct interface_id for simple cases

ALTER TABLE openvpn_overlay_exits
    ADD COLUMN IF NOT EXISTS interface_id INTEGER;

-- Add FK constraint (references openvpn_interfaces with role=overlay_providers)
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'openvpn_overlay_exits_interface_id_fkey'
    ) THEN
        ALTER TABLE openvpn_overlay_exits
            ADD CONSTRAINT openvpn_overlay_exits_interface_id_fkey
            FOREIGN KEY (interface_id) REFERENCES openvpn_interfaces(id) ON DELETE SET NULL;
    END IF;
END $$;

-- Index for interface lookups
CREATE INDEX IF NOT EXISTS idx_openvpn_exits_interface_id
    ON openvpn_overlay_exits(interface_id)
    WHERE interface_id IS NOT NULL;

COMMENT ON COLUMN openvpn_overlay_exits.interface_id IS
    'Optional direct FK to openvpn_interfaces for simple 1:n relationship. Use overlay_provider_interface_exits for m:n.';

-- ============================================================================
-- PART 5: UPDATED_AT TRIGGER
-- ============================================================================

CREATE OR REPLACE FUNCTION update_overlay_provider_interface_exits_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trigger_opie_updated_at ON overlay_provider_interface_exits;
CREATE TRIGGER trigger_opie_updated_at
    BEFORE UPDATE ON overlay_provider_interface_exits
    FOR EACH ROW
    EXECUTE FUNCTION update_overlay_provider_interface_exits_timestamp();

-- ============================================================================
-- PART 6: VIEW FOR UNIFIED EXIT LISTING
-- ============================================================================
-- Unified view to query all exits with their interface assignments

CREATE OR REPLACE VIEW unified_provider_exits AS
-- WireGuard exits with their assignments
SELECT
    'wireguard'::VARCHAR(20) AS exit_vpn_type,
    op.id::VARCHAR(36) AS exit_id,
    op.provider_name AS exit_name,
    op.country_code,
    op.city,
    op.peer_endpoint AS endpoint,
    op.health_status,
    op.latency_ms,
    op.interface_id AS direct_interface_id,
    'wireguard'::VARCHAR(20) AS direct_interface_type,
    wi.interface_name AS direct_interface_name,
    wi.agent_id AS direct_agent_id,
    op.created_at,
    op.updated_at
FROM overlay_providers op
LEFT JOIN wireguard_interfaces wi ON op.interface_id = wi.id

UNION ALL

-- OpenVPN exits with their assignments
SELECT
    'openvpn'::VARCHAR(20) AS exit_vpn_type,
    oe.id::VARCHAR(36) AS exit_id,
    oe.exit_name,
    oe.country_code,
    oe.city,
    CONCAT(oe.server_hostname, ':', oe.port) AS endpoint,
    oe.health_status,
    oe.latency_ms,
    oe.interface_id AS direct_interface_id,
    'openvpn'::VARCHAR(20) AS direct_interface_type,
    oi.interface_name AS direct_interface_name,
    oi.agent_id AS direct_agent_id,
    oe.created_at,
    oe.updated_at
FROM openvpn_overlay_exits oe
LEFT JOIN openvpn_interfaces oi ON oe.interface_id = oi.id;

COMMENT ON VIEW unified_provider_exits IS
    'Unified view of all overlay exits (WireGuard and OpenVPN) with their direct interface assignments';

-- ============================================================================
-- PART 7: VIEW FOR INTERFACE-EXIT ASSIGNMENTS
-- ============================================================================
-- View showing all m:n assignments between interfaces and exits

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
        WHEN a.exit_vpn_type = 'wireguard' THEN op.provider_name
        WHEN a.exit_vpn_type = 'openvpn' THEN oe.exit_name
    END AS exit_name,
    CASE
        WHEN a.exit_vpn_type = 'wireguard' THEN op.country_code
        WHEN a.exit_vpn_type = 'openvpn' THEN oe.country_code
    END AS country_code,
    CASE
        WHEN a.exit_vpn_type = 'wireguard' THEN op.health_status
        WHEN a.exit_vpn_type = 'openvpn' THEN oe.health_status
    END AS health_status,
    CASE
        WHEN a.exit_vpn_type = 'wireguard' THEN op.latency_ms
        WHEN a.exit_vpn_type = 'openvpn' THEN oe.latency_ms
    END AS latency_ms,
    a.priority,
    a.weight,
    a.enabled,
    a.created_at,
    a.updated_at
FROM overlay_provider_interface_exits a
LEFT JOIN wireguard_interfaces wi ON a.interface_vpn_type = 'wireguard' AND a.interface_id = wi.id
LEFT JOIN openvpn_interfaces oi ON a.interface_vpn_type = 'openvpn' AND a.interface_id = oi.id
LEFT JOIN overlay_providers op ON a.exit_vpn_type = 'wireguard' AND a.exit_id = op.id::VARCHAR(36)
LEFT JOIN openvpn_overlay_exits oe ON a.exit_vpn_type = 'openvpn' AND a.exit_id = oe.id::VARCHAR(36);

COMMENT ON VIEW overlay_interface_exit_assignments IS
    'View of all m:n assignments between provider interfaces and exits with resolved names';

-- ============================================================================
-- PART 8: FUNCTION TO GET EXITS FOR PROVIDER INTERFACE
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
            WHEN a.exit_vpn_type = 'wireguard' THEN op.provider_name
            WHEN a.exit_vpn_type = 'openvpn' THEN oe.exit_name
        END::VARCHAR(255) AS exit_name,
        CASE
            WHEN a.exit_vpn_type = 'wireguard' THEN op.country_code
            WHEN a.exit_vpn_type = 'openvpn' THEN oe.country_code
        END::VARCHAR(2) AS country_code,
        CASE
            WHEN a.exit_vpn_type = 'wireguard' THEN op.peer_endpoint
            WHEN a.exit_vpn_type = 'openvpn' THEN CONCAT(oe.server_hostname, ':', oe.port)
        END::VARCHAR(255) AS endpoint,
        CASE
            WHEN a.exit_vpn_type = 'wireguard' THEN op.health_status
            WHEN a.exit_vpn_type = 'openvpn' THEN oe.health_status
        END::VARCHAR(50) AS health_status,
        CASE
            WHEN a.exit_vpn_type = 'wireguard' THEN op.latency_ms
            WHEN a.exit_vpn_type = 'openvpn' THEN oe.latency_ms
        END AS latency_ms,
        a.priority,
        a.weight,
        CASE
            WHEN a.exit_vpn_type = 'wireguard' THEN NULL::VARCHAR(255) -- WG uses different namespace field
            WHEN a.exit_vpn_type = 'openvpn' THEN oe.network_namespace
        END AS network_namespace
    FROM overlay_provider_interface_exits a
    LEFT JOIN overlay_providers op ON a.exit_vpn_type = 'wireguard' AND a.exit_id = op.id::VARCHAR(36)
    LEFT JOIN openvpn_overlay_exits oe ON a.exit_vpn_type = 'openvpn' AND a.exit_id = oe.id::VARCHAR(36)
    WHERE a.interface_id = p_interface_id
      AND a.interface_vpn_type = p_interface_vpn_type
      AND (NOT p_only_enabled OR a.enabled = true)
      AND (NOT p_only_healthy OR (
          (a.exit_vpn_type = 'wireguard' AND op.health_status = 'healthy') OR
          (a.exit_vpn_type = 'openvpn' AND oe.health_status = 'healthy')
      ))
    ORDER BY a.priority ASC, a.weight DESC, latency_ms ASC NULLS LAST;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION get_provider_interface_exits IS
    'Returns all exits assigned to a provider interface, optionally filtered by enabled/healthy status';

-- ============================================================================
-- PART 9: FUNCTION TO GET INTERFACES FOR EXIT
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
-- PART 10: GRANT PERMISSIONS
-- ============================================================================

GRANT SELECT, INSERT, UPDATE, DELETE ON overlay_provider_interface_exits TO privycs;
GRANT USAGE, SELECT ON SEQUENCE overlay_provider_interface_exits_id_seq TO privycs;
GRANT SELECT ON unified_provider_exits TO privycs;
GRANT SELECT ON overlay_interface_exit_assignments TO privycs;
GRANT EXECUTE ON FUNCTION get_provider_interface_exits(INTEGER, VARCHAR, BOOLEAN, BOOLEAN) TO privycs;
GRANT EXECUTE ON FUNCTION get_exit_provider_interfaces(VARCHAR, VARCHAR) TO privycs;

-- ============================================================================
-- PART 11: VERIFICATION
-- ============================================================================

DO $$
DECLARE
    v_table_exists BOOLEAN;
    v_col_count INTEGER;
    v_view_count INTEGER;
    v_func_count INTEGER;
BEGIN
    -- Check junction table exists
    SELECT EXISTS (
        SELECT 1 FROM information_schema.tables
        WHERE table_name = 'overlay_provider_interface_exits'
    ) INTO v_table_exists;

    IF NOT v_table_exists THEN
        RAISE EXCEPTION 'Junction table overlay_provider_interface_exits not created';
    END IF;

    -- Check new columns in overlay_providers
    SELECT COUNT(*) INTO v_col_count
    FROM information_schema.columns
    WHERE table_name = 'overlay_providers' AND column_name = 'interface_id';

    IF v_col_count < 1 THEN
        RAISE EXCEPTION 'Column interface_id not added to overlay_providers';
    END IF;

    -- Check new columns in openvpn_overlay_exits
    SELECT COUNT(*) INTO v_col_count
    FROM information_schema.columns
    WHERE table_name = 'openvpn_overlay_exits' AND column_name = 'interface_id';

    IF v_col_count < 1 THEN
        RAISE EXCEPTION 'Column interface_id not added to openvpn_overlay_exits';
    END IF;

    -- Check views exist
    SELECT COUNT(*) INTO v_view_count
    FROM information_schema.views
    WHERE table_name IN ('unified_provider_exits', 'overlay_interface_exit_assignments');

    IF v_view_count < 2 THEN
        RAISE EXCEPTION 'Views not created. Expected 2, got %', v_view_count;
    END IF;

    -- Check functions exist
    SELECT COUNT(*) INTO v_func_count
    FROM information_schema.routines
    WHERE routine_name IN ('get_provider_interface_exits', 'get_exit_provider_interfaces');

    IF v_func_count < 2 THEN
        RAISE EXCEPTION 'Functions not created. Expected 2, got %', v_func_count;
    END IF;

    RAISE NOTICE 'Migration 070_unified_overlay_provider_architecture completed successfully';
    RAISE NOTICE 'Created: overlay_provider_interface_exits junction table';
    RAISE NOTICE 'Added: interface_id to overlay_providers and openvpn_overlay_exits';
    RAISE NOTICE 'Created: 2 views for unified exit listing';
    RAISE NOTICE 'Created: 2 functions for exit/interface queries';
END $$;

COMMIT;

SELECT 'Migration 070_unified_overlay_provider_architecture completed successfully' AS status;
