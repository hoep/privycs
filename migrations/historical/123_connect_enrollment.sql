-- Migration 123: Connect client enrollment tokens
-- Enables one-command enrollment for privycs-connect clients

CREATE TABLE IF NOT EXISTS connect_enrollment_tokens (
    id              SERIAL PRIMARY KEY,
    token           VARCHAR(64) NOT NULL UNIQUE,
    label           VARCHAR(255) NOT NULL,
    interface_id    INTEGER NOT NULL REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,
    peer_type       VARCHAR(50) NOT NULL DEFAULT 'connect_client',
    tunnel_type     VARCHAR(20) NOT NULL DEFAULT 'full',
    server_networks TEXT,
    dns_override    TEXT,
    expires_at      TIMESTAMPTZ NOT NULL,
    max_uses        INTEGER NOT NULL DEFAULT 1,
    use_count       INTEGER NOT NULL DEFAULT 0,
    is_revoked      BOOLEAN NOT NULL DEFAULT FALSE,
    created_by      VARCHAR(255) REFERENCES users(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_connect_enrollment_tokens_token ON connect_enrollment_tokens(token);
CREATE INDEX IF NOT EXISTS idx_connect_enrollment_tokens_interface ON connect_enrollment_tokens(interface_id);

-- Connect client credentials (JWT for reconnect/refresh)
CREATE TABLE IF NOT EXISTS connect_client_credentials (
    id              SERIAL PRIMARY KEY,
    peer_id         INTEGER NOT NULL REFERENCES wireguard_peers(id) ON DELETE CASCADE,
    jwt_secret      VARCHAR(128) NOT NULL,
    hostname        VARCHAR(255),
    os              VARCHAR(50),
    arch            VARCHAR(20),
    enrolled_via    INTEGER REFERENCES connect_enrollment_tokens(id),
    is_revoked      BOOLEAN NOT NULL DEFAULT FALSE,
    last_used_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_connect_client_credentials_peer ON connect_client_credentials(peer_id);
