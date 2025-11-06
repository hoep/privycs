-- ============================================================================
-- MIGRATION 039 DOWN: DROP COMMANDS TABLE
-- ============================================================================
--
-- This migration rolls back the commands table creation for enterprise C&C.
--
-- WARNING: This will delete all command history and audit trails.
-- Ensure data is backed up before running this migration.

-- Drop trigger first
DROP TRIGGER IF EXISTS trigger_update_commands_updated_at ON commands;

-- Drop trigger function
DROP FUNCTION IF EXISTS update_commands_updated_at();

-- Drop indexes
DROP INDEX IF EXISTS idx_commands_metadata_gin;
DROP INDEX IF EXISTS idx_commands_result_data_gin;
DROP INDEX IF EXISTS idx_commands_command_payload_gin;
DROP INDEX IF EXISTS idx_commands_active;
DROP INDEX IF EXISTS idx_commands_retry_tracking;
DROP INDEX IF EXISTS idx_commands_timeout_monitoring;
DROP INDEX IF EXISTS idx_commands_peer_id;
DROP INDEX IF EXISTS idx_commands_interface_id;
DROP INDEX IF EXISTS idx_commands_user_id;
DROP INDEX IF EXISTS idx_commands_created_at;
DROP INDEX IF EXISTS idx_commands_state;
DROP INDEX IF EXISTS idx_commands_agent_id;

-- Drop table (CASCADE will remove foreign key constraints)
DROP TABLE IF EXISTS commands CASCADE;
