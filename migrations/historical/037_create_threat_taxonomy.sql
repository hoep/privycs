-- Migration: 037_create_threat_taxonomy.sql
-- Description: Create unified threat taxonomy system tables
-- Author: Privycs Security Team
-- Date: 2025-10-21
-- Compliance: PostgreSQL 16+, GDPR, SOC2, ISO27001

-- ============================================================================
-- TABLE 1: unified_threat_taxonomy
-- Description: Core taxonomy table defining threat domains and categories
-- ============================================================================

CREATE TABLE IF NOT EXISTS unified_threat_taxonomy (
    id SERIAL PRIMARY KEY,

    -- Level 1: Threat Domain (English - Primary Identifier)
    threat_domain VARCHAR(50) NOT NULL CHECK (threat_domain IN (
        'RECONNAISSANCE',
        'UNAUTHORIZED ACCESS',
        'EXECUTION & EXPLOITATION',
        'COMMAND & CONTROL',
        'EXFILTRATION & IMPACT',
        'POLICY & REPUTATION'
    )),
    domain_description TEXT,
    domain_icon VARCHAR(10), -- Emoji icon for UI display

    -- Level 2: Unified Category
    category_id VARCHAR(20) NOT NULL UNIQUE, -- e.g., 'RECON-001', 'ACCESS-001'
    category_name VARCHAR(100) NOT NULL, -- e.g., 'Network Scanning', 'Brute Force'
    category_description TEXT,

    -- Level 3: Sub-Category (optional for future expansion)
    subcategory_id VARCHAR(20),
    subcategory_name VARCHAR(100),

    -- Level 4: Specific Indicators (handled via mapping tables)

    -- Severity and Priority
    severity VARCHAR(20) NOT NULL CHECK (severity IN ('low', 'medium', 'high', 'critical')),
    priority INTEGER NOT NULL CHECK (priority BETWEEN 1 AND 5), -- 1=highest, 5=lowest

    -- MITRE ATT&CK Mapping
    mitre_tactic_id VARCHAR(10), -- e.g., 'TA0043'
    mitre_tactic_name VARCHAR(100), -- e.g., 'Reconnaissance'
    mitre_technique_id VARCHAR(10), -- e.g., 'T1595'

    -- Metadata
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(100),
    is_active BOOLEAN DEFAULT TRUE,

    -- Audit Trail
    version INTEGER DEFAULT 1,
    change_log JSONB DEFAULT '[]'::jsonb
);

-- Create indexes for performance
CREATE INDEX idx_threat_taxonomy_domain ON unified_threat_taxonomy(threat_domain) WHERE is_active = TRUE;
CREATE INDEX idx_threat_taxonomy_category ON unified_threat_taxonomy(category_id) WHERE is_active = TRUE;
CREATE INDEX idx_threat_taxonomy_severity ON unified_threat_taxonomy(severity) WHERE is_active = TRUE;
CREATE INDEX idx_threat_taxonomy_priority ON unified_threat_taxonomy(priority) WHERE is_active = TRUE;
CREATE INDEX idx_threat_taxonomy_mitre ON unified_threat_taxonomy(mitre_tactic_id) WHERE is_active = TRUE;

-- Composite index for common queries
CREATE INDEX idx_threat_taxonomy_domain_severity ON unified_threat_taxonomy(threat_domain, severity) WHERE is_active = TRUE;

-- Add column comments for documentation
COMMENT ON TABLE unified_threat_taxonomy IS 'Unified threat taxonomy system consolidating Suricata, CrowdSec, and threat intelligence classifications';
COMMENT ON COLUMN unified_threat_taxonomy.threat_domain IS 'Level 1: Primary threat domain (English identifier)';
COMMENT ON COLUMN unified_threat_taxonomy.category_id IS 'Level 2: Unique category identifier (e.g., RECON-001)';
COMMENT ON COLUMN unified_threat_taxonomy.severity IS 'Threat severity: low, medium, high, critical';
COMMENT ON COLUMN unified_threat_taxonomy.priority IS 'Response priority: 1 (highest) to 5 (lowest)';
COMMENT ON COLUMN unified_threat_taxonomy.mitre_tactic_id IS 'MITRE ATT&CK Tactic ID (e.g., TA0043)';

-- ============================================================================
-- TABLE 2: suricata_taxonomy_mapping
-- Description: Maps Suricata classtypes to unified taxonomy
-- ============================================================================

CREATE TABLE IF NOT EXISTS suricata_taxonomy_mapping (
    id SERIAL PRIMARY KEY,

    -- Suricata Classification
    suricata_classtype VARCHAR(100) NOT NULL UNIQUE, -- e.g., 'suspicious-login', 'trojan-activity'
    suricata_description TEXT,

    -- Unified Taxonomy Reference
    category_id VARCHAR(20) NOT NULL,

    -- Mapping Metadata
    confidence_score DECIMAL(3,2) DEFAULT 1.0 CHECK (confidence_score BETWEEN 0 AND 1), -- 0.0 to 1.0
    mapping_priority INTEGER DEFAULT 2, -- Override priority if needed

    -- Audit Trail
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    mapped_by VARCHAR(100),
    is_active BOOLEAN DEFAULT TRUE,

    -- Foreign Key
    CONSTRAINT fk_suricata_taxonomy
        FOREIGN KEY (category_id)
        REFERENCES unified_threat_taxonomy(category_id)
        ON DELETE RESTRICT
        ON UPDATE CASCADE
);

-- Create indexes
CREATE INDEX idx_suricata_mapping_classtype ON suricata_taxonomy_mapping(suricata_classtype) WHERE is_active = TRUE;
CREATE INDEX idx_suricata_mapping_category ON suricata_taxonomy_mapping(category_id) WHERE is_active = TRUE;
CREATE INDEX idx_suricata_mapping_confidence ON suricata_taxonomy_mapping(confidence_score DESC) WHERE is_active = TRUE;

COMMENT ON TABLE suricata_taxonomy_mapping IS 'Maps Suricata IDS classtypes to unified threat taxonomy (61,555+ rules coverage)';
COMMENT ON COLUMN suricata_taxonomy_mapping.confidence_score IS 'Mapping confidence: 1.0 = exact match, 0.5 = partial match';

-- ============================================================================
-- TABLE 3: crowdsec_taxonomy_mapping
-- Description: Maps CrowdSec scenarios to unified taxonomy
-- ============================================================================

CREATE TABLE IF NOT EXISTS crowdsec_taxonomy_mapping (
    id SERIAL PRIMARY KEY,

    -- CrowdSec Scenario
    crowdsec_scenario VARCHAR(200) NOT NULL UNIQUE, -- e.g., 'crowdsecurity/ssh-bf'
    scenario_description TEXT,
    scenario_type VARCHAR(50), -- e.g., 'ban', 'captcha', 'throttle'

    -- Unified Taxonomy Reference
    category_id VARCHAR(20) NOT NULL,

    -- Mapping Metadata
    confidence_score DECIMAL(3,2) DEFAULT 1.0 CHECK (confidence_score BETWEEN 0 AND 1),
    mapping_priority INTEGER DEFAULT 2,

    -- Audit Trail
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    mapped_by VARCHAR(100),
    is_active BOOLEAN DEFAULT TRUE,

    -- Foreign Key
    CONSTRAINT fk_crowdsec_taxonomy
        FOREIGN KEY (category_id)
        REFERENCES unified_threat_taxonomy(category_id)
        ON DELETE RESTRICT
        ON UPDATE CASCADE
);

-- Create indexes
CREATE INDEX idx_crowdsec_mapping_scenario ON crowdsec_taxonomy_mapping(crowdsec_scenario) WHERE is_active = TRUE;
CREATE INDEX idx_crowdsec_mapping_category ON crowdsec_taxonomy_mapping(category_id) WHERE is_active = TRUE;
CREATE INDEX idx_crowdsec_mapping_type ON crowdsec_taxonomy_mapping(scenario_type) WHERE is_active = TRUE;

COMMENT ON TABLE crowdsec_taxonomy_mapping IS 'Maps CrowdSec scenarios to unified threat taxonomy';
COMMENT ON COLUMN crowdsec_taxonomy_mapping.scenario_type IS 'CrowdSec decision type: ban, captcha, throttle';

-- ============================================================================
-- TABLE 4: blocklist_taxonomy_mapping
-- Description: Maps threat intelligence blocklists to unified taxonomy
-- ============================================================================

CREATE TABLE IF NOT EXISTS blocklist_taxonomy_mapping (
    id SERIAL PRIMARY KEY,

    -- Blocklist Provider
    provider_name VARCHAR(100) NOT NULL, -- e.g., 'Spamhaus', 'Dshield', 'AbuseIPDB'
    blocklist_name VARCHAR(100) NOT NULL, -- e.g., 'DROP', 'EDROP', 'ASN-DROP'
    provider_description TEXT,

    -- Unified Taxonomy Reference
    category_id VARCHAR(20) NOT NULL,

    -- Mapping Metadata
    confidence_score DECIMAL(3,2) DEFAULT 0.8 CHECK (confidence_score BETWEEN 0 AND 1),
    mapping_priority INTEGER DEFAULT 3, -- Lower priority than real-time detections

    -- Audit Trail
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    mapped_by VARCHAR(100),
    is_active BOOLEAN DEFAULT TRUE,

    -- Composite unique constraint
    CONSTRAINT uq_blocklist_provider
        UNIQUE (provider_name, blocklist_name),

    -- Foreign Key
    CONSTRAINT fk_blocklist_taxonomy
        FOREIGN KEY (category_id)
        REFERENCES unified_threat_taxonomy(category_id)
        ON DELETE RESTRICT
        ON UPDATE CASCADE
);

-- Create indexes
CREATE INDEX idx_blocklist_mapping_provider ON blocklist_taxonomy_mapping(provider_name) WHERE is_active = TRUE;
CREATE INDEX idx_blocklist_mapping_category ON blocklist_taxonomy_mapping(category_id) WHERE is_active = TRUE;
CREATE INDEX idx_blocklist_mapping_confidence ON blocklist_taxonomy_mapping(confidence_score DESC) WHERE is_active = TRUE;

COMMENT ON TABLE blocklist_taxonomy_mapping IS 'Maps threat intelligence blocklists (Spamhaus, Dshield, etc.) to unified threat taxonomy';
COMMENT ON COLUMN blocklist_taxonomy_mapping.confidence_score IS 'Blocklist reputation score: 1.0 = verified malicious, 0.5 = suspicious';

-- ============================================================================
-- TRIGGERS: Automatic timestamp updates
-- ============================================================================

-- Trigger function for updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Apply triggers to all taxonomy tables
CREATE TRIGGER update_threat_taxonomy_updated_at
    BEFORE UPDATE ON unified_threat_taxonomy
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_suricata_mapping_updated_at
    BEFORE UPDATE ON suricata_taxonomy_mapping
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_crowdsec_mapping_updated_at
    BEFORE UPDATE ON crowdsec_taxonomy_mapping
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_blocklist_mapping_updated_at
    BEFORE UPDATE ON blocklist_taxonomy_mapping
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- ============================================================================
-- GRANTS: Security permissions
-- ============================================================================

-- Grant permissions to gateway service user
-- Note: Replace 'privycs_gateway' with actual database user
-- GRANT SELECT, INSERT, UPDATE ON unified_threat_taxonomy TO privycs_gateway;
-- GRANT SELECT, INSERT, UPDATE ON suricata_taxonomy_mapping TO privycs_gateway;
-- GRANT SELECT, INSERT, UPDATE ON crowdsec_taxonomy_mapping TO privycs_gateway;
-- GRANT SELECT, INSERT, UPDATE ON blocklist_taxonomy_mapping TO privycs_gateway;
-- GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO privycs_gateway;

-- ============================================================================
-- VERIFICATION QUERIES
-- ============================================================================

-- Verify table creation
-- SELECT table_name FROM information_schema.tables
-- WHERE table_schema = 'public'
-- AND table_name LIKE '%taxonomy%'
-- ORDER BY table_name;

-- Verify indexes
-- SELECT indexname, tablename FROM pg_indexes
-- WHERE tablename LIKE '%taxonomy%'
-- ORDER BY tablename, indexname;

-- Verify foreign key constraints
-- SELECT conname, conrelid::regclass, confrelid::regclass
-- FROM pg_constraint
-- WHERE contype = 'f'
-- AND conrelid::regclass::text LIKE '%taxonomy%';
