-- ============================================================================
-- DROP OBSOLETE OVERLAY_PROVIDERS TABLE
-- ============================================================================
-- Version: 1.0.0
-- Date: 2026-01-01
-- Description: Removes the obsolete overlay_providers table which was never used.
--              WireGuard exits are stored as wireguard_peers on interfaces with
--              interface_role = 'overlay_providers' - NOT in this table.
-- Compliance: CLAUDE.md - Clean Architecture, remove dead code
-- ============================================================================

BEGIN;

-- ============================================================================
-- PART 1: VERIFICATION - TABLE MUST BE EMPTY
-- ============================================================================

DO $$
DECLARE
    v_count INTEGER;
BEGIN
    SELECT COUNT(*) INTO v_count FROM overlay_providers;
    IF v_count > 0 THEN
        RAISE EXCEPTION 'Cannot drop overlay_providers: table has % rows', v_count;
    END IF;
    RAISE NOTICE 'Verified: overlay_providers table is empty (0 rows)';
END $$;

-- ============================================================================
-- PART 2: DROP FOREIGN KEY CONSTRAINTS REFERENCING THIS TABLE
-- ============================================================================

-- server_routing_links.provider_id
ALTER TABLE server_routing_links
    DROP CONSTRAINT IF EXISTS server_routing_links_provider_id_fkey;

-- overlay_routing_policies.current_provider_id
ALTER TABLE overlay_routing_policies
    DROP CONSTRAINT IF EXISTS overlay_routing_policies_current_provider_id_fkey;

-- overlay_routing_policies.current_routing_interface_id
ALTER TABLE overlay_routing_policies
    DROP CONSTRAINT IF EXISTS overlay_routing_policies_current_routing_interface_id_fkey;

-- interface_config_imports.created_provider_id
ALTER TABLE interface_config_imports
    DROP CONSTRAINT IF EXISTS interface_config_imports_created_provider_id_fkey;

-- ============================================================================
-- PART 3: DROP THE OBSOLETE TABLE
-- ============================================================================

DROP TABLE IF EXISTS overlay_providers CASCADE;

-- ============================================================================
-- PART 4: CLEANUP - DROP NOW-ORPHANED COLUMNS (optional, can keep for future use)
-- ============================================================================

-- These columns now reference nothing, but we keep them for potential future use
-- with wireguard_peers references instead

COMMENT ON COLUMN server_routing_links.provider_id IS
    'DEPRECATED: Previously referenced overlay_providers. Now unused.';

COMMENT ON COLUMN overlay_routing_policies.current_provider_id IS
    'DEPRECATED: Previously referenced overlay_providers. Use wireguard_peers.id for WireGuard exits.';

COMMENT ON COLUMN interface_config_imports.created_provider_id IS
    'DEPRECATED: Previously referenced overlay_providers. Now unused.';

-- ============================================================================
-- PART 5: VERIFICATION
-- ============================================================================

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'overlay_providers') THEN
        RAISE EXCEPTION 'Failed to drop overlay_providers table';
    END IF;

    RAISE NOTICE 'SUCCESS: overlay_providers table dropped';
    RAISE NOTICE 'WireGuard exits are stored in wireguard_peers with interface_role=overlay_providers';
END $$;

COMMIT;

SELECT 'Migration 072: Dropped obsolete overlay_providers table' AS status;
