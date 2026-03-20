-- Migration 040: Traffic Flow Logging
-- Zero Trust verification layer: "What is the device doing in the network?"
-- Pattern: follows 038_fragmentation_metrics.sql

-- ============================================================================
-- RAW TIMESERIES (6h retention)
-- ============================================================================
CREATE TABLE IF NOT EXISTS traffic_flows_timeseries (
    time                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    agent_id            VARCHAR(255) NOT NULL,
    protocol            VARCHAR(10) NOT NULL DEFAULT 'tcp',
    src_ip              INET NOT NULL,
    dst_ip              INET NOT NULL,
    dst_port            INTEGER NOT NULL DEFAULT 0,
    interface_name      VARCHAR(100) NOT NULL DEFAULT '',
    state               VARCHAR(30) NOT NULL DEFAULT '',
    process_name        VARCHAR(255) NOT NULL DEFAULT '',
    rx_bytes            BIGINT NOT NULL DEFAULT 0,
    tx_bytes            BIGINT NOT NULL DEFAULT 0,
    connection_count    INTEGER NOT NULL DEFAULT 1,
    PRIMARY KEY (time, agent_id, protocol, src_ip, dst_ip, dst_port)
);

CREATE INDEX IF NOT EXISTS idx_traffic_flows_agent_time
    ON traffic_flows_timeseries(agent_id, time DESC);

-- ============================================================================
-- 1-MINUTE AGGREGATION (7d retention)
-- ============================================================================
CREATE TABLE IF NOT EXISTS traffic_flows_1min (
    time                TIMESTAMPTZ NOT NULL,
    agent_id            VARCHAR(255) NOT NULL,
    protocol            VARCHAR(10) NOT NULL DEFAULT 'tcp',
    dst_ip              INET NOT NULL,
    dst_port            INTEGER NOT NULL DEFAULT 0,
    interface_name      VARCHAR(100) NOT NULL DEFAULT '',
    process_name        VARCHAR(255) NOT NULL DEFAULT '',
    rx_bytes_sum        BIGINT DEFAULT 0,
    tx_bytes_sum        BIGINT DEFAULT 0,
    connection_count    INTEGER DEFAULT 0,
    sample_count        INTEGER DEFAULT 1,
    PRIMARY KEY (time, agent_id, protocol, dst_ip, dst_port)
);

CREATE INDEX IF NOT EXISTS idx_traffic_flows_1min_time
    ON traffic_flows_1min(agent_id, time DESC);

-- ============================================================================
-- 5-MINUTE AGGREGATION (30d retention)
-- ============================================================================
CREATE TABLE IF NOT EXISTS traffic_flows_5min (
    time                TIMESTAMPTZ NOT NULL,
    agent_id            VARCHAR(255) NOT NULL,
    protocol            VARCHAR(10) NOT NULL DEFAULT 'tcp',
    dst_ip              INET NOT NULL,
    dst_port            INTEGER NOT NULL DEFAULT 0,
    interface_name      VARCHAR(100) NOT NULL DEFAULT '',
    process_name        VARCHAR(255) NOT NULL DEFAULT '',
    rx_bytes_sum        BIGINT DEFAULT 0,
    tx_bytes_sum        BIGINT DEFAULT 0,
    connection_count    INTEGER DEFAULT 0,
    sample_count        INTEGER DEFAULT 1,
    PRIMARY KEY (time, agent_id, protocol, dst_ip, dst_port)
);

CREATE INDEX IF NOT EXISTS idx_traffic_flows_5min_time
    ON traffic_flows_5min(agent_id, time DESC);

-- ============================================================================
-- HOURLY AGGREGATION (365d retention)
-- ============================================================================
CREATE TABLE IF NOT EXISTS traffic_flows_hourly (
    time                TIMESTAMPTZ NOT NULL,
    agent_id            VARCHAR(255) NOT NULL,
    protocol            VARCHAR(10) NOT NULL DEFAULT 'tcp',
    dst_ip              INET NOT NULL,
    dst_port            INTEGER NOT NULL DEFAULT 0,
    interface_name      VARCHAR(100) NOT NULL DEFAULT '',
    process_name        VARCHAR(255) NOT NULL DEFAULT '',
    rx_bytes_sum        BIGINT DEFAULT 0,
    tx_bytes_sum        BIGINT DEFAULT 0,
    connection_count    INTEGER DEFAULT 0,
    sample_count        INTEGER DEFAULT 1,
    PRIMARY KEY (time, agent_id, protocol, dst_ip, dst_port)
);

CREATE INDEX IF NOT EXISTS idx_traffic_flows_hourly_time
    ON traffic_flows_hourly(agent_id, time DESC);

-- ============================================================================
-- AGGREGATION FUNCTIONS
-- ============================================================================

-- Raw -> 1min
CREATE OR REPLACE FUNCTION aggregate_traffic_flows_to_1min()
RETURNS TABLE(rows_inserted INTEGER, window_start TIMESTAMPTZ, window_end TIMESTAMPTZ, exec_time_ms FLOAT) AS $$
DECLARE
    start_ts TIMESTAMPTZ := clock_timestamp();
    inserted INT := 0;
    w_start TIMESTAMPTZ;
    w_end TIMESTAMPTZ;
BEGIN
    w_start := date_trunc('minute', NOW()) - INTERVAL '5 minutes';
    w_end := date_trunc('minute', NOW()) - INTERVAL '1 minute';

    INSERT INTO traffic_flows_1min (time, agent_id, protocol, dst_ip, dst_port, interface_name, process_name, rx_bytes_sum, tx_bytes_sum, connection_count, sample_count)
    SELECT
        date_trunc('minute', f.time) AS bucket,
        f.agent_id, f.protocol, f.dst_ip, f.dst_port,
        MAX(f.interface_name), MAX(f.process_name),
        SUM(f.rx_bytes), SUM(f.tx_bytes),
        SUM(f.connection_count)::int, COUNT(*)::int
    FROM traffic_flows_timeseries f
    WHERE f.time >= w_start AND f.time < w_end
    GROUP BY bucket, f.agent_id, f.protocol, f.dst_ip, f.dst_port
    ON CONFLICT (time, agent_id, protocol, dst_ip, dst_port) DO UPDATE SET
        rx_bytes_sum = GREATEST(traffic_flows_1min.rx_bytes_sum, EXCLUDED.rx_bytes_sum),
        tx_bytes_sum = GREATEST(traffic_flows_1min.tx_bytes_sum, EXCLUDED.tx_bytes_sum),
        connection_count = GREATEST(traffic_flows_1min.connection_count, EXCLUDED.connection_count),
        sample_count = GREATEST(traffic_flows_1min.sample_count, EXCLUDED.sample_count);

    GET DIAGNOSTICS inserted = ROW_COUNT;
    RETURN QUERY SELECT inserted, w_start, w_end, (EXTRACT(EPOCH FROM (clock_timestamp() - start_ts)) * 1000)::FLOAT;
END;
$$ LANGUAGE plpgsql;

-- 1min -> 5min
CREATE OR REPLACE FUNCTION aggregate_traffic_flows_1min_to_5min()
RETURNS TABLE(rows_inserted INTEGER, window_start TIMESTAMPTZ, window_end TIMESTAMPTZ, exec_time_ms FLOAT) AS $$
DECLARE
    start_ts TIMESTAMPTZ := clock_timestamp();
    inserted INT := 0;
    w_start TIMESTAMPTZ;
    w_end TIMESTAMPTZ;
BEGIN
    w_start := NOW() - INTERVAL '15 minutes';
    w_end := NOW() - INTERVAL '5 minutes';

    INSERT INTO traffic_flows_5min (time, agent_id, protocol, dst_ip, dst_port, interface_name, process_name, rx_bytes_sum, tx_bytes_sum, connection_count, sample_count)
    SELECT
        date_trunc('hour', f.time) + (EXTRACT(minute FROM f.time)::int / 5 * 5) * INTERVAL '1 minute' AS bucket,
        f.agent_id, f.protocol, f.dst_ip, f.dst_port,
        MAX(f.interface_name), MAX(f.process_name),
        SUM(f.rx_bytes_sum), SUM(f.tx_bytes_sum),
        SUM(f.connection_count)::int, SUM(f.sample_count)::int
    FROM traffic_flows_1min f
    WHERE f.time >= w_start AND f.time < w_end
    GROUP BY bucket, f.agent_id, f.protocol, f.dst_ip, f.dst_port
    ON CONFLICT (time, agent_id, protocol, dst_ip, dst_port) DO UPDATE SET
        rx_bytes_sum = GREATEST(traffic_flows_5min.rx_bytes_sum, EXCLUDED.rx_bytes_sum),
        tx_bytes_sum = GREATEST(traffic_flows_5min.tx_bytes_sum, EXCLUDED.tx_bytes_sum),
        connection_count = GREATEST(traffic_flows_5min.connection_count, EXCLUDED.connection_count),
        sample_count = GREATEST(traffic_flows_5min.sample_count, EXCLUDED.sample_count);

    GET DIAGNOSTICS inserted = ROW_COUNT;
    RETURN QUERY SELECT inserted, w_start, w_end, (EXTRACT(EPOCH FROM (clock_timestamp() - start_ts)) * 1000)::FLOAT;
END;
$$ LANGUAGE plpgsql;

-- 5min -> hourly
CREATE OR REPLACE FUNCTION aggregate_traffic_flows_5min_to_hourly()
RETURNS TABLE(rows_inserted INTEGER, window_start TIMESTAMPTZ, window_end TIMESTAMPTZ, exec_time_ms FLOAT) AS $$
DECLARE
    start_ts TIMESTAMPTZ := clock_timestamp();
    inserted INT := 0;
    w_start TIMESTAMPTZ;
    w_end TIMESTAMPTZ;
BEGIN
    w_start := NOW() - INTERVAL '2 hours';
    w_end := date_trunc('hour', NOW());

    INSERT INTO traffic_flows_hourly (time, agent_id, protocol, dst_ip, dst_port, interface_name, process_name, rx_bytes_sum, tx_bytes_sum, connection_count, sample_count)
    SELECT
        date_trunc('hour', f.time) AS bucket,
        f.agent_id, f.protocol, f.dst_ip, f.dst_port,
        MAX(f.interface_name), MAX(f.process_name),
        SUM(f.rx_bytes_sum), SUM(f.tx_bytes_sum),
        SUM(f.connection_count)::int, SUM(f.sample_count)::int
    FROM traffic_flows_5min f
    WHERE f.time >= w_start AND f.time < w_end
    GROUP BY bucket, f.agent_id, f.protocol, f.dst_ip, f.dst_port
    ON CONFLICT (time, agent_id, protocol, dst_ip, dst_port) DO UPDATE SET
        rx_bytes_sum = GREATEST(traffic_flows_hourly.rx_bytes_sum, EXCLUDED.rx_bytes_sum),
        tx_bytes_sum = GREATEST(traffic_flows_hourly.tx_bytes_sum, EXCLUDED.tx_bytes_sum),
        connection_count = GREATEST(traffic_flows_hourly.connection_count, EXCLUDED.connection_count),
        sample_count = GREATEST(traffic_flows_hourly.sample_count, EXCLUDED.sample_count);

    GET DIAGNOSTICS inserted = ROW_COUNT;
    RETURN QUERY SELECT inserted, w_start, w_end, (EXTRACT(EPOCH FROM (clock_timestamp() - start_ts)) * 1000)::FLOAT;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- CLEANUP FUNCTIONS
-- ============================================================================

CREATE OR REPLACE FUNCTION cleanup_traffic_flows_raw()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_ts TIMESTAMPTZ := clock_timestamp();
    deleted INT := 0;
    retention_hours INT;
BEGIN
    SELECT COALESCE(t.raw_retention_hours, c.raw_retention_hours, 6)
    INTO retention_hours
    FROM data_retention_config c
    LEFT JOIN data_retention_table_config t ON t.table_name = 'traffic_flows_timeseries'
    WHERE c.enabled = true ORDER BY c.created_at DESC LIMIT 1;

    IF retention_hours IS NULL THEN retention_hours := 6; END IF;

    DELETE FROM traffic_flows_timeseries
    WHERE time < NOW() - make_interval(hours => retention_hours);

    GET DIAGNOSTICS deleted = ROW_COUNT;
    RETURN QUERY SELECT deleted, clock_timestamp() - start_ts;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION cleanup_traffic_flows_1min()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_ts TIMESTAMPTZ := clock_timestamp();
    deleted INT := 0;
    retention_days INT;
BEGIN
    SELECT COALESCE(t.one_min_retention_days, c.one_min_retention_days, 7)
    INTO retention_days
    FROM data_retention_config c
    LEFT JOIN data_retention_table_config t ON t.table_name = 'traffic_flows_timeseries'
    WHERE c.enabled = true ORDER BY c.created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN retention_days := 7; END IF;

    DELETE FROM traffic_flows_1min
    WHERE time < NOW() - make_interval(days => retention_days);

    GET DIAGNOSTICS deleted = ROW_COUNT;
    RETURN QUERY SELECT deleted, clock_timestamp() - start_ts;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION cleanup_traffic_flows_5min()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_ts TIMESTAMPTZ := clock_timestamp();
    deleted INT := 0;
    retention_days INT;
BEGIN
    SELECT COALESCE(t.five_min_retention_days, c.five_min_retention_days, 30)
    INTO retention_days
    FROM data_retention_config c
    LEFT JOIN data_retention_table_config t ON t.table_name = 'traffic_flows_timeseries'
    WHERE c.enabled = true ORDER BY c.created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN retention_days := 30; END IF;

    DELETE FROM traffic_flows_5min
    WHERE time < NOW() - make_interval(days => retention_days);

    GET DIAGNOSTICS deleted = ROW_COUNT;
    RETURN QUERY SELECT deleted, clock_timestamp() - start_ts;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION cleanup_traffic_flows_hourly()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_ts TIMESTAMPTZ := clock_timestamp();
    deleted INT := 0;
    retention_days INT;
BEGIN
    SELECT COALESCE(t.hourly_retention_days, c.hourly_retention_days, 365)
    INTO retention_days
    FROM data_retention_config c
    LEFT JOIN data_retention_table_config t ON t.table_name = 'traffic_flows_timeseries'
    WHERE c.enabled = true ORDER BY c.created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN retention_days := 365; END IF;

    DELETE FROM traffic_flows_hourly
    WHERE time < NOW() - make_interval(days => retention_days);

    GET DIAGNOSTICS deleted = ROW_COUNT;
    RETURN QUERY SELECT deleted, clock_timestamp() - start_ts;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- REGISTER IN DATA RETENTION CONFIG
-- ============================================================================

INSERT INTO data_retention_table_config (
    table_name, enabled, raw_retention_hours, collection_frequency_per_min, current_size_mb
)
VALUES (
    'traffic_flows_timeseries', true, 6, 1, 0
)
ON CONFLICT (table_name) DO NOTHING;
