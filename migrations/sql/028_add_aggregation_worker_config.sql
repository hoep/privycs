-- Migration 028: Add Aggregation Worker Configuration
--
-- PURPOSE: Enable/disable automatic data aggregation from frontend settings
--
-- DESIGN: Similar to snapshot_config, this allows dynamic control of the
--         aggregation worker without requiring gateway restart

-- ============================================================================
-- AGGREGATION WORKER CONFIGURATION TABLE
-- ============================================================================

CREATE TABLE IF NOT EXISTS data_retention_aggregation_config (
    id SERIAL PRIMARY KEY,
    enabled BOOLEAN NOT NULL DEFAULT false,
    timeseries_1min_interval_minutes INTEGER NOT NULL DEFAULT 2,
    one_min_5min_interval_minutes INTEGER NOT NULL DEFAULT 5,
    five_min_hourly_interval_minutes INTEGER NOT NULL DEFAULT 60,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    updated_by VARCHAR(255),
    change_reason TEXT
);

-- Create unique index to ensure only one active config
CREATE UNIQUE INDEX IF NOT EXISTS unique_active_aggregation_config
ON data_retention_aggregation_config(enabled)
WHERE enabled = true;

-- Create index for quick lookup of active config
CREATE INDEX IF NOT EXISTS idx_aggregation_config_active
ON data_retention_aggregation_config(created_at DESC)
WHERE enabled = true;

-- Updated timestamp trigger
CREATE OR REPLACE FUNCTION update_aggregation_config_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER IF NOT EXISTS trg_aggregation_config_updated
    BEFORE UPDATE ON data_retention_aggregation_config
    FOR EACH ROW
    EXECUTE FUNCTION update_aggregation_config_timestamp();

-- Grant permissions
GRANT SELECT, INSERT, UPDATE, DELETE ON data_retention_aggregation_config TO privycs;
GRANT USAGE, SELECT ON SEQUENCE data_retention_aggregation_config_id_seq TO privycs;

-- ============================================================================
-- HELPER FUNCTIONS
-- ============================================================================

-- Get active aggregation configuration
CREATE OR REPLACE FUNCTION get_active_aggregation_config()
RETURNS TABLE(
    id INTEGER,
    enabled BOOLEAN,
    timeseries_1min_interval_minutes INTEGER,
    one_min_5min_interval_minutes INTEGER,
    five_min_hourly_interval_minutes INTEGER
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        ac.id,
        ac.enabled,
        ac.timeseries_1min_interval_minutes,
        ac.one_min_5min_interval_minutes,
        ac.five_min_hourly_interval_minutes
    FROM data_retention_aggregation_config ac
    WHERE ac.enabled = true
    ORDER BY ac.created_at DESC
    LIMIT 1;
END;
$$ LANGUAGE plpgsql;

-- Update aggregation worker status (enable/disable)
CREATE OR REPLACE FUNCTION update_aggregation_worker_status(
    p_enabled BOOLEAN,
    p_updated_by VARCHAR(255),
    p_change_reason TEXT
)
RETURNS INTEGER AS $$
DECLARE
    v_config_id INTEGER;
BEGIN
    -- Disable old configuration
    UPDATE data_retention_aggregation_config
    SET enabled = false
    WHERE enabled = true;

    -- Create new configuration
    INSERT INTO data_retention_aggregation_config (
        enabled,
        timeseries_1min_interval_minutes,
        one_min_5min_interval_minutes,
        five_min_hourly_interval_minutes,
        updated_by,
        change_reason
    ) VALUES (
        p_enabled,
        2,    -- Default: every 2 minutes for timeseries→1min
        5,    -- Default: every 5 minutes for 1min→5min
        60,   -- Default: every 60 minutes for 5min→hourly
        p_updated_by,
        p_change_reason
    )
    RETURNING id INTO v_config_id;

    RETURN v_config_id;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- DEFAULT CONFIGURATION
-- ============================================================================

-- Insert default configuration (DISABLED by default)
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM data_retention_aggregation_config) THEN
        INSERT INTO data_retention_aggregation_config (
            enabled,
            timeseries_1min_interval_minutes,
            one_min_5min_interval_minutes,
            five_min_hourly_interval_minutes,
            updated_by,
            change_reason
        ) VALUES (
            false,  -- DISABLED by default - user must enable via frontend
            2,      -- Every 2 minutes
            5,      -- Every 5 minutes
            60,     -- Every 60 minutes
            'system',
            'Initial configuration: aggregation disabled by default'
        );
        RAISE NOTICE 'SUCCESS: Aggregation worker config initialized (DISABLED by default)';
    ELSE
        RAISE NOTICE 'Aggregation worker config already exists';
    END IF;
END $$;

-- ============================================================================
-- VERIFICATION
-- ============================================================================

DO $$
DECLARE
    v_config RECORD;
BEGIN
    RAISE NOTICE '============================================================================';
    RAISE NOTICE 'Migration 028: Aggregation Worker Configuration - COMPLETED';
    RAISE NOTICE '============================================================================';

    SELECT * INTO v_config FROM data_retention_aggregation_config ORDER BY created_at DESC LIMIT 1;

    IF v_config IS NOT NULL THEN
        RAISE NOTICE 'Configuration Created:';
        RAISE NOTICE '  Enabled: %', v_config.enabled;
        RAISE NOTICE '  Timeseries→1min interval: % minutes', v_config.timeseries_1min_interval_minutes;
        RAISE NOTICE '  1min→5min interval: % minutes', v_config.one_min_5min_interval_minutes;
        RAISE NOTICE '  5min→Hourly interval: % minutes', v_config.five_min_hourly_interval_minutes;
    END IF;

    RAISE NOTICE '============================================================================';
    RAISE NOTICE 'Table: data_retention_aggregation_config created';
    RAISE NOTICE 'Functions: get_active_aggregation_config(), update_aggregation_worker_status()';
    RAISE NOTICE 'Default Status: DISABLED (user must enable via /settings/data-retention)';
    RAISE NOTICE '============================================================================';
END $$;
