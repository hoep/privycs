-- Migration 041: Site-to-Site Quick Link Tracking
-- Tracks wizard-created site-to-site links for lifecycle management

CREATE TABLE IF NOT EXISTS site_to_site_links (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    link_name           VARCHAR(255) NOT NULL,
    site_a_agent_id     VARCHAR(255) NOT NULL,
    site_a_interface_id INTEGER REFERENCES wireguard_interfaces(id) ON DELETE SET NULL,
    site_a_subnet       VARCHAR(50) NOT NULL,
    site_a_lan_networks TEXT DEFAULT '',
    site_b_agent_id     VARCHAR(255) NOT NULL,
    site_b_interface_id INTEGER REFERENCES wireguard_interfaces(id) ON DELETE SET NULL,
    site_b_subnet       VARCHAR(50) NOT NULL,
    site_b_lan_networks TEXT DEFAULT '',
    status              VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'deploying', 'connected', 'error', 'deleted')),
    error_message       TEXT DEFAULT '',
    created_at          TIMESTAMPTZ DEFAULT NOW(),
    updated_at          TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_s2s_links_agents ON site_to_site_links(site_a_agent_id, site_b_agent_id);
