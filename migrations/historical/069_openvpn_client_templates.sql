-- ============================================================================
-- OPENVPN CLIENT TEMPLATES MIGRATION
-- ============================================================================
-- Version: 1.0.0
-- Date: 2025-12-28
-- Description: Creates openvpn_client_templates table for reusable client
--              configuration templates (analog to WireGuard peer_templates)
-- Compliance: CLAUDE.md - Parameterized queries, proper indexes
-- ============================================================================

-- OpenVPN Client Templates: Reusable configuration templates for OpenVPN clients
-- This enables standardized client configurations with predefined routing,
-- DNS settings, and security options - mirroring WireGuard peer_templates pattern

CREATE TABLE IF NOT EXISTS openvpn_client_templates (
    id SERIAL PRIMARY KEY,
    template_name VARCHAR(100) NOT NULL,
    interface_id INTEGER NOT NULL REFERENCES openvpn_interfaces(id) ON DELETE CASCADE,

    -- Tunnel Configuration
    tunnel_type VARCHAR(10) NOT NULL CHECK (tunnel_type IN ('full', 'split')),
    redirect_gateway BOOLEAN DEFAULT false,

    -- Routing Configuration (mirrors WireGuard pattern)
    push_routes TEXT[] DEFAULT '{}',     -- Networks TO push to client (push "route ...")
    iroute TEXT[] DEFAULT '{}',          -- Networks FROM client (iroute x.x.x.x)

    -- DNS Configuration
    push_dns TEXT[] DEFAULT '{}',        -- DNS servers to push to client

    -- Additional Push Options
    push_options TEXT[] DEFAULT '{}',    -- Additional push directives (e.g., "route-gateway dhcp")

    -- Client Type
    client_type VARCHAR(50) DEFAULT 'standard' CHECK (
        client_type IN ('standard', 'site-to-site', 'mobile', 'server', 'router')
    ),

    -- Connection Options
    keepalive_ping INTEGER DEFAULT 10 CHECK (keepalive_ping >= 0 AND keepalive_ping <= 300),
    keepalive_timeout INTEGER DEFAULT 120 CHECK (keepalive_timeout >= 0 AND keepalive_timeout <= 3600),

    -- Security Options
    push_reset BOOLEAN DEFAULT false,    -- Reset server push options for this client

    -- Metadata
    description TEXT,
    created_by VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    -- Constraints
    CONSTRAINT unique_openvpn_template_per_interface UNIQUE (interface_id, template_name)
);

-- Index for fast template lookup by interface
CREATE INDEX IF NOT EXISTS idx_openvpn_client_templates_interface_id
    ON openvpn_client_templates(interface_id);

-- Index for template name searches
CREATE INDEX IF NOT EXISTS idx_openvpn_client_templates_name
    ON openvpn_client_templates(template_name);

-- Index for client type filtering
CREATE INDEX IF NOT EXISTS idx_openvpn_client_templates_type
    ON openvpn_client_templates(client_type);

-- Trigger for updated_at
DROP TRIGGER IF EXISTS trigger_openvpn_client_templates_updated_at ON openvpn_client_templates;
CREATE TRIGGER trigger_openvpn_client_templates_updated_at
    BEFORE UPDATE ON openvpn_client_templates
    FOR EACH ROW EXECUTE FUNCTION update_openvpn_updated_at();

-- ============================================================================
-- ADD TEMPLATE_ID TO OPENVPN_CLIENTS TABLE
-- ============================================================================
-- Allows clients to be created from templates

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'openvpn_clients' AND column_name = 'template_id'
    ) THEN
        ALTER TABLE openvpn_clients
            ADD COLUMN template_id INTEGER REFERENCES openvpn_client_templates(id) ON DELETE SET NULL;

        CREATE INDEX IF NOT EXISTS idx_openvpn_clients_template
            ON openvpn_clients(template_id) WHERE template_id IS NOT NULL;
    END IF;
END $$;

-- ============================================================================
-- COMMENTS
-- ============================================================================

COMMENT ON TABLE openvpn_client_templates IS
    'Reusable configuration templates for OpenVPN client provisioning (analog to WireGuard peer_templates)';

COMMENT ON COLUMN openvpn_client_templates.tunnel_type IS
    'full = route all traffic via redirect-gateway, split = route specific networks only';

COMMENT ON COLUMN openvpn_client_templates.push_routes IS
    'Networks accessible through the VPN server - pushed to client as "push route x.x.x.x"';

COMMENT ON COLUMN openvpn_client_templates.iroute IS
    'Networks behind the client that should be routed through it (internal routing)';

COMMENT ON COLUMN openvpn_client_templates.push_dns IS
    'DNS servers to push to client as "push dhcp-option DNS x.x.x.x"';

COMMENT ON COLUMN openvpn_client_templates.push_options IS
    'Additional push directives for advanced configurations';

COMMENT ON COLUMN openvpn_client_templates.client_type IS
    'Type of client: standard (remote access), site-to-site (branch office), mobile (nomadic), server (p2p server role), router (routing node)';

COMMENT ON COLUMN openvpn_client_templates.push_reset IS
    'If true, reset all server push options for this client (clean slate)';

-- ============================================================================
-- VERIFICATION
-- ============================================================================

DO $$
DECLARE
    table_exists BOOLEAN;
    column_exists BOOLEAN;
BEGIN
    -- Check table exists
    SELECT EXISTS (
        SELECT 1 FROM information_schema.tables
        WHERE table_schema = 'public' AND table_name = 'openvpn_client_templates'
    ) INTO table_exists;

    IF NOT table_exists THEN
        RAISE EXCEPTION 'openvpn_client_templates table was not created';
    END IF;

    -- Check template_id column was added to openvpn_clients
    SELECT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'openvpn_clients' AND column_name = 'template_id'
    ) INTO column_exists;

    IF NOT column_exists THEN
        RAISE EXCEPTION 'template_id column was not added to openvpn_clients';
    END IF;

    RAISE NOTICE 'OpenVPN Client Templates migration completed successfully';
END $$;

SELECT 'OpenVPN Client Templates migration completed' AS status;
