-- ============================================================================
-- IPSEC TRAFFIC METRICS TABLES
-- ============================================================================
-- Version: 1.0.0
-- Date: 2026-02-08
-- Description: Creates IPSec traffic timeseries and aggregation tier tables
-- Pattern: Same as OpenVPN (timeseries -> 1min -> 5min -> hourly -> daily)
-- ============================================================================

-- ============================================================================
-- PART 1: RAW TIMESERIES (collected every ~10 seconds from SA monitor)
-- ============================================================================

CREATE TABLE IF NOT EXISTS ipsec_traffic_timeseries (
    time TIMESTAMPTZ NOT NULL,
    agent_id VARCHAR(255) NOT NULL,
    interface_name VARCHAR(255) NOT NULL,
    connection_name VARCHAR(255) NOT NULL,

    -- Traffic counters (cumulative from strongSwan child SA)
    bytes_in BIGINT NOT NULL DEFAULT 0,
    bytes_out BIGINT NOT NULL DEFAULT 0,

    -- Connection info
    remote_id VARCHAR(255),
    virtual_ip VARCHAR(45),
    remote_address VARCHAR(255),
    is_connected BOOLEAN DEFAULT true,

    PRIMARY KEY (time, agent_id, interface_name, connection_name)
);

CREATE INDEX IF NOT EXISTS idx_ipsec_traffic_ts_agent_time
    ON ipsec_traffic_timeseries(agent_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_ipsec_traffic_ts_interface
    ON ipsec_traffic_timeseries(interface_name, time DESC);
CREATE INDEX IF NOT EXISTS idx_ipsec_traffic_ts_connection
    ON ipsec_traffic_timeseries(connection_name, time DESC);

COMMENT ON TABLE ipsec_traffic_timeseries IS
    'Raw IPSec traffic metrics collected every ~10 seconds from swanctl --list-sas';

-- ============================================================================
-- PART 2: 1-MINUTE AGGREGATION (stores DELTAS)
-- ============================================================================

CREATE TABLE IF NOT EXISTS ipsec_traffic_metrics_1min (
    time TIMESTAMPTZ NOT NULL,
    agent_id VARCHAR(255) NOT NULL,
    interface_name VARCHAR(255) NOT NULL,
    connection_name VARCHAR(255) NOT NULL,

    -- Traffic deltas (calculated from cumulative counters)
    rx_bytes BIGINT DEFAULT 0,
    tx_bytes BIGINT DEFAULT 0,

    -- Connection state
    remote_id VARCHAR(255),
    virtual_ip VARCHAR(45),
    remote_address VARCHAR(255),
    is_connected BOOLEAN DEFAULT false,

    PRIMARY KEY (time, agent_id, interface_name, connection_name)
);

CREATE INDEX IF NOT EXISTS idx_ipsec_1min_agent_time
    ON ipsec_traffic_metrics_1min(agent_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_ipsec_1min_interface
    ON ipsec_traffic_metrics_1min(interface_name, time DESC);

-- ============================================================================
-- PART 3: 5-MINUTE AGGREGATION
-- ============================================================================

CREATE TABLE IF NOT EXISTS ipsec_traffic_metrics_5min (
    time TIMESTAMPTZ NOT NULL,
    agent_id VARCHAR(255) NOT NULL,
    interface_name VARCHAR(255) NOT NULL,
    connection_name VARCHAR(255) NOT NULL,

    rx_bytes BIGINT DEFAULT 0,
    tx_bytes BIGINT DEFAULT 0,

    remote_id VARCHAR(255),
    virtual_ip VARCHAR(45),
    remote_address VARCHAR(255),
    is_connected BOOLEAN DEFAULT false,

    PRIMARY KEY (time, agent_id, interface_name, connection_name)
);

CREATE INDEX IF NOT EXISTS idx_ipsec_5min_agent_time
    ON ipsec_traffic_metrics_5min(agent_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_ipsec_5min_interface
    ON ipsec_traffic_metrics_5min(interface_name, time DESC);

-- ============================================================================
-- PART 4: HOURLY AGGREGATION
-- ============================================================================

CREATE TABLE IF NOT EXISTS ipsec_traffic_metrics_hourly (
    time TIMESTAMPTZ NOT NULL,
    agent_id VARCHAR(255) NOT NULL,
    interface_name VARCHAR(255) NOT NULL,
    connection_name VARCHAR(255) NOT NULL,

    rx_bytes BIGINT DEFAULT 0,
    tx_bytes BIGINT DEFAULT 0,

    remote_id VARCHAR(255),
    virtual_ip VARCHAR(45),
    remote_address VARCHAR(255),
    is_connected BOOLEAN DEFAULT false,

    PRIMARY KEY (time, agent_id, interface_name, connection_name)
);

CREATE INDEX IF NOT EXISTS idx_ipsec_hourly_agent_time
    ON ipsec_traffic_metrics_hourly(agent_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_ipsec_hourly_interface
    ON ipsec_traffic_metrics_hourly(interface_name, time DESC);

-- ============================================================================
-- PART 5: DAILY AGGREGATION
-- ============================================================================

CREATE TABLE IF NOT EXISTS ipsec_traffic_metrics_daily (
    time TIMESTAMPTZ NOT NULL,
    agent_id VARCHAR(255) NOT NULL,
    interface_name VARCHAR(255) NOT NULL,
    connection_name VARCHAR(255) NOT NULL,

    rx_bytes BIGINT DEFAULT 0,
    tx_bytes BIGINT DEFAULT 0,

    remote_id VARCHAR(255),
    virtual_ip VARCHAR(45),
    remote_address VARCHAR(255),
    is_connected BOOLEAN DEFAULT false,

    PRIMARY KEY (time, agent_id, interface_name, connection_name)
);

CREATE INDEX IF NOT EXISTS idx_ipsec_daily_agent_time
    ON ipsec_traffic_metrics_daily(agent_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_ipsec_daily_interface
    ON ipsec_traffic_metrics_daily(interface_name, time DESC);

COMMENT ON TABLE ipsec_traffic_metrics_1min IS 'IPSec traffic deltas aggregated per minute';
COMMENT ON TABLE ipsec_traffic_metrics_5min IS 'IPSec traffic deltas aggregated per 5 minutes';
COMMENT ON TABLE ipsec_traffic_metrics_hourly IS 'IPSec traffic deltas aggregated per hour';
COMMENT ON TABLE ipsec_traffic_metrics_daily IS 'IPSec traffic deltas aggregated per day';

-- ============================================================================
-- VERIFICATION
-- ============================================================================

DO $$
DECLARE
    table_count INTEGER;
BEGIN
    SELECT COUNT(*) INTO table_count
    FROM information_schema.tables
    WHERE table_schema = 'public'
    AND table_name LIKE 'ipsec_traffic%';

    RAISE NOTICE 'IPSec traffic tables created: %', table_count;

    IF table_count < 5 THEN
        RAISE EXCEPTION 'Expected at least 5 IPSec traffic tables, got %', table_count;
    END IF;
END $$;

SELECT 'IPSec traffic metrics tables migration completed successfully' AS status;
