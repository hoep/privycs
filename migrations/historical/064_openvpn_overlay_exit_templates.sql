-- ============================================================================
-- OPENVPN OVERLAY EXIT TEMPLATES MIGRATION
-- ============================================================================
-- Version: 1.0.0
-- Date: 2025-12-22
-- Description: Creates OpenVPN overlay exit templates for reusable exit configurations
--              Analog to peer_templates for WireGuard
-- Compliance: CLAUDE.md - Clean Architecture, proper indexes
-- ============================================================================

BEGIN;

-- ============================================================================
-- OPENVPN OVERLAY EXIT TEMPLATES
-- ============================================================================
-- Templates define default settings for creating exit points
-- Each template belongs to a provider and can be reused for multiple exits

CREATE TABLE IF NOT EXISTS openvpn_overlay_exit_templates (
    id SERIAL PRIMARY KEY,
    provider_id INTEGER NOT NULL REFERENCES openvpn_overlay_providers(id) ON DELETE CASCADE,

    -- Template Identification
    template_name VARCHAR(100) NOT NULL,
    description TEXT,

    -- Default Connection Settings
    default_port INTEGER DEFAULT 1194
        CHECK (default_port > 0 AND default_port <= 65535),
    default_protocol VARCHAR(10) DEFAULT 'udp'
        CHECK (default_protocol IN ('udp', 'tcp', 'udp6', 'tcp6')),

    -- Cipher and Auth overrides (NULL = use provider defaults)
    cipher VARCHAR(50),
    auth VARCHAR(50),

    -- Geo Targeting Preferences
    preferred_countries TEXT[] DEFAULT ARRAY[]::TEXT[],  -- ISO country codes
    excluded_countries TEXT[] DEFAULT ARRAY[]::TEXT[],   -- Countries to avoid
    preferred_region VARCHAR(20)                          -- europe, americas, asia, oceania, africa
        CHECK (preferred_region IS NULL OR preferred_region IN ('europe', 'americas', 'asia', 'oceania', 'africa', 'all')),

    -- Load Balancing & Routing
    default_weight INTEGER DEFAULT 100
        CHECK (default_weight >= 0 AND default_weight <= 1000),
    routing_mode VARCHAR(20) DEFAULT 'round_robin'
        CHECK (routing_mode IN ('round_robin', 'lowest_latency', 'geo_proximity', 'weighted', 'manual')),
    failover_enabled BOOLEAN DEFAULT true,
    failover_threshold INTEGER DEFAULT 3
        CHECK (failover_threshold >= 1 AND failover_threshold <= 100),
    health_check_interval INTEGER DEFAULT 30
        CHECK (health_check_interval >= 5 AND health_check_interval <= 3600),

    -- Network Namespace Configuration
    namespace_prefix VARCHAR(50),                         -- Prefix for generated namespace names
    veth_subnet_base CIDR,                                -- Base subnet for veth pairs

    -- Autostart Settings
    autostart BOOLEAN DEFAULT false,
    max_autostarted INTEGER DEFAULT 0                     -- 0 = unlimited
        CHECK (max_autostarted >= 0),
    autostart_regions TEXT[] DEFAULT ARRAY[]::TEXT[],     -- Regions to autostart in

    -- Capacity Limits
    max_connections INTEGER DEFAULT 1000
        CHECK (max_connections >= 0),

    -- Audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by VARCHAR(255),

    -- Ensure unique template names per provider
    UNIQUE(provider_id, template_name)
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_ovpn_exit_templates_provider
    ON openvpn_overlay_exit_templates(provider_id);

CREATE INDEX IF NOT EXISTS idx_ovpn_exit_templates_name
    ON openvpn_overlay_exit_templates(template_name);

CREATE INDEX IF NOT EXISTS idx_ovpn_exit_templates_routing
    ON openvpn_overlay_exit_templates(routing_mode);

CREATE INDEX IF NOT EXISTS idx_ovpn_exit_templates_autostart
    ON openvpn_overlay_exit_templates(autostart) WHERE autostart = true;

-- Comments
COMMENT ON TABLE openvpn_overlay_exit_templates IS 'Reusable configuration templates for OpenVPN overlay exits';
COMMENT ON COLUMN openvpn_overlay_exit_templates.template_name IS 'User-friendly template name';
COMMENT ON COLUMN openvpn_overlay_exit_templates.preferred_countries IS 'Array of ISO 3166-1 alpha-2 country codes (e.g., AT, DE, CH)';
COMMENT ON COLUMN openvpn_overlay_exit_templates.excluded_countries IS 'Countries to avoid when selecting exits';
COMMENT ON COLUMN openvpn_overlay_exit_templates.routing_mode IS 'How to select among multiple exits: round_robin, lowest_latency, geo_proximity, weighted, manual';
COMMENT ON COLUMN openvpn_overlay_exit_templates.failover_enabled IS 'Automatic failover to next exit on failure';
COMMENT ON COLUMN openvpn_overlay_exit_templates.failover_threshold IS 'Number of consecutive failures before failover';
COMMENT ON COLUMN openvpn_overlay_exit_templates.health_check_interval IS 'Seconds between health checks';
COMMENT ON COLUMN openvpn_overlay_exit_templates.namespace_prefix IS 'Prefix for generated namespace names (e.g., ns-ovpn-)';
COMMENT ON COLUMN openvpn_overlay_exit_templates.veth_subnet_base IS 'Base subnet for veth pairs (e.g., 10.201.0.0/16)';
COMMENT ON COLUMN openvpn_overlay_exit_templates.max_autostarted IS 'Maximum number of exits to auto-start (0 = unlimited)';
COMMENT ON COLUMN openvpn_overlay_exit_templates.autostart_regions IS 'Regions where exits should auto-start';

-- ============================================================================
-- OPTIONAL: Add template_id column to exits table for tracking
-- ============================================================================
-- This allows exits to reference the template they were created from

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'openvpn_overlay_exits'
        AND column_name = 'template_id'
    ) THEN
        ALTER TABLE openvpn_overlay_exits
        ADD COLUMN template_id INTEGER REFERENCES openvpn_overlay_exit_templates(id) ON DELETE SET NULL;

        CREATE INDEX IF NOT EXISTS idx_ovpn_exits_template
            ON openvpn_overlay_exits(template_id);

        COMMENT ON COLUMN openvpn_overlay_exits.template_id IS 'Reference to template used to create this exit (NULL if created manually)';
    END IF;
END $$;

-- ============================================================================
-- Trigger for updated_at
-- ============================================================================

CREATE OR REPLACE FUNCTION update_openvpn_exit_template_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trigger_openvpn_exit_template_updated_at ON openvpn_overlay_exit_templates;
CREATE TRIGGER trigger_openvpn_exit_template_updated_at
    BEFORE UPDATE ON openvpn_overlay_exit_templates
    FOR EACH ROW
    EXECUTE FUNCTION update_openvpn_exit_template_updated_at();

COMMIT;
