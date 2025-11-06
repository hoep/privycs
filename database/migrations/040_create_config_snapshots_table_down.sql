-- ============================================================================
-- MIGRATION 040 DOWN: DROP CONFIG_SNAPSHOTS TABLE
-- ============================================================================

-- Drop trigger
DROP TRIGGER IF EXISTS trigger_update_snapshot_applied_at ON config_snapshots;
DROP FUNCTION IF EXISTS update_snapshot_applied_at();

-- Drop indexes
DROP INDEX IF EXISTS idx_snapshots_command_id;
DROP INDEX IF EXISTS idx_snapshots_agent_id;
DROP INDEX IF EXISTS idx_snapshots_resource;
DROP INDEX IF EXISTS idx_snapshots_status;
DROP INDEX IF EXISTS idx_snapshots_created_at;
DROP INDEX IF EXISTS idx_snapshots_rollback_lookup;
DROP INDEX IF EXISTS idx_snapshots_agent_resource;
DROP INDEX IF EXISTS idx_snapshots_config_before_gin;
DROP INDEX IF EXISTS idx_snapshots_config_after_gin;
DROP INDEX IF EXISTS idx_snapshots_metadata_gin;

-- Drop table
DROP TABLE IF EXISTS config_snapshots;
