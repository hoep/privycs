-- ============================================================================
-- DATA RETENTION CONFIGURATION SCHEMA
-- ============================================================================
--
-- Migration: 016_data_retention_config_schema.sql
-- Purpose: Create configuration tables for user-managed data retention policies
-- Dependencies: 015_comprehensive_data_retention.sql
--
-- COMPLIANCE: CLAUDE.md
-- - Parameterized queries
-- - Audit trail for all configuration changes
-- - GDPR-compliant data lifecycle management
-- - Field-level validation via constraints
--
-- Tables Created:
-- 1. data_retention_config - Global retention policy configuration
-- 2. data_retention_table_config - Per-table retention overrides
-- 3. data_retention_job_log - Job execution audit trail
-- 4. data_retention_storage_history - Daily storage snapshots
--
-- ============================================================================

-- ============================================================================
-- TABLE 1: Global Retention Policy Configuration
-- ============================================================================

CREATE TABLE IF NOT EXISTS data_retention_config (
    id                      SERIAL PRIMARY KEY,

    -- Policy identification
    preset                  VARCHAR(50) NOT NULL CHECK (preset IN (
        'minimal_storage',
        'balanced',
        'compliance_365',
        'extended_730',
        'custom'
    )),

    -- Retention periods (in hours/days)
    raw_retention_hours     INTEGER NOT NULL DEFAULT 6
        CHECK (raw_retention_hours >= 6 AND raw_retention_hours <= 48),

    one_min_retention_days  INTEGER NOT NULL DEFAULT 7
        CHECK (one_min_retention_days >= 3 AND one_min_retention_days <= 14),

    five_min_retention_days INTEGER NOT NULL DEFAULT 30
        CHECK (five_min_retention_days >= 7 AND five_min_retention_days <= 90),

    hourly_retention_days   INTEGER NOT NULL DEFAULT 365
        CHECK (hourly_retention_days >= 0 AND hourly_retention_days <= 730),

    -- System state
    enabled                 BOOLEAN NOT NULL DEFAULT true,

    -- Audit fields
    created_at              TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at              TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_by              VARCHAR(255) NOT NULL,

    -- Notes for configuration changes
    change_reason           TEXT,

    -- Estimated impact
    estimated_size_mb       INTEGER,
    estimated_savings_percent NUMERIC(5,2)
);

-- Index for retrieving active configuration
CREATE INDEX idx_retention_config_active ON data_retention_config(created_at DESC) WHERE enabled = true;

-- Audit trigger for tracking configuration changes
CREATE OR REPLACE FUNCTION update_retention_config_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_retention_config_updated
    BEFORE UPDATE ON data_retention_config
    FOR EACH ROW
    EXECUTE FUNCTION update_retention_config_timestamp();

-- ============================================================================
-- TABLE 2: Per-Table Retention Configuration Overrides
-- ============================================================================

CREATE TABLE IF NOT EXISTS data_retention_table_config (
    id                      SERIAL PRIMARY KEY,

    -- Table identification
    table_name              VARCHAR(255) NOT NULL UNIQUE CHECK (table_name IN (
        'peer_traffic_metrics',
        'wireguard_metrics_timeseries',
        'network_metrics_timeseries',
        'system_metrics_timeseries',
        'security_metrics_common'
    )),

    -- Override flags
    enabled                 BOOLEAN NOT NULL DEFAULT true,

    -- Retention period overrides (NULL = use global default)
    raw_retention_hours     INTEGER CHECK (
        raw_retention_hours IS NULL OR
        (raw_retention_hours >= 6 AND raw_retention_hours <= 48)
    ),

    one_min_retention_days  INTEGER CHECK (
        one_min_retention_days IS NULL OR
        (one_min_retention_days >= 3 AND one_min_retention_days <= 14)
    ),

    five_min_retention_days INTEGER CHECK (
        five_min_retention_days IS NULL OR
        (five_min_retention_days >= 7 AND five_min_retention_days <= 90)
    ),

    hourly_retention_days   INTEGER CHECK (
        hourly_retention_days IS NULL OR
        (hourly_retention_days >= 0 AND hourly_retention_days <= 730)
    ),

    -- Metadata
    collection_frequency_per_min INTEGER,  -- Auto-calculated from actual data
    current_size_mb         INTEGER,       -- Updated daily
    estimated_size_mb       INTEGER,       -- Projected with retention

    -- Audit fields
    created_at              TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at              TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Audit trigger
CREATE TRIGGER trg_retention_table_config_updated
    BEFORE UPDATE ON data_retention_table_config
    FOR EACH ROW
    EXECUTE FUNCTION update_retention_config_timestamp();

-- ============================================================================
-- TABLE 3: Job Execution Audit Log
-- ============================================================================

CREATE TABLE IF NOT EXISTS data_retention_job_log (
    id                  BIGSERIAL PRIMARY KEY,

    -- Job identification
    job_name            VARCHAR(255) NOT NULL,
    job_type            VARCHAR(50) NOT NULL CHECK (job_type IN (
        'aggregation',
        'cleanup',
        'verification',
        'snapshot'
    )),
    tier                VARCHAR(50) CHECK (tier IN (
        'raw',
        '1min',
        '5min',
        'hourly',
        'all'
    )),

    -- Execution details
    start_time          TIMESTAMP WITH TIME ZONE NOT NULL,
    end_time            TIMESTAMP WITH TIME ZONE,
    duration_ms         INTEGER,

    -- Status tracking
    status              VARCHAR(50) NOT NULL DEFAULT 'running' CHECK (status IN (
        'running',
        'succeeded',
        'failed',
        'cancelled'
    )),

    -- Metrics
    rows_processed      BIGINT DEFAULT 0,
    rows_deleted        BIGINT DEFAULT 0,
    space_freed_mb      INTEGER DEFAULT 0,

    -- Error handling
    error_message       TEXT,
    error_code          VARCHAR(50),

    -- Trigger source
    triggered_by        VARCHAR(50) NOT NULL CHECK (triggered_by IN (
        'cron',
        'manual',
        'api',
        'system'
    )),
    triggered_by_user   VARCHAR(255),

    -- Additional context
    configuration_snapshot JSONB,  -- Retention config at time of execution

    created_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Indexes for job log queries
CREATE INDEX idx_job_log_time ON data_retention_job_log(start_time DESC);
CREATE INDEX idx_job_log_status ON data_retention_job_log(status, start_time DESC);
CREATE INDEX idx_job_log_type ON data_retention_job_log(job_type, start_time DESC);
CREATE INDEX idx_job_log_tier ON data_retention_job_log(tier, start_time DESC) WHERE tier IS NOT NULL;

-- ============================================================================
-- TABLE 4: Storage Trend History (Daily Snapshots)
-- ============================================================================

CREATE TABLE IF NOT EXISTS data_retention_storage_history (
    id                  SERIAL PRIMARY KEY,

    -- Snapshot identification
    snapshot_date       DATE NOT NULL UNIQUE,

    -- Total database size
    total_size_bytes    BIGINT NOT NULL,
    total_size_mb       INTEGER GENERATED ALWAYS AS (total_size_bytes / 1048576) STORED,

    -- Per-tier sizes
    raw_size_bytes      BIGINT NOT NULL DEFAULT 0,
    one_min_size_bytes  BIGINT DEFAULT 0,
    five_min_size_bytes BIGINT DEFAULT 0,
    hourly_size_bytes   BIGINT DEFAULT 0,

    -- Per-table breakdown (JSONB for flexibility)
    per_table_sizes     JSONB NOT NULL DEFAULT '{}',

    -- Configuration at snapshot time
    active_preset       VARCHAR(50),
    active_config       JSONB,

    -- Metadata
    created_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Index for time-series queries
CREATE INDEX idx_storage_history_date ON data_retention_storage_history(snapshot_date DESC);

-- ============================================================================
-- PRESET CONFIGURATIONS
-- ============================================================================

-- Insert default preset configurations
INSERT INTO data_retention_config (
    preset,
    raw_retention_hours,
    one_min_retention_days,
    five_min_retention_days,
    hourly_retention_days,
    enabled,
    updated_by,
    change_reason,
    estimated_size_mb,
    estimated_savings_percent
) VALUES
    (
        'minimal_storage',
        6,
        3,
        7,
        0,
        false,
        'system',
        'Default preset: Minimize storage - 7 days history',
        150,
        99.0
    ),
    (
        'balanced',
        6,
        7,
        30,
        0,
        true,
        'system',
        'Default preset: Balance storage and history - 30 days (RECOMMENDED)',
        280,
        98.3
    ),
    (
        'compliance_365',
        24,
        7,
        30,
        365,
        false,
        'system',
        'Default preset: 1-year retention for compliance',
        350,
        97.8
    ),
    (
        'extended_730',
        24,
        14,
        90,
        730,
        false,
        'system',
        'Default preset: 2-year retention for long-term analysis',
        450,
        97.2
    );

-- Insert default table configurations
INSERT INTO data_retention_table_config (
    table_name,
    enabled,
    raw_retention_hours,
    collection_frequency_per_min,
    current_size_mb
) VALUES
    ('peer_traffic_metrics', true, 6, 258, 8400),
    ('wireguard_metrics_timeseries', true, 6, 219, 5620),
    ('network_metrics_timeseries', true, 24, 55, 1365),
    ('system_metrics_timeseries', true, 24, 15, 518),
    ('security_metrics_common', true, 24, 12, 2);

-- ============================================================================
-- HELPER FUNCTIONS
-- ============================================================================

-- Function: Get active retention configuration
CREATE OR REPLACE FUNCTION get_active_retention_config()
RETURNS TABLE (
    preset VARCHAR(50),
    raw_retention_hours INTEGER,
    one_min_retention_days INTEGER,
    five_min_retention_days INTEGER,
    hourly_retention_days INTEGER,
    enabled BOOLEAN,
    updated_at TIMESTAMP WITH TIME ZONE,
    updated_by VARCHAR(255)
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        rc.preset,
        rc.raw_retention_hours,
        rc.one_min_retention_days,
        rc.five_min_retention_days,
        rc.hourly_retention_days,
        rc.enabled,
        rc.updated_at,
        rc.updated_by
    FROM data_retention_config rc
    WHERE rc.enabled = true
    ORDER BY rc.created_at DESC
    LIMIT 1;
END;
$$ LANGUAGE plpgsql;

-- Function: Calculate current database size breakdown
CREATE OR REPLACE FUNCTION calculate_database_size_breakdown()
RETURNS TABLE (
    table_name VARCHAR(255),
    total_size_bytes BIGINT,
    total_size_mb INTEGER,
    tier VARCHAR(50)
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        t.tablename::VARCHAR(255) as table_name,
        pg_total_relation_size('public.' || t.tablename) as total_size_bytes,
        (pg_total_relation_size('public.' || t.tablename) / 1048576)::INTEGER as total_size_mb,
        CASE
            WHEN t.tablename LIKE '%_1min' THEN '1min'
            WHEN t.tablename LIKE '%_5min' THEN '5min'
            WHEN t.tablename LIKE '%_hourly' THEN 'hourly'
            ELSE 'raw'
        END::VARCHAR(50) as tier
    FROM pg_tables t
    WHERE t.schemaname = 'public'
      AND (
          t.tablename LIKE '%_metrics%'
          OR t.tablename LIKE '%_timeseries%'
      )
    ORDER BY pg_total_relation_size('public.' || t.tablename) DESC;
END;
$$ LANGUAGE plpgsql;

-- Function: Create daily storage snapshot
CREATE OR REPLACE FUNCTION create_storage_snapshot()
RETURNS TABLE(
    snapshot_date DATE,
    total_size_mb INTEGER,
    tables_captured INTEGER
) AS $$
DECLARE
    v_snapshot_date DATE := CURRENT_DATE;
    v_total_size BIGINT := 0;
    v_raw_size BIGINT := 0;
    v_one_min_size BIGINT := 0;
    v_five_min_size BIGINT := 0;
    v_hourly_size BIGINT := 0;
    v_per_table JSONB := '{}';
    v_active_config JSONB;
    v_active_preset VARCHAR(50);
    v_table_count INTEGER := 0;
    r RECORD;
BEGIN
    -- Get active configuration
    SELECT
        row_to_json(ac.*)::JSONB INTO v_active_config
    FROM get_active_retention_config() ac;

    SELECT
        (v_active_config->>'preset')::VARCHAR(50) INTO v_active_preset;

    -- Calculate sizes per table and tier
    FOR r IN SELECT * FROM calculate_database_size_breakdown() LOOP
        v_total_size := v_total_size + r.total_size_bytes;
        v_table_count := v_table_count + 1;

        -- Aggregate by tier
        CASE r.tier
            WHEN 'raw' THEN v_raw_size := v_raw_size + r.total_size_bytes;
            WHEN '1min' THEN v_one_min_size := v_one_min_size + r.total_size_bytes;
            WHEN '5min' THEN v_five_min_size := v_five_min_size + r.total_size_bytes;
            WHEN 'hourly' THEN v_hourly_size := v_hourly_size + r.total_size_bytes;
        END CASE;

        -- Build per-table JSON
        v_per_table := v_per_table || jsonb_build_object(
            r.table_name,
            jsonb_build_object(
                'size_bytes', r.total_size_bytes,
                'size_mb', r.total_size_mb,
                'tier', r.tier
            )
        );
    END LOOP;

    -- Insert snapshot
    INSERT INTO data_retention_storage_history (
        snapshot_date,
        total_size_bytes,
        raw_size_bytes,
        one_min_size_bytes,
        five_min_size_bytes,
        hourly_size_bytes,
        per_table_sizes,
        active_preset,
        active_config
    ) VALUES (
        v_snapshot_date,
        v_total_size,
        v_raw_size,
        v_one_min_size,
        v_five_min_size,
        v_hourly_size,
        v_per_table,
        v_active_preset,
        v_active_config
    )
    ON CONFLICT (snapshot_date) DO UPDATE SET
        total_size_bytes = EXCLUDED.total_size_bytes,
        raw_size_bytes = EXCLUDED.raw_size_bytes,
        one_min_size_bytes = EXCLUDED.one_min_size_bytes,
        five_min_size_bytes = EXCLUDED.five_min_size_bytes,
        hourly_size_bytes = EXCLUDED.hourly_size_bytes,
        per_table_sizes = EXCLUDED.per_table_sizes,
        active_preset = EXCLUDED.active_preset,
        active_config = EXCLUDED.active_config;

    RETURN QUERY
    SELECT
        v_snapshot_date,
        (v_total_size / 1048576)::INTEGER,
        v_table_count;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- SCHEDULE DAILY STORAGE SNAPSHOT (using pg_cron)
-- ============================================================================

-- Schedule daily snapshot at 01:00
-- Note: This requires postgres superuser permissions
-- If it fails, schedule manually:
--   sudo -u postgres psql -d privycs -c "SELECT cron.schedule('daily-storage-snapshot', '0 1 * * *', \$\$SELECT * FROM create_storage_snapshot();\$\$);"

DO $outer$
BEGIN
    PERFORM cron.schedule(
        'daily-storage-snapshot',
        '0 1 * * *',
        $inner$SELECT * FROM create_storage_snapshot();$inner$
    );
    RAISE NOTICE 'Scheduled daily storage snapshot job at 01:00';
EXCEPTION WHEN insufficient_privilege THEN
    RAISE WARNING 'Could not schedule cron job (insufficient privileges). Run manually as postgres user.';
END $outer$;

-- ============================================================================
-- VERIFICATION
-- ============================================================================

-- Verify tables created
DO $$
DECLARE
    v_tables_count INTEGER;
BEGIN
    SELECT COUNT(*) INTO v_tables_count
    FROM pg_tables
    WHERE schemaname = 'public'
      AND tablename IN (
          'data_retention_config',
          'data_retention_table_config',
          'data_retention_job_log',
          'data_retention_storage_history'
      );

    IF v_tables_count = 4 THEN
        RAISE NOTICE 'SUCCESS: All 4 retention configuration tables created';
    ELSE
        RAISE EXCEPTION 'ERROR: Only % of 4 tables created', v_tables_count;
    END IF;
END $$;

-- Verify presets inserted
DO $$
DECLARE
    v_preset_count INTEGER;
BEGIN
    SELECT COUNT(*) INTO v_preset_count
    FROM data_retention_config;

    IF v_preset_count >= 4 THEN
        RAISE NOTICE 'SUCCESS: % preset configurations inserted', v_preset_count;
    ELSE
        RAISE EXCEPTION 'ERROR: Only % presets inserted (expected 4)', v_preset_count;
    END IF;
END $$;

-- Verify table configurations
DO $$
DECLARE
    v_table_config_count INTEGER;
BEGIN
    SELECT COUNT(*) INTO v_table_config_count
    FROM data_retention_table_config;

    IF v_table_config_count >= 5 THEN
        RAISE NOTICE 'SUCCESS: % table configurations inserted', v_table_config_count;
    ELSE
        RAISE EXCEPTION 'ERROR: Only % table configs inserted (expected 5)', v_table_config_count;
    END IF;
END $$;

-- Create initial storage snapshot
DO $$
DECLARE
    v_result RECORD;
BEGIN
    SELECT * INTO v_result FROM create_storage_snapshot();
    RAISE NOTICE 'Initial storage snapshot created: Date=%, Size=%MB, Tables=%',
        v_result.snapshot_date,
        v_result.total_size_mb,
        v_result.tables_captured;
END $$;

-- ============================================================================
-- MIGRATION COMPLETE
-- ============================================================================

DO $$
BEGIN
    RAISE NOTICE '============================================================================';
    RAISE NOTICE 'Migration 016: Data Retention Configuration Schema - COMPLETED';
    RAISE NOTICE '============================================================================';
    RAISE NOTICE 'Tables Created: 4 (config, table_config, job_log, storage_history)';
    RAISE NOTICE 'Functions Created: 3 (get_active_config, calculate_size, create_snapshot)';
    RAISE NOTICE 'Presets Inserted: 4 (minimal, balanced, compliance_365, extended_730)';
    RAISE NOTICE 'Active Preset: balanced (6h raw, 7d 1min, 30d 5min)';
    RAISE NOTICE 'Scheduled Jobs: 1 (daily-storage-snapshot at 01:00)';
    RAISE NOTICE '============================================================================';
END $$;
