-- Migration 023: Fix Inconsistent Aggregation Table Schemas
-- Purpose: Make all aggregation tables (1min, 5min, hourly) consistent with each other
-- Created: 2025-10-30
--
-- PROBLEM: Previous migrations created inconsistent schemas across aggregation levels
--          which makes frontend visualization and aggregation functions impossible
--
-- SOLUTION: Standardize ALL aggregation tables to match source table schemas
--
-- Changes:
-- 1. wireguard_metrics_hourly: server_id → agent_id, add allowed_ips, rename metrics
-- 2. network_metrics_5min/hourly: time_bucket → time (consistent with 1min)
-- 3. system_metrics_5min/hourly: time_bucket → time (consistent with 1min)

BEGIN;

-- ============================================================================
-- STEP 1: Fix wireguard_metrics_hourly Schema Inconsistencies
-- ============================================================================

-- ISSUE: wireguard_metrics_hourly uses server_id instead of agent_id
--        and has different column names (rx_bytes_sum vs bytes_received_avg)
--        and lacks allowed_ips array column

-- Drop existing wireguard_metrics_hourly (will be recreated with correct schema)
DROP TABLE IF EXISTS wireguard_metrics_hourly CASCADE;

-- Recreate wireguard_metrics_hourly with CONSISTENT schema matching 1min/5min
CREATE TABLE wireguard_metrics_hourly (
    time TIMESTAMPTZ NOT NULL,
    agent_id TEXT NOT NULL,                      -- FIXED: was server_id
    interface_name TEXT NOT NULL,
    peer_public_key TEXT NOT NULL,

    -- Traffic Metrics (FIXED: now consistent with 1min/5min)
    bytes_received_avg DOUBLE PRECISION,         -- FIXED: was rx_bytes_sum
    bytes_sent_avg DOUBLE PRECISION,             -- FIXED: was tx_bytes_sum
    packets_received_avg DOUBLE PRECISION,       -- ADDED: missing in old hourly
    packets_sent_avg DOUBLE PRECISION,           -- ADDED: missing in old hourly

    -- Connection Metrics
    last_handshake_time TIMESTAMPTZ,            -- FIXED: was latest_handshake_avg
    endpoint TEXT,                              -- FIXED: was split into endpoint_ip/endpoint_port
    allowed_ips TEXT[],                         -- ADDED: was missing in old hourly
    persistent_keepalive_interval INT,          -- FIXED: was persistent_keepalive_avg

    -- Sample count for statistical accuracy
    row_count BIGINT,

    PRIMARY KEY (time, agent_id, interface_name, peer_public_key)
);

CREATE INDEX idx_wireguard_metrics_hourly_time
    ON wireguard_metrics_hourly (time DESC);
CREATE INDEX idx_wireguard_metrics_hourly_agent
    ON wireguard_metrics_hourly (agent_id, time DESC);
CREATE INDEX idx_wireguard_metrics_hourly_peer
    ON wireguard_metrics_hourly (peer_public_key, time DESC);

COMMENT ON TABLE wireguard_metrics_hourly IS
    'WireGuard metrics aggregated to hourly intervals - SCHEMA FIXED to match 1min/5min';

-- ============================================================================
-- STEP 2: Fix network_metrics Schema Inconsistencies
-- ============================================================================

-- ISSUE: network_metrics_5min and network_metrics_hourly use time_bucket instead of time
--        which makes them inconsistent with network_metrics_1min

-- Fix network_metrics_5min: time_bucket → time
ALTER TABLE network_metrics_5min
    RENAME COLUMN time_bucket TO time;

-- Fix network_metrics_hourly: time_bucket → time
ALTER TABLE network_metrics_hourly
    RENAME COLUMN time_bucket TO time;

COMMENT ON TABLE network_metrics_5min IS
    'Network metrics aggregated to 5-minute intervals - COLUMN RENAMED: time_bucket → time';

COMMENT ON TABLE network_metrics_hourly IS
    'Network metrics aggregated to hourly intervals - COLUMN RENAMED: time_bucket → time';

-- ============================================================================
-- STEP 3: Fix system_metrics Schema Inconsistencies
-- ============================================================================

-- ISSUE: system_metrics_5min and system_metrics_hourly use time_bucket instead of time
--        which makes them inconsistent with system_metrics_1min

-- Fix system_metrics_5min: time_bucket → time
ALTER TABLE system_metrics_5min
    RENAME COLUMN time_bucket TO time;

-- Fix system_metrics_hourly: time_bucket → time
ALTER TABLE system_metrics_hourly
    RENAME COLUMN time_bucket TO time;

COMMENT ON TABLE system_metrics_5min IS
    'System metrics aggregated to 5-minute intervals - COLUMN RENAMED: time_bucket → time';

COMMENT ON TABLE system_metrics_hourly IS
    'System metrics aggregated to hourly intervals - COLUMN RENAMED: time_bucket → time';

-- ============================================================================
-- STEP 4: Fix peer_traffic_metrics Schema Inconsistencies
-- ============================================================================

-- ISSUE: peer_traffic_metrics uses time_bucket in ALL aggregation tables
--        but should use consistent naming with other metrics tables

-- Fix peer_traffic_metrics_1min: time_bucket → time
ALTER TABLE peer_traffic_metrics_1min
    RENAME COLUMN time_bucket TO time;

-- Fix peer_traffic_metrics_5min: time_bucket → time
ALTER TABLE peer_traffic_metrics_5min
    RENAME COLUMN time_bucket TO time;

-- Fix peer_traffic_metrics_hourly: time_bucket → time
ALTER TABLE peer_traffic_metrics_hourly
    RENAME COLUMN time_bucket TO time;

COMMENT ON TABLE peer_traffic_metrics_1min IS
    'Peer traffic metrics aggregated to 1-minute intervals - COLUMN RENAMED: time_bucket → time';

COMMENT ON TABLE peer_traffic_metrics_5min IS
    'Peer traffic metrics aggregated to 5-minute intervals - COLUMN RENAMED: time_bucket → time';

COMMENT ON TABLE peer_traffic_metrics_hourly IS
    'Peer traffic metrics aggregated to hourly intervals - COLUMN RENAMED: time_bucket → time';

-- ============================================================================
-- STEP 5: Fix wireguard_metrics_1min and wireguard_metrics_5min
-- ============================================================================

-- ISSUE: wireguard_metrics_1min and wireguard_metrics_5min from Migration 015
--        use different schema than Migration 017 tables

-- Drop and recreate wireguard_metrics_5min from Migration 015 (if exists)
DROP TABLE IF EXISTS wireguard_metrics_5min CASCADE;

-- Recreate with CONSISTENT schema matching 1min from Migration 017
CREATE TABLE wireguard_metrics_5min (
    time TIMESTAMPTZ NOT NULL,
    agent_id TEXT NOT NULL,
    interface_name TEXT NOT NULL,
    peer_public_key TEXT NOT NULL,
    bytes_received_avg DOUBLE PRECISION,
    bytes_sent_avg DOUBLE PRECISION,
    packets_received_avg DOUBLE PRECISION,
    packets_sent_avg DOUBLE PRECISION,
    last_handshake_time TIMESTAMPTZ,
    endpoint TEXT,
    allowed_ips TEXT[],
    persistent_keepalive_interval INT,
    row_count BIGINT,
    PRIMARY KEY (time, agent_id, interface_name, peer_public_key)
);

CREATE INDEX idx_wireguard_metrics_5min_time
    ON wireguard_metrics_5min (time DESC);
CREATE INDEX idx_wireguard_metrics_5min_agent
    ON wireguard_metrics_5min (agent_id, time DESC);
CREATE INDEX idx_wireguard_metrics_5min_peer
    ON wireguard_metrics_5min (peer_public_key, time DESC);

COMMENT ON TABLE wireguard_metrics_5min IS
    'WireGuard metrics aggregated to 5-minute intervals - SCHEMA FIXED to match 1min';

-- ============================================================================
-- STEP 6: Drop old Migration 015 wireguard_metrics_1min if exists
-- ============================================================================

-- Check if old wireguard_metrics_1min from Migration 015 exists (with time_bucket column)
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'wireguard_metrics_1min'
        AND column_name = 'time_bucket'
    ) THEN
        -- Old schema exists, drop and recreate
        DROP TABLE IF EXISTS wireguard_metrics_1min CASCADE;

        CREATE TABLE wireguard_metrics_1min (
            time TIMESTAMPTZ NOT NULL,
            agent_id TEXT NOT NULL,
            interface_name TEXT NOT NULL,
            peer_public_key TEXT NOT NULL,
            bytes_received_avg DOUBLE PRECISION,
            bytes_sent_avg DOUBLE PRECISION,
            packets_received_avg DOUBLE PRECISION,
            packets_sent_avg DOUBLE PRECISION,
            last_handshake_time TIMESTAMPTZ,
            endpoint TEXT,
            allowed_ips TEXT[],
            persistent_keepalive_interval INT,
            row_count BIGINT,
            PRIMARY KEY (time, agent_id, interface_name, peer_public_key)
        );

        CREATE INDEX idx_wireguard_metrics_1min_time
            ON wireguard_metrics_1min (time DESC);
        CREATE INDEX idx_wireguard_metrics_1min_agent
            ON wireguard_metrics_1min (agent_id, time DESC);
        CREATE INDEX idx_wireguard_metrics_1min_peer
            ON wireguard_metrics_1min (peer_public_key, time DESC);

        RAISE NOTICE 'Recreated wireguard_metrics_1min with consistent schema';
    END IF;
END $$;

COMMIT;

-- ============================================================================
-- VERIFICATION QUERIES
-- ============================================================================

-- Verify all wireguard_metrics tables have consistent schemas
SELECT
    'wireguard_metrics_1min' AS table_name,
    column_name,
    data_type
FROM information_schema.columns
WHERE table_name = 'wireguard_metrics_1min'
ORDER BY ordinal_position

UNION ALL

SELECT
    'wireguard_metrics_5min' AS table_name,
    column_name,
    data_type
FROM information_schema.columns
WHERE table_name = 'wireguard_metrics_5min'
ORDER BY ordinal_position

UNION ALL

SELECT
    'wireguard_metrics_hourly' AS table_name,
    column_name,
    data_type
FROM information_schema.columns
WHERE table_name = 'wireguard_metrics_hourly'
ORDER BY ordinal_position;

-- Verify all network_metrics tables have consistent time column
SELECT
    table_name,
    column_name,
    data_type
FROM information_schema.columns
WHERE table_name IN ('network_metrics_1min', 'network_metrics_5min', 'network_metrics_hourly')
  AND column_name = 'time'
ORDER BY table_name;

-- Verify all system_metrics tables have consistent time column
SELECT
    table_name,
    column_name,
    data_type
FROM information_schema.columns
WHERE table_name IN ('system_metrics_1min', 'system_metrics_5min', 'system_metrics_hourly')
  AND column_name = 'time'
ORDER BY table_name;

-- ============================================================================
-- MIGRATION SUMMARY
-- ============================================================================
--
-- Fixed Tables:
-- 1. wireguard_metrics_hourly: RECREATED with agent_id, allowed_ips, consistent metrics
-- 2. wireguard_metrics_5min: RECREATED with consistent schema matching 1min
-- 3. wireguard_metrics_1min: CHECKED and recreated if old schema exists
-- 4. network_metrics_5min: time_bucket → time
-- 5. network_metrics_hourly: time_bucket → time
-- 6. system_metrics_5min: time_bucket → time
-- 7. system_metrics_hourly: time_bucket → time
-- 8. peer_traffic_metrics_1min: time_bucket → time
-- 9. peer_traffic_metrics_5min: time_bucket → time
-- 10. peer_traffic_metrics_hourly: time_bucket → time
--
-- Result: ALL aggregation tables now have CONSISTENT schemas across all time windows
--         Frontend can now query aggregated data with confidence
--
