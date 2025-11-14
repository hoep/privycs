-- Migration: Create peer_templates table
-- Description: Add support for peer configuration templates
-- Date: 2025-11-14
-- Version: 0.7.1.195

-- Create peer_templates table
CREATE TABLE IF NOT EXISTS peer_templates (
    id SERIAL PRIMARY KEY,
    template_name VARCHAR(100) NOT NULL,
    interface_id INTEGER NOT NULL REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,

    -- Tunnel configuration
    tunnel_type VARCHAR(20) NOT NULL DEFAULT 'full',

    -- Networks (stored as text arrays for split tunneling)
    server_networks TEXT[] DEFAULT '{}',
    peer_networks TEXT[] DEFAULT '{}',

    -- Connection settings
    persistent_keepalive INTEGER NOT NULL DEFAULT 0,
    peer_type VARCHAR(50) DEFAULT 'client',
    description TEXT,

    -- Metadata
    created_by VARCHAR(255),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    -- Constraints
    CONSTRAINT valid_tunnel_type CHECK (tunnel_type IN ('full', 'split')),
    CONSTRAINT valid_keepalive CHECK (persistent_keepalive >= 0 AND persistent_keepalive <= 300),
    CONSTRAINT valid_peer_type CHECK (peer_type IN ('client', 'server', 'other'))
);

-- Indexes for performance
CREATE INDEX idx_peer_templates_interface ON peer_templates(interface_id);
CREATE INDEX idx_peer_templates_created_by ON peer_templates(created_by);
CREATE INDEX idx_peer_templates_tunnel_type ON peer_templates(tunnel_type);

-- Trigger to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_peer_templates_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER peer_templates_updated_at
    BEFORE UPDATE ON peer_templates
    FOR EACH ROW
    EXECUTE FUNCTION update_peer_templates_updated_at();

-- Add comments for documentation
COMMENT ON TABLE peer_templates IS 'User-defined templates for WireGuard peer configuration';
COMMENT ON COLUMN peer_templates.template_name IS 'User-friendly name for the template';
COMMENT ON COLUMN peer_templates.tunnel_type IS 'full: route all traffic (0.0.0.0/0), split: route specific networks only';
COMMENT ON COLUMN peer_templates.server_networks IS 'Networks behind the server accessible through VPN (for split tunneling)';
COMMENT ON COLUMN peer_templates.peer_networks IS 'Networks behind the peer that should be routed (for split tunneling)';
COMMENT ON COLUMN peer_templates.persistent_keepalive IS 'Keepalive interval in seconds (0=disabled, 25=recommended for mobile)';

-- Insert default templates for common use cases
INSERT INTO peer_templates (template_name, interface_id, tunnel_type, persistent_keepalive, peer_type, description, created_by)
SELECT
    'Mobile Device (Full Tunnel)',
    id,
    'full',
    25,
    'client',
    'Recommended for smartphones and tablets. Routes all traffic through VPN with keepalive for NAT traversal.',
    'system'
FROM wireguard_interfaces
WHERE interface_name = 'wg0'
LIMIT 1
ON CONFLICT DO NOTHING;

INSERT INTO peer_templates (template_name, interface_id, tunnel_type, persistent_keepalive, peer_type, description, created_by)
SELECT
    'Desktop (Full Tunnel)',
    id,
    'full',
    0,
    'client',
    'Recommended for laptops and desktop computers. Routes all traffic through VPN without keepalive.',
    'system'
FROM wireguard_interfaces
WHERE interface_name = 'wg0'
LIMIT 1
ON CONFLICT DO NOTHING;

INSERT INTO peer_templates (template_name, interface_id, tunnel_type, server_networks, persistent_keepalive, peer_type, description, created_by)
SELECT
    'Split Tunnel Client',
    id,
    'split',
    ARRAY['10.0.0.0/8', '172.16.0.0/12', '192.168.0.0/16'],
    25,
    'client',
    'Routes only private networks through VPN. Internet traffic uses local connection.',
    'system'
FROM wireguard_interfaces
WHERE interface_name = 'wg0'
LIMIT 1
ON CONFLICT DO NOTHING;

-- Grant permissions
GRANT SELECT, INSERT, UPDATE, DELETE ON peer_templates TO privycs_app;
GRANT USAGE, SELECT ON SEQUENCE peer_templates_id_seq TO privycs_app;
