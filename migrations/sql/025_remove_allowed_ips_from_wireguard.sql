-- Migration 025: Remove allowed_ips Column from WireGuard Metrics Tables
-- Purpose: Remove unused allowed_ips column that exists in aggregated tables but not in source
-- Created: 2025-10-31
--
-- PROBLEM: allowed_ips column exists in wireguard_metrics_{1min,5min,hourly} but:
--          1. Does NOT exist in source table wireguard_metrics_timeseries
--          2. Is always empty (ARRAY[]::TEXT[])
--          3. Adds unnecessary complexity to aggregation functions
--          4. Causes array aggregation type mismatches
--
-- SOLUTION: Remove allowed_ips from all WireGuard aggregation tables
--
-- IMPACT: Zero data loss (all values are empty arrays anyway)

BEGIN;

-- ============================================================================
-- STEP 1: Remove allowed_ips from wireguard_metrics_1min
-- ============================================================================

ALTER TABLE wireguard_metrics_1min
    DROP COLUMN IF EXISTS allowed_ips;

COMMENT ON TABLE wireguard_metrics_1min IS
    'WireGuard metrics aggregated to 1-minute intervals - allowed_ips removed (was always empty)';

-- ============================================================================
-- STEP 2: Remove allowed_ips from wireguard_metrics_5min
-- ============================================================================

ALTER TABLE wireguard_metrics_5min
    DROP COLUMN IF EXISTS allowed_ips;

COMMENT ON TABLE wireguard_metrics_5min IS
    'WireGuard metrics aggregated to 5-minute intervals - allowed_ips removed (was always empty)';

-- ============================================================================
-- STEP 3: Remove allowed_ips from wireguard_metrics_hourly
-- ============================================================================

ALTER TABLE wireguard_metrics_hourly
    DROP COLUMN IF EXISTS allowed_ips;

COMMENT ON TABLE wireguard_metrics_hourly IS
    'WireGuard metrics aggregated to hourly intervals - allowed_ips removed (was always empty)';

-- ============================================================================
-- STEP 4: Update aggregate_wireguard_to_1min function
-- ============================================================================

-- Remove allowed_ips from Migration 021 function
CREATE OR REPLACE FUNCTION aggregate_wireguard_to_1min()
RETURNS TABLE(
    rows_aggregated BIGINT,
    window_start TIMESTAMPTZ,
    window_end TIMESTAMPTZ,
    execution_time_ms NUMERIC
) AS $$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_window_start TIMESTAMPTZ;
    v_window_end TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();

    -- Calculate time windows with 1-minute safety buffer
    v_window_end := date_trunc('minute', NOW() - INTERVAL '1 minute');
    v_window_start := v_window_end - INTERVAL '2 minutes';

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
        persistent_keepalive_interval,
        row_count
    )
    SELECT
        date_trunc('minute', time) AS time,
        agent_id,
        interface_name,
        peer_public_key,
        AVG(rx_bytes) AS bytes_received_avg,
        AVG(tx_bytes) AS bytes_sent_avg,
        AVG(0) AS packets_received_avg,
        AVG(0) AS packets_sent_avg,
        MAX(time - (last_handshake_seconds_ago || ' seconds')::INTERVAL) AS last_handshake_time,
        MAX(''::TEXT) AS endpoint,
        0 AS persistent_keepalive_interval,
        COUNT(*) AS row_count
    FROM wireguard_metrics_timeseries
    WHERE time >= v_window_start
      AND time < v_window_end
      AND peer_public_key IS NOT NULL
    GROUP BY
        date_trunc('minute', time),
        agent_id,
        interface_name,
        peer_public_key
    ON CONFLICT (time, agent_id, interface_name, peer_public_key)
    DO UPDATE SET
        bytes_received_avg = (wireguard_metrics_1min.bytes_received_avg * wireguard_metrics_1min.row_count + EXCLUDED.bytes_received_avg * EXCLUDED.row_count) / (wireguard_metrics_1min.row_count + EXCLUDED.row_count),
        bytes_sent_avg = (wireguard_metrics_1min.bytes_sent_avg * wireguard_metrics_1min.row_count + EXCLUDED.bytes_sent_avg * EXCLUDED.row_count) / (wireguard_metrics_1min.row_count + EXCLUDED.row_count),
        row_count = wireguard_metrics_1min.row_count + EXCLUDED.row_count;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;

    RETURN QUERY SELECT
        v_rows_inserted,
        v_window_start,
        v_window_end,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_wireguard_to_1min() IS
'Non-blocking time-window aggregation for WireGuard metrics (timeseries → 1min).
Updated to remove allowed_ips column.';

COMMIT;

-- ============================================================================
-- VERIFICATION
-- ============================================================================

-- Verify allowed_ips column is removed from all tables
SELECT
    table_name,
    column_name
FROM information_schema.columns
WHERE table_name IN ('wireguard_metrics_1min', 'wireguard_metrics_5min', 'wireguard_metrics_hourly')
  AND column_name = 'allowed_ips';

-- Should return 0 rows

-- ============================================================================
-- MIGRATION SUMMARY
-- ============================================================================
--
-- Removed Columns:
-- 1. wireguard_metrics_1min.allowed_ips (was always empty array)
-- 2. wireguard_metrics_5min.allowed_ips (was always empty array)
-- 3. wireguard_metrics_hourly.allowed_ips (was always empty array)
--
-- Updated Functions:
-- 1. aggregate_wireguard_to_1min() - removed allowed_ips from INSERT
--
-- Result: Simplified schema, removed array aggregation complexity
--
