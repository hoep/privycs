-- database/migrations/035_create_suricata_tables.sql
-- Migration: Create Suricata IDS/IPS core tables
-- Author: Privycs Engineering Team
-- Date: 2025-10-14
-- Description: Creates 6 core tables for Suricata integration: status, alerts, auto-bans, rules, config, compliance violations

-- Table: suricata_status (analog zu crowdsec_metrics)
CREATE TABLE IF NOT EXISTS suricata_status (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,
    installed BOOLEAN NOT NULL DEFAULT false,
    service_running BOOLEAN NOT NULL DEFAULT false,
    version VARCHAR(50),
    interface VARCHAR(50),
    home_net VARCHAR(100),
    mode VARCHAR(20), -- 'ids' or 'ips'

    -- Performance metrics
    packets_per_second BIGINT DEFAULT 0,
    drop_rate DECIMAL(5,2) DEFAULT 0.0,
    cpu_usage DECIMAL(5,2) DEFAULT 0.0,
    memory_usage_mb INT DEFAULT 0,

    -- Rule statistics
    rules_loaded INT DEFAULT 0,
    rules_enabled INT DEFAULT 0,

    -- Alert counts (last collection period)
    alerts_critical INT DEFAULT 0,
    alerts_high INT DEFAULT 0,
    alerts_medium INT DEFAULT 0,
    alerts_low INT DEFAULT 0,

    timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_suricata_agent FOREIGN KEY (agent_id) REFERENCES agents(id) ON DELETE CASCADE
);

CREATE INDEX idx_suricata_status_agent ON suricata_status(agent_id);
CREATE INDEX idx_suricata_status_timestamp ON suricata_status(timestamp DESC);

-- Enable TimescaleDB hypertable for time-series data
SELECT create_hypertable('suricata_status', 'timestamp', if_not_exists => TRUE);

COMMENT ON TABLE suricata_status IS 'Suricata service status and metrics collected from agents';


-- Table: suricata_alerts (analog zu crowdsec_alerts)
CREATE TABLE IF NOT EXISTS suricata_alerts (
    id SERIAL PRIMARY KEY,
    alert_id VARCHAR(255) UNIQUE NOT NULL, -- Unique alert identifier
    agent_id VARCHAR(255) NOT NULL,

    -- Alert metadata
    timestamp TIMESTAMPTZ NOT NULL,
    flow_id BIGINT,
    in_iface VARCHAR(50),
    event_type VARCHAR(50),

    -- Network information
    src_ip INET NOT NULL,
    src_port INT,
    dest_ip INET NOT NULL,
    dest_port INT,
    proto VARCHAR(10),

    -- Alert details
    signature TEXT NOT NULL,
    signature_id INT NOT NULL,
    gid INT,
    rev INT,
    category VARCHAR(100),
    severity VARCHAR(20), -- 'critical', 'high', 'medium', 'low'
    action VARCHAR(20), -- 'alert', 'drop', 'reject'

    -- HTTP details (if applicable)
    http_hostname VARCHAR(255),
    http_url TEXT,
    http_method VARCHAR(10),
    http_user_agent TEXT,
    http_status INT,

    -- Payload (optional, truncated)
    payload_printable TEXT,

    -- Auto-ban tracking
    auto_ban_triggered BOOLEAN DEFAULT false,
    crowdsec_decision_id INT,

    -- Metadata (JSONB for extensibility)
    metadata JSONB,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_suricata_alert_agent FOREIGN KEY (agent_id) REFERENCES agents(id) ON DELETE CASCADE
);

CREATE INDEX idx_suricata_alerts_agent ON suricata_alerts(agent_id);
CREATE INDEX idx_suricata_alerts_timestamp ON suricata_alerts(timestamp DESC);
CREATE INDEX idx_suricata_alerts_src_ip ON suricata_alerts(src_ip);
CREATE INDEX idx_suricata_alerts_severity ON suricata_alerts(severity);
CREATE INDEX idx_suricata_alerts_category ON suricata_alerts(category);
CREATE INDEX idx_suricata_alerts_signature_id ON suricata_alerts(signature_id);
CREATE INDEX idx_suricata_alerts_auto_ban ON suricata_alerts(auto_ban_triggered) WHERE auto_ban_triggered = true;

-- Enable TimescaleDB hypertable
SELECT create_hypertable('suricata_alerts', 'timestamp', if_not_exists => TRUE);

COMMENT ON TABLE suricata_alerts IS 'Suricata IDS/IPS alerts from all agents';


-- Table: suricata_auto_bans (audit trail für auto-bans)
CREATE TABLE IF NOT EXISTS suricata_auto_bans (
    id SERIAL PRIMARY KEY,
    alert_id VARCHAR(255) NOT NULL,
    agent_id VARCHAR(255) NOT NULL,

    -- Ban details
    ip_address INET NOT NULL,
    ban_duration VARCHAR(10) NOT NULL, -- '24h', '168h', etc.
    severity VARCHAR(20) NOT NULL,

    -- Alert context
    signature TEXT NOT NULL,
    signature_id INT NOT NULL,
    category VARCHAR(100) NOT NULL,

    -- Network context
    alert_timestamp TIMESTAMPTZ NOT NULL,
    src_port INT,
    dest_ip INET,
    dest_port INT,
    protocol VARCHAR(10),

    -- Payload (for forensics)
    payload TEXT,

    -- Ban execution
    ban_timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    crowdsec_decision_id INT,

    CONSTRAINT fk_suricata_autoban_alert FOREIGN KEY (alert_id) REFERENCES suricata_alerts(alert_id) ON DELETE CASCADE,
    CONSTRAINT fk_suricata_autoban_agent FOREIGN KEY (agent_id) REFERENCES agents(id) ON DELETE CASCADE
);

CREATE INDEX idx_suricata_autobans_ip ON suricata_auto_bans(ip_address);
CREATE INDEX idx_suricata_autobans_timestamp ON suricata_auto_bans(ban_timestamp DESC);
CREATE INDEX idx_suricata_autobans_agent ON suricata_auto_bans(agent_id);
CREATE INDEX idx_suricata_autobans_severity ON suricata_auto_bans(severity);

COMMENT ON TABLE suricata_auto_bans IS 'Audit trail for automatic bans triggered by Suricata alerts';


-- Table: suricata_rules (rule management)
CREATE TABLE IF NOT EXISTS suricata_rules (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,

    -- Rule identification
    rule_id INT NOT NULL,
    gid INT NOT NULL DEFAULT 1,
    rev INT NOT NULL DEFAULT 1,

    -- Rule content
    rule_text TEXT NOT NULL,
    category VARCHAR(100),

    -- Rule status
    enabled BOOLEAN NOT NULL DEFAULT true,

    -- Statistics
    hits INT DEFAULT 0,
    last_triggered TIMESTAMPTZ,

    -- Metadata
    source VARCHAR(50), -- 'et/open', 'et/pro', 'custom'
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_suricata_rule_agent FOREIGN KEY (agent_id) REFERENCES agents(id) ON DELETE CASCADE,
    UNIQUE (agent_id, rule_id, gid)
);

CREATE INDEX idx_suricata_rules_agent ON suricata_rules(agent_id);
CREATE INDEX idx_suricata_rules_enabled ON suricata_rules(enabled) WHERE enabled = true;
CREATE INDEX idx_suricata_rules_category ON suricata_rules(category);

COMMENT ON TABLE suricata_rules IS 'Suricata rules configuration per agent';


-- Table: suricata_config (per-agent configuration)
CREATE TABLE IF NOT EXISTS suricata_config (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) UNIQUE NOT NULL,

    -- Basic configuration
    interface VARCHAR(50) NOT NULL,
    home_net VARCHAR(100) NOT NULL DEFAULT '10.8.0.0/24',
    external_net VARCHAR(100) NOT NULL DEFAULT '!$HOME_NET',

    -- Mode
    mode VARCHAR(20) NOT NULL DEFAULT 'ids', -- 'ids' or 'ips'

    -- Performance tuning
    threads INT DEFAULT 2,
    ring_size INT DEFAULT 2048,
    use_mmap BOOLEAN DEFAULT true,

    -- Auto-ban configuration
    auto_ban_enabled BOOLEAN DEFAULT true,
    auto_ban_critical BOOLEAN DEFAULT true,
    auto_ban_high BOOLEAN DEFAULT true,
    auto_ban_medium BOOLEAN DEFAULT false,
    auto_ban_low BOOLEAN DEFAULT false,

    -- Ban durations by severity
    ban_duration_critical VARCHAR(10) DEFAULT '168h', -- 7 days
    ban_duration_high VARCHAR(10) DEFAULT '24h',
    ban_duration_medium VARCHAR(10) DEFAULT '0h',
    ban_duration_low VARCHAR(10) DEFAULT '0h',

    -- Categories for auto-ban
    auto_ban_categories JSONB DEFAULT '["web-application-attack", "attempted-admin", "trojan-activity", "exploit-kit", "successful-admin", "successful-dos"]'::jsonb,

    -- Whitelist integration
    respect_crowdsec_whitelist BOOLEAN DEFAULT true,

    -- Rule sources
    enable_et_open BOOLEAN DEFAULT true,
    enable_et_pro BOOLEAN DEFAULT false,
    enable_custom_rules BOOLEAN DEFAULT true,

    -- Logging
    eve_log_path VARCHAR(255) DEFAULT '/var/log/suricata/eve.json',

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_suricata_config_agent FOREIGN KEY (agent_id) REFERENCES agents(id) ON DELETE CASCADE
);

CREATE INDEX idx_suricata_config_agent ON suricata_config(agent_id);

COMMENT ON TABLE suricata_config IS 'Per-agent Suricata configuration';


-- Table: compliance_violations (CLAUDE.md enforcement)
CREATE TABLE IF NOT EXISTS compliance_violations (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,
    violation_type VARCHAR(100) NOT NULL,
    description TEXT NOT NULL,
    code_snippet TEXT,
    severity VARCHAR(20) DEFAULT 'high',
    resolved BOOLEAN DEFAULT false,
    timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_compliance_agent FOREIGN KEY (agent_id) REFERENCES agents(id) ON DELETE CASCADE
);

CREATE INDEX idx_compliance_violations_agent ON compliance_violations(agent_id);
CREATE INDEX idx_compliance_violations_unresolved ON compliance_violations(resolved) WHERE resolved = false;
CREATE INDEX idx_compliance_violations_timestamp ON compliance_violations(timestamp DESC);

COMMENT ON TABLE compliance_violations IS 'CLAUDE.md compliance violations logged for all agents';
