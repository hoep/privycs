-- ============================================================================
-- OPENVPN TABLES MIGRATION
-- ============================================================================
-- Version: 1.0.0
-- Date: 2025-11-28
-- Description: Creates all OpenVPN-related tables, indexes, and constraints
-- Compliance: CLAUDE.md - Parameterized queries, proper indexes, encryption
-- ============================================================================

-- ============================================================================
-- PART 1: CERTIFICATE AUTHORITY MANAGEMENT
-- ============================================================================

CREATE TABLE IF NOT EXISTS openvpn_certificate_authorities (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    agent_id VARCHAR(255) NOT NULL,

    -- CA Certificate (PEM format)
    ca_cert TEXT NOT NULL,
    ca_key_encrypted TEXT NOT NULL,  -- Encrypted with agent encryption key
    ca_serial INTEGER DEFAULT 1,

    -- CA Configuration
    key_size INTEGER DEFAULT 4096,
    digest VARCHAR(50) DEFAULT 'sha256',
    days_valid INTEGER DEFAULT 3650,  -- 10 years default

    -- Subject fields
    country VARCHAR(2),
    state VARCHAR(100),
    locality VARCHAR(100),
    organization VARCHAR(255),
    organizational_unit VARCHAR(255),
    common_name VARCHAR(255) NOT NULL,
    email VARCHAR(255),

    -- Certificate Revocation List
    crl TEXT,
    crl_updated_at TIMESTAMP WITH TIME ZONE,
    crl_next_update TIMESTAMP WITH TIME ZONE,

    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    -- Constraints
    CONSTRAINT openvpn_ca_agent_name_unique UNIQUE(agent_id, name)
);

CREATE INDEX IF NOT EXISTS idx_openvpn_ca_agent ON openvpn_certificate_authorities(agent_id);

COMMENT ON TABLE openvpn_certificate_authorities IS 'OpenVPN Certificate Authorities for PKI management';
COMMENT ON COLUMN openvpn_certificate_authorities.ca_key_encrypted IS 'CA private key encrypted with AES-256-GCM';

-- ============================================================================
-- PART 2: OPENVPN INTERFACES
-- ============================================================================

CREATE TABLE IF NOT EXISTS openvpn_interfaces (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,
    interface_name VARCHAR(100) NOT NULL,

    -- Interface Classification (mirrors WireGuard structure)
    interface_type VARCHAR(50) NOT NULL DEFAULT 'server',
    interface_role VARCHAR(50) NOT NULL DEFAULT 'server',
    interface_mode VARCHAR(50) NOT NULL DEFAULT 'server',

    -- Network Configuration
    listen_address VARCHAR(45) DEFAULT '0.0.0.0',
    listen_port INTEGER NOT NULL DEFAULT 1194,
    protocol VARCHAR(10) NOT NULL DEFAULT 'udp',
    device_type VARCHAR(10) NOT NULL DEFAULT 'tun',
    topology VARCHAR(20) DEFAULT 'subnet',

    -- Server Network Ranges
    server_network CIDR,
    server_network_ipv6 CIDR,

    -- Push Configuration (stored as JSON arrays)
    push_routes TEXT[],
    push_dns TEXT[],
    push_options TEXT[],  -- Additional push directives

    -- PKI Configuration
    ca_id INTEGER REFERENCES openvpn_certificate_authorities(id) ON DELETE SET NULL,
    server_cert TEXT,  -- Server certificate PEM
    server_key_encrypted TEXT,  -- Encrypted server private key
    dh_params TEXT,  -- DH parameters PEM
    tls_auth_key TEXT,  -- TLS-Auth key content
    tls_crypt_key TEXT,  -- TLS-Crypt key content (alternative to tls_auth)
    crl_verify BOOLEAN DEFAULT true,

    -- Authentication Configuration
    auth_type VARCHAR(50) NOT NULL DEFAULT 'certificate',
    auth_user_pass_verify VARCHAR(512),  -- External auth script path
    auth_user_pass_optional BOOLEAN DEFAULT false,
    username_as_common_name BOOLEAN DEFAULT false,

    -- Security Options
    cipher VARCHAR(50) DEFAULT 'AES-256-GCM',
    auth_digest VARCHAR(50) DEFAULT 'SHA256',
    tls_version_min VARCHAR(10) DEFAULT '1.2',
    tls_cipher VARCHAR(512),  -- TLS cipher suites

    -- Connection Options
    keepalive_interval INTEGER DEFAULT 10,
    keepalive_timeout INTEGER DEFAULT 120,
    max_clients INTEGER DEFAULT 100,
    duplicate_cn BOOLEAN DEFAULT false,
    client_to_client BOOLEAN DEFAULT false,

    -- Compression (deprecated but still used)
    compress VARCHAR(20),  -- lz4-v2, lz4, etc.

    -- Logging Configuration
    log_file VARCHAR(512),
    log_verbosity INTEGER DEFAULT 3,
    status_file VARCHAR(512),
    status_interval INTEGER DEFAULT 30,

    -- Management Interface
    management_address VARCHAR(255) DEFAULT '127.0.0.1',
    management_port INTEGER,
    management_password_encrypted TEXT,

    -- Scripts (hook scripts)
    client_connect_script VARCHAR(512),
    client_disconnect_script VARCHAR(512),
    up_script VARCHAR(512),
    down_script VARCHAR(512),
    learn_address_script VARCHAR(512),

    -- Runtime Status
    config_file_path VARCHAR(512),
    status VARCHAR(50) DEFAULT 'inactive',
    process_id INTEGER,

    -- Service Management
    autostart BOOLEAN DEFAULT false,
    systemd_enabled BOOLEAN DEFAULT false,

    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    -- Constraints
    CONSTRAINT openvpn_interfaces_agent_name_unique UNIQUE(agent_id, interface_name),
    CONSTRAINT openvpn_interfaces_type_check CHECK (
        interface_type IN ('server', 'client', 'p2p')
    ),
    CONSTRAINT openvpn_interfaces_role_check CHECK (
        interface_role IN ('server', 'client', 'routing', 'overlay', 'overlay_providers', 'overlay_clients')
    ),
    CONSTRAINT openvpn_interfaces_mode_check CHECK (
        interface_mode IN ('server', 'client', 'hybrid')
    ),
    CONSTRAINT openvpn_interfaces_protocol_check CHECK (
        protocol IN ('udp', 'tcp', 'udp6', 'tcp6')
    ),
    CONSTRAINT openvpn_interfaces_device_check CHECK (
        device_type IN ('tun', 'tap')
    ),
    CONSTRAINT openvpn_interfaces_topology_check CHECK (
        topology IN ('net30', 'p2p', 'subnet')
    ),
    CONSTRAINT openvpn_interfaces_auth_check CHECK (
        auth_type IN ('certificate', 'password', 'both', 'none')
    ),
    CONSTRAINT openvpn_interfaces_status_check CHECK (
        status IN ('active', 'inactive', 'error', 'starting', 'stopping')
    ),
    CONSTRAINT openvpn_interfaces_port_check CHECK (
        listen_port > 0 AND listen_port <= 65535
    ),
    CONSTRAINT openvpn_interfaces_management_port_check CHECK (
        management_port IS NULL OR (management_port > 0 AND management_port <= 65535)
    )
);

CREATE INDEX IF NOT EXISTS idx_openvpn_interfaces_agent ON openvpn_interfaces(agent_id);
CREATE INDEX IF NOT EXISTS idx_openvpn_interfaces_status ON openvpn_interfaces(status);
CREATE INDEX IF NOT EXISTS idx_openvpn_interfaces_type ON openvpn_interfaces(interface_type);
CREATE INDEX IF NOT EXISTS idx_openvpn_interfaces_role ON openvpn_interfaces(interface_role);
CREATE INDEX IF NOT EXISTS idx_openvpn_interfaces_autostart ON openvpn_interfaces(agent_id, autostart) WHERE autostart = true;
CREATE INDEX IF NOT EXISTS idx_openvpn_interfaces_ca ON openvpn_interfaces(ca_id);

COMMENT ON TABLE openvpn_interfaces IS 'OpenVPN server/client interface configurations';
COMMENT ON COLUMN openvpn_interfaces.server_key_encrypted IS 'Server private key encrypted with AES-256-GCM';
COMMENT ON COLUMN openvpn_interfaces.management_password_encrypted IS 'Management interface password encrypted';

-- ============================================================================
-- PART 3: OPENVPN CLIENTS
-- ============================================================================

CREATE TABLE IF NOT EXISTS openvpn_clients (
    id SERIAL PRIMARY KEY,
    interface_id INTEGER NOT NULL REFERENCES openvpn_interfaces(id) ON DELETE CASCADE,

    -- Client Identity
    client_name VARCHAR(255) NOT NULL,
    client_type VARCHAR(50) DEFAULT 'client',
    user_id VARCHAR(255),  -- Assigned Privycs user

    -- Certificate Information
    certificate_cn VARCHAR(255),  -- Common Name from certificate
    certificate_serial VARCHAR(255),
    certificate_fingerprint VARCHAR(255),  -- SHA256 fingerprint
    certificate_issued_at TIMESTAMP WITH TIME ZONE,
    certificate_expires_at TIMESTAMP WITH TIME ZONE,
    certificate_revoked BOOLEAN DEFAULT false,
    certificate_revoked_at TIMESTAMP WITH TIME ZONE,
    certificate_revoked_reason VARCHAR(255),

    -- Certificate Content (PEM format)
    certificate_pem TEXT,
    private_key_encrypted TEXT,  -- Encrypted client private key

    -- Network Assignment
    assigned_ip INET,
    assigned_ip_ipv6 INET,

    -- Client Config Directory (ccd) options
    push_routes TEXT[],  -- Client-specific routes to push
    iroute TEXT[],  -- Routes the client provides (internal routing)
    push_reset BOOLEAN DEFAULT false,  -- Reset server push options
    ifconfig_push_netmask VARCHAR(45),  -- Custom netmask for assigned IP

    -- Full CCD config (for advanced options)
    ccd_config TEXT,

    -- Connection State (updated from management interface)
    connected_since TIMESTAMP WITH TIME ZONE,
    real_address VARCHAR(255),  -- Client's real IP:port
    virtual_address INET,  -- Assigned VPN IP (runtime)
    virtual_address_ipv6 INET,
    bytes_received BIGINT DEFAULT 0,
    bytes_sent BIGINT DEFAULT 0,
    is_connected BOOLEAN DEFAULT false,
    last_ref TIMESTAMP WITH TIME ZONE,  -- Last activity timestamp

    -- Connection metadata
    client_id INTEGER,  -- OpenVPN client-id
    peer_id INTEGER,  -- OpenVPN peer-id

    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    -- Constraints
    CONSTRAINT openvpn_clients_interface_name_unique UNIQUE(interface_id, client_name),
    CONSTRAINT openvpn_clients_type_check CHECK (
        client_type IN ('client', 'server', 'p2p', 'site')
    )
);

CREATE INDEX IF NOT EXISTS idx_openvpn_clients_interface ON openvpn_clients(interface_id);
CREATE INDEX IF NOT EXISTS idx_openvpn_clients_user ON openvpn_clients(user_id) WHERE user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_openvpn_clients_connected ON openvpn_clients(is_connected);
CREATE INDEX IF NOT EXISTS idx_openvpn_clients_revoked ON openvpn_clients(certificate_revoked);
CREATE INDEX IF NOT EXISTS idx_openvpn_clients_cn ON openvpn_clients(certificate_cn);
CREATE INDEX IF NOT EXISTS idx_openvpn_clients_expires ON openvpn_clients(certificate_expires_at) WHERE certificate_expires_at IS NOT NULL;

COMMENT ON TABLE openvpn_clients IS 'OpenVPN client configurations and certificates';
COMMENT ON COLUMN openvpn_clients.private_key_encrypted IS 'Client private key encrypted with AES-256-GCM';
COMMENT ON COLUMN openvpn_clients.iroute IS 'Networks behind the client that should be routed through it';

-- ============================================================================
-- PART 4: OPENVPN CONTROL EVENTS (AUDIT LOG)
-- ============================================================================

CREATE TABLE IF NOT EXISTS openvpn_control_events (
    id SERIAL PRIMARY KEY,
    event_id UUID DEFAULT gen_random_uuid(),
    interface_id INTEGER REFERENCES openvpn_interfaces(id) ON DELETE SET NULL,
    interface_name VARCHAR(100) NOT NULL,
    agent_id VARCHAR(255) NOT NULL,

    -- Event Details
    event_type VARCHAR(50) NOT NULL,
    user_email VARCHAR(255),
    success BOOLEAN NOT NULL,
    error_message TEXT,

    -- Command Details
    command_sent JSONB,
    command_response JSONB,

    -- Timestamp
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    -- Constraint
    CONSTRAINT openvpn_control_event_type_check CHECK (
        event_type IN (
            'create', 'update', 'delete',
            'start', 'stop', 'restart', 'reload',
            'client_add', 'client_remove', 'client_revoke', 'client_disconnect',
            'ca_create', 'ca_update', 'crl_update'
        )
    )
);

CREATE INDEX IF NOT EXISTS idx_openvpn_control_events_interface ON openvpn_control_events(interface_id);
CREATE INDEX IF NOT EXISTS idx_openvpn_control_events_agent ON openvpn_control_events(agent_id);
CREATE INDEX IF NOT EXISTS idx_openvpn_control_events_time ON openvpn_control_events(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_openvpn_control_events_type ON openvpn_control_events(event_type);

COMMENT ON TABLE openvpn_control_events IS 'Audit log for OpenVPN control operations';

-- ============================================================================
-- PART 5: OPENVPN CLIENT CONNECTION EVENTS
-- ============================================================================

CREATE TABLE IF NOT EXISTS openvpn_client_events (
    id SERIAL PRIMARY KEY,
    event_id UUID DEFAULT gen_random_uuid(),

    -- Client Identification
    client_id INTEGER REFERENCES openvpn_clients(id) ON DELETE SET NULL,
    interface_id INTEGER REFERENCES openvpn_interfaces(id) ON DELETE SET NULL,
    interface_name VARCHAR(100) NOT NULL,
    agent_id VARCHAR(255) NOT NULL,
    common_name VARCHAR(255) NOT NULL,

    -- Event Details
    event_type VARCHAR(50) NOT NULL,

    -- Connection Info
    real_address VARCHAR(255),
    virtual_address INET,

    -- Traffic at event time
    bytes_received BIGINT DEFAULT 0,
    bytes_sent BIGINT DEFAULT 0,

    -- Session Info
    connected_since TIMESTAMP WITH TIME ZONE,
    duration_seconds INTEGER,

    -- Disconnect reason (for disconnect events)
    disconnect_reason VARCHAR(255),

    -- Timestamp
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    -- Constraint
    CONSTRAINT openvpn_client_event_type_check CHECK (
        event_type IN ('connected', 'disconnected', 'reconnected', 'auth_failed', 'cert_error')
    )
);

CREATE INDEX IF NOT EXISTS idx_openvpn_client_events_client ON openvpn_client_events(client_id);
CREATE INDEX IF NOT EXISTS idx_openvpn_client_events_interface ON openvpn_client_events(interface_id);
CREATE INDEX IF NOT EXISTS idx_openvpn_client_events_time ON openvpn_client_events(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_openvpn_client_events_cn ON openvpn_client_events(common_name);
CREATE INDEX IF NOT EXISTS idx_openvpn_client_events_type ON openvpn_client_events(event_type);

COMMENT ON TABLE openvpn_client_events IS 'OpenVPN client connection/disconnection events';

-- ============================================================================
-- PART 6: OPENVPN TRAFFIC METRICS (RAW TIMESERIES)
-- ============================================================================

CREATE TABLE IF NOT EXISTS openvpn_traffic_timeseries (
    time TIMESTAMP WITH TIME ZONE NOT NULL,
    agent_id VARCHAR(255) NOT NULL,
    interface_name VARCHAR(255) NOT NULL,
    common_name VARCHAR(255) NOT NULL,

    -- Traffic counters (cumulative from OpenVPN)
    bytes_received BIGINT NOT NULL DEFAULT 0,
    bytes_sent BIGINT NOT NULL DEFAULT 0,

    -- Connection info
    real_address VARCHAR(255),
    virtual_address INET,
    is_connected BOOLEAN DEFAULT true,
    connected_since TIMESTAMP WITH TIME ZONE,

    PRIMARY KEY (time, agent_id, interface_name, common_name)
);

CREATE INDEX IF NOT EXISTS idx_openvpn_traffic_ts_agent_time ON openvpn_traffic_timeseries(agent_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_openvpn_traffic_ts_interface ON openvpn_traffic_timeseries(interface_name, time DESC);
CREATE INDEX IF NOT EXISTS idx_openvpn_traffic_ts_cn ON openvpn_traffic_timeseries(common_name, time DESC);

COMMENT ON TABLE openvpn_traffic_timeseries IS 'Raw OpenVPN traffic metrics collected every ~15 seconds';

-- ============================================================================
-- PART 7: OPENVPN TRAFFIC METRICS AGGREGATIONS
-- ============================================================================

-- 1-minute aggregation (stores DELTAS like WireGuard)
CREATE TABLE IF NOT EXISTS openvpn_traffic_metrics_1min (
    time TIMESTAMP WITH TIME ZONE NOT NULL,
    agent_id VARCHAR(255) NOT NULL,
    interface_name VARCHAR(255) NOT NULL,
    common_name VARCHAR(255) NOT NULL,

    -- Traffic deltas (calculated from cumulative counters)
    rx_bytes BIGINT DEFAULT 0,
    tx_bytes BIGINT DEFAULT 0,

    -- Connection state
    real_address VARCHAR(255),
    virtual_address INET,
    is_connected BOOLEAN DEFAULT false,
    connected_since TIMESTAMP WITH TIME ZONE,

    PRIMARY KEY (time, agent_id, interface_name, common_name)
);

CREATE INDEX IF NOT EXISTS idx_openvpn_1min_agent_time ON openvpn_traffic_metrics_1min(agent_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_openvpn_1min_interface ON openvpn_traffic_metrics_1min(interface_name, time DESC);
CREATE INDEX IF NOT EXISTS idx_openvpn_1min_cn ON openvpn_traffic_metrics_1min(common_name, time DESC);

-- 5-minute aggregation
CREATE TABLE IF NOT EXISTS openvpn_traffic_metrics_5min (
    time TIMESTAMP WITH TIME ZONE NOT NULL,
    agent_id VARCHAR(255) NOT NULL,
    interface_name VARCHAR(255) NOT NULL,
    common_name VARCHAR(255) NOT NULL,

    rx_bytes BIGINT DEFAULT 0,
    tx_bytes BIGINT DEFAULT 0,

    real_address VARCHAR(255),
    virtual_address INET,
    is_connected BOOLEAN DEFAULT false,
    connected_since TIMESTAMP WITH TIME ZONE,

    PRIMARY KEY (time, agent_id, interface_name, common_name)
);

CREATE INDEX IF NOT EXISTS idx_openvpn_5min_agent_time ON openvpn_traffic_metrics_5min(agent_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_openvpn_5min_interface ON openvpn_traffic_metrics_5min(interface_name, time DESC);

-- Hourly aggregation
CREATE TABLE IF NOT EXISTS openvpn_traffic_metrics_hourly (
    time TIMESTAMP WITH TIME ZONE NOT NULL,
    agent_id VARCHAR(255) NOT NULL,
    interface_name VARCHAR(255) NOT NULL,
    common_name VARCHAR(255) NOT NULL,

    rx_bytes BIGINT DEFAULT 0,
    tx_bytes BIGINT DEFAULT 0,

    real_address VARCHAR(255),
    virtual_address INET,
    is_connected BOOLEAN DEFAULT false,
    connected_since TIMESTAMP WITH TIME ZONE,

    PRIMARY KEY (time, agent_id, interface_name, common_name)
);

CREATE INDEX IF NOT EXISTS idx_openvpn_hourly_agent_time ON openvpn_traffic_metrics_hourly(agent_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_openvpn_hourly_interface ON openvpn_traffic_metrics_hourly(interface_name, time DESC);

-- Daily aggregation
CREATE TABLE IF NOT EXISTS openvpn_traffic_metrics_daily (
    time TIMESTAMP WITH TIME ZONE NOT NULL,
    agent_id VARCHAR(255) NOT NULL,
    interface_name VARCHAR(255) NOT NULL,
    common_name VARCHAR(255) NOT NULL,

    rx_bytes BIGINT DEFAULT 0,
    tx_bytes BIGINT DEFAULT 0,

    real_address VARCHAR(255),
    virtual_address INET,
    is_connected BOOLEAN DEFAULT false,
    connected_since TIMESTAMP WITH TIME ZONE,

    PRIMARY KEY (time, agent_id, interface_name, common_name)
);

CREATE INDEX IF NOT EXISTS idx_openvpn_daily_agent_time ON openvpn_traffic_metrics_daily(agent_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_openvpn_daily_interface ON openvpn_traffic_metrics_daily(interface_name, time DESC);

COMMENT ON TABLE openvpn_traffic_metrics_1min IS 'OpenVPN traffic deltas aggregated per minute';
COMMENT ON TABLE openvpn_traffic_metrics_5min IS 'OpenVPN traffic deltas aggregated per 5 minutes';
COMMENT ON TABLE openvpn_traffic_metrics_hourly IS 'OpenVPN traffic deltas aggregated per hour';
COMMENT ON TABLE openvpn_traffic_metrics_daily IS 'OpenVPN traffic deltas aggregated per day';

-- ============================================================================
-- PART 8: OPENVPN INTERFACE METRICS (AGGREGATE STATS)
-- ============================================================================

CREATE TABLE IF NOT EXISTS openvpn_interface_metrics_timeseries (
    time TIMESTAMP WITH TIME ZONE NOT NULL,
    agent_id VARCHAR(255) NOT NULL,
    interface_name VARCHAR(255) NOT NULL,

    -- Connection counts
    connected_clients INTEGER DEFAULT 0,
    total_clients INTEGER DEFAULT 0,

    -- Aggregate traffic
    total_bytes_received BIGINT DEFAULT 0,
    total_bytes_sent BIGINT DEFAULT 0,

    -- Process info
    process_id INTEGER,
    uptime_seconds INTEGER,

    PRIMARY KEY (time, agent_id, interface_name)
);

CREATE INDEX IF NOT EXISTS idx_openvpn_interface_metrics_agent ON openvpn_interface_metrics_timeseries(agent_id, time DESC);

-- ============================================================================
-- PART 9: UPDATE SHARED TABLES FOR PROTOCOL SUPPORT
-- ============================================================================

-- Add vpn_protocol column to peer_traffic_metrics if not exists
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'peer_traffic_metrics' AND column_name = 'vpn_protocol'
    ) THEN
        ALTER TABLE peer_traffic_metrics ADD COLUMN vpn_protocol VARCHAR(20) DEFAULT 'wireguard';
    END IF;
END $$;

-- Add to aggregation tables
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'peer_traffic_metrics_1min' AND column_name = 'vpn_protocol'
    ) THEN
        ALTER TABLE peer_traffic_metrics_1min ADD COLUMN vpn_protocol VARCHAR(20) DEFAULT 'wireguard';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'peer_traffic_metrics_5min' AND column_name = 'vpn_protocol'
    ) THEN
        ALTER TABLE peer_traffic_metrics_5min ADD COLUMN vpn_protocol VARCHAR(20) DEFAULT 'wireguard';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'peer_traffic_metrics_hourly' AND column_name = 'vpn_protocol'
    ) THEN
        ALTER TABLE peer_traffic_metrics_hourly ADD COLUMN vpn_protocol VARCHAR(20) DEFAULT 'wireguard';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'peer_traffic_metrics_daily' AND column_name = 'vpn_protocol'
    ) THEN
        ALTER TABLE peer_traffic_metrics_daily ADD COLUMN vpn_protocol VARCHAR(20) DEFAULT 'wireguard';
    END IF;
END $$;

-- Add openvpn_client_id to vpn_peers if not exists
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'vpn_peers' AND column_name = 'vpn_protocol'
    ) THEN
        ALTER TABLE vpn_peers ADD COLUMN vpn_protocol VARCHAR(20) DEFAULT 'wireguard';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'vpn_peers' AND column_name = 'openvpn_client_id'
    ) THEN
        ALTER TABLE vpn_peers ADD COLUMN openvpn_client_id INTEGER REFERENCES openvpn_clients(id) ON DELETE SET NULL;
    END IF;
END $$;

-- ============================================================================
-- PART 10: TRIGGERS FOR UPDATED_AT
-- ============================================================================

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_openvpn_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Triggers
DROP TRIGGER IF EXISTS trigger_openvpn_ca_updated_at ON openvpn_certificate_authorities;
CREATE TRIGGER trigger_openvpn_ca_updated_at
    BEFORE UPDATE ON openvpn_certificate_authorities
    FOR EACH ROW EXECUTE FUNCTION update_openvpn_updated_at();

DROP TRIGGER IF EXISTS trigger_openvpn_interfaces_updated_at ON openvpn_interfaces;
CREATE TRIGGER trigger_openvpn_interfaces_updated_at
    BEFORE UPDATE ON openvpn_interfaces
    FOR EACH ROW EXECUTE FUNCTION update_openvpn_updated_at();

DROP TRIGGER IF EXISTS trigger_openvpn_clients_updated_at ON openvpn_clients;
CREATE TRIGGER trigger_openvpn_clients_updated_at
    BEFORE UPDATE ON openvpn_clients
    FOR EACH ROW EXECUTE FUNCTION update_openvpn_updated_at();

-- ============================================================================
-- VERIFICATION
-- ============================================================================

DO $$
DECLARE
    table_count INTEGER;
BEGIN
    SELECT COUNT(*) INTO table_count
    FROM information_schema.tables
    WHERE table_schema = 'public'
    AND table_name LIKE 'openvpn%';

    RAISE NOTICE 'OpenVPN tables created: %', table_count;

    IF table_count < 10 THEN
        RAISE EXCEPTION 'Expected at least 10 OpenVPN tables, got %', table_count;
    END IF;
END $$;

SELECT 'OpenVPN migration completed successfully' AS status;
