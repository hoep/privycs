-- Migration 114: Agent Enrollment Tokens and Credentials
-- Enables zero-config agent enrollment via time-limited tokens
-- and per-agent JWT authentication replacing legacy token-prefix auth

CREATE TABLE IF NOT EXISTS agent_enrollment_tokens (
    id SERIAL PRIMARY KEY,
    token VARCHAR(64) NOT NULL UNIQUE,
    label VARCHAR(255) NOT NULL,
    created_by INTEGER REFERENCES users(id),
    location VARCHAR(255),
    agent_tags TEXT[] DEFAULT '{}',
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ,
    used_by_agent_id VARCHAR(255),
    used_from_ip VARCHAR(50),
    max_uses INTEGER DEFAULT 1,
    use_count INTEGER DEFAULT 0,
    is_revoked BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_enrollment_tokens_token ON agent_enrollment_tokens(token);
CREATE INDEX idx_enrollment_tokens_active ON agent_enrollment_tokens(expires_at)
    WHERE used_at IS NULL AND is_revoked = false;

CREATE TABLE IF NOT EXISTS agent_credentials (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL UNIQUE
        REFERENCES agent_configurations(agent_id) ON DELETE CASCADE,
    jwt_secret VARCHAR(128) NOT NULL,
    issued_at TIMESTAMPTZ DEFAULT NOW(),
    last_used_at TIMESTAMPTZ,
    rotated_at TIMESTAMPTZ,
    is_revoked BOOLEAN DEFAULT false,
    revoke_reason TEXT
);

CREATE INDEX idx_agent_credentials_agent ON agent_credentials(agent_id);
