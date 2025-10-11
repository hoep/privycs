-- Migration: Enable TimescaleDB Hypertable for CrowdSec Metrics
-- Description: Converts crowdsec_metrics to TimescaleDB hypertable for efficient time-series queries
-- Created: 2025-10-11

-- Convert crowdsec_metrics to hypertable
-- This enables time_bucket aggregation and automatic partitioning
DO $$
BEGIN
    -- Check if TimescaleDB extension is available
    IF EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'timescaledb') THEN
        -- Check if table is already a hypertable
        IF NOT EXISTS (
            SELECT 1 FROM timescaledb_information.hypertables
            WHERE hypertable_name = 'crowdsec_metrics'
        ) THEN
            -- Convert to hypertable
            PERFORM create_hypertable(
                'crowdsec_metrics',
                'time',
                if_not_exists => TRUE,
                chunk_time_interval => INTERVAL '1 day'
            );

            RAISE NOTICE 'crowdsec_metrics table converted to hypertable';
        ELSE
            RAISE NOTICE 'crowdsec_metrics is already a hypertable';
        END IF;
    ELSE
        RAISE NOTICE 'TimescaleDB extension not available, skipping hypertable conversion';
    END IF;
END $$;

-- Add retention policy: keep detailed metrics for 90 days
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'timescaledb') THEN
        -- Remove existing policy if any
        BEGIN
            PERFORM remove_retention_policy('crowdsec_metrics', if_exists => true);
        EXCEPTION WHEN OTHERS THEN
            NULL;
        END;

        -- Add 90-day retention policy
        PERFORM add_retention_policy('crowdsec_metrics', INTERVAL '90 days', if_not_exists => true);

        RAISE NOTICE 'Added 90-day retention policy for crowdsec_metrics';
    END IF;
END $$;

COMMENT ON TABLE crowdsec_metrics IS 'Time-series CrowdSec metrics with 90-day retention (TimescaleDB hypertable)';
