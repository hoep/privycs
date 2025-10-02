-- Migration: Agent Health Status Table
-- Description: Stores agent health status metrics and service health information
-- Created: 2025-10-02

-- Agent Health Status Table
CREATE TABLE IF NOT EXISTS agent_health_status (
    time                    TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    agent_id                VARCHAR(100) NOT NULL,
    healthy_services        INTEGER NOT NULL DEFAULT 0,
    total_services          INTEGER NOT NULL DEFAULT 0,
    health_percentage       DOUBLE PRECISION NOT NULL DEFAULT 0,
    deployment_state        VARCHAR(50),
    unhealthy_services      TEXT[], -- Array of unhealthy service names
    PRIMARY KEY (time, agent_id)
);

-- Indexes for efficient querying
CREATE INDEX IF NOT EXISTS idx_agent_health_agent_time
    ON agent_health_status (agent_id, time DESC);

CREATE INDEX IF NOT EXISTS idx_agent_health_time
    ON agent_health_status (time DESC);

CREATE INDEX IF NOT EXISTS idx_agent_health_percentage
    ON agent_health_status (health_percentage);

-- Index for recent health status queries (without volatile NOW() function)
-- CREATE INDEX IF NOT EXISTS idx_agent_health_recent
--     ON agent_health_status (agent_id, time DESC)
--     WHERE time >= CURRENT_TIMESTAMP - INTERVAL '24 hours';

-- Hypertable for time-series data (if using TimescaleDB)
-- SELECT create_hypertable('agent_health_status', 'time', if_not_exists => TRUE);

-- Comment
COMMENT ON TABLE agent_health_status IS 'Stores agent health status metrics over time';
COMMENT ON COLUMN agent_health_status.time IS 'Timestamp of health status measurement';
COMMENT ON COLUMN agent_health_status.agent_id IS 'Unique identifier for the agent';
COMMENT ON COLUMN agent_health_status.healthy_services IS 'Number of healthy services';
COMMENT ON COLUMN agent_health_status.total_services IS 'Total number of monitored services';
COMMENT ON COLUMN agent_health_status.health_percentage IS 'Overall health percentage (0-100)';
COMMENT ON COLUMN agent_health_status.deployment_state IS 'Overall deployment state (active, inactive, etc)';
COMMENT ON COLUMN agent_health_status.unhealthy_services IS 'Array of service names that are unhealthy';
