-- ============================================================================
-- OPENVPN CLIENT TEMPLATES - VPN PROVIDER DEFAULTS
-- ============================================================================
-- Version: 1.0.0
-- Date: 2026-01-06
-- Description: Adds default_username and default_password columns to
--              openvpn_client_templates for VPN provider templates
-- Compliance: CLAUDE.md - Parameterized queries, proper indexes
-- ============================================================================

-- Add default_username column for VPN provider templates
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'openvpn_client_templates' AND column_name = 'default_username'
    ) THEN
        ALTER TABLE openvpn_client_templates
            ADD COLUMN default_username VARCHAR(255);

        RAISE NOTICE 'Added default_username column to openvpn_client_templates';
    END IF;
END $$;

-- Add default_password column for VPN provider templates
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'openvpn_client_templates' AND column_name = 'default_password'
    ) THEN
        ALTER TABLE openvpn_client_templates
            ADD COLUMN default_password VARCHAR(255);

        RAISE NOTICE 'Added default_password column to openvpn_client_templates';
    END IF;
END $$;

-- ============================================================================
-- COMMENTS
-- ============================================================================

COMMENT ON COLUMN openvpn_client_templates.default_username IS
    'Default VPN provider username for overlay_providers interfaces - pre-filled when creating exit points';

COMMENT ON COLUMN openvpn_client_templates.default_password IS
    'Default VPN provider password for overlay_providers interfaces - pre-filled when creating exit points';

-- ============================================================================
-- VERIFICATION
-- ============================================================================

DO $$
DECLARE
    username_exists BOOLEAN;
    password_exists BOOLEAN;
BEGIN
    SELECT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'openvpn_client_templates' AND column_name = 'default_username'
    ) INTO username_exists;

    SELECT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'openvpn_client_templates' AND column_name = 'default_password'
    ) INTO password_exists;

    IF NOT username_exists THEN
        RAISE EXCEPTION 'default_username column was not added to openvpn_client_templates';
    END IF;

    IF NOT password_exists THEN
        RAISE EXCEPTION 'default_password column was not added to openvpn_client_templates';
    END IF;

    RAISE NOTICE 'OpenVPN Client Templates provider defaults migration completed successfully';
END $$;

SELECT 'OpenVPN Client Templates provider defaults migration completed' AS status;
