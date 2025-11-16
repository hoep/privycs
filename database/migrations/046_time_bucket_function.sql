-- Migration: Create time_bucket function for PostgreSQL (TimescaleDB compatibility)
-- Purpose: Provide time bucketing functionality without TimescaleDB dependency
-- Author: Privycs Infrastructure Team
-- Date: 2025-11-15

-- ============================================================================
-- TIME_BUCKET FUNCTION - PostgreSQL Native Implementation
-- ============================================================================
-- Purpose: Bucket timestamps into intervals (e.g., '1 minute', '5 minutes', '1 hour')
-- Compatible with: TimescaleDB time_bucket() API
-- ============================================================================

CREATE OR REPLACE FUNCTION time_bucket(bucket_width INTERVAL, ts TIMESTAMPTZ)
RETURNS TIMESTAMPTZ AS $$
DECLARE
    epoch_seconds BIGINT;
    bucket_seconds BIGINT;
    bucket_num BIGINT;
BEGIN
    epoch_seconds := EXTRACT(epoch FROM ts)::BIGINT;
    bucket_seconds := EXTRACT(epoch FROM bucket_width)::BIGINT;
    bucket_num := epoch_seconds / bucket_seconds;
    RETURN to_timestamp(bucket_num * bucket_seconds);
END;
$$ LANGUAGE plpgsql IMMUTABLE;

COMMENT ON FUNCTION time_bucket IS 'Bucket timestamps into specified intervals - PostgreSQL native implementation compatible with TimescaleDB API';

-- Overload for TIMESTAMP (without timezone)
CREATE OR REPLACE FUNCTION time_bucket(bucket_width INTERVAL, ts TIMESTAMP)
RETURNS TIMESTAMP AS $$
DECLARE
    epoch_seconds BIGINT;
    bucket_seconds BIGINT;
    bucket_num BIGINT;
BEGIN
    epoch_seconds := EXTRACT(epoch FROM ts)::BIGINT;
    bucket_seconds := EXTRACT(epoch FROM bucket_width)::BIGINT;
    bucket_num := epoch_seconds / bucket_seconds;
    RETURN to_timestamp(bucket_num * bucket_seconds)::TIMESTAMP;
END;
$$ LANGUAGE plpgsql IMMUTABLE;

-- Test function
DO $$
DECLARE
    test_result TIMESTAMPTZ;
BEGIN
    test_result := time_bucket('1 minute', NOW());
    RAISE NOTICE 'time_bucket function test passed: % bucketed to %', NOW(), test_result;
END $$;
