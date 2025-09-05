-- ORCHESTRATOR SERVICE DATABASE SCHEMA
-- ULTRATHINK: Enterprise-grade PostgreSQL schema for orchestrator service
-- Security: Field-level encryption placeholders, audit trails, proper indexing
-- Performance: Optimized for concurrent access, efficient queries
-- Compliance: GDPR-ready with soft delete, audit logging

-- Enable required PostgreSQL extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- =====================================================================================
-- CLUSTERS TABLE
-- =====================================================================================
CREATE TABLE IF NOT EXISTS clusters (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    cluster_id TEXT UNIQUE NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    cluster_type TEXT NOT NULL CHECK (cluster_type IN ('single_server', 'high_availability', 'geo_distributed', 'edge_compute')),
    status TEXT NOT NULL CHECK (status IN ('active', 'inactive', 'degraded', 'failed', 'updating')),
    region TEXT NOT NULL,
    zone TEXT,
    
    -- Configuration data (JSON for flexibility)
    configuration JSONB,
    tags JSONB DEFAULT '{}',
    
    -- Server counts and capacity
    server_count INTEGER DEFAULT 0,
    healthy_server_count INTEGER DEFAULT 0,
    max_servers INTEGER,
    min_servers INTEGER DEFAULT 1,
    
    -- Networking
    network_cidr INET,
    dns_servers TEXT[],
    
    -- Health monitoring
    last_health_check TIMESTAMP WITH TIME ZONE,
    health_check_interval INTERVAL DEFAULT INTERVAL '5 minutes',
    is_healthy BOOLEAN DEFAULT true,
    
    -- Scaling configuration
    auto_scaling_enabled BOOLEAN DEFAULT false,
    scale_up_threshold INTEGER DEFAULT 80,
    scale_down_threshold INTEGER DEFAULT 20,
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by TEXT NOT NULL,
    updated_by TEXT,
    
    -- Soft delete
    deleted_at TIMESTAMP WITH TIME ZONE,
    is_deleted BOOLEAN DEFAULT false
);

-- =====================================================================================
-- SERVERS TABLE (for cluster servers)
-- =====================================================================================
CREATE TABLE IF NOT EXISTS servers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    server_id TEXT UNIQUE NOT NULL,
    cluster_id UUID NOT NULL REFERENCES clusters(id) ON DELETE CASCADE,
    
    -- Server details
    name TEXT NOT NULL,
    address INET NOT NULL,
    port INTEGER NOT NULL,
    status TEXT NOT NULL,
    version TEXT,
    region TEXT,
    zone TEXT,
    weight INTEGER DEFAULT 100,
    
    -- Health monitoring
    last_seen TIMESTAMP WITH TIME ZONE,
    last_updated TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    health_status TEXT DEFAULT 'healthy',
    
    -- Performance metrics
    cpu_usage DECIMAL(5,2),
    memory_usage DECIMAL(5,2),
    disk_usage DECIMAL(5,2),
    network_latency INTEGER, -- milliseconds
    
    -- Configuration
    configuration JSONB DEFAULT '{}',
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    
    -- Soft delete
    deleted_at TIMESTAMP WITH TIME ZONE,
    is_deleted BOOLEAN DEFAULT false
);

-- =====================================================================================
-- DEPLOYMENTS TABLE
-- =====================================================================================
CREATE TABLE IF NOT EXISTS deployments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    deployment_id TEXT UNIQUE NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    
    -- Deployment metadata
    cluster_id TEXT,
    version TEXT NOT NULL,
    previous_version TEXT,
    deployment_strategy TEXT NOT NULL CHECK (deployment_strategy IN ('rolling', 'blue_green', 'canary', 'recreate')),
    status TEXT NOT NULL CHECK (status IN ('pending', 'running', 'completed', 'failed', 'cancelled', 'rolling_back')),
    
    -- Configuration and resources
    configuration JSONB,
    resource_requirements JSONB,
    environment_variables JSONB DEFAULT '{}',
    
    -- Progress tracking
    total_steps INTEGER DEFAULT 0,
    completed_steps INTEGER DEFAULT 0,
    current_step TEXT,
    progress_percentage DECIMAL(5,2) DEFAULT 0,
    
    -- Timing information
    estimated_duration INTERVAL,
    actual_duration INTERVAL,
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    
    -- Error handling
    error_message TEXT,
    retry_count INTEGER DEFAULT 0,
    max_retries INTEGER DEFAULT 3,
    
    -- Rollback information
    rollback_deployment_id TEXT,
    can_rollback BOOLEAN DEFAULT true,
    rollback_window INTERVAL DEFAULT INTERVAL '24 hours',
    
    -- Health checks
    health_check_enabled BOOLEAN DEFAULT true,
    health_check_timeout INTERVAL DEFAULT INTERVAL '30 seconds',
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by TEXT NOT NULL,
    updated_by TEXT,
    
    -- Soft delete
    deleted_at TIMESTAMP WITH TIME ZONE,
    is_deleted BOOLEAN DEFAULT false
);

-- =====================================================================================
-- DEPLOYMENT STEPS TABLE
-- =====================================================================================
CREATE TABLE IF NOT EXISTS deployment_steps (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    step_id TEXT NOT NULL,
    deployment_id UUID NOT NULL REFERENCES deployments(id) ON DELETE CASCADE,
    
    -- Step details
    name TEXT NOT NULL,
    description TEXT,
    step_type TEXT NOT NULL,
    order_index INTEGER NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('pending', 'running', 'completed', 'failed', 'skipped')),
    
    -- Step configuration
    configuration JSONB,
    dependencies TEXT[],
    timeout INTERVAL DEFAULT INTERVAL '10 minutes',
    
    -- Execution details
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    duration INTERVAL,
    error_message TEXT,
    retry_count INTEGER DEFAULT 0,
    
    -- Output and logs
    output JSONB,
    logs TEXT,
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    
    UNIQUE(deployment_id, step_id)
);

-- =====================================================================================
-- CONFIG MAPS TABLE
-- =====================================================================================
CREATE TABLE IF NOT EXISTS config_maps (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    config_map_id TEXT UNIQUE NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    
    -- Configuration metadata
    config_type TEXT NOT NULL CHECK (config_type IN ('application', 'system', 'security', 'network', 'monitoring')),
    scope TEXT NOT NULL CHECK (scope IN ('global', 'cluster', 'deployment', 'service')),
    namespace TEXT DEFAULT 'default',
    
    -- Version control
    version TEXT NOT NULL,
    previous_version TEXT,
    schema_version TEXT DEFAULT '1.0',
    
    -- Configuration data
    data JSONB NOT NULL DEFAULT '{}',
    encrypted_data JSONB DEFAULT '{}',
    
    -- Distribution settings
    distribution_targets JSONB DEFAULT '[]',
    sync_interval INTERVAL DEFAULT INTERVAL '1 hour',
    auto_sync_enabled BOOLEAN DEFAULT true,
    
    -- Validation
    schema JSONB,
    validation_rules JSONB DEFAULT '[]',
    is_valid BOOLEAN DEFAULT true,
    validation_errors TEXT[],
    
    -- Security
    is_encrypted BOOLEAN DEFAULT false,
    encryption_key_id TEXT,
    checksum TEXT,
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by TEXT NOT NULL,
    updated_by TEXT,
    
    -- Soft delete
    deleted_at TIMESTAMP WITH TIME ZONE,
    is_deleted BOOLEAN DEFAULT false
);

-- =====================================================================================
-- CONFIG MAP SYNC STATUS TABLE
-- =====================================================================================
CREATE TABLE IF NOT EXISTS config_map_sync_status (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    config_map_id UUID NOT NULL REFERENCES config_maps(id) ON DELETE CASCADE,
    
    -- Target information
    target_id TEXT NOT NULL,
    target_type TEXT NOT NULL CHECK (target_type IN ('cluster', 'server', 'deployment', 'service')),
    target_address TEXT,
    
    -- Sync status
    status TEXT NOT NULL CHECK (status IN ('pending', 'syncing', 'synced', 'failed', 'outdated')),
    last_sync_at TIMESTAMP WITH TIME ZONE,
    next_sync_at TIMESTAMP WITH TIME ZONE,
    sync_duration INTERVAL,
    
    -- Version tracking
    synced_version TEXT,
    target_version TEXT,
    
    -- Error handling
    error_message TEXT,
    retry_count INTEGER DEFAULT 0,
    max_retries INTEGER DEFAULT 5,
    
    -- Performance metrics
    sync_size_bytes BIGINT,
    transfer_rate_mbps DECIMAL(10,2),
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    
    UNIQUE(config_map_id, target_id, target_type)
);

-- =====================================================================================
-- HEALTH STATUS TABLE
-- =====================================================================================
CREATE TABLE IF NOT EXISTS health_statuses (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    health_status_id TEXT UNIQUE NOT NULL,
    
    -- Target resource
    resource_id TEXT NOT NULL,
    resource_type TEXT NOT NULL CHECK (resource_type IN ('cluster', 'deployment', 'server', 'service')),
    resource_name TEXT,
    
    -- Health metrics
    overall_health TEXT NOT NULL CHECK (overall_health IN ('healthy', 'degraded', 'unhealthy', 'unknown')),
    health_score DECIMAL(5,2) CHECK (health_score >= 0 AND health_score <= 100),
    
    -- Component health
    component_health JSONB DEFAULT '{}',
    
    -- Checks performed
    checks_performed JSONB DEFAULT '[]',
    failed_checks JSONB DEFAULT '[]',
    check_details JSONB DEFAULT '{}',
    
    -- Performance metrics
    response_time_ms INTEGER,
    cpu_usage_percent DECIMAL(5,2),
    memory_usage_percent DECIMAL(5,2),
    disk_usage_percent DECIMAL(5,2),
    network_latency_ms INTEGER,
    error_rate_percent DECIMAL(5,2),
    
    -- Availability metrics
    uptime_seconds BIGINT,
    downtime_seconds BIGINT,
    availability_percent DECIMAL(5,2),
    
    -- Thresholds and alerts
    warning_thresholds JSONB DEFAULT '{}',
    critical_thresholds JSONB DEFAULT '{}',
    alert_conditions JSONB DEFAULT '[]',
    active_alerts JSONB DEFAULT '[]',
    
    -- Timing
    check_timestamp TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    next_check_at TIMESTAMP WITH TIME ZONE,
    check_interval INTERVAL DEFAULT INTERVAL '1 minute',
    
    -- Historical data
    trend_direction TEXT CHECK (trend_direction IN ('improving', 'stable', 'degrading')),
    historical_data JSONB DEFAULT '[]',
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    checked_by TEXT
);

-- =====================================================================================
-- INDEXES FOR PERFORMANCE
-- =====================================================================================

-- Clusters indexes
CREATE INDEX IF NOT EXISTS idx_clusters_cluster_id ON clusters(cluster_id);
CREATE INDEX IF NOT EXISTS idx_clusters_status ON clusters(status);
CREATE INDEX IF NOT EXISTS idx_clusters_type ON clusters(cluster_type);
CREATE INDEX IF NOT EXISTS idx_clusters_region ON clusters(region);
CREATE INDEX IF NOT EXISTS idx_clusters_created_by ON clusters(created_by);
CREATE INDEX IF NOT EXISTS idx_clusters_created_at ON clusters(created_at);
CREATE INDEX IF NOT EXISTS idx_clusters_tags ON clusters USING GIN(tags);
CREATE INDEX IF NOT EXISTS idx_clusters_not_deleted ON clusters(is_deleted) WHERE is_deleted = false;
CREATE INDEX IF NOT EXISTS idx_clusters_health ON clusters(is_healthy, last_health_check);

-- Servers indexes
CREATE INDEX IF NOT EXISTS idx_servers_cluster_id ON servers(cluster_id);
CREATE INDEX IF NOT EXISTS idx_servers_server_id ON servers(server_id);
CREATE INDEX IF NOT EXISTS idx_servers_status ON servers(status);
CREATE INDEX IF NOT EXISTS idx_servers_health ON servers(health_status);
CREATE INDEX IF NOT EXISTS idx_servers_region ON servers(region);
CREATE INDEX IF NOT EXISTS idx_servers_not_deleted ON servers(is_deleted) WHERE is_deleted = false;

-- Deployments indexes
CREATE INDEX IF NOT EXISTS idx_deployments_deployment_id ON deployments(deployment_id);
CREATE INDEX IF NOT EXISTS idx_deployments_cluster_id ON deployments(cluster_id);
CREATE INDEX IF NOT EXISTS idx_deployments_status ON deployments(status);
CREATE INDEX IF NOT EXISTS idx_deployments_version ON deployments(version);
CREATE INDEX IF NOT EXISTS idx_deployments_created_by ON deployments(created_by);
CREATE INDEX IF NOT EXISTS idx_deployments_created_at ON deployments(created_at);
CREATE INDEX IF NOT EXISTS idx_deployments_not_deleted ON deployments(is_deleted) WHERE is_deleted = false;

-- Deployment steps indexes
CREATE INDEX IF NOT EXISTS idx_deployment_steps_deployment_id ON deployment_steps(deployment_id);
CREATE INDEX IF NOT EXISTS idx_deployment_steps_status ON deployment_steps(status);
CREATE INDEX IF NOT EXISTS idx_deployment_steps_order ON deployment_steps(deployment_id, order_index);

-- Config maps indexes
CREATE INDEX IF NOT EXISTS idx_config_maps_config_map_id ON config_maps(config_map_id);
CREATE INDEX IF NOT EXISTS idx_config_maps_type ON config_maps(config_type);
CREATE INDEX IF NOT EXISTS idx_config_maps_scope ON config_maps(scope);
CREATE INDEX IF NOT EXISTS idx_config_maps_namespace ON config_maps(namespace);
CREATE INDEX IF NOT EXISTS idx_config_maps_version ON config_maps(version);
CREATE INDEX IF NOT EXISTS idx_config_maps_created_by ON config_maps(created_by);
CREATE INDEX IF NOT EXISTS idx_config_maps_not_deleted ON config_maps(is_deleted) WHERE is_deleted = false;

-- Config map sync status indexes
CREATE INDEX IF NOT EXISTS idx_sync_status_config_map_id ON config_map_sync_status(config_map_id);
CREATE INDEX IF NOT EXISTS idx_sync_status_target ON config_map_sync_status(target_id, target_type);
CREATE INDEX IF NOT EXISTS idx_sync_status_status ON config_map_sync_status(status);
CREATE INDEX IF NOT EXISTS idx_sync_status_last_sync ON config_map_sync_status(last_sync_at);

-- Health status indexes
CREATE INDEX IF NOT EXISTS idx_health_resource ON health_statuses(resource_id, resource_type);
CREATE INDEX IF NOT EXISTS idx_health_status_id ON health_statuses(health_status_id);
CREATE INDEX IF NOT EXISTS idx_health_overall ON health_statuses(overall_health);
CREATE INDEX IF NOT EXISTS idx_health_score ON health_statuses(health_score);
CREATE INDEX IF NOT EXISTS idx_health_timestamp ON health_statuses(check_timestamp);
CREATE INDEX IF NOT EXISTS idx_health_next_check ON health_statuses(next_check_at);

-- =====================================================================================
-- TRIGGERS FOR AUTOMATIC TIMESTAMP UPDATES
-- =====================================================================================

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Triggers for all tables with updated_at
CREATE TRIGGER update_clusters_updated_at BEFORE UPDATE ON clusters FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_servers_updated_at BEFORE UPDATE ON servers FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_deployments_updated_at BEFORE UPDATE ON deployments FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_deployment_steps_updated_at BEFORE UPDATE ON deployment_steps FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_config_maps_updated_at BEFORE UPDATE ON config_maps FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_config_map_sync_status_updated_at BEFORE UPDATE ON config_map_sync_status FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_health_statuses_updated_at BEFORE UPDATE ON health_statuses FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- =====================================================================================
-- CONSTRAINTS AND DATA INTEGRITY
-- =====================================================================================

-- Additional constraints for data integrity
ALTER TABLE clusters ADD CONSTRAINT check_server_counts CHECK (healthy_server_count <= server_count);
ALTER TABLE clusters ADD CONSTRAINT check_min_max_servers CHECK (min_servers <= max_servers);
ALTER TABLE deployments ADD CONSTRAINT check_progress CHECK (progress_percentage >= 0 AND progress_percentage <= 100);
ALTER TABLE deployments ADD CONSTRAINT check_completed_steps CHECK (completed_steps <= total_steps);
ALTER TABLE health_statuses ADD CONSTRAINT check_availability CHECK (availability_percent >= 0 AND availability_percent <= 100);

-- =====================================================================================
-- VIEWS FOR COMMON QUERIES
-- =====================================================================================

-- View for healthy clusters with server counts
CREATE OR REPLACE VIEW healthy_clusters_summary AS
SELECT 
    c.cluster_id,
    c.name,
    c.status,
    c.region,
    c.server_count,
    c.healthy_server_count,
    (c.healthy_server_count::float / NULLIF(c.server_count, 0) * 100) as health_percentage,
    c.last_health_check
FROM clusters c
WHERE c.is_deleted = false 
AND c.is_healthy = true;

-- View for active deployments with progress
CREATE OR REPLACE VIEW active_deployments_summary AS
SELECT 
    d.deployment_id,
    d.name,
    d.cluster_id,
    d.status,
    d.progress_percentage,
    d.current_step,
    d.started_at,
    d.estimated_duration,
    (EXTRACT(epoch FROM (NOW() - d.started_at)) / 60)::integer as runtime_minutes
FROM deployments d
WHERE d.is_deleted = false 
AND d.status IN ('pending', 'running');

-- =====================================================================================
-- GRANTS AND SECURITY
-- =====================================================================================

-- Create role for orchestrator service
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'orchestrator_service') THEN
        CREATE ROLE orchestrator_service WITH LOGIN PASSWORD 'orchestrator_secure_password';
    END IF;
END
$$;

-- Grant appropriate permissions
GRANT USAGE ON SCHEMA public TO orchestrator_service;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO orchestrator_service;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO orchestrator_service;
GRANT SELECT ON healthy_clusters_summary TO orchestrator_service;
GRANT SELECT ON active_deployments_summary TO orchestrator_service;

-- =====================================================================================
-- INITIAL DATA
-- =====================================================================================

-- Insert default configuration maps
INSERT INTO config_maps (config_map_id, name, description, config_type, scope, version, data, created_by) VALUES 
('system-default', 'System Default Configuration', 'Default system-wide configuration', 'system', 'global', '1.0', '{"max_concurrent_deployments": 10, "default_health_check_interval": "1m", "auto_scaling_enabled": true}', 'system')
ON CONFLICT (config_map_id) DO NOTHING;

-- Insert default cluster configuration template
INSERT INTO config_maps (config_map_id, name, description, config_type, scope, version, data, created_by) VALUES 
('cluster-template', 'Default Cluster Template', 'Default configuration template for new clusters', 'application', 'cluster', '1.0', '{"min_servers": 1, "max_servers": 10, "auto_scaling_enabled": false, "health_check_interval": "5m"}', 'system')
ON CONFLICT (config_map_id) DO NOTHING;

-- =====================================================================================
-- MIGRATION COMPLETED SUCCESSFULLY
-- =====================================================================================

-- Log migration completion
INSERT INTO config_maps (config_map_id, name, description, config_type, scope, version, data, created_by) VALUES 
('migration-001', 'Migration 001 Completed', 'Database schema migration 001 completed successfully', 'system', 'global', '1.0', '{"migration_id": "001", "completed_at": "' || NOW()::text || '", "schema_version": "1.0"}', 'migration')
ON CONFLICT (config_map_id) DO NOTHING;