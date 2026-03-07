-- Migration 036: Web PKI for internal domain SSL certificates
-- Stores a dedicated Web CA (separate from IPSec CA) and per-suffix wildcard certs
-- used by Nginx for TLS termination on internal domains (e.g. *.branchsite.vpn)

CREATE TABLE IF NOT EXISTS web_pki_ca (
    id              SERIAL PRIMARY KEY,
    common_name     VARCHAR(255) NOT NULL DEFAULT 'Privycs Web CA',
    ca_cert_pem     TEXT NOT NULL,
    ca_key_pem      TEXT NOT NULL,
    key_type        VARCHAR(10) NOT NULL DEFAULT 'ecdsa',
    serial_counter  BIGINT NOT NULL DEFAULT 1,
    created_at      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    expires_at      TIMESTAMP WITH TIME ZONE NOT NULL,
    fingerprint_sha256 VARCHAR(95) NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS web_pki_certificates (
    id              SERIAL PRIMARY KEY,
    ca_id           INTEGER NOT NULL REFERENCES web_pki_ca(id) ON DELETE CASCADE,
    domain_suffix   VARCHAR(255) NOT NULL,
    cert_pem        TEXT NOT NULL,
    key_pem         TEXT NOT NULL,
    is_wildcard     BOOLEAN NOT NULL DEFAULT true,
    created_at      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    expires_at      TIMESTAMP WITH TIME ZONE NOT NULL,
    UNIQUE(domain_suffix)
);
