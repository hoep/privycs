-- Reverse 20260714103600_create_dead_letter_queue.
--
-- DROP ORDER IS LOAD-BEARING. The original rollback shipped alongside migration 042
-- (database/migrations/042_create_dead_letter_queue_table_down.sql) dropped
-- update_dlq_timestamp() BEFORE dropping trigger_update_dlq_timestamp, which depends on it.
-- PostgreSQL refuses that:
--     ERROR: cannot drop function update_dlq_timestamp() because other objects depend on it
--     DETAIL: trigger trigger_update_dlq_timestamp on table dead_letter_queue depends on ...
-- so that rollback could never have run. Dependants are dropped before their dependencies here:
-- view -> trigger -> table (which takes its indexes and constraints with it) -> functions.

-- Dependants of the table
DROP VIEW IF EXISTS dlq_statistics;
DROP TRIGGER IF EXISTS trigger_update_dlq_timestamp ON dead_letter_queue;

-- The table; DROP TABLE removes its indexes, constraints and FK with it
DROP TABLE IF EXISTS dead_letter_queue;

-- Functions last: nothing depends on them now
DROP FUNCTION IF EXISTS update_dlq_timestamp();
DROP FUNCTION IF EXISTS cleanup_resolved_dlq_entries(INTEGER);
DROP FUNCTION IF EXISTS get_pending_retries(INTEGER);
DROP FUNCTION IF EXISTS calculate_next_retry(INTEGER, INTEGER, INTEGER, DECIMAL);
