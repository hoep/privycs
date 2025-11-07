-- ============================================================================
-- MIGRATION 043: KILL SWITCH CONFIGURATION TABLE
-- ============================================================================
--
-- Creates the kill_switch_config table for per-interface kill switch settings
-- with whitelist management for local network exceptions.
--
-- COMPLIANCE: CLAUDE.md
-- - Zero hardcoded values (all configurable)
-- - Comprehensive constraints and validation
-- - Audit trail with timestamps
-- - Soft delete support

-- Drop existing table if exists (for re-run safety)
DROP TABLE IF EXISTS kill_switch_config CASCADE;

-- ============================================================================
-- KILL SWITCH CONFIGURATION TABLE
-- ============================================================================

CREATE TABLE IF NOT EXISTS kill_switch_config (
    -- Primary identification
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    interface_id INTEGER NOT NULL UNIQUE REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,

    -- Kill switch settings
    enabled BOOLEAN NOT NULL DEFAULT false,
    mode VARCHAR(20) NOT NULL DEFAULT 'strict' CHECK (mode IN ('strict', 'relaxed', 'custom')),

    -- Network allowances
    allow_lan BOOLEAN NOT NULL DEFAULT true,
    allow_loopback BOOLEAN NOT NULL DEFAULT true,
    allowed_subnets JSONB DEFAULT '[]'::jsonb,
    blocked_subnets JSONB DEFAULT '[]'::jsonb,
    allowed_ports JSONB DEFAULT '[]'::jsonb,
    blocked_ports JSONB DEFAULT '[]'::jsonb,

    -- DNS configuration
    dns_servers JSONB DEFAULT '[]'::jsonb,
    dns_leak_protection BOOLEAN NOT NULL DEFAULT true,

    -- Advanced protection features
    leak_protection BOOLEAN NOT NULL DEFAULT true,
    ipv6_protection BOOLEAN NOT NULL DEFAULT true,
    webrtc_protection BOOLEAN NOT NULL DEFAULT false,

    -- Auto-reconnect settings
    auto_reconnect BOOLEAN NOT NULL DEFAULT false,
    reconnect_interval INTEGER DEFAULT 30 CHECK (reconnect_interval > 0),
    reconnect_max_attempts INTEGER DEFAULT 5 CHECK (reconnect_max_attempts > 0),

    -- Status tracking
    active BOOLEAN NOT NULL DEFAULT false,
    last_enabled_at TIMESTAMP WITH TIME ZONE,
    last_disabled_at TIMESTAMP WITH TIME ZONE,
    rules_count INTEGER DEFAULT 0,

    -- Audit trail
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by VARCHAR(255),
    updated_by VARCHAR(255),

    -- Soft delete
    deleted_at TIMESTAMP WITH TIME ZONE,

    -- Metadata
    metadata JSONB DEFAULT '{}'::jsonb
);

-- ============================================================================
-- INDEXES FOR PERFORMANCE
-- ============================================================================

-- Interface lookup (most common query)
CREATE INDEX idx_kill_switch_config_interface_id ON kill_switch_config(interface_id);

-- Status queries
CREATE INDEX idx_kill_switch_config_enabled ON kill_switch_config(enabled) WHERE deleted_at IS NULL;
CREATE INDEX idx_kill_switch_config_active ON kill_switch_config(active) WHERE deleted_at IS NULL;

-- Audit queries
CREATE INDEX idx_kill_switch_config_created_at ON kill_switch_config(created_at);
CREATE INDEX idx_kill_switch_config_updated_at ON kill_switch_config(updated_at);

-- Soft delete support
CREATE INDEX idx_kill_switch_config_deleted_at ON kill_switch_config(deleted_at);

-- Composite index for enabled interfaces
CREATE INDEX idx_kill_switch_config_enabled_active
    ON kill_switch_config(interface_id, enabled, active)
    WHERE deleted_at IS NULL;

-- ============================================================================
-- TRIGGERS FOR AUTOMATIC TIMESTAMP UPDATES
-- ============================================================================

CREATE OR REPLACE FUNCTION update_kill_switch_config_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_kill_switch_config_updated_at
    BEFORE UPDATE ON kill_switch_config
    FOR EACH ROW
    EXECUTE FUNCTION update_kill_switch_config_timestamp();

-- ============================================================================
-- TRIGGER FOR ENABLED STATUS TRACKING
-- ============================================================================

CREATE OR REPLACE FUNCTION track_kill_switch_enabled_status()
RETURNS TRIGGER AS $$
BEGIN
    -- Track when kill switch is enabled
    IF NEW.enabled = true AND (OLD.enabled IS NULL OR OLD.enabled = false) THEN
        NEW.last_enabled_at = NOW();
        NEW.active = true;
    END IF;

    -- Track when kill switch is disabled
    IF NEW.enabled = false AND OLD.enabled = true THEN
        NEW.last_disabled_at = NOW();
        NEW.active = false;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_kill_switch_enabled_tracking
    BEFORE UPDATE ON kill_switch_config
    FOR EACH ROW
    EXECUTE FUNCTION track_kill_switch_enabled_status();

-- ============================================================================
-- HELPER FUNCTIONS
-- ============================================================================

-- Get active kill switch configurations
CREATE OR REPLACE FUNCTION get_active_kill_switches()
RETURNS TABLE (
    interface_id INTEGER,
    mode VARCHAR(20),
    rules_count INTEGER,
    last_enabled_at TIMESTAMP WITH TIME ZONE
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        ksc.interface_id,
        ksc.mode,
        ksc.rules_count,
        ksc.last_enabled_at
    FROM kill_switch_config ksc
    WHERE ksc.enabled = true
      AND ksc.active = true
      AND ksc.deleted_at IS NULL
    ORDER BY ksc.last_enabled_at DESC;
END;
$$ LANGUAGE plpgsql STABLE;

-- Get kill switch configuration for interface
CREATE OR REPLACE FUNCTION get_kill_switch_for_interface(p_interface_id INTEGER)
RETURNS TABLE (
    id UUID,
    enabled BOOLEAN,
    mode VARCHAR(20),
    allow_lan BOOLEAN,
    allow_loopback BOOLEAN,
    allowed_subnets JSONB,
    blocked_subnets JSONB,
    leak_protection BOOLEAN,
    ipv6_protection BOOLEAN,
    dns_leak_protection BOOLEAN,
    active BOOLEAN
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        ksc.id,
        ksc.enabled,
        ksc.mode,
        ksc.allow_lan,
        ksc.allow_loopback,
        ksc.allowed_subnets,
        ksc.blocked_subnets,
        ksc.leak_protection,
        ksc.ipv6_protection,
        ksc.dns_leak_protection,
        ksc.active
    FROM kill_switch_config ksc
    WHERE ksc.interface_id = p_interface_id
      AND ksc.deleted_at IS NULL
    LIMIT 1;
END;
$$ LANGUAGE plpgsql STABLE;

-- Count enabled kill switches
CREATE OR REPLACE FUNCTION count_enabled_kill_switches()
RETURNS INTEGER AS $$
BEGIN
    RETURN (
        SELECT COUNT(*)::INTEGER
        FROM kill_switch_config
        WHERE enabled = true
          AND active = true
          AND deleted_at IS NULL
    );
END;
$$ LANGUAGE plpgsql STABLE;

-- ============================================================================
-- VALIDATION FUNCTION
-- ============================================================================

CREATE OR REPLACE FUNCTION validate_kill_switch_config()
RETURNS TRIGGER AS $$
BEGIN
    -- Validate mode
    IF NEW.mode NOT IN ('strict', 'relaxed', 'custom') THEN
        RAISE EXCEPTION 'Invalid kill switch mode: %. Must be strict, relaxed, or custom', NEW.mode;
    END IF;

    -- Validate reconnect interval
    IF NEW.auto_reconnect = true AND (NEW.reconnect_interval IS NULL OR NEW.reconnect_interval <= 0) THEN
        RAISE EXCEPTION 'Reconnect interval must be positive when auto_reconnect is enabled';
    END IF;

    -- Validate JSONB arrays
    IF NEW.allowed_subnets IS NOT NULL AND jsonb_typeof(NEW.allowed_subnets) != 'array' THEN
        RAISE EXCEPTION 'allowed_subnets must be a JSON array';
    END IF;

    IF NEW.blocked_subnets IS NOT NULL AND jsonb_typeof(NEW.blocked_subnets) != 'array' THEN
        RAISE EXCEPTION 'blocked_subnets must be a JSON array';
    END IF;

    IF NEW.allowed_ports IS NOT NULL AND jsonb_typeof(NEW.allowed_ports) != 'array' THEN
        RAISE EXCEPTION 'allowed_ports must be a JSON array';
    END IF;

    IF NEW.blocked_ports IS NOT NULL AND jsonb_typeof(NEW.blocked_ports) != 'array' THEN
        RAISE EXCEPTION 'blocked_ports must be a JSON array';
    END IF;

    IF NEW.dns_servers IS NOT NULL AND jsonb_typeof(NEW.dns_servers) != 'array' THEN
        RAISE EXCEPTION 'dns_servers must be a JSON array';
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_validate_kill_switch_config
    BEFORE INSERT OR UPDATE ON kill_switch_config
    FOR EACH ROW
    EXECUTE FUNCTION validate_kill_switch_config();

-- ============================================================================
-- VIEW FOR KILL SWITCH STATISTICS
-- ============================================================================

CREATE OR REPLACE VIEW kill_switch_statistics AS
SELECT
    COUNT(*)::INTEGER AS total_configs,
    COUNT(*) FILTER (WHERE enabled = true)::INTEGER AS enabled_count,
    COUNT(*) FILTER (WHERE active = true)::INTEGER AS active_count,
    COUNT(*) FILTER (WHERE mode = 'strict')::INTEGER AS strict_mode_count,
    COUNT(*) FILTER (WHERE mode = 'relaxed')::INTEGER AS relaxed_mode_count,
    COUNT(*) FILTER (WHERE mode = 'custom')::INTEGER AS custom_mode_count,
    COUNT(*) FILTER (WHERE leak_protection = true)::INTEGER AS leak_protection_count,
    COUNT(*) FILTER (WHERE ipv6_protection = true)::INTEGER AS ipv6_protection_count,
    COUNT(*) FILTER (WHERE dns_leak_protection = true)::INTEGER AS dns_leak_protection_count,
    COUNT(*) FILTER (WHERE auto_reconnect = true)::INTEGER AS auto_reconnect_count,
    AVG(rules_count)::NUMERIC(10,2) AS avg_rules_count,
    MAX(last_enabled_at) AS most_recent_enable
FROM kill_switch_config
WHERE deleted_at IS NULL;

-- ============================================================================
-- GRANT PERMISSIONS
-- ============================================================================

-- Grant SELECT on view to application user
GRANT SELECT ON kill_switch_statistics TO privycs_user;

-- Grant function execution permissions
GRANT EXECUTE ON FUNCTION get_active_kill_switches() TO privycs_user;
GRANT EXECUTE ON FUNCTION get_kill_switch_for_interface(INTEGER) TO privycs_user;
GRANT EXECUTE ON FUNCTION count_enabled_kill_switches() TO privycs_user;

-- ============================================================================
-- COMMENTS FOR DOCUMENTATION
-- ============================================================================

COMMENT ON TABLE kill_switch_config IS 'Kill switch configuration for VPN interfaces with whitelist management';
COMMENT ON COLUMN kill_switch_config.mode IS 'Kill switch mode: strict (block all), relaxed (allow LAN), custom (user-defined rules)';
COMMENT ON COLUMN kill_switch_config.allowed_subnets IS 'JSONB array of whitelisted subnets (e.g., ["192.168.0.0/24", "10.0.0.0/8"])';
COMMENT ON COLUMN kill_switch_config.blocked_subnets IS 'JSONB array of blacklisted subnets';
COMMENT ON COLUMN kill_switch_config.allowed_ports IS 'JSONB array of whitelisted ports (e.g., [22, 80, 443])';
COMMENT ON COLUMN kill_switch_config.blocked_ports IS 'JSONB array of blacklisted ports';
COMMENT ON COLUMN kill_switch_config.dns_servers IS 'JSONB array of allowed DNS servers';
COMMENT ON COLUMN kill_switch_config.leak_protection IS 'Enable general leak protection mechanisms';
COMMENT ON COLUMN kill_switch_config.ipv6_protection IS 'Block all IPv6 traffic when VPN is down';
COMMENT ON COLUMN kill_switch_config.dns_leak_protection IS 'Prevent DNS queries outside VPN tunnel';
COMMENT ON COLUMN kill_switch_config.webrtc_protection IS 'Block WebRTC to prevent IP leaks';
COMMENT ON COLUMN kill_switch_config.auto_reconnect IS 'Automatically attempt to reconnect on VPN failure';
COMMENT ON COLUMN kill_switch_config.reconnect_interval IS 'Seconds between reconnection attempts';
COMMENT ON COLUMN kill_switch_config.rules_count IS 'Number of active firewall rules';
COMMENT ON COLUMN kill_switch_config.active IS 'Whether kill switch is currently active (enabled and rules applied)';

-- Migration complete
