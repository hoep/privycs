-- Migration 038: Fragmentation metrics timeseries with full retention pipeline
-- Tracks IP fragmentation and per-interface error counters over time

-- ============================================================================
-- RAW TIMESERIES TABLE
-- ============================================================================
CREATE TABLE IF NOT EXISTS fragmentation_metrics_timeseries (
    time            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    agent_id        VARCHAR(255) NOT NULL,
    ip_frag_fails   BIGINT NOT NULL DEFAULT 0,
    ip_frag_creates BIGINT NOT NULL DEFAULT 0,
    ip_reasm_fails  BIGINT NOT NULL DEFAULT 0,
    interface_name  VARCHAR(100) NOT NULL DEFAULT '',
    tx_errors       BIGINT NOT NULL DEFAULT 0,
    tx_dropped      BIGINT NOT NULL DEFAULT 0,
    rx_errors       BIGINT NOT NULL DEFAULT 0,
    mtu             INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (time, agent_id, interface_name)
);

CREATE INDEX IF NOT EXISTS idx_frag_metrics_agent_time ON fragmentation_metrics_timeseries(agent_id, time DESC);

-- ============================================================================
-- AGGREGATION TABLES
-- ============================================================================
CREATE TABLE IF NOT EXISTS fragmentation_metrics_1min (
    time            TIMESTAMPTZ NOT NULL,
    agent_id        VARCHAR(255) NOT NULL,
    interface_name  VARCHAR(100) NOT NULL DEFAULT '',
    ip_frag_fails_max   BIGINT DEFAULT 0,
    ip_frag_creates_max BIGINT DEFAULT 0,
    tx_errors_max       BIGINT DEFAULT 0,
    tx_dropped_max      BIGINT DEFAULT 0,
    rx_errors_max       BIGINT DEFAULT 0,
    mtu                 INTEGER DEFAULT 0,
    sample_count        INTEGER DEFAULT 1,
    PRIMARY KEY (time, agent_id, interface_name)
);

CREATE TABLE IF NOT EXISTS fragmentation_metrics_5min (
    time            TIMESTAMPTZ NOT NULL,
    agent_id        VARCHAR(255) NOT NULL,
    interface_name  VARCHAR(100) NOT NULL DEFAULT '',
    ip_frag_fails_max   BIGINT DEFAULT 0,
    ip_frag_creates_max BIGINT DEFAULT 0,
    tx_errors_max       BIGINT DEFAULT 0,
    tx_dropped_max      BIGINT DEFAULT 0,
    rx_errors_max       BIGINT DEFAULT 0,
    mtu                 INTEGER DEFAULT 0,
    sample_count        INTEGER DEFAULT 1,
    PRIMARY KEY (time, agent_id, interface_name)
);

CREATE TABLE IF NOT EXISTS fragmentation_metrics_hourly (
    time            TIMESTAMPTZ NOT NULL,
    agent_id        VARCHAR(255) NOT NULL,
    interface_name  VARCHAR(100) NOT NULL DEFAULT '',
    ip_frag_fails_max   BIGINT DEFAULT 0,
    ip_frag_creates_max BIGINT DEFAULT 0,
    tx_errors_max       BIGINT DEFAULT 0,
    tx_dropped_max      BIGINT DEFAULT 0,
    rx_errors_max       BIGINT DEFAULT 0,
    mtu                 INTEGER DEFAULT 0,
    sample_count        INTEGER DEFAULT 1,
    PRIMARY KEY (time, agent_id, interface_name)
);

-- ============================================================================
-- AGGREGATION FUNCTIONS
-- ============================================================================

-- Raw -> 1min
CREATE OR REPLACE FUNCTION aggregate_fragmentation_to_1min()
RETURNS TABLE(rows_inserted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_ts TIMESTAMPTZ := clock_timestamp();
    inserted INT := 0;
BEGIN
    INSERT INTO fragmentation_metrics_1min (time, agent_id, interface_name,
        ip_frag_fails_max, ip_frag_creates_max, tx_errors_max, tx_dropped_max, rx_errors_max, mtu, sample_count)
    SELECT
        date_trunc('minute', f.time) AS bucket,
        f.agent_id, f.interface_name,
        MAX(f.ip_frag_fails), MAX(f.ip_frag_creates),
        MAX(f.tx_errors), MAX(f.tx_dropped), MAX(f.rx_errors),
        MAX(f.mtu), COUNT(*)::int
    FROM fragmentation_metrics_timeseries f
    WHERE f.time >= NOW() - INTERVAL '5 minutes'
      AND f.time < date_trunc('minute', NOW()) - INTERVAL '1 minute'
    GROUP BY bucket, f.agent_id, f.interface_name
    ON CONFLICT (time, agent_id, interface_name) DO UPDATE SET
        ip_frag_fails_max = GREATEST(fragmentation_metrics_1min.ip_frag_fails_max, EXCLUDED.ip_frag_fails_max),
        ip_frag_creates_max = GREATEST(fragmentation_metrics_1min.ip_frag_creates_max, EXCLUDED.ip_frag_creates_max),
        tx_errors_max = GREATEST(fragmentation_metrics_1min.tx_errors_max, EXCLUDED.tx_errors_max),
        tx_dropped_max = GREATEST(fragmentation_metrics_1min.tx_dropped_max, EXCLUDED.tx_dropped_max),
        rx_errors_max = GREATEST(fragmentation_metrics_1min.rx_errors_max, EXCLUDED.rx_errors_max),
        sample_count = GREATEST(fragmentation_metrics_1min.sample_count, EXCLUDED.sample_count);
    GET DIAGNOSTICS inserted = ROW_COUNT;
    RETURN QUERY SELECT inserted, clock_timestamp() - start_ts;
END;
$$ LANGUAGE plpgsql;

-- 1min -> 5min
CREATE OR REPLACE FUNCTION aggregate_fragmentation_1min_to_5min()
RETURNS TABLE(rows_inserted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_ts TIMESTAMPTZ := clock_timestamp();
    inserted INT := 0;
BEGIN
    INSERT INTO fragmentation_metrics_5min (time, agent_id, interface_name,
        ip_frag_fails_max, ip_frag_creates_max, tx_errors_max, tx_dropped_max, rx_errors_max, mtu, sample_count)
    SELECT
        date_trunc('hour', f.time) + (EXTRACT(minute FROM f.time)::int / 5 * 5) * INTERVAL '1 minute' AS bucket,
        f.agent_id, f.interface_name,
        MAX(f.ip_frag_fails_max), MAX(f.ip_frag_creates_max),
        MAX(f.tx_errors_max), MAX(f.tx_dropped_max), MAX(f.rx_errors_max),
        MAX(f.mtu), SUM(f.sample_count)::int
    FROM fragmentation_metrics_1min f
    WHERE f.time >= NOW() - INTERVAL '15 minutes'
      AND f.time < date_trunc('minute', NOW()) - INTERVAL '5 minutes'
    GROUP BY bucket, f.agent_id, f.interface_name
    ON CONFLICT (time, agent_id, interface_name) DO UPDATE SET
        ip_frag_fails_max = GREATEST(fragmentation_metrics_5min.ip_frag_fails_max, EXCLUDED.ip_frag_fails_max),
        ip_frag_creates_max = GREATEST(fragmentation_metrics_5min.ip_frag_creates_max, EXCLUDED.ip_frag_creates_max),
        tx_errors_max = GREATEST(fragmentation_metrics_5min.tx_errors_max, EXCLUDED.tx_errors_max),
        tx_dropped_max = GREATEST(fragmentation_metrics_5min.tx_dropped_max, EXCLUDED.tx_dropped_max),
        rx_errors_max = GREATEST(fragmentation_metrics_5min.rx_errors_max, EXCLUDED.rx_errors_max),
        sample_count = GREATEST(fragmentation_metrics_5min.sample_count, EXCLUDED.sample_count);
    GET DIAGNOSTICS inserted = ROW_COUNT;
    RETURN QUERY SELECT inserted, clock_timestamp() - start_ts;
END;
$$ LANGUAGE plpgsql;

-- 5min -> hourly
CREATE OR REPLACE FUNCTION aggregate_fragmentation_5min_to_hourly()
RETURNS TABLE(rows_inserted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_ts TIMESTAMPTZ := clock_timestamp();
    inserted INT := 0;
BEGIN
    INSERT INTO fragmentation_metrics_hourly (time, agent_id, interface_name,
        ip_frag_fails_max, ip_frag_creates_max, tx_errors_max, tx_dropped_max, rx_errors_max, mtu, sample_count)
    SELECT
        date_trunc('hour', f.time) AS bucket,
        f.agent_id, f.interface_name,
        MAX(f.ip_frag_fails_max), MAX(f.ip_frag_creates_max),
        MAX(f.tx_errors_max), MAX(f.tx_dropped_max), MAX(f.rx_errors_max),
        MAX(f.mtu), SUM(f.sample_count)::int
    FROM fragmentation_metrics_5min f
    WHERE f.time >= NOW() - INTERVAL '2 hours'
      AND f.time < date_trunc('hour', NOW())
    GROUP BY bucket, f.agent_id, f.interface_name
    ON CONFLICT (time, agent_id, interface_name) DO UPDATE SET
        ip_frag_fails_max = GREATEST(fragmentation_metrics_hourly.ip_frag_fails_max, EXCLUDED.ip_frag_fails_max),
        ip_frag_creates_max = GREATEST(fragmentation_metrics_hourly.ip_frag_creates_max, EXCLUDED.ip_frag_creates_max),
        tx_errors_max = GREATEST(fragmentation_metrics_hourly.tx_errors_max, EXCLUDED.tx_errors_max),
        tx_dropped_max = GREATEST(fragmentation_metrics_hourly.tx_dropped_max, EXCLUDED.tx_dropped_max),
        rx_errors_max = GREATEST(fragmentation_metrics_hourly.rx_errors_max, EXCLUDED.rx_errors_max),
        sample_count = GREATEST(fragmentation_metrics_hourly.sample_count, EXCLUDED.sample_count);
    GET DIAGNOSTICS inserted = ROW_COUNT;
    RETURN QUERY SELECT inserted, clock_timestamp() - start_ts;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- CLEANUP FUNCTIONS (respect data_retention_config)
-- ============================================================================

CREATE OR REPLACE FUNCTION cleanup_fragmentation_raw()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_ts TIMESTAMPTZ := clock_timestamp();
    deleted INT := 0;
    retention_hours INT;
BEGIN
    SELECT COALESCE(t.raw_retention_hours, c.raw_retention_hours, 6)
    INTO retention_hours
    FROM data_retention_config c
    LEFT JOIN data_retention_table_config t ON t.table_name = 'fragmentation_metrics_timeseries'
    WHERE c.enabled = true ORDER BY c.created_at DESC LIMIT 1;

    IF retention_hours IS NULL THEN retention_hours := 6; END IF;

    DELETE FROM fragmentation_metrics_timeseries
    WHERE time < NOW() - make_interval(hours => retention_hours);
    GET DIAGNOSTICS deleted = ROW_COUNT;
    RETURN QUERY SELECT deleted, clock_timestamp() - start_ts;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION cleanup_fragmentation_1min()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_ts TIMESTAMPTZ := clock_timestamp();
    deleted INT := 0;
    retention_days INT;
BEGIN
    SELECT COALESCE(c.one_min_retention_days, 7)
    INTO retention_days
    FROM data_retention_config c WHERE c.enabled = true ORDER BY c.created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN retention_days := 7; END IF;

    DELETE FROM fragmentation_metrics_1min
    WHERE time < NOW() - make_interval(days => retention_days);
    GET DIAGNOSTICS deleted = ROW_COUNT;
    RETURN QUERY SELECT deleted, clock_timestamp() - start_ts;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION cleanup_fragmentation_5min()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_ts TIMESTAMPTZ := clock_timestamp();
    deleted INT := 0;
    retention_days INT;
BEGIN
    SELECT COALESCE(c.five_min_retention_days, 30)
    INTO retention_days
    FROM data_retention_config c WHERE c.enabled = true ORDER BY c.created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN retention_days := 30; END IF;

    DELETE FROM fragmentation_metrics_5min
    WHERE time < NOW() - make_interval(days => retention_days);
    GET DIAGNOSTICS deleted = ROW_COUNT;
    RETURN QUERY SELECT deleted, clock_timestamp() - start_ts;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION cleanup_fragmentation_hourly()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_ts TIMESTAMPTZ := clock_timestamp();
    deleted INT := 0;
    retention_days INT;
BEGIN
    SELECT COALESCE(c.hourly_retention_days, 365)
    INTO retention_days
    FROM data_retention_config c WHERE c.enabled = true ORDER BY c.created_at DESC LIMIT 1;

    IF retention_days IS NULL OR retention_days = 0 THEN retention_days := 365; END IF;

    DELETE FROM fragmentation_metrics_hourly
    WHERE time < NOW() - make_interval(days => retention_days);
    GET DIAGNOSTICS deleted = ROW_COUNT;
    RETURN QUERY SELECT deleted, clock_timestamp() - start_ts;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- REGISTER IN RETENTION CONFIG
-- ============================================================================
INSERT INTO data_retention_table_config (table_name, enabled, raw_retention_hours, collection_frequency_per_min, current_size_mb)
VALUES ('fragmentation_metrics_timeseries', true, 6, 10, 0)
ON CONFLICT (table_name) DO NOTHING;
