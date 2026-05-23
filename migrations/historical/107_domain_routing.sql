-- Migration: 107_domain_routing.sql
-- Description: Add domain-based VPN routing tables for streaming service routing
-- Date: 2026-02-24
--
-- Domain routing uses dnsmasq + ipset + iptables fwmark to route traffic
-- for specific domains through designated VPN exit points.
--
-- Constant ranges (avoid conflicts with existing routing):
--   fwmark:    0x1000 + group_id (e.g., 0x1001, 0x1002, ...)
--   tables:    500 + group_id (e.g., 501, 502, ...)
--   ip rule:   priority 800 (between bypass 500 and overlay 1000)
--   ipset:     dr-{group_id} (e.g., dr-1, dr-2)

-- Domain routing groups: each group maps a set of domains to a VPN exit point
CREATE TABLE IF NOT EXISTS domain_routing_groups (
    id SERIAL PRIMARY KEY,
    agent_id TEXT NOT NULL,
    group_name TEXT NOT NULL,
    description TEXT DEFAULT '',
    exit_protocol TEXT NOT NULL,        -- 'wireguard', 'openvpn', 'ipsec'
    exit_id INTEGER NOT NULL,           -- references the exit point (peer/exit ID)
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(agent_id, group_name)
);

-- Domain routing rules: individual domain patterns per group
CREATE TABLE IF NOT EXISTS domain_routing_rules (
    id SERIAL PRIMARY KEY,
    group_id INTEGER NOT NULL REFERENCES domain_routing_groups(id) ON DELETE CASCADE,
    domain_pattern TEXT NOT NULL,       -- e.g., 'netflix.com', 'nflxvideo.net'
    rule_type TEXT DEFAULT 'domain',    -- 'domain' or 'ip_range' (future)
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Indexes for common query patterns
CREATE INDEX IF NOT EXISTS idx_domain_routing_groups_agent ON domain_routing_groups(agent_id);
CREATE INDEX IF NOT EXISTS idx_domain_routing_groups_enabled ON domain_routing_groups(enabled) WHERE enabled = true;
CREATE INDEX IF NOT EXISTS idx_domain_routing_rules_group ON domain_routing_rules(group_id);
CREATE INDEX IF NOT EXISTS idx_domain_routing_rules_enabled ON domain_routing_rules(enabled) WHERE enabled = true;
