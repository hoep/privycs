-- Migration 121: NAT Traversal / STUN/TURN Relay Infrastructure
-- Adds gateway-level STUN/TURN server configuration,
-- per-agent TCP tunnel settings, credential management, and session tracking.

-- ============================================================================
-- Global STUN/TURN configuration (runs on the gateway)
-- ============================================================================
CREATE TABLE IF NOT EXISTS nat_traversal_config (
    id                             SERIAL PRIMARY KEY,
    -- STUN settings
    stun_enabled                   BOOLEAN NOT NULL DEFAULT true,
    stun_port                      INTEGER NOT NULL DEFAULT 3478,
    -- TURN relay settings
    turn_enabled                   BOOLEAN NOT NULL DEFAULT false,
    turn_relay_port_min            INTEGER NOT NULL DEFAULT 49152,
    turn_relay_port_max            INTEGER NOT NULL DEFAULT 65535,
    turn_tls_enabled               BOOLEAN NOT NULL DEFAULT false,
    turn_tls_port                  INTEGER NOT NULL DEFAULT 5349,
    turn_external_ip               VARCHAR(45),
    turn_realm                     VARCHAR(255),
    turn_max_relay_bandwidth_mbps  INTEGER NOT NULL DEFAULT 100,
    turn_max_allocations           INTEGER NOT NULL DEFAULT 500,
    turn_credential_ttl_seconds    INTEGER NOT NULL DEFAULT 86400,
    turn_shared_secret             VARCHAR(512),
    created_at                     TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at                     TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Insert default config row (singleton pattern like global_dns_settings)
INSERT INTO nat_traversal_config (id, stun_enabled, turn_enabled)
VALUES (1, true, false)
ON CONFLICT DO NOTHING;

-- ============================================================================
-- Per-agent TCP tunnel configuration (WireGuard UDP-over-TCP wrapper)
-- ============================================================================
CREATE TABLE IF NOT EXISTS nat_traversal_agent_config (
    id                  SERIAL PRIMARY KEY,
    agent_id            VARCHAR(255) NOT NULL UNIQUE,
    tcp_tunnel_enabled  BOOLEAN NOT NULL DEFAULT false,
    tcp_tunnel_port     INTEGER NOT NULL DEFAULT 8443,
    created_at          TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- ============================================================================
-- Time-limited TURN credentials (RFC 5766 long-term credential mechanism)
-- ============================================================================
CREATE TABLE IF NOT EXISTS nat_traversal_credentials (
    id              SERIAL PRIMARY KEY,
    username        VARCHAR(255) NOT NULL,
    credential      VARCHAR(255) NOT NULL,
    user_id         VARCHAR(255),
    agent_id        VARCHAR(255),
    peer_id         INTEGER,
    protocol        VARCHAR(20),
    expires_at      TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_nat_creds_expires ON nat_traversal_credentials(expires_at);
CREATE INDEX IF NOT EXISTS idx_nat_creds_agent ON nat_traversal_credentials(agent_id);
CREATE INDEX IF NOT EXISTS idx_nat_creds_user ON nat_traversal_credentials(user_id);

-- ============================================================================
-- Active relay sessions (monitoring and bandwidth tracking)
-- ============================================================================
CREATE TABLE IF NOT EXISTS nat_traversal_sessions (
    id                  SERIAL PRIMARY KEY,
    credential_id       INTEGER REFERENCES nat_traversal_credentials(id) ON DELETE SET NULL,
    agent_id            VARCHAR(255) NOT NULL,
    client_ip           VARCHAR(45) NOT NULL,
    client_port         INTEGER NOT NULL DEFAULT 0,
    relay_ip            VARCHAR(45),
    relay_port          INTEGER,
    peer_ip             VARCHAR(45),
    peer_port           INTEGER,
    protocol            VARCHAR(20),
    nat_type            VARCHAR(30),
    connection_method   VARCHAR(20) NOT NULL DEFAULT 'turn_relay',
    bytes_relayed_rx    BIGINT NOT NULL DEFAULT 0,
    bytes_relayed_tx    BIGINT NOT NULL DEFAULT 0,
    started_at          TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    ended_at            TIMESTAMP WITH TIME ZONE
);

CREATE INDEX IF NOT EXISTS idx_nat_sessions_agent ON nat_traversal_sessions(agent_id);
CREATE INDEX IF NOT EXISTS idx_nat_sessions_active ON nat_traversal_sessions(ended_at) WHERE ended_at IS NULL;
