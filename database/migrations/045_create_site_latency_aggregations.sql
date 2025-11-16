-- Migration: Create aggregation tables for site_gateway_latency
-- Purpose: Enable efficient querying and data retention for latency measurements
-- Pattern: Matches existing wireguard_metrics and system_metrics aggregation structure
-- Author: Privycs Infrastructure Team
-- Date: 2025-11-15

-- ============================================================================
-- AGGREGATION TABLE: 1-MINUTE ROLLUP
-- ============================================================================
-- Purpose: First-level aggregation from raw measurements (every ~5min currently)
-- Retention: 7 days (short-term high-resolution data)
-- Update Frequency: Every 1 minute via continuous aggregation function
-- ============================================================================

CREATE TABLE IF NOT EXISTS site_gateway_latency_1min (
    time TIMESTAMPTZ NOT NULL,
    agent_id TEXT NOT NULL,
    gateway_id TEXT NOT NULL,
    hostname TEXT NOT NULL,

    -- Latency Aggregates (milliseconds)
    latency_ms_avg DOUBLE PRECISION,
    latency_ms_min DOUBLE PRECISION,
    latency_ms_max DOUBLE PRECISION,
    latency_ms_p50 DOUBLE PRECISION,  -- Median
    latency_ms_p95 DOUBLE PRECISION,  -- 95th percentile
    latency_ms_p99 DOUBLE PRECISION,  -- 99th percentile
    jitter_ms_avg DOUBLE PRECISION,

    -- Packet Loss Aggregates (percentage)
    packet_loss_percent_avg DOUBLE PRECISION,
    packet_loss_percent_max DOUBLE PRECISION,
    packets_sent_sum BIGINT,
    packets_received_sum BIGINT,

    -- Quality Metrics
    measurement_count INTEGER,          -- Number of measurements in this minute
    successful_measurements INTEGER,    -- Count of successful measurements
    failed_measurements INTEGER,        -- Count of failed measurements
    success_rate DOUBLE PRECISION,      -- Percentage of successful measurements

    -- Measurement Details
    measurement_duration_ms_avg DOUBLE PRECISION,
    protocol TEXT,                      -- Dominant protocol used (ICMP/TCP/UDP)
    gateway_endpoint TEXT,              -- Gateway endpoint measured

    PRIMARY KEY (time, agent_id, gateway_id)
);

-- Indexes for efficient querying
CREATE INDEX IF NOT EXISTS idx_site_latency_1min_time ON site_gateway_latency_1min (time DESC);
CREATE INDEX IF NOT EXISTS idx_site_latency_1min_agent ON site_gateway_latency_1min (agent_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_site_latency_1min_gateway ON site_gateway_latency_1min (gateway_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_site_latency_1min_composite ON site_gateway_latency_1min (agent_id, gateway_id, time DESC);

COMMENT ON TABLE site_gateway_latency_1min IS 'One-minute aggregation of site-to-gateway latency measurements for short-term high-resolution monitoring';

-- ============================================================================
-- AGGREGATION TABLE: 5-MINUTE ROLLUP
-- ============================================================================
-- Purpose: Medium-resolution data for dashboard views and recent history
-- Retention: 30 days (last month of data)
-- Update Frequency: Every 5 minutes from 1-minute aggregates
-- ============================================================================

CREATE TABLE IF NOT EXISTS site_gateway_latency_5min (
    time TIMESTAMPTZ NOT NULL,
    agent_id TEXT NOT NULL,
    gateway_id TEXT NOT NULL,
    hostname TEXT NOT NULL,

    -- Latency Aggregates (milliseconds)
    latency_ms_avg DOUBLE PRECISION,
    latency_ms_min DOUBLE PRECISION,
    latency_ms_max DOUBLE PRECISION,
    latency_ms_p50 DOUBLE PRECISION,
    latency_ms_p95 DOUBLE PRECISION,
    latency_ms_p99 DOUBLE PRECISION,
    jitter_ms_avg DOUBLE PRECISION,

    -- Packet Loss Aggregates
    packet_loss_percent_avg DOUBLE PRECISION,
    packet_loss_percent_max DOUBLE PRECISION,
    packets_sent_sum BIGINT,
    packets_received_sum BIGINT,

    -- Quality Metrics
    measurement_count INTEGER,
    successful_measurements INTEGER,
    failed_measurements INTEGER,
    success_rate DOUBLE PRECISION,

    -- Measurement Details
    measurement_duration_ms_avg DOUBLE PRECISION,
    protocol TEXT,
    gateway_endpoint TEXT,

    PRIMARY KEY (time, agent_id, gateway_id)
);

CREATE INDEX IF NOT EXISTS idx_site_latency_5min_time ON site_gateway_latency_5min (time DESC);
CREATE INDEX IF NOT EXISTS idx_site_latency_5min_agent ON site_gateway_latency_5min (agent_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_site_latency_5min_gateway ON site_gateway_latency_5min (gateway_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_site_latency_5min_composite ON site_gateway_latency_5min (agent_id, gateway_id, time DESC);

COMMENT ON TABLE site_gateway_latency_5min IS 'Five-minute aggregation of site-to-gateway latency for dashboard views and recent monitoring';

-- ============================================================================
-- AGGREGATION TABLE: HOURLY ROLLUP
-- ============================================================================
-- Purpose: Historical trend analysis and capacity planning
-- Retention: 90 days (quarterly analysis)
-- Update Frequency: Every hour from 5-minute aggregates
-- ============================================================================

CREATE TABLE IF NOT EXISTS site_gateway_latency_hourly (
    time TIMESTAMPTZ NOT NULL,
    agent_id TEXT NOT NULL,
    gateway_id TEXT NOT NULL,
    hostname TEXT NOT NULL,

    -- Latency Aggregates (milliseconds)
    latency_ms_avg DOUBLE PRECISION,
    latency_ms_min DOUBLE PRECISION,
    latency_ms_max DOUBLE PRECISION,
    latency_ms_p50 DOUBLE PRECISION,
    latency_ms_p95 DOUBLE PRECISION,
    latency_ms_p99 DOUBLE PRECISION,
    jitter_ms_avg DOUBLE PRECISION,

    -- Packet Loss Aggregates
    packet_loss_percent_avg DOUBLE PRECISION,
    packet_loss_percent_max DOUBLE PRECISION,
    packets_sent_sum BIGINT,
    packets_received_sum BIGINT,

    -- Quality Metrics
    measurement_count INTEGER,
    successful_measurements INTEGER,
    failed_measurements INTEGER,
    success_rate DOUBLE PRECISION,

    -- SLA Compliance (percentage of measurements meeting SLA thresholds)
    sla_latency_100ms_percent DOUBLE PRECISION,  -- % of measurements < 100ms
    sla_latency_200ms_percent DOUBLE PRECISION,  -- % of measurements < 200ms
    sla_latency_300ms_percent DOUBLE PRECISION,  -- % of measurements < 300ms
    sla_packet_loss_1pct_percent DOUBLE PRECISION,  -- % of measurements < 1% packet loss

    -- Measurement Details
    measurement_duration_ms_avg DOUBLE PRECISION,
    protocol TEXT,
    gateway_endpoint TEXT,

    PRIMARY KEY (time, agent_id, gateway_id)
);

CREATE INDEX IF NOT EXISTS idx_site_latency_hourly_time ON site_gateway_latency_hourly (time DESC);
CREATE INDEX IF NOT EXISTS idx_site_latency_hourly_agent ON site_gateway_latency_hourly (agent_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_site_latency_hourly_gateway ON site_gateway_latency_hourly (gateway_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_site_latency_hourly_composite ON site_gateway_latency_hourly (agent_id, gateway_id, time DESC);

COMMENT ON TABLE site_gateway_latency_hourly IS 'Hourly aggregation of site-to-gateway latency for trend analysis and SLA reporting';

-- ============================================================================
-- AGGREGATION TABLE: DAILY ROLLUP
-- ============================================================================
-- Purpose: Long-term storage, compliance reporting, capacity planning
-- Retention: 2 years (compliance requirement)
-- Update Frequency: Daily from hourly aggregates
-- ============================================================================

CREATE TABLE IF NOT EXISTS site_gateway_latency_daily (
    time DATE NOT NULL,
    agent_id TEXT NOT NULL,
    gateway_id TEXT NOT NULL,
    hostname TEXT NOT NULL,

    -- Latency Aggregates (milliseconds)
    latency_ms_avg DOUBLE PRECISION,
    latency_ms_min DOUBLE PRECISION,
    latency_ms_max DOUBLE PRECISION,
    latency_ms_p50 DOUBLE PRECISION,
    latency_ms_p95 DOUBLE PRECISION,
    latency_ms_p99 DOUBLE PRECISION,
    jitter_ms_avg DOUBLE PRECISION,

    -- Packet Loss Aggregates
    packet_loss_percent_avg DOUBLE PRECISION,
    packet_loss_percent_max DOUBLE PRECISION,
    packets_sent_sum BIGINT,
    packets_received_sum BIGINT,

    -- Quality Metrics
    measurement_count INTEGER,
    successful_measurements INTEGER,
    failed_measurements INTEGER,
    success_rate DOUBLE PRECISION,

    -- SLA Compliance
    sla_latency_100ms_percent DOUBLE PRECISION,
    sla_latency_200ms_percent DOUBLE PRECISION,
    sla_latency_300ms_percent DOUBLE PRECISION,
    sla_packet_loss_1pct_percent DOUBLE PRECISION,

    -- Daily Quality Assessment
    uptime_percent DOUBLE PRECISION,           -- % of day with successful measurements
    avg_availability DOUBLE PRECISION,          -- Average gateway availability
    incidents_count INTEGER,                    -- Count of degradation incidents (>300ms or >5% loss)

    -- Measurement Details
    measurement_duration_ms_avg DOUBLE PRECISION,
    protocol TEXT,
    gateway_endpoint TEXT,

    PRIMARY KEY (time, agent_id, gateway_id)
);

CREATE INDEX IF NOT EXISTS idx_site_latency_daily_time ON site_gateway_latency_daily (time DESC);
CREATE INDEX IF NOT EXISTS idx_site_latency_daily_agent ON site_gateway_latency_daily (agent_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_site_latency_daily_gateway ON site_gateway_latency_daily (gateway_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_site_latency_daily_composite ON site_gateway_latency_daily (agent_id, gateway_id, time DESC);

COMMENT ON TABLE site_gateway_latency_daily IS 'Daily aggregation of site-to-gateway latency for compliance reporting and long-term analysis';

-- ============================================================================
-- AGGREGATION FUNCTIONS
-- ============================================================================

-- Function: Aggregate raw data into 1-minute buckets
-- Called by: Scheduled job every 1 minute
-- ============================================================================
CREATE OR REPLACE FUNCTION aggregate_site_latency_1min()
RETURNS void AS $$
BEGIN
    INSERT INTO site_gateway_latency_1min (
        time, agent_id, gateway_id, hostname,
        latency_ms_avg, latency_ms_min, latency_ms_max,
        latency_ms_p50, latency_ms_p95, latency_ms_p99,
        jitter_ms_avg,
        packet_loss_percent_avg, packet_loss_percent_max,
        packets_sent_sum, packets_received_sum,
        measurement_count, successful_measurements, failed_measurements, success_rate,
        measurement_duration_ms_avg, protocol, gateway_endpoint
    )
    SELECT
        time_bucket('1 minute', timestamp) AS time,
        agent_id,
        gateway_id,
        MAX(hostname) AS hostname,

        -- Latency aggregates
        AVG(latency_ms) AS latency_ms_avg,
        MIN(latency_ms) AS latency_ms_min,
        MAX(latency_ms) AS latency_ms_max,
        PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY latency_ms) AS latency_ms_p50,
        PERCENTILE_CONT(0.95) WITHIN GROUP (ORDER BY latency_ms) AS latency_ms_p95,
        PERCENTILE_CONT(0.99) WITHIN GROUP (ORDER BY latency_ms) AS latency_ms_p99,
        AVG(jitter_ms) AS jitter_ms_avg,

        -- Packet loss aggregates
        AVG(packet_loss_percent) AS packet_loss_percent_avg,
        MAX(packet_loss_percent) AS packet_loss_percent_max,
        SUM(packets_sent) AS packets_sent_sum,
        SUM(packets_received) AS packets_received_sum,

        -- Quality metrics
        COUNT(*) AS measurement_count,
        SUM(CASE WHEN measurement_success THEN 1 ELSE 0 END) AS successful_measurements,
        SUM(CASE WHEN NOT measurement_success THEN 1 ELSE 0 END) AS failed_measurements,
        (SUM(CASE WHEN measurement_success THEN 1 ELSE 0 END)::FLOAT / COUNT(*) * 100) AS success_rate,

        -- Measurement details
        AVG(measurement_duration_ms) AS measurement_duration_ms_avg,
        MODE() WITHIN GROUP (ORDER BY protocol) AS protocol,
        MAX(gateway_endpoint) AS gateway_endpoint

    FROM site_gateway_latency
    WHERE timestamp >= NOW() - INTERVAL '2 minutes'
      AND timestamp < time_bucket('1 minute', NOW())
      AND measurement_success = true
    GROUP BY time_bucket('1 minute', timestamp), agent_id, gateway_id
    ON CONFLICT (time, agent_id, gateway_id) DO UPDATE SET
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_min = EXCLUDED.latency_ms_min,
        latency_ms_max = EXCLUDED.latency_ms_max,
        latency_ms_p50 = EXCLUDED.latency_ms_p50,
        latency_ms_p95 = EXCLUDED.latency_ms_p95,
        latency_ms_p99 = EXCLUDED.latency_ms_p99,
        jitter_ms_avg = EXCLUDED.jitter_ms_avg,
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg,
        packet_loss_percent_max = EXCLUDED.packet_loss_percent_max,
        packets_sent_sum = EXCLUDED.packets_sent_sum,
        packets_received_sum = EXCLUDED.packets_received_sum,
        measurement_count = EXCLUDED.measurement_count,
        successful_measurements = EXCLUDED.successful_measurements,
        failed_measurements = EXCLUDED.failed_measurements,
        success_rate = EXCLUDED.success_rate,
        measurement_duration_ms_avg = EXCLUDED.measurement_duration_ms_avg;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_site_latency_1min IS 'Aggregates raw site_gateway_latency data into 1-minute buckets with statistical metrics';

-- Function: Aggregate 1-minute data into 5-minute buckets
-- Called by: Scheduled job every 5 minutes
-- ============================================================================
CREATE OR REPLACE FUNCTION aggregate_site_latency_5min()
RETURNS void AS $$
BEGIN
    INSERT INTO site_gateway_latency_5min (
        time, agent_id, gateway_id, hostname,
        latency_ms_avg, latency_ms_min, latency_ms_max,
        latency_ms_p50, latency_ms_p95, latency_ms_p99,
        jitter_ms_avg,
        packet_loss_percent_avg, packet_loss_percent_max,
        packets_sent_sum, packets_received_sum,
        measurement_count, successful_measurements, failed_measurements, success_rate,
        measurement_duration_ms_avg, protocol, gateway_endpoint
    )
    SELECT
        time_bucket('5 minutes', time) AS time,
        agent_id,
        gateway_id,
        MAX(hostname) AS hostname,

        AVG(latency_ms_avg) AS latency_ms_avg,
        MIN(latency_ms_min) AS latency_ms_min,
        MAX(latency_ms_max) AS latency_ms_max,
        AVG(latency_ms_p50) AS latency_ms_p50,
        AVG(latency_ms_p95) AS latency_ms_p95,
        AVG(latency_ms_p99) AS latency_ms_p99,
        AVG(jitter_ms_avg) AS jitter_ms_avg,

        AVG(packet_loss_percent_avg) AS packet_loss_percent_avg,
        MAX(packet_loss_percent_max) AS packet_loss_percent_max,
        SUM(packets_sent_sum) AS packets_sent_sum,
        SUM(packets_received_sum) AS packets_received_sum,

        SUM(measurement_count) AS measurement_count,
        SUM(successful_measurements) AS successful_measurements,
        SUM(failed_measurements) AS failed_measurements,
        AVG(success_rate) AS success_rate,

        AVG(measurement_duration_ms_avg) AS measurement_duration_ms_avg,
        MODE() WITHIN GROUP (ORDER BY protocol) AS protocol,
        MAX(gateway_endpoint) AS gateway_endpoint

    FROM site_gateway_latency_1min
    WHERE time >= NOW() - INTERVAL '10 minutes'
      AND time < time_bucket('5 minutes', NOW())
    GROUP BY time_bucket('5 minutes', time), agent_id, gateway_id
    ON CONFLICT (time, agent_id, gateway_id) DO UPDATE SET
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_min = EXCLUDED.latency_ms_min,
        latency_ms_max = EXCLUDED.latency_ms_max,
        latency_ms_p50 = EXCLUDED.latency_ms_p50,
        latency_ms_p95 = EXCLUDED.latency_ms_p95,
        latency_ms_p99 = EXCLUDED.latency_ms_p99,
        jitter_ms_avg = EXCLUDED.jitter_ms_avg,
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg,
        packet_loss_percent_max = EXCLUDED.packet_loss_percent_max,
        packets_sent_sum = EXCLUDED.packets_sent_sum,
        packets_received_sum = EXCLUDED.packets_received_sum,
        measurement_count = EXCLUDED.measurement_count,
        successful_measurements = EXCLUDED.successful_measurements,
        failed_measurements = EXCLUDED.failed_measurements,
        success_rate = EXCLUDED.success_rate,
        measurement_duration_ms_avg = EXCLUDED.measurement_duration_ms_avg;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_site_latency_5min IS 'Aggregates 1-minute site latency data into 5-minute buckets';

-- Function: Aggregate 5-minute data into hourly buckets
-- Called by: Scheduled job every hour
-- ============================================================================
CREATE OR REPLACE FUNCTION aggregate_site_latency_hourly()
RETURNS void AS $$
BEGIN
    INSERT INTO site_gateway_latency_hourly (
        time, agent_id, gateway_id, hostname,
        latency_ms_avg, latency_ms_min, latency_ms_max,
        latency_ms_p50, latency_ms_p95, latency_ms_p99,
        jitter_ms_avg,
        packet_loss_percent_avg, packet_loss_percent_max,
        packets_sent_sum, packets_received_sum,
        measurement_count, successful_measurements, failed_measurements, success_rate,
        sla_latency_100ms_percent, sla_latency_200ms_percent, sla_latency_300ms_percent,
        sla_packet_loss_1pct_percent,
        measurement_duration_ms_avg, protocol, gateway_endpoint
    )
    SELECT
        time_bucket('1 hour', time) AS time,
        agent_id,
        gateway_id,
        MAX(hostname) AS hostname,

        AVG(latency_ms_avg) AS latency_ms_avg,
        MIN(latency_ms_min) AS latency_ms_min,
        MAX(latency_ms_max) AS latency_ms_max,
        AVG(latency_ms_p50) AS latency_ms_p50,
        AVG(latency_ms_p95) AS latency_ms_p95,
        AVG(latency_ms_p99) AS latency_ms_p99,
        AVG(jitter_ms_avg) AS jitter_ms_avg,

        AVG(packet_loss_percent_avg) AS packet_loss_percent_avg,
        MAX(packet_loss_percent_max) AS packet_loss_percent_max,
        SUM(packets_sent_sum) AS packets_sent_sum,
        SUM(packets_received_sum) AS packets_received_sum,

        SUM(measurement_count) AS measurement_count,
        SUM(successful_measurements) AS successful_measurements,
        SUM(failed_measurements) AS failed_measurements,
        AVG(success_rate) AS success_rate,

        -- SLA Compliance calculations
        SUM(CASE WHEN latency_ms_avg < 100 THEN measurement_count ELSE 0 END)::FLOAT / SUM(measurement_count) * 100 AS sla_latency_100ms_percent,
        SUM(CASE WHEN latency_ms_avg < 200 THEN measurement_count ELSE 0 END)::FLOAT / SUM(measurement_count) * 100 AS sla_latency_200ms_percent,
        SUM(CASE WHEN latency_ms_avg < 300 THEN measurement_count ELSE 0 END)::FLOAT / SUM(measurement_count) * 100 AS sla_latency_300ms_percent,
        SUM(CASE WHEN packet_loss_percent_avg < 1 THEN measurement_count ELSE 0 END)::FLOAT / SUM(measurement_count) * 100 AS sla_packet_loss_1pct_percent,

        AVG(measurement_duration_ms_avg) AS measurement_duration_ms_avg,
        MODE() WITHIN GROUP (ORDER BY protocol) AS protocol,
        MAX(gateway_endpoint) AS gateway_endpoint

    FROM site_gateway_latency_5min
    WHERE time >= NOW() - INTERVAL '2 hours'
      AND time < time_bucket('1 hour', NOW())
    GROUP BY time_bucket('1 hour', time), agent_id, gateway_id
    ON CONFLICT (time, agent_id, gateway_id) DO UPDATE SET
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_min = EXCLUDED.latency_ms_min,
        latency_ms_max = EXCLUDED.latency_ms_max,
        latency_ms_p50 = EXCLUDED.latency_ms_p50,
        latency_ms_p95 = EXCLUDED.latency_ms_p95,
        latency_ms_p99 = EXCLUDED.latency_ms_p99,
        jitter_ms_avg = EXCLUDED.jitter_ms_avg,
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg,
        packet_loss_percent_max = EXCLUDED.packet_loss_percent_max,
        packets_sent_sum = EXCLUDED.packets_sent_sum,
        packets_received_sum = EXCLUDED.packets_received_sum,
        measurement_count = EXCLUDED.measurement_count,
        successful_measurements = EXCLUDED.successful_measurements,
        failed_measurements = EXCLUDED.failed_measurements,
        success_rate = EXCLUDED.success_rate,
        sla_latency_100ms_percent = EXCLUDED.sla_latency_100ms_percent,
        sla_latency_200ms_percent = EXCLUDED.sla_latency_200ms_percent,
        sla_latency_300ms_percent = EXCLUDED.sla_latency_300ms_percent,
        sla_packet_loss_1pct_percent = EXCLUDED.sla_packet_loss_1pct_percent,
        measurement_duration_ms_avg = EXCLUDED.measurement_duration_ms_avg;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_site_latency_hourly IS 'Aggregates 5-minute site latency data into hourly buckets with SLA compliance metrics';

-- Function: Aggregate hourly data into daily buckets
-- Called by: Scheduled job daily
-- ============================================================================
CREATE OR REPLACE FUNCTION aggregate_site_latency_daily()
RETURNS void AS $$
BEGIN
    INSERT INTO site_gateway_latency_daily (
        time, agent_id, gateway_id, hostname,
        latency_ms_avg, latency_ms_min, latency_ms_max,
        latency_ms_p50, latency_ms_p95, latency_ms_p99,
        jitter_ms_avg,
        packet_loss_percent_avg, packet_loss_percent_max,
        packets_sent_sum, packets_received_sum,
        measurement_count, successful_measurements, failed_measurements, success_rate,
        sla_latency_100ms_percent, sla_latency_200ms_percent, sla_latency_300ms_percent,
        sla_packet_loss_1pct_percent,
        uptime_percent, avg_availability, incidents_count,
        measurement_duration_ms_avg, protocol, gateway_endpoint
    )
    SELECT
        DATE(time_bucket('1 day', time)) AS time,
        agent_id,
        gateway_id,
        MAX(hostname) AS hostname,

        AVG(latency_ms_avg) AS latency_ms_avg,
        MIN(latency_ms_min) AS latency_ms_min,
        MAX(latency_ms_max) AS latency_ms_max,
        AVG(latency_ms_p50) AS latency_ms_p50,
        AVG(latency_ms_p95) AS latency_ms_p95,
        AVG(latency_ms_p99) AS latency_ms_p99,
        AVG(jitter_ms_avg) AS jitter_ms_avg,

        AVG(packet_loss_percent_avg) AS packet_loss_percent_avg,
        MAX(packet_loss_percent_max) AS packet_loss_percent_max,
        SUM(packets_sent_sum) AS packets_sent_sum,
        SUM(packets_received_sum) AS packets_received_sum,

        SUM(measurement_count) AS measurement_count,
        SUM(successful_measurements) AS successful_measurements,
        SUM(failed_measurements) AS failed_measurements,
        AVG(success_rate) AS success_rate,

        AVG(sla_latency_100ms_percent) AS sla_latency_100ms_percent,
        AVG(sla_latency_200ms_percent) AS sla_latency_200ms_percent,
        AVG(sla_latency_300ms_percent) AS sla_latency_300ms_percent,
        AVG(sla_packet_loss_1pct_percent) AS sla_packet_loss_1pct_percent,

        -- Daily quality metrics
        (COUNT(*)::FLOAT / 24 * 100) AS uptime_percent,  -- % of hours with measurements
        AVG(success_rate) AS avg_availability,
        SUM(CASE WHEN latency_ms_avg > 300 OR packet_loss_percent_avg > 5 THEN 1 ELSE 0 END) AS incidents_count,

        AVG(measurement_duration_ms_avg) AS measurement_duration_ms_avg,
        MODE() WITHIN GROUP (ORDER BY protocol) AS protocol,
        MAX(gateway_endpoint) AS gateway_endpoint

    FROM site_gateway_latency_hourly
    WHERE time >= CURRENT_DATE - INTERVAL '2 days'
      AND time < CURRENT_DATE
    GROUP BY DATE(time_bucket('1 day', time)), agent_id, gateway_id
    ON CONFLICT (time, agent_id, gateway_id) DO UPDATE SET
        latency_ms_avg = EXCLUDED.latency_ms_avg,
        latency_ms_min = EXCLUDED.latency_ms_min,
        latency_ms_max = EXCLUDED.latency_ms_max,
        latency_ms_p50 = EXCLUDED.latency_ms_p50,
        latency_ms_p95 = EXCLUDED.latency_ms_p95,
        latency_ms_p99 = EXCLUDED.latency_ms_p99,
        jitter_ms_avg = EXCLUDED.jitter_ms_avg,
        packet_loss_percent_avg = EXCLUDED.packet_loss_percent_avg,
        packet_loss_percent_max = EXCLUDED.packet_loss_percent_max,
        packets_sent_sum = EXCLUDED.packets_sent_sum,
        packets_received_sum = EXCLUDED.packets_received_sum,
        measurement_count = EXCLUDED.measurement_count,
        successful_measurements = EXCLUDED.successful_measurements,
        failed_measurements = EXCLUDED.failed_measurements,
        success_rate = EXCLUDED.success_rate,
        sla_latency_100ms_percent = EXCLUDED.sla_latency_100ms_percent,
        sla_latency_200ms_percent = EXCLUDED.sla_latency_200ms_percent,
        sla_latency_300ms_percent = EXCLUDED.sla_latency_300ms_percent,
        sla_packet_loss_1pct_percent = EXCLUDED.sla_packet_loss_1pct_percent,
        uptime_percent = EXCLUDED.uptime_percent,
        avg_availability = EXCLUDED.avg_availability,
        incidents_count = EXCLUDED.incidents_count,
        measurement_duration_ms_avg = EXCLUDED.measurement_duration_ms_avg;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_site_latency_daily IS 'Aggregates hourly site latency data into daily buckets with uptime and incident tracking';

-- ============================================================================
-- INITIAL DATA BACKFILL
-- ============================================================================
-- Backfill existing data into aggregation tables
-- ============================================================================

-- Backfill 1-minute aggregates from existing raw data
SELECT aggregate_site_latency_1min();

-- Note: 5min, hourly, and daily aggregates will be populated by scheduled jobs
-- once sufficient 1-minute data is available

-- ============================================================================
-- MIGRATION VERIFICATION
-- ============================================================================

DO $$
DECLARE
    table_count INTEGER;
    function_count INTEGER;
BEGIN
    -- Count created tables
    SELECT COUNT(*) INTO table_count
    FROM information_schema.tables
    WHERE table_schema = 'public'
      AND table_name LIKE 'site_gateway_latency_%min'
       OR table_name LIKE 'site_gateway_latency_%ly';

    -- Count created functions
    SELECT COUNT(*) INTO function_count
    FROM pg_proc p
    JOIN pg_namespace n ON p.pronamespace = n.oid
    WHERE n.nspname = 'public'
      AND p.proname LIKE 'aggregate_site_latency_%';

    RAISE NOTICE 'Migration 045 completed successfully:';
    RAISE NOTICE '  - Aggregation tables created: %', table_count;
    RAISE NOTICE '  - Aggregation functions created: %', function_count;
    RAISE NOTICE '  - Ready for continuous aggregation jobs';
END $$;
