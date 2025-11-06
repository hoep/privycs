-- ============================================================================
-- MIGRATION 043 DOWN: DROP KILL SWITCH CONFIGURATION TABLE
-- ============================================================================
--
-- Safely removes the kill_switch_config table and all associated objects.

-- Drop view
DROP VIEW IF EXISTS kill_switch_statistics CASCADE;

-- Drop helper functions
DROP FUNCTION IF EXISTS get_active_kill_switches() CASCADE;
DROP FUNCTION IF EXISTS get_kill_switch_for_interface(UUID) CASCADE;
DROP FUNCTION IF EXISTS count_enabled_kill_switches() CASCADE;
DROP FUNCTION IF EXISTS validate_kill_switch_config() CASCADE;

-- Drop triggers
DROP TRIGGER IF EXISTS trigger_kill_switch_config_updated_at ON kill_switch_config CASCADE;
DROP TRIGGER IF EXISTS trigger_kill_switch_enabled_tracking ON kill_switch_config CASCADE;
DROP TRIGGER IF EXISTS trigger_validate_kill_switch_config ON kill_switch_config CASCADE;

-- Drop trigger functions
DROP FUNCTION IF EXISTS update_kill_switch_config_timestamp() CASCADE;
DROP FUNCTION IF EXISTS track_kill_switch_enabled_status() CASCADE;

-- Drop table
DROP TABLE IF EXISTS kill_switch_config CASCADE;

-- Migration rollback complete
