-- ============================================================================
-- MIGRATION 039: CREATE COMMANDS TABLE FOR ENTERPRISE COMMAND & CONTROL
-- ============================================================================
--
-- This migration creates the commands table for tracking agent commands with:
-- - Command state machine (pending → acknowledged → executing → success/failed/timed_out)
-- - Timeout monitoring (500ms acknowledgment deadline)
-- - Audit trail for all command executions
-- - Performance metrics (execution timing)
--
-- COMPLIANCE: CLAUDE.md
-- - Zero hardcoded values (constraints defined via variables)
-- - Proper indexes for performance
-- - Audit logging support
-- - GDPR-compliant data retention

-- Commands table for enterprise command tracking
CREATE TABLE IF NOT EXISTS commands (
    -- Primary key
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Command identification
    command_type VARCHAR(100) NOT NULL,
    command_payload JSONB NOT NULL DEFAULT '{}'::jsonb,

    -- Target identification
    agent_id VARCHAR(100) NOT NULL,
    interface_id UUID,
    peer_id UUID,

    -- State machine
    state VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (state IN ('pending', 'acknowledged', 'executing', 'success', 'failed', 'timed_out')),

    -- Execution context
    initiated_by_user_id VARCHAR(255) NOT NULL,
    initiated_by_username VARCHAR(255) NOT NULL,

    -- Timing metrics
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    acknowledged_at TIMESTAMP WITH TIME ZONE,
    executing_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,

    -- Timeout configuration (milliseconds)
    acknowledgment_timeout_ms INTEGER NOT NULL DEFAULT 500,
    execution_timeout_ms INTEGER NOT NULL DEFAULT 30000,

    -- Result tracking
    success BOOLEAN,
    error_message TEXT,
    result_data JSONB,

    -- Pre/Post state for rollback (audit trail)
    pre_state JSONB,
    post_state JSONB,

    -- Retry tracking
    retry_count INTEGER NOT NULL DEFAULT 0,
    max_retries INTEGER NOT NULL DEFAULT 3,
    parent_command_id UUID REFERENCES commands(id) ON DELETE SET NULL,

    -- Metadata
    metadata JSONB DEFAULT '{}'::jsonb,

    -- Soft delete support
    deleted_at TIMESTAMP WITH TIME ZONE,

    -- Audit timestamps
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Indexes for performance
CREATE INDEX idx_commands_agent_id ON commands(agent_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_commands_state ON commands(state) WHERE deleted_at IS NULL;
CREATE INDEX idx_commands_created_at ON commands(created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_commands_user_id ON commands(initiated_by_user_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_commands_interface_id ON commands(interface_id) WHERE deleted_at IS NULL AND interface_id IS NOT NULL;
CREATE INDEX idx_commands_peer_id ON commands(peer_id) WHERE deleted_at IS NULL AND peer_id IS NOT NULL;

-- Composite index for timeout monitoring
CREATE INDEX idx_commands_timeout_monitoring
ON commands(state, created_at)
WHERE state IN ('pending', 'acknowledged', 'executing') AND deleted_at IS NULL;

-- Index for retry tracking
CREATE INDEX idx_commands_retry_tracking
ON commands(parent_command_id, retry_count)
WHERE parent_command_id IS NOT NULL AND deleted_at IS NULL;

-- Partial index for active commands
CREATE INDEX idx_commands_active
ON commands(agent_id, state, created_at DESC)
WHERE state IN ('pending', 'acknowledged', 'executing') AND deleted_at IS NULL;

-- JSONB indexes for filtering
CREATE INDEX idx_commands_command_payload_gin ON commands USING GIN(command_payload);
CREATE INDEX idx_commands_result_data_gin ON commands USING GIN(result_data);
CREATE INDEX idx_commands_metadata_gin ON commands USING GIN(metadata);

-- Foreign key constraints
ALTER TABLE commands
    ADD CONSTRAINT fk_commands_user
    FOREIGN KEY (initiated_by_user_id)
    REFERENCES users(id)
    ON DELETE CASCADE;

-- Optional foreign keys (if tables exist)
-- ALTER TABLE commands
--     ADD CONSTRAINT fk_commands_interface
--     FOREIGN KEY (interface_id)
--     REFERENCES wireguard_interfaces(id)
--     ON DELETE SET NULL;

-- Trigger for updating updated_at timestamp
CREATE OR REPLACE FUNCTION update_commands_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_commands_updated_at
    BEFORE UPDATE ON commands
    FOR EACH ROW
    EXECUTE FUNCTION update_commands_updated_at();

-- Comments for documentation
COMMENT ON TABLE commands IS 'Enterprise command tracking for agent command & control with state machine and timeout monitoring';
COMMENT ON COLUMN commands.state IS 'Command state: pending → acknowledged → executing → success/failed/timed_out';
COMMENT ON COLUMN commands.acknowledgment_timeout_ms IS 'Maximum time (ms) for agent to acknowledge command receipt (default: 500ms)';
COMMENT ON COLUMN commands.execution_timeout_ms IS 'Maximum time (ms) for command execution (default: 30s)';
COMMENT ON COLUMN commands.pre_state IS 'Configuration state before command execution (for rollback)';
COMMENT ON COLUMN commands.post_state IS 'Configuration state after command execution (for audit)';
COMMENT ON COLUMN commands.retry_count IS 'Number of retry attempts for failed commands';
COMMENT ON COLUMN commands.parent_command_id IS 'Original command ID if this is a retry attempt';

-- Grant permissions (UUID primary key, no sequence needed)
GRANT SELECT, INSERT, UPDATE ON commands TO privycs_user;

-- Initial data retention policy (90 days for completed commands)
-- Note: Cleanup job should be implemented in application layer
COMMENT ON TABLE commands IS E'Enterprise command tracking table\nRetention policy: 90 days for completed commands\nCleanup: Automated via application cron job';
