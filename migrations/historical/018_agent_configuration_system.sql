-- Migration 018: Agent Configuration Management System
-- Description: Implements modular agent configuration with drift detection and audit trail
-- Version: 0.6.2.0
-- Date: 2025-10-03

-- ============================================================================
-- AGENT CONFIGURATION CORE TABLES
-- ============================================================================

-- Central agent configuration reference
CREATE TABLE IF NOT EXISTS agent_configurations (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) UNIQUE NOT NULL,
    agent_hostname VARCHAR(255),
    agent_public_ip VARCHAR(50),
    global_version INTEGER NOT NULL DEFAULT 1,
    drift_policy VARCHAR(50) DEFAULT 'report_and_ask', -- auto_revert, report_and_ask, ignore
    last_seen TIMESTAMP,
    status VARCHAR(50) DEFAULT 'active', -- active, inactive, error, disconnected
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_agent_configs_agent_id ON agent_configurations(agent_id);
CREATE INDEX IF NOT EXISTS idx_agent_configs_status ON agent_configurations(status);

-- Modular configuration storage
CREATE TABLE IF NOT EXISTS agent_config_modules (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,
    module_name VARCHAR(50) NOT NULL, -- system_config, vpn_interfaces, firewall_config, routing_config
    module_version INTEGER NOT NULL DEFAULT 1,

    -- Configuration states
    desired_state JSONB NOT NULL,
    applied_state JSONB,
    pending_state JSONB,

    -- Status tracking
    status VARCHAR(50) DEFAULT 'pending', -- pending, applying, applied, failed, drift_detected
    apply_status_message TEXT,
    last_applied_at TIMESTAMP,
    last_drift_check TIMESTAMP,

    -- Policy configuration
    drift_policy VARCHAR(50) DEFAULT 'inherit', -- inherit, auto_revert, report_and_ask, ignore
    auto_apply BOOLEAN DEFAULT true,

    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),

    UNIQUE(agent_id, module_name),
    FOREIGN KEY (agent_id) REFERENCES agent_configurations(agent_id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_agent_modules_agent ON agent_config_modules(agent_id);
CREATE INDEX IF NOT EXISTS idx_agent_modules_status ON agent_config_modules(status);
CREATE INDEX IF NOT EXISTS idx_agent_modules_agent_module ON agent_config_modules(agent_id, module_name);

-- Configuration change history for audit and rollback
CREATE TABLE IF NOT EXISTS agent_config_history (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,
    module_name VARCHAR(50) NOT NULL,
    module_version INTEGER NOT NULL,

    desired_state JSONB NOT NULL,
    applied_state JSONB,

    change_type VARCHAR(50), -- create, update, delete, rollback
    changed_by VARCHAR(255), -- user_id or 'system'
    change_reason TEXT,
    change_metadata JSONB,

    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_config_history_agent ON agent_config_history(agent_id, module_name);
CREATE INDEX IF NOT EXISTS idx_config_history_time ON agent_config_history(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_config_history_agent_time ON agent_config_history(agent_id, created_at DESC);

-- ============================================================================
-- DRIFT DETECTION TABLES
-- ============================================================================

-- Configuration drift tracking
CREATE TABLE IF NOT EXISTS agent_config_drift (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,
    module_name VARCHAR(50) NOT NULL,

    drift_type VARCHAR(50), -- added, removed, modified
    resource_type VARCHAR(100), -- iptables_rule, sysctl_value, wg_interface, ovpn_instance
    resource_path VARCHAR(500), -- JSON path: firewall.iptables[2].action

    expected_value JSONB,
    actual_value JSONB,

    detected_at TIMESTAMP DEFAULT NOW(),
    resolved_at TIMESTAMP,
    resolution VARCHAR(50), -- ignored, reverted, accepted_update_desired, accepted_keep_drift
    resolved_by VARCHAR(255),
    resolution_notes TEXT
);

CREATE INDEX IF NOT EXISTS idx_drift_agent ON agent_config_drift(agent_id);
CREATE INDEX IF NOT EXISTS idx_drift_agent_module ON agent_config_drift(agent_id, module_name);
CREATE INDEX IF NOT EXISTS idx_drift_unresolved ON agent_config_drift(agent_id, module_name) WHERE resolved_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_drift_detected_at ON agent_config_drift(detected_at DESC);

-- ============================================================================
-- OPERATIONAL AUDIT TABLES
-- ============================================================================

-- Agent apply actions log
CREATE TABLE IF NOT EXISTS agent_apply_actions (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,
    module_name VARCHAR(50) NOT NULL,
    module_version INTEGER,

    action_type VARCHAR(50), -- validate, dry_run, apply, rollback
    action_status VARCHAR(50), -- started, success, failed

    changes_applied JSONB,
    execution_time_ms INTEGER,
    error_message TEXT,

    triggered_by VARCHAR(50), -- reconciler_loop, websocket_push, manual_api

    started_at TIMESTAMP DEFAULT NOW(),
    completed_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_apply_actions_agent ON agent_apply_actions(agent_id, completed_at DESC);
CREATE INDEX IF NOT EXISTS idx_apply_actions_module ON agent_apply_actions(module_name);
CREATE INDEX IF NOT EXISTS idx_apply_actions_status ON agent_apply_actions(action_status);

-- ============================================================================
-- OPENVPN SUPPORT TABLES
-- ============================================================================

-- OpenVPN server instances
CREATE TABLE IF NOT EXISTS openvpn_servers (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,
    instance_name VARCHAR(255) NOT NULL,

    -- Network configuration
    protocol_type VARCHAR(10) DEFAULT 'udp', -- udp/tcp
    listen_port INTEGER NOT NULL,
    mode VARCHAR(10) DEFAULT 'tun', -- tun/tap
    network VARCHAR(50),
    topology VARCHAR(20) DEFAULT 'subnet',

    -- PKI keys (encrypted with AgentEncryptionKey)
    ca_cert TEXT,
    server_cert TEXT,
    server_key_encrypted TEXT NOT NULL,
    tls_auth_key_encrypted TEXT,
    dh_params TEXT,

    -- Crypto configuration
    cipher VARCHAR(50) DEFAULT 'AES-256-GCM',
    auth VARCHAR(50) DEFAULT 'SHA256',
    tls_version_min VARCHAR(10) DEFAULT '1.2',

    -- Status
    status VARCHAR(50) DEFAULT 'stopped', -- stopped, running, error
    pid INTEGER,
    management_interface_port INTEGER,

    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),

    UNIQUE(agent_id, instance_name)
);

CREATE INDEX IF NOT EXISTS idx_openvpn_servers_agent ON openvpn_servers(agent_id);
CREATE INDEX IF NOT EXISTS idx_openvpn_servers_status ON openvpn_servers(status);

-- OpenVPN client certificates
CREATE TABLE IF NOT EXISTS openvpn_clients (
    id SERIAL PRIMARY KEY,
    server_id INTEGER NOT NULL REFERENCES openvpn_servers(id) ON DELETE CASCADE,
    client_name VARCHAR(255) NOT NULL,

    client_cert TEXT,
    client_key_encrypted TEXT NOT NULL,
    config_file TEXT,

    static_ip VARCHAR(50),

    -- Status
    revoked BOOLEAN DEFAULT false,
    revoked_at TIMESTAMP,
    revoked_reason TEXT,

    last_connection TIMESTAMP,
    connection_count INTEGER DEFAULT 0,

    created_at TIMESTAMP DEFAULT NOW(),

    UNIQUE(server_id, client_name)
);

CREATE INDEX IF NOT EXISTS idx_openvpn_clients_server ON openvpn_clients(server_id);
CREATE INDEX IF NOT EXISTS idx_openvpn_clients_revoked ON openvpn_clients(revoked);

-- OpenVPN connection log
CREATE TABLE IF NOT EXISTS openvpn_connections (
    id SERIAL PRIMARY KEY,
    server_id INTEGER REFERENCES openvpn_servers(id) ON DELETE CASCADE,
    client_name VARCHAR(255),

    client_real_ip VARCHAR(50),
    client_vpn_ip VARCHAR(50),

    connected_at TIMESTAMP DEFAULT NOW(),
    disconnected_at TIMESTAMP,

    bytes_received BIGINT,
    bytes_sent BIGINT
);

CREATE INDEX IF NOT EXISTS idx_ovpn_connections_server ON openvpn_connections(server_id, connected_at DESC);
CREATE INDEX IF NOT EXISTS idx_ovpn_connections_client ON openvpn_connections(client_name);

-- ============================================================================
-- INITIAL DATA POPULATION
-- ============================================================================

-- Create agent configuration entries for existing agents
INSERT INTO agent_configurations (agent_id, agent_hostname, status)
SELECT DISTINCT agent_id, agent_id as agent_hostname, 'active'
FROM wireguard_interfaces
WHERE agent_id IS NOT NULL
ON CONFLICT (agent_id) DO NOTHING;

-- ============================================================================
-- MIGRATION METADATA
-- ============================================================================

COMMENT ON TABLE agent_configurations IS 'Central agent configuration reference with global settings';
COMMENT ON TABLE agent_config_modules IS 'Modular configuration storage with desired/actual/pending states';
COMMENT ON TABLE agent_config_history IS 'Audit trail and rollback capability for configuration changes';
COMMENT ON TABLE agent_config_drift IS 'Drift detection tracking with resolution workflow';
COMMENT ON TABLE agent_apply_actions IS 'Operational audit log of agent apply actions';
COMMENT ON TABLE openvpn_servers IS 'OpenVPN server instances with encrypted PKI keys';
COMMENT ON TABLE openvpn_clients IS 'OpenVPN client certificates and connection tracking';
COMMENT ON TABLE openvpn_connections IS 'OpenVPN connection history and statistics';
