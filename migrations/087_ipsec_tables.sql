-- ============================================================================
-- IPSEC/STRONGSWAN IMPLEMENTATION MIGRATION
-- ============================================================================
-- Version: 1.0.0
-- Date: 2026-01-30
-- Description: Creates IPSec tables for IKEv2/strongSwan integration
--              Enables unified cross-protocol routing (WireGuard + OpenVPN + IPSec)
-- Compliance: CLAUDE.md - Clean Architecture, AES-256-GCM encryption, proper indexes
-- Architecture: Agent executes all local operations, Gateway handles DB only
-- ============================================================================

BEGIN;

-- ============================================================================
-- PART 1: IPSEC CERTIFICATE AUTHORITIES
-- ============================================================================
-- Must be created first as it's referenced by other tables

CREATE TABLE IF NOT EXISTS ipsec_certificate_authorities (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,

    -- CA Identification
    name VARCHAR(255) NOT NULL,
    description TEXT,

    -- Certificate Data (PEM encoded)
    ca_cert TEXT NOT NULL,
    ca_key_encrypted TEXT,                      -- AES-256-GCM encrypted private key
    ca_serial INTEGER DEFAULT 1,

    -- X.509 Subject
    country VARCHAR(2),
    state VARCHAR(255),
    locality VARCHAR(255),
    organization VARCHAR(255),
    organizational_unit VARCHAR(255),
    common_name VARCHAR(255) NOT NULL,

    -- Validity Settings
    key_type VARCHAR(20) DEFAULT 'rsa'
        CHECK (key_type IN ('rsa', 'ecdsa', 'ed25519')),
    key_size INTEGER DEFAULT 4096
        CHECK (key_size IN (2048, 3072, 4096, 256, 384, 521)),
    digest VARCHAR(50) DEFAULT 'sha256'
        CHECK (digest IN ('sha256', 'sha384', 'sha512')),
    days_valid INTEGER DEFAULT 3650,

    -- CRL (Certificate Revocation List)
    crl TEXT,
    crl_updated_at TIMESTAMP WITH TIME ZONE,
    crl_next_update TIMESTAMP WITH TIME ZONE,

    -- Status
    is_active BOOLEAN DEFAULT true,

    -- Audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by VARCHAR(255),

    CONSTRAINT ipsec_ca_agent_name_unique UNIQUE(agent_id, name)
);

CREATE INDEX IF NOT EXISTS idx_ipsec_ca_agent ON ipsec_certificate_authorities(agent_id);
CREATE INDEX IF NOT EXISTS idx_ipsec_ca_active ON ipsec_certificate_authorities(agent_id, is_active) WHERE is_active = true;

COMMENT ON TABLE ipsec_certificate_authorities IS 'IPSec Certificate Authorities for IKEv2 certificate authentication';
COMMENT ON COLUMN ipsec_certificate_authorities.ca_key_encrypted IS 'CA private key encrypted with AES-256-GCM';

-- ============================================================================
-- PART 2: IPSEC CERTIFICATES
-- ============================================================================

CREATE TABLE IF NOT EXISTS ipsec_certificates (
    id SERIAL PRIMARY KEY,
    ca_id INTEGER NOT NULL REFERENCES ipsec_certificate_authorities(id) ON DELETE CASCADE,

    -- Certificate Type
    certificate_type VARCHAR(50) NOT NULL
        CHECK (certificate_type IN ('server', 'client', 'gateway')),

    -- Subject
    common_name VARCHAR(255) NOT NULL,
    organization VARCHAR(255),
    organizational_unit VARCHAR(255),

    -- Certificate Data (PEM encoded)
    certificate_pem TEXT NOT NULL,
    private_key_encrypted TEXT,                 -- AES-256-GCM encrypted

    -- Certificate Info
    serial_number VARCHAR(255),
    fingerprint_sha256 VARCHAR(255),

    -- Validity
    issued_at TIMESTAMP WITH TIME ZONE,
    expires_at TIMESTAMP WITH TIME ZONE,

    -- Revocation
    revoked BOOLEAN DEFAULT false,
    revoked_at TIMESTAMP WITH TIME ZONE,
    revocation_reason VARCHAR(100),

    -- Audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by VARCHAR(255),

    CONSTRAINT ipsec_cert_serial_unique UNIQUE(ca_id, serial_number)
);

CREATE INDEX IF NOT EXISTS idx_ipsec_cert_ca ON ipsec_certificates(ca_id);
CREATE INDEX IF NOT EXISTS idx_ipsec_cert_type ON ipsec_certificates(certificate_type);
CREATE INDEX IF NOT EXISTS idx_ipsec_cert_cn ON ipsec_certificates(common_name);
CREATE INDEX IF NOT EXISTS idx_ipsec_cert_expires ON ipsec_certificates(expires_at) WHERE revoked = false;
CREATE INDEX IF NOT EXISTS idx_ipsec_cert_revoked ON ipsec_certificates(ca_id, revoked) WHERE revoked = true;

COMMENT ON TABLE ipsec_certificates IS 'IPSec certificates issued by CAs for IKEv2 authentication';
COMMENT ON COLUMN ipsec_certificates.private_key_encrypted IS 'Private key encrypted with AES-256-GCM';

-- ============================================================================
-- PART 3: IPSEC INTERFACES (IKE ENDPOINTS)
-- ============================================================================
-- Analog to wireguard_interfaces and openvpn_interfaces

CREATE TABLE IF NOT EXISTS ipsec_interfaces (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,

    -- Interface Identification
    interface_name VARCHAR(100) NOT NULL,
    description TEXT,

    -- Interface Configuration
    interface_type VARCHAR(50) DEFAULT 'server'
        CHECK (interface_type IN ('server', 'client', 'site-to-site', 'roadwarrior')),
    interface_role VARCHAR(50) DEFAULT 'server'
        CHECK (interface_role IN ('server', 'client', 'routing', 'overlay_providers', 'overlay_clients')),
    interface_mode VARCHAR(20) DEFAULT 'ikev2'
        CHECK (interface_mode IN ('ikev1', 'ikev2', 'ikev1v2')),

    -- ═══════════════════════════════════════════════════════════
    -- IKE Settings
    -- ═══════════════════════════════════════════════════════════
    listen_address VARCHAR(45) DEFAULT '0.0.0.0',
    listen_port INTEGER DEFAULT 500
        CHECK (listen_port > 0 AND listen_port <= 65535),
    nat_traversal BOOLEAN DEFAULT true,
    nat_port INTEGER DEFAULT 4500
        CHECK (nat_port > 0 AND nat_port <= 65535),

    -- DPD (Dead Peer Detection)
    dpd_delay INTEGER DEFAULT 30,               -- seconds
    dpd_timeout INTEGER DEFAULT 150,            -- seconds

    -- ═══════════════════════════════════════════════════════════
    -- Authentication
    -- ═══════════════════════════════════════════════════════════
    auth_method VARCHAR(50) DEFAULT 'pubkey'
        CHECK (auth_method IN ('pubkey', 'psk', 'eap-mschapv2', 'eap-tls', 'eap-radius', 'xauth')),
    local_id VARCHAR(255),                      -- Local IKE identity
    local_id_type VARCHAR(20) DEFAULT 'any'
        CHECK (local_id_type IN ('any', 'fqdn', 'user_fqdn', 'ipv4', 'ipv6', 'asn1dn', 'key_id')),

    -- PKI References (for certificate auth)
    ca_id INTEGER REFERENCES ipsec_certificate_authorities(id),
    local_cert_id INTEGER REFERENCES ipsec_certificates(id),
    local_key_encrypted TEXT,                   -- AES-256-GCM encrypted (if not in cert table)

    -- PSK (for pre-shared key auth)
    psk_encrypted TEXT,                         -- AES-256-GCM encrypted

    -- ═══════════════════════════════════════════════════════════
    -- Cryptographic Settings (IKE Phase 1)
    -- ═══════════════════════════════════════════════════════════
    ike_proposals VARCHAR(500) DEFAULT 'aes256-sha256-modp2048,aes256gcm16-sha384-ecp384,aes256gcm16-prfsha384-ecp384',

    -- Key Lifetimes
    ike_lifetime INTEGER DEFAULT 28800,         -- 8 hours (seconds)
    rekey_margin INTEGER DEFAULT 540,           -- 9 minutes
    rekey_fuzz INTEGER DEFAULT 100,             -- percentage

    -- ═══════════════════════════════════════════════════════════
    -- ESP Settings (IKE Phase 2 / Child SA)
    -- ═══════════════════════════════════════════════════════════
    esp_proposals VARCHAR(500) DEFAULT 'aes256-sha256,aes256gcm16',
    child_sa_lifetime INTEGER DEFAULT 3600,     -- 1 hour (seconds)

    -- Compression
    compress BOOLEAN DEFAULT false,

    -- ═══════════════════════════════════════════════════════════
    -- Virtual IP Pool (for roadwarrior/remote access)
    -- ═══════════════════════════════════════════════════════════
    virtual_ip_pool CIDR,                       -- e.g., '10.150.0.0/24'
    virtual_ip_pool_ipv6 CIDR,

    -- DNS to push to clients
    push_dns TEXT[],

    -- Routes to push
    push_routes TEXT[],

    -- ═══════════════════════════════════════════════════════════
    -- Overlay Configuration (for routing through exits)
    -- ═══════════════════════════════════════════════════════════
    overlay_provider_interface_id INTEGER,
    overlay_provider_vpn_type VARCHAR(20)
        CHECK (overlay_provider_vpn_type IS NULL OR overlay_provider_vpn_type IN ('wireguard', 'openvpn', 'ipsec')),
    overlay_routing_policy VARCHAR(50)
        CHECK (overlay_routing_policy IS NULL OR overlay_routing_policy IN ('manual', 'geo', 'latency', 'round_robin', 'weighted')),

    -- ═══════════════════════════════════════════════════════════
    -- Status
    -- ═══════════════════════════════════════════════════════════
    status VARCHAR(50) DEFAULT 'inactive'
        CHECK (status IN ('active', 'inactive', 'error', 'starting', 'stopping')),
    is_running BOOLEAN DEFAULT false,
    autostart BOOLEAN DEFAULT false,
    last_error TEXT,

    -- Audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by VARCHAR(255),

    CONSTRAINT ipsec_interface_agent_name_unique UNIQUE(agent_id, interface_name)
);

CREATE INDEX IF NOT EXISTS idx_ipsec_interface_agent ON ipsec_interfaces(agent_id);
CREATE INDEX IF NOT EXISTS idx_ipsec_interface_role ON ipsec_interfaces(interface_role);
CREATE INDEX IF NOT EXISTS idx_ipsec_interface_status ON ipsec_interfaces(status);
CREATE INDEX IF NOT EXISTS idx_ipsec_interface_running ON ipsec_interfaces(agent_id, is_running) WHERE is_running = true;
CREATE INDEX IF NOT EXISTS idx_ipsec_interface_autostart ON ipsec_interfaces(agent_id, autostart) WHERE autostart = true;

COMMENT ON TABLE ipsec_interfaces IS 'IPSec/IKEv2 interfaces managed by strongSwan/charon';
COMMENT ON COLUMN ipsec_interfaces.ike_proposals IS 'IKE Phase 1 proposals: encryption-integrity-dh_group';
COMMENT ON COLUMN ipsec_interfaces.esp_proposals IS 'ESP Phase 2 proposals: encryption-integrity';

-- ============================================================================
-- PART 4: IPSEC CONNECTIONS (CHILD SAs / REMOTE PEERS)
-- ============================================================================
-- Analog to wireguard_peers and openvpn_clients

CREATE TABLE IF NOT EXISTS ipsec_connections (
    id SERIAL PRIMARY KEY,
    interface_id INTEGER NOT NULL REFERENCES ipsec_interfaces(id) ON DELETE CASCADE,

    -- Connection Identity
    connection_name VARCHAR(255) NOT NULL,
    description TEXT,

    -- Remote Identity
    remote_id VARCHAR(255),                     -- Remote IKE identity
    remote_id_type VARCHAR(20) DEFAULT 'any'
        CHECK (remote_id_type IN ('any', 'fqdn', 'user_fqdn', 'ipv4', 'ipv6', 'asn1dn', 'key_id')),

    -- Remote Configuration (for initiator mode)
    remote_address VARCHAR(255),                -- IP or FQDN
    remote_port INTEGER DEFAULT 500
        CHECK (remote_port > 0 AND remote_port <= 65535),

    -- ═══════════════════════════════════════════════════════════
    -- Traffic Selectors
    -- ═══════════════════════════════════════════════════════════
    local_ts TEXT[] DEFAULT ARRAY['0.0.0.0/0'],    -- Local traffic selectors
    remote_ts TEXT[] DEFAULT ARRAY['0.0.0.0/0'],   -- Remote traffic selectors

    -- Mode Configuration
    connection_type VARCHAR(50) DEFAULT 'tunnel'
        CHECK (connection_type IN ('tunnel', 'transport', 'beet')),
    start_action VARCHAR(50) DEFAULT 'none'
        CHECK (start_action IN ('none', 'start', 'trap', 'route')),
    close_action VARCHAR(50) DEFAULT 'none'
        CHECK (close_action IN ('none', 'clear', 'trap', 'start')),
    dpd_action VARCHAR(50) DEFAULT 'restart'
        CHECK (dpd_action IN ('none', 'clear', 'trap', 'restart')),

    -- ═══════════════════════════════════════════════════════════
    -- Authentication (per-connection override)
    -- ═══════════════════════════════════════════════════════════
    auth_method VARCHAR(50),                    -- NULL = inherit from interface
    remote_cert_id INTEGER REFERENCES ipsec_certificates(id),
    psk_encrypted TEXT,                         -- Per-connection PSK

    -- EAP Settings
    eap_identity VARCHAR(255),
    eap_password_encrypted TEXT,                -- AES-256-GCM encrypted

    -- ═══════════════════════════════════════════════════════════
    -- Virtual IP
    -- ═══════════════════════════════════════════════════════════
    virtual_ip VARCHAR(45),                     -- Assigned or requested
    virtual_ip_ipv6 VARCHAR(45),
    request_virtual_ip BOOLEAN DEFAULT true,

    -- ═══════════════════════════════════════════════════════════
    -- Connection State
    -- ═══════════════════════════════════════════════════════════
    is_connected BOOLEAN DEFAULT false,
    ike_sa_established BOOLEAN DEFAULT false,
    child_sa_established BOOLEAN DEFAULT false,
    connected_since TIMESTAMP WITH TIME ZONE,
    last_rekey TIMESTAMP WITH TIME ZONE,

    -- SA Identifiers (from VICI)
    ike_sa_id VARCHAR(100),
    child_sa_id VARCHAR(100),

    -- ═══════════════════════════════════════════════════════════
    -- Statistics
    -- ═══════════════════════════════════════════════════════════
    bytes_in BIGINT DEFAULT 0,
    bytes_out BIGINT DEFAULT 0,
    packets_in BIGINT DEFAULT 0,
    packets_out BIGINT DEFAULT 0,

    -- ═══════════════════════════════════════════════════════════
    -- Health
    -- ═══════════════════════════════════════════════════════════
    health_status VARCHAR(20) DEFAULT 'unknown'
        CHECK (health_status IN ('healthy', 'degraded', 'unhealthy', 'offline', 'unknown')),
    latency_ms INTEGER,
    last_health_check TIMESTAMP WITH TIME ZONE,

    -- User Association
    user_id VARCHAR(255),

    -- Audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    CONSTRAINT ipsec_connection_unique UNIQUE(interface_id, connection_name)
);

CREATE INDEX IF NOT EXISTS idx_ipsec_conn_interface ON ipsec_connections(interface_id);
CREATE INDEX IF NOT EXISTS idx_ipsec_conn_connected ON ipsec_connections(interface_id, is_connected) WHERE is_connected = true;
CREATE INDEX IF NOT EXISTS idx_ipsec_conn_health ON ipsec_connections(health_status);
CREATE INDEX IF NOT EXISTS idx_ipsec_conn_user ON ipsec_connections(user_id) WHERE user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_ipsec_conn_remote ON ipsec_connections(remote_address) WHERE remote_address IS NOT NULL;

COMMENT ON TABLE ipsec_connections IS 'IPSec connections (Child SAs) for peers/clients';
COMMENT ON COLUMN ipsec_connections.local_ts IS 'Local traffic selectors (CIDR notation)';
COMMENT ON COLUMN ipsec_connections.remote_ts IS 'Remote traffic selectors (CIDR notation)';

-- ============================================================================
-- PART 5: IPSEC OVERLAY PROVIDERS
-- ============================================================================
-- Commercial VPN providers with IPSec support (NordVPN, Mullvad, etc.)

CREATE TABLE IF NOT EXISTS ipsec_overlay_providers (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,

    -- Provider Identification
    name VARCHAR(255) NOT NULL,
    description TEXT,
    provider_type VARCHAR(50) DEFAULT 'custom'
        CHECK (provider_type IN ('mullvad', 'nordvpn', 'protonvpn', 'expressvpn', 'surfshark', 'custom')),

    -- ═══════════════════════════════════════════════════════════
    -- Authentication
    -- ═══════════════════════════════════════════════════════════
    auth_type VARCHAR(50) NOT NULL DEFAULT 'certificate'
        CHECK (auth_type IN ('certificate', 'psk', 'eap', 'certificate_psk')),

    -- Certificates (PEM encoded)
    ca_certificate TEXT,                        -- Provider CA
    client_certificate TEXT,
    client_key_encrypted TEXT,                  -- AES-256-GCM encrypted

    -- PSK
    psk_encrypted TEXT,                         -- AES-256-GCM encrypted

    -- EAP Credentials
    eap_username VARCHAR(255),
    eap_password_encrypted TEXT,                -- AES-256-GCM encrypted

    -- ═══════════════════════════════════════════════════════════
    -- Default Connection Settings
    -- ═══════════════════════════════════════════════════════════
    default_ike_proposals VARCHAR(500),
    default_esp_proposals VARCHAR(500),
    default_port INTEGER DEFAULT 500
        CHECK (default_port > 0 AND default_port <= 65535),
    default_nat_port INTEGER DEFAULT 4500
        CHECK (default_nat_port > 0 AND default_nat_port <= 65535),

    -- Server Identity Pattern
    server_id_pattern VARCHAR(255),             -- e.g., '*.nordvpn.com'

    -- Status
    enabled BOOLEAN DEFAULT true,

    -- Audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by VARCHAR(255),

    CONSTRAINT ipsec_provider_agent_name_unique UNIQUE(agent_id, name)
);

CREATE INDEX IF NOT EXISTS idx_ipsec_provider_agent ON ipsec_overlay_providers(agent_id);
CREATE INDEX IF NOT EXISTS idx_ipsec_provider_enabled ON ipsec_overlay_providers(agent_id, enabled) WHERE enabled = true;
CREATE INDEX IF NOT EXISTS idx_ipsec_provider_type ON ipsec_overlay_providers(provider_type);

COMMENT ON TABLE ipsec_overlay_providers IS 'IPSec overlay providers (commercial VPN services)';

-- ============================================================================
-- PART 6: IPSEC OVERLAY EXITS
-- ============================================================================
-- Provider exit points, each in own network namespace

CREATE TABLE IF NOT EXISTS ipsec_overlay_exits (
    id SERIAL PRIMARY KEY,
    provider_id INTEGER NOT NULL REFERENCES ipsec_overlay_providers(id) ON DELETE CASCADE,

    -- ═══════════════════════════════════════════════════════════
    -- Exit Point Identification
    -- ═══════════════════════════════════════════════════════════
    exit_name VARCHAR(255) NOT NULL,
    description TEXT,

    -- Server Configuration
    server_hostname VARCHAR(255) NOT NULL,
    server_ip VARCHAR(45),
    server_port INTEGER DEFAULT 500
        CHECK (server_port > 0 AND server_port <= 65535),

    -- Server Identity
    server_id VARCHAR(255),                     -- IKE ID of server

    -- ═══════════════════════════════════════════════════════════
    -- Geographic Location
    -- ═══════════════════════════════════════════════════════════
    country_code VARCHAR(2),
    country_name VARCHAR(255),
    city VARCHAR(255),
    region VARCHAR(255),
    latitude DECIMAL(10, 7),
    longitude DECIMAL(11, 7),

    -- ═══════════════════════════════════════════════════════════
    -- Network Namespace (for isolation)
    -- ═══════════════════════════════════════════════════════════
    network_namespace VARCHAR(255),             -- ns-ipsec-{exit_name}
    veth_host VARCHAR(20),                      -- v0-ipsec-{n}
    veth_namespace VARCHAR(20),                 -- v1-ipsec-{n}
    veth_subnet CIDR,                           -- 10.202.x.x/30
    tunnel_ip VARCHAR(45),                      -- Virtual IP from provider

    -- ═══════════════════════════════════════════════════════════
    -- Status & Health
    -- ═══════════════════════════════════════════════════════════
    is_active BOOLEAN DEFAULT false,
    health_status VARCHAR(20) DEFAULT 'unknown'
        CHECK (health_status IN ('healthy', 'degraded', 'unhealthy', 'offline', 'unknown')),
    latency_ms INTEGER,
    last_health_check TIMESTAMP WITH TIME ZONE,
    consecutive_failures INTEGER DEFAULT 0,
    last_connected_at TIMESTAMP WITH TIME ZONE,
    last_error TEXT,

    -- ═══════════════════════════════════════════════════════════
    -- Traffic Statistics
    -- ═══════════════════════════════════════════════════════════
    bytes_received BIGINT DEFAULT 0,
    bytes_sent BIGINT DEFAULT 0,
    packets_received BIGINT DEFAULT 0,
    packets_sent BIGINT DEFAULT 0,

    -- ═══════════════════════════════════════════════════════════
    -- Load Balancing
    -- ═══════════════════════════════════════════════════════════
    weight INTEGER DEFAULT 100
        CHECK (weight >= 0 AND weight <= 1000),
    max_connections INTEGER DEFAULT 1000,
    current_connections INTEGER DEFAULT 0,

    -- Per-exit auth override (optional)
    psk_encrypted TEXT,
    eap_password_encrypted TEXT,

    -- Audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    CONSTRAINT ipsec_exit_provider_name_unique UNIQUE(provider_id, exit_name)
);

CREATE INDEX IF NOT EXISTS idx_ipsec_exit_provider ON ipsec_overlay_exits(provider_id);
CREATE INDEX IF NOT EXISTS idx_ipsec_exit_country ON ipsec_overlay_exits(country_code);
CREATE INDEX IF NOT EXISTS idx_ipsec_exit_active ON ipsec_overlay_exits(provider_id, is_active) WHERE is_active = true;
CREATE INDEX IF NOT EXISTS idx_ipsec_exit_health ON ipsec_overlay_exits(health_status);
CREATE INDEX IF NOT EXISTS idx_ipsec_exit_namespace ON ipsec_overlay_exits(network_namespace) WHERE network_namespace IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_ipsec_exit_latency ON ipsec_overlay_exits(latency_ms) WHERE is_active = true AND latency_ms IS NOT NULL;

COMMENT ON TABLE ipsec_overlay_exits IS 'IPSec overlay exit points (provider server endpoints)';
COMMENT ON COLUMN ipsec_overlay_exits.veth_subnet IS 'Veth pair subnet from 10.202.0.0/16 pool';

-- ============================================================================
-- PART 7: IPSEC CONTROL EVENTS (AUDIT LOG)
-- ============================================================================

CREATE TABLE IF NOT EXISTS ipsec_control_events (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,

    -- Event Classification
    event_type VARCHAR(50) NOT NULL
        CHECK (event_type IN (
            'interface_created', 'interface_deleted', 'interface_started', 'interface_stopped',
            'connection_initiated', 'connection_terminated', 'connection_established', 'connection_failed',
            'sa_rekeyed', 'dpd_timeout',
            'health_change', 'config_change',
            'overlay_connected', 'overlay_disconnected'
        )),

    -- References
    interface_id INTEGER REFERENCES ipsec_interfaces(id) ON DELETE SET NULL,
    connection_id INTEGER REFERENCES ipsec_connections(id) ON DELETE SET NULL,
    exit_id INTEGER REFERENCES ipsec_overlay_exits(id) ON DELETE SET NULL,

    -- Event Details
    event_details JSONB DEFAULT '{}'::jsonb,
    command_sent JSONB,
    command_response JSONB,
    error_message TEXT,

    -- Context
    triggered_by VARCHAR(255),                  -- user_id or 'system'
    ip_address VARCHAR(45),

    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ipsec_events_agent ON ipsec_control_events(agent_id);
CREATE INDEX IF NOT EXISTS idx_ipsec_events_type ON ipsec_control_events(event_type);
CREATE INDEX IF NOT EXISTS idx_ipsec_events_interface ON ipsec_control_events(interface_id) WHERE interface_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_ipsec_events_connection ON ipsec_control_events(connection_id) WHERE connection_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_ipsec_events_exit ON ipsec_control_events(exit_id) WHERE exit_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_ipsec_events_created ON ipsec_control_events(created_at DESC);

-- Partition by time (for large installations)
-- Note: Uncomment for production with high event volume
-- CREATE INDEX IF NOT EXISTS idx_ipsec_events_created_agent ON ipsec_control_events(agent_id, created_at DESC);

COMMENT ON TABLE ipsec_control_events IS 'IPSec control events audit log';

-- ============================================================================
-- PART 8: TRIGGERS FOR UPDATED_AT
-- ============================================================================

CREATE OR REPLACE FUNCTION update_ipsec_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Apply to all IPSec tables with updated_at
DROP TRIGGER IF EXISTS trigger_ipsec_ca_updated_at ON ipsec_certificate_authorities;
CREATE TRIGGER trigger_ipsec_ca_updated_at
    BEFORE UPDATE ON ipsec_certificate_authorities
    FOR EACH ROW EXECUTE FUNCTION update_ipsec_updated_at();

DROP TRIGGER IF EXISTS trigger_ipsec_interface_updated_at ON ipsec_interfaces;
CREATE TRIGGER trigger_ipsec_interface_updated_at
    BEFORE UPDATE ON ipsec_interfaces
    FOR EACH ROW EXECUTE FUNCTION update_ipsec_updated_at();

DROP TRIGGER IF EXISTS trigger_ipsec_connection_updated_at ON ipsec_connections;
CREATE TRIGGER trigger_ipsec_connection_updated_at
    BEFORE UPDATE ON ipsec_connections
    FOR EACH ROW EXECUTE FUNCTION update_ipsec_updated_at();

DROP TRIGGER IF EXISTS trigger_ipsec_provider_updated_at ON ipsec_overlay_providers;
CREATE TRIGGER trigger_ipsec_provider_updated_at
    BEFORE UPDATE ON ipsec_overlay_providers
    FOR EACH ROW EXECUTE FUNCTION update_ipsec_updated_at();

DROP TRIGGER IF EXISTS trigger_ipsec_exit_updated_at ON ipsec_overlay_exits;
CREATE TRIGGER trigger_ipsec_exit_updated_at
    BEFORE UPDATE ON ipsec_overlay_exits
    FOR EACH ROW EXECUTE FUNCTION update_ipsec_updated_at();

-- ============================================================================
-- PART 9: VERIFICATION
-- ============================================================================

DO $$
DECLARE
    table_count INTEGER;
    expected_tables INTEGER := 7;
BEGIN
    SELECT COUNT(*) INTO table_count
    FROM information_schema.tables
    WHERE table_schema = 'public'
    AND table_name LIKE 'ipsec%';

    RAISE NOTICE 'IPSec tables created: %', table_count;

    IF table_count < expected_tables THEN
        RAISE EXCEPTION 'Expected at least % IPSec tables, got %', expected_tables, table_count;
    END IF;
END $$;

COMMIT;

SELECT 'Migration 087_ipsec_tables.sql completed successfully' AS status;
