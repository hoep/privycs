-- Migration: 062_dns_coredns_configuration.sql
-- Purpose: Create tables for CoreDNS configuration management per Agent/Site
-- Architecture: Gateway stores config, Agent runs CoreDNS locally

-- =============================================================================
-- DNS Configuration per Agent/Site
-- =============================================================================
-- Stores the DNS configuration that Gateway pushes to each Agent
-- Agent uses this to generate CoreDNS Corefile

CREATE TABLE IF NOT EXISTS dns_configurations (
    id SERIAL PRIMARY KEY,

    -- Agent/Site Reference
    agent_id VARCHAR(100) NOT NULL,

    -- Upstream DNS Servers (site-specific)
    -- Format: ["10.100.10.8", "10.100.11.8"] or ["1.1.1.1", "8.8.8.8"]
    upstream_servers JSONB NOT NULL DEFAULT '["1.1.1.1", "8.8.8.8"]',

    -- DNS Cache Settings
    cache_enabled BOOLEAN DEFAULT true,
    cache_ttl_seconds INTEGER DEFAULT 300,
    cache_max_size INTEGER DEFAULT 10000,

    -- Security Settings
    dnssec_enabled BOOLEAN DEFAULT true,

    -- Logging Settings
    logging_enabled BOOLEAN DEFAULT true,
    log_queries BOOLEAN DEFAULT false,

    -- Custom DNS Zones (optional)
    -- Format: [{"zone": "privycs.local", "records": [{"name": "@", "type": "A", "value": "10.100.10.150", "ttl": 300}]}]
    custom_zones JSONB DEFAULT '[]',

    -- Search Domains for resolv.conf
    -- Format: ["privycs.local", "internal.corp"]
    search_domains JSONB DEFAULT '[]',

    -- CoreDNS Specific Settings
    coredns_port INTEGER DEFAULT 53,
    coredns_prometheus_port INTEGER DEFAULT 9153,
    coredns_health_port INTEGER DEFAULT 8080,

    -- Bind Settings
    -- "all" = 0.0.0.0, "localhost" = 127.0.0.1, "veth" = bind to veth gateway IPs
    bind_mode VARCHAR(20) DEFAULT 'all',

    -- Status Tracking
    is_active BOOLEAN DEFAULT true,
    sync_status VARCHAR(20) DEFAULT 'pending',
    last_sync_at TIMESTAMP WITH TIME ZONE,
    last_sync_error TEXT,
    config_version INTEGER DEFAULT 1,

    -- Audit Fields
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(100),
    updated_by VARCHAR(100),

    -- Constraints
    CONSTRAINT dns_config_unique_agent UNIQUE(agent_id),
    CONSTRAINT dns_config_cache_ttl_positive CHECK (cache_ttl_seconds > 0 AND cache_ttl_seconds <= 86400),
    CONSTRAINT dns_config_port_valid CHECK (coredns_port >= 1 AND coredns_port <= 65535),
    CONSTRAINT dns_config_bind_mode_valid CHECK (bind_mode IN ('all', 'localhost', 'veth'))
);

-- Index for agent lookups
CREATE INDEX IF NOT EXISTS idx_dns_config_agent_id ON dns_configurations(agent_id);

-- Index for sync status queries
CREATE INDEX IF NOT EXISTS idx_dns_config_sync_status ON dns_configurations(sync_status);


-- =============================================================================
-- DNS Metrics Storage
-- =============================================================================
-- Stores DNS metrics reported by Agents for monitoring and dashboards

CREATE TABLE IF NOT EXISTS dns_metrics (
    id SERIAL PRIMARY KEY,

    -- Agent Reference
    agent_id VARCHAR(100) NOT NULL,

    -- Query Metrics
    queries_total BIGINT DEFAULT 0,
    queries_per_second FLOAT DEFAULT 0,

    -- Cache Metrics
    cache_size INTEGER DEFAULT 0,
    cache_hits BIGINT DEFAULT 0,
    cache_misses BIGINT DEFAULT 0,
    cache_hit_ratio FLOAT DEFAULT 0,

    -- Response Type Counts
    response_noerror BIGINT DEFAULT 0,
    response_nxdomain BIGINT DEFAULT 0,
    response_servfail BIGINT DEFAULT 0,
    response_refused BIGINT DEFAULT 0,

    -- Upstream Metrics
    upstream_requests_total BIGINT DEFAULT 0,
    upstream_errors BIGINT DEFAULT 0,
    upstream_latency_avg_ms FLOAT DEFAULT 0,
    upstream_latency_p95_ms FLOAT DEFAULT 0,

    -- Query Type Distribution
    query_types JSONB DEFAULT '{}',
    -- Format: {"A": 1000, "AAAA": 500, "MX": 50, "TXT": 30}

    -- Top Queried Domains (last interval)
    top_domains JSONB DEFAULT '[]',
    -- Format: [{"domain": "google.com", "count": 100}, ...]

    -- CoreDNS Process Metrics
    coredns_uptime_seconds BIGINT DEFAULT 0,
    coredns_memory_bytes BIGINT DEFAULT 0,
    coredns_goroutines INTEGER DEFAULT 0,

    -- Health Status
    coredns_healthy BOOLEAN DEFAULT true,
    upstream_healthy BOOLEAN DEFAULT true,

    -- Timestamp
    recorded_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Index for time-series queries
CREATE INDEX IF NOT EXISTS idx_dns_metrics_agent_time
    ON dns_metrics(agent_id, recorded_at DESC);

-- Index for dashboard aggregations
CREATE INDEX IF NOT EXISTS idx_dns_metrics_recorded
    ON dns_metrics(recorded_at DESC);

-- Partial index for unhealthy states (alerting)
CREATE INDEX IF NOT EXISTS idx_dns_metrics_unhealthy
    ON dns_metrics(agent_id, recorded_at)
    WHERE coredns_healthy = false OR upstream_healthy = false;


-- =============================================================================
-- DNS Audit Log
-- =============================================================================
-- Tracks all DNS configuration changes for compliance

CREATE TABLE IF NOT EXISTS dns_config_audit (
    id SERIAL PRIMARY KEY,

    -- Reference
    agent_id VARCHAR(100) NOT NULL,
    config_id INTEGER REFERENCES dns_configurations(id) ON DELETE SET NULL,

    -- Change Details
    action VARCHAR(20) NOT NULL,
    -- Values: 'created', 'updated', 'deleted', 'synced', 'sync_failed'

    -- Before/After State (for updates)
    old_values JSONB,
    new_values JSONB,

    -- Sync Details
    sync_duration_ms INTEGER,
    sync_error TEXT,

    -- User/System Info
    performed_by VARCHAR(100),
    performed_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    ip_address VARCHAR(45),
    user_agent TEXT,

    -- Constraints
    CONSTRAINT dns_audit_action_valid CHECK (action IN ('created', 'updated', 'deleted', 'synced', 'sync_failed'))
);

-- Index for audit queries by agent
CREATE INDEX IF NOT EXISTS idx_dns_audit_agent
    ON dns_config_audit(agent_id, performed_at DESC);

-- Index for user activity tracking
CREATE INDEX IF NOT EXISTS idx_dns_audit_user
    ON dns_config_audit(performed_by, performed_at DESC);


-- =============================================================================
-- Functions and Triggers
-- =============================================================================

-- Function to update the updated_at timestamp
CREATE OR REPLACE FUNCTION update_dns_config_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    NEW.config_version = OLD.config_version + 1;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger for auto-updating timestamp and version
DROP TRIGGER IF EXISTS trigger_dns_config_timestamp ON dns_configurations;
CREATE TRIGGER trigger_dns_config_timestamp
    BEFORE UPDATE ON dns_configurations
    FOR EACH ROW
    EXECUTE FUNCTION update_dns_config_timestamp();


-- Function to automatically create audit log entry
CREATE OR REPLACE FUNCTION audit_dns_config_changes()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        INSERT INTO dns_config_audit (agent_id, config_id, action, new_values, performed_by)
        VALUES (NEW.agent_id, NEW.id, 'created', to_jsonb(NEW), NEW.created_by);
        RETURN NEW;
    ELSIF TG_OP = 'UPDATE' THEN
        -- Only audit if meaningful fields changed
        IF OLD.upstream_servers IS DISTINCT FROM NEW.upstream_servers
           OR OLD.cache_ttl_seconds IS DISTINCT FROM NEW.cache_ttl_seconds
           OR OLD.dnssec_enabled IS DISTINCT FROM NEW.dnssec_enabled
           OR OLD.custom_zones IS DISTINCT FROM NEW.custom_zones
           OR OLD.is_active IS DISTINCT FROM NEW.is_active THEN
            INSERT INTO dns_config_audit (agent_id, config_id, action, old_values, new_values, performed_by)
            VALUES (NEW.agent_id, NEW.id, 'updated', to_jsonb(OLD), to_jsonb(NEW), NEW.updated_by);
        END IF;
        RETURN NEW;
    ELSIF TG_OP = 'DELETE' THEN
        INSERT INTO dns_config_audit (agent_id, config_id, action, old_values)
        VALUES (OLD.agent_id, OLD.id, 'deleted', to_jsonb(OLD));
        RETURN OLD;
    END IF;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

-- Trigger for audit logging
DROP TRIGGER IF EXISTS trigger_dns_config_audit ON dns_configurations;
CREATE TRIGGER trigger_dns_config_audit
    AFTER INSERT OR UPDATE OR DELETE ON dns_configurations
    FOR EACH ROW
    EXECUTE FUNCTION audit_dns_config_changes();


-- =============================================================================
-- Data Retention Policy
-- =============================================================================

-- Function to clean up old DNS metrics (called by scheduled job)
CREATE OR REPLACE FUNCTION cleanup_old_dns_metrics(retention_days INTEGER DEFAULT 30)
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    DELETE FROM dns_metrics
    WHERE recorded_at < CURRENT_TIMESTAMP - (retention_days || ' days')::INTERVAL;

    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

-- Function to clean up old audit logs (called by scheduled job)
CREATE OR REPLACE FUNCTION cleanup_old_dns_audit(retention_days INTEGER DEFAULT 90)
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    DELETE FROM dns_config_audit
    WHERE performed_at < CURRENT_TIMESTAMP - (retention_days || ' days')::INTERVAL;

    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;


-- =============================================================================
-- Default Configuration for Existing Agents
-- =============================================================================

-- Insert default DNS configuration for the main agent if it exists
INSERT INTO dns_configurations (agent_id, upstream_servers, created_by)
SELECT
    'privycs-server',
    '["10.100.10.8", "10.100.11.8"]'::jsonb,
    'system_migration'
WHERE EXISTS (SELECT 1 FROM agents WHERE id = 'privycs-server')
ON CONFLICT (agent_id) DO NOTHING;


-- =============================================================================
-- Comments for Documentation
-- =============================================================================

COMMENT ON TABLE dns_configurations IS 'DNS configuration per Agent/Site - Gateway stores, Agent executes via CoreDNS';
COMMENT ON TABLE dns_metrics IS 'DNS metrics reported by Agents for monitoring dashboards';
COMMENT ON TABLE dns_config_audit IS 'Audit trail for DNS configuration changes (compliance)';

COMMENT ON COLUMN dns_configurations.upstream_servers IS 'JSONB array of upstream DNS server IPs, site-specific';
COMMENT ON COLUMN dns_configurations.custom_zones IS 'JSONB array of custom DNS zones with records';
COMMENT ON COLUMN dns_configurations.bind_mode IS 'CoreDNS bind mode: all (0.0.0.0), localhost (127.0.0.1), veth (gateway IPs)';
COMMENT ON COLUMN dns_configurations.config_version IS 'Auto-incremented on each update for sync tracking';
COMMENT ON COLUMN dns_configurations.sync_status IS 'pending, syncing, synced, failed';

COMMENT ON COLUMN dns_metrics.query_types IS 'JSONB object with query type counts {"A": 1000, "AAAA": 500}';
COMMENT ON COLUMN dns_metrics.top_domains IS 'JSONB array of top queried domains in the last interval';

COMMENT ON FUNCTION cleanup_old_dns_metrics IS 'Cleanup function for DNS metrics retention policy';
COMMENT ON FUNCTION cleanup_old_dns_audit IS 'Cleanup function for DNS audit log retention policy';
