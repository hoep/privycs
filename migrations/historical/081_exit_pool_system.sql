-- Migration: 081_exit_pool_system.sql
-- Description: Creates exit pool tables for logical grouping of VPN exit points
-- Date: 2026-01-19

-- ============================================================================
-- EXIT POOLS TABLE
-- Represents logical groupings of exit points (regional, custom, provider-based)
-- ============================================================================

CREATE TABLE IF NOT EXISTS exit_pools (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Pool Identification
    pool_name VARCHAR(64) NOT NULL,
    description TEXT,

    -- Pool Configuration
    pool_type VARCHAR(20) NOT NULL DEFAULT 'custom',
    routing_strategy VARCHAR(20) NOT NULL DEFAULT 'lowest_latency',

    -- Regional Configuration (for regional pools)
    region_codes TEXT[] DEFAULT '{}',

    -- Provider Configuration (for provider pools)
    provider_interface_id INTEGER,
    provider_interface_type VARCHAR(20),

    -- Routing Settings
    max_latency_ms INTEGER DEFAULT 0,
    health_check_interval INTEGER DEFAULT 60,
    enable_auto_failover BOOLEAN DEFAULT TRUE,
    failover_threshold_ms INTEGER DEFAULT 500,

    -- Load Balancing
    enable_load_balancing BOOLEAN DEFAULT FALSE,
    max_concurrent_exits INTEGER DEFAULT 0,

    -- Status
    enabled BOOLEAN DEFAULT TRUE,
    member_count INTEGER DEFAULT 0,

    -- Statistics (cached/aggregated)
    total_traffic_bytes BIGINT DEFAULT 0,
    average_latency_ms INTEGER,
    healthy_exit_count INTEGER DEFAULT 0,
    degraded_exit_count INTEGER DEFAULT 0,
    offline_exit_count INTEGER DEFAULT 0,
    last_health_check_time TIMESTAMPTZ,

    -- Timestamps
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    -- Constraints
    CONSTRAINT exit_pools_pool_type_check
        CHECK (pool_type IN ('regional', 'custom', 'provider', 'global')),
    CONSTRAINT exit_pools_routing_strategy_check
        CHECK (routing_strategy IN ('lowest_latency', 'round_robin', 'weighted', 'random', 'failover', 'manual')),
    CONSTRAINT exit_pools_provider_interface_type_check
        CHECK (provider_interface_type IS NULL OR provider_interface_type IN ('wireguard', 'openvpn')),
    CONSTRAINT exit_pools_health_check_interval_check
        CHECK (health_check_interval >= 10),
    CONSTRAINT exit_pools_unique_name
        UNIQUE (pool_name)
);

-- Index for efficient queries
CREATE INDEX IF NOT EXISTS idx_exit_pools_pool_type ON exit_pools(pool_type);
CREATE INDEX IF NOT EXISTS idx_exit_pools_enabled ON exit_pools(enabled);
CREATE INDEX IF NOT EXISTS idx_exit_pools_provider_interface ON exit_pools(provider_interface_id, provider_interface_type);
CREATE INDEX IF NOT EXISTS idx_exit_pools_region_codes ON exit_pools USING GIN(region_codes);

-- ============================================================================
-- EXIT POOL MEMBERS TABLE
-- Junction table linking exit points to pools (supports cross-protocol)
-- ============================================================================

CREATE TABLE IF NOT EXISTS exit_pool_members (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Pool Reference
    pool_id UUID NOT NULL REFERENCES exit_pools(id) ON DELETE CASCADE,

    -- Exit Reference (polymorphic)
    exit_id INTEGER NOT NULL,
    exit_vpn_type VARCHAR(20) NOT NULL,

    -- Provider Reference
    provider_interface_id INTEGER NOT NULL,
    provider_interface_type VARCHAR(20) NOT NULL,

    -- Exit Metadata (cached from source)
    exit_name VARCHAR(100),
    country_code CHAR(2),
    city VARCHAR(100),
    endpoint VARCHAR(255),
    latency_ms INTEGER,
    health_status VARCHAR(20) DEFAULT 'unknown',
    last_handshake TIMESTAMPTZ,
    transfer_rx_bytes BIGINT DEFAULT 0,
    transfer_tx_bytes BIGINT DEFAULT 0,

    -- Routing Configuration
    weight INTEGER DEFAULT 100,
    priority INTEGER DEFAULT 1,
    enabled BOOLEAN DEFAULT TRUE,

    -- Statistics
    selection_count BIGINT DEFAULT 0,
    last_selected_at TIMESTAMPTZ,
    total_traffic_bytes BIGINT DEFAULT 0,
    failure_count INTEGER DEFAULT 0,
    last_failure_at TIMESTAMPTZ,

    -- Timestamps
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    -- Constraints
    CONSTRAINT exit_pool_members_exit_vpn_type_check
        CHECK (exit_vpn_type IN ('wireguard', 'openvpn')),
    CONSTRAINT exit_pool_members_provider_interface_type_check
        CHECK (provider_interface_type IN ('wireguard', 'openvpn')),
    CONSTRAINT exit_pool_members_health_status_check
        CHECK (health_status IN ('healthy', 'degraded', 'unhealthy', 'offline', 'unknown')),
    CONSTRAINT exit_pool_members_weight_check
        CHECK (weight >= 1 AND weight <= 100),
    CONSTRAINT exit_pool_members_priority_check
        CHECK (priority >= 1),
    -- Ensure unique exit per pool
    CONSTRAINT exit_pool_members_unique_exit
        UNIQUE (pool_id, exit_id, exit_vpn_type)
);

-- Indexes for efficient queries
CREATE INDEX IF NOT EXISTS idx_exit_pool_members_pool_id ON exit_pool_members(pool_id);
CREATE INDEX IF NOT EXISTS idx_exit_pool_members_exit ON exit_pool_members(exit_id, exit_vpn_type);
CREATE INDEX IF NOT EXISTS idx_exit_pool_members_provider ON exit_pool_members(provider_interface_id, provider_interface_type);
CREATE INDEX IF NOT EXISTS idx_exit_pool_members_enabled ON exit_pool_members(enabled);
CREATE INDEX IF NOT EXISTS idx_exit_pool_members_health ON exit_pool_members(health_status);
CREATE INDEX IF NOT EXISTS idx_exit_pool_members_country ON exit_pool_members(country_code);
CREATE INDEX IF NOT EXISTS idx_exit_pool_members_latency ON exit_pool_members(latency_ms) WHERE latency_ms IS NOT NULL;

-- ============================================================================
-- INTERFACE POOL ASSIGNMENTS TABLE
-- Links overlay_clients interfaces to their assigned exit pools
-- ============================================================================

CREATE TABLE IF NOT EXISTS interface_pool_assignments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Interface Reference (overlay_clients)
    interface_id INTEGER NOT NULL,
    interface_vpn_type VARCHAR(20) NOT NULL,

    -- Pool Reference
    pool_id UUID NOT NULL REFERENCES exit_pools(id) ON DELETE CASCADE,

    -- Routing Configuration
    priority INTEGER DEFAULT 1,
    weight INTEGER DEFAULT 100,
    traffic_percent DECIMAL(5,2) DEFAULT 100.00,
    enabled BOOLEAN DEFAULT TRUE,

    -- Traffic Matching (optional policy-based routing)
    match_source_nets TEXT[] DEFAULT '{}',
    match_dest_nets TEXT[] DEFAULT '{}',
    match_protocols TEXT[] DEFAULT '{}',
    match_description TEXT,

    -- Statistics
    total_traffic_bytes BIGINT DEFAULT 0,
    selection_count BIGINT DEFAULT 0,
    last_used_at TIMESTAMPTZ,

    -- Timestamps
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    -- Constraints
    CONSTRAINT interface_pool_assignments_interface_vpn_type_check
        CHECK (interface_vpn_type IN ('wireguard', 'openvpn')),
    CONSTRAINT interface_pool_assignments_weight_check
        CHECK (weight >= 1 AND weight <= 100),
    CONSTRAINT interface_pool_assignments_priority_check
        CHECK (priority >= 1),
    CONSTRAINT interface_pool_assignments_traffic_percent_check
        CHECK (traffic_percent >= 0 AND traffic_percent <= 100),
    -- Ensure unique assignment per interface-pool combination
    CONSTRAINT interface_pool_assignments_unique
        UNIQUE (interface_id, interface_vpn_type, pool_id)
);

-- Indexes for efficient queries
CREATE INDEX IF NOT EXISTS idx_interface_pool_assignments_interface
    ON interface_pool_assignments(interface_id, interface_vpn_type);
CREATE INDEX IF NOT EXISTS idx_interface_pool_assignments_pool
    ON interface_pool_assignments(pool_id);
CREATE INDEX IF NOT EXISTS idx_interface_pool_assignments_enabled
    ON interface_pool_assignments(enabled);
CREATE INDEX IF NOT EXISTS idx_interface_pool_assignments_priority
    ON interface_pool_assignments(priority);

-- ============================================================================
-- TRIGGER FUNCTIONS
-- ============================================================================

-- Update updated_at timestamp
CREATE OR REPLACE FUNCTION update_exit_pool_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create triggers for all tables
DROP TRIGGER IF EXISTS trigger_exit_pools_updated_at ON exit_pools;
CREATE TRIGGER trigger_exit_pools_updated_at
    BEFORE UPDATE ON exit_pools
    FOR EACH ROW
    EXECUTE FUNCTION update_exit_pool_updated_at();

DROP TRIGGER IF EXISTS trigger_exit_pool_members_updated_at ON exit_pool_members;
CREATE TRIGGER trigger_exit_pool_members_updated_at
    BEFORE UPDATE ON exit_pool_members
    FOR EACH ROW
    EXECUTE FUNCTION update_exit_pool_updated_at();

DROP TRIGGER IF EXISTS trigger_interface_pool_assignments_updated_at ON interface_pool_assignments;
CREATE TRIGGER trigger_interface_pool_assignments_updated_at
    BEFORE UPDATE ON interface_pool_assignments
    FOR EACH ROW
    EXECUTE FUNCTION update_exit_pool_updated_at();

-- Function to update pool member count
CREATE OR REPLACE FUNCTION update_exit_pool_member_count()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        UPDATE exit_pools
        SET member_count = (
            SELECT COUNT(*) FROM exit_pool_members WHERE pool_id = NEW.pool_id
        ),
        updated_at = NOW()
        WHERE id = NEW.pool_id;
        RETURN NEW;
    ELSIF TG_OP = 'DELETE' THEN
        UPDATE exit_pools
        SET member_count = (
            SELECT COUNT(*) FROM exit_pool_members WHERE pool_id = OLD.pool_id
        ),
        updated_at = NOW()
        WHERE id = OLD.pool_id;
        RETURN OLD;
    END IF;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trigger_exit_pool_member_count ON exit_pool_members;
CREATE TRIGGER trigger_exit_pool_member_count
    AFTER INSERT OR DELETE ON exit_pool_members
    FOR EACH ROW
    EXECUTE FUNCTION update_exit_pool_member_count();

-- ============================================================================
-- VIEWS
-- ============================================================================

-- View: Pool summary with aggregated statistics
CREATE OR REPLACE VIEW v_exit_pool_summary AS
SELECT
    ep.id,
    ep.pool_name,
    ep.description,
    ep.pool_type,
    ep.routing_strategy,
    ep.region_codes,
    ep.enabled,
    ep.member_count,
    ep.healthy_exit_count,
    ep.degraded_exit_count,
    ep.offline_exit_count,
    ep.average_latency_ms,
    ep.total_traffic_bytes,
    ep.last_health_check_time,
    ep.created_at,
    ep.updated_at,
    -- Calculated fields
    CASE
        WHEN ep.member_count > 0
        THEN ROUND((ep.healthy_exit_count::DECIMAL / ep.member_count) * 100, 1)
        ELSE 0
    END AS health_percentage,
    COALESCE(
        (SELECT COUNT(*) FROM interface_pool_assignments ipa WHERE ipa.pool_id = ep.id AND ipa.enabled = TRUE),
        0
    ) AS assigned_interface_count
FROM exit_pools ep;

-- View: Pool members with full details
CREATE OR REPLACE VIEW v_exit_pool_members_detail AS
SELECT
    epm.id,
    epm.pool_id,
    ep.pool_name,
    epm.exit_id,
    epm.exit_vpn_type,
    epm.provider_interface_id,
    epm.provider_interface_type,
    epm.exit_name,
    epm.country_code,
    epm.city,
    epm.endpoint,
    epm.latency_ms,
    epm.health_status,
    epm.last_handshake,
    epm.transfer_rx_bytes,
    epm.transfer_tx_bytes,
    epm.weight,
    epm.priority,
    epm.enabled,
    epm.selection_count,
    epm.failure_count,
    epm.created_at,
    -- Calculated fields
    (epm.transfer_rx_bytes + epm.transfer_tx_bytes) AS total_transfer_bytes,
    CASE WHEN epm.exit_vpn_type != epm.provider_interface_type THEN TRUE ELSE FALSE END AS is_cross_protocol
FROM exit_pool_members epm
JOIN exit_pools ep ON ep.id = epm.pool_id;

-- View: Interface assignments with pool details
CREATE OR REPLACE VIEW v_interface_pool_assignments_detail AS
SELECT
    ipa.id,
    ipa.interface_id,
    ipa.interface_vpn_type,
    ipa.pool_id,
    ep.pool_name,
    ep.pool_type,
    ep.routing_strategy,
    ep.member_count,
    ep.healthy_exit_count,
    ipa.priority,
    ipa.weight,
    ipa.traffic_percent,
    ipa.enabled,
    ipa.match_source_nets,
    ipa.match_dest_nets,
    ipa.match_protocols,
    ipa.match_description,
    ipa.total_traffic_bytes,
    ipa.selection_count,
    ipa.last_used_at,
    ipa.created_at,
    -- Has match rules
    CASE
        WHEN array_length(ipa.match_source_nets, 1) > 0
            OR array_length(ipa.match_dest_nets, 1) > 0
            OR array_length(ipa.match_protocols, 1) > 0
        THEN TRUE
        ELSE FALSE
    END AS has_match_rules
FROM interface_pool_assignments ipa
JOIN exit_pools ep ON ep.id = ipa.pool_id;

-- ============================================================================
-- SEED DEFAULT REGIONAL POOLS
-- ============================================================================

-- Insert default regional pools (can be customized)
INSERT INTO exit_pools (pool_name, description, pool_type, routing_strategy, region_codes, enabled)
VALUES
    ('EU Pool', 'European Union exit points', 'regional', 'lowest_latency',
     ARRAY['DE', 'NL', 'FR', 'AT', 'CH', 'BE', 'SE', 'FI', 'NO', 'DK', 'PL', 'CZ', 'IT', 'ES', 'PT', 'IE', 'LU'], TRUE),
    ('US Pool', 'United States exit points', 'regional', 'lowest_latency',
     ARRAY['US'], TRUE),
    ('Asia Pool', 'Asia-Pacific exit points', 'regional', 'lowest_latency',
     ARRAY['JP', 'SG', 'HK', 'KR', 'AU', 'NZ', 'TW', 'IN', 'TH', 'MY', 'ID', 'PH', 'VN'], TRUE),
    ('Global Pool', 'All available exit points worldwide', 'global', 'lowest_latency',
     ARRAY[]::TEXT[], TRUE)
ON CONFLICT (pool_name) DO NOTHING;

-- ============================================================================
-- COMMENTS
-- ============================================================================

COMMENT ON TABLE exit_pools IS 'Logical groupings of VPN exit points for routing purposes';
COMMENT ON TABLE exit_pool_members IS 'Junction table linking exit points to pools (cross-protocol)';
COMMENT ON TABLE interface_pool_assignments IS 'Links overlay_clients interfaces to exit pools';

COMMENT ON COLUMN exit_pools.pool_type IS 'regional=by country, custom=manual, provider=single provider, global=all exits';
COMMENT ON COLUMN exit_pools.routing_strategy IS 'How exits are selected: lowest_latency, round_robin, weighted, random, failover, manual';
COMMENT ON COLUMN exit_pool_members.exit_vpn_type IS 'Protocol of the exit point: wireguard or openvpn';
COMMENT ON COLUMN exit_pool_members.provider_interface_type IS 'Protocol of the provider interface: wireguard or openvpn';
COMMENT ON COLUMN interface_pool_assignments.match_source_nets IS 'Source CIDRs to match for policy-based routing';
