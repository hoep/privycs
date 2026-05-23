-- Migration: Transform Overlay Providers to Complete Routing Interfaces
-- Description: Extends overlay_providers to store complete WireGuard interface configurations
--              for routing/egress purposes, enabling policy-based routing through VPN providers
-- Author: Privycs Development Team
-- Date: 2025-11-19

BEGIN;

-- ============================================================================
-- STEP 1: Add Interface Configuration Columns
-- ============================================================================

ALTER TABLE overlay_providers
  ADD COLUMN IF NOT EXISTS interface_name VARCHAR(15) UNIQUE,
  ADD COLUMN IF NOT EXISTS client_private_key TEXT,
  ADD COLUMN IF NOT EXISTS client_address INET,
  ADD COLUMN IF NOT EXISTS client_dns TEXT[];

-- ============================================================================
-- STEP 2: Rename Peer Fields for Clarity
-- ============================================================================

DO $$
BEGIN
  -- Rename public_key to peer_public_key
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_name = 'overlay_providers' AND column_name = 'public_key'
  ) THEN
    ALTER TABLE overlay_providers RENAME COLUMN public_key TO peer_public_key;
  END IF;

  -- Rename endpoint to peer_endpoint
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_name = 'overlay_providers' AND column_name = 'endpoint'
  ) THEN
    ALTER TABLE overlay_providers RENAME COLUMN endpoint TO peer_endpoint;
  END IF;

  -- Rename preshared_key to peer_preshared_key
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_name = 'overlay_providers' AND column_name = 'preshared_key'
  ) THEN
    ALTER TABLE overlay_providers RENAME COLUMN preshared_key TO peer_preshared_key;
  END IF;

  -- Rename persistent_keepalive to peer_persistent_keepalive
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_name = 'overlay_providers' AND column_name = 'persistent_keepalive'
  ) THEN
    ALTER TABLE overlay_providers RENAME COLUMN persistent_keepalive TO peer_persistent_keepalive;
  END IF;

  -- Rename allowed_ips to peer_allowed_ips
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_name = 'overlay_providers' AND column_name = 'allowed_ips'
  ) THEN
    ALTER TABLE overlay_providers RENAME COLUMN allowed_ips TO peer_allowed_ips;
  END IF;

  -- Change type of peer_allowed_ips from text to text[] if needed
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_name = 'overlay_providers'
    AND column_name = 'peer_allowed_ips'
    AND data_type = 'text'
  ) THEN
    -- Drop default first
    ALTER TABLE overlay_providers ALTER COLUMN peer_allowed_ips DROP DEFAULT;
    -- Convert type
    ALTER TABLE overlay_providers ALTER COLUMN peer_allowed_ips TYPE TEXT[]
      USING string_to_array(peer_allowed_ips, ', ');
    -- Set new array default
    ALTER TABLE overlay_providers ALTER COLUMN peer_allowed_ips SET DEFAULT ARRAY['0.0.0.0/0', '::/0'];
  END IF;
END $$;

-- Update unique constraint
ALTER TABLE overlay_providers DROP CONSTRAINT IF EXISTS overlay_providers_public_key_key;
ALTER TABLE overlay_providers ADD CONSTRAINT overlay_providers_peer_public_key_key UNIQUE (peer_public_key);

-- ============================================================================
-- STEP 3: Rename Junction Table
-- ============================================================================

ALTER TABLE IF EXISTS interface_overlay_providers RENAME TO server_routing_links;

-- Rename indexes
ALTER INDEX IF EXISTS interface_overlay_providers_pkey RENAME TO server_routing_links_pkey;
ALTER INDEX IF EXISTS idx_interface_providers_interface RENAME TO idx_server_routing_interface;
ALTER INDEX IF EXISTS idx_interface_providers_provider RENAME TO idx_server_routing_provider;
ALTER INDEX IF EXISTS idx_interface_providers_priority RENAME TO idx_server_routing_priority;

-- Update foreign key constraints
ALTER TABLE server_routing_links DROP CONSTRAINT IF EXISTS interface_overlay_providers_interface_id_fkey;
ALTER TABLE server_routing_links DROP CONSTRAINT IF EXISTS interface_overlay_providers_provider_id_fkey;
ALTER TABLE server_routing_links DROP CONSTRAINT IF EXISTS interface_overlay_providers_added_by_fkey;

ALTER TABLE server_routing_links
  ADD CONSTRAINT server_routing_links_interface_id_fkey
    FOREIGN KEY (interface_id) REFERENCES wireguard_interfaces(id) ON DELETE CASCADE;

ALTER TABLE server_routing_links
  ADD CONSTRAINT server_routing_links_provider_id_fkey
    FOREIGN KEY (provider_id) REFERENCES overlay_providers(id) ON DELETE CASCADE;

ALTER TABLE server_routing_links
  ADD CONSTRAINT server_routing_links_added_by_fkey
    FOREIGN KEY (added_by) REFERENCES users(id) ON DELETE SET NULL;

-- ============================================================================
-- STEP 4: Create Peer Routing Rules Table
-- ============================================================================

CREATE TABLE IF NOT EXISTS peer_routing_rules (
  id SERIAL PRIMARY KEY,
  server_interface_id INTEGER NOT NULL REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,
  peer_country_code VARCHAR(2),
  peer_id INTEGER REFERENCES wireguard_peers(id) ON DELETE CASCADE,
  routing_interface_id UUID NOT NULL REFERENCES overlay_providers(id) ON DELETE CASCADE,
  priority INTEGER DEFAULT 0,
  enabled BOOLEAN DEFAULT TRUE,
  created_by VARCHAR(255) REFERENCES users(id) ON DELETE SET NULL,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
  updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

  CONSTRAINT peer_routing_rules_country_code_check
    CHECK (peer_country_code ~ '^[A-Z]{2}$' OR peer_country_code IS NULL),

  CONSTRAINT peer_routing_rules_selector_check
    CHECK (
      (peer_country_code IS NOT NULL AND peer_id IS NULL) OR
      (peer_country_code IS NULL AND peer_id IS NOT NULL)
    )
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_peer_routing_rules_interface ON peer_routing_rules(server_interface_id);
CREATE INDEX IF NOT EXISTS idx_peer_routing_rules_country ON peer_routing_rules(peer_country_code) WHERE peer_country_code IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_peer_routing_rules_peer ON peer_routing_rules(peer_id) WHERE peer_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_peer_routing_rules_routing_interface ON peer_routing_rules(routing_interface_id);

-- Unique constraints
CREATE UNIQUE INDEX IF NOT EXISTS idx_peer_routing_rules_unique_country
  ON peer_routing_rules(server_interface_id, peer_country_code)
  WHERE peer_country_code IS NOT NULL AND enabled = TRUE;

CREATE UNIQUE INDEX IF NOT EXISTS idx_peer_routing_rules_unique_peer
  ON peer_routing_rules(server_interface_id, peer_id)
  WHERE peer_id IS NOT NULL AND enabled = TRUE;

-- ============================================================================
-- STEP 5: Update overlay_routing_policies
-- ============================================================================

ALTER TABLE overlay_routing_policies
  ADD COLUMN IF NOT EXISTS current_routing_interface_id UUID REFERENCES overlay_providers(id) ON DELETE SET NULL;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_name = 'overlay_routing_policies' AND column_name = 'routing_strategy'
  ) THEN
    ALTER TABLE overlay_routing_policies ADD COLUMN routing_strategy VARCHAR(50) DEFAULT 'manual';
  END IF;
END $$;

ALTER TABLE overlay_routing_policies DROP CONSTRAINT IF EXISTS overlay_routing_policies_routing_strategy_check;
ALTER TABLE overlay_routing_policies
  ADD CONSTRAINT overlay_routing_policies_routing_strategy_check
    CHECK (routing_strategy IN ('round-robin', 'failover', 'geo-based', 'load-based', 'manual'));

-- ============================================================================
-- STEP 6: Create Triggers
-- ============================================================================

CREATE OR REPLACE FUNCTION update_overlay_providers_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trigger_overlay_providers_updated_at ON overlay_providers;
CREATE TRIGGER trigger_overlay_providers_updated_at
  BEFORE UPDATE ON overlay_providers
  FOR EACH ROW
  EXECUTE FUNCTION update_overlay_providers_updated_at();

CREATE OR REPLACE FUNCTION update_peer_routing_rules_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trigger_peer_routing_rules_updated_at ON peer_routing_rules;
CREATE TRIGGER trigger_peer_routing_rules_updated_at
  BEFORE UPDATE ON peer_routing_rules
  FOR EACH ROW
  EXECUTE FUNCTION update_peer_routing_rules_updated_at();

-- ============================================================================
-- STEP 7: Grant Permissions
-- ============================================================================

GRANT SELECT, INSERT, UPDATE, DELETE ON peer_routing_rules TO privycs;
GRANT USAGE, SELECT ON SEQUENCE peer_routing_rules_id_seq TO privycs;

COMMIT;
