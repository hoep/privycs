-- ============================================================================
-- STORAGE SNAPSHOT CONFIGURATION SCHEMA
-- ============================================================================
--
-- Migration: 018_snapshot_configuration.sql
-- Purpose: Add configurable snapshot interval settings
-- Dependencies: 016_data_retention_config_schema.sql
--
-- COMPLIANCE: CLAUDE.md
-- - Configurable snapshot intervals
-- - Audit trail for configuration changes
-- - Dynamic worker reconfiguration support
--
-- ============================================================================

-- ============================================================================
-- TABLE: Storage Snapshot Configuration
-- ============================================================================

CREATE TABLE IF NOT EXISTS data_retention_snapshot_config (
    id                  SERIAL PRIMARY KEY,

    -- Snapshot interval configuration
    interval_minutes    INTEGER NOT NULL DEFAULT 60
        CHECK (interval_minutes >= 5 AND interval_minutes <= 1440),

    -- System state
    enabled             BOOLEAN NOT NULL DEFAULT true,

    -- Audit fields
    created_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_by          VARCHAR(255) NOT NULL,

    -- Change tracking
    change_reason       TEXT
);

-- Partial unique index to ensure only one active configuration
CREATE UNIQUE INDEX unique_active_snapshot_config ON data_retention_snapshot_config(enabled) WHERE enabled = true;

-- Index for retrieving active configuration
CREATE INDEX idx_snapshot_config_active ON data_retention_snapshot_config(created_at DESC) WHERE enabled = true;

-- Audit trigger for tracking configuration changes
CREATE TRIGGER trg_snapshot_config_updated
    BEFORE UPDATE ON data_retention_snapshot_config
    FOR EACH ROW
    EXECUTE FUNCTION update_retention_config_timestamp();

-- ============================================================================
-- PERMISSIONS
-- ============================================================================

-- Grant permissions to privycs user
GRANT SELECT, INSERT, UPDATE, DELETE ON data_retention_snapshot_config TO privycs;
GRANT USAGE, SELECT ON SEQUENCE data_retention_snapshot_config_id_seq TO privycs;

-- ============================================================================
-- HELPER FUNCTIONS
-- ============================================================================

-- Function: Get active snapshot configuration
CREATE OR REPLACE FUNCTION get_active_snapshot_config()
RETURNS TABLE (
    interval_minutes INTEGER,
    enabled BOOLEAN,
    updated_at TIMESTAMP WITH TIME ZONE,
    updated_by VARCHAR(255)
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        sc.interval_minutes,
        sc.enabled,
        sc.updated_at,
        sc.updated_by
    FROM data_retention_snapshot_config sc
    WHERE sc.enabled = true
    ORDER BY sc.created_at DESC
    LIMIT 1;
END;
$$ LANGUAGE plpgsql;

-- Function: Update snapshot interval
CREATE OR REPLACE FUNCTION update_snapshot_interval(
    p_interval_minutes INTEGER,
    p_updated_by VARCHAR(255),
    p_change_reason TEXT DEFAULT NULL
)
RETURNS TABLE (
    success BOOLEAN,
    message TEXT,
    old_interval INTEGER,
    new_interval INTEGER
) AS $$
DECLARE
    v_old_interval INTEGER;
    v_config_id INTEGER;
BEGIN
    -- Validate interval
    IF p_interval_minutes < 5 OR p_interval_minutes > 1440 THEN
        RETURN QUERY SELECT false, 'Interval must be between 5 and 1440 minutes', NULL::INTEGER, NULL::INTEGER;
        RETURN;
    END IF;

    -- Get current interval
    SELECT interval_minutes INTO v_old_interval
    FROM data_retention_snapshot_config
    WHERE enabled = true
    ORDER BY created_at DESC
    LIMIT 1;

    -- If no configuration exists, create one
    IF v_old_interval IS NULL THEN
        INSERT INTO data_retention_snapshot_config (
            interval_minutes,
            enabled,
            updated_by,
            change_reason
        ) VALUES (
            p_interval_minutes,
            true,
            p_updated_by,
            COALESCE(p_change_reason, 'Initial configuration')
        )
        RETURNING id INTO v_config_id;

        RETURN QUERY SELECT true, 'Configuration created successfully', NULL::INTEGER, p_interval_minutes;
        RETURN;
    END IF;

    -- If interval is the same, no update needed
    IF v_old_interval = p_interval_minutes THEN
        RETURN QUERY SELECT true, 'Interval unchanged', v_old_interval, p_interval_minutes;
        RETURN;
    END IF;

    -- Disable old configuration
    UPDATE data_retention_snapshot_config
    SET enabled = false
    WHERE enabled = true;

    -- Create new configuration
    INSERT INTO data_retention_snapshot_config (
        interval_minutes,
        enabled,
        updated_by,
        change_reason
    ) VALUES (
        p_interval_minutes,
        true,
        p_updated_by,
        COALESCE(p_change_reason, format('Changed from %s to %s minutes', v_old_interval, p_interval_minutes))
    )
    RETURNING id INTO v_config_id;

    RETURN QUERY SELECT true, 'Interval updated successfully', v_old_interval, p_interval_minutes;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- DEFAULT CONFIGURATION
-- ============================================================================

-- Insert default configuration (60 minutes)
INSERT INTO data_retention_snapshot_config (
    interval_minutes,
    enabled,
    updated_by,
    change_reason
) VALUES (
    60,
    true,
    'system',
    'Default configuration: 1 hour snapshot interval'
);

-- ============================================================================
-- VERIFICATION
-- ============================================================================

DO $$
DECLARE
    v_config RECORD;
BEGIN
    SELECT * INTO v_config FROM get_active_snapshot_config();

    IF v_config.interval_minutes = 60 AND v_config.enabled = true THEN
        RAISE NOTICE 'SUCCESS: Snapshot configuration initialized (interval=%min)', v_config.interval_minutes;
    ELSE
        RAISE EXCEPTION 'ERROR: Configuration initialization failed';
    END IF;
END $$;

-- ============================================================================
-- MIGRATION COMPLETE
-- ============================================================================

DO $$
BEGIN
    RAISE NOTICE '============================================================================';
    RAISE NOTICE 'Migration 018: Storage Snapshot Configuration - COMPLETED';
    RAISE NOTICE '============================================================================';
    RAISE NOTICE 'Tables Created: 1 (data_retention_snapshot_config)';
    RAISE NOTICE 'Functions Created: 2 (get_active_snapshot_config, update_snapshot_interval)';
    RAISE NOTICE 'Default Interval: 60 minutes';
    RAISE NOTICE '============================================================================';
END $$;
