-- Migration: 001_create_agent_registry_tables.sql
-- Description: Create tables for Agent Registry Service
-- Created: 2025-01-01
-- Author: Privycs System

-- Enable UUID extension if not already enabled
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Create custom types for agent registry
CREATE TYPE agent_type AS ENUM (
    'vpn_client',
    'vpn_server', 
    'monitoring',
    'security',
    'analytics',
    'gateway'
);

CREATE TYPE agent_status AS ENUM (
    'pending',
    'active',
    'inactive',
    'offline',
    'suspended',
    'decommissioned'
);

CREATE TYPE platform_type AS ENUM (
    'linux_amd64',
    'linux_arm64',
    'windows_amd64',
    'darwin_amd64',
    'darwin_arm64',
    'freebsd_amd64',
    'unknown'
);

CREATE TYPE health_status AS ENUM (
    'healthy',
    'degraded',
    'unhealthy',
    'unknown'
);

CREATE TYPE certificate_status AS ENUM (
    'active',
    'expired',
    'revoked',
    'superseded',
    'pending'
);

CREATE TYPE version_type AS ENUM (
    'major',
    'minor',
    'patch',
    'hotfix',
    'security',
    'beta',
    'alpha'
);

CREATE TYPE version_status AS ENUM (
    'draft',
    'released',
    'deprecated',
    'end_of_life'
);

CREATE TYPE audit_action AS ENUM (
    'agent_register',
    'agent_activate',
    'agent_deactivate',
    'agent_update',
    'heartbeat_received',
    'certificate_generated',
    'certificate_renewed',
    'certificate_revoked',
    'version_created',
    'version_released',
    'version_deprecated',
    'group_created',
    'group_updated',
    'group_deleted',
    'agent_added_to_group',
    'agent_removed_from_group',
    'configuration_updated',
    'report_generated',
    'security_violation',
    'access_granted',
    'access_denied'
);

-- Agents table
CREATE TABLE agents (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    type agent_type NOT NULL,
    status agent_status NOT NULL DEFAULT 'pending',
    endpoint VARCHAR(512) NOT NULL,
    version VARCHAR(64) NOT NULL,
    platform platform_type NOT NULL DEFAULT 'unknown',
    architecture VARCHAR(64) NOT NULL,
    tags JSONB DEFAULT '{}',
    metadata JSONB DEFAULT '{}',
    configuration JSONB DEFAULT '{}',
    last_seen TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    activated_at TIMESTAMP WITH TIME ZONE,
    deactivated_at TIMESTAMP WITH TIME ZONE,
    deactivation_reason TEXT,
    
    -- Constraints
    CONSTRAINT agents_name_not_empty CHECK (LENGTH(TRIM(name)) > 0),
    CONSTRAINT agents_endpoint_not_empty CHECK (LENGTH(TRIM(endpoint)) > 0),
    CONSTRAINT agents_version_not_empty CHECK (LENGTH(TRIM(version)) > 0),
    CONSTRAINT agents_architecture_not_empty CHECK (LENGTH(TRIM(architecture)) > 0),
    CONSTRAINT agents_valid_status_transition CHECK (
        (status = 'pending' AND activated_at IS NULL) OR
        (status IN ('active', 'inactive', 'offline', 'suspended') AND activated_at IS NOT NULL) OR
        (status = 'decommissioned' AND deactivated_at IS NOT NULL)
    )
);

-- Create indexes for agents table
CREATE INDEX idx_agents_type ON agents(type);
CREATE INDEX idx_agents_status ON agents(status);
CREATE INDEX idx_agents_platform ON agents(platform);
CREATE INDEX idx_agents_version ON agents(version);
CREATE INDEX idx_agents_last_seen ON agents(last_seen);
CREATE INDEX idx_agents_created_at ON agents(created_at);
CREATE INDEX idx_agents_tags ON agents USING GIN(tags);
CREATE INDEX idx_agents_metadata ON agents USING GIN(metadata);
CREATE UNIQUE INDEX idx_agents_name_unique ON agents(name) WHERE status != 'decommissioned';
CREATE UNIQUE INDEX idx_agents_endpoint_unique ON agents(endpoint) WHERE status IN ('active', 'inactive', 'offline');

-- Agent groups table
CREATE TABLE agent_groups (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL UNIQUE,
    description TEXT,
    parent_group_id UUID REFERENCES agent_groups(id) ON DELETE SET NULL,
    membership_criteria JSONB DEFAULT '{}',
    tags JSONB DEFAULT '{}',
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    created_by UUID, -- Reference to user who created the group
    
    -- Constraints
    CONSTRAINT agent_groups_name_not_empty CHECK (LENGTH(TRIM(name)) > 0),
    CONSTRAINT agent_groups_no_self_parent CHECK (id != parent_group_id)
);

-- Create indexes for agent_groups table
CREATE INDEX idx_agent_groups_parent ON agent_groups(parent_group_id);
CREATE INDEX idx_agent_groups_created_at ON agent_groups(created_at);
CREATE INDEX idx_agent_groups_tags ON agent_groups USING GIN(tags);
CREATE INDEX idx_agent_groups_membership_criteria ON agent_groups USING GIN(membership_criteria);

-- Agent group memberships table (many-to-many relationship)
CREATE TABLE agent_group_memberships (
    agent_id UUID NOT NULL REFERENCES agents(id) ON DELETE CASCADE,
    group_id UUID NOT NULL REFERENCES agent_groups(id) ON DELETE CASCADE,
    role VARCHAR(64) DEFAULT 'member',
    joined_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    added_by UUID, -- Reference to user who added the agent to group
    
    PRIMARY KEY (agent_id, group_id)
);

-- Create indexes for agent_group_memberships table
CREATE INDEX idx_agent_group_memberships_group ON agent_group_memberships(group_id);
CREATE INDEX idx_agent_group_memberships_joined_at ON agent_group_memberships(joined_at);

-- Certificates table
CREATE TABLE certificates (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    agent_id UUID NOT NULL REFERENCES agents(id) ON DELETE CASCADE,
    serial_number VARCHAR(128) NOT NULL UNIQUE,
    subject TEXT NOT NULL,
    issuer TEXT NOT NULL,
    not_before TIMESTAMP WITH TIME ZONE NOT NULL,
    not_after TIMESTAMP WITH TIME ZONE NOT NULL,
    key_size INTEGER NOT NULL DEFAULT 2048,
    algorithm VARCHAR(64) NOT NULL DEFAULT 'RSA',
    fingerprint VARCHAR(256),
    status certificate_status NOT NULL DEFAULT 'pending',
    subject_alt_names TEXT[],
    extended_usage TEXT[],
    pem_data TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    revoked_at TIMESTAMP WITH TIME ZONE,
    revocation_reason TEXT,
    
    -- Constraints
    CONSTRAINT certificates_serial_number_not_empty CHECK (LENGTH(TRIM(serial_number)) > 0),
    CONSTRAINT certificates_subject_not_empty CHECK (LENGTH(TRIM(subject)) > 0),
    CONSTRAINT certificates_issuer_not_empty CHECK (LENGTH(TRIM(issuer)) > 0),
    CONSTRAINT certificates_valid_dates CHECK (not_before < not_after),
    CONSTRAINT certificates_key_size_valid CHECK (key_size >= 1024),
    CONSTRAINT certificates_revocation_logic CHECK (
        (status = 'revoked' AND revoked_at IS NOT NULL AND revocation_reason IS NOT NULL) OR
        (status != 'revoked' AND revoked_at IS NULL AND revocation_reason IS NULL)
    )
);

-- Create indexes for certificates table
CREATE INDEX idx_certificates_agent_id ON certificates(agent_id);
CREATE INDEX idx_certificates_status ON certificates(status);
CREATE INDEX idx_certificates_not_after ON certificates(not_after);
CREATE INDEX idx_certificates_not_before ON certificates(not_before);
CREATE INDEX idx_certificates_created_at ON certificates(created_at);
CREATE INDEX idx_certificates_fingerprint ON certificates(fingerprint);
CREATE INDEX idx_certificates_expiring_soon ON certificates(not_after) WHERE status = 'active';

-- Heartbeat records table
CREATE TABLE heartbeat_records (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    agent_id UUID NOT NULL REFERENCES agents(id) ON DELETE CASCADE,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    status health_status NOT NULL DEFAULT 'unknown',
    system_metrics JSONB NOT NULL DEFAULT '{}',
    service_status JSONB DEFAULT '{}',
    custom_metrics JSONB DEFAULT '{}',
    errors TEXT[],
    warnings TEXT[],
    health_score DECIMAL(5,4) DEFAULT 0.0,
    processing_time INTERVAL DEFAULT '0 seconds',
    client_info JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT heartbeat_records_health_score_range CHECK (health_score >= 0.0 AND health_score <= 1.0),
    CONSTRAINT heartbeat_records_timestamp_not_future CHECK (timestamp <= NOW() + INTERVAL '5 minutes')
);

-- Create indexes for heartbeat_records table
CREATE INDEX idx_heartbeat_records_agent_id ON heartbeat_records(agent_id);
CREATE INDEX idx_heartbeat_records_timestamp ON heartbeat_records(timestamp DESC);
CREATE INDEX idx_heartbeat_records_status ON heartbeat_records(status);
CREATE INDEX idx_heartbeat_records_created_at ON heartbeat_records(created_at);
CREATE INDEX idx_heartbeat_records_health_score ON heartbeat_records(health_score);
CREATE INDEX idx_heartbeat_records_agent_timestamp ON heartbeat_records(agent_id, timestamp DESC);
CREATE INDEX idx_heartbeat_records_system_metrics ON heartbeat_records USING GIN(system_metrics);

-- Create partitioning for heartbeat_records by month (for performance)
-- This will help with large datasets
CREATE INDEX idx_heartbeat_records_timestamp_month ON heartbeat_records(DATE_TRUNC('month', timestamp));

-- Versions table
CREATE TABLE versions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    version VARCHAR(64) NOT NULL UNIQUE,
    type version_type NOT NULL,
    status version_status NOT NULL DEFAULT 'draft',
    description TEXT,
    release_notes TEXT,
    changelog TEXT[],
    min_agent_version VARCHAR(64),
    max_agent_version VARCHAR(64),
    supported_platforms platform_type[] DEFAULT '{}',
    security_fixes TEXT[],
    breaking_changes TEXT[],
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    released_at TIMESTAMP WITH TIME ZONE,
    deprecated_at TIMESTAMP WITH TIME ZONE,
    end_of_life_at TIMESTAMP WITH TIME ZONE,
    created_by UUID, -- Reference to user who created the version
    
    -- Constraints
    CONSTRAINT versions_version_not_empty CHECK (LENGTH(TRIM(version)) > 0),
    CONSTRAINT versions_valid_status_transition CHECK (
        (status = 'draft' AND released_at IS NULL) OR
        (status = 'released' AND released_at IS NOT NULL) OR
        (status IN ('deprecated', 'end_of_life') AND deprecated_at IS NOT NULL)
    ),
    CONSTRAINT versions_valid_lifecycle_dates CHECK (
        (deprecated_at IS NULL OR released_at IS NULL OR deprecated_at >= released_at) AND
        (end_of_life_at IS NULL OR deprecated_at IS NULL OR end_of_life_at >= deprecated_at)
    )
);

-- Create indexes for versions table
CREATE INDEX idx_versions_type ON versions(type);
CREATE INDEX idx_versions_status ON versions(status);
CREATE INDEX idx_versions_created_at ON versions(created_at);
CREATE INDEX idx_versions_released_at ON versions(released_at);
CREATE INDEX idx_versions_deprecated_at ON versions(deprecated_at);
CREATE INDEX idx_versions_supported_platforms ON versions USING GIN(supported_platforms);
CREATE INDEX idx_versions_metadata ON versions USING GIN(metadata);

-- Audit logs table
CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    action audit_action NOT NULL,
    resource_type VARCHAR(64) NOT NULL,
    resource_id UUID NOT NULL,
    agent_id UUID REFERENCES agents(id) ON DELETE SET NULL,
    user_id UUID, -- Reference to user who performed the action
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    ip_address INET,
    user_agent TEXT,
    request_id UUID,
    details JSONB DEFAULT '{}',
    success BOOLEAN NOT NULL DEFAULT TRUE,
    error_message TEXT,
    
    -- Constraints
    CONSTRAINT audit_logs_resource_type_not_empty CHECK (LENGTH(TRIM(resource_type)) > 0),
    CONSTRAINT audit_logs_error_logic CHECK (
        (success = TRUE AND error_message IS NULL) OR
        (success = FALSE AND error_message IS NOT NULL)
    )
);

-- Create indexes for audit_logs table
CREATE INDEX idx_audit_logs_action ON audit_logs(action);
CREATE INDEX idx_audit_logs_resource ON audit_logs(resource_type, resource_id);
CREATE INDEX idx_audit_logs_agent_id ON audit_logs(agent_id);
CREATE INDEX idx_audit_logs_user_id ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_timestamp ON audit_logs(timestamp DESC);
CREATE INDEX idx_audit_logs_success ON audit_logs(success);
CREATE INDEX idx_audit_logs_details ON audit_logs USING GIN(details);

-- Create partitioning for audit_logs by month (for performance and compliance)
CREATE INDEX idx_audit_logs_timestamp_month ON audit_logs(DATE_TRUNC('month', timestamp));

-- Cache table for frequently accessed data
CREATE TABLE cache_entries (
    key VARCHAR(512) PRIMARY KEY,
    value JSONB NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT cache_entries_key_not_empty CHECK (LENGTH(TRIM(key)) > 0)
);

-- Create indexes for cache_entries table
CREATE INDEX idx_cache_entries_expires_at ON cache_entries(expires_at);
CREATE INDEX idx_cache_entries_created_at ON cache_entries(created_at);

-- Create updated_at trigger function
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language plpgsql;

-- Create triggers for updated_at columns
CREATE TRIGGER update_agents_updated_at BEFORE UPDATE ON agents 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_agent_groups_updated_at BEFORE UPDATE ON agent_groups 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_certificates_updated_at BEFORE UPDATE ON certificates 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_versions_updated_at BEFORE UPDATE ON versions 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_cache_entries_updated_at BEFORE UPDATE ON cache_entries 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Create function for automatic cache cleanup
CREATE OR REPLACE FUNCTION cleanup_expired_cache()
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    DELETE FROM cache_entries WHERE expires_at < NOW();
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

-- Create function for agent health score calculation
CREATE OR REPLACE FUNCTION calculate_agent_health_score(agent_uuid UUID)
RETURNS DECIMAL(5,4) AS $$
DECLARE
    latest_score DECIMAL(5,4);
    avg_score DECIMAL(5,4);
    heartbeat_count INTEGER;
BEGIN
    -- Get latest heartbeat score
    SELECT health_score INTO latest_score
    FROM heartbeat_records
    WHERE agent_id = agent_uuid
    ORDER BY timestamp DESC
    LIMIT 1;
    
    -- Get average score from last 10 heartbeats
    SELECT AVG(health_score), COUNT(*)
    INTO avg_score, heartbeat_count
    FROM (
        SELECT health_score
        FROM heartbeat_records
        WHERE agent_id = agent_uuid
        ORDER BY timestamp DESC
        LIMIT 10
    ) recent_heartbeats;
    
    -- Return weighted score (latest 70%, average 30%)
    IF latest_score IS NOT NULL AND avg_score IS NOT NULL THEN
        RETURN ROUND((latest_score * 0.7 + avg_score * 0.3), 4);
    ELSIF latest_score IS NOT NULL THEN
        RETURN latest_score;
    ELSIF avg_score IS NOT NULL THEN
        RETURN avg_score;
    ELSE
        RETURN 0.0;
    END IF;
END;
$$ LANGUAGE plpgsql;

-- Create function for certificate expiry notifications
CREATE OR REPLACE FUNCTION get_expiring_certificates(days_threshold INTEGER DEFAULT 30)
RETURNS TABLE (
    certificate_id UUID,
    agent_id UUID,
    agent_name VARCHAR(255),
    serial_number VARCHAR(128),
    not_after TIMESTAMP WITH TIME ZONE,
    days_until_expiry INTEGER
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        c.id,
        c.agent_id,
        a.name,
        c.serial_number,
        c.not_after,
        EXTRACT(DAY FROM (c.not_after - NOW()))::INTEGER
    FROM certificates c
    JOIN agents a ON c.agent_id = a.id
    WHERE c.status = 'active'
    AND c.not_after <= NOW() + INTERVAL '1 day' * days_threshold
    ORDER BY c.not_after ASC;
END;
$$ LANGUAGE plpgsql;

-- Create function for agent activity monitoring
CREATE OR REPLACE FUNCTION get_inactive_agents(minutes_threshold INTEGER DEFAULT 60)
RETURNS TABLE (
    agent_id UUID,
    agent_name VARCHAR(255),
    agent_type agent_type,
    last_seen TIMESTAMP WITH TIME ZONE,
    minutes_since_last_seen INTEGER
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        a.id,
        a.name,
        a.type,
        a.last_seen,
        EXTRACT(EPOCH FROM (NOW() - a.last_seen))::INTEGER / 60
    FROM agents a
    WHERE a.status IN ('active', 'inactive')
    AND (a.last_seen IS NULL OR a.last_seen < NOW() - INTERVAL '1 minute' * minutes_threshold)
    ORDER BY a.last_seen ASC NULLS LAST;
END;
$$ LANGUAGE plpgsql;

-- Create RLS (Row Level Security) policies for multi-tenant support
ALTER TABLE agents ENABLE ROW LEVEL SECURITY;
ALTER TABLE agent_groups ENABLE ROW LEVEL SECURITY;
ALTER TABLE certificates ENABLE ROW LEVEL SECURITY;
ALTER TABLE heartbeat_records ENABLE ROW LEVEL SECURITY;
ALTER TABLE versions ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit_logs ENABLE ROW LEVEL SECURITY;

-- Create service account role for the application
CREATE ROLE agent_registry_service;
GRANT USAGE ON SCHEMA public TO agent_registry_service;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO agent_registry_service;
GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO agent_registry_service;
GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA public TO agent_registry_service;

-- Create read-only role for reporting
CREATE ROLE agent_registry_readonly;
GRANT USAGE ON SCHEMA public TO agent_registry_readonly;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO agent_registry_readonly;
GRANT EXECUTE ON FUNCTION calculate_agent_health_score(UUID) TO agent_registry_readonly;
GRANT EXECUTE ON FUNCTION get_expiring_certificates(INTEGER) TO agent_registry_readonly;
GRANT EXECUTE ON FUNCTION get_inactive_agents(INTEGER) TO agent_registry_readonly;

-- Insert default data
INSERT INTO agent_groups (id, name, description, membership_criteria) VALUES
(uuid_generate_v4(), 'default', 'Default group for all agents', '{"auto_assign": true}'),
(uuid_generate_v4(), 'production', 'Production environment agents', '{"tags": {"environment": "production"}}'),
(uuid_generate_v4(), 'staging', 'Staging environment agents', '{"tags": {"environment": "staging"}}'),
(uuid_generate_v4(), 'development', 'Development environment agents', '{"tags": {"environment": "development"}}');

-- Insert initial version
INSERT INTO versions (id, version, type, status, description, supported_platforms, released_at) VALUES
(uuid_generate_v4(), '1.0.0', 'major', 'released', 'Initial release of Agent Registry Service', 
 ARRAY['linux_amd64', 'linux_arm64', 'windows_amd64', 'darwin_amd64', 'darwin_arm64']::platform_type[], NOW());

-- Create comments for documentation
COMMENT ON TABLE agents IS 'Registry of all agents in the system';
COMMENT ON TABLE agent_groups IS 'Logical groupings of agents for management purposes';
COMMENT ON TABLE agent_group_memberships IS 'Many-to-many relationship between agents and groups';
COMMENT ON TABLE certificates IS 'X.509 certificates for agent authentication';
COMMENT ON TABLE heartbeat_records IS 'Health and status reports from agents';
COMMENT ON TABLE versions IS 'Version management for agent software';
COMMENT ON TABLE audit_logs IS 'Audit trail for all security-relevant actions';
COMMENT ON TABLE cache_entries IS 'Application-level cache for performance optimization';

COMMENT ON FUNCTION calculate_agent_health_score(UUID) IS 'Calculate weighted health score for an agent based on recent heartbeats';
COMMENT ON FUNCTION get_expiring_certificates(INTEGER) IS 'Get certificates expiring within specified days';
COMMENT ON FUNCTION get_inactive_agents(INTEGER) IS 'Get agents that have not reported within specified minutes';
COMMENT ON FUNCTION cleanup_expired_cache() IS 'Remove expired entries from cache table';

-- Migration complete
SELECT 'Agent Registry Service tables created successfully' as migration_status;