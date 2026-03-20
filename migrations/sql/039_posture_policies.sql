-- Migration 039: Device Posture Policies and Compliance Reports
-- Zero Trust verification layer: "Is the device trustworthy?"

-- Posture Policies: Admin-defined compliance rules
CREATE TABLE IF NOT EXISTS posture_policies (
    id              SERIAL PRIMARY KEY,
    name            VARCHAR(255) NOT NULL,
    description     TEXT DEFAULT '',
    action          VARCHAR(20) NOT NULL DEFAULT 'warn' CHECK (action IN ('warn', 'block', 'quarantine')),
    enabled         BOOLEAN DEFAULT true,
    priority        INTEGER DEFAULT 0,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_posture_policies_enabled ON posture_policies(enabled);

-- Posture Policy Rules: Individual checks per policy
CREATE TABLE IF NOT EXISTS posture_policy_rules (
    id              SERIAL PRIMARY KEY,
    policy_id       INTEGER NOT NULL REFERENCES posture_policies(id) ON DELETE CASCADE,
    check_type      VARCHAR(50) NOT NULL CHECK (check_type IN (
        'os_version', 'os_name', 'firewall_enabled', 'disk_encryption',
        'antivirus_active', 'kernel_version', 'client_version',
        'crowdsec_enabled', 'suricata_enabled', 'wireguard_installed',
        'openvpn_installed', 'strongswan_installed', 'auto_updates_enabled'
    )),
    operator        VARCHAR(20) NOT NULL CHECK (operator IN (
        'equals', 'not_equals', 'gte', 'lte', 'contains', 'regex'
    )),
    expected_value  TEXT NOT NULL,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_posture_policy_rules_policy ON posture_policy_rules(policy_id);

-- Posture Reports: Latest posture snapshot per agent
CREATE TABLE IF NOT EXISTS posture_reports (
    id                  SERIAL PRIMARY KEY,
    agent_id            VARCHAR(255) NOT NULL UNIQUE,
    report_data         JSONB NOT NULL DEFAULT '{}',
    compliance_status   VARCHAR(20) NOT NULL DEFAULT 'unknown' CHECK (compliance_status IN (
        'compliant', 'non_compliant', 'unknown'
    )),
    violations          JSONB DEFAULT '[]',
    last_checked        TIMESTAMPTZ DEFAULT NOW(),
    updated_at          TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_posture_reports_agent ON posture_reports(agent_id);
CREATE INDEX IF NOT EXISTS idx_posture_reports_status ON posture_reports(compliance_status);

-- Posture Report History: Audit trail of compliance changes
CREATE TABLE IF NOT EXISTS posture_report_history (
    time                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    agent_id            VARCHAR(255) NOT NULL,
    compliance_status   VARCHAR(20) NOT NULL,
    violations          JSONB DEFAULT '[]',
    report_data         JSONB DEFAULT '{}',
    PRIMARY KEY (time, agent_id)
);

CREATE INDEX IF NOT EXISTS idx_posture_history_agent_time ON posture_report_history(agent_id, time DESC);

-- Cleanup function for posture report history (90-day retention, reads from data_retention_config)
CREATE OR REPLACE FUNCTION cleanup_posture_report_history()
RETURNS TABLE(rows_deleted INTEGER, time_taken INTERVAL) AS $$
DECLARE
    start_ts TIMESTAMPTZ := clock_timestamp();
    deleted INT := 0;
    retention_days INT;
BEGIN
    SELECT COALESCE(t.hourly_retention_days, c.hourly_retention_days, 90)
    INTO retention_days
    FROM data_retention_config c
    LEFT JOIN data_retention_table_config t ON t.table_name = 'posture_report_history'
    WHERE c.enabled = true ORDER BY c.created_at DESC LIMIT 1;

    IF retention_days IS NULL THEN retention_days := 90; END IF;

    DELETE FROM posture_report_history
    WHERE time < NOW() - make_interval(days => retention_days);

    GET DIAGNOSTICS deleted = ROW_COUNT;
    RETURN QUERY SELECT deleted, clock_timestamp() - start_ts;
END;
$$ LANGUAGE plpgsql;
