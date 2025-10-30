-- Migration 017: Complete Aggregation Setup for All Metrics Tables
-- Purpose: Create missing aggregate tables and continuous aggregation jobs
-- Date: 2025-10-30

BEGIN;

-- ==========================================
-- 1. Create Missing 1-Min Aggregate Tables
-- ==========================================

-- network_metrics_timeseries_1min
CREATE TABLE IF NOT EXISTS network_metrics_1min (
    time TIMESTAMPTZ NOT NULL,
    agent_id TEXT NOT NULL,
    interface_name TEXT NOT NULL,
    bytes_received_avg DOUBLE PRECISION,
    bytes_sent_avg DOUBLE PRECISION,
    packets_received_avg DOUBLE PRECISION,
    packets_sent_avg DOUBLE PRECISION,
    errors_in_sum BIGINT,
    errors_out_sum BIGINT,
    drops_in_sum BIGINT,
    drops_out_sum BIGINT,
    row_count BIGINT,
    PRIMARY KEY (time, agent_id, interface_name)
);

CREATE INDEX IF NOT EXISTS idx_network_metrics_1min_time ON network_metrics_1min(time DESC);
CREATE INDEX IF NOT EXISTS idx_network_metrics_1min_agent ON network_metrics_1min(agent_id, time DESC);

-- system_metrics_timeseries_1min
CREATE TABLE IF NOT EXISTS system_metrics_1min (
    time TIMESTAMPTZ NOT NULL,
    agent_id TEXT NOT NULL,
    cpu_usage_avg DOUBLE PRECISION,
    memory_usage_avg DOUBLE PRECISION,
    disk_usage_avg DOUBLE PRECISION,
    load_average_1m_avg DOUBLE PRECISION,
    load_average_5m_avg DOUBLE PRECISION,
    load_average_15m_avg DOUBLE PRECISION,
    swap_usage_avg DOUBLE PRECISION,
    io_read_bytes_avg DOUBLE PRECISION,
    io_write_bytes_avg DOUBLE PRECISION,
    row_count BIGINT,
    PRIMARY KEY (time, agent_id)
);

CREATE INDEX IF NOT EXISTS idx_system_metrics_1min_time ON system_metrics_1min(time DESC);
CREATE INDEX IF NOT EXISTS idx_system_metrics_1min_agent ON system_metrics_1min(agent_id, time DESC);

-- wireguard_metrics_timeseries_1min
CREATE TABLE IF NOT EXISTS wireguard_metrics_1min (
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

CREATE INDEX IF NOT EXISTS idx_wireguard_metrics_1min_time ON wireguard_metrics_1min(time DESC);
CREATE INDEX IF NOT EXISTS idx_wireguard_metrics_1min_agent ON wireguard_metrics_1min(agent_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_wireguard_metrics_1min_peer ON wireguard_metrics_1min(peer_public_key, time DESC);

-- ==========================================
-- 2. Create Missing 5-Min Aggregate Tables
-- ==========================================

-- wireguard_metrics_timeseries_5min
CREATE TABLE IF NOT EXISTS wireguard_metrics_5min (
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

CREATE INDEX IF NOT EXISTS idx_wireguard_metrics_5min_time ON wireguard_metrics_5min(time DESC);
CREATE INDEX IF NOT EXISTS idx_wireguard_metrics_5min_agent ON wireguard_metrics_5min(agent_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_wireguard_metrics_5min_peer ON wireguard_metrics_5min(peer_public_key, time DESC);

-- ==========================================
-- 3. Create Continuous Aggregation Functions
-- ==========================================

-- Aggregate network_metrics to 1-min
CREATE OR REPLACE FUNCTION aggregate_network_metrics_1min()
RETURNS void AS $$
BEGIN
    INSERT INTO network_metrics_1min (
        time,
        agent_id,
        interface_name,
        bytes_received_avg,
        bytes_sent_avg,
        packets_received_avg,
        packets_sent_avg,
        errors_in_sum,
        errors_out_sum,
        drops_in_sum,
        drops_out_sum,
        row_count
    )
    SELECT
        time_bucket('1 minute', timestamp) AS time,
        agent_id,
        interface_name,
        AVG(bytes_received) AS bytes_received_avg,
        AVG(bytes_sent) AS bytes_sent_avg,
        AVG(packets_received) AS packets_received_avg,
        AVG(packets_sent) AS packets_sent_avg,
        SUM(errors_in) AS errors_in_sum,
        SUM(errors_out) AS errors_out_sum,
        SUM(drops_in) AS drops_in_sum,
        SUM(drops_out) AS drops_out_sum,
        COUNT(*) AS row_count
    FROM network_metrics_timeseries
    WHERE timestamp >= NOW() - INTERVAL '2 minutes'
      AND timestamp < time_bucket('1 minute', NOW())
      AND NOT EXISTS (
          SELECT 1 FROM network_metrics_1min nm1
          WHERE nm1.time = time_bucket('1 minute', network_metrics_timeseries.timestamp)
            AND nm1.agent_id = network_metrics_timeseries.agent_id
            AND nm1.interface_name = network_metrics_timeseries.interface_name
      )
    GROUP BY time, agent_id, interface_name
    ON CONFLICT (time, agent_id, interface_name) DO UPDATE SET
        bytes_received_avg = EXCLUDED.bytes_received_avg,
        bytes_sent_avg = EXCLUDED.bytes_sent_avg,
        packets_received_avg = EXCLUDED.packets_received_avg,
        packets_sent_avg = EXCLUDED.packets_sent_avg,
        errors_in_sum = EXCLUDED.errors_in_sum,
        errors_out_sum = EXCLUDED.errors_out_sum,
        drops_in_sum = EXCLUDED.drops_in_sum,
        drops_out_sum = EXCLUDED.drops_out_sum,
        row_count = EXCLUDED.row_count;
END;
$$ LANGUAGE plpgsql;

-- Aggregate system_metrics to 1-min
CREATE OR REPLACE FUNCTION aggregate_system_metrics_1min()
RETURNS void AS $$
BEGIN
    INSERT INTO system_metrics_1min (
        time,
        agent_id,
        cpu_usage_avg,
        memory_usage_avg,
        disk_usage_avg,
        load_average_1m_avg,
        load_average_5m_avg,
        load_average_15m_avg,
        swap_usage_avg,
        io_read_bytes_avg,
        io_write_bytes_avg,
        row_count
    )
    SELECT
        time_bucket('1 minute', timestamp) AS time,
        agent_id,
        AVG(cpu_usage) AS cpu_usage_avg,
        AVG(memory_usage) AS memory_usage_avg,
        AVG(disk_usage) AS disk_usage_avg,
        AVG(load_average_1m) AS load_average_1m_avg,
        AVG(load_average_5m) AS load_average_5m_avg,
        AVG(load_average_15m) AS load_average_15m_avg,
        AVG(swap_usage) AS swap_usage_avg,
        AVG(io_read_bytes) AS io_read_bytes_avg,
        AVG(io_write_bytes) AS io_write_bytes_avg,
        COUNT(*) AS row_count
    FROM system_metrics_timeseries
    WHERE timestamp >= NOW() - INTERVAL '2 minutes'
      AND timestamp < time_bucket('1 minute', NOW())
      AND NOT EXISTS (
          SELECT 1 FROM system_metrics_1min sm1
          WHERE sm1.time = time_bucket('1 minute', system_metrics_timeseries.timestamp)
            AND sm1.agent_id = system_metrics_timeseries.agent_id
      )
    GROUP BY time, agent_id
    ON CONFLICT (time, agent_id) DO UPDATE SET
        cpu_usage_avg = EXCLUDED.cpu_usage_avg,
        memory_usage_avg = EXCLUDED.memory_usage_avg,
        disk_usage_avg = EXCLUDED.disk_usage_avg,
        load_average_1m_avg = EXCLUDED.load_average_1m_avg,
        load_average_5m_avg = EXCLUDED.load_average_5m_avg,
        load_average_15m_avg = EXCLUDED.load_average_15m_avg,
        swap_usage_avg = EXCLUDED.swap_usage_avg,
        io_read_bytes_avg = EXCLUDED.io_read_bytes_avg,
        io_write_bytes_avg = EXCLUDED.io_write_bytes_avg,
        row_count = EXCLUDED.row_count;
END;
$$ LANGUAGE plpgsql;

-- Aggregate wireguard_metrics to 1-min
CREATE OR REPLACE FUNCTION aggregate_wireguard_metrics_1min()
RETURNS void AS $$
BEGIN
    INSERT INTO wireguard_metrics_1min (
        time,
        agent_id,
        interface_name,
        peer_public_key,
        bytes_received_avg,
        bytes_sent_avg,
        packets_received_avg,
        packets_sent_avg,
        last_handshake_time,
        endpoint,
        allowed_ips,
        persistent_keepalive_interval,
        row_count
    )
    SELECT
        time_bucket('1 minute', timestamp) AS time,
        agent_id,
        interface_name,
        peer_public_key,
        AVG(bytes_received) AS bytes_received_avg,
        AVG(bytes_sent) AS bytes_sent_avg,
        AVG(packets_received) AS packets_received_avg,
        AVG(packets_sent) AS packets_sent_avg,
        MAX(last_handshake_time) AS last_handshake_time,
        (array_agg(endpoint ORDER BY timestamp DESC))[1] AS endpoint,
        (array_agg(allowed_ips ORDER BY timestamp DESC))[1] AS allowed_ips,
        (array_agg(persistent_keepalive_interval ORDER BY timestamp DESC))[1] AS persistent_keepalive_interval,
        COUNT(*) AS row_count
    FROM wireguard_metrics_timeseries
    WHERE timestamp >= NOW() - INTERVAL '2 minutes'
      AND timestamp < time_bucket('1 minute', NOW())
      AND NOT EXISTS (
          SELECT 1 FROM wireguard_metrics_1min wm1
          WHERE wm1.time = time_bucket('1 minute', wireguard_metrics_timeseries.timestamp)
            AND wm1.agent_id = wireguard_metrics_timeseries.agent_id
            AND wm1.interface_name = wireguard_metrics_timeseries.interface_name
            AND wm1.peer_public_key = wireguard_metrics_timeseries.peer_public_key
      )
    GROUP BY time, agent_id, interface_name, peer_public_key
    ON CONFLICT (time, agent_id, interface_name, peer_public_key) DO UPDATE SET
        bytes_received_avg = EXCLUDED.bytes_received_avg,
        bytes_sent_avg = EXCLUDED.bytes_sent_avg,
        packets_received_avg = EXCLUDED.packets_received_avg,
        packets_sent_avg = EXCLUDED.packets_sent_avg,
        last_handshake_time = EXCLUDED.last_handshake_time,
        endpoint = EXCLUDED.endpoint,
        allowed_ips = EXCLUDED.allowed_ips,
        persistent_keepalive_interval = EXCLUDED.persistent_keepalive_interval,
        row_count = EXCLUDED.row_count;
END;
$$ LANGUAGE plpgsql;

-- Aggregate wireguard_metrics to 5-min
CREATE OR REPLACE FUNCTION aggregate_wireguard_metrics_5min()
RETURNS void AS $$
BEGIN
    INSERT INTO wireguard_metrics_5min (
        time,
        agent_id,
        interface_name,
        peer_public_key,
        bytes_received_avg,
        bytes_sent_avg,
        packets_received_avg,
        packets_sent_avg,
        last_handshake_time,
        endpoint,
        allowed_ips,
        persistent_keepalive_interval,
        row_count
    )
    SELECT
        time_bucket('5 minutes', time) AS time,
        agent_id,
        interface_name,
        peer_public_key,
        AVG(bytes_received_avg) AS bytes_received_avg,
        AVG(bytes_sent_avg) AS bytes_sent_avg,
        AVG(packets_received_avg) AS packets_received_avg,
        AVG(packets_sent_avg) AS packets_sent_avg,
        MAX(last_handshake_time) AS last_handshake_time,
        (array_agg(endpoint ORDER BY time DESC))[1] AS endpoint,
        (array_agg(allowed_ips ORDER BY time DESC))[1] AS allowed_ips,
        (array_agg(persistent_keepalive_interval ORDER BY time DESC))[1] AS persistent_keepalive_interval,
        SUM(row_count) AS row_count
    FROM wireguard_metrics_1min
    WHERE time >= NOW() - INTERVAL '10 minutes'
      AND time < time_bucket('5 minutes', NOW())
      AND NOT EXISTS (
          SELECT 1 FROM wireguard_metrics_5min wm5
          WHERE wm5.time = time_bucket('5 minutes', wireguard_metrics_1min.time)
            AND wm5.agent_id = wireguard_metrics_1min.agent_id
            AND wm5.interface_name = wireguard_metrics_1min.interface_name
            AND wm5.peer_public_key = wireguard_metrics_1min.peer_public_key
      )
    GROUP BY time, agent_id, interface_name, peer_public_key
    ON CONFLICT (time, agent_id, interface_name, peer_public_key) DO UPDATE SET
        bytes_received_avg = EXCLUDED.bytes_received_avg,
        bytes_sent_avg = EXCLUDED.bytes_sent_avg,
        packets_received_avg = EXCLUDED.packets_received_avg,
        packets_sent_avg = EXCLUDED.packets_sent_avg,
        last_handshake_time = EXCLUDED.last_handshake_time,
        endpoint = EXCLUDED.endpoint,
        allowed_ips = EXCLUDED.allowed_ips,
        persistent_keepalive_interval = EXCLUDED.persistent_keepalive_interval,
        row_count = EXCLUDED.row_count;
END;
$$ LANGUAGE plpgsql;

-- ==========================================
-- 4. Schedule Continuous Aggregation Jobs
-- ==========================================

-- Schedule network_metrics 1-min aggregation (every minute)
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM cron.job WHERE jobname = 'aggregate_network_metrics_1min'
    ) THEN
        PERFORM cron.schedule(
            'aggregate_network_metrics_1min',
            '*/1 * * * *',
            'SELECT aggregate_network_metrics_1min()'
        );
    END IF;
END $$;

-- Schedule system_metrics 1-min aggregation (every minute)
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM cron.job WHERE jobname = 'aggregate_system_metrics_1min'
    ) THEN
        PERFORM cron.schedule(
            'aggregate_system_metrics_1min',
            '*/1 * * * *',
            'SELECT aggregate_system_metrics_1min()'
        );
    END IF;
END $$;

-- Schedule wireguard_metrics 1-min aggregation (every minute)
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM cron.job WHERE jobname = 'aggregate_wireguard_metrics_1min'
    ) THEN
        PERFORM cron.schedule(
            'aggregate_wireguard_metrics_1min',
            '*/1 * * * *',
            'SELECT aggregate_wireguard_metrics_1min()'
        );
    END IF;
END $$;

-- Schedule wireguard_metrics 5-min aggregation (every 5 minutes)
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM cron.job WHERE jobname = 'aggregate_wireguard_metrics_5min'
    ) THEN
        PERFORM cron.schedule(
            'aggregate_wireguard_metrics_5min',
            '*/5 * * * *',
            'SELECT aggregate_wireguard_metrics_5min()'
        );
    END IF;
END $$;

COMMIT;

-- ==========================================
-- 5. Verification Queries
-- ==========================================

-- Check all scheduled jobs
SELECT jobid, jobname, schedule, active
FROM cron.job
WHERE jobname LIKE '%aggregate%'
ORDER BY jobname;

-- Check aggregate tables
SELECT
    schemaname,
    tablename,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) as size
FROM pg_tables
WHERE tablename LIKE '%_1min' OR tablename LIKE '%_5min'
ORDER BY tablename;
