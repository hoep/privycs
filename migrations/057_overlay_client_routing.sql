-- Migration 057: Overlay Client Routing Enhancement
-- Adds support for geo, lowest_latency, round_robin routing policies
-- and split tunneling (bypass networks)

-- 1. Extend peer_routing_rules for round_robin support
ALTER TABLE peer_routing_rules
    ADD COLUMN IF NOT EXISTS round_robin_region VARCHAR(20),
    ADD COLUMN IF NOT EXISTS round_robin_interval_seconds INT DEFAULT 300,
    ADD COLUMN IF NOT EXISTS round_robin_last_rotation TIMESTAMP,
    ADD COLUMN IF NOT EXISTS round_robin_current_index INT DEFAULT 0;

-- 2. Add client geo tracking to wireguard_peers
ALTER TABLE wireguard_peers
    ADD COLUMN IF NOT EXISTS client_country_code VARCHAR(2),
    ADD COLUMN IF NOT EXISTS client_city VARCHAR(100),
    ADD COLUMN IF NOT EXISTS client_latitude DECIMAL(10, 7),
    ADD COLUMN IF NOT EXISTS client_longitude DECIMAL(10, 7),
    ADD COLUMN IF NOT EXISTS client_rtt_ms FLOAT,
    ADD COLUMN IF NOT EXISTS last_seen_ip INET;

-- 3. Create overlay_bypass_networks for split tunneling (interface level)
CREATE TABLE IF NOT EXISTS overlay_bypass_networks (
    id SERIAL PRIMARY KEY,
    interface_id INT NOT NULL REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,
    network CIDR NOT NULL,
    description VARCHAR(255),
    enabled BOOLEAN DEFAULT true,
    priority INT DEFAULT 100,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(interface_id, network)
);

-- 4. Create peer_bypass_networks for per-peer overrides
CREATE TABLE IF NOT EXISTS peer_bypass_networks (
    id SERIAL PRIMARY KEY,
    peer_id INT NOT NULL REFERENCES wireguard_peers(id) ON DELETE CASCADE,
    network CIDR NOT NULL,
    enabled BOOLEAN DEFAULT true,
    priority INT DEFAULT 100,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(peer_id, network)
);

-- 5. Create region mapping for round_robin
CREATE TABLE IF NOT EXISTS overlay_exit_regions (
    id SERIAL PRIMARY KEY,
    region_code VARCHAR(20) NOT NULL UNIQUE, -- 'europe', 'americas', 'asia', 'oceania', 'africa'
    region_name VARCHAR(100) NOT NULL,
    country_codes TEXT[] NOT NULL -- Array of ISO country codes in this region
);

-- Insert default regions
INSERT INTO overlay_exit_regions (region_code, region_name, country_codes) VALUES
    ('europe', 'Europe', ARRAY['AT', 'BE', 'BG', 'CH', 'CZ', 'DE', 'DK', 'EE', 'ES', 'FI', 'FR', 'GB', 'GR', 'HR', 'HU', 'IE', 'IT', 'LT', 'LV', 'NL', 'NO', 'PL', 'PT', 'RO', 'RS', 'SE', 'SI', 'SK', 'UA']),
    ('americas', 'Americas', ARRAY['US', 'CA', 'MX', 'BR', 'AR', 'CL', 'CO', 'PE', 'VE']),
    ('asia', 'Asia', ARRAY['JP', 'KR', 'SG', 'HK', 'TW', 'IN', 'ID', 'MY', 'TH', 'VN', 'PH', 'IL', 'AE', 'TR']),
    ('oceania', 'Oceania', ARRAY['AU', 'NZ']),
    ('africa', 'Africa', ARRAY['ZA', 'EG', 'KE', 'NG', 'MA'])
ON CONFLICT (region_code) DO NOTHING;

-- 6. Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_overlay_bypass_networks_interface ON overlay_bypass_networks(interface_id) WHERE enabled = true;
CREATE INDEX IF NOT EXISTS idx_peer_bypass_networks_peer ON peer_bypass_networks(peer_id) WHERE enabled = true;
CREATE INDEX IF NOT EXISTS idx_peers_client_country ON wireguard_peers(client_country_code) WHERE client_country_code IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_peers_last_seen_ip ON wireguard_peers(last_seen_ip) WHERE last_seen_ip IS NOT NULL;

-- 7. Update trigger for overlay_bypass_networks
CREATE OR REPLACE FUNCTION update_overlay_bypass_networks_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trigger_overlay_bypass_networks_updated_at ON overlay_bypass_networks;
CREATE TRIGGER trigger_overlay_bypass_networks_updated_at
    BEFORE UPDATE ON overlay_bypass_networks
    FOR EACH ROW
    EXECUTE FUNCTION update_overlay_bypass_networks_updated_at();

-- 8. View for easy exit selection with region info
CREATE OR REPLACE VIEW overlay_exits_with_region AS
SELECT
    p.id,
    p.peer_name,
    p.endpoint,
    p.is_connected,
    p.latency_ms,
    p.health_status,
    COALESCE(p.provider_country_code, p.country_code) as country_code,
    p.provider_city as city,
    r.region_code,
    r.region_name,
    i.interface_name,
    i.id as interface_id
FROM wireguard_peers p
JOIN wireguard_interfaces i ON p.interface_id = i.id
LEFT JOIN overlay_exit_regions r ON COALESCE(p.provider_country_code, p.country_code) = ANY(r.country_codes)
WHERE i.interface_role = 'overlay_providers'
  AND p.health_status IN ('healthy', 'unknown')
ORDER BY p.latency_ms NULLS LAST;

COMMENT ON TABLE overlay_bypass_networks IS 'Networks that bypass VPN routing (split tunneling) at interface level';
COMMENT ON TABLE peer_bypass_networks IS 'Per-peer network bypass overrides';
COMMENT ON TABLE overlay_exit_regions IS 'Geographic region definitions for round-robin routing';
COMMENT ON VIEW overlay_exits_with_region IS 'VPN exit points with region information for routing decisions';
