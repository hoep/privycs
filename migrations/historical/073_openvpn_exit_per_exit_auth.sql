-- ============================================================================
-- OPENVPN EXIT PER-EXIT AUTHENTICATION MIGRATION
-- ============================================================================
-- Version: 1.0.0
-- Date: 2026-01-05
-- Description: Adds per-exit authentication fields to openvpn_overlay_exits
--              Allows individual exit points to override provider-level auth
-- Compliance: CLAUDE.md - AES-256-GCM encryption for sensitive data
-- ============================================================================

BEGIN;

-- ============================================================================
-- PART 1: ADD AUTH COLUMNS TO OPENVPN_OVERLAY_EXITS
-- ============================================================================

-- Add auth_username column (per-exit username override)
ALTER TABLE openvpn_overlay_exits
ADD COLUMN IF NOT EXISTS auth_username VARCHAR(255);

-- Add auth_password_encrypted column (per-exit password override, AES-256-GCM encrypted)
ALTER TABLE openvpn_overlay_exits
ADD COLUMN IF NOT EXISTS auth_password_encrypted TEXT;

-- Add extra_config column for additional OpenVPN directives
ALTER TABLE openvpn_overlay_exits
ADD COLUMN IF NOT EXISTS extra_config TEXT;

-- Add column comments
COMMENT ON COLUMN openvpn_overlay_exits.auth_username IS 'Per-exit authentication username (overrides provider-level auth)';
COMMENT ON COLUMN openvpn_overlay_exits.auth_password_encrypted IS 'Per-exit authentication password encrypted with AES-256-GCM (overrides provider-level auth)';
COMMENT ON COLUMN openvpn_overlay_exits.extra_config IS 'Additional OpenVPN configuration directives for this specific exit';

-- ============================================================================
-- PART 2: VERIFICATION
-- ============================================================================

DO $$
DECLARE
    v_auth_username_exists BOOLEAN;
    v_auth_password_exists BOOLEAN;
    v_extra_config_exists BOOLEAN;
BEGIN
    -- Check if columns exist
    SELECT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'openvpn_overlay_exits'
        AND column_name = 'auth_username'
    ) INTO v_auth_username_exists;

    SELECT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'openvpn_overlay_exits'
        AND column_name = 'auth_password_encrypted'
    ) INTO v_auth_password_exists;

    SELECT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'openvpn_overlay_exits'
        AND column_name = 'extra_config'
    ) INTO v_extra_config_exists;

    IF NOT v_auth_username_exists THEN
        RAISE EXCEPTION 'Column auth_username was not created';
    END IF;

    IF NOT v_auth_password_exists THEN
        RAISE EXCEPTION 'Column auth_password_encrypted was not created';
    END IF;

    IF NOT v_extra_config_exists THEN
        RAISE EXCEPTION 'Column extra_config was not created';
    END IF;

    RAISE NOTICE 'Per-exit authentication columns added successfully';
END $$;

COMMIT;

SELECT 'OpenVPN per-exit authentication migration completed successfully' AS status;
