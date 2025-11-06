-- Migration 042: Create dead_letter_queue table
-- Purpose: Track failed commands for retry and analysis
-- Author: Claude
-- Date: 2025-11-06

-- ============================================================================
-- DEAD LETTER QUEUE TABLE
-- ============================================================================
--
-- This table stores commands that have failed execution and require retry
-- or manual intervention. It supports exponential backoff retry mechanisms
-- and provides comprehensive failure analysis capabilities.
--
-- FEATURES:
-- - Exponential backoff retry mechanism
-- - Comprehensive failure tracking
-- - Retry attempt history
-- - Permanent failure detection
-- - Cleanup for resolved entries

CREATE TABLE IF NOT EXISTS dead_letter_queue (
    -- Identity
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    command_id UUID NOT NULL REFERENCES commands(id) ON DELETE CASCADE,

    -- Command context (denormalized for query performance)
    command_type VARCHAR(100) NOT NULL,
    agent_id VARCHAR(100) NOT NULL,
    user_id VARCHAR(255) NOT NULL,

    -- Failure information
    failure_reason TEXT NOT NULL,
    error_code VARCHAR(50),
    error_details JSONB,
    stack_trace TEXT,

    -- Retry management
    retry_count INTEGER NOT NULL DEFAULT 0,
    max_retries INTEGER NOT NULL DEFAULT 5,
    next_retry_at TIMESTAMP WITH TIME ZONE,
    last_retry_at TIMESTAMP WITH TIME ZONE,

    -- Backoff configuration
    initial_backoff_ms INTEGER NOT NULL DEFAULT 1000,  -- 1 second
    max_backoff_ms INTEGER NOT NULL DEFAULT 300000,    -- 5 minutes
    backoff_multiplier DECIMAL(3,2) NOT NULL DEFAULT 2.0,

    -- Status tracking
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN (
        'pending',         -- Waiting for retry
        'retrying',        -- Currently being retried
        'resolved',        -- Successfully retried
        'permanent_failure', -- Max retries exceeded
        'cancelled'        -- Manually cancelled
    )),

    -- Replay protection
    nonce VARCHAR(64),
    original_timestamp TIMESTAMP WITH TIME ZONE NOT NULL,

    -- Audit trail
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    resolved_at TIMESTAMP WITH TIME ZONE,

    -- Metadata
    metadata JSONB DEFAULT '{}'::jsonb,
    tags TEXT[],

    -- Priority
    priority INTEGER NOT NULL DEFAULT 5 CHECK (priority >= 1 AND priority <= 10),

    CONSTRAINT valid_retry_count CHECK (retry_count >= 0),
    CONSTRAINT valid_max_retries CHECK (max_retries > 0),
    CONSTRAINT valid_backoff_config CHECK (
        initial_backoff_ms > 0 AND
        max_backoff_ms >= initial_backoff_ms AND
        backoff_multiplier > 1.0
    )
);

-- ============================================================================
-- INDEXES FOR PERFORMANCE
-- ============================================================================

-- Primary query indexes
CREATE INDEX idx_dlq_command_id ON dead_letter_queue(command_id);
CREATE INDEX idx_dlq_agent_id ON dead_letter_queue(agent_id);
CREATE INDEX idx_dlq_user_id ON dead_letter_queue(user_id);
CREATE INDEX idx_dlq_status ON dead_letter_queue(status);

-- Retry scheduling index (most important for worker processes)
CREATE INDEX idx_dlq_next_retry
ON dead_letter_queue(next_retry_at)
WHERE status = 'pending' AND next_retry_at IS NOT NULL;

-- Status-based queries
CREATE INDEX idx_dlq_pending
ON dead_letter_queue(created_at DESC)
WHERE status = 'pending';

CREATE INDEX idx_dlq_permanent_failures
ON dead_letter_queue(created_at DESC)
WHERE status = 'permanent_failure';

-- Composite indexes for common queries
CREATE INDEX idx_dlq_agent_status
ON dead_letter_queue(agent_id, status, created_at DESC);

CREATE INDEX idx_dlq_user_status
ON dead_letter_queue(user_id, status, created_at DESC);

-- Cleanup index
CREATE INDEX idx_dlq_resolved_at
ON dead_letter_queue(resolved_at)
WHERE status IN ('resolved', 'cancelled');

-- JSONB indexes for metadata queries
CREATE INDEX idx_dlq_error_details_gin
ON dead_letter_queue USING gin(error_details);

CREATE INDEX idx_dlq_metadata_gin
ON dead_letter_queue USING gin(metadata);

-- ============================================================================
-- AUTOMATIC TRIGGERS
-- ============================================================================

-- Trigger to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_dlq_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at := NOW();

    -- Set resolved_at when status changes to resolved or cancelled
    IF NEW.status IN ('resolved', 'cancelled', 'permanent_failure')
       AND OLD.status NOT IN ('resolved', 'cancelled', 'permanent_failure') THEN
        NEW.resolved_at := NOW();
    END IF;

    -- Increment retry_count when retrying
    IF NEW.status = 'retrying' AND OLD.status = 'pending' THEN
        NEW.retry_count := OLD.retry_count + 1;
        NEW.last_retry_at := NOW();
    END IF;

    -- Mark as permanent_failure if max_retries exceeded
    IF NEW.retry_count >= NEW.max_retries AND NEW.status = 'pending' THEN
        NEW.status := 'permanent_failure';
        NEW.resolved_at := NOW();
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_dlq_timestamp
BEFORE UPDATE ON dead_letter_queue
FOR EACH ROW
EXECUTE FUNCTION update_dlq_timestamp();

-- ============================================================================
-- HELPER FUNCTIONS
-- ============================================================================

-- Function to calculate next retry time with exponential backoff
CREATE OR REPLACE FUNCTION calculate_next_retry(
    p_retry_count INTEGER,
    p_initial_backoff_ms INTEGER,
    p_max_backoff_ms INTEGER,
    p_multiplier DECIMAL
)
RETURNS TIMESTAMP WITH TIME ZONE AS $$
DECLARE
    v_backoff_ms INTEGER;
BEGIN
    -- Calculate backoff: initial * (multiplier ^ retry_count)
    v_backoff_ms := p_initial_backoff_ms * POWER(p_multiplier, p_retry_count);

    -- Cap at max_backoff_ms
    IF v_backoff_ms > p_max_backoff_ms THEN
        v_backoff_ms := p_max_backoff_ms;
    END IF;

    -- Return current time + backoff
    RETURN NOW() + (v_backoff_ms || ' milliseconds')::INTERVAL;
END;
$$ LANGUAGE plpgsql IMMUTABLE;

-- Function to get pending retries
CREATE OR REPLACE FUNCTION get_pending_retries(p_limit INTEGER DEFAULT 100)
RETURNS TABLE(
    id UUID,
    command_id UUID,
    command_type VARCHAR,
    agent_id VARCHAR,
    retry_count INTEGER,
    next_retry_at TIMESTAMP WITH TIME ZONE
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        dlq.id,
        dlq.command_id,
        dlq.command_type,
        dlq.agent_id,
        dlq.retry_count,
        dlq.next_retry_at
    FROM dead_letter_queue dlq
    WHERE dlq.status = 'pending'
      AND dlq.next_retry_at IS NOT NULL
      AND dlq.next_retry_at <= NOW()
    ORDER BY dlq.priority DESC, dlq.next_retry_at ASC
    LIMIT p_limit;
END;
$$ LANGUAGE plpgsql;

-- Function to cleanup resolved entries older than retention period
CREATE OR REPLACE FUNCTION cleanup_resolved_dlq_entries(
    p_retention_days INTEGER DEFAULT 30
)
RETURNS INTEGER AS $$
DECLARE
    v_deleted_count INTEGER;
BEGIN
    DELETE FROM dead_letter_queue
    WHERE status IN ('resolved', 'cancelled')
      AND resolved_at < NOW() - (p_retention_days || ' days')::INTERVAL;

    GET DIAGNOSTICS v_deleted_count = ROW_COUNT;
    RETURN v_deleted_count;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- STATISTICS VIEW
-- ============================================================================

CREATE OR REPLACE VIEW dlq_statistics AS
SELECT
    COUNT(*) FILTER (WHERE status = 'pending') AS pending_count,
    COUNT(*) FILTER (WHERE status = 'retrying') AS retrying_count,
    COUNT(*) FILTER (WHERE status = 'resolved') AS resolved_count,
    COUNT(*) FILTER (WHERE status = 'permanent_failure') AS permanent_failure_count,
    COUNT(*) FILTER (WHERE status = 'cancelled') AS cancelled_count,
    AVG(retry_count) FILTER (WHERE status = 'resolved') AS avg_retries_to_success,
    MAX(retry_count) AS max_retry_count,
    COUNT(DISTINCT agent_id) AS affected_agents,
    COUNT(DISTINCT user_id) AS affected_users,
    MIN(created_at) FILTER (WHERE status = 'pending') AS oldest_pending,
    COUNT(*) FILTER (WHERE next_retry_at <= NOW() AND status = 'pending') AS ready_for_retry
FROM dead_letter_queue;

-- ============================================================================
-- INITIAL COMMENT
-- ============================================================================

COMMENT ON TABLE dead_letter_queue IS
'Tracks failed commands for retry with exponential backoff mechanism';

COMMENT ON COLUMN dead_letter_queue.status IS
'Current status: pending (waiting), retrying (in progress), resolved (success), permanent_failure (max retries), cancelled (manual)';

COMMENT ON COLUMN dead_letter_queue.priority IS
'Priority 1-10 (10 = highest) for retry scheduling';
