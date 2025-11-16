-- Migration: Fix v_retention_policy_compliance view to dynamically include all enabled tables
-- Description: Replace hardcoded view with dynamic function-based approach that handles all retention policy tables
-- Date: 2025-11-15

-- Drop the existing hardcoded view
DROP VIEW IF EXISTS v_retention_policy_compliance CASCADE;

-- Drop the function if it exists (to allow changing return type)
DROP FUNCTION IF EXISTS get_retention_policy_compliance();

-- Create a function that dynamically queries all enabled retention policy tables
CREATE OR REPLACE FUNCTION get_retention_policy_compliance()
RETURNS TABLE (
    table_name TEXT,
    retention_days INTEGER,
    aggregation_tier TEXT,
    total_rows BIGINT,
    rows_to_cleanup BIGINT,
    cleanup_percentage NUMERIC,
    oldest_record TIMESTAMPTZ,
    newest_record TIMESTAMPTZ,
    last_cleanup_at TIMESTAMPTZ,
    enabled BOOLEAN
) AS $$
DECLARE
    policy_record RECORD;
    query TEXT;
    time_column TEXT;
    time_column_type TEXT;
    time_column_cast TEXT;
    retention_cutoff TIMESTAMPTZ;
    column_exists BOOLEAN;
BEGIN
    -- Loop through all enabled retention policies
    FOR policy_record IN
        SELECT
            drp.table_name::TEXT,
            drp.retention_days,
            drp.aggregation_tier,
            drp.last_cleanup_at,
            drp.enabled
        FROM data_retention_policies drp
        WHERE drp.enabled = true
        ORDER BY drp.table_name
    LOOP
        -- Dynamically detect which time column exists in the table
        -- Try 'time' first, then 'timestamp', then 'created_at'
        time_column := NULL;

        SELECT EXISTS (
            SELECT 1 FROM information_schema.columns isc
            WHERE isc.table_schema = 'public'
            AND isc.table_name = policy_record.table_name
            AND isc.column_name = 'time'
        ) INTO column_exists;

        IF column_exists THEN
            time_column := 'time';
        ELSE
            SELECT EXISTS (
                SELECT 1 FROM information_schema.columns isc
                WHERE isc.table_schema = 'public'
                AND isc.table_name = policy_record.table_name
                AND isc.column_name = 'timestamp'
            ) INTO column_exists;

            IF column_exists THEN
                time_column := 'timestamp';
            ELSE
                SELECT EXISTS (
                    SELECT 1 FROM information_schema.columns isc
                    WHERE isc.table_schema = 'public'
                    AND isc.table_name = policy_record.table_name
                    AND isc.column_name = 'created_at'
                ) INTO column_exists;

                IF column_exists THEN
                    time_column := 'created_at';
                END IF;
            END IF;
        END IF;

        -- Skip if no time column found
        IF time_column IS NULL THEN
            RAISE NOTICE 'No time column found in table %, skipping', policy_record.table_name;
            CONTINUE;
        END IF;

        -- Get the data type of the time column
        SELECT isc.data_type INTO time_column_type
        FROM information_schema.columns isc
        WHERE isc.table_schema = 'public'
        AND isc.table_name = policy_record.table_name
        AND isc.column_name = time_column;

        -- Determine the cast expression based on data type
        -- DATE columns need to be cast to TIMESTAMPTZ for consistency
        IF time_column_type = 'date' THEN
            time_column_cast := time_column || '::TIMESTAMPTZ';
        ELSE
            time_column_cast := time_column;
        END IF;

        -- Calculate retention cutoff date
        retention_cutoff := NOW() - (policy_record.retention_days || ' days')::INTERVAL;

        -- Build and execute dynamic query for this table
        -- Use PERFORM to check if table exists first
        BEGIN
            query := format('
                SELECT
                    %L::TEXT,
                    %s,
                    %L::TEXT,
                    COUNT(*)::BIGINT,
                    COUNT(*) FILTER (WHERE %I < %L)::BIGINT,
                    ROUND(
                        (COUNT(*) FILTER (WHERE %I < %L)::NUMERIC / NULLIF(COUNT(*), 0)::NUMERIC * 100),
                        2
                    ),
                    MIN(%I)::TIMESTAMPTZ,
                    MAX(%I)::TIMESTAMPTZ,
                    %L::TIMESTAMPTZ,
                    %L::BOOLEAN
                FROM %I
            ',
                policy_record.table_name,           -- table_name literal
                policy_record.retention_days,       -- retention_days value
                policy_record.aggregation_tier,     -- aggregation_tier literal
                time_column,                        -- identifier for WHERE clause
                retention_cutoff,                   -- cutoff timestamp
                time_column,                        -- identifier for calculation
                retention_cutoff,                   -- cutoff timestamp
                time_column,                        -- MIN time column (will be cast to TIMESTAMPTZ)
                time_column,                        -- MAX time column (will be cast to TIMESTAMPTZ)
                policy_record.last_cleanup_at,      -- last_cleanup_at
                policy_record.enabled,              -- enabled
                policy_record.table_name            -- FROM table identifier
            );

            -- Execute the query and return the row
            RETURN QUERY EXECUTE query;

        EXCEPTION
            WHEN undefined_table THEN
                -- Table doesn't exist, skip it
                RAISE NOTICE 'Table % does not exist, skipping', policy_record.table_name;
                CONTINUE;
            WHEN undefined_column THEN
                -- Column doesn't exist, try alternative approach or skip
                RAISE NOTICE 'Column % not found in table %, skipping', time_column, policy_record.table_name;
                CONTINUE;
        END;
    END LOOP;

    RETURN;
END;
$$ LANGUAGE plpgsql STABLE;

-- Create the view that calls the function
CREATE VIEW v_retention_policy_compliance AS
SELECT
    table_name,
    retention_days,
    aggregation_tier,
    total_rows,
    rows_to_cleanup,
    cleanup_percentage,
    oldest_record,
    newest_record,
    last_cleanup_at,
    enabled
FROM get_retention_policy_compliance()
ORDER BY rows_to_cleanup DESC;

-- Add helpful comment
COMMENT ON VIEW v_retention_policy_compliance IS
'Dynamic view showing retention policy compliance for all enabled tables.
Uses get_retention_policy_compliance() function to query tables with different time column names (timestamp for raw, time for aggregated).';

COMMENT ON FUNCTION get_retention_policy_compliance() IS
'Dynamically queries all enabled retention policy tables to calculate compliance metrics.
Handles both raw tables (timestamp column) and aggregated tables (time column).
Returns compliance data including total rows, rows to cleanup, oldest/newest records.';
