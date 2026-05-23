-- Rollback Overlay Provider Architecture Refactoring
-- Migration: 000024_refactor_overlay_providers_architecture
-- Date: 2025-11-19

BEGIN;

-- Drop triggers
DROP TRIGGER IF EXISTS update_routing_policies_timestamp ON overlay_routing_policies;
DROP TRIGGER IF EXISTS update_overlay_providers_timestamp ON overlay_providers;
DROP FUNCTION IF EXISTS update_overlay_provider_timestamp();

-- Drop tables in reverse order (respecting foreign key constraints)
DROP TABLE IF EXISTS overlay_routing_policies CASCADE;
DROP TABLE IF EXISTS interface_overlay_providers CASCADE;
DROP TABLE IF EXISTS overlay_providers CASCADE;

-- Note: overlay_endpoint_history table is kept as it may contain historical data
-- If you need to restore the old schema, manual intervention is required

COMMIT;
