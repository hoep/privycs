-- ================================================================================================
-- PRIVYCS METRICS AGGREGATION BACKFILL
-- ================================================================================================
-- Purpose: Delete old aggregated data and reaggregate from raw tables using new delta logic
-- ================================================================================================

-- ================================================================================================
-- 1. DELETE OLD AGGREGATED DATA
-- ================================================================================================

\echo 'Deleting old aggregated data from peer_traffic_metrics tables...'

DELETE FROM peer_traffic_metrics_daily;
DELETE FROM peer_traffic_metrics_hourly;
DELETE FROM peer_traffic_metrics_5min;
DELETE FROM peer_traffic_metrics_1min;

\echo 'Deleted peer_traffic_metrics aggregated data.'

\echo 'Deleting old aggregated data from security_metrics_common tables...'

DELETE FROM security_metrics_common_5min;
DELETE FROM security_metrics_common_1min;

\echo 'Deleted security_metrics_common aggregated data.'

-- ================================================================================================
-- 2. REAGGREGATE FROM RAW DATA
-- ================================================================================================

\echo 'Starting backfill aggregation...'
\echo 'This will process ALL historical data. It may take several minutes.'
\echo ''

-- ================================================================================================
-- 2.1 PEER TRAFFIC METRICS BACKFILL
-- ================================================================================================

\echo 'Backfilling peer_traffic_metrics_1min from raw data...'

-- Get time range from raw table
DO $$
DECLARE
    v_min_time TIMESTAMPTZ;
    v_max_time TIMESTAMPTZ;
    v_current_time TIMESTAMPTZ;
    v_batch_end TIMESTAMPTZ;
    v_rows_inserted BIGINT;
    v_total_rows BIGINT := 0;
    v_batch_count INT := 0;
BEGIN
    -- Find time range in raw table
    SELECT MIN(timestamp), MAX(timestamp)
    INTO v_min_time, v_max_time
    FROM peer_traffic_metrics;

    IF v_min_time IS NULL THEN
        RAISE NOTICE 'No data in peer_traffic_metrics table. Skipping backfill.';
        RETURN;
    END IF;

    -- Truncate to minute boundaries
    v_min_time := date_trunc('minute', v_min_time);
    v_max_time := date_trunc('minute', v_max_time);

    RAISE NOTICE 'Processing peer_traffic_metrics from % to %', v_min_time, v_max_time;

    -- Process in 1-hour batches to avoid memory issues
    v_current_time := v_min_time;
    WHILE v_current_time <= v_max_time LOOP
        v_batch_end := v_current_time + INTERVAL '1 hour';
        v_batch_count := v_batch_count + 1;

        -- Aggregate 1min with counter reset detection
        INSERT INTO peer_traffic_metrics_1min (
            time, agent_id, interface_name, peer_public_key,
            rx_bytes, tx_bytes,
            connected_ip, last_handshake, is_connected
        )
        WITH ordered_data AS (
            SELECT
                timestamp,
                agent_id,
                interface_name,
                peer_public_key,
                rx_bytes,
                tx_bytes,
                connected_ip,
                last_handshake,
                is_connected,
                LAG(rx_bytes) OVER (PARTITION BY agent_id, interface_name, peer_public_key ORDER BY timestamp) as prev_rx,
                LAG(tx_bytes) OVER (PARTITION BY agent_id, interface_name, peer_public_key ORDER BY timestamp) as prev_tx
            FROM peer_traffic_metrics
            WHERE timestamp >= v_current_time AND timestamp < v_batch_end
        ),
        delta_data AS (
            SELECT
                date_trunc('minute', timestamp) AS time,
                agent_id,
                interface_name,
                peer_public_key,
                CASE
                    WHEN prev_rx IS NULL THEN 0
                    WHEN rx_bytes < prev_rx THEN rx_bytes
                    ELSE rx_bytes - prev_rx
                END AS rx_delta,
                CASE
                    WHEN prev_tx IS NULL THEN 0
                    WHEN tx_bytes < prev_tx THEN tx_bytes
                    ELSE tx_bytes - prev_tx
                END AS tx_delta,
                connected_ip,
                last_handshake,
                is_connected,
                ROW_NUMBER() OVER (PARTITION BY date_trunc('minute', timestamp), agent_id, interface_name, peer_public_key ORDER BY timestamp DESC) as rn
            FROM ordered_data
        )
        SELECT
            time,
            agent_id,
            interface_name,
            peer_public_key,
            SUM(rx_delta) AS rx_bytes,
            SUM(tx_delta) AS tx_bytes,
            (array_agg(connected_ip ORDER BY rn))[1] AS connected_ip,
            MAX(last_handshake) AS last_handshake,
            (array_agg(is_connected ORDER BY rn))[1] AS is_connected
        FROM delta_data
        GROUP BY time, agent_id, interface_name, peer_public_key
        ON CONFLICT (time, agent_id, interface_name, peer_public_key) DO UPDATE SET
            rx_bytes = EXCLUDED.rx_bytes,
            tx_bytes = EXCLUDED.tx_bytes,
            connected_ip = EXCLUDED.connected_ip,
            last_handshake = EXCLUDED.last_handshake,
            is_connected = EXCLUDED.is_connected;

        GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
        v_total_rows := v_total_rows + v_rows_inserted;

        IF v_batch_count % 10 = 0 THEN
            RAISE NOTICE 'Processed % batches, % total rows inserted', v_batch_count, v_total_rows;
        END IF;

        v_current_time := v_batch_end;
    END LOOP;

    RAISE NOTICE 'Completed peer_traffic_metrics_1min backfill: % rows in % batches', v_total_rows, v_batch_count;
END $$;

\echo 'Backfilling peer_traffic_metrics_5min from 1min data...'

INSERT INTO peer_traffic_metrics_5min (
    time, agent_id, interface_name, peer_public_key,
    rx_bytes, tx_bytes,
    connected_ip, last_handshake, is_connected
)
SELECT
    date_trunc('hour', time) + (FLOOR(EXTRACT(MINUTE FROM time) / 5) * INTERVAL '5 minutes') AS time,
    agent_id,
    interface_name,
    peer_public_key,
    SUM(rx_bytes) AS rx_bytes,
    SUM(tx_bytes) AS tx_bytes,
    (array_agg(connected_ip ORDER BY time DESC))[1] AS connected_ip,
    MAX(last_handshake) AS last_handshake,
    (array_agg(is_connected ORDER BY time DESC))[1] AS is_connected
FROM peer_traffic_metrics_1min
GROUP BY date_trunc('hour', time) + (FLOOR(EXTRACT(MINUTE FROM time) / 5) * INTERVAL '5 minutes'),
         agent_id, interface_name, peer_public_key
ON CONFLICT (time, agent_id, interface_name, peer_public_key) DO UPDATE SET
    rx_bytes = EXCLUDED.rx_bytes,
    tx_bytes = EXCLUDED.tx_bytes,
    connected_ip = EXCLUDED.connected_ip,
    last_handshake = EXCLUDED.last_handshake,
    is_connected = EXCLUDED.is_connected;

\echo 'Backfilling peer_traffic_metrics_hourly from 5min data...'

INSERT INTO peer_traffic_metrics_hourly (
    time, agent_id, interface_name, peer_public_key,
    rx_bytes, tx_bytes,
    connected_ip, last_handshake, is_connected
)
SELECT
    date_trunc('hour', time) AS time,
    agent_id,
    interface_name,
    peer_public_key,
    SUM(rx_bytes) AS rx_bytes,
    SUM(tx_bytes) AS tx_bytes,
    (array_agg(connected_ip ORDER BY time DESC))[1] AS connected_ip,
    MAX(last_handshake) AS last_handshake,
    (array_agg(is_connected ORDER BY time DESC))[1] AS is_connected
FROM peer_traffic_metrics_5min
GROUP BY date_trunc('hour', time), agent_id, interface_name, peer_public_key
ON CONFLICT (time, agent_id, interface_name, peer_public_key) DO UPDATE SET
    rx_bytes = EXCLUDED.rx_bytes,
    tx_bytes = EXCLUDED.tx_bytes,
    connected_ip = EXCLUDED.connected_ip,
    last_handshake = EXCLUDED.last_handshake,
    is_connected = EXCLUDED.is_connected;

\echo 'Peer traffic metrics backfill complete.'

-- ================================================================================================
-- 2.2 SECURITY METRICS COMMON BACKFILL
-- ================================================================================================

\echo 'Backfilling security_metrics_common_1min from raw data...'

DO $$
DECLARE
    v_min_time TIMESTAMPTZ;
    v_max_time TIMESTAMPTZ;
    v_current_time TIMESTAMPTZ;
    v_batch_end TIMESTAMPTZ;
    v_rows_inserted BIGINT;
    v_total_rows BIGINT := 0;
    v_batch_count INT := 0;
BEGIN
    SELECT MIN(timestamp), MAX(timestamp)
    INTO v_min_time, v_max_time
    FROM security_metrics_common;

    IF v_min_time IS NULL THEN
        RAISE NOTICE 'No data in security_metrics_common table. Skipping backfill.';
        RETURN;
    END IF;

    v_min_time := date_trunc('minute', v_min_time);
    v_max_time := date_trunc('minute', v_max_time);

    RAISE NOTICE 'Processing security_metrics_common from % to %', v_min_time, v_max_time;

    v_current_time := v_min_time;
    WHILE v_current_time <= v_max_time LOOP
        v_batch_end := v_current_time + INTERVAL '1 hour';
        v_batch_count := v_batch_count + 1;

        INSERT INTO security_metrics_common_1min (
            time, agent_id, source,
            alerts_generated,
            events_processed_total, events_processed_ok, events_processed_failed,
            processing_success_rate, memory_usage_mb, cpu_usage_percent,
            active_threats, block_decisions_total, collection_duration_ms
        )
        WITH ordered_data AS (
            SELECT
                timestamp,
                agent_id,
                source,
                alerts_generated,
                events_processed_total,
                events_processed_ok,
                events_processed_failed,
                processing_success_rate,
                memory_usage_mb,
                cpu_usage_percent,
                active_threats,
                block_decisions_total,
                collection_duration_ms,
                LAG(events_processed_total) OVER (PARTITION BY agent_id, source ORDER BY timestamp) as prev_total,
                LAG(events_processed_ok) OVER (PARTITION BY agent_id, source ORDER BY timestamp) as prev_ok,
                LAG(events_processed_failed) OVER (PARTITION BY agent_id, source ORDER BY timestamp) as prev_failed
            FROM security_metrics_common
            WHERE timestamp >= v_current_time AND timestamp < v_batch_end
        ),
        delta_data AS (
            SELECT
                date_trunc('minute', timestamp) AS time,
                agent_id,
                source,
                alerts_generated,
                CASE
                    WHEN prev_total IS NULL THEN 0
                    WHEN events_processed_total < prev_total THEN events_processed_total
                    ELSE events_processed_total - prev_total
                END AS events_total_delta,
                CASE
                    WHEN prev_ok IS NULL THEN 0
                    WHEN events_processed_ok < prev_ok THEN events_processed_ok
                    ELSE events_processed_ok - prev_ok
                END AS events_ok_delta,
                CASE
                    WHEN prev_failed IS NULL THEN 0
                    WHEN events_processed_failed < prev_failed THEN events_processed_failed
                    ELSE events_processed_failed - prev_failed
                END AS events_failed_delta,
                processing_success_rate,
                memory_usage_mb,
                cpu_usage_percent,
                active_threats,
                block_decisions_total,
                collection_duration_ms
            FROM ordered_data
        )
        SELECT
            time,
            agent_id,
            source,
            MAX(alerts_generated) AS alerts_generated,
            SUM(events_total_delta) AS events_processed_total,
            SUM(events_ok_delta) AS events_processed_ok,
            SUM(events_failed_delta) AS events_processed_failed,
            AVG(processing_success_rate) AS processing_success_rate,
            AVG(memory_usage_mb) AS memory_usage_mb,
            AVG(cpu_usage_percent) AS cpu_usage_percent,
            MAX(active_threats) AS active_threats,
            MAX(block_decisions_total) AS block_decisions_total,
            AVG(collection_duration_ms) AS collection_duration_ms
        FROM delta_data
        GROUP BY time, agent_id, source
        ON CONFLICT (time, agent_id, source) DO UPDATE SET
            alerts_generated = EXCLUDED.alerts_generated,
            events_processed_total = EXCLUDED.events_processed_total,
            events_processed_ok = EXCLUDED.events_processed_ok,
            events_processed_failed = EXCLUDED.events_processed_failed,
            processing_success_rate = EXCLUDED.processing_success_rate,
            memory_usage_mb = EXCLUDED.memory_usage_mb,
            cpu_usage_percent = EXCLUDED.cpu_usage_percent,
            active_threats = EXCLUDED.active_threats,
            block_decisions_total = EXCLUDED.block_decisions_total,
            collection_duration_ms = EXCLUDED.collection_duration_ms;

        GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
        v_total_rows := v_total_rows + v_rows_inserted;

        IF v_batch_count % 10 = 0 THEN
            RAISE NOTICE 'Processed % batches, % total rows inserted', v_batch_count, v_total_rows;
        END IF;

        v_current_time := v_batch_end;
    END LOOP;

    RAISE NOTICE 'Completed security_metrics_common_1min backfill: % rows in % batches', v_total_rows, v_batch_count;
END $$;

\echo 'Backfilling security_metrics_common_5min from 1min data...'

INSERT INTO security_metrics_common_5min (
    time, agent_id, source,
    alerts_generated,
    events_processed_total, events_processed_ok, events_processed_failed,
    processing_success_rate, memory_usage_mb, cpu_usage_percent,
    active_threats, block_decisions_total, collection_duration_ms
)
SELECT
    date_trunc('hour', time) + (FLOOR(EXTRACT(MINUTE FROM time) / 5) * INTERVAL '5 minutes') AS time,
    agent_id,
    source,
    MAX(alerts_generated) AS alerts_generated,
    SUM(events_processed_total) AS events_processed_total,
    SUM(events_processed_ok) AS events_processed_ok,
    SUM(events_processed_failed) AS events_processed_failed,
    AVG(processing_success_rate) AS processing_success_rate,
    AVG(memory_usage_mb) AS memory_usage_mb,
    AVG(cpu_usage_percent) AS cpu_usage_percent,
    MAX(active_threats) AS active_threats,
    MAX(block_decisions_total) AS block_decisions_total,
    AVG(collection_duration_ms) AS collection_duration_ms
FROM security_metrics_common_1min
GROUP BY date_trunc('hour', time) + (FLOOR(EXTRACT(MINUTE FROM time) / 5) * INTERVAL '5 minutes'),
         agent_id, source
ON CONFLICT (time, agent_id, source) DO UPDATE SET
    alerts_generated = EXCLUDED.alerts_generated,
    events_processed_total = EXCLUDED.events_processed_total,
    events_processed_ok = EXCLUDED.events_processed_ok,
    events_processed_failed = EXCLUDED.events_processed_failed,
    processing_success_rate = EXCLUDED.processing_success_rate,
    memory_usage_mb = EXCLUDED.memory_usage_mb,
    cpu_usage_percent = EXCLUDED.cpu_usage_percent,
    active_threats = EXCLUDED.active_threats,
    block_decisions_total = EXCLUDED.block_decisions_total,
    collection_duration_ms = EXCLUDED.collection_duration_ms;

\echo 'Security metrics common backfill complete.'

-- ================================================================================================
-- 3. VERIFICATION QUERIES
-- ================================================================================================

\echo ''
\echo '================================================================================================'
\echo 'BACKFILL COMPLETE - VERIFICATION'
\echo '================================================================================================'
\echo ''

\echo 'Row counts in peer_traffic_metrics tables:'
SELECT 'peer_traffic_metrics_1min' as table_name, COUNT(*) as row_count FROM peer_traffic_metrics_1min
UNION ALL
SELECT 'peer_traffic_metrics_5min', COUNT(*) FROM peer_traffic_metrics_5min
UNION ALL
SELECT 'peer_traffic_metrics_hourly', COUNT(*) FROM peer_traffic_metrics_hourly
ORDER BY table_name;

\echo ''
\echo 'Row counts in security_metrics_common tables:'
SELECT 'security_metrics_common_1min' as table_name, COUNT(*) as row_count FROM security_metrics_common_1min
UNION ALL
SELECT 'security_metrics_common_5min', COUNT(*) FROM security_metrics_common_5min
ORDER BY table_name;

\echo ''
\echo 'Sample peer traffic data (latest 5 minutes):'
SELECT
    time,
    peer_public_key,
    rx_bytes,
    tx_bytes
FROM peer_traffic_metrics_1min
WHERE agent_id = 'agent-privycs-dev'
ORDER BY time DESC
LIMIT 10;

\echo ''
\echo '================================================================================================'
\echo 'BACKFILL SCRIPT COMPLETE'
\echo '================================================================================================'
