-- Migration 054: Simplified Overlay System
--
-- Eliminates separate overlay_providers table in favor of using
-- regular wireguard_peers with namespace isolation.
--
-- New concept:
-- - Interface role 'overlay_providers': Contains VPN provider peers (each in own namespace)
-- - Interface role 'overlay_clients': Client-facing interface with policy routing
-- - peer_routing_rules: Routes clients to specific provider peers
--
-- Author: Privycs Development
-- Date: 2025-11-22

BEGIN;

-- 1. Add new interface roles
ALTER TABLE wireguard_interfaces
DROP CONSTRAINT IF EXISTS wireguard_interfaces_interface_role_check;

ALTER TABLE wireguard_interfaces
ADD CONSTRAINT wireguard_interfaces_interface_role_check
CHECK (interface_role IN ('server', 'client', 'routing', 'overlay', 'overlay_providers', 'overlay_clients'));

-- 2. Add routing_policy to wireguard_peers for overlay clients
ALTER TABLE wireguard_peers
ADD COLUMN IF NOT EXISTS routing_policy VARCHAR(50) DEFAULT NULL;

ALTER TABLE wireguard_peers
ADD COLUMN IF NOT EXISTS routing_provider_peer_id INTEGER REFERENCES wireguard_peers(id) ON DELETE SET NULL;

COMMENT ON COLUMN wireguard_peers.routing_policy IS 'Policy for overlay routing: lowest_latency, round_robin, geo_nearest, manual';
COMMENT ON COLUMN wireguard_peers.routing_provider_peer_id IS 'For overlay_clients: which provider peer to route through (if manual)';

-- 3. Add provider-specific fields to wireguard_peers
ALTER TABLE wireguard_peers
ADD COLUMN IF NOT EXISTS provider_country_code VARCHAR(2) DEFAULT NULL;

ALTER TABLE wireguard_peers
ADD COLUMN IF NOT EXISTS provider_city VARCHAR(100) DEFAULT NULL;

ALTER TABLE wireguard_peers
ADD COLUMN IF NOT EXISTS latency_ms INTEGER DEFAULT NULL;

ALTER TABLE wireguard_peers
ADD COLUMN IF NOT EXISTS last_health_check TIMESTAMPTZ DEFAULT NULL;

ALTER TABLE wireguard_peers
ADD COLUMN IF NOT EXISTS health_status VARCHAR(20) DEFAULT 'unknown';

COMMENT ON COLUMN wireguard_peers.provider_country_code IS 'For overlay_providers peers: country code (AT, DE, etc.)';
COMMENT ON COLUMN wireguard_peers.provider_city IS 'For overlay_providers peers: city name';
COMMENT ON COLUMN wireguard_peers.latency_ms IS 'Measured latency to this peer in milliseconds';
COMMENT ON COLUMN wireguard_peers.health_status IS 'Health status: healthy, degraded, unreachable, unknown';

-- 4. Drop old peer_routing_rules FK to overlay_providers and add new FK to wireguard_peers
ALTER TABLE peer_routing_rules
DROP CONSTRAINT IF EXISTS peer_routing_rules_routing_interface_id_fkey;

-- Change column type from UUID to INTEGER to match wireguard_peers.id
ALTER TABLE peer_routing_rules
DROP COLUMN IF EXISTS routing_interface_id;

ALTER TABLE peer_routing_rules
ADD COLUMN routing_provider_peer_id INTEGER REFERENCES wireguard_peers(id) ON DELETE CASCADE;

-- Add routing policy column
ALTER TABLE peer_routing_rules
ADD COLUMN IF NOT EXISTS routing_policy VARCHAR(50) DEFAULT 'manual';

COMMENT ON COLUMN peer_routing_rules.routing_provider_peer_id IS 'The provider peer to route through';
COMMENT ON COLUMN peer_routing_rules.routing_policy IS 'Routing policy: manual, lowest_latency, round_robin, geo_nearest';

-- 5. Create index for efficient provider peer lookups
CREATE INDEX IF NOT EXISTS idx_wireguard_peers_provider_country
ON wireguard_peers(provider_country_code)
WHERE provider_country_code IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_wireguard_peers_latency
ON wireguard_peers(latency_ms)
WHERE latency_ms IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_wireguard_peers_health
ON wireguard_peers(health_status)
WHERE health_status IS NOT NULL;

-- 6. Create view for easy provider peer listing
CREATE OR REPLACE VIEW overlay_provider_peers AS
SELECT
    p.id,
    p.peer_name,
    p.public_key,
    p.endpoint,
    p.allowed_ips,
    p.network_namespace,
    p.provider_country_code,
    p.provider_city,
    p.latency_ms,
    p.health_status,
    p.last_health_check,
    p.is_connected,
    p.last_handshake,
    i.interface_name,
    i.id as interface_id
FROM wireguard_peers p
JOIN wireguard_interfaces i ON p.interface_id = i.id
WHERE i.interface_role = 'overlay_providers';

COMMENT ON VIEW overlay_provider_peers IS 'View of all peers on overlay_providers interfaces';

-- 7. Create function to get best provider peer based on policy
CREATE OR REPLACE FUNCTION get_best_provider_peer(
    p_provider_interface_id INTEGER,
    p_policy VARCHAR(50),
    p_country_code VARCHAR(2) DEFAULT NULL
) RETURNS INTEGER AS $$
DECLARE
    v_peer_id INTEGER;
BEGIN
    CASE p_policy
        WHEN 'lowest_latency' THEN
            SELECT id INTO v_peer_id
            FROM wireguard_peers
            WHERE interface_id = p_provider_interface_id
              AND health_status = 'healthy'
              AND latency_ms IS NOT NULL
            ORDER BY latency_ms ASC
            LIMIT 1;

        WHEN 'geo_nearest' THEN
            IF p_country_code IS NOT NULL THEN
                SELECT id INTO v_peer_id
                FROM wireguard_peers
                WHERE interface_id = p_provider_interface_id
                  AND health_status = 'healthy'
                  AND provider_country_code = p_country_code
                ORDER BY latency_ms ASC NULLS LAST
                LIMIT 1;
            END IF;
            -- Fallback to lowest latency if no country match
            IF v_peer_id IS NULL THEN
                SELECT id INTO v_peer_id
                FROM wireguard_peers
                WHERE interface_id = p_provider_interface_id
                  AND health_status = 'healthy'
                ORDER BY latency_ms ASC NULLS LAST
                LIMIT 1;
            END IF;

        WHEN 'round_robin' THEN
            -- Get next peer in rotation based on usage count or random
            SELECT id INTO v_peer_id
            FROM wireguard_peers
            WHERE interface_id = p_provider_interface_id
              AND health_status = 'healthy'
            ORDER BY RANDOM()
            LIMIT 1;

        ELSE -- 'manual' or unknown
            -- Return first healthy peer as fallback
            SELECT id INTO v_peer_id
            FROM wireguard_peers
            WHERE interface_id = p_provider_interface_id
              AND health_status = 'healthy'
            ORDER BY id
            LIMIT 1;
    END CASE;

    RETURN v_peer_id;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION get_best_provider_peer IS 'Returns the best provider peer ID based on routing policy';

-- 8. Grant permissions to privycs user
GRANT SELECT ON overlay_provider_peers TO privycs;
GRANT EXECUTE ON FUNCTION get_best_provider_peer(INTEGER, VARCHAR, VARCHAR) TO privycs;

COMMIT;
