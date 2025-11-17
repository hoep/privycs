-- Rollback overlay_endpoint_history table creation

-- Drop views
DROP VIEW IF EXISTS overlay_endpoint_history_recent;

-- Drop functions
DROP FUNCTION IF EXISTS delete_old_overlay_endpoint_history();
DROP FUNCTION IF EXISTS create_overlay_endpoint_history_partition();

-- Drop indexes
DROP INDEX IF EXISTS idx_overlay_endpoint_history_metadata;
DROP INDEX IF EXISTS idx_overlay_endpoint_history_trigger;
DROP INDEX IF EXISTS idx_overlay_endpoint_history_event_type;
DROP INDEX IF EXISTS idx_overlay_endpoint_history_created;
DROP INDEX IF EXISTS idx_overlay_endpoint_history_provider;
DROP INDEX IF EXISTS idx_overlay_endpoint_history_interface;

-- Drop partitions
DROP TABLE IF EXISTS overlay_endpoint_history_2026_02 CASCADE;
DROP TABLE IF EXISTS overlay_endpoint_history_2026_01 CASCADE;
DROP TABLE IF EXISTS overlay_endpoint_history_2025_12 CASCADE;
DROP TABLE IF EXISTS overlay_endpoint_history_2025_11 CASCADE;

-- Drop main table
DROP TABLE IF EXISTS overlay_endpoint_history CASCADE;

-- Revoke permissions
REVOKE ALL ON overlay_endpoint_history FROM privycs;
REVOKE ALL ON overlay_endpoint_history_recent FROM privycs;
