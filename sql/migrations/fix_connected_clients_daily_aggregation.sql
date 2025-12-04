-- ============================================================================
-- Migration: Fix Connected Clients Daily Aggregation Function
-- Date: 2025-12-04
-- Author: Claude Code
-- Issue: Function only aggregated last 2 days, causing permanent data gaps
-- ============================================================================

-- Problem Description:
-- The aggregate_connected_clients_hourly_to_daily() function had a hardcoded
-- 2-day window (NOW() - INTERVAL '2 days'), which meant:
-- 1. If AggregationWorker failed for 3+ days, those days were never aggregated
-- 2. Data gaps appeared in 1M charts (connected clients history)
-- 3. Manual intervention required to backfill missing days

-- Solution:
-- Replace hardcoded window with automatic gap detection:
-- 1. Find last aggregated day from table (MAX(day))
-- 2. Calculate all missing days since then
-- 3. Aggregate only missing days (no duplicate work)
-- 4. Safe to run multiple times (ON CONFLICT handles duplicates)

-- Drop and recreate function with improved logic
CREATE OR REPLACE FUNCTION public.aggregate_connected_clients_hourly_to_daily()
RETURNS TABLE(rows_affected bigint, window_start timestamp with time zone, window_end timestamp with time zone, exec_time_ms double precision)
LANGUAGE plpgsql
AS $function$
DECLARE
    start_time TIMESTAMPTZ;
    end_time TIMESTAMPTZ;
    t_start TIMESTAMP := clock_timestamp();
    affected BIGINT := 0;
    last_aggregated_day DATE;
BEGIN
    -- Find the last day that was aggregated (or start from 30 days ago if table is empty)
    -- This ensures we catch up on ALL missing days, not just the last 2
    SELECT COALESCE(MAX(day)::date, (NOW() - INTERVAL '30 days')::date)
    INTO last_aggregated_day
    FROM connected_clients_daily;

    -- Start from the day AFTER the last aggregated day
    -- This prevents re-aggregating already completed days
    start_time := date_trunc('day', last_aggregated_day + INTERVAL '1 day');

    -- End at TODAY (not including today, as the day is not yet complete)
    -- At midnight, "today" becomes aggregatable as "yesterday"
    end_time := date_trunc('day', NOW());

    -- Only run aggregation if there are missing days (start_time < end_time)
    -- This prevents unnecessary work when called multiple times per day
    IF start_time < end_time THEN
        INSERT INTO connected_clients_daily (day, connected_clients)
        SELECT
            date_trunc('day', hour) as day,
            MAX(connected_clients)::int as connected_clients
        FROM connected_clients_hourly_v2
        WHERE hour >= start_time AND hour < end_time
        GROUP BY day
        ON CONFLICT (day) DO UPDATE SET
            connected_clients = GREATEST(connected_clients_daily.connected_clients, EXCLUDED.connected_clients),
            last_updated = NOW();

        GET DIAGNOSTICS affected = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT affected, start_time, end_time, EXTRACT(MILLISECONDS FROM clock_timestamp() - t_start)::FLOAT;
END;
$function$;

-- Add helpful documentation comment
COMMENT ON FUNCTION aggregate_connected_clients_hourly_to_daily() IS
'Aggregates hourly connected clients data to daily granularity.
Automatically detects missing days since last aggregation and fills all gaps.
Safe to run multiple times - uses ON CONFLICT to prevent duplicates.
Called by AggregationWorker at midnight daily.
Can be manually executed to backfill historical data: SELECT * FROM aggregate_connected_clients_hourly_to_daily();';

-- Verification: Check that function compiles correctly
DO $$
DECLARE
    result RECORD;
BEGIN
    -- Test function execution (should return 0 rows if no gaps)
    SELECT * INTO result FROM aggregate_connected_clients_hourly_to_daily();

    -- Log result
    RAISE NOTICE 'Function test completed: % rows affected, window: % to %, execution time: % ms',
        result.rows_affected, result.window_start, result.window_end, result.exec_time_ms;

    -- Verify recent data exists
    IF NOT EXISTS (SELECT 1 FROM connected_clients_daily WHERE day >= NOW() - INTERVAL '7 days' LIMIT 1) THEN
        RAISE WARNING 'No recent data in connected_clients_daily - check hourly aggregation';
    END IF;
END $$;

-- Success message
SELECT
    'Migration completed successfully' as status,
    'Function improved to auto-detect and fill missing days' as improvement,
    'Next run: Midnight tonight (AggregationWorker)' as schedule,
    'Manual backfill: SELECT * FROM aggregate_connected_clients_hourly_to_daily()' as manual_run;
