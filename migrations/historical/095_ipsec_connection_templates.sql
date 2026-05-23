-- Migration: 095_ipsec_connection_templates.sql
-- Description: IPSec connection templates for reusable configuration patterns
-- Created: 2026-02-01

-- ============================================================================
-- IPSec Connection Templates Table
-- ============================================================================
-- Templates allow users to save common IPSec connection configurations
-- and quickly apply them when creating new connections (Child SAs)

CREATE TABLE IF NOT EXISTS ipsec_connection_templates (
    id SERIAL PRIMARY KEY,

    -- Template identification
    template_name VARCHAR(100) NOT NULL,
    interface_id INTEGER REFERENCES ipsec_interfaces(id) ON DELETE CASCADE,
    description TEXT,

    -- Template type classification
    template_type VARCHAR(50) DEFAULT 'site-to-site',
    -- Values: site-to-site, roadwarrior, hub-spoke, mesh, custom

    -- Traffic Selectors (equivalent to WireGuard AllowedIPs)
    local_ts TEXT[] DEFAULT '{}',      -- Local traffic selectors (CIDR)
    remote_ts TEXT[] DEFAULT '{}',     -- Remote traffic selectors (CIDR)

    -- Authentication settings
    auth_method VARCHAR(50) DEFAULT 'psk',
    -- Values: psk, pubkey, eap-mschapv2, eap-tls, eap-radius

    -- IKE Phase 1 settings
    ike_version INTEGER DEFAULT 2 CHECK (ike_version IN (1, 2)),
    ike_proposals TEXT[] DEFAULT ARRAY['aes256-sha256-modp2048'],
    ike_lifetime VARCHAR(20) DEFAULT '4h',

    -- ESP/Child SA settings (Phase 2)
    esp_proposals TEXT[] DEFAULT ARRAY['aes256-sha256'],
    child_lifetime VARCHAR(20) DEFAULT '1h',

    -- DPD (Dead Peer Detection) settings
    dpd_delay VARCHAR(20) DEFAULT '30s',
    dpd_timeout VARCHAR(20) DEFAULT '120s',
    dpd_action VARCHAR(20) DEFAULT 'restart' CHECK (dpd_action IN ('none', 'clear', 'restart')),

    -- Connection behavior
    start_action VARCHAR(20) DEFAULT 'none' CHECK (start_action IN ('none', 'trap', 'start')),
    close_action VARCHAR(20) DEFAULT 'none' CHECK (close_action IN ('none', 'trap', 'restart')),

    -- Tunnel mode
    mode VARCHAR(20) DEFAULT 'tunnel' CHECK (mode IN ('tunnel', 'transport')),

    -- Key exchange settings
    rekey_time VARCHAR(20) DEFAULT '3h',
    reauth_time VARCHAR(20) DEFAULT '0s',

    -- Fragmentation
    fragmentation VARCHAR(20) DEFAULT 'yes' CHECK (fragmentation IN ('yes', 'no', 'force', 'accept')),

    -- Audit fields
    created_by VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    -- Constraints
    CONSTRAINT unique_ipsec_template_name UNIQUE (template_name),
    CONSTRAINT unique_ipsec_template_per_interface UNIQUE (interface_id, template_name)
);

-- ============================================================================
-- Indexes for Performance
-- ============================================================================

CREATE INDEX IF NOT EXISTS idx_ipsec_conn_templates_interface_id
    ON ipsec_connection_templates(interface_id);

CREATE INDEX IF NOT EXISTS idx_ipsec_conn_templates_name
    ON ipsec_connection_templates(template_name);

CREATE INDEX IF NOT EXISTS idx_ipsec_conn_templates_type
    ON ipsec_connection_templates(template_type);

CREATE INDEX IF NOT EXISTS idx_ipsec_conn_templates_created_at
    ON ipsec_connection_templates(created_at DESC);

-- ============================================================================
-- Trigger for updated_at
-- ============================================================================

CREATE OR REPLACE FUNCTION update_ipsec_conn_templates_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trigger_ipsec_conn_templates_updated_at ON ipsec_connection_templates;
CREATE TRIGGER trigger_ipsec_conn_templates_updated_at
    BEFORE UPDATE ON ipsec_connection_templates
    FOR EACH ROW
    EXECUTE FUNCTION update_ipsec_conn_templates_timestamp();

-- ============================================================================
-- Default Templates (REMOVED)
-- ============================================================================
-- System templates have been removed per user request.
-- Users create their own templates via the UI.

-- ============================================================================
-- Comments
-- ============================================================================

COMMENT ON TABLE ipsec_connection_templates IS
'IPSec connection templates for reusable configurations. Similar to WireGuard peer templates.';

COMMENT ON COLUMN ipsec_connection_templates.template_type IS
'Classification: site-to-site, roadwarrior, hub-spoke, mesh, custom';

COMMENT ON COLUMN ipsec_connection_templates.local_ts IS
'Local traffic selectors in CIDR notation. Equivalent to WireGuard server_networks.';

COMMENT ON COLUMN ipsec_connection_templates.remote_ts IS
'Remote traffic selectors in CIDR notation. Equivalent to WireGuard peer_networks.';

COMMENT ON COLUMN ipsec_connection_templates.ike_proposals IS
'IKE Phase 1 proposals in format: encryption-integrity-dhgroup';

COMMENT ON COLUMN ipsec_connection_templates.esp_proposals IS
'ESP/Child SA proposals in format: encryption-integrity';

COMMENT ON COLUMN ipsec_connection_templates.start_action IS
'Action on daemon start: none=wait, trap=on-demand, start=immediate';

COMMENT ON COLUMN ipsec_connection_templates.close_action IS
'Action on connection close: none=stay down, trap=on-demand, restart=reconnect';
