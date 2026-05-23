-- Migration 124: Interface Migration/Clone Job Tracking
-- Tracks migration jobs for copying/moving VPN interfaces between agents

CREATE TABLE IF NOT EXISTS interface_migration_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_agent_id VARCHAR(255) NOT NULL,
    target_agent_id VARCHAR(255) NOT NULL,
    protocol VARCHAR(20) NOT NULL
        CHECK (protocol IN ('wireguard', 'openvpn', 'ipsec')),
    source_interface_id INTEGER NOT NULL,
    target_interface_id INTEGER,
    migration_mode VARCHAR(10) NOT NULL
        CHECK (migration_mode IN ('clone', 'move')),
    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'in_progress', 'deploying', 'completed', 'failed', 'rolled_back')),
    options JSONB DEFAULT '{}',
    progress INTEGER DEFAULT 0
        CHECK (progress >= 0 AND progress <= 100),
    progress_detail TEXT,
    error_message TEXT,
    items_total INTEGER DEFAULT 0,
    items_completed INTEGER DEFAULT 0,
    rollback_data JSONB,
    created_by VARCHAR(255),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    started_at TIMESTAMP,
    completed_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_migration_jobs_status ON interface_migration_jobs(status);
CREATE INDEX IF NOT EXISTS idx_migration_jobs_source ON interface_migration_jobs(source_agent_id);
CREATE INDEX IF NOT EXISTS idx_migration_jobs_target ON interface_migration_jobs(target_agent_id);
CREATE INDEX IF NOT EXISTS idx_migration_jobs_created ON interface_migration_jobs(created_at DESC);
