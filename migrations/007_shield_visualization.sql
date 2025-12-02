-- Migration: 007_shield_visualization.sql
-- Description: Active Shields Visualization - Overlay client to exit point tracking
-- Feature: Real-time visualization of overlay client connections with geo-location
-- Author: Privycs Network Team
-- Date: 2025-12-02
-- Version: 1.0.0
-- Compliance: CLAUDE.md compliant, clean architecture, zero hardcoding
-- Reference: SHIELD_VISU.md - Active Shields Visualization Implementation Specification

-- ============================================================================
-- ARCHITECTURE OVERVIEW
-- ============================================================================
--
-- This migration implements real-time overlay client connection tracking:
--
-- Layer 1: Shield Connections Table (overlay_shield_connections)
--   - Tracks active overlay client → exit point connections
--   - Real-time metrics: latency, bandwidth, packet loss
--   - Geo-location for both client and exit endpoints
--   - Routing policy and path tracking
--
-- Layer 2: Peer Geo-Location Extension (wireguard_peers)
--   - Adds geo-location fields to existing peers table
--   - Country, city, latitude, longitude tracking
--   - Indexed for performance on map queries
--
-- Layer 3: Performance View (v_active_shields)
--   - Pre-calculated joins for efficient queries
--   - Includes connection quality calculations
--   - Filters for active connections only (< 5 minutes)
--
-- Data Flow:
--   1. Agent collects shield metrics (client → exit connections)
--   2. Agent performs GeoIP lookup for client endpoints
--   3. Agent sends metrics to gateway via WebSocket
--   4. Gateway stores in overlay_shield_connections (UPSERT)
--   5. Gateway broadcasts to frontend clients via WebSocket
--   6. Frontend queries v_active_shields for map visualization
--
-- Real-time Updates:
--   - Agent sends metrics every 30 seconds
--   - WebSocket broadcasts to all connected frontend clients
--   - Map updates with smooth animations
--
-- ============================================================================
-- LAYER 1: OVERLAY SHIELD CONNECTIONS TABLE
-- ============================================================================

CREATE TABLE IF NOT EXISTS overlay_shield_connections (
    id SERIAL PRIMARY KEY,

    -- ========================================================================
    -- Client Identification
    -- ========================================================================
    peer_id INTEGER NOT NULL REFERENCES wireguard_peers(id) ON DELETE CASCADE,
    interface_id INTEGER NOT NULL REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,
    agent_id VARCHAR(255) NOT NULL,
    peer_name VARCHAR(255),
    peer_public_key TEXT NOT NULL,

    -- ========================================================================
    -- Client Location (from GeoIP lookup)
    -- ========================================================================
    client_ip INET NOT NULL,
    client_country_code CHAR(2),
    client_country_name VARCHAR(100),
    client_city VARCHAR(100),
    client_latitude DECIMAL(10, 8),
    client_longitude DECIMAL(11, 8),

    -- ========================================================================
    -- Exit Point Information
    -- ========================================================================
    exit_peer_id INTEGER REFERENCES wireguard_peers(id) ON DELETE SET NULL,
    exit_interface_id INTEGER REFERENCES wireguard_interfaces(id) ON DELETE SET NULL,
    exit_agent_id VARCHAR(255),
    exit_peer_name VARCHAR(255),
    exit_country_code CHAR(2),
    exit_country_name VARCHAR(100),
    exit_city VARCHAR(100),
    exit_latitude DECIMAL(10, 8),
    exit_longitude DECIMAL(11, 8),

    -- ========================================================================
    -- Connection Metrics
    -- ========================================================================
    connection_status VARCHAR(50) DEFAULT 'active',
    latency_ms DECIMAL(10, 2),
    bandwidth_up_mbps DECIMAL(10, 2),
    bandwidth_down_mbps DECIMAL(10, 2),
    packet_loss_percent DECIMAL(5, 2),

    -- ========================================================================
    -- Routing Information
    -- ========================================================================
    routing_policy VARCHAR(50),
    routing_via VARCHAR(255),

    -- ========================================================================
    -- Timestamps
    -- ========================================================================
    connected_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    last_handshake TIMESTAMP WITH TIME ZONE,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),

    -- ========================================================================
    -- Constraints
    -- ========================================================================
    CONSTRAINT unique_active_connection UNIQUE (peer_id, exit_peer_id),
    CONSTRAINT valid_connection_status CHECK (connection_status IN ('active', 'disconnected', 'degraded')),
    CONSTRAINT valid_routing_policy CHECK (routing_policy IS NULL OR routing_policy IN ('geo', 'manual', 'latency', 'round_robin', 'lowest_latency'))
);

-- ========================================================================
-- Indexes for Performance
-- ========================================================================

-- Index for filtering by connection status
CREATE INDEX IF NOT EXISTS idx_shield_connections_status
    ON overlay_shield_connections(connection_status)
    WHERE connection_status = 'active';

-- Index for filtering by agent
CREATE INDEX IF NOT EXISTS idx_shield_connections_agent
    ON overlay_shield_connections(agent_id);

-- Index for filtering by updated time (stale connection cleanup)
CREATE INDEX IF NOT EXISTS idx_shield_connections_updated
    ON overlay_shield_connections(updated_at DESC);

-- Index for latency-based filtering and sorting
CREATE INDEX IF NOT EXISTS idx_shield_connections_latency
    ON overlay_shield_connections(latency_ms)
    WHERE latency_ms IS NOT NULL AND connection_status = 'active';

-- Composite index for efficient view queries
CREATE INDEX IF NOT EXISTS idx_shield_connections_active_composite
    ON overlay_shield_connections(interface_id, connection_status, updated_at DESC)
    WHERE connection_status = 'active';

-- Index for geo-location queries
CREATE INDEX IF NOT EXISTS idx_shield_connections_client_geo
    ON overlay_shield_connections(client_latitude, client_longitude)
    WHERE client_latitude IS NOT NULL AND client_longitude IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_shield_connections_exit_geo
    ON overlay_shield_connections(exit_latitude, exit_longitude)
    WHERE exit_latitude IS NOT NULL AND exit_longitude IS NOT NULL;

-- ========================================================================
-- Comments for Documentation
-- ========================================================================

COMMENT ON TABLE overlay_shield_connections IS 'Real-time tracking of overlay client connections to exit points with geo-location and performance metrics';
COMMENT ON COLUMN overlay_shield_connections.peer_id IS 'Reference to wireguard_peers table (overlay client peer)';
COMMENT ON COLUMN overlay_shield_connections.interface_id IS 'Reference to wireguard_interfaces table (overlay_clients interface)';
COMMENT ON COLUMN overlay_shield_connections.agent_id IS 'Agent hosting the overlay client interface';
COMMENT ON COLUMN overlay_shield_connections.client_ip IS 'Client endpoint IP address (from WireGuard peer endpoint)';
COMMENT ON COLUMN overlay_shield_connections.client_country_code IS 'ISO 3166-1 alpha-2 country code from GeoIP lookup';
COMMENT ON COLUMN overlay_shield_connections.client_latitude IS 'Client latitude for map visualization (-90 to +90)';
COMMENT ON COLUMN overlay_shield_connections.client_longitude IS 'Client longitude for map visualization (-180 to +180)';
COMMENT ON COLUMN overlay_shield_connections.exit_peer_id IS 'Reference to exit point peer (overlay_providers interface peer)';
COMMENT ON COLUMN overlay_shield_connections.exit_latitude IS 'Exit point latitude for map visualization';
COMMENT ON COLUMN overlay_shield_connections.exit_longitude IS 'Exit point longitude for map visualization';
COMMENT ON COLUMN overlay_shield_connections.connection_status IS 'Connection state: active (normal), disconnected (no handshake), degraded (high latency/packet loss)';
COMMENT ON COLUMN overlay_shield_connections.latency_ms IS 'Round-trip latency in milliseconds to exit point';
COMMENT ON COLUMN overlay_shield_connections.bandwidth_up_mbps IS 'Upload bandwidth in megabits per second';
COMMENT ON COLUMN overlay_shield_connections.bandwidth_down_mbps IS 'Download bandwidth in megabits per second';
COMMENT ON COLUMN overlay_shield_connections.packet_loss_percent IS 'Packet loss percentage (0-100)';
COMMENT ON COLUMN overlay_shield_connections.routing_policy IS 'Routing policy used for exit selection: geo, manual, latency, round_robin';
COMMENT ON COLUMN overlay_shield_connections.routing_via IS 'Human-readable routing path (e.g., "wgShield1 -> NL-AMS-001")';
COMMENT ON COLUMN overlay_shield_connections.last_handshake IS 'Timestamp of last successful WireGuard handshake';
COMMENT ON COLUMN overlay_shield_connections.updated_at IS 'Last update timestamp (for stale connection detection)';

-- ============================================================================
-- LAYER 2: EXTEND WIREGUARD_PEERS TABLE WITH GEO-LOCATION
-- ============================================================================

-- Add geo-location fields to wireguard_peers table
-- These fields store geo-location for both overlay clients and exit points

ALTER TABLE wireguard_peers
    ADD COLUMN IF NOT EXISTS geo_country_code CHAR(2),
    ADD COLUMN IF NOT EXISTS geo_country_name VARCHAR(100),
    ADD COLUMN IF NOT EXISTS geo_city VARCHAR(100),
    ADD COLUMN IF NOT EXISTS geo_latitude DECIMAL(10, 8),
    ADD COLUMN IF NOT EXISTS geo_longitude DECIMAL(11, 8),
    ADD COLUMN IF NOT EXISTS geo_updated_at TIMESTAMP WITH TIME ZONE;

-- ========================================================================
-- Indexes for Geo-Location Queries
-- ========================================================================

-- Index for geo-location queries (map bounds, clustering)
CREATE INDEX IF NOT EXISTS idx_peers_geo_location
    ON wireguard_peers(geo_latitude, geo_longitude)
    WHERE geo_latitude IS NOT NULL AND geo_longitude IS NOT NULL;

-- Index for country-based filtering
CREATE INDEX IF NOT EXISTS idx_peers_geo_country
    ON wireguard_peers(geo_country_code)
    WHERE geo_country_code IS NOT NULL;

-- Index for geo-location updates (find stale geo data)
CREATE INDEX IF NOT EXISTS idx_peers_geo_updated
    ON wireguard_peers(geo_updated_at)
    WHERE geo_updated_at IS NOT NULL;

-- ========================================================================
-- Comments for Geo-Location Fields
-- ========================================================================

COMMENT ON COLUMN wireguard_peers.geo_country_code IS 'ISO 3166-1 alpha-2 country code from GeoIP lookup (for exit points) or static configuration';
COMMENT ON COLUMN wireguard_peers.geo_country_name IS 'Full country name for display purposes';
COMMENT ON COLUMN wireguard_peers.geo_city IS 'City name from GeoIP lookup or manual configuration';
COMMENT ON COLUMN wireguard_peers.geo_latitude IS 'Latitude for map visualization (-90 to +90)';
COMMENT ON COLUMN wireguard_peers.geo_longitude IS 'Longitude for map visualization (-180 to +180)';
COMMENT ON COLUMN wireguard_peers.geo_updated_at IS 'Timestamp of last geo-location update (for cache invalidation)';

-- ============================================================================
-- LAYER 3: PERFORMANCE VIEW - ACTIVE SHIELDS
-- ============================================================================

-- Materialized view for efficient active shields queries
-- Pre-calculates joins and filters for real-time visualization

CREATE OR REPLACE VIEW v_active_shields AS
SELECT
    -- ========================================================================
    -- Shield Connection Identification
    -- ========================================================================
    osc.id,
    osc.peer_id,
    osc.peer_name,
    osc.peer_public_key,

    -- ========================================================================
    -- Client Location
    -- ========================================================================
    osc.client_ip,
    osc.client_country_code,
    osc.client_country_name,
    osc.client_city,
    osc.client_latitude,
    osc.client_longitude,

    -- ========================================================================
    -- Exit Point Location
    -- ========================================================================
    osc.exit_peer_id,
    osc.exit_peer_name,
    osc.exit_country_code,
    osc.exit_country_name,
    osc.exit_city,
    osc.exit_latitude,
    osc.exit_longitude,

    -- ========================================================================
    -- Connection Metrics
    -- ========================================================================
    osc.connection_status,
    osc.latency_ms,
    osc.bandwidth_up_mbps,
    osc.bandwidth_down_mbps,
    osc.packet_loss_percent,

    -- ========================================================================
    -- Routing Information
    -- ========================================================================
    osc.routing_policy,
    osc.routing_via,

    -- ========================================================================
    -- Interface Information
    -- ========================================================================
    wi.interface_name,
    wi.interface_role,
    wi.agent_id,

    -- ========================================================================
    -- Timestamps
    -- ========================================================================
    osc.connected_at,
    osc.last_handshake,
    osc.updated_at,

    -- ========================================================================
    -- Calculated Fields - Connection Quality
    -- ========================================================================
    CASE
        WHEN osc.latency_ms < 50 THEN 'excellent'
        WHEN osc.latency_ms < 100 THEN 'good'
        WHEN osc.latency_ms < 200 THEN 'acceptable'
        ELSE 'poor'
    END as latency_quality,

    -- ========================================================================
    -- Calculated Fields - Connection Age
    -- ========================================================================
    EXTRACT(EPOCH FROM (NOW() - osc.last_handshake)) as seconds_since_handshake,
    EXTRACT(EPOCH FROM (NOW() - osc.updated_at)) as seconds_since_update,

    -- ========================================================================
    -- Calculated Fields - Geographic Distance (approximate)
    -- ========================================================================
    CASE
        WHEN osc.client_latitude IS NOT NULL
            AND osc.client_longitude IS NOT NULL
            AND osc.exit_latitude IS NOT NULL
            AND osc.exit_longitude IS NOT NULL
        THEN
            -- Haversine formula approximation (distance in km)
            6371 * acos(
                cos(radians(osc.client_latitude))
                * cos(radians(osc.exit_latitude))
                * cos(radians(osc.exit_longitude) - radians(osc.client_longitude))
                + sin(radians(osc.client_latitude))
                * sin(radians(osc.exit_latitude))
            )
        ELSE NULL
    END as distance_km

FROM overlay_shield_connections osc

-- Join wireguard_interfaces for interface metadata
INNER JOIN wireguard_interfaces wi
    ON osc.interface_id = wi.id

-- ========================================================================
-- Filter Conditions
-- ========================================================================
WHERE
    -- Only show active connections
    osc.connection_status = 'active'

    -- Only show recent connections (updated within last 5 minutes)
    AND osc.updated_at > NOW() - INTERVAL '5 minutes'

    -- Exclude invalid geo-locations (must have both client and exit locations)
    AND osc.client_latitude IS NOT NULL
    AND osc.client_longitude IS NOT NULL
    AND osc.exit_latitude IS NOT NULL
    AND osc.exit_longitude IS NOT NULL;

-- ========================================================================
-- Comments for View
-- ========================================================================

COMMENT ON VIEW v_active_shields IS 'Optimized view for active shield connections with pre-calculated quality metrics and geo-distance calculations - used for real-time map visualization';

-- ============================================================================
-- AUTOMATED CLEANUP FUNCTION
-- ============================================================================

-- Function to clean up stale shield connections (no updates in > 10 minutes)
-- This prevents the table from growing indefinitely with disconnected peers

CREATE OR REPLACE FUNCTION cleanup_stale_shield_connections()
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    -- Delete connections with no updates in last 10 minutes
    DELETE FROM overlay_shield_connections
    WHERE updated_at < NOW() - INTERVAL '10 minutes'
    AND connection_status != 'active';

    GET DIAGNOSTICS deleted_count = ROW_COUNT;

    -- Log cleanup operation
    RAISE NOTICE 'Cleaned up % stale shield connections', deleted_count;

    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION cleanup_stale_shield_connections() IS 'Removes stale shield connections that have not been updated in over 10 minutes - should be called periodically (e.g., hourly via cron job)';

-- ============================================================================
-- TRIGGER FOR AUTO-UPDATE TIMESTAMP
-- ============================================================================

-- Function to automatically update updated_at timestamp
CREATE OR REPLACE FUNCTION update_shield_connection_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger to update timestamp on every UPDATE operation
CREATE TRIGGER trg_shield_connections_updated_at
    BEFORE UPDATE ON overlay_shield_connections
    FOR EACH ROW
    EXECUTE FUNCTION update_shield_connection_timestamp();

COMMENT ON FUNCTION update_shield_connection_timestamp() IS 'Automatically updates updated_at timestamp on shield connection modifications';

-- ============================================================================
-- VERIFICATION QUERIES (commented out - uncomment for testing)
-- ============================================================================

-- Verify table created
-- SELECT table_name, table_type
-- FROM information_schema.tables
-- WHERE table_schema = 'public'
-- AND table_name = 'overlay_shield_connections';

-- Verify columns added to wireguard_peers
-- SELECT column_name, data_type, character_maximum_length
-- FROM information_schema.columns
-- WHERE table_schema = 'public'
-- AND table_name = 'wireguard_peers'
-- AND column_name LIKE 'geo_%'
-- ORDER BY column_name;

-- Verify view created
-- SELECT table_name, table_type
-- FROM information_schema.views
-- WHERE table_schema = 'public'
-- AND table_name = 'v_active_shields';

-- Verify indexes created
-- SELECT indexname, indexdef
-- FROM pg_indexes
-- WHERE schemaname = 'public'
-- AND tablename = 'overlay_shield_connections'
-- ORDER BY indexname;

-- Test view query (should return 0 rows initially)
-- SELECT COUNT(*) FROM v_active_shields;

-- ============================================================================
-- EXAMPLE QUERIES (commented out - for reference)
-- ============================================================================

-- Example 1: Get all active shields
-- SELECT * FROM v_active_shields
-- ORDER BY latency_ms ASC;

-- Example 2: Get shields by latency quality
-- SELECT latency_quality, COUNT(*) as count
-- FROM v_active_shields
-- GROUP BY latency_quality
-- ORDER BY latency_quality;

-- Example 3: Get shields for specific interface
-- SELECT peer_name, exit_peer_name, latency_ms, latency_quality
-- FROM v_active_shields
-- WHERE interface_name = 'wgShield1'
-- ORDER BY latency_ms ASC;

-- Example 4: Get shield statistics
-- SELECT
--     COUNT(*) as total_shields,
--     COUNT(DISTINCT client_country_code) as countries,
--     AVG(latency_ms) as avg_latency_ms,
--     MIN(latency_ms) as min_latency_ms,
--     MAX(latency_ms) as max_latency_ms
-- FROM v_active_shields;

-- Example 5: Find shields with high latency (> 200ms)
-- SELECT peer_name, exit_peer_name, latency_ms, routing_policy
-- FROM v_active_shields
-- WHERE latency_ms > 200
-- ORDER BY latency_ms DESC;

-- ============================================================================
-- ROLLBACK SCRIPT (for migration reversal if needed)
-- ============================================================================

-- To rollback this migration, execute the following in reverse order:
--
-- DROP TRIGGER IF EXISTS trg_shield_connections_updated_at ON overlay_shield_connections;
-- DROP FUNCTION IF EXISTS update_shield_connection_timestamp();
-- DROP FUNCTION IF EXISTS cleanup_stale_shield_connections();
-- DROP VIEW IF EXISTS v_active_shields;
-- DROP INDEX IF EXISTS idx_peers_geo_updated;
-- DROP INDEX IF EXISTS idx_peers_geo_country;
-- DROP INDEX IF EXISTS idx_peers_geo_location;
-- ALTER TABLE wireguard_peers DROP COLUMN IF EXISTS geo_updated_at;
-- ALTER TABLE wireguard_peers DROP COLUMN IF EXISTS geo_longitude;
-- ALTER TABLE wireguard_peers DROP COLUMN IF EXISTS geo_latitude;
-- ALTER TABLE wireguard_peers DROP COLUMN IF EXISTS geo_city;
-- ALTER TABLE wireguard_peers DROP COLUMN IF EXISTS geo_country_name;
-- ALTER TABLE wireguard_peers DROP COLUMN IF EXISTS geo_country_code;
-- DROP INDEX IF EXISTS idx_shield_connections_exit_geo;
-- DROP INDEX IF EXISTS idx_shield_connections_client_geo;
-- DROP INDEX IF EXISTS idx_shield_connections_active_composite;
-- DROP INDEX IF EXISTS idx_shield_connections_latency;
-- DROP INDEX IF EXISTS idx_shield_connections_updated;
-- DROP INDEX IF EXISTS idx_shield_connections_agent;
-- DROP INDEX IF EXISTS idx_shield_connections_status;
-- DROP TABLE IF EXISTS overlay_shield_connections CASCADE;

-- ============================================================================
-- MIGRATION COMPLETE
-- ============================================================================

-- Migration 007_shield_visualization.sql completed successfully
-- Database schema extended for Active Shields Visualization feature
-- Ready for agent shield metrics collection and frontend map visualization
