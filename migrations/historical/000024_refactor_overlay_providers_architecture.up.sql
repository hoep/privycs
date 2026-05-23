-- Refactor Overlay Provider Architecture to support Many-to-Many interface-provider relationships
-- Migration: 000024_refactor_overlay_providers_architecture
-- Date: 2025-11-19
-- Migrates existing Phase 5 schema to new Many-to-Many architecture

BEGIN;

-- ============================================================================
-- STEP 1: Modify existing overlay_providers table
-- ============================================================================

-- Drop constraints and triggers
ALTER TABLE overlay_providers DROP CONSTRAINT IF EXISTS fk_overlay_providers_interface;
ALTER TABLE overlay_providers DROP CONSTRAINT IF EXISTS unique_provider_endpoint;
DROP TRIGGER IF EXISTS trigger_single_active_overlay_provider ON overlay_providers;
DROP INDEX IF EXISTS idx_overlay_providers_active;
DROP INDEX IF EXISTS idx_overlay_providers_interface;

-- Make interface_id nullable (temporarily for migration)
ALTER TABLE overlay_providers ALTER COLUMN interface_id DROP NOT NULL;

-- Add missing columns
ALTER TABLE overlay_providers ADD COLUMN IF NOT EXISTS dns TEXT[];
ALTER TABLE overlay_providers ADD COLUMN IF NOT EXISTS mtu INTEGER DEFAULT 1420;
ALTER TABLE overlay_providers ADD COLUMN IF NOT EXISTS imported_by VARCHAR(255) REFERENCES users(id) ON DELETE SET NULL;

-- ============================================================================
-- STEP 2: Create interface_overlay_providers junction table
-- ============================================================================

CREATE TABLE IF NOT EXISTS interface_overlay_providers (
    interface_id INTEGER NOT NULL REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,
    provider_id UUID NOT NULL REFERENCES overlay_providers(id) ON DELETE CASCADE,

    -- Assignment metadata
    priority INTEGER DEFAULT 0,
    enabled BOOLEAN DEFAULT true,
    added_by VARCHAR(255) REFERENCES users(id) ON DELETE SET NULL,
    added_at TIMESTAMP DEFAULT NOW(),

    PRIMARY KEY (interface_id, provider_id)
);

CREATE INDEX idx_interface_providers_interface ON interface_overlay_providers(interface_id);
CREATE INDEX idx_interface_providers_provider ON interface_overlay_providers(provider_id);
CREATE INDEX idx_interface_providers_priority ON interface_overlay_providers(interface_id, priority);

-- ============================================================================
-- STEP 3: Migrate existing provider-interface associations
-- ============================================================================

-- Copy existing interface_id associations to new junction table
INSERT INTO interface_overlay_providers (interface_id, provider_id, priority, enabled, added_at)
SELECT
    interface_id,
    id as provider_id,
    0 as priority,  -- All existing providers get priority 0
    COALESCE(enabled, true) as enabled,
    created_at as added_at
FROM overlay_providers
WHERE interface_id IS NOT NULL
ON CONFLICT (interface_id, provider_id) DO NOTHING;

-- ============================================================================
-- STEP 4: Clean up overlay_providers table
-- ============================================================================

-- Remove interface_id column (no longer needed)
ALTER TABLE overlay_providers DROP COLUMN IF EXISTS interface_id;

-- Remove is_active column (replaced by interface_overlay_providers.enabled)
ALTER TABLE overlay_providers DROP COLUMN IF EXISTS is_active;

-- Remove enabled column (moved to interface_overlay_providers)
ALTER TABLE overlay_providers DROP COLUMN IF EXISTS enabled;

-- Add unique constraint on public_key (providers are now global)
ALTER TABLE overlay_providers ADD CONSTRAINT overlay_providers_public_key_key UNIQUE (public_key);

-- ============================================================================
-- STEP 5: Update overlay_routing_policies table
-- ============================================================================

-- Add new columns
ALTER TABLE overlay_routing_policies ADD COLUMN IF NOT EXISTS current_provider_id UUID REFERENCES overlay_providers(id) ON DELETE SET NULL;

-- Drop old id column if it exists (interface_id becomes PRIMARY KEY)
ALTER TABLE overlay_routing_policies DROP CONSTRAINT IF EXISTS overlay_routing_policies_pkey;
ALTER TABLE overlay_routing_policies DROP COLUMN IF EXISTS id CASCADE;

-- Add PRIMARY KEY on interface_id
ALTER TABLE overlay_routing_policies ADD PRIMARY KEY (interface_id);

-- Drop old constraints that conflict with new schema
ALTER TABLE overlay_routing_policies DROP CONSTRAINT IF EXISTS overlay_routing_policies_rotation_interval_minutes_check;

-- Update rotation logic: convert enable_rotation + rotation_interval_minutes to single column
-- If enable_rotation = false, set rotation_interval_minutes to 0
UPDATE overlay_routing_policies
SET rotation_interval_minutes = CASE
    WHEN NOT COALESCE(enable_rotation, false) THEN 0
    ELSE COALESCE(rotation_interval_minutes, 60)
END;

-- Drop enable_rotation column
ALTER TABLE overlay_routing_policies DROP COLUMN IF EXISTS enable_rotation;

-- Add new constraint: rotation_interval_minutes >= 0 (0 = disabled)
ALTER TABLE overlay_routing_policies ADD CONSTRAINT rotation_interval_minutes_check CHECK (rotation_interval_minutes >= 0);

-- Drop fallback columns (replaced by provider priority in junction table)
ALTER TABLE overlay_routing_policies DROP COLUMN IF EXISTS fallback_provider_id;
ALTER TABLE overlay_routing_policies DROP COLUMN IF EXISTS fallback_enabled;

-- Drop latency columns (managed at provider level now)
ALTER TABLE overlay_routing_policies DROP COLUMN IF EXISTS max_acceptable_latency_ms;
ALTER TABLE overlay_routing_policies DROP COLUMN IF EXISTS latency_check_interval_minutes;

-- Drop exclude_countries (can be implemented via provider filtering)
ALTER TABLE overlay_routing_policies DROP COLUMN IF EXISTS exclude_countries;

-- Drop old trigger
DROP TRIGGER IF EXISTS trigger_validate_country_codes_policy ON overlay_routing_policies;

-- Create new index on current_provider_id
CREATE INDEX IF NOT EXISTS idx_routing_policies_current_provider ON overlay_routing_policies(current_provider_id);

-- ============================================================================
-- STEP 6: Update triggers
-- ============================================================================

-- Update timestamp trigger functions to use generic name
CREATE OR REPLACE FUNCTION update_overlay_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Drop old triggers
DROP TRIGGER IF EXISTS trigger_update_overlay_providers_timestamp ON overlay_providers;
DROP TRIGGER IF EXISTS trigger_update_overlay_routing_policies_timestamp ON overlay_routing_policies;

-- Create new triggers
CREATE TRIGGER update_overlay_providers_timestamp
    BEFORE UPDATE ON overlay_providers
    FOR EACH ROW
    EXECUTE FUNCTION update_overlay_timestamp();

CREATE TRIGGER update_routing_policies_timestamp
    BEFORE UPDATE ON overlay_routing_policies
    FOR EACH ROW
    EXECUTE FUNCTION update_overlay_timestamp();

-- ============================================================================
-- STEP 7: Update endpoint history foreign key
-- ============================================================================

-- Ensure overlay_endpoint_history references are correct
ALTER TABLE overlay_endpoint_history DROP CONSTRAINT IF EXISTS fk_overlay_endpoint_history_provider;
ALTER TABLE overlay_endpoint_history
    ADD CONSTRAINT fk_overlay_endpoint_history_provider
    FOREIGN KEY (provider_id) REFERENCES overlay_providers(id) ON DELETE SET NULL;

-- ============================================================================
-- STEP 8: Add comments for documentation
-- ============================================================================

COMMENT ON TABLE overlay_providers IS 'Global pool of VPN providers for multi-hop overlay routing (Many-to-Many with interfaces)';
COMMENT ON TABLE interface_overlay_providers IS 'Many-to-many association between interfaces and providers with priority';
COMMENT ON TABLE overlay_routing_policies IS 'Routing policy configuration per interface (one policy per interface)';

COMMENT ON COLUMN overlay_providers.health_status IS 'Current health status: healthy, degraded, unreachable, unknown';
COMMENT ON COLUMN overlay_routing_policies.selection_strategy IS 'How to select active provider: manual, lowest_latency, country_preference, round_robin, random';
COMMENT ON COLUMN overlay_routing_policies.rotation_interval_minutes IS 'Auto-rotation interval in minutes, 0 = disabled';
COMMENT ON COLUMN interface_overlay_providers.priority IS 'Provider priority within interface (lower = higher priority)';

COMMIT;
