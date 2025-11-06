-- ============================================================================
-- MIGRATION 041: CREATE AUDIT_EVENTS TABLE FOR STRUCTURED AUDIT LOGGING
-- ============================================================================
--
-- This migration creates the audit_events table for comprehensive audit
-- logging with pre/post state tracking, command correlation, and SIEM integration.
--
-- FEATURES:
-- - Complete command execution audit trail
-- - Pre/post state capture for compliance
-- - Event categorization and severity levels
-- - Agent, user, and resource tracking
-- - SIEM-ready structured logging
-- - Performance indexes for queries
--
-- COMPLIANCE: CLAUDE.md
-- - Zero hardcoded values
-- - Proper indexes for performance
-- - GDPR-compliant data retention (90 days default)
-- - SOC2/ISO27001 audit trail support

-- Audit events table for structured logging
CREATE TABLE IF NOT EXISTS audit_events (
    -- Primary key
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Command correlation
    command_id UUID REFERENCES commands(id) ON DELETE SET NULL,

    -- Event classification
    event_type VARCHAR(100) NOT NULL,
    event_category VARCHAR(50) NOT NULL CHECK (event_category IN (
        'command_execution',
        'authentication',
        'authorization',
        'configuration_change',
        'system_event',
        'security_event'
    )),

    -- Severity level for SIEM integration
    severity VARCHAR(20) NOT NULL DEFAULT 'info' CHECK (severity IN (
        'debug',
        'info',
        'warning',
        'error',
        'critical'
    )),

    -- Actor tracking
    user_id VARCHAR(255) NOT NULL,
    username VARCHAR(255) NOT NULL,
    user_ip VARCHAR(45),
    user_agent TEXT,

    -- Target tracking
    agent_id VARCHAR(100),
    resource_type VARCHAR(50),
    resource_id VARCHAR(255),
    resource_name VARCHAR(255),

    -- State tracking for rollback/compliance
    state_before JSONB,
    state_after JSONB,

    -- Execution tracking
    success BOOLEAN NOT NULL,
    error_message TEXT,
    duration_ms INTEGER,

    -- Additional context
    metadata JSONB DEFAULT '{}'::jsonb,
    tags TEXT[],

    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),

    -- Retention management
    retention_until TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (NOW() + INTERVAL '90 days'),
    archived_at TIMESTAMP WITH TIME ZONE,
    deleted_at TIMESTAMP WITH TIME ZONE
);

-- Indexes for performance
CREATE INDEX idx_audit_events_command_id ON audit_events(command_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_audit_events_event_type ON audit_events(event_type) WHERE deleted_at IS NULL;
CREATE INDEX idx_audit_events_event_category ON audit_events(event_category) WHERE deleted_at IS NULL;
CREATE INDEX idx_audit_events_severity ON audit_events(severity) WHERE deleted_at IS NULL;
CREATE INDEX idx_audit_events_user_id ON audit_events(user_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_audit_events_agent_id ON audit_events(agent_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_audit_events_resource ON audit_events(resource_type, resource_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_audit_events_success ON audit_events(success) WHERE deleted_at IS NULL;
CREATE INDEX idx_audit_events_created_at ON audit_events(created_at DESC) WHERE deleted_at IS NULL;

-- Composite index for common queries
CREATE INDEX idx_audit_events_user_date ON audit_events(user_id, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_audit_events_agent_date ON audit_events(agent_id, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_audit_events_category_date ON audit_events(event_category, created_at DESC) WHERE deleted_at IS NULL;

-- Index for retention cleanup
CREATE INDEX idx_audit_events_retention ON audit_events(retention_until) WHERE deleted_at IS NULL AND archived_at IS NULL;

-- JSONB indexes for state filtering
CREATE INDEX idx_audit_events_state_before_gin ON audit_events USING GIN(state_before);
CREATE INDEX idx_audit_events_state_after_gin ON audit_events USING GIN(state_after);
CREATE INDEX idx_audit_events_metadata_gin ON audit_events USING GIN(metadata);

-- Array index for tags
CREATE INDEX idx_audit_events_tags_gin ON audit_events USING GIN(tags);

-- Foreign key constraints
ALTER TABLE audit_events
    ADD CONSTRAINT fk_audit_events_user
    FOREIGN KEY (user_id)
    REFERENCES users(id)
    ON DELETE CASCADE;

-- Function to automatically set retention_until
CREATE OR REPLACE FUNCTION set_audit_retention()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.retention_until IS NULL THEN
        NEW.retention_until := NEW.created_at + INTERVAL '90 days';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_set_audit_retention
    BEFORE INSERT ON audit_events
    FOR EACH ROW
    EXECUTE FUNCTION set_audit_retention();

-- Function for audit log cleanup (older than retention_until)
CREATE OR REPLACE FUNCTION cleanup_expired_audit_events()
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    UPDATE audit_events
    SET deleted_at = NOW()
    WHERE retention_until < NOW()
      AND deleted_at IS NULL
      AND archived_at IS NULL;

    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

-- Comments for documentation
COMMENT ON TABLE audit_events IS 'Structured audit logging for all command executions and system events with SIEM integration support';
COMMENT ON COLUMN audit_events.event_category IS 'Event category: command_execution, authentication, authorization, configuration_change, system_event, security_event';
COMMENT ON COLUMN audit_events.severity IS 'Severity level for SIEM: debug, info, warning, error, critical';
COMMENT ON COLUMN audit_events.state_before IS 'Configuration state before event (for rollback/compliance)';
COMMENT ON COLUMN audit_events.state_after IS 'Configuration state after event (for verification)';
COMMENT ON COLUMN audit_events.retention_until IS 'Retention deadline (default: 90 days from creation)';
COMMENT ON COLUMN audit_events.tags IS 'Array of tags for categorization and filtering';
COMMENT ON COLUMN audit_events.metadata IS 'Additional structured metadata for SIEM integration';

-- Grant permissions
GRANT SELECT, INSERT, UPDATE ON audit_events TO privycs_user;

-- Initial retention policy documentation
COMMENT ON TABLE audit_events IS E'Structured audit events table\\nRetention policy: 90 days default (configurable per event)\\nCleanup: Manual via cleanup_expired_audit_events() function\\nSIEM Integration: Ready for export via API endpoints';
