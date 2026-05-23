-- ============================================================================
-- OPENVPN PERSISTENT TUNNEL MIGRATION
-- ============================================================================
-- Version: 1.0.0
-- Date: 2025-12-13
-- Description: Adds persistent_tunnel column to openvpn_clients table
--              When enabled, prevents mobile clients from disconnecting
--              when the device goes into sleep mode.
-- Compliance: CLAUDE.md - Parameterized queries, proper indexes
-- ============================================================================

-- Add persistent_tunnel column to openvpn_clients
-- Default to true for better mobile experience (iPhone, Android)
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'openvpn_clients' AND column_name = 'persistent_tunnel'
    ) THEN
        ALTER TABLE openvpn_clients
        ADD COLUMN persistent_tunnel BOOLEAN DEFAULT true;

        -- Set existing clients to persistent by default
        UPDATE openvpn_clients SET persistent_tunnel = true WHERE persistent_tunnel IS NULL;

        RAISE NOTICE 'Added persistent_tunnel column to openvpn_clients table';
    ELSE
        RAISE NOTICE 'Column persistent_tunnel already exists in openvpn_clients table';
    END IF;
END $$;

COMMENT ON COLUMN openvpn_clients.persistent_tunnel IS 'When true, client config includes ping-restart 0 to prevent timeout during device sleep';

-- ============================================================================
-- VERIFICATION
-- ============================================================================

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'openvpn_clients' AND column_name = 'persistent_tunnel'
    ) THEN
        RAISE NOTICE 'Migration 060 completed successfully: persistent_tunnel column exists';
    ELSE
        RAISE EXCEPTION 'Migration 060 failed: persistent_tunnel column not found';
    END IF;
END $$;

SELECT 'OpenVPN persistent tunnel migration completed successfully' AS status;
