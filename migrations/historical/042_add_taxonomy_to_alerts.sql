-- Migration: 042_add_taxonomy_to_alerts.sql
-- Description: Add unified threat taxonomy columns to existing alert tables
-- Author: Privycs Security Team
-- Date: 2025-10-21
-- Compliance: Backward compatible, non-breaking change

-- ============================================================================
-- ALTER: suricata_alerts - Add Taxonomy Columns
-- ============================================================================

ALTER TABLE suricata_alerts
    ADD COLUMN IF NOT EXISTS threat_domain VARCHAR(50),
    ADD COLUMN IF NOT EXISTS threat_category_id VARCHAR(20),
    ADD COLUMN IF NOT EXISTS threat_category_name VARCHAR(100),
    ADD COLUMN IF NOT EXISTS threat_severity VARCHAR(20),
    ADD COLUMN IF NOT EXISTS threat_priority INTEGER,
    ADD COLUMN IF NOT EXISTS mitre_tactic_id VARCHAR(10),
    ADD COLUMN IF NOT EXISTS classification_confidence DECIMAL(3,2) DEFAULT 1.0,
    ADD COLUMN IF NOT EXISTS classified_at TIMESTAMP WITH TIME ZONE;

-- Create indexes for taxonomy filtering
CREATE INDEX IF NOT EXISTS idx_suricata_alerts_threat_domain
    ON suricata_alerts(threat_domain, timestamp DESC)
    WHERE threat_domain IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_suricata_alerts_threat_category
    ON suricata_alerts(threat_category_id, timestamp DESC)
    WHERE threat_category_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_suricata_alerts_threat_severity
    ON suricata_alerts(threat_severity, timestamp DESC)
    WHERE threat_severity IS NOT NULL;

-- Composite index for dashboard queries
CREATE INDEX IF NOT EXISTS idx_suricata_alerts_taxonomy_composite
    ON suricata_alerts(agent_id, threat_domain, threat_severity, timestamp DESC)
    WHERE threat_domain IS NOT NULL;

COMMENT ON COLUMN suricata_alerts.threat_domain IS 'Unified threat taxonomy domain (e.g., RECONNAISSANCE, UNAUTHORIZED ACCESS)';
COMMENT ON COLUMN suricata_alerts.threat_category_id IS 'Unified category ID (e.g., RECON-001, ACCESS-001)';
COMMENT ON COLUMN suricata_alerts.threat_category_name IS 'Human-readable category name';
COMMENT ON COLUMN suricata_alerts.threat_severity IS 'Unified severity: low, medium, high, critical';
COMMENT ON COLUMN suricata_alerts.threat_priority IS 'Response priority: 1 (highest) to 5 (lowest)';
COMMENT ON COLUMN suricata_alerts.classification_confidence IS 'Classification confidence score (0.0 to 1.0)';

-- ============================================================================
-- ALTER: crowdsec_decisions - Add Taxonomy Columns
-- ============================================================================

ALTER TABLE crowdsec_decisions
    ADD COLUMN IF NOT EXISTS threat_domain VARCHAR(50),
    ADD COLUMN IF NOT EXISTS threat_category_id VARCHAR(20),
    ADD COLUMN IF NOT EXISTS threat_category_name VARCHAR(100),
    ADD COLUMN IF NOT EXISTS threat_severity VARCHAR(20),
    ADD COLUMN IF NOT EXISTS threat_priority INTEGER,
    ADD COLUMN IF NOT EXISTS mitre_tactic_id VARCHAR(10),
    ADD COLUMN IF NOT EXISTS classification_confidence DECIMAL(3,2) DEFAULT 1.0,
    ADD COLUMN IF NOT EXISTS classified_at TIMESTAMP WITH TIME ZONE;

-- Create indexes for taxonomy filtering
CREATE INDEX IF NOT EXISTS idx_crowdsec_decisions_threat_domain
    ON crowdsec_decisions(threat_domain, created_at DESC)
    WHERE threat_domain IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_crowdsec_decisions_threat_category
    ON crowdsec_decisions(threat_category_id, created_at DESC)
    WHERE threat_category_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_crowdsec_decisions_threat_severity
    ON crowdsec_decisions(threat_severity, created_at DESC)
    WHERE threat_severity IS NOT NULL;

-- Composite index for dashboard queries
CREATE INDEX IF NOT EXISTS idx_crowdsec_decisions_taxonomy_composite
    ON crowdsec_decisions(agent_id, threat_domain, threat_severity, created_at DESC)
    WHERE threat_domain IS NOT NULL;

COMMENT ON COLUMN crowdsec_decisions.threat_domain IS 'Unified threat taxonomy domain';
COMMENT ON COLUMN crowdsec_decisions.threat_category_id IS 'Unified category ID';
COMMENT ON COLUMN crowdsec_decisions.classification_confidence IS 'Classification confidence score (0.0 to 1.0)';

-- ============================================================================
-- VERIFICATION QUERIES
-- ============================================================================

-- Verify suricata_alerts schema
-- SELECT column_name, data_type, is_nullable
-- FROM information_schema.columns
-- WHERE table_name = 'suricata_alerts' AND column_name LIKE 'threat%'
-- ORDER BY ordinal_position;

-- Verify crowdsec_decisions schema
-- SELECT column_name, data_type, is_nullable
-- FROM information_schema.columns
-- WHERE table_name = 'crowdsec_decisions' AND column_name LIKE 'threat%'
-- ORDER BY ordinal_position;
