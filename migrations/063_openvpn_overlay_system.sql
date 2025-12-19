-- ============================================================================
-- OPENVPN OVERLAY SYSTEM MIGRATION
-- ============================================================================
-- Version: 1.0.0
-- Date: 2025-12-19
-- Description: Creates OpenVPN overlay tables analog to WireGuard overlay system
--              Enables unified cross-protocol routing (WireGuard + OpenVPN exits)
-- Compliance: CLAUDE.md - Clean Architecture, encryption, proper indexes
-- ============================================================================

BEGIN;

-- ============================================================================
-- PART 1: OPENVPN OVERLAY PROVIDERS
-- ============================================================================
-- Analog to wireguard_interfaces with interface_role='overlay_providers'
-- Contains provider-wide authentication and default settings

CREATE TABLE IF NOT EXISTS openvpn_overlay_providers (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,

    -- Identification
    name VARCHAR(255) NOT NULL,
    description TEXT,
    provider_type VARCHAR(50) NOT NULL DEFAULT 'custom'
        CHECK (provider_type IN ('mullvad', 'nordvpn', 'protonvpn', 'expressvpn', 'surfshark', 'custom')),

    -- ═══════════════════════════════════════════════════════════
    -- Authentication (Provider-wide, encrypted in DB)
    -- ═══════════════════════════════════════════════════════════
    auth_type VARCHAR(50) NOT NULL DEFAULT 'certificate'
        CHECK (auth_type IN ('certificate', 'userpass', 'certificate_userpass')),

    -- Certificates (PEM encoded)
    ca_certificate TEXT NOT NULL,
    client_certificate TEXT,                    -- Optional for userpass-only
    client_key_encrypted TEXT,                  -- AES-256-GCM encrypted

    -- User/Pass Auth (for providers like NordVPN)
    auth_username VARCHAR(255),
    auth_password_encrypted TEXT,               -- AES-256-GCM encrypted

    -- TLS Auth/Crypt (optional)
    tls_auth_key TEXT,                          -- ta.key content
    tls_auth_direction INTEGER                  -- 0 or 1
        CHECK (tls_auth_direction IS NULL OR tls_auth_direction IN (0, 1)),
    tls_crypt_key TEXT,                         -- tls-crypt key (alternative to tls-auth)

    -- ═══════════════════════════════════════════════════════════
    -- Default Connection Settings
    -- ═══════════════════════════════════════════════════════════
    default_port INTEGER DEFAULT 1194
        CHECK (default_port > 0 AND default_port <= 65535),
    default_protocol VARCHAR(10) DEFAULT 'udp'
        CHECK (default_protocol IN ('udp', 'tcp', 'udp6', 'tcp6')),
    default_cipher VARCHAR(50) DEFAULT 'AES-256-GCM',
    default_auth VARCHAR(50) DEFAULT 'SHA512',

    -- DCO (Data Channel Offload) - Kernel Mode
    use_dco BOOLEAN DEFAULT true,

    -- Additional OpenVPN options (appended to config)
    extra_options TEXT,

    -- ═══════════════════════════════════════════════════════════
    -- Status
    -- ═══════════════════════════════════════════════════════════
    enabled BOOLEAN DEFAULT true,

    -- Audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by VARCHAR(255),

    UNIQUE(agent_id, name)
);

CREATE INDEX IF NOT EXISTS idx_ovpn_overlay_providers_agent ON openvpn_overlay_providers(agent_id);
CREATE INDEX IF NOT EXISTS idx_ovpn_overlay_providers_enabled ON openvpn_overlay_providers(agent_id, enabled) WHERE enabled = true;
CREATE INDEX IF NOT EXISTS idx_ovpn_overlay_providers_type ON openvpn_overlay_providers(provider_type);

COMMENT ON TABLE openvpn_overlay_providers IS 'OpenVPN overlay providers (Mullvad, NordVPN, etc.) with shared authentication';
COMMENT ON COLUMN openvpn_overlay_providers.client_key_encrypted IS 'Client private key encrypted with AES-256-GCM';
COMMENT ON COLUMN openvpn_overlay_providers.auth_password_encrypted IS 'Auth password encrypted with AES-256-GCM';
COMMENT ON COLUMN openvpn_overlay_providers.use_dco IS 'Enable Data Channel Offload kernel module for WireGuard-like performance';

-- ============================================================================
-- PART 2: OPENVPN OVERLAY EXIT POINTS
-- ============================================================================
-- Analog to wireguard_peers for overlay_providers interface
-- Each exit runs in its own network namespace

CREATE TABLE IF NOT EXISTS openvpn_overlay_exits (
    id SERIAL PRIMARY KEY,
    provider_id INTEGER NOT NULL REFERENCES openvpn_overlay_providers(id) ON DELETE CASCADE,

    -- ═══════════════════════════════════════════════════════════
    -- Exit Point Identification
    -- ═══════════════════════════════════════════════════════════
    exit_name VARCHAR(255) NOT NULL,            -- z.B. AT-VIE-MV-001 (analog zu WG peer_name)
    description TEXT,

    -- ═══════════════════════════════════════════════════════════
    -- Server Configuration
    -- ═══════════════════════════════════════════════════════════
    server_hostname VARCHAR(255) NOT NULL,      -- at-vie-ovpn-001.mullvad.net
    server_ip VARCHAR(45),                      -- Resolved IP (cached)
    port INTEGER NOT NULL
        CHECK (port > 0 AND port <= 65535),
    protocol VARCHAR(10) NOT NULL DEFAULT 'udp'
        CHECK (protocol IN ('udp', 'tcp', 'udp6', 'tcp6')),

    -- Server-specific overrides (optional, NULL = use provider defaults)
    cipher VARCHAR(50),
    auth VARCHAR(50),

    -- ═══════════════════════════════════════════════════════════
    -- Geo Location
    -- ═══════════════════════════════════════════════════════════
    country_code VARCHAR(2),
    country_name VARCHAR(255),
    city VARCHAR(255),
    region VARCHAR(255),
    latitude DECIMAL(10, 7),
    longitude DECIMAL(11, 7),

    -- ═══════════════════════════════════════════════════════════
    -- Network Namespace (analog to WireGuard overlay peers)
    -- ═══════════════════════════════════════════════════════════
    network_namespace VARCHAR(255),             -- ns-ovpn-AT-VIE-MV-001
    veth_host VARCHAR(20),                      -- v0-ovpn-{numeric_id}
    veth_namespace VARCHAR(20),                 -- v1-ovpn-{numeric_id}
    veth_subnet CIDR,                           -- 10.201.x.x/30

    -- Assigned tunnel IP (from OpenVPN server)
    tunnel_ip VARCHAR(45),

    -- ═══════════════════════════════════════════════════════════
    -- Status & Health
    -- ═══════════════════════════════════════════════════════════
    is_active BOOLEAN DEFAULT false,
    health_status VARCHAR(20) DEFAULT 'unknown'
        CHECK (health_status IN ('healthy', 'degraded', 'unhealthy', 'unknown', 'inactive')),
    latency_ms INTEGER,
    last_health_check TIMESTAMP WITH TIME ZONE,
    consecutive_failures INTEGER DEFAULT 0,
    last_connected_at TIMESTAMP WITH TIME ZONE,
    last_error TEXT,

    -- ═══════════════════════════════════════════════════════════
    -- Capacity & Weight
    -- ═══════════════════════════════════════════════════════════
    max_connections INTEGER DEFAULT 1000,
    current_connections INTEGER DEFAULT 0,
    weight INTEGER DEFAULT 100                  -- For weighted round-robin
        CHECK (weight >= 0 AND weight <= 1000),

    -- ═══════════════════════════════════════════════════════════
    -- Autostart & Persistence
    -- ═══════════════════════════════════════════════════════════
    autostart BOOLEAN DEFAULT false,
    config_hash VARCHAR(64),                    -- SHA256 of generated config

    -- Traffic stats
    bytes_received BIGINT DEFAULT 0,
    bytes_sent BIGINT DEFAULT 0,

    -- Audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    UNIQUE(provider_id, exit_name)
);

CREATE INDEX IF NOT EXISTS idx_ovpn_overlay_exits_provider ON openvpn_overlay_exits(provider_id);
CREATE INDEX IF NOT EXISTS idx_ovpn_overlay_exits_active ON openvpn_overlay_exits(is_active) WHERE is_active = true;
CREATE INDEX IF NOT EXISTS idx_ovpn_overlay_exits_health ON openvpn_overlay_exits(health_status) WHERE is_active = true;
CREATE INDEX IF NOT EXISTS idx_ovpn_overlay_exits_geo ON openvpn_overlay_exits(country_code, city);
CREATE INDEX IF NOT EXISTS idx_ovpn_overlay_exits_latency ON openvpn_overlay_exits(latency_ms) WHERE health_status = 'healthy';
CREATE INDEX IF NOT EXISTS idx_ovpn_overlay_exits_autostart ON openvpn_overlay_exits(autostart) WHERE autostart = true;
CREATE INDEX IF NOT EXISTS idx_ovpn_overlay_exits_namespace ON openvpn_overlay_exits(network_namespace) WHERE network_namespace IS NOT NULL;

COMMENT ON TABLE openvpn_overlay_exits IS 'OpenVPN overlay exit points, each running in isolated network namespace';
COMMENT ON COLUMN openvpn_overlay_exits.network_namespace IS 'Linux network namespace name: ns-ovpn-{exit_name}';
COMMENT ON COLUMN openvpn_overlay_exits.veth_subnet IS 'Veth pair subnet in 10.201.x.x/30 range';
COMMENT ON COLUMN openvpn_overlay_exits.tunnel_ip IS 'IP address assigned by OpenVPN server (tun0)';

-- ============================================================================
-- PART 3: OPENVPN OVERLAY CLIENTS
-- ============================================================================
-- Analog to wireguard_interfaces with interface_role='overlay_clients'
-- Client-facing interface where end users connect

CREATE TABLE IF NOT EXISTS openvpn_overlay_clients (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,

    -- ═══════════════════════════════════════════════════════════
    -- Interface Configuration
    -- ═══════════════════════════════════════════════════════════
    interface_name VARCHAR(255) NOT NULL,       -- z.B. ovpn-overlay-client-1
    description TEXT,

    -- OpenVPN Server Config (this is a SERVER that clients connect to)
    listen_address VARCHAR(45) DEFAULT '0.0.0.0',
    listen_port INTEGER NOT NULL
        CHECK (listen_port > 0 AND listen_port <= 65535),
    protocol VARCHAR(10) NOT NULL DEFAULT 'udp'
        CHECK (protocol IN ('udp', 'tcp', 'udp6', 'tcp6')),

    -- Network Configuration
    network_address CIDR NOT NULL,              -- Client subnet, e.g., 10.100.0.0/24

    -- PKI (link to existing OpenVPN PKI tables)
    ca_id INTEGER REFERENCES openvpn_certificate_authorities(id) ON DELETE SET NULL,
    server_cert_id INTEGER,                     -- References openvpn_certificates if exists

    -- ═══════════════════════════════════════════════════════════
    -- Routing Policy (to Exit Points)
    -- ═══════════════════════════════════════════════════════════
    routing_policy VARCHAR(50) NOT NULL DEFAULT 'geo'
        CHECK (routing_policy IN ('manual', 'geo', 'lowest_latency', 'round_robin')),

    -- Manual: Fixed exit assignment (can be WG or OVPN exit)
    routing_provider_id INTEGER REFERENCES openvpn_overlay_providers(id) ON DELETE SET NULL,
    routing_exit_id INTEGER REFERENCES openvpn_overlay_exits(id) ON DELETE SET NULL,

    -- For cross-protocol routing to WireGuard exits
    routing_wg_peer_id INTEGER,                 -- References wireguard_peers(id)

    -- Round Robin Settings
    round_robin_region VARCHAR(20),
    round_robin_interval_seconds INTEGER DEFAULT 300
        CHECK (round_robin_interval_seconds >= 60),
    round_robin_last_rotation TIMESTAMP WITH TIME ZONE,
    round_robin_current_index INTEGER DEFAULT 0,

    -- Cross-Protocol Routing (can use WireGuard exits too)
    allow_wireguard_exits BOOLEAN DEFAULT true,
    preferred_exit_type VARCHAR(20) DEFAULT 'any'
        CHECK (preferred_exit_type IN ('any', 'openvpn', 'wireguard')),

    -- ═══════════════════════════════════════════════════════════
    -- Status
    -- ═══════════════════════════════════════════════════════════
    enabled BOOLEAN DEFAULT true,
    is_running BOOLEAN DEFAULT false,
    autostart BOOLEAN DEFAULT false,

    -- Audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by VARCHAR(255),

    UNIQUE(agent_id, interface_name),
    UNIQUE(agent_id, listen_port, protocol)
);

CREATE INDEX IF NOT EXISTS idx_ovpn_overlay_clients_agent ON openvpn_overlay_clients(agent_id);
CREATE INDEX IF NOT EXISTS idx_ovpn_overlay_clients_enabled ON openvpn_overlay_clients(agent_id, enabled) WHERE enabled = true;
CREATE INDEX IF NOT EXISTS idx_ovpn_overlay_clients_running ON openvpn_overlay_clients(is_running) WHERE is_running = true;
CREATE INDEX IF NOT EXISTS idx_ovpn_overlay_clients_autostart ON openvpn_overlay_clients(autostart) WHERE autostart = true;

COMMENT ON TABLE openvpn_overlay_clients IS 'OpenVPN overlay client interfaces (servers where end-users connect)';
COMMENT ON COLUMN openvpn_overlay_clients.routing_policy IS 'Exit selection policy: manual, geo, lowest_latency, round_robin';
COMMENT ON COLUMN openvpn_overlay_clients.allow_wireguard_exits IS 'Enable routing through WireGuard exits in addition to OpenVPN';

-- ============================================================================
-- PART 4: OPENVPN OVERLAY CLIENT PEERS
-- ============================================================================
-- Connected clients to overlay client interfaces
-- Analog to wireguard_peers for overlay_clients interface

CREATE TABLE IF NOT EXISTS openvpn_overlay_client_peers (
    id SERIAL PRIMARY KEY,
    client_interface_id INTEGER NOT NULL REFERENCES openvpn_overlay_clients(id) ON DELETE CASCADE,

    -- Client Identification
    common_name VARCHAR(255) NOT NULL,          -- From client certificate
    certificate_id INTEGER,                     -- References openvpn_certificates if exists

    -- Assigned IP
    assigned_ip VARCHAR(45),

    -- ═══════════════════════════════════════════════════════════
    -- Client-specific Routing (Override interface default)
    -- ═══════════════════════════════════════════════════════════
    routing_policy VARCHAR(50),                 -- NULL = use interface default
        -- CHECK moved to allow NULL
    routing_exit_id INTEGER,                    -- Can reference WG or OVPN exit
    routing_exit_type VARCHAR(20),              -- 'wireguard' or 'openvpn'
        CHECK (routing_exit_type IS NULL OR routing_exit_type IN ('wireguard', 'openvpn')),

    -- ═══════════════════════════════════════════════════════════
    -- Client Geo (for geo-routing)
    -- ═══════════════════════════════════════════════════════════
    last_seen_ip INET,
    client_country_code VARCHAR(2),
    client_city VARCHAR(255),
    client_latitude DECIMAL(10, 7),
    client_longitude DECIMAL(11, 7),
    client_rtt_ms FLOAT,

    -- ═══════════════════════════════════════════════════════════
    -- Connection Status
    -- ═══════════════════════════════════════════════════════════
    is_connected BOOLEAN DEFAULT false,
    connected_at TIMESTAMP WITH TIME ZONE,
    last_seen_at TIMESTAMP WITH TIME ZONE,
    bytes_received BIGINT DEFAULT 0,
    bytes_sent BIGINT DEFAULT 0,

    -- OpenVPN management interface IDs
    openvpn_client_id INTEGER,
    openvpn_peer_id INTEGER,

    -- Audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    UNIQUE(client_interface_id, common_name)
);

CREATE INDEX IF NOT EXISTS idx_ovpn_overlay_client_peers_interface ON openvpn_overlay_client_peers(client_interface_id);
CREATE INDEX IF NOT EXISTS idx_ovpn_overlay_client_peers_connected ON openvpn_overlay_client_peers(is_connected) WHERE is_connected = true;
CREATE INDEX IF NOT EXISTS idx_ovpn_overlay_client_peers_cn ON openvpn_overlay_client_peers(common_name);
CREATE INDEX IF NOT EXISTS idx_ovpn_overlay_client_peers_country ON openvpn_overlay_client_peers(client_country_code) WHERE client_country_code IS NOT NULL;

COMMENT ON TABLE openvpn_overlay_client_peers IS 'Connected clients to OpenVPN overlay client interfaces';
COMMENT ON COLUMN openvpn_overlay_client_peers.routing_exit_type IS 'Type of exit: wireguard or openvpn (for cross-protocol routing)';

-- ============================================================================
-- PART 5: OVERLAY IMPORT JOBS
-- ============================================================================
-- Tracks .ovpn file import operations

CREATE TABLE IF NOT EXISTS overlay_import_jobs (
    id SERIAL PRIMARY KEY,
    job_id UUID DEFAULT gen_random_uuid() UNIQUE,
    agent_id VARCHAR(255) NOT NULL,

    -- Import Configuration
    provider_type VARCHAR(50) NOT NULL,
    provider_name VARCHAR(255) NOT NULL,

    -- Status
    status VARCHAR(50) DEFAULT 'pending'
        CHECK (status IN ('pending', 'processing', 'completed', 'failed', 'cancelled')),

    -- Progress Tracking
    total_files INTEGER DEFAULT 0,
    processed_files INTEGER DEFAULT 0,
    successful_imports INTEGER DEFAULT 0,
    failed_imports INTEGER DEFAULT 0,
    skipped_duplicates INTEGER DEFAULT 0,

    -- Error Tracking
    errors JSONB DEFAULT '[]'::jsonb,
    warnings JSONB DEFAULT '[]'::jsonb,

    -- Created Resources
    provider_id INTEGER REFERENCES openvpn_overlay_providers(id) ON DELETE SET NULL,
    exit_ids INTEGER[] DEFAULT '{}',

    -- Timestamps
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by VARCHAR(255)
);

CREATE INDEX IF NOT EXISTS idx_overlay_import_jobs_agent ON overlay_import_jobs(agent_id);
CREATE INDEX IF NOT EXISTS idx_overlay_import_jobs_status ON overlay_import_jobs(status);
CREATE INDEX IF NOT EXISTS idx_overlay_import_jobs_created ON overlay_import_jobs(created_at DESC);

COMMENT ON TABLE overlay_import_jobs IS 'Tracks .ovpn file import operations for bulk provider setup';

-- ============================================================================
-- PART 6: UNIFIED OVERLAY EXITS VIEW
-- ============================================================================
-- Combines WireGuard and OpenVPN exits for unified routing engine

CREATE OR REPLACE VIEW unified_overlay_exits AS
-- WireGuard exits
SELECT
    'wireguard'::VARCHAR(20) AS exit_type,
    p.id AS exit_id,
    i.agent_id,
    p.peer_name AS exit_name,
    p.endpoint AS server_hostname,
    i.interface_name AS provider_name,
    COALESCE(p.provider_country_code, p.country_code) AS country_code,
    p.provider_city AS city,
    p.latency_ms,
    p.health_status,
    CASE WHEN p.is_connected THEN true ELSE false END AS is_active,
    p.network_namespace,
    p.last_handshake AS last_connected_at,
    NULL::INTEGER AS weight,
    r.region_code,
    r.region_name
FROM wireguard_peers p
JOIN wireguard_interfaces i ON p.interface_id = i.id
LEFT JOIN overlay_exit_regions r ON COALESCE(p.provider_country_code, p.country_code) = ANY(r.country_codes)
WHERE i.interface_role = 'overlay_providers'

UNION ALL

-- OpenVPN exits
SELECT
    'openvpn'::VARCHAR(20) AS exit_type,
    e.id AS exit_id,
    pr.agent_id,
    e.exit_name,
    e.server_hostname,
    pr.name AS provider_name,
    e.country_code,
    e.city,
    e.latency_ms,
    e.health_status,
    e.is_active,
    e.network_namespace,
    e.last_connected_at,
    e.weight,
    r.region_code,
    r.region_name
FROM openvpn_overlay_exits e
JOIN openvpn_overlay_providers pr ON e.provider_id = pr.id
LEFT JOIN overlay_exit_regions r ON e.country_code = ANY(r.country_codes)
WHERE pr.enabled = true;

COMMENT ON VIEW unified_overlay_exits IS 'Combined view of WireGuard and OpenVPN exits for cross-protocol routing';

-- ============================================================================
-- PART 7: HELPER FUNCTIONS
-- ============================================================================

-- Get best unified exit based on policy
CREATE OR REPLACE FUNCTION get_best_unified_exit(
    p_agent_id VARCHAR(255),
    p_policy VARCHAR(50),
    p_preferred_type VARCHAR(20) DEFAULT 'any',
    p_country_code VARCHAR(2) DEFAULT NULL,
    p_region_code VARCHAR(20) DEFAULT NULL
) RETURNS TABLE (
    exit_type VARCHAR(20),
    exit_id INTEGER,
    exit_name VARCHAR(255),
    country_code VARCHAR(2),
    latency_ms INTEGER
) AS $$
BEGIN
    RETURN QUERY
    WITH eligible_exits AS (
        SELECT
            ue.exit_type,
            ue.exit_id,
            ue.exit_name,
            ue.country_code,
            ue.latency_ms,
            ue.weight,
            ue.region_code
        FROM unified_overlay_exits ue
        WHERE ue.agent_id = p_agent_id
          AND ue.is_active = true
          AND ue.health_status IN ('healthy', 'unknown')
          AND (p_preferred_type = 'any' OR ue.exit_type = p_preferred_type)
    )
    SELECT
        ee.exit_type,
        ee.exit_id,
        ee.exit_name,
        ee.country_code,
        ee.latency_ms
    FROM eligible_exits ee
    WHERE
        CASE p_policy
            WHEN 'geo' THEN
                (p_country_code IS NULL OR ee.country_code = p_country_code)
            WHEN 'round_robin' THEN
                (p_region_code IS NULL OR ee.region_code = p_region_code)
            ELSE true
        END
    ORDER BY
        CASE p_policy
            WHEN 'lowest_latency' THEN ee.latency_ms
            WHEN 'geo' THEN
                CASE WHEN ee.country_code = p_country_code THEN 0 ELSE 1 END * 1000 + COALESCE(ee.latency_ms, 999)
            ELSE 0
        END ASC,
        CASE p_policy
            WHEN 'round_robin' THEN RANDOM()
            ELSE 0
        END
    LIMIT 1;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION get_best_unified_exit IS 'Returns optimal exit based on routing policy, supporting both WireGuard and OpenVPN';

-- ============================================================================
-- PART 8: TRIGGERS FOR UPDATED_AT
-- ============================================================================

-- Reuse existing function or create if not exists
CREATE OR REPLACE FUNCTION update_overlay_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Triggers for new tables
DROP TRIGGER IF EXISTS trigger_ovpn_overlay_providers_updated_at ON openvpn_overlay_providers;
CREATE TRIGGER trigger_ovpn_overlay_providers_updated_at
    BEFORE UPDATE ON openvpn_overlay_providers
    FOR EACH ROW EXECUTE FUNCTION update_overlay_updated_at();

DROP TRIGGER IF EXISTS trigger_ovpn_overlay_exits_updated_at ON openvpn_overlay_exits;
CREATE TRIGGER trigger_ovpn_overlay_exits_updated_at
    BEFORE UPDATE ON openvpn_overlay_exits
    FOR EACH ROW EXECUTE FUNCTION update_overlay_updated_at();

DROP TRIGGER IF EXISTS trigger_ovpn_overlay_clients_updated_at ON openvpn_overlay_clients;
CREATE TRIGGER trigger_ovpn_overlay_clients_updated_at
    BEFORE UPDATE ON openvpn_overlay_clients
    FOR EACH ROW EXECUTE FUNCTION update_overlay_updated_at();

DROP TRIGGER IF EXISTS trigger_ovpn_overlay_client_peers_updated_at ON openvpn_overlay_client_peers;
CREATE TRIGGER trigger_ovpn_overlay_client_peers_updated_at
    BEFORE UPDATE ON openvpn_overlay_client_peers
    FOR EACH ROW EXECUTE FUNCTION update_overlay_updated_at();

-- ============================================================================
-- PART 9: PERMISSIONS
-- ============================================================================

-- Grant permissions to privycs user
GRANT SELECT, INSERT, UPDATE, DELETE ON openvpn_overlay_providers TO privycs;
GRANT SELECT, INSERT, UPDATE, DELETE ON openvpn_overlay_exits TO privycs;
GRANT SELECT, INSERT, UPDATE, DELETE ON openvpn_overlay_clients TO privycs;
GRANT SELECT, INSERT, UPDATE, DELETE ON openvpn_overlay_client_peers TO privycs;
GRANT SELECT, INSERT, UPDATE, DELETE ON overlay_import_jobs TO privycs;
GRANT SELECT ON unified_overlay_exits TO privycs;
GRANT USAGE, SELECT ON SEQUENCE openvpn_overlay_providers_id_seq TO privycs;
GRANT USAGE, SELECT ON SEQUENCE openvpn_overlay_exits_id_seq TO privycs;
GRANT USAGE, SELECT ON SEQUENCE openvpn_overlay_clients_id_seq TO privycs;
GRANT USAGE, SELECT ON SEQUENCE openvpn_overlay_client_peers_id_seq TO privycs;
GRANT USAGE, SELECT ON SEQUENCE overlay_import_jobs_id_seq TO privycs;
GRANT EXECUTE ON FUNCTION get_best_unified_exit(VARCHAR, VARCHAR, VARCHAR, VARCHAR, VARCHAR) TO privycs;

-- ============================================================================
-- PART 10: VERIFICATION
-- ============================================================================

DO $$
DECLARE
    v_table_count INTEGER;
    v_view_count INTEGER;
    v_function_count INTEGER;
BEGIN
    -- Count tables
    SELECT COUNT(*) INTO v_table_count
    FROM information_schema.tables
    WHERE table_schema = 'public'
    AND table_name IN (
        'openvpn_overlay_providers',
        'openvpn_overlay_exits',
        'openvpn_overlay_clients',
        'openvpn_overlay_client_peers',
        'overlay_import_jobs'
    );

    -- Count view
    SELECT COUNT(*) INTO v_view_count
    FROM information_schema.views
    WHERE table_schema = 'public'
    AND table_name = 'unified_overlay_exits';

    -- Count function
    SELECT COUNT(*) INTO v_function_count
    FROM information_schema.routines
    WHERE routine_schema = 'public'
    AND routine_name = 'get_best_unified_exit';

    RAISE NOTICE 'OpenVPN Overlay tables created: %', v_table_count;
    RAISE NOTICE 'Unified overlay view created: %', v_view_count;
    RAISE NOTICE 'Helper function created: %', v_function_count;

    IF v_table_count < 5 THEN
        RAISE EXCEPTION 'Expected 5 OpenVPN overlay tables, got %', v_table_count;
    END IF;

    IF v_view_count < 1 THEN
        RAISE EXCEPTION 'Expected unified_overlay_exits view, not found';
    END IF;
END $$;

COMMIT;

SELECT 'OpenVPN Overlay System migration completed successfully' AS status;
