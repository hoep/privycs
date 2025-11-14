-- Peer Templates: Reusable configuration templates for WireGuard peers
-- This enables standardized peer configurations with predefined routing and network settings

CREATE TABLE IF NOT EXISTS peer_templates (
    id SERIAL PRIMARY KEY,
    template_name VARCHAR(100) NOT NULL,
    interface_id INTEGER NOT NULL REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,
    tunnel_type VARCHAR(10) NOT NULL CHECK (tunnel_type IN ('full', 'split')),
    server_networks TEXT[] DEFAULT '{}',
    peer_networks TEXT[] DEFAULT '{}',
    persistent_keepalive INTEGER DEFAULT 0 CHECK (persistent_keepalive >= 0 AND persistent_keepalive <= 300),
    peer_type VARCHAR(50) DEFAULT 'other',
    description TEXT,
    created_by VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT unique_template_per_interface UNIQUE (interface_id, template_name)
);

-- Index for fast template lookup by interface
CREATE INDEX IF NOT EXISTS idx_peer_templates_interface_id ON peer_templates(interface_id);

-- Index for template name searches
CREATE INDEX IF NOT EXISTS idx_peer_templates_name ON peer_templates(template_name);

-- Comment on table
COMMENT ON TABLE peer_templates IS 'Reusable configuration templates for WireGuard peer provisioning';
COMMENT ON COLUMN peer_templates.tunnel_type IS 'full = route all traffic (0.0.0.0/0), split = route specific networks only';
COMMENT ON COLUMN peer_templates.server_networks IS 'Networks accessible through the VPN server (for split tunnel)';
COMMENT ON COLUMN peer_templates.peer_networks IS 'Local networks that should be routed (for split tunnel)';
COMMENT ON COLUMN peer_templates.persistent_keepalive IS 'Keepalive interval in seconds (0 = disabled, recommended: 25 for NAT/mobile)';
COMMENT ON COLUMN peer_templates.peer_type IS 'Type of peer: client, server, router, or other';
