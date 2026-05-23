-- Migration 102: IPSec EAP-MSCHAPv2 User Support
-- Adds EAP authentication support for Windows IKEv2 clients

-- Add eap_enabled flag to ipsec_interfaces
ALTER TABLE ipsec_interfaces ADD COLUMN IF NOT EXISTS eap_enabled BOOLEAN DEFAULT false;

-- EAP user credentials table
CREATE TABLE IF NOT EXISTS ipsec_eap_users (
    id SERIAL PRIMARY KEY,
    interface_id INTEGER NOT NULL REFERENCES ipsec_interfaces(id) ON DELETE CASCADE,
    username VARCHAR(255) NOT NULL,
    password_encrypted TEXT NOT NULL,
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(interface_id, username)
);

CREATE INDEX IF NOT EXISTS idx_ipsec_eap_users_interface ON ipsec_eap_users(interface_id);
CREATE INDEX IF NOT EXISTS idx_ipsec_eap_users_enabled ON ipsec_eap_users(interface_id, enabled) WHERE enabled = true;

-- Grant permissions to application user
GRANT ALL PRIVILEGES ON TABLE ipsec_eap_users TO privycs;
GRANT USAGE, SELECT ON SEQUENCE ipsec_eap_users_id_seq TO privycs;
