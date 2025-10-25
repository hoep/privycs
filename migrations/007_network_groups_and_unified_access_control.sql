-- Migration 007: Network Groups and Unified Access Control Matrix
-- Purpose: Introduce Network Groups and consolidate all access grants into unified matrix
-- Date: 2025-10-25
-- Author: Claude Code
--
-- This migration implements:
-- 1. Network Groups (logical grouping of networks)
-- 2. Unified Access Control Matrix (replaces user_network_access + group_network_access)
-- 3. Wildcard support for "All Users" and "All Networks"
-- 4. Data migration from old tables to new matrix

-- ============================================================================
-- PART 1: CREATE NEW TABLES
-- ============================================================================

-- Network Groups Table
-- Allows logical grouping of networks (e.g., "Cloud Networks", "Home Networks")
CREATE TABLE IF NOT EXISTS network_groups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    group_name VARCHAR(255) NOT NULL UNIQUE,
    description TEXT,
    color VARCHAR(7), -- Hex color for UI display (e.g., "#3B82F6")
    icon VARCHAR(50), -- Icon name for UI (e.g., "cloud", "home")
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by UUID,
    updated_by UUID
);

-- Network Group Members Table
-- Maps networks to groups (many-to-many relationship)
CREATE TABLE IF NOT EXISTS network_group_members (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    network_group_id UUID NOT NULL REFERENCES network_groups(id) ON DELETE CASCADE,
    network_id UUID NOT NULL REFERENCES networks(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by UUID,
    UNIQUE(network_group_id, network_id)
);

-- Unified Access Control Matrix Table
-- Consolidates all access grants (user + group + network groups + wildcards)
CREATE TABLE IF NOT EXISTS access_control_matrix (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- SUBJECT: WHO has access (exactly one must be set)
    user_id VARCHAR(255) REFERENCES users(id) ON DELETE CASCADE,
    user_group_id UUID REFERENCES user_groups(id) ON DELETE CASCADE,
    applies_to_all_users BOOLEAN DEFAULT FALSE,

    -- OBJECT: WHAT they can access (exactly one must be set)
    network_id UUID REFERENCES networks(id) ON DELETE CASCADE,
    network_group_id UUID REFERENCES network_groups(id) ON DELETE CASCADE,
    applies_to_all_networks BOOLEAN DEFAULT FALSE,

    -- Access Control Details
    access_type VARCHAR(50) NOT NULL CHECK (access_type IN ('full', 'restricted', 'deny')),
    allowed_protocols TEXT[], -- ['tcp', 'udp', 'icmp', 'all']
    allowed_ports INTEGER[],
    denied_ports INTEGER[],

    -- Rule Metadata
    priority INTEGER DEFAULT 100, -- Higher number = higher priority (1-1000)
    is_active BOOLEAN DEFAULT TRUE,
    starts_at TIMESTAMP, -- Optional: Grant becomes active at this time
    expires_at TIMESTAMP, -- Optional: Grant expires at this time

    -- Audit Trail
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by UUID,
    updated_by UUID,

    -- Source Tracking (for migration)
    migrated_from_table VARCHAR(50), -- 'user_network_access' or 'group_network_access'
    migrated_from_id UUID, -- Original grant ID

    -- Constraints
    CONSTRAINT check_subject_exclusive CHECK (
        (user_id IS NOT NULL)::int +
        (user_group_id IS NOT NULL)::int +
        (applies_to_all_users)::int = 1
    ),
    CONSTRAINT check_object_exclusive CHECK (
        (network_id IS NOT NULL)::int +
        (network_group_id IS NOT NULL)::int +
        (applies_to_all_networks)::int = 1
    ),
    CONSTRAINT check_priority_range CHECK (priority >= 1 AND priority <= 1000)
);

-- ============================================================================
-- PART 2: CREATE INDEXES
-- ============================================================================

-- Network Groups Indexes
CREATE INDEX idx_network_groups_active ON network_groups(is_active);
CREATE INDEX idx_network_groups_name ON network_groups(group_name);

-- Network Group Members Indexes
CREATE INDEX idx_network_group_members_group ON network_group_members(network_group_id);
CREATE INDEX idx_network_group_members_network ON network_group_members(network_id);

-- Access Control Matrix Indexes (Critical for Performance)
CREATE INDEX idx_acm_user ON access_control_matrix(user_id) WHERE user_id IS NOT NULL;
CREATE INDEX idx_acm_user_group ON access_control_matrix(user_group_id) WHERE user_group_id IS NOT NULL;
CREATE INDEX idx_acm_network ON access_control_matrix(network_id) WHERE network_id IS NOT NULL;
CREATE INDEX idx_acm_network_group ON access_control_matrix(network_group_id) WHERE network_group_id IS NOT NULL;
CREATE INDEX idx_acm_active ON access_control_matrix(is_active) WHERE is_active = TRUE;
CREATE INDEX idx_acm_priority ON access_control_matrix(priority DESC);
CREATE INDEX idx_acm_all_users ON access_control_matrix(applies_to_all_users) WHERE applies_to_all_users = TRUE;
CREATE INDEX idx_acm_all_networks ON access_control_matrix(applies_to_all_networks) WHERE applies_to_all_networks = TRUE;
CREATE INDEX idx_acm_expires ON access_control_matrix(expires_at) WHERE expires_at IS NOT NULL;

-- Composite index for fast user access resolution
CREATE INDEX idx_acm_user_resolution ON access_control_matrix(user_id, network_id, is_active)
    WHERE user_id IS NOT NULL AND network_id IS NOT NULL;

-- ============================================================================
-- PART 3: CREATE INITIAL NETWORK GROUPS
-- ============================================================================

-- Insert initial network groups
INSERT INTO network_groups (group_name, description, color, icon, created_at)
VALUES
    ('Cloud Networks', 'Networks hosted in cloud infrastructure (AWS, Azure, GCP)', '#3B82F6', 'cloud', CURRENT_TIMESTAMP),
    ('Home Networks', 'Home and personal networks', '#10B981', 'home', CURRENT_TIMESTAMP)
ON CONFLICT (group_name) DO NOTHING;

-- ============================================================================
-- PART 4: MIGRATE EXISTING DATA
-- ============================================================================

-- Migrate from user_network_access to access_control_matrix
INSERT INTO access_control_matrix (
    user_id,
    network_id,
    access_type,
    allowed_protocols,
    allowed_ports,
    denied_ports,
    priority,
    is_active,
    starts_at,
    expires_at,
    created_at,
    updated_at,
    created_by,
    updated_by,
    migrated_from_table,
    migrated_from_id
)
SELECT
    user_id,
    network_id,
    access_type,
    allowed_protocols,
    allowed_ports,
    denied_ports,
    priority,
    is_active,
    starts_at,
    expires_at,
    created_at,
    updated_at,
    created_by,
    updated_by,
    'user_network_access' as migrated_from_table,
    id as migrated_from_id
FROM user_network_access
WHERE NOT EXISTS (
    SELECT 1 FROM access_control_matrix acm
    WHERE acm.migrated_from_table = 'user_network_access'
    AND acm.migrated_from_id = user_network_access.id
);

-- Migrate from group_network_access to access_control_matrix
INSERT INTO access_control_matrix (
    user_group_id,
    network_id,
    access_type,
    allowed_protocols,
    allowed_ports,
    denied_ports,
    priority,
    is_active,
    starts_at,
    expires_at,
    created_at,
    updated_at,
    created_by,
    updated_by,
    migrated_from_table,
    migrated_from_id
)
SELECT
    user_group_id,
    network_id,
    access_type,
    allowed_protocols,
    allowed_ports,
    denied_ports,
    priority,
    is_active,
    starts_at,
    expires_at,
    created_at,
    updated_at,
    created_by,
    updated_by,
    'group_network_access' as migrated_from_table,
    id as migrated_from_id
FROM group_network_access
WHERE NOT EXISTS (
    SELECT 1 FROM access_control_matrix acm
    WHERE acm.migrated_from_table = 'group_network_access'
    AND acm.migrated_from_id = group_network_access.id
);

-- ============================================================================
-- PART 5: CREATE HELPER FUNCTIONS
-- ============================================================================

-- Function to resolve access for a specific user
CREATE OR REPLACE FUNCTION resolve_user_access(p_user_id VARCHAR(255), p_network_id UUID)
RETURNS TABLE (
    grant_id UUID,
    access_type VARCHAR(50),
    allowed_protocols TEXT[],
    allowed_ports INTEGER[],
    denied_ports INTEGER[],
    priority INTEGER,
    source VARCHAR(100)
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        acm.id as grant_id,
        acm.access_type,
        acm.allowed_protocols,
        acm.allowed_ports,
        acm.denied_ports,
        acm.priority,
        CASE
            WHEN acm.user_id IS NOT NULL THEN 'direct_user'
            WHEN acm.user_group_id IS NOT NULL THEN 'user_group'
            WHEN acm.applies_to_all_users THEN 'all_users'
            ELSE 'unknown'
        END as source
    FROM access_control_matrix acm
    LEFT JOIN user_group_members ugm ON acm.user_group_id = ugm.user_group_id
    LEFT JOIN network_group_members ngm ON acm.network_group_id = ngm.network_group_id
    WHERE acm.is_active = TRUE
        AND (acm.expires_at IS NULL OR acm.expires_at > CURRENT_TIMESTAMP)
        AND (acm.starts_at IS NULL OR acm.starts_at <= CURRENT_TIMESTAMP)
        AND (
            -- Direct user grant
            acm.user_id = p_user_id
            -- User group grant
            OR (acm.user_group_id IS NOT NULL AND ugm.user_id = p_user_id)
            -- All users grant
            OR acm.applies_to_all_users = TRUE
        )
        AND (
            -- Direct network grant
            acm.network_id = p_network_id
            -- Network group grant
            OR (acm.network_group_id IS NOT NULL AND ngm.network_id = p_network_id)
            -- All networks grant
            OR acm.applies_to_all_networks = TRUE
        )
    ORDER BY acm.priority DESC, acm.created_at DESC;
END;
$$ LANGUAGE plpgsql;

-- Function to check if user can access network (with DENY beats ALLOW logic)
CREATE OR REPLACE FUNCTION can_user_access_network(p_user_id VARCHAR(255), p_network_id UUID)
RETURNS BOOLEAN AS $$
DECLARE
    v_has_deny BOOLEAN;
    v_has_allow BOOLEAN;
BEGIN
    -- Check for DENY rules first (DENY beats ALLOW)
    SELECT EXISTS(
        SELECT 1 FROM resolve_user_access(p_user_id, p_network_id)
        WHERE access_type = 'deny'
    ) INTO v_has_deny;

    IF v_has_deny THEN
        RETURN FALSE;
    END IF;

    -- Check for ALLOW rules (full or restricted)
    SELECT EXISTS(
        SELECT 1 FROM resolve_user_access(p_user_id, p_network_id)
        WHERE access_type IN ('full', 'restricted')
    ) INTO v_has_allow;

    RETURN v_has_allow;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- PART 6: CREATE TRIGGERS FOR UPDATED_AT
-- ============================================================================

-- Trigger for network_groups
CREATE OR REPLACE FUNCTION update_network_groups_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_network_groups_updated_at
    BEFORE UPDATE ON network_groups
    FOR EACH ROW
    EXECUTE FUNCTION update_network_groups_updated_at();

-- Trigger for access_control_matrix
CREATE OR REPLACE FUNCTION update_access_control_matrix_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_access_control_matrix_updated_at
    BEFORE UPDATE ON access_control_matrix
    FOR EACH ROW
    EXECUTE FUNCTION update_access_control_matrix_updated_at();

-- ============================================================================
-- PART 7: VERIFICATION QUERIES
-- ============================================================================

-- Verify migration counts
DO $$
DECLARE
    v_old_user_grants INTEGER;
    v_old_group_grants INTEGER;
    v_new_grants INTEGER;
BEGIN
    SELECT COUNT(*) INTO v_old_user_grants FROM user_network_access;
    SELECT COUNT(*) INTO v_old_group_grants FROM group_network_access;
    SELECT COUNT(*) INTO v_new_grants FROM access_control_matrix;

    RAISE NOTICE 'Migration Summary:';
    RAISE NOTICE '  Old user_network_access grants: %', v_old_user_grants;
    RAISE NOTICE '  Old group_network_access grants: %', v_old_group_grants;
    RAISE NOTICE '  Total migrated grants: %', v_new_grants;
    RAISE NOTICE '  Network groups created: 2 (Cloud Networks, Home Networks)';
END $$;

-- ============================================================================
-- MIGRATION COMPLETE
-- ============================================================================
-- Next steps:
-- 1. Update backend code to use access_control_matrix
-- 2. Implement Access Control Engine for rule resolution
-- 3. Implement iptables rule generator
-- 4. Update API endpoints
-- 5. Update frontend to use new APIs
-- 6. After verification, can drop old tables:
--    DROP TABLE user_network_access;
--    DROP TABLE group_network_access;
-- ============================================================================
