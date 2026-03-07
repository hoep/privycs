-- Migration 035: Add cleanup_empty_partitions function
-- Automatically drops empty partitions from partitioned tables (e.g. agent_logs)
-- to reclaim disk space after cleanup_agent_logs deletes old rows.

CREATE OR REPLACE FUNCTION cleanup_empty_partitions()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql
AS $$
DECLARE
    start_time TIMESTAMP;
    partitions_dropped INTEGER := 0;
    part_record RECORD;
    row_count BIGINT;
    partition_month TEXT;
    current_month TEXT;
    is_dry_run BOOLEAN;
BEGIN
    SELECT COALESCE(dry_run, false)
    INTO is_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF is_dry_run IS NULL THEN
        is_dry_run := true;
    END IF;

    start_time := clock_timestamp();
    current_month := to_char(NOW(), 'YYYY_MM');

    -- Find all agent_logs partitions (exclude parent and current month)
    FOR part_record IN
        SELECT inhrelid::regclass::text AS partition_name
        FROM pg_inherits
        WHERE inhparent = 'agent_logs'::regclass
        ORDER BY inhrelid::regclass::text
    LOOP
        -- Extract YYYY_MM from partition name (e.g. agent_logs_2025_12 -> 2025_12)
        partition_month := substring(part_record.partition_name FROM 'agent_logs_(\d{4}_\d{2})');

        -- Skip current and future months
        IF partition_month IS NULL OR partition_month >= current_month THEN
            CONTINUE;
        END IF;

        -- Check if partition is empty
        EXECUTE format('SELECT COUNT(*) FROM %I', part_record.partition_name) INTO row_count;

        IF row_count = 0 THEN
            IF is_dry_run THEN
                RAISE NOTICE 'DRY RUN: Would drop empty partition %', part_record.partition_name;
                partitions_dropped := partitions_dropped + 1;
            ELSE
                RAISE NOTICE 'Dropping empty partition: %', part_record.partition_name;
                EXECUTE format('DROP TABLE %I', part_record.partition_name);
                partitions_dropped := partitions_dropped + 1;
            END IF;
        END IF;
    END LOOP;

    RETURN QUERY SELECT partitions_dropped, clock_timestamp() - start_time;
END;
$$;
