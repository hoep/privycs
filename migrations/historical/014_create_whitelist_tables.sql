-- Migration: 014_create_whitelist_tables.sql
-- Purpose: Create tables for CrowdSec IP/CIDR whitelist management with agent synchronization
-- CLAUDE.md Compliance: Enterprise-grade database schema with proper constraints and indexes

-- ============================================================================
-- TABLE: crowdsec_whitelist
-- ============================================================================
-- Stores whitelisted IP addresses and CIDR subnets per agent
-- Purpose: Allow agents to maintain custom whitelist for CrowdSec parser exclusions

CREATE TABLE crowdsec_whitelist (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(200) NOT NULL,
    ip_address INET NOT NULL,
    cidr_notation VARCHAR(50) NOT NULL,
    whitelist_type VARCHAR(20) NOT NULL DEFAULT 'ip',
    reason TEXT,
    created_by VARCHAR(200),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP,
    is_active BOOLEAN DEFAULT true,

    -- Unique constraint: One active whitelist entry per agent/IP combination
    CONSTRAINT unique_active_whitelist UNIQUE (agent_id, ip_address, is_active)
);

-- ============================================================================
-- TABLE: crowdsec_whitelist_sync
-- ============================================================================
-- Tracks synchronization status between Gateway and Agent for whitelist parser files
-- Purpose: Ensure reliable state management and error tracking for parser file deployment

CREATE TABLE crowdsec_whitelist_sync (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(200) NOT NULL UNIQUE,
    last_sync_at TIMESTAMP,
    sync_status VARCHAR(20) DEFAULT 'pending',
    sync_error TEXT,
    entries_count INT DEFAULT 0,
    parser_verified BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP
);

-- ============================================================================
-- INDEXES
-- ============================================================================
-- Performance optimization for common query patterns

-- Fast lookup: Get active whitelist entries for specific agent
CREATE INDEX idx_whitelist_agent_active ON crowdsec_whitelist(agent_id, is_active);

-- Fast lookup: Check if specific IP is whitelisted (across all agents)
CREATE INDEX idx_whitelist_ip ON crowdsec_whitelist(ip_address);

-- Fast lookup: Get sync status for specific agent
CREATE INDEX idx_whitelist_sync_agent ON crowdsec_whitelist_sync(agent_id);

-- ============================================================================
-- COMMENTS
-- ============================================================================

COMMENT ON TABLE crowdsec_whitelist IS 'CrowdSec whitelist entries per agent with CIDR support';
COMMENT ON TABLE crowdsec_whitelist_sync IS 'Synchronization state tracking for parser file deployment';

COMMENT ON COLUMN crowdsec_whitelist.agent_id IS 'Agent ID this whitelist entry belongs to';
COMMENT ON COLUMN crowdsec_whitelist.ip_address IS 'IP address in INET format (parsed from CIDR)';
COMMENT ON COLUMN crowdsec_whitelist.cidr_notation IS 'Original CIDR notation (e.g., 192.168.1.0/24 or 10.0.0.5/32)';
COMMENT ON COLUMN crowdsec_whitelist.whitelist_type IS 'Type: ip (single IP) or cidr (subnet range)';
COMMENT ON COLUMN crowdsec_whitelist.reason IS 'Admin-provided reason for whitelisting';
COMMENT ON COLUMN crowdsec_whitelist.created_by IS 'Username/email of admin who created entry';
COMMENT ON COLUMN crowdsec_whitelist.is_active IS 'Soft delete flag: false = deleted, true = active';

COMMENT ON COLUMN crowdsec_whitelist_sync.agent_id IS 'Agent ID this sync status belongs to';
COMMENT ON COLUMN crowdsec_whitelist_sync.last_sync_at IS 'Last successful synchronization timestamp';
COMMENT ON COLUMN crowdsec_whitelist_sync.sync_status IS 'Status: pending, syncing, synced, failed';
COMMENT ON COLUMN crowdsec_whitelist_sync.sync_error IS 'Error message if sync failed';
COMMENT ON COLUMN crowdsec_whitelist_sync.entries_count IS 'Number of whitelist entries in last sync';
COMMENT ON COLUMN crowdsec_whitelist_sync.parser_verified IS 'True if CrowdSec parser file verified successfully';
