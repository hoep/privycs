-- Migration Rollback: Transform Overlay to Routing Interfaces
-- Description: Reverts overlay_providers back to simple provider storage
-- Author: Privycs Development Team
-- Date: 2025-11-19

BEGIN;

-- ============================================================================
-- STEP 1: Drop Triggers
-- ============================================================================

DROP TRIGGER IF EXISTS trigger_peer_routing_rules_updated_at ON peer_routing_rules;
DROP FUNCTION IF EXISTS update_peer_routing_rules_updated_at();

DROP TRIGGER IF EXISTS trigger_overlay_providers_updated_at ON overlay_providers;
DROP FUNCTION IF EXISTS update_overlay_providers_updated_at();

-- ============================================================================
-- STEP 2: Drop peer_routing_rules Table
-- ============================================================================

DROP TABLE IF EXISTS peer_routing_rules CASCADE;

-- ============================================================================
-- STEP 3: Revert overlay_routing_policies Changes
-- ============================================================================

ALTER TABLE overlay_routing_policies
  DROP COLUMN IF EXISTS current_routing_interface_id,
  DROP CONSTRAINT IF EXISTS overlay_routing_policies_routing_strategy_check;

-- ============================================================================
-- STEP 4: Rename server_routing_links back to interface_overlay_providers
-- ============================================================================

ALTER TABLE IF EXISTS server_routing_links
  RENAME TO interface_overlay_providers;

-- Rename indexes back
ALTER INDEX IF EXISTS server_routing_links_pkey
  RENAME TO interface_overlay_providers_pkey;

ALTER INDEX IF EXISTS idx_server_routing_interface
  RENAME TO idx_interface_providers_interface;

ALTER INDEX IF EXISTS idx_server_routing_provider
  RENAME TO idx_interface_providers_provider;

ALTER INDEX IF EXISTS idx_server_routing_priority
  RENAME TO idx_interface_providers_priority;

-- Rename foreign key constraints back
ALTER TABLE interface_overlay_providers
  DROP CONSTRAINT IF EXISTS server_routing_links_interface_id_fkey,
  DROP CONSTRAINT IF EXISTS server_routing_links_provider_id_fkey,
  DROP CONSTRAINT IF EXISTS server_routing_links_added_by_fkey;

ALTER TABLE interface_overlay_providers
  ADD CONSTRAINT interface_overlay_providers_interface_id_fkey
    FOREIGN KEY (interface_id) REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,
  ADD CONSTRAINT interface_overlay_providers_provider_id_fkey
    FOREIGN KEY (provider_id) REFERENCES overlay_providers(id) ON DELETE CASCADE,
  ADD CONSTRAINT interface_overlay_providers_added_by_fkey
    FOREIGN KEY (added_by) REFERENCES users(id) ON DELETE SET NULL;

-- ============================================================================
-- STEP 5: Rename Peer Fields Back to Original Names
-- ============================================================================

DO $$
BEGIN
  -- Rename peer_public_key back to public_key
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_name = 'overlay_providers'
    AND column_name = 'peer_public_key'
  ) THEN
    ALTER TABLE overlay_providers RENAME COLUMN peer_public_key TO public_key;
  END IF;

  -- Rename peer_endpoint back to endpoint
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_name = 'overlay_providers'
    AND column_name = 'peer_endpoint'
  ) THEN
    ALTER TABLE overlay_providers RENAME COLUMN peer_endpoint TO endpoint;
  END IF;

  -- Rename peer_preshared_key back to preshared_key
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_name = 'overlay_providers'
    AND column_name = 'peer_preshared_key'
  ) THEN
    ALTER TABLE overlay_providers RENAME COLUMN peer_preshared_key TO preshared_key;
  END IF;

  -- Rename peer_persistent_keepalive back to persistent_keepalive
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_name = 'overlay_providers'
    AND column_name = 'peer_persistent_keepalive'
  ) THEN
    ALTER TABLE overlay_providers RENAME COLUMN peer_persistent_keepalive TO persistent_keepalive;
  END IF;

  -- Rename peer_allowed_ips back to allowed_ips
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_name = 'overlay_providers'
    AND column_name = 'peer_allowed_ips'
  ) THEN
    ALTER TABLE overlay_providers RENAME COLUMN peer_allowed_ips TO allowed_ips;
  END IF;
END $$;

-- Update unique constraint back
ALTER TABLE overlay_providers
  DROP CONSTRAINT IF EXISTS overlay_providers_peer_public_key_key;

ALTER TABLE overlay_providers
  ADD CONSTRAINT overlay_providers_public_key_key UNIQUE (public_key);

-- ============================================================================
-- STEP 6: Remove Interface Configuration Columns
-- ============================================================================

ALTER TABLE overlay_providers
  DROP COLUMN IF EXISTS interface_name,
  DROP COLUMN IF EXISTS client_private_key,
  DROP COLUMN IF EXISTS client_address,
  DROP COLUMN IF EXISTS client_dns,
  DROP COLUMN IF EXISTS peer_allowed_ips;

-- ============================================================================
-- Rollback Complete
-- ============================================================================

COMMIT;
