-- Migration 009: System Activity Events Table
-- Purpose: Track all system-wide activities including service lifecycle, authentication,
--          user management, VPN management, configuration changes, and security events
-- Created: 2025-10-02
-- GDPR Compliance: Personal data (IP addresses, usernames) must be handled according to retention policies
-- SOC2 Compliance: Complete audit trail for all system activities

-- Create system_activity_events table
CREATE TABLE IF NOT EXISTS system_activity_events (
    id SERIAL PRIMARY KEY,
    event_id VARCHAR(255) UNIQUE NOT NULL,
    event_type VARCHAR(100) NOT NULL,
    event_category VARCHAR(50) NOT NULL, -- 'service', 'auth', 'user', 'config', 'security', 'database', 'vpn'
    event_timestamp TIMESTAMP NOT NULL DEFAULT NOW(),

    -- Actor (who triggered the event)
    actor_type VARCHAR(50), -- 'user', 'system', 'agent', 'api'
    actor_id VARCHAR(255), -- user_id, agent_id, api_key_id, 'system'
    actor_username VARCHAR(255),
    actor_ip_address INET,

    -- Target (what was affected)
    target_type VARCHAR(50), -- 'user', 'agent', 'service', 'config', 'certificate', 'interface', 'peer', 'server'
    target_id VARCHAR(255),
    target_name VARCHAR(255),

    -- Event details
    severity VARCHAR(20) DEFAULT 'info', -- 'info', 'warning', 'error', 'critical'
    success BOOLEAN DEFAULT TRUE,
    error_message TEXT,
    metadata JSONB, -- Flexible additional data (interface details, peer config, etc.)

    -- Context
    session_id VARCHAR(255),
    request_id VARCHAR(255),
    user_agent TEXT,

    -- Audit metadata
    created_at TIMESTAMP DEFAULT NOW(),

    -- Constraints
    CONSTRAINT valid_event_category CHECK (event_category IN ('service', 'auth', 'user', 'config', 'security', 'database', 'vpn')),
    CONSTRAINT valid_severity CHECK (severity IN ('info', 'warning', 'error', 'critical')),
    CONSTRAINT valid_actor_type CHECK (actor_type IS NULL OR actor_type IN ('user', 'system', 'agent', 'api')),
    CONSTRAINT valid_target_type CHECK (target_type IS NULL OR target_type IN ('user', 'agent', 'service', 'config', 'certificate', 'interface', 'peer', 'server'))
);

-- Create indexes for performance optimization
CREATE INDEX IF NOT EXISTS idx_system_events_event_type ON system_activity_events(event_type);
CREATE INDEX IF NOT EXISTS idx_system_events_category ON system_activity_events(event_category);
CREATE INDEX IF NOT EXISTS idx_system_events_timestamp ON system_activity_events(event_timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_system_events_actor_id ON system_activity_events(actor_id);
CREATE INDEX IF NOT EXISTS idx_system_events_target_id ON system_activity_events(target_id);
CREATE INDEX IF NOT EXISTS idx_system_events_target_type ON system_activity_events(target_type);
CREATE INDEX IF NOT EXISTS idx_system_events_severity ON system_activity_events(severity);
CREATE INDEX IF NOT EXISTS idx_system_events_session_id ON system_activity_events(session_id);

-- Create composite index for common queries (category + timestamp)
CREATE INDEX IF NOT EXISTS idx_system_events_category_timestamp ON system_activity_events(event_category, event_timestamp DESC);

-- Create composite index for actor queries (actor_id + timestamp)
CREATE INDEX IF NOT EXISTS idx_system_events_actor_timestamp ON system_activity_events(actor_id, event_timestamp DESC);

-- Add comment to table for documentation
COMMENT ON TABLE system_activity_events IS 'System-wide activity events for audit trail and monitoring';
COMMENT ON COLUMN system_activity_events.event_id IS 'Unique identifier for the event';
COMMENT ON COLUMN system_activity_events.event_type IS 'Type of event (e.g., user_login, interface_created, peer_deleted)';
COMMENT ON COLUMN system_activity_events.event_category IS 'Category of event for filtering and grouping';
COMMENT ON COLUMN system_activity_events.actor_type IS 'Type of entity that triggered the event';
COMMENT ON COLUMN system_activity_events.actor_id IS 'Identifier of the actor';
COMMENT ON COLUMN system_activity_events.actor_ip_address IS 'IP address of the actor (GDPR sensitive data)';
COMMENT ON COLUMN system_activity_events.metadata IS 'JSON metadata with event-specific additional information';
COMMENT ON COLUMN system_activity_events.severity IS 'Event severity level for alerting and monitoring';

-- Grant permissions (adjust based on your database user setup)
-- GRANT SELECT, INSERT ON system_activity_events TO privycs_app;
-- GRANT USAGE, SELECT ON SEQUENCE system_activity_events_id_seq TO privycs_app;
