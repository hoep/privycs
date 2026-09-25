-- Drop whole partitions that lie entirely past their table's retention.
--
-- Why this exists: on 2026-09-25 agent_logs was shortened from 30 days to 14.
-- agent_logs_2026_08 was entirely past the cutoff, and DETACH PARTITION plus DROP
-- TABLE removed 9.5 GB in zero seconds, returning every byte to the filesystem.
-- The partially-expired September partition had to be emptied row by row instead:
-- 18 million rows, 23 batches, about 19 minutes -- and not one byte returned to the
-- filesystem, because deleted rows only free space inside the file.
--
-- Without this function that 19-minute deletion repeats every month, and the
-- reclaimed space stays inside a file nothing will reuse once the month has passed.
-- cleanup_empty_partitions already drops partitions that are ALREADY empty, which
-- is the state a full month of row-by-row deletion eventually produces; this one
-- skips that detour and drops the partition while the rows are still in it.
--
-- SAFETY. A function that drops tables needs its conditions stated plainly. A
-- partition is dropped only when ALL of these hold:
--
--   1. Its parent has an enabled row in data_retention_policies. That table became
--      the retention authority in migration 20260925090000, and a partitioned table
--      with no policy is one nobody has decided a retention for -- so nothing is
--      dropped from it.
--   2. The parent is RANGE-partitioned on a timestamp or date column. LIST and HASH
--      partitioning carry no time ordering, so "expired" is not defined for them.
--   3. The partition's declared upper bound is in the past. This is what guarantees
--      no future row can be routed into it, and it is read from the catalog rather
--      than guessed from the partition's name.
--   4. Its newest row is older than the cutoff. Condition 3 should already imply
--      this; requiring both means a misread bound cannot drop live data.
--   5. It holds at least one row. An empty partition is left to
--      cleanup_empty_partitions, so the two functions never race for the same drop.
--
-- Under dry_run nothing is dropped and the row count that would have been freed is
-- reported, same as every other cleanup function.
--
-- The reported rows_deleted is the number of rows in the dropped partitions, so the
-- worker's cycle total stays comparable with the row-deleting functions. The
-- partition names go to the log.

CREATE OR REPLACE FUNCTION public.cleanup_expired_partitions()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql AS $function$
DECLARE
    v_start_time      TIMESTAMP;
    v_rows_freed      BIGINT := 0;
    v_dry_run         BOOLEAN;
    v_parent          RECORD;
    v_part            RECORD;
    v_key_column      TEXT;
    v_retention_days  INTEGER;
    v_cutoff          TIMESTAMPTZ;
    v_upper_bound     TIMESTAMPTZ;
    v_bound_text      TEXT;
    v_row_count       BIGINT;
    v_newest          TIMESTAMPTZ;
BEGIN
    SELECT COALESCE(dry_run, false) INTO v_dry_run
    FROM data_retention_config
    WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    IF v_dry_run IS NULL THEN
        -- No configuration row: assume the safe reading rather than dropping tables.
        v_dry_run := true;
    END IF;

    v_start_time := clock_timestamp();

    -- Condition 1 and 2: a RANGE-partitioned parent with an enabled policy.
    FOR v_parent IN
        SELECT p.oid AS parent_oid,
               p.relname AS parent_name,
               drp.retention_days
        FROM pg_class p
        JOIN pg_namespace n ON n.oid = p.relnamespace
        JOIN pg_partitioned_table pt ON pt.partrelid = p.oid
        JOIN data_retention_policies drp
          ON drp.table_name = p.relname AND drp.enabled = true
        WHERE n.nspname = 'public'
          AND p.relkind = 'p'
          AND pt.partstrat = 'r'
        ORDER BY p.relname
    LOOP
        v_retention_days := v_parent.retention_days;
        IF v_retention_days IS NULL OR v_retention_days <= 0 THEN
            CONTINUE;
        END IF;
        v_cutoff := NOW() - (v_retention_days || ' days')::interval;

        -- The partition key column, read from the catalog. Only a single-column
        -- key on a time type is handled; anything else is skipped rather than
        -- guessed at.
        SELECT a.attname INTO v_key_column
        FROM pg_partitioned_table pt
        JOIN pg_attribute a
          ON a.attrelid = pt.partrelid AND a.attnum = pt.partattrs[0]
        WHERE pt.partrelid = v_parent.parent_oid
          AND pt.partnatts = 1
          AND format_type(a.atttypid, NULL) IN
              ('timestamp with time zone', 'timestamp without time zone', 'date');

        IF v_key_column IS NULL THEN
            CONTINUE;
        END IF;

        FOR v_part IN
            SELECT c.oid AS part_oid, c.relname AS part_name
            FROM pg_inherits i
            JOIN pg_class c ON c.oid = i.inhrelid
            WHERE i.inhparent = v_parent.parent_oid
            ORDER BY c.relname
        LOOP
            -- Condition 3: the declared upper bound must already be in the past.
            v_bound_text := pg_get_expr(
                (SELECT relpartbound FROM pg_class WHERE oid = v_part.part_oid),
                v_part.part_oid);

            v_upper_bound := NULL;
            BEGIN
                v_upper_bound := (regexp_match(
                    v_bound_text, $re$TO \('([^']+)'\)$re$))[1]::timestamptz;
            EXCEPTION WHEN others THEN
                v_upper_bound := NULL;
            END;

            IF v_upper_bound IS NULL THEN
                RAISE NOTICE 'cleanup_expired_partitions: cannot read the upper bound of %, skipping (%)',
                    v_part.part_name, COALESCE(v_bound_text, 'no bound');
                CONTINUE;
            END IF;

            IF v_upper_bound > NOW() THEN
                CONTINUE;  -- still the insertion target, or in the future
            END IF;

            -- Conditions 4 and 5: it holds rows, and none of them are fresh.
            EXECUTE format('SELECT count(*), max(%I) FROM %I',
                           v_key_column, v_part.part_name)
            INTO v_row_count, v_newest;

            IF v_row_count = 0 THEN
                CONTINUE;  -- cleanup_empty_partitions owns this case
            END IF;

            IF v_newest IS NULL OR v_newest >= v_cutoff THEN
                CONTINUE;  -- contains rows inside the retention window
            END IF;

            IF v_dry_run THEN
                RAISE NOTICE 'DRY RUN: would drop partition % (% rows, newest %, bound %)',
                    v_part.part_name, v_row_count, v_newest, v_upper_bound;
            ELSE
                RAISE NOTICE 'Dropping expired partition % (% rows, newest %, retention % days)',
                    v_part.part_name, v_row_count, v_newest, v_retention_days;
                -- Detached first so the parent is not locked for the file removal.
                EXECUTE format('ALTER TABLE %I DETACH PARTITION %I',
                               v_parent.parent_name, v_part.part_name);
                EXECUTE format('DROP TABLE %I', v_part.part_name);
            END IF;

            v_rows_freed := v_rows_freed + v_row_count;
        END LOOP;
    END LOOP;

    RETURN QUERY SELECT v_rows_freed::integer, clock_timestamp() - v_start_time;
END;
$function$;

COMMENT ON FUNCTION public.cleanup_expired_partitions() IS
'Drops RANGE partitions lying entirely past their parent''s data_retention_policies retention. Returns the number of rows freed. Complements cleanup_empty_partitions, which handles already-empty partitions.';
