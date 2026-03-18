-- Migration 037: Web Access Resources (Browser-based Reverse Proxy)
-- Enables clientless browser access to internal resources via subdomain routing

CREATE TABLE IF NOT EXISTS web_access_domains (
    id              SERIAL PRIMARY KEY,
    base_domain     VARCHAR(255) NOT NULL UNIQUE,
    wildcard_cert_path  VARCHAR(512),
    wildcard_key_path   VARCHAR(512),
    cert_expiry     TIMESTAMPTZ,
    auto_renew      BOOLEAN NOT NULL DEFAULT true,
    is_active       BOOLEAN NOT NULL DEFAULT true,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS web_access_resources (
    id              SERIAL PRIMARY KEY,
    name            VARCHAR(255) NOT NULL,
    subdomain       VARCHAR(63) NOT NULL,
    domain_id       INTEGER NOT NULL REFERENCES web_access_domains(id) ON DELETE CASCADE,
    target_host     VARCHAR(255) NOT NULL,
    target_port     INTEGER NOT NULL DEFAULT 80,
    target_protocol VARCHAR(10) NOT NULL DEFAULT 'http',
    description     TEXT DEFAULT '',
    is_active       BOOLEAN NOT NULL DEFAULT true,
    require_mfa     BOOLEAN NOT NULL DEFAULT false,
    allowed_user_ids TEXT[] DEFAULT '{}',
    allowed_group_ids INTEGER[] DEFAULT '{}',
    health_status   VARCHAR(20) DEFAULT 'unknown',
    health_check_path VARCHAR(255) DEFAULT '/',
    custom_headers  JSONB DEFAULT '{}',
    preserve_host   BOOLEAN NOT NULL DEFAULT false,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(subdomain, domain_id)
);

CREATE INDEX IF NOT EXISTS idx_web_access_resources_domain_id ON web_access_resources(domain_id);
CREATE INDEX IF NOT EXISTS idx_web_access_resources_subdomain ON web_access_resources(subdomain);
CREATE INDEX IF NOT EXISTS idx_web_access_resources_active ON web_access_resources(is_active);
CREATE INDEX IF NOT EXISTS idx_web_access_domains_active ON web_access_domains(is_active);
