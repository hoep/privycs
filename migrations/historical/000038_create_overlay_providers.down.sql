-- Rollback overlay_providers table creation

-- Drop triggers
DROP TRIGGER IF EXISTS trigger_update_overlay_providers_timestamp ON overlay_providers;
DROP TRIGGER IF EXISTS trigger_single_active_overlay_provider ON overlay_providers;

-- Drop functions
DROP FUNCTION IF EXISTS update_overlay_providers_updated_at();
DROP FUNCTION IF EXISTS check_single_active_overlay_provider();

-- Drop indexes
DROP INDEX IF EXISTS idx_overlay_providers_latency;
DROP INDEX IF EXISTS idx_overlay_providers_enabled;
DROP INDEX IF EXISTS idx_overlay_providers_health;
DROP INDEX IF EXISTS idx_overlay_providers_country;
DROP INDEX IF EXISTS idx_overlay_providers_active;
DROP INDEX IF EXISTS idx_overlay_providers_interface;

-- Drop table
DROP TABLE IF EXISTS overlay_providers CASCADE;

-- Revoke permissions
REVOKE ALL ON overlay_providers FROM privycs;
