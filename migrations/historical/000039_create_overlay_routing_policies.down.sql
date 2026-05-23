-- Rollback overlay_routing_policies table creation

-- Drop triggers
DROP TRIGGER IF EXISTS trigger_update_overlay_routing_policies_timestamp ON overlay_routing_policies;
DROP TRIGGER IF EXISTS trigger_validate_country_codes_policy ON overlay_routing_policies;

-- Drop functions
DROP FUNCTION IF EXISTS update_overlay_routing_policies_updated_at();
DROP FUNCTION IF EXISTS validate_country_codes_in_policy();

-- Drop indexes
DROP INDEX IF EXISTS idx_overlay_routing_policy_rotation;
DROP INDEX IF EXISTS idx_overlay_routing_policy_strategy;
DROP INDEX IF EXISTS idx_overlay_routing_policy_interface;

-- Drop table
DROP TABLE IF EXISTS overlay_routing_policies CASCADE;

-- Revoke permissions
REVOKE ALL ON overlay_routing_policies FROM privycs;
