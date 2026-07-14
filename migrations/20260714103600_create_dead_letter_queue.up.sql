-- Dead letter queue: failed-command tracking with exponential-backoff retry.
--
-- PROVENANCE
-- ----------
-- The schema below was authored as database/migrations/042_create_dead_letter_queue_table.sql
-- (2025-11-06) but never applied: database/migrations/ is a dead directory that no code,
-- script or CI job reads (the live golang-migrate path is migrations/). The Go layer that
-- targets this table -- DeadLetterQueueManager, DeadLetterQueueEntry, DLQAPIHandlers -- has
-- therefore been querying a table that does not exist. This migration ports 042 into the
-- live path so that code can run.
--
-- The SQL is carried over unchanged. Every column, type and the dlq_statistics column ORDER
-- were re-verified against the Go code that binds them:
--   * 24-column INSERT   -- dead_letter_queue_manager.go:58-73 (AddFailedCommand)
--   * 25-column SELECT   -- dead_letter_queue_manager.go:127-140, scanned by scanDLQEntry
--                           (:432-467); the extra column is resolved_at
--   * 11-column view scan -- GetStatistics; dlq_statistics returns exactly these 11 columns
--                           in exactly this order, so the positional Scan lines up
--   * DeadLetterQueueEntry struct -- dead_letter_queue_entity.go:50-95
-- commands(id) is uuid (information_schema), so the command_id FK below is type-correct.
--
-- ON retry_count: THE TRIGGER'S INCREMENT IS DELIBERATE AND IS *NOT* A DOUBLE INCREMENT
-- -----------------------------------------------------------------------------------
-- It is tempting to read the trigger's `NEW.retry_count := OLD.retry_count + 1` as racing
-- MarkRetrying's `SET retry_count = retry_count + 1` (dead_letter_queue_manager.go:167-173)
-- and conclude that each retry burns two of the five attempts. It does not, and the increment
-- must be left in place.
--
-- This is a BEFORE UPDATE trigger. The statement's SET clause has already put OLD+1 into NEW
-- by the time the trigger body runs; the trigger then ASSIGNS OLD.retry_count + 1 -- a value
-- recomputed from OLD, not added to NEW -- which overwrites that with the identical number.
-- One transition, one increment.
--
-- Verified, not reasoned: this migration was applied to the live schema inside BEGIN/ROLLBACK
-- and the exact MarkRetrying UPDATE was executed against a row at retry_count=0:
--     BEFORE                -> retry_count=0 status=pending
--     AFTER 1x MarkRetrying -> retry_count=1 status=retrying
-- A double increment would have produced 2. Removing either side would still yield 1 today,
-- but would leave the counter dependent on a single writer: the trigger keeps the count honest
-- for any future UPDATE that flips pending -> retrying without setting retry_count itself, and
-- the SET clause keeps it honest if the trigger is ever dropped. They agree by construction.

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
    initial_backoff_ms INTEGER NOT NULL DEFAULT 1000,
    max_backoff_ms INTEGER NOT NULL DEFAULT 300000,
    backoff_multiplier DECIMAL(3,2) NOT NULL DEFAULT 2.0,

    -- Status tracking
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN (
        'pending',           -- Waiting for retry
        'retrying',          -- Currently being retried
        'resolved',          -- Successfully retried
        'permanent_failure', -- Max retries exceeded
        'cancelled'          -- Manually cancelled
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
-- INDEXES
-- ============================================================================

CREATE INDEX IF NOT EXISTS idx_dlq_command_id ON dead_letter_queue(command_id);
CREATE INDEX IF NOT EXISTS idx_dlq_agent_id   ON dead_letter_queue(agent_id);
CREATE INDEX IF NOT EXISTS idx_dlq_user_id    ON dead_letter_queue(user_id);
CREATE INDEX IF NOT EXISTS idx_dlq_status     ON dead_letter_queue(status);

-- Retry scheduling index (the hot path for the retry worker)
CREATE INDEX IF NOT EXISTS idx_dlq_next_retry
ON dead_letter_queue(next_retry_at)
WHERE status = 'pending' AND next_retry_at IS NOT NULL;

-- Status-based queries
CREATE INDEX IF NOT EXISTS idx_dlq_pending
ON dead_letter_queue(created_at DESC)
WHERE status = 'pending';

CREATE INDEX IF NOT EXISTS idx_dlq_permanent_failures
ON dead_letter_queue(created_at DESC)
WHERE status = 'permanent_failure';

-- Composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_dlq_agent_status
ON dead_letter_queue(agent_id, status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_dlq_user_status
ON dead_letter_queue(user_id, status, created_at DESC);

-- Cleanup index
CREATE INDEX IF NOT EXISTS idx_dlq_resolved_at
ON dead_letter_queue(resolved_at)
WHERE status IN ('resolved', 'cancelled');

-- JSONB indexes for metadata queries
CREATE INDEX IF NOT EXISTS idx_dlq_error_details_gin
ON dead_letter_queue USING gin(error_details);

CREATE INDEX IF NOT EXISTS idx_dlq_metadata_gin
ON dead_letter_queue USING gin(metadata);

-- ============================================================================
-- TRIGGER
-- ============================================================================

CREATE OR REPLACE FUNCTION update_dlq_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at := NOW();

    -- Stamp resolved_at on entry into any terminal state
    IF NEW.status IN ('resolved', 'cancelled', 'permanent_failure')
       AND OLD.status NOT IN ('resolved', 'cancelled', 'permanent_failure') THEN
        NEW.resolved_at := NOW();
    END IF;

    -- Count the attempt on the pending -> retrying transition. Assigned from OLD, so this
    -- agrees with (rather than adds to) MarkRetrying's own SET clause. See the header note.
    IF NEW.status = 'retrying' AND OLD.status = 'pending' THEN
        NEW.retry_count := OLD.retry_count + 1;
        NEW.last_retry_at := NOW();
    END IF;

    -- Promote to permanent_failure once the attempts are spent
    IF NEW.retry_count >= NEW.max_retries AND NEW.status = 'pending' THEN
        NEW.status := 'permanent_failure';
        NEW.resolved_at := NOW();
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Dropped first so this migration stays re-runnable. CREATE TRIGGER has no IF NOT EXISTS,
-- and it is the only non-idempotent statement here; every other object above uses
-- IF NOT EXISTS / OR REPLACE. That matters because install.sh and update.sh register the
-- baseline with `migrate force 0` whenever no version is recorded, which replays every
-- post-baseline migration -- this one included -- against a database that may already have
-- the objects.
DROP TRIGGER IF EXISTS trigger_update_dlq_timestamp ON dead_letter_queue;
CREATE TRIGGER trigger_update_dlq_timestamp
BEFORE UPDATE ON dead_letter_queue
FOR EACH ROW
EXECUTE FUNCTION update_dlq_timestamp();

-- ============================================================================
-- HELPER FUNCTIONS
-- ============================================================================

-- Exponential backoff: initial * (multiplier ^ retry_count), capped at max_backoff_ms.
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
    v_backoff_ms := p_initial_backoff_ms * POWER(p_multiplier, p_retry_count);

    IF v_backoff_ms > p_max_backoff_ms THEN
        v_backoff_ms := p_max_backoff_ms;
    END IF;

    RETURN NOW() + (v_backoff_ms || ' milliseconds')::INTERVAL;
END;
$$ LANGUAGE plpgsql IMMUTABLE;

-- Entries whose backoff has elapsed, highest priority first.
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

-- Retention: drop settled entries older than the retention window.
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
--
-- Column ORDER is load-bearing: GetStatistics does a positional 11-column Scan against
-- `SELECT * FROM dlq_statistics`. Reordering or inserting a column here is a runtime Scan
-- error in the gateway. Keep in sync with dead_letter_queue_manager.go GetStatistics.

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
-- COMMENTS
-- ============================================================================

COMMENT ON TABLE dead_letter_queue IS
'Tracks failed commands for retry with exponential backoff mechanism';

COMMENT ON COLUMN dead_letter_queue.status IS
'Current status: pending (waiting), retrying (in progress), resolved (success), permanent_failure (max retries), cancelled (manual)';

COMMENT ON COLUMN dead_letter_queue.priority IS
'Priority 1-10 (10 = highest) for retry scheduling';

COMMENT ON COLUMN dead_letter_queue.retry_count IS
'Attempts consumed. Incremented exactly once per pending -> retrying transition, by both the BEFORE UPDATE trigger (assigned from OLD) and MarkRetrying''s SET clause, which agree by construction.';
