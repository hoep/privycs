-- Create overlay_endpoint_history table for audit trail of provider switches
-- CLAUDE.md Compliance: Gateway-only database access, comprehensive audit logging

-- Main overlay_endpoint_history table (partitioned by created_at for scalability)
CREATE TABLE IF NOT EXISTS overlay_endpoint_history (
    id UUID DEFAULT gen_random_uuid(),
    interface_id INTEGER NOT NULL,
    provider_id UUID,

    -- Event Information
    event_type VARCHAR(50) NOT NULL CHECK (event_type IN ('activated', 'deactivated', 'health_check_failed', 'rotated', 'manual_switch')),
    trigger_type VARCHAR(50) NOT NULL CHECK (trigger_type IN ('manual', 'automatic', 'health_check', 'rotation_schedule', 'api')),

    -- Provider Details (snapshot at time of event)
    provider_name VARCHAR(100),
    country_code VARCHAR(2),
    endpoint VARCHAR(255),
    latency_ms INTEGER,

    -- Event Timestamps
    activated_at TIMESTAMPTZ,
    deactivated_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),

    -- Additional Context
    metadata JSONB,

    -- Foreign Keys
    CONSTRAINT fk_overlay_endpoint_history_interface FOREIGN KEY (interface_id)
        REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,
    CONSTRAINT fk_overlay_endpoint_history_provider FOREIGN KEY (provider_id)
        REFERENCES overlay_providers(id) ON DELETE SET NULL,

    PRIMARY KEY (id, created_at)
) PARTITION BY RANGE (created_at);

-- Create initial partitions (current month + next 3 months)
CREATE TABLE IF NOT EXISTS overlay_endpoint_history_2025_11 PARTITION OF overlay_endpoint_history
    FOR VALUES FROM ('2025-11-01') TO ('2025-12-01');

CREATE TABLE IF NOT EXISTS overlay_endpoint_history_2025_12 PARTITION OF overlay_endpoint_history
    FOR VALUES FROM ('2025-12-01') TO ('2026-01-01');

CREATE TABLE IF NOT EXISTS overlay_endpoint_history_2026_01 PARTITION OF overlay_endpoint_history
    FOR VALUES FROM ('2026-01-01') TO ('2026-02-01');

CREATE TABLE IF NOT EXISTS overlay_endpoint_history_2026_02 PARTITION OF overlay_endpoint_history
    FOR VALUES FROM ('2026-02-01') TO ('2026-03-01');

-- Indexes for query performance
CREATE INDEX IF NOT EXISTS idx_overlay_endpoint_history_interface
    ON overlay_endpoint_history(interface_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_overlay_endpoint_history_provider
    ON overlay_endpoint_history(provider_id, created_at DESC) WHERE provider_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_overlay_endpoint_history_created
    ON overlay_endpoint_history(created_at DESC);

CREATE INDEX IF NOT EXISTS idx_overlay_endpoint_history_event_type
    ON overlay_endpoint_history(event_type, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_overlay_endpoint_history_trigger
    ON overlay_endpoint_history(trigger_type, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_overlay_endpoint_history_metadata
    ON overlay_endpoint_history USING gin(metadata);

-- Function for automatic partition creation
CREATE OR REPLACE FUNCTION create_overlay_endpoint_history_partition()
RETURNS void AS $$
DECLARE
    partition_date DATE;
    partition_name TEXT;
    start_date TEXT;
    end_date TEXT;
BEGIN
    -- Create partition for next month if it doesn't exist
    partition_date := DATE_TRUNC('month', NOW() + INTERVAL '1 month');
    partition_name := 'overlay_endpoint_history_' || TO_CHAR(partition_date, 'YYYY_MM');
    start_date := TO_CHAR(partition_date, 'YYYY-MM-DD');
    end_date := TO_CHAR(partition_date + INTERVAL '1 month', 'YYYY-MM-DD');

    -- Check if partition exists
    IF NOT EXISTS (
        SELECT 1 FROM pg_tables
        WHERE tablename = partition_name
    ) THEN
        EXECUTE format(
            'CREATE TABLE %I PARTITION OF overlay_endpoint_history FOR VALUES FROM (%L) TO (%L)',
            partition_name,
            start_date,
            end_date
        );

        RAISE NOTICE 'Created partition: %', partition_name;
    END IF;
END;
$$ LANGUAGE plpgsql;

-- Function for retention policy (delete old history)
CREATE OR REPLACE FUNCTION delete_old_overlay_endpoint_history()
RETURNS TABLE(retention_period TEXT, deleted_count BIGINT) AS $$
BEGIN
    -- Delete history older than 365 days
    DELETE FROM overlay_endpoint_history
    WHERE created_at < NOW() - INTERVAL '365 days';
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    retention_period := '365 days';
    RETURN NEXT;

    -- Vacuum for disk space recovery
    VACUUM ANALYZE overlay_endpoint_history;
END;
$$ LANGUAGE plpgsql;

-- View for recent provider switches per interface
CREATE OR REPLACE VIEW overlay_endpoint_history_recent AS
SELECT
    interface_id,
    provider_id,
    provider_name,
    country_code,
    endpoint,
    event_type,
    trigger_type,
    latency_ms,
    activated_at,
    deactivated_at,
    created_at,
    metadata
FROM overlay_endpoint_history
WHERE created_at > NOW() - INTERVAL '30 days'
ORDER BY created_at DESC;

-- Grant permissions
GRANT SELECT, INSERT ON overlay_endpoint_history TO privycs;
GRANT SELECT ON overlay_endpoint_history_recent TO privycs;
