-- ============================================================================
-- DATA PLANE ACCESS CONTROL MIGRATION
-- ============================================================================
-- Version: 1.0.0
-- Date: 2025-01-24
-- Description: Implements user-based network access control with groups and peers
-- Documentation: docs/DATA_PLANE_INTERFACES.md
-- CLAUDE.md Compliance: MANDATORY
-- Architecture: Agent-based firewall enforcement with gateway coordination

-- ============================================================================
-- TABLE: user_groups
-- ============================================================================
-- User groups for bulk network access management

CREATE TABLE user_groups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    group_name VARCHAR(100) NOT NULL UNIQUE,
    description TEXT,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,
    metadata JSONB DEFAULT '{}'::jsonb
);

COMMENT ON TABLE user_groups IS 'User groups for bulk network access management';
COMMENT ON COLUMN user_groups.group_name IS 'Unique group name (e.g., Engineering, HR, Finance)';
COMMENT ON COLUMN user_groups.is_active IS 'Whether group is active (inactive groups do not grant access)';

CREATE INDEX idx_user_groups_name ON user_groups(group_name) WHERE is_active = TRUE;
CREATE INDEX idx_user_groups_active ON user_groups(is_active);
CREATE INDEX idx_user_groups_created ON user_groups(created_at DESC);

-- ============================================================================
-- TABLE: user_group_members
-- ============================================================================
-- Many-to-many relationship between users and groups

CREATE TABLE user_group_members (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_group_id UUID NOT NULL REFERENCES user_groups(id) ON DELETE CASCADE,
    user_id VARCHAR(255) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    is_active BOOLEAN DEFAULT TRUE,
    added_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    added_by UUID,
    metadata JSONB DEFAULT '{}'::jsonb,
    CONSTRAINT unique_user_group_member UNIQUE(user_group_id, user_id)
);

COMMENT ON TABLE user_group_members IS 'User membership in groups';
COMMENT ON COLUMN user_group_members.is_active IS 'Whether membership is active';

CREATE INDEX idx_user_group_members_group ON user_group_members(user_group_id);
CREATE INDEX idx_user_group_members_user ON user_group_members(user_id);
CREATE INDEX idx_user_group_members_active ON user_group_members(is_active) WHERE is_active = TRUE;

-- ============================================================================
-- TABLE: group_network_access
-- ============================================================================
-- Network access grants for entire groups

CREATE TABLE group_network_access (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_group_id UUID NOT NULL REFERENCES user_groups(id) ON DELETE CASCADE,
    network_id UUID NOT NULL REFERENCES networks(id) ON DELETE CASCADE,
    access_type VARCHAR(50) NOT NULL CHECK (access_type IN ('full', 'ssh_only', 'web_only', 'rdp_only', 'custom')),
    allowed_protocols TEXT[],
    allowed_ports INTEGER[],
    denied_ports INTEGER[],
    is_active BOOLEAN DEFAULT TRUE,
    priority INTEGER DEFAULT 100,
    starts_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,
    metadata JSONB DEFAULT '{}'::jsonb,
    CONSTRAINT unique_group_network UNIQUE(user_group_id, network_id)
);

COMMENT ON TABLE group_network_access IS 'Network access grants for user groups';
COMMENT ON COLUMN group_network_access.access_type IS 'Type of access: full, ssh_only, web_only, rdp_only, custom';
COMMENT ON COLUMN group_network_access.allowed_protocols IS 'Array of allowed protocols (tcp, udp, icmp) for custom access';
COMMENT ON COLUMN group_network_access.allowed_ports IS 'Array of allowed ports for custom access';
COMMENT ON COLUMN group_network_access.denied_ports IS 'Array of explicitly denied ports';
COMMENT ON COLUMN group_network_access.priority IS 'Priority for conflict resolution (lower = higher priority)';
COMMENT ON COLUMN group_network_access.starts_at IS 'Optional delayed activation timestamp';
COMMENT ON COLUMN group_network_access.expires_at IS 'Optional expiration timestamp';

CREATE INDEX idx_group_network_access_group ON group_network_access(user_group_id);
CREATE INDEX idx_group_network_access_network ON group_network_access(network_id);
CREATE INDEX idx_group_network_access_active ON group_network_access(is_active) WHERE is_active = TRUE;
CREATE INDEX idx_group_network_access_expires ON group_network_access(expires_at) WHERE expires_at IS NOT NULL;

-- ============================================================================
-- TABLE: user_network_access
-- ============================================================================
-- Direct network access grants for individual users

CREATE TABLE user_network_access (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id VARCHAR(255) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    network_id UUID NOT NULL REFERENCES networks(id) ON DELETE CASCADE,
    access_type VARCHAR(50) NOT NULL CHECK (access_type IN ('full', 'ssh_only', 'web_only', 'rdp_only', 'custom')),
    allowed_protocols TEXT[],
    allowed_ports INTEGER[],
    denied_ports INTEGER[],
    is_active BOOLEAN DEFAULT TRUE,
    priority INTEGER DEFAULT 100,
    starts_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,
    metadata JSONB DEFAULT '{}'::jsonb,
    CONSTRAINT unique_user_network UNIQUE(user_id, network_id)
);

COMMENT ON TABLE user_network_access IS 'Direct network access grants for individual users';
COMMENT ON COLUMN user_network_access.access_type IS 'Type of access: full, ssh_only, web_only, rdp_only, custom';
COMMENT ON COLUMN user_network_access.priority IS 'Priority for conflict resolution (lower = higher priority)';

CREATE INDEX idx_user_network_access_user ON user_network_access(user_id);
CREATE INDEX idx_user_network_access_network ON user_network_access(network_id);
CREATE INDEX idx_user_network_access_active ON user_network_access(is_active) WHERE is_active = TRUE;
CREATE INDEX idx_user_network_access_expires ON user_network_access(expires_at) WHERE expires_at IS NOT NULL;

-- ============================================================================
-- TABLE: vpn_peers
-- ============================================================================
-- VPN peer configurations with user assignment

CREATE TABLE vpn_peers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    peer_name VARCHAR(100) NOT NULL,
    user_id VARCHAR(255) REFERENCES users(id) ON DELETE SET NULL,
    interface_id UUID NOT NULL REFERENCES interfaces(id) ON DELETE CASCADE,
    peer_type VARCHAR(50) NOT NULL CHECK (peer_type IN ('wireguard', 'openvpn')),
    public_key TEXT,
    preshared_key TEXT,
    vpn_ip INET NOT NULL,
    allowed_ips CIDR[],
    endpoint VARCHAR(255),
    persistent_keepalive INTEGER,
    is_active BOOLEAN DEFAULT TRUE,
    last_handshake TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID,
    metadata JSONB DEFAULT '{}'::jsonb,
    CONSTRAINT unique_interface_public_key UNIQUE(interface_id, public_key),
    CONSTRAINT unique_interface_vpn_ip UNIQUE(interface_id, vpn_ip)
);

COMMENT ON TABLE vpn_peers IS 'VPN peer configurations with user assignment';
COMMENT ON COLUMN vpn_peers.user_id IS 'User owning this peer (NULL = unassigned)';
COMMENT ON COLUMN vpn_peers.public_key IS 'WireGuard public key (unique per interface)';
COMMENT ON COLUMN vpn_peers.preshared_key IS 'WireGuard preshared key (optional)';
COMMENT ON COLUMN vpn_peers.vpn_ip IS 'Allocated VPN IP address';
COMMENT ON COLUMN vpn_peers.allowed_ips IS 'Networks this peer can access (calculated from user access)';
COMMENT ON COLUMN vpn_peers.endpoint IS 'Last known peer endpoint (IP:port)';
COMMENT ON COLUMN vpn_peers.persistent_keepalive IS 'WireGuard keepalive interval in seconds';
COMMENT ON COLUMN vpn_peers.last_handshake IS 'Last successful WireGuard handshake';

CREATE INDEX idx_vpn_peers_user ON vpn_peers(user_id) WHERE user_id IS NOT NULL;
CREATE INDEX idx_vpn_peers_interface ON vpn_peers(interface_id);
CREATE INDEX idx_vpn_peers_public_key ON vpn_peers(public_key) WHERE public_key IS NOT NULL;
CREATE INDEX idx_vpn_peers_vpn_ip ON vpn_peers(vpn_ip);
CREATE INDEX idx_vpn_peers_active ON vpn_peers(is_active) WHERE is_active = TRUE;

-- ============================================================================
-- TABLE: firewall_rules_cache
-- ============================================================================
-- Cache of generated firewall rules for performance

CREATE TABLE firewall_rules_cache (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id VARCHAR(255) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    agent_id VARCHAR(255),
    rule_chain VARCHAR(100) NOT NULL,
    rule_type VARCHAR(50) NOT NULL CHECK (rule_type IN ('iptables', 'nftables')),
    rule_content TEXT NOT NULL,
    source_ip INET,
    destination_cidr CIDR,
    protocol VARCHAR(20),
    destination_port INTEGER,
    action VARCHAR(20) NOT NULL CHECK (action IN ('ACCEPT', 'DROP', 'REJECT')),
    is_applied BOOLEAN DEFAULT FALSE,
    applied_at TIMESTAMPTZ,
    generated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ,
    metadata JSONB DEFAULT '{}'::jsonb
);

COMMENT ON TABLE firewall_rules_cache IS 'Cache of generated firewall rules';
COMMENT ON COLUMN firewall_rules_cache.agent_id IS 'Agent that should apply this rule (NULL = gateway)';
COMMENT ON COLUMN firewall_rules_cache.rule_chain IS 'iptables chain (FORWARD, INPUT, OUTPUT)';
COMMENT ON COLUMN firewall_rules_cache.rule_content IS 'Complete iptables/nftables command';
COMMENT ON COLUMN firewall_rules_cache.is_applied IS 'Whether rule has been successfully applied';

CREATE INDEX idx_firewall_cache_user ON firewall_rules_cache(user_id);
CREATE INDEX idx_firewall_cache_agent ON firewall_rules_cache(agent_id) WHERE agent_id IS NOT NULL;
CREATE INDEX idx_firewall_cache_applied ON firewall_rules_cache(is_applied);
CREATE INDEX idx_firewall_cache_expires ON firewall_rules_cache(expires_at) WHERE expires_at IS NOT NULL;

-- ============================================================================
-- TABLE: network_access_audit_log
-- ============================================================================
-- Audit trail for network access attempts

CREATE TABLE network_access_audit_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id VARCHAR(255) REFERENCES users(id) ON DELETE SET NULL,
    agent_id VARCHAR(255),
    source_ip INET NOT NULL,
    destination_ip INET NOT NULL,
    destination_network_id UUID REFERENCES networks(id) ON DELETE SET NULL,
    protocol VARCHAR(20),
    destination_port INTEGER,
    action VARCHAR(20) NOT NULL CHECK (action IN ('ACCEPT', 'DROP', 'REJECT')),
    bytes_sent BIGINT DEFAULT 0,
    bytes_received BIGINT DEFAULT 0,
    packets_sent BIGINT DEFAULT 0,
    packets_received BIGINT DEFAULT 0,
    connection_duration INTEGER,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    metadata JSONB DEFAULT '{}'::jsonb
);

COMMENT ON TABLE network_access_audit_log IS 'Audit trail for network access attempts';
COMMENT ON COLUMN network_access_audit_log.user_id IS 'User who attempted access (nullable for GDPR compliance)';
COMMENT ON COLUMN network_access_audit_log.agent_id IS 'Agent that logged this event';
COMMENT ON COLUMN network_access_audit_log.action IS 'Firewall decision (ACCEPT, DROP, REJECT)';
COMMENT ON COLUMN network_access_audit_log.connection_duration IS 'Connection duration in seconds';

CREATE INDEX idx_network_access_audit_user ON network_access_audit_log(user_id) WHERE user_id IS NOT NULL;
CREATE INDEX idx_network_access_audit_agent ON network_access_audit_log(agent_id) WHERE agent_id IS NOT NULL;
CREATE INDEX idx_network_access_audit_time ON network_access_audit_log(created_at DESC);
CREATE INDEX idx_network_access_audit_dest ON network_access_audit_log(destination_network_id) WHERE destination_network_id IS NOT NULL;
CREATE INDEX idx_network_access_audit_action ON network_access_audit_log(action);
CREATE INDEX idx_network_access_audit_source ON network_access_audit_log(source_ip);

-- ============================================================================
-- FUNCTION: update_timestamp
-- ============================================================================
-- Trigger function to update updated_at timestamp

CREATE OR REPLACE FUNCTION update_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION update_timestamp IS 'Automatically update updated_at timestamp on row modification';

-- ============================================================================
-- TRIGGERS: Auto-update timestamps
-- ============================================================================

CREATE TRIGGER trg_user_groups_updated
BEFORE UPDATE ON user_groups
FOR EACH ROW EXECUTE FUNCTION update_timestamp();

CREATE TRIGGER trg_group_network_access_updated
BEFORE UPDATE ON group_network_access
FOR EACH ROW EXECUTE FUNCTION update_timestamp();

CREATE TRIGGER trg_user_network_access_updated
BEFORE UPDATE ON user_network_access
FOR EACH ROW EXECUTE FUNCTION update_timestamp();

CREATE TRIGGER trg_vpn_peers_updated
BEFORE UPDATE ON vpn_peers
FOR EACH ROW EXECUTE FUNCTION update_timestamp();

-- ============================================================================
-- FUNCTION: get_user_network_access_combined
-- ============================================================================
-- Get combined network access for user (direct + group memberships)

CREATE OR REPLACE FUNCTION get_user_network_access_combined(p_user_id VARCHAR(255))
RETURNS TABLE (
    network_id UUID,
    network_name VARCHAR,
    network_cidr CIDR,
    access_type VARCHAR,
    allowed_protocols TEXT[],
    allowed_ports INTEGER[],
    denied_ports INTEGER[],
    expires_at TIMESTAMPTZ,
    priority_level INTEGER,
    source_type VARCHAR,
    source_id UUID
) AS $$
BEGIN
    RETURN QUERY
    WITH user_direct_access AS (
        SELECT
            una.network_id,
            una.access_type,
            una.allowed_protocols,
            una.allowed_ports,
            una.denied_ports,
            una.expires_at,
            1 as priority_level,
            'direct' as source_type,
            NULL::UUID as source_id
        FROM user_network_access una
        WHERE una.user_id = p_user_id
          AND una.is_active = TRUE
          AND (una.starts_at IS NULL OR una.starts_at <= NOW())
          AND (una.expires_at IS NULL OR una.expires_at > NOW())
    ),
    user_group_access AS (
        SELECT
            gna.network_id,
            gna.access_type,
            gna.allowed_protocols,
            gna.allowed_ports,
            gna.denied_ports,
            gna.expires_at,
            2 as priority_level,
            'group' as source_type,
            gna.user_group_id as source_id
        FROM group_network_access gna
        JOIN user_group_members ugm ON gna.user_group_id = ugm.user_group_id
        WHERE ugm.user_id = p_user_id
          AND ugm.is_active = TRUE
          AND gna.is_active = TRUE
          AND (gna.starts_at IS NULL OR gna.starts_at <= NOW())
          AND (gna.expires_at IS NULL OR gna.expires_at > NOW())
    ),
    combined_access AS (
        SELECT * FROM user_direct_access
        UNION ALL
        SELECT * FROM user_group_access
    )
    SELECT DISTINCT ON (ca.network_id)
        ca.network_id,
        n.network_name,
        n.network_cidr,
        ca.access_type,
        ca.allowed_protocols,
        ca.allowed_ports,
        ca.denied_ports,
        ca.expires_at,
        ca.priority_level,
        ca.source_type,
        ca.source_id
    FROM combined_access ca
    JOIN networks n ON ca.network_id = n.id
    WHERE n.is_active = TRUE
    ORDER BY ca.network_id, ca.priority_level ASC, ca.access_type DESC;
END;
$$ LANGUAGE plpgsql STABLE;

COMMENT ON FUNCTION get_user_network_access_combined IS 'Get combined network access for user (direct grants take precedence over group grants)';

-- ============================================================================
-- DEFAULT DATA: Create default user groups
-- ============================================================================

INSERT INTO user_groups (group_name, description) VALUES
    ('Admins', 'System administrators with full access to all networks'),
    ('Users', 'Regular users with limited network access'),
    ('Contractors', 'External contractors with time-limited access')
ON CONFLICT (group_name) DO NOTHING;

-- ============================================================================
-- MIGRATION VERIFICATION
-- ============================================================================

DO $$
DECLARE
    v_user_groups_count INT;
    v_networks_count INT;
    v_users_count INT;
BEGIN
    SELECT COUNT(*) INTO v_user_groups_count FROM user_groups;
    SELECT COUNT(*) INTO v_networks_count FROM networks;
    SELECT COUNT(*) INTO v_users_count FROM users WHERE is_active = TRUE;

    RAISE NOTICE 'Data Plane Access Control Migration Complete';
    RAISE NOTICE 'User groups created: %', v_user_groups_count;
    RAISE NOTICE 'Networks available: %', v_networks_count;
    RAISE NOTICE 'Active users: %', v_users_count;
    RAISE NOTICE 'Tables created: 7 (user_groups, user_group_members, group_network_access, user_network_access, vpn_peers, firewall_rules_cache, network_access_audit_log)';
    RAISE NOTICE 'Indexes created: 30+';
    RAISE NOTICE 'Functions created: 2 (update_timestamp, get_user_network_access_combined)';
    RAISE NOTICE 'Triggers created: 4 (auto-update timestamps)';

    IF v_networks_count = 0 THEN
        RAISE WARNING 'No networks found - please create networks before granting access';
    END IF;

    IF v_users_count = 0 THEN
        RAISE WARNING 'No active users found - user network access cannot be granted';
    END IF;
END;
$$;

-- ============================================================================
-- END OF MIGRATION
-- ============================================================================
