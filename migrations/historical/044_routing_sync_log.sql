-- Migration 044: Routing Sync Audit Log
-- Version: 0.6.2
-- Purpose: Event-driven routing synchronization audit trail
-- Tracks routing sync events from Gateway to Agent for compliance and debugging

-- routing_sync_log: Audit trail for routing synchronization events
CREATE TABLE IF NOT EXISTS routing_sync_log (
    id BIGSERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,
    sync_timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    success BOOLEAN NOT NULL DEFAULT FALSE,
    routes_applied INTEGER DEFAULT 0,
    routes_removed INTEGER DEFAULT 0,
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indexes for performance
CREATE INDEX IF NOT EXISTS idx_routing_sync_log_agent_id
    ON routing_sync_log(agent_id);

CREATE INDEX IF NOT EXISTS idx_routing_sync_log_timestamp
    ON routing_sync_log(sync_timestamp DESC);

CREATE INDEX IF NOT EXISTS idx_routing_sync_log_agent_timestamp
    ON routing_sync_log(agent_id, sync_timestamp DESC);

-- Index for health check queries (finding stale sync agents)
CREATE INDEX IF NOT EXISTS idx_routing_sync_log_stale_check
    ON routing_sync_log(agent_id, sync_timestamp)
    WHERE success = TRUE;

-- Comments for documentation
COMMENT ON TABLE routing_sync_log IS
    'Audit trail for routing synchronization events between Gateway and Agents';

COMMENT ON COLUMN routing_sync_log.agent_id IS
    'Agent ID that received routing sync (references agent_configurations.agent_id)';

COMMENT ON COLUMN routing_sync_log.sync_timestamp IS
    'Timestamp when routing sync was sent to agent';

COMMENT ON COLUMN routing_sync_log.success IS
    'Whether agent successfully applied routes to kernel routing table';

COMMENT ON COLUMN routing_sync_log.routes_applied IS
    'Number of routes added/updated in kernel routing table';

COMMENT ON COLUMN routing_sync_log.routes_removed IS
    'Number of routes removed from kernel routing table';

COMMENT ON COLUMN routing_sync_log.error_message IS
    'Error message if routing sync failed on agent';

-- Insert test data for development
INSERT INTO routing_sync_log (agent_id, sync_timestamp, success, routes_applied, routes_removed, error_message)
VALUES
    ('agent-001', NOW() - INTERVAL '5 minutes', TRUE, 5, 2, NULL),
    ('agent-002', NOW() - INTERVAL '10 minutes', TRUE, 3, 0, NULL),
    ('agent-001', NOW() - INTERVAL '35 minutes', FALSE, 0, 0, 'Timeout waiting for agent response')
ON CONFLICT DO NOTHING;
