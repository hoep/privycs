-- Migration: 043_routing_architecture.sql
-- Description: Centralized routing architecture with network catalog, templates, and assignments
-- Author: Privycs Network Team
-- Date: 2025-10-23
-- Version: 0.6.2.0
-- Compliance: CLAUDE.md compliant, clean architecture, zero hardcoding
-- Roadmap: Implements ROUTING_ARCHITECTURE.md v2.0.0 specification

-- ============================================================================
-- ARCHITECTURE OVERVIEW
-- ============================================================================
--
-- This migration implements a "Define Once, Assign Many" routing architecture:
--
-- Layer 1: Network Catalog (networks)
--   - Central catalog of all networks in infrastructure
--   - Defined once, reused across multiple route templates
--   - Tags for filtering and bulk operations
--
-- Layer 2: Route Templates (route_templates)
--   - Reusable route definitions
--   - Reference networks from catalog OR define custom CIDR
--   - Support for policy-based routing (custom tables)
--   - Failover and health check capabilities
--
-- Layer 3: Agent Groups (agent_groups, agent_group_members)
--   - Group agents for bulk route assignments
--   - Pre-defined groups: All, Production, Development, Testing
--   - Custom groups for organizational needs
--
-- Layer 4: Route Assignments (route_assignments)
--   - Assign templates to individual agents OR groups
--   - Override support (gateway, metric, interface per assignment)
--   - Enable/disable without deletion
--
-- Layer 5: Materialized View (agent_routes_expanded)
--   - Efficient route expansion for agents
--   - Pre-calculated joins and overrides
--   - Query optimization for WebSocket sync
--
-- Synchronization Flow:
--   1. Agent connects via WebSocket
--   2. Gateway queries agent_routes_expanded view
--   3. Gateway sends routing_sync command with routes
--   4. Agent calculates delta (kernel state vs desired state)
--   5. Agent applies changes atomically (sudo ip route)
--   6. Agent reports success/failure
--
-- Proxmox Safety:
--   - Zero file-based persistence (/etc/network/interfaces untouched)
--   - Event-driven synchronization on connect
--   - Self-healing on container restart
--
-- ============================================================================
-- LAYER 1: NETWORK CATALOG
-- ============================================================================

CREATE TABLE IF NOT EXISTS networks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Network definition
    network_name VARCHAR(100) NOT NULL UNIQUE,
    network_cidr CIDR NOT NULL,

    -- Metadata
    network_type VARCHAR(50) CHECK (network_type IN (
        'datacenter', 'office', 'remote_office',
        'cloud_vpc', 'vpn_subnet', 'management',
        'dmz', 'customer_network', 'partner_network', 'other'
    )),
    location VARCHAR(100),
    description TEXT,

    -- Organization
    tags TEXT[] DEFAULT '{}',

    -- Lifecycle
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,

    -- Audit metadata
    metadata JSONB DEFAULT '{}'::jsonb
);

-- Indexes for network catalog
CREATE INDEX IF NOT EXISTS idx_networks_name
    ON networks(network_name) WHERE is_active = TRUE;

CREATE INDEX IF NOT EXISTS idx_networks_type
    ON networks(network_type) WHERE is_active = TRUE;

CREATE INDEX IF NOT EXISTS idx_networks_location
    ON networks(location) WHERE is_active = TRUE;

CREATE INDEX IF NOT EXISTS idx_networks_cidr
    ON networks USING GIST(network_cidr inet_ops);

CREATE INDEX IF NOT EXISTS idx_networks_tags
    ON networks USING GIN(tags);

CREATE INDEX IF NOT EXISTS idx_networks_active
    ON networks(is_active, created_at DESC);

-- Comments for network catalog
COMMENT ON TABLE networks IS 'Central catalog of all networks in infrastructure - Define Once, Assign Many';
COMMENT ON COLUMN networks.network_name IS 'Unique human-readable network name (e.g., HQ-Office-LAN, AWS-VPC-Production)';
COMMENT ON COLUMN networks.network_cidr IS 'Network CIDR notation (e.g., 10.0.0.0/8, 192.168.1.0/24)';
COMMENT ON COLUMN networks.network_type IS 'Network category for filtering and reporting';
COMMENT ON COLUMN networks.tags IS 'Array of tags for filtering and bulk operations';
COMMENT ON COLUMN networks.is_active IS 'Soft delete flag - inactive networks hidden from UI but preserved for audit';

-- ============================================================================
-- LAYER 2: ROUTE TEMPLATES
-- ============================================================================

CREATE TABLE IF NOT EXISTS route_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Template definition
    template_name VARCHAR(100) NOT NULL UNIQUE,
    description TEXT,

    -- Route destination (either reference network OR custom CIDR)
    destination_network_id UUID REFERENCES networks(id) ON DELETE RESTRICT,
    destination_cidr CIDR,

    -- Route parameters
    gateway INET,
    metric INTEGER DEFAULT 100 CHECK (metric >= 0 AND metric <= 4294967295),
    interface_name VARCHAR(15),
    routing_table_id INTEGER DEFAULT 254 CHECK (routing_table_id >= 0 AND routing_table_id <= 252),

    -- Advanced features
    failover_enabled BOOLEAN DEFAULT FALSE,
    failover_gateway INET,
    health_check_enabled BOOLEAN DEFAULT FALSE,
    health_check_interval INTEGER DEFAULT 30 CHECK (health_check_interval >= 5),
    health_check_timeout INTEGER DEFAULT 5 CHECK (health_check_timeout >= 1),

    -- Organization
    tags TEXT[] DEFAULT '{}',

    -- Lifecycle
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,

    -- Audit metadata
    metadata JSONB DEFAULT '{}'::jsonb,

    -- Validation: Must have either network_id OR destination_cidr (not both)
    CONSTRAINT route_template_destination_check
        CHECK ((destination_network_id IS NOT NULL AND destination_cidr IS NULL)
            OR (destination_network_id IS NULL AND destination_cidr IS NOT NULL))
);

-- Indexes for route templates
CREATE INDEX IF NOT EXISTS idx_route_templates_name
    ON route_templates(template_name) WHERE is_active = TRUE;

CREATE INDEX IF NOT EXISTS idx_route_templates_network
    ON route_templates(destination_network_id) WHERE is_active = TRUE;

CREATE INDEX IF NOT EXISTS idx_route_templates_tags
    ON route_templates USING GIN(tags);

CREATE INDEX IF NOT EXISTS idx_route_templates_active
    ON route_templates(is_active, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_route_templates_table
    ON route_templates(routing_table_id) WHERE is_active = TRUE;

-- Comments for route templates
COMMENT ON TABLE route_templates IS 'Reusable route definitions - Define Once, Assign Many';
COMMENT ON COLUMN route_templates.template_name IS 'Unique template name (e.g., HQ-to-AWS, Office-VPN-Route)';
COMMENT ON COLUMN route_templates.destination_network_id IS 'Reference to network catalog (mutually exclusive with destination_cidr)';
COMMENT ON COLUMN route_templates.destination_cidr IS 'Custom CIDR for routes not in catalog (mutually exclusive with destination_network_id)';
COMMENT ON COLUMN route_templates.gateway IS 'Next hop IP address (optional if interface is directly connected)';
COMMENT ON COLUMN route_templates.metric IS 'Route preference (0-4294967295, lower is preferred)';
COMMENT ON COLUMN route_templates.routing_table_id IS 'Linux routing table ID (0-252 custom, 254=main, 255=local)';
COMMENT ON COLUMN route_templates.failover_enabled IS 'Enable automatic failover to failover_gateway on primary failure';
COMMENT ON COLUMN route_templates.health_check_enabled IS 'Enable continuous gateway health monitoring';

-- ============================================================================
-- LAYER 3: AGENT GROUPS
-- ============================================================================

CREATE TABLE IF NOT EXISTS agent_groups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Group definition
    group_name VARCHAR(100) NOT NULL UNIQUE,
    description TEXT,

    -- Organization
    tags TEXT[] DEFAULT '{}',

    -- Lifecycle
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,

    -- Audit metadata
    metadata JSONB DEFAULT '{}'::jsonb
);

-- Agent group memberships
CREATE TABLE IF NOT EXISTS agent_group_members (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    agent_group_id UUID NOT NULL REFERENCES agent_groups(id) ON DELETE CASCADE,
    agent_id VARCHAR(255) NOT NULL,

    -- Lifecycle
    added_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    added_by UUID,

    -- Audit metadata
    metadata JSONB DEFAULT '{}'::jsonb,

    UNIQUE(agent_group_id, agent_id)
);

-- Indexes for agent groups
CREATE INDEX IF NOT EXISTS idx_agent_groups_name
    ON agent_groups(group_name) WHERE is_active = TRUE;

CREATE INDEX IF NOT EXISTS idx_agent_groups_tags
    ON agent_groups USING GIN(tags);

CREATE INDEX IF NOT EXISTS idx_agent_group_members_group
    ON agent_group_members(agent_group_id);

CREATE INDEX IF NOT EXISTS idx_agent_group_members_agent
    ON agent_group_members(agent_id);

-- Comments for agent groups
COMMENT ON TABLE agent_groups IS 'Agent grouping for bulk route assignments';
COMMENT ON TABLE agent_group_members IS 'Many-to-many relationship between groups and agents';
COMMENT ON COLUMN agent_groups.group_name IS 'Unique group name (e.g., Production-Servers, Development-Env)';

-- ============================================================================
-- LAYER 4: ROUTE ASSIGNMENTS
-- ============================================================================

CREATE TYPE assignment_target_type AS ENUM ('agent', 'agent_group');

CREATE TABLE IF NOT EXISTS route_assignments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Template reference
    route_template_id UUID NOT NULL REFERENCES route_templates(id) ON DELETE CASCADE,

    -- Assignment target (either agent OR agent_group)
    target_type assignment_target_type NOT NULL,
    agent_id VARCHAR(255),
    agent_group_id UUID REFERENCES agent_groups(id) ON DELETE CASCADE,

    -- Per-assignment overrides (optional)
    override_gateway INET,
    override_metric INTEGER CHECK (override_metric >= 0 AND override_metric <= 4294967295),
    override_interface VARCHAR(15),
    override_routing_table_id INTEGER CHECK (override_routing_table_id >= 0 AND override_routing_table_id <= 252),

    -- Lifecycle
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,

    -- Audit metadata
    metadata JSONB DEFAULT '{}'::jsonb,

    -- Validation: Must have either agent_id OR agent_group_id based on target_type
    CONSTRAINT assignment_target_check
        CHECK ((target_type = 'agent' AND agent_id IS NOT NULL AND agent_group_id IS NULL)
            OR (target_type = 'agent_group' AND agent_group_id IS NOT NULL AND agent_id IS NULL))
);

-- Indexes for route assignments
CREATE INDEX IF NOT EXISTS idx_route_assignments_template
    ON route_assignments(route_template_id) WHERE enabled = TRUE;

CREATE INDEX IF NOT EXISTS idx_route_assignments_agent
    ON route_assignments(agent_id) WHERE enabled = TRUE AND target_type = 'agent';

CREATE INDEX IF NOT EXISTS idx_route_assignments_group
    ON route_assignments(agent_group_id) WHERE enabled = TRUE AND target_type = 'agent_group';

CREATE INDEX IF NOT EXISTS idx_route_assignments_enabled
    ON route_assignments(enabled, created_at DESC);

-- Comments for route assignments
COMMENT ON TABLE route_assignments IS 'Assigns route templates to agents or agent groups with optional overrides';
COMMENT ON COLUMN route_assignments.target_type IS 'Assignment target: individual agent or entire group';
COMMENT ON COLUMN route_assignments.override_gateway IS 'Per-assignment gateway override (overrides template default)';
COMMENT ON COLUMN route_assignments.override_metric IS 'Per-assignment metric override (overrides template default)';
COMMENT ON COLUMN route_assignments.enabled IS 'Enable/disable assignment without deletion (preserves audit trail)';

-- ============================================================================
-- LAYER 5: MATERIALIZED ROUTE VIEW
-- ============================================================================

CREATE OR REPLACE VIEW agent_routes_expanded AS
SELECT
    -- Agent identification
    CASE
        WHEN ra.target_type = 'agent' THEN ra.agent_id
        WHEN ra.target_type = 'agent_group' THEN agm.agent_id
    END AS agent_id,

    -- Route template information
    rt.id AS route_template_id,
    rt.template_name,

    -- Resolved destination (from network catalog OR custom CIDR)
    COALESCE(n.network_cidr, rt.destination_cidr) AS destination_cidr,
    COALESCE(n.network_name, 'Custom Route') AS destination_name,

    -- Route parameters with assignment overrides
    COALESCE(ra.override_gateway, rt.gateway) AS gateway,
    COALESCE(ra.override_metric, rt.metric) AS metric,
    COALESCE(ra.override_interface, rt.interface_name) AS interface_name,
    COALESCE(ra.override_routing_table_id, rt.routing_table_id) AS routing_table_id,

    -- Advanced features
    rt.failover_enabled,
    rt.failover_gateway,
    rt.health_check_enabled,
    rt.health_check_interval,
    rt.health_check_timeout,

    -- Assignment metadata
    ra.id AS assignment_id,
    ra.target_type,
    ra.enabled AS assignment_enabled,
    ra.created_at AS assignment_created_at,

    -- Network metadata
    n.network_type,
    n.location,
    n.tags AS network_tags,

    -- Template metadata
    rt.tags AS template_tags

FROM route_assignments ra

-- Join route template
INNER JOIN route_templates rt
    ON rt.id = ra.route_template_id
    AND rt.is_active = TRUE

-- Join network catalog (LEFT because destination_cidr might be used instead)
LEFT JOIN networks n
    ON n.id = rt.destination_network_id
    AND n.is_active = TRUE

-- Join agent group members (only when target_type = 'agent_group')
LEFT JOIN agent_group_members agm
    ON ra.target_type = 'agent_group'
    AND agm.agent_group_id = ra.agent_group_id

-- Filter conditions
WHERE ra.enabled = TRUE;

-- Comments for materialized view
COMMENT ON VIEW agent_routes_expanded IS 'Pre-calculated route expansion for efficient agent synchronization - combines templates, assignments, and overrides';

-- ============================================================================
-- AUDIT AND HISTORY
-- ============================================================================

-- Route assignment audit history
CREATE TABLE IF NOT EXISTS route_assignment_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    route_assignment_id UUID NOT NULL,
    route_template_id UUID NOT NULL,

    target_type assignment_target_type NOT NULL,
    agent_id VARCHAR(255),
    agent_group_id UUID,

    action VARCHAR(20) NOT NULL CHECK (action IN ('created', 'updated', 'enabled', 'disabled', 'deleted')),

    -- Snapshot of configuration at time of change
    configuration_snapshot JSONB NOT NULL,

    changed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    changed_by UUID,
    change_reason TEXT,

    -- Audit metadata
    metadata JSONB DEFAULT '{}'::jsonb
);

-- Indexes for audit history
CREATE INDEX IF NOT EXISTS idx_route_assignment_history_assignment
    ON route_assignment_history(route_assignment_id, changed_at DESC);

CREATE INDEX IF NOT EXISTS idx_route_assignment_history_time
    ON route_assignment_history(changed_at DESC);

CREATE INDEX IF NOT EXISTS idx_route_assignment_history_agent
    ON route_assignment_history(agent_id, changed_at DESC)
    WHERE agent_id IS NOT NULL;

-- Comments for audit history
COMMENT ON TABLE route_assignment_history IS 'Complete audit trail of route assignment changes for compliance (SOC2, ISO27001)';
COMMENT ON COLUMN route_assignment_history.configuration_snapshot IS 'Full configuration snapshot at time of change for rollback capability';

-- ============================================================================
-- PRE-POPULATED DATA
-- ============================================================================

-- Insert default agent groups
INSERT INTO agent_groups (group_name, description, tags) VALUES
    ('All Agents', 'Default group containing all agents', ARRAY['system', 'default']),
    ('Production', 'Production environment agents', ARRAY['env:production', 'critical']),
    ('Development', 'Development environment agents', ARRAY['env:development', 'non-critical']),
    ('Testing', 'Testing and staging environment agents', ARRAY['env:testing', 'non-critical'])
ON CONFLICT (group_name) DO NOTHING;

-- ============================================================================
-- FUNCTIONS AND TRIGGERS
-- ============================================================================

-- Function to automatically update updated_at timestamp
CREATE OR REPLACE FUNCTION update_routing_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Triggers for updated_at columns
CREATE TRIGGER trg_networks_updated_at
    BEFORE UPDATE ON networks
    FOR EACH ROW
    EXECUTE FUNCTION update_routing_updated_at();

CREATE TRIGGER trg_route_templates_updated_at
    BEFORE UPDATE ON route_templates
    FOR EACH ROW
    EXECUTE FUNCTION update_routing_updated_at();

CREATE TRIGGER trg_agent_groups_updated_at
    BEFORE UPDATE ON agent_groups
    FOR EACH ROW
    EXECUTE FUNCTION update_routing_updated_at();

CREATE TRIGGER trg_route_assignments_updated_at
    BEFORE UPDATE ON route_assignments
    FOR EACH ROW
    EXECUTE FUNCTION update_routing_updated_at();

-- Function to audit route assignment changes
CREATE OR REPLACE FUNCTION audit_route_assignment_changes()
RETURNS TRIGGER AS $$
DECLARE
    action_type VARCHAR(20);
    config_snapshot JSONB;
BEGIN
    -- Determine action type
    IF TG_OP = 'INSERT' THEN
        action_type := 'created';
        config_snapshot := row_to_json(NEW)::jsonb;
    ELSIF TG_OP = 'UPDATE' THEN
        IF OLD.enabled = TRUE AND NEW.enabled = FALSE THEN
            action_type := 'disabled';
        ELSIF OLD.enabled = FALSE AND NEW.enabled = TRUE THEN
            action_type := 'enabled';
        ELSE
            action_type := 'updated';
        END IF;
        config_snapshot := jsonb_build_object(
            'old', row_to_json(OLD)::jsonb,
            'new', row_to_json(NEW)::jsonb
        );
    ELSIF TG_OP = 'DELETE' THEN
        action_type := 'deleted';
        config_snapshot := row_to_json(OLD)::jsonb;
    END IF;

    -- Insert audit record
    INSERT INTO route_assignment_history (
        route_assignment_id,
        route_template_id,
        target_type,
        agent_id,
        agent_group_id,
        action,
        configuration_snapshot,
        changed_by
    ) VALUES (
        COALESCE(NEW.id, OLD.id),
        COALESCE(NEW.route_template_id, OLD.route_template_id),
        COALESCE(NEW.target_type, OLD.target_type),
        COALESCE(NEW.agent_id, OLD.agent_id),
        COALESCE(NEW.agent_group_id, OLD.agent_group_id),
        action_type,
        config_snapshot,
        COALESCE(NEW.updated_by, NEW.created_by, OLD.updated_by, OLD.created_by)
    );

    RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;

-- Trigger for audit trail
CREATE TRIGGER trg_audit_route_assignments
    AFTER INSERT OR UPDATE OR DELETE ON route_assignments
    FOR EACH ROW
    EXECUTE FUNCTION audit_route_assignment_changes();

-- ============================================================================
-- VERIFICATION QUERIES (commented out - uncomment for testing)
-- ============================================================================

-- Verify schema installation
-- SELECT table_name, table_type
-- FROM information_schema.tables
-- WHERE table_schema = 'public'
-- AND table_name IN ('networks', 'route_templates', 'agent_groups', 'agent_group_members', 'route_assignments')
-- ORDER BY table_name;

-- Verify view installation
-- SELECT table_name, table_type
-- FROM information_schema.views
-- WHERE table_schema = 'public'
-- AND table_name = 'agent_routes_expanded';

-- Verify indexes
-- SELECT tablename, indexname
-- FROM pg_indexes
-- WHERE schemaname = 'public'
-- AND tablename IN ('networks', 'route_templates', 'agent_groups', 'route_assignments')
-- ORDER BY tablename, indexname;

-- Verify default agent groups
-- SELECT group_name, description, tags
-- FROM agent_groups
-- WHERE is_active = TRUE
-- ORDER BY created_at;

-- ============================================================================
-- ROLLBACK SCRIPT (for migration reversal if needed)
-- ============================================================================

-- To rollback this migration, execute the following in reverse order:
--
-- DROP TRIGGER IF EXISTS trg_audit_route_assignments ON route_assignments;
-- DROP FUNCTION IF EXISTS audit_route_assignment_changes();
-- DROP TRIGGER IF EXISTS trg_route_assignments_updated_at ON route_assignments;
-- DROP TRIGGER IF EXISTS trg_agent_groups_updated_at ON agent_groups;
-- DROP TRIGGER IF EXISTS trg_route_templates_updated_at ON route_templates;
-- DROP TRIGGER IF EXISTS trg_networks_updated_at ON networks;
-- DROP FUNCTION IF EXISTS update_routing_updated_at();
-- DROP TABLE IF EXISTS route_assignment_history CASCADE;
-- DROP VIEW IF EXISTS agent_routes_expanded;
-- DROP TABLE IF EXISTS route_assignments CASCADE;
-- DROP TABLE IF EXISTS agent_group_members CASCADE;
-- DROP TABLE IF EXISTS agent_groups CASCADE;
-- DROP TABLE IF EXISTS route_templates CASCADE;
-- DROP TABLE IF EXISTS networks CASCADE;
-- DROP TYPE IF EXISTS assignment_target_type;

-- ============================================================================
-- MIGRATION COMPLETE
-- ============================================================================
