-- Migration 042 DOWN: Drop dead_letter_queue table
-- Purpose: Rollback dead letter queue infrastructure
-- Author: Claude
-- Date: 2025-11-06

-- Drop view
DROP VIEW IF EXISTS dlq_statistics;

-- Drop functions
DROP FUNCTION IF EXISTS cleanup_resolved_dlq_entries(INTEGER);
DROP FUNCTION IF EXISTS get_pending_retries(INTEGER);
DROP FUNCTION IF EXISTS calculate_next_retry(INTEGER, INTEGER, INTEGER, DECIMAL);
DROP FUNCTION IF EXISTS update_dlq_timestamp();

-- Drop trigger
DROP TRIGGER IF EXISTS trigger_update_dlq_timestamp ON dead_letter_queue;

-- Drop indexes
DROP INDEX IF EXISTS idx_dlq_metadata_gin;
DROP INDEX IF EXISTS idx_dlq_error_details_gin;
DROP INDEX IF EXISTS idx_dlq_resolved_at;
DROP INDEX IF EXISTS idx_dlq_user_status;
DROP INDEX IF EXISTS idx_dlq_agent_status;
DROP INDEX IF EXISTS idx_dlq_permanent_failures;
DROP INDEX IF EXISTS idx_dlq_pending;
DROP INDEX IF EXISTS idx_dlq_next_retry;
DROP INDEX IF EXISTS idx_dlq_status;
DROP INDEX IF EXISTS idx_dlq_user_id;
DROP INDEX IF EXISTS idx_dlq_agent_id;
DROP INDEX IF EXISTS idx_dlq_command_id;

-- Drop table
DROP TABLE IF EXISTS dead_letter_queue;
