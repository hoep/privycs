-- Migration 042: Device Posture Robustness
-- Adds hysteresis counters, grace period tracking, enforcement cooldown
-- and a 'degraded' compliance status for transient collection failures.

-- Extend compliance_status to include 'degraded'
ALTER TABLE posture_reports
    DROP CONSTRAINT IF EXISTS posture_reports_compliance_status_check;

ALTER TABLE posture_reports
    ADD CONSTRAINT posture_reports_compliance_status_check
    CHECK (compliance_status IN ('compliant', 'non_compliant', 'unknown', 'degraded'));

-- Hysteresis + cooldown tracking
ALTER TABLE posture_reports
    ADD COLUMN IF NOT EXISTS consecutive_non_compliant INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS consecutive_errors INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS last_compliant_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS last_enforcement_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS last_enforcement_action VARCHAR(20);

COMMENT ON COLUMN posture_reports.consecutive_non_compliant IS
    'Count of consecutive non-compliant reports. Flip to non_compliant status only after threshold (default 3) to suppress transient false positives.';
COMMENT ON COLUMN posture_reports.consecutive_errors IS
    'Count of consecutive degraded/error reports. Does not trigger enforcement; tracks collection reliability.';
COMMENT ON COLUMN posture_reports.last_compliant_at IS
    'Timestamp of the last confirmed-compliant report. Used for dashboards and enforcement grace periods.';
COMMENT ON COLUMN posture_reports.last_enforcement_at IS
    'Last time an enforcement action (block/quarantine) was sent to the agent. Used for cooldown to prevent flap-enforcement loops.';
COMMENT ON COLUMN posture_reports.last_enforcement_action IS
    'Last enforcement action sent to the agent: block, quarantine, or none.';
