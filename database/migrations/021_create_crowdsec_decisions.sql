-- Migration: CrowdSec Decisions Tracking
-- Description: Stores CrowdSec security decisions (blocks, bans) and metrics
-- Created: 2025-10-09

-- CrowdSec Decisions Table
CREATE TABLE IF NOT EXISTS crowdsec_decisions (
    id                      SERIAL PRIMARY KEY,
    agent_id                VARCHAR(100) NOT NULL,
    decision_id             VARCHAR(200),  -- CrowdSec decision ID (if available)
    ip_address              INET NOT NULL,
    decision_type           VARCHAR(50) NOT NULL,  -- 'ban', 'captcha', 'throttle'
    origin                  VARCHAR(50) NOT NULL,  -- 'crowdsec', 'manual', 'capi', 'list'
    scenario                VARCHAR(200),          -- Attack scenario that triggered the decision
    scope                   VARCHAR(50),           -- 'ip', 'range', 'country'
    value                   VARCHAR(200),          -- The actual value (IP, range, etc)
    duration                INTERVAL,              -- Duration of the ban
    created_at              TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    expires_at              TIMESTAMP WITH TIME ZONE,
    deleted_at              TIMESTAMP WITH TIME ZONE,  -- Soft delete for historical tracking
    is_active               BOOLEAN NOT NULL DEFAULT TRUE,
    reason                  TEXT,                  -- Human-readable reason
    metadata                JSONB,                 -- Additional metadata from CrowdSec

    -- Audit fields
    created_by              VARCHAR(100),          -- User who created manual block
    updated_at              TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    CONSTRAINT unique_active_decision UNIQUE (agent_id, ip_address, is_active)
);

-- CrowdSec Metrics Table (Time-series data)
CREATE TABLE IF NOT EXISTS crowdsec_metrics (
    time                    TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    agent_id                VARCHAR(100) NOT NULL,

    -- Decision counts
    total_decisions         INTEGER NOT NULL DEFAULT 0,
    active_bans             INTEGER NOT NULL DEFAULT 0,
    active_captchas         INTEGER NOT NULL DEFAULT 0,
    active_throttles        INTEGER NOT NULL DEFAULT 0,

    -- Origin breakdown
    crowdsec_decisions      INTEGER NOT NULL DEFAULT 0,  -- From CrowdSec scenarios
    manual_decisions        INTEGER NOT NULL DEFAULT 0,  -- Manual blocks
    capi_decisions          INTEGER NOT NULL DEFAULT 0,  -- From Community API
    list_decisions          INTEGER NOT NULL DEFAULT 0,  -- From blocklists

    -- Attack scenario breakdown
    ssh_bruteforce          INTEGER NOT NULL DEFAULT 0,
    http_scan               INTEGER NOT NULL DEFAULT 0,
    http_exploit            INTEGER NOT NULL DEFAULT 0,
    other_scenarios         INTEGER NOT NULL DEFAULT 0,

    -- Performance metrics
    ipset_size_v4           INTEGER NOT NULL DEFAULT 0,
    ipset_size_v6           INTEGER NOT NULL DEFAULT 0,

    -- Service health
    bouncer_installed       BOOLEAN NOT NULL DEFAULT FALSE,
    bouncer_mode            VARCHAR(20),  -- 'iptables', 'ipset', 'nftables'
    service_running         BOOLEAN NOT NULL DEFAULT FALSE,

    PRIMARY KEY (time, agent_id)
);

-- CrowdSec Alert History Table
CREATE TABLE IF NOT EXISTS crowdsec_alerts (
    id                      SERIAL PRIMARY KEY,
    agent_id                VARCHAR(100) NOT NULL,
    alert_id                VARCHAR(200),  -- CrowdSec alert ID
    scenario                VARCHAR(200) NOT NULL,
    message                 TEXT NOT NULL,
    ip_address              INET,
    events_count            INTEGER NOT NULL DEFAULT 1,
    capacity                INTEGER,  -- Scenario capacity threshold
    leakspeed               VARCHAR(50),  -- Bucket leakspeed
    simulated               BOOLEAN NOT NULL DEFAULT FALSE,
    created_at              TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    starts_at               TIMESTAMP WITH TIME ZONE,
    stops_at                TIMESTAMP WITH TIME ZONE,
    metadata                JSONB,
    decisions               JSONB  -- Array of decision IDs triggered by this alert
);

-- Indexes for efficient querying

-- Decisions indexes
CREATE INDEX IF NOT EXISTS idx_crowdsec_decisions_agent_id
    ON crowdsec_decisions (agent_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_crowdsec_decisions_ip
    ON crowdsec_decisions (ip_address);

CREATE INDEX IF NOT EXISTS idx_crowdsec_decisions_active
    ON crowdsec_decisions (agent_id, is_active)
    WHERE is_active = TRUE;

CREATE INDEX IF NOT EXISTS idx_crowdsec_decisions_expires
    ON crowdsec_decisions (expires_at)
    WHERE expires_at IS NOT NULL AND is_active = TRUE;

CREATE INDEX IF NOT EXISTS idx_crowdsec_decisions_type
    ON crowdsec_decisions (agent_id, decision_type)
    WHERE is_active = TRUE;

CREATE INDEX IF NOT EXISTS idx_crowdsec_decisions_origin
    ON crowdsec_decisions (agent_id, origin)
    WHERE is_active = TRUE;

-- Metrics indexes
CREATE INDEX IF NOT EXISTS idx_crowdsec_metrics_agent_time
    ON crowdsec_metrics (agent_id, time DESC);

CREATE INDEX IF NOT EXISTS idx_crowdsec_metrics_time
    ON crowdsec_metrics (time DESC);

-- Alerts indexes
CREATE INDEX IF NOT EXISTS idx_crowdsec_alerts_agent_time
    ON crowdsec_alerts (agent_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_crowdsec_alerts_scenario
    ON crowdsec_alerts (scenario, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_crowdsec_alerts_ip
    ON crowdsec_alerts (ip_address)
    WHERE ip_address IS NOT NULL;

-- Hypertables for time-series data (if using TimescaleDB)
-- SELECT create_hypertable('crowdsec_metrics', 'time', if_not_exists => TRUE);

-- Function to auto-expire decisions
CREATE OR REPLACE FUNCTION expire_crowdsec_decisions()
RETURNS void AS $$
BEGIN
    UPDATE crowdsec_decisions
    SET is_active = FALSE,
        deleted_at = NOW()
    WHERE is_active = TRUE
      AND expires_at IS NOT NULL
      AND expires_at < NOW();
END;
$$ LANGUAGE plpgsql;

-- Comments
COMMENT ON TABLE crowdsec_decisions IS 'Stores CrowdSec security decisions (blocks, bans) with historical tracking';
COMMENT ON COLUMN crowdsec_decisions.decision_id IS 'CrowdSec-generated decision ID';
COMMENT ON COLUMN crowdsec_decisions.decision_type IS 'Type of decision: ban, captcha, throttle';
COMMENT ON COLUMN crowdsec_decisions.origin IS 'Origin of decision: crowdsec, manual, capi, list';
COMMENT ON COLUMN crowdsec_decisions.scenario IS 'Attack scenario that triggered the decision';
COMMENT ON COLUMN crowdsec_decisions.is_active IS 'Whether decision is currently active';
COMMENT ON COLUMN crowdsec_decisions.deleted_at IS 'Soft delete timestamp for historical tracking';
COMMENT ON COLUMN crowdsec_decisions.metadata IS 'Additional metadata from CrowdSec in JSON format';

COMMENT ON TABLE crowdsec_metrics IS 'Time-series metrics for CrowdSec activity and performance';
COMMENT ON COLUMN crowdsec_metrics.total_decisions IS 'Total number of decisions at this time';
COMMENT ON COLUMN crowdsec_metrics.bouncer_mode IS 'Firewall bouncer mode: iptables, ipset, nftables';

COMMENT ON TABLE crowdsec_alerts IS 'CrowdSec security alerts that may trigger decisions';
COMMENT ON COLUMN crowdsec_alerts.scenario IS 'Security scenario that triggered the alert';
COMMENT ON COLUMN crowdsec_alerts.events_count IS 'Number of events that triggered this alert';
COMMENT ON COLUMN crowdsec_alerts.simulated IS 'Whether this alert was in simulation mode';
