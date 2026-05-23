-- Create agent_logs table for structured logging with audit trail
-- CLAUDE.md Compliance: Database-only access by gateway, partitioned for scalability

-- Main agent_logs table (partitioned by timestamp)
CREATE TABLE IF NOT EXISTS agent_logs (
    id                BIGSERIAL,
    agent_id          VARCHAR(255) NOT NULL,
    timestamp         TIMESTAMPTZ NOT NULL,
    level             VARCHAR(20) NOT NULL CHECK (level IN ('DEBUG', 'INFO', 'WARNING', 'ERROR')),
    component         VARCHAR(100) NOT NULL,
    message           TEXT NOT NULL,
    context           JSONB,
    stack_trace       TEXT,
    source            VARCHAR(50) DEFAULT 'agent',
    created_at        TIMESTAMPTZ DEFAULT NOW(),

    PRIMARY KEY (id, timestamp)
) PARTITION BY RANGE (timestamp);

-- Create indexes for query performance
CREATE INDEX IF NOT EXISTS idx_agent_logs_agent_timestamp
    ON agent_logs(agent_id, timestamp DESC);

CREATE INDEX IF NOT EXISTS idx_agent_logs_level
    ON agent_logs(level);

CREATE INDEX IF NOT EXISTS idx_agent_logs_component
    ON agent_logs(component);

CREATE INDEX IF NOT EXISTS idx_agent_logs_timestamp
    ON agent_logs(timestamp DESC);

CREATE INDEX IF NOT EXISTS idx_agent_logs_context
    ON agent_logs USING gin(context);

-- Create initial partitions (current month + next 3 months)
CREATE TABLE IF NOT EXISTS agent_logs_2025_11 PARTITION OF agent_logs
    FOR VALUES FROM ('2025-11-01') TO ('2025-12-01');

CREATE TABLE IF NOT EXISTS agent_logs_2025_12 PARTITION OF agent_logs
    FOR VALUES FROM ('2025-12-01') TO ('2026-01-01');

CREATE TABLE IF NOT EXISTS agent_logs_2026_01 PARTITION OF agent_logs
    FOR VALUES FROM ('2026-01-01') TO ('2026-02-01');

CREATE TABLE IF NOT EXISTS agent_logs_2026_02 PARTITION OF agent_logs
    FOR VALUES FROM ('2026-02-01') TO ('2026-03-01');

-- Create function for automatic partition creation
CREATE OR REPLACE FUNCTION create_agent_logs_partition()
RETURNS void AS $$
DECLARE
    partition_date DATE;
    partition_name TEXT;
    start_date TEXT;
    end_date TEXT;
BEGIN
    -- Create partition for next month if it doesn't exist
    partition_date := DATE_TRUNC('month', NOW() + INTERVAL '1 month');
    partition_name := 'agent_logs_' || TO_CHAR(partition_date, 'YYYY_MM');
    start_date := TO_CHAR(partition_date, 'YYYY-MM-DD');
    end_date := TO_CHAR(partition_date + INTERVAL '1 month', 'YYYY-MM-DD');

    -- Check if partition exists
    IF NOT EXISTS (
        SELECT 1 FROM pg_tables
        WHERE tablename = partition_name
    ) THEN
        EXECUTE format(
            'CREATE TABLE %I PARTITION OF agent_logs FOR VALUES FROM (%L) TO (%L)',
            partition_name,
            start_date,
            end_date
        );

        RAISE NOTICE 'Created partition: %', partition_name;
    END IF;
END;
$$ LANGUAGE plpgsql;

-- Create function for tiered log retention (different retention per level)
CREATE OR REPLACE FUNCTION delete_old_agent_logs_tiered()
RETURNS TABLE(level VARCHAR, deleted_count BIGINT) AS $$
BEGIN
    -- DEBUG logs: 30 days retention
    DELETE FROM agent_logs
    WHERE agent_logs.level = 'DEBUG'
      AND timestamp < NOW() - INTERVAL '30 days';
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    level := 'DEBUG';
    RETURN NEXT;

    -- INFO logs: 90 days retention
    DELETE FROM agent_logs
    WHERE agent_logs.level = 'INFO'
      AND timestamp < NOW() - INTERVAL '90 days';
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    level := 'INFO';
    RETURN NEXT;

    -- WARNING logs: 180 days retention
    DELETE FROM agent_logs
    WHERE agent_logs.level = 'WARNING'
      AND timestamp < NOW() - INTERVAL '180 days';
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    level := 'WARNING';
    RETURN NEXT;

    -- ERROR logs: 365 days retention
    DELETE FROM agent_logs
    WHERE agent_logs.level = 'ERROR'
      AND timestamp < NOW() - INTERVAL '365 days';
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    level := 'ERROR';
    RETURN NEXT;

    -- Vacuum for disk space recovery
    VACUUM ANALYZE agent_logs;
END;
$$ LANGUAGE plpgsql;

-- Create log statistics view for dashboard
CREATE OR REPLACE VIEW agent_logs_stats AS
SELECT
    agent_id,
    level,
    component,
    COUNT(*) as count,
    MIN(timestamp) as first_log,
    MAX(timestamp) as last_log,
    DATE_TRUNC('hour', timestamp) as hour
FROM agent_logs
WHERE timestamp > NOW() - INTERVAL '24 hours'
GROUP BY agent_id, level, component, DATE_TRUNC('hour', timestamp);

-- Grant permissions (gateway has full access)
GRANT SELECT, INSERT, DELETE ON agent_logs TO privycs;
GRANT SELECT ON agent_logs_stats TO privycs;
GRANT USAGE, SELECT ON SEQUENCE agent_logs_id_seq TO privycs;
