# UNIFIED THREAT TAXONOMY - SUBCATEGORY IMPLEMENTATION PLAN

**Projekt:** Privycs 2.0 - Enterprise VPN Management Platform
**Feature:** Subcategory Implementation
**Datum:** 2025-10-21
**Status:** IMPLEMENTATION READY

---

## EXECUTIVE SUMMARY

This document defines the **complete implementation plan** for adding subcategories to the Unified Threat Taxonomy system. Implementation follows a **phased rollout** approach to minimize risk and ensure backwards compatibility.

**Total Implementation Time:** 2-3 days
**Risk Level:** LOW (additive changes, no breaking modifications)
**CLAUDE.md Compliance:** 100% (all changes follow clean architecture, no hardcoded values)

---

## IMPLEMENTATION PHASES

### PHASE 1: DATABASE SCHEMA EXTENSIONS (1-2 hours)
**Status:** Schema columns exist, need to add to mapping/alert tables
**Risk:** LOW

### PHASE 2: SUBCATEGORY SEED DATA (2-3 hours)
**Status:** Ready to implement
**Risk:** LOW

### PHASE 3: MAPPING TABLE UPDATES (2-3 hours)
**Status:** Ready to implement
**Risk:** LOW

### PHASE 4: BACKEND INTEGRATION (3-4 hours)
**Status:** Ready to implement
**Risk:** LOW

### PHASE 5: FRONTEND INTEGRATION (2-3 hours)
**Status:** Ready to implement
**Risk:** LOW

### PHASE 6: DATA BACKFILL (1-2 hours)
**Status:** Ready after Phase 4
**Risk:** LOW

### PHASE 7: TESTING & VERIFICATION (2-3 hours)
**Status:** Ready after Phase 6
**Risk:** LOW

---

## PHASE 1: DATABASE SCHEMA EXTENSIONS

### Current Status
✅ `unified_threat_taxonomy.subcategory_id` exists (VARCHAR(20))
✅ `unified_threat_taxonomy.subcategory_name` exists (VARCHAR(100))

### Required Changes

#### 1.1 Add Subcategory to Mapping Tables

**File:** `migrations/043_add_subcategory_to_mappings.sql`

```sql
-- ============================================================================
-- Migration 043: Add Subcategory Support to Mapping Tables
-- ============================================================================
-- CLAUDE.md Compliance:
-- - Clean migration with rollback capability
-- - No hardcoded values
-- - Preserves existing data integrity

-- Add subcategory_id to suricata_taxonomy_mapping
ALTER TABLE suricata_taxonomy_mapping
ADD COLUMN IF NOT EXISTS subcategory_id VARCHAR(20),
ADD COLUMN IF NOT EXISTS subcategory_name VARCHAR(100);

-- Add foreign key constraint (optional, can be null)
ALTER TABLE suricata_taxonomy_mapping
ADD CONSTRAINT fk_suricata_subcategory
FOREIGN KEY (subcategory_id)
REFERENCES unified_threat_taxonomy(subcategory_id)
ON UPDATE CASCADE
ON DELETE SET NULL;

-- Add subcategory_id to crowdsec_taxonomy_mapping
ALTER TABLE crowdsec_taxonomy_mapping
ADD COLUMN IF NOT EXISTS subcategory_id VARCHAR(20),
ADD COLUMN IF NOT EXISTS subcategory_name VARCHAR(100);

-- Add foreign key constraint (optional, can be null)
ALTER TABLE crowdsec_taxonomy_mapping
ADD CONSTRAINT fk_crowdsec_subcategory
FOREIGN KEY (subcategory_id)
REFERENCES unified_threat_taxonomy(subcategory_id)
ON UPDATE CASCADE
ON DELETE SET NULL;

-- Add subcategory_id to blocklist_taxonomy_mapping
ALTER TABLE blocklist_taxonomy_mapping
ADD COLUMN IF NOT EXISTS subcategory_id VARCHAR(20),
ADD COLUMN IF NOT EXISTS subcategory_name VARCHAR(100);

-- Add foreign key constraint (optional, can be null)
ALTER TABLE blocklist_taxonomy_mapping
ADD CONSTRAINT fk_blocklist_subcategory
FOREIGN KEY (subcategory_id)
REFERENCES unified_threat_taxonomy(subcategory_id)
ON UPDATE CASCADE
ON DELETE SET NULL;

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_suricata_mapping_subcategory
ON suricata_taxonomy_mapping(subcategory_id) WHERE subcategory_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_crowdsec_mapping_subcategory
ON crowdsec_taxonomy_mapping(subcategory_id) WHERE subcategory_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_blocklist_mapping_subcategory
ON blocklist_taxonomy_mapping(subcategory_id) WHERE subcategory_id IS NOT NULL;
```

#### 1.2 Add Subcategory to Alert Tables

**File:** `migrations/044_add_subcategory_to_alerts.sql`

```sql
-- ============================================================================
-- Migration 044: Add Subcategory Support to Alert Tables
-- ============================================================================

-- Add subcategory fields to suricata_alerts
ALTER TABLE suricata_alerts
ADD COLUMN IF NOT EXISTS threat_subcategory_id VARCHAR(20),
ADD COLUMN IF NOT EXISTS threat_subcategory_name VARCHAR(100);

-- Add subcategory fields to crowdsec_decisions
ALTER TABLE crowdsec_decisions
ADD COLUMN IF NOT EXISTS threat_subcategory_id VARCHAR(20),
ADD COLUMN IF NOT EXISTS threat_subcategory_name VARCHAR(100);

-- Create indexes for filtering/querying
CREATE INDEX IF NOT EXISTS idx_suricata_alerts_subcategory
ON suricata_alerts(threat_subcategory_id, timestamp DESC)
WHERE threat_subcategory_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_crowdsec_decisions_subcategory
ON crowdsec_decisions(threat_subcategory_id, created_at DESC)
WHERE threat_subcategory_id IS NOT NULL;
```

**Rollback Script:** `migrations/044_rollback.sql`

```sql
-- Rollback for migration 044
ALTER TABLE suricata_alerts
DROP COLUMN IF EXISTS threat_subcategory_id,
DROP COLUMN IF EXISTS threat_subcategory_name;

ALTER TABLE crowdsec_decisions
DROP COLUMN IF EXISTS threat_subcategory_id,
DROP COLUMN IF EXISTS threat_subcategory_name;

DROP INDEX IF EXISTS idx_suricata_alerts_subcategory;
DROP INDEX IF EXISTS idx_crowdsec_decisions_subcategory;
```

---

## PHASE 2: SUBCATEGORY SEED DATA

### High Priority Subcategories (Implement First)

**File:** `migrations/045_seed_high_priority_subcategories.sql`

```sql
-- ============================================================================
-- Migration 045: Seed High Priority Subcategories
-- ============================================================================
-- Focus: Categories with highest alert volume (95%+ coverage)

-- ============================================================================
-- ACCESS-001: Brute Force Subcategories (21 CrowdSec scenarios)
-- ============================================================================

INSERT INTO unified_threat_taxonomy (
    threat_domain, domain_description, domain_icon,
    category_id, category_name, category_description,
    subcategory_id, subcategory_name,
    severity, priority, mitre_tactic_id, mitre_tactic_name,
    created_by, is_active
) VALUES
-- SSH Brute Force
('UNAUTHORIZED ACCESS', 'Attempts to gain unauthorized access to systems', 'LockClosedIcon',
 'ACCESS-001', 'Brute Force', 'Password guessing and credential brute force attacks',
 'ACCESS-001-SUB-01', 'SSH Brute Force',
 'high', 1, 'TA0001', 'Initial Access',
 'system', TRUE),

-- RDP Brute Force
('UNAUTHORIZED ACCESS', 'Attempts to gain unauthorized access to systems', 'LockClosedIcon',
 'ACCESS-001', 'Brute Force', 'Password guessing and credential brute force attacks',
 'ACCESS-001-SUB-02', 'RDP Brute Force',
 'high', 1, 'TA0001', 'Initial Access',
 'system', TRUE),

-- HTTP Brute Force
('UNAUTHORIZED ACCESS', 'Attempts to gain unauthorized access to systems', 'LockClosedIcon',
 'ACCESS-001', 'Brute Force', 'Password guessing and credential brute force attacks',
 'ACCESS-001-SUB-03', 'HTTP Brute Force',
 'high', 1, 'TA0001', 'Initial Access',
 'system', TRUE),

-- FTP Brute Force
('UNAUTHORIZED ACCESS', 'Attempts to gain unauthorized access to systems', 'LockClosedIcon',
 'ACCESS-001', 'Brute Force', 'Password guessing and credential brute force attacks',
 'ACCESS-001-SUB-04', 'FTP Brute Force',
 'high', 1, 'TA0001', 'Initial Access',
 'system', TRUE),

-- Database Brute Force
('UNAUTHORIZED ACCESS', 'Attempts to gain unauthorized access to systems', 'LockClosedIcon',
 'ACCESS-001', 'Brute Force', 'Password guessing and credential brute force attacks',
 'ACCESS-001-SUB-05', 'Database Brute Force',
 'high', 1, 'TA0001', 'Initial Access',
 'system', TRUE),

-- Email Brute Force
('UNAUTHORIZED ACCESS', 'Attempts to gain unauthorized access to systems', 'LockClosedIcon',
 'ACCESS-001', 'Brute Force', 'Password guessing and credential brute force attacks',
 'ACCESS-001-SUB-06', 'Email Brute Force',
 'medium', 2, 'TA0001', 'Initial Access',
 'system', TRUE),

-- VPN Brute Force
('UNAUTHORIZED ACCESS', 'Attempts to gain unauthorized access to systems', 'LockClosedIcon',
 'ACCESS-001', 'Brute Force', 'Password guessing and credential brute force attacks',
 'ACCESS-001-SUB-07', 'VPN Brute Force',
 'high', 1, 'TA0001', 'Initial Access',
 'system', TRUE),

-- SMB Brute Force
('UNAUTHORIZED ACCESS', 'Attempts to gain unauthorized access to systems', 'LockClosedIcon',
 'ACCESS-001', 'Brute Force', 'Password guessing and credential brute force attacks',
 'ACCESS-001-SUB-08', 'SMB Brute Force',
 'high', 1, 'TA0001', 'Initial Access',
 'system', TRUE),

-- API Brute Force
('UNAUTHORIZED ACCESS', 'Attempts to gain unauthorized access to systems', 'LockClosedIcon',
 'ACCESS-001', 'Brute Force', 'Password guessing and credential brute force attacks',
 'ACCESS-001-SUB-09', 'API Brute Force',
 'high', 1, 'TA0001', 'Initial Access',
 'system', TRUE),

-- Container Brute Force
('UNAUTHORIZED ACCESS', 'Attempts to gain unauthorized access to systems', 'LockClosedIcon',
 'ACCESS-001', 'Brute Force', 'Password guessing and credential brute force attacks',
 'ACCESS-001-SUB-10', 'Container Brute Force',
 'high', 1, 'TA0001', 'Initial Access',
 'system', TRUE),

-- CMS Brute Force
('UNAUTHORIZED ACCESS', 'Attempts to gain unauthorized access to systems', 'LockClosedIcon',
 'ACCESS-001', 'Brute Force', 'Password guessing and credential brute force attacks',
 'ACCESS-001-SUB-11', 'CMS Brute Force',
 'medium', 2, 'TA0001', 'Initial Access',
 'system', TRUE),

-- Default Credentials
('UNAUTHORIZED ACCESS', 'Attempts to gain unauthorized access to systems', 'LockClosedIcon',
 'ACCESS-001', 'Brute Force', 'Password guessing and credential brute force attacks',
 'ACCESS-001-SUB-12', 'Default Credentials',
 'high', 1, 'TA0001', 'Initial Access',
 'system', TRUE);

-- ============================================================================
-- ACCESS-003: Web App Attack Subcategories
-- ============================================================================

INSERT INTO unified_threat_taxonomy (
    threat_domain, domain_description, domain_icon,
    category_id, category_name, category_description,
    subcategory_id, subcategory_name,
    severity, priority, mitre_tactic_id, mitre_tactic_name,
    created_by, is_active
) VALUES
-- SQL Injection
('UNAUTHORIZED ACCESS', 'Attempts to gain unauthorized access to systems', 'LockClosedIcon',
 'ACCESS-003', 'Web App Attack', 'Web application security vulnerabilities and attacks',
 'ACCESS-003-SUB-01', 'SQL Injection',
 'critical', 1, 'TA0001', 'Initial Access',
 'system', TRUE),

-- XSS Attack
('UNAUTHORIZED ACCESS', 'Attempts to gain unauthorized access to systems', 'LockClosedIcon',
 'ACCESS-003', 'Web App Attack', 'Web application security vulnerabilities and attacks',
 'ACCESS-003-SUB-02', 'XSS Attack',
 'high', 1, 'TA0001', 'Initial Access',
 'system', TRUE),

-- Directory Traversal
('UNAUTHORIZED ACCESS', 'Attempts to gain unauthorized access to systems', 'LockClosedIcon',
 'ACCESS-003', 'Web App Attack', 'Web application security vulnerabilities and attacks',
 'ACCESS-003-SUB-03', 'Directory Traversal',
 'high', 1, 'TA0001', 'Initial Access',
 'system', TRUE),

-- HTTP Method Attack
('UNAUTHORIZED ACCESS', 'Attempts to gain unauthorized access to systems', 'LockClosedIcon',
 'ACCESS-003', 'Web App Attack', 'Web application security vulnerabilities and attacks',
 'ACCESS-003-SUB-04', 'HTTP Method Attack',
 'medium', 2, 'TA0001', 'Initial Access',
 'system', TRUE),

-- Generic Web Attack
('UNAUTHORIZED ACCESS', 'Attempts to gain unauthorized access to systems', 'LockClosedIcon',
 'ACCESS-003', 'Web App Attack', 'Web application security vulnerabilities and attacks',
 'ACCESS-003-SUB-05', 'Generic Web Attack',
 'high', 1, 'TA0001', 'Initial Access',
 'system', TRUE),

-- Malicious User Agent
('UNAUTHORIZED ACCESS', 'Attempts to gain unauthorized access to systems', 'LockClosedIcon',
 'ACCESS-003', 'Web App Attack', 'Web application security vulnerabilities and attacks',
 'ACCESS-003-SUB-06', 'Malicious User Agent',
 'medium', 2, 'TA0001', 'Initial Access',
 'system', TRUE),

-- Path Traversal
('UNAUTHORIZED ACCESS', 'Attempts to gain unauthorized access to systems', 'LockClosedIcon',
 'ACCESS-003', 'Web App Attack', 'Web application security vulnerabilities and attacks',
 'ACCESS-003-SUB-07', 'Path Traversal',
 'high', 1, 'TA0001', 'Initial Access',
 'system', TRUE);

-- ============================================================================
-- POLICY-003: Suspicious Traffic Subcategories
-- ============================================================================

INSERT INTO unified_threat_taxonomy (
    threat_domain, domain_description, domain_icon,
    category_id, category_name, category_description,
    subcategory_id, subcategory_name,
    severity, priority, mitre_tactic_id,
    created_by, is_active
) VALUES
-- Generic Suspicious
('POLICY & REPUTATION', 'Policy violations and reputation-based threat intelligence', 'ClipboardDocumentListIcon',
 'POLICY-003', 'Suspicious Traffic', 'Potentially malicious or policy-violating network traffic',
 'POLICY-003-SUB-01', 'Generic Suspicious',
 'medium', 3, NULL,
 'system', TRUE),

-- Bad Traffic
('POLICY & REPUTATION', 'Policy violations and reputation-based threat intelligence', 'ClipboardDocumentListIcon',
 'POLICY-003', 'Suspicious Traffic', 'Potentially malicious or policy-violating network traffic',
 'POLICY-003-SUB-02', 'Bad Traffic',
 'medium', 3, NULL,
 'system', TRUE),

-- Not Suspicious (low priority)
('POLICY & REPUTATION', 'Policy violations and reputation-based threat intelligence', 'ClipboardDocumentListIcon',
 'POLICY-003', 'Suspicious Traffic', 'Potentially malicious or policy-violating network traffic',
 'POLICY-003-SUB-03', 'Not Suspicious',
 'low', 4, NULL,
 'system', TRUE);

-- ============================================================================
-- RECON-004: Vulnerability Scanning Subcategories
-- ============================================================================

INSERT INTO unified_threat_taxonomy (
    threat_domain, domain_description, domain_icon,
    category_id, category_name, category_description,
    subcategory_id, subcategory_name,
    severity, priority, mitre_tactic_id, mitre_tactic_name,
    created_by, is_active
) VALUES
-- Generic Scan
('RECONNAISSANCE', 'Information gathering and network reconnaissance activities', 'MagnifyingGlassIcon',
 'RECON-004', 'Vulnerability Scanning', 'Automated vulnerability scanning and detection activities',
 'RECON-004-SUB-01', 'Generic Scan',
 'medium', 2, 'TA0043', 'Reconnaissance',
 'system', TRUE),

-- Web Vulnerability Scan
('RECONNAISSANCE', 'Information gathering and network reconnaissance activities', 'MagnifyingGlassIcon',
 'RECON-004', 'Vulnerability Scanning', 'Automated vulnerability scanning and detection activities',
 'RECON-004-SUB-02', 'Web Vulnerability Scan',
 'medium', 2, 'TA0043', 'Reconnaissance',
 'system', TRUE),

-- Automated Scanner
('RECONNAISSANCE', 'Information gathering and network reconnaissance activities', 'MagnifyingGlassIcon',
 'RECON-004', 'Vulnerability Scanning', 'Automated vulnerability scanning and detection activities',
 'RECON-004-SUB-03', 'Automated Scanner',
 'medium', 2, 'TA0043', 'Reconnaissance',
 'system', TRUE);

-- ============================================================================
-- IMPACT-001: Data Exfiltration Subcategories
-- ============================================================================

INSERT INTO unified_threat_taxonomy (
    threat_domain, domain_description, domain_icon,
    category_id, category_name, category_description,
    subcategory_id, subcategory_name,
    severity, priority, mitre_tactic_id, mitre_tactic_name,
    created_by, is_active
) VALUES
-- Information Leak
('EXFILTRATION & IMPACT', 'Data theft and system impact activities', 'ArrowDownTrayIcon',
 'IMPACT-001', 'Data Exfiltration', 'Unauthorized data theft and information leakage',
 'IMPACT-001-SUB-01', 'Information Leak',
 'high', 1, 'TA0010', 'Exfiltration',
 'system', TRUE),

-- Data Theft
('EXFILTRATION & IMPACT', 'Data theft and system impact activities', 'ArrowDownTrayIcon',
 'IMPACT-001', 'Data Exfiltration', 'Unauthorized data theft and information leakage',
 'IMPACT-001-SUB-02', 'Data Theft',
 'critical', 1, 'TA0010', 'Exfiltration',
 'system', TRUE),

-- File Exfiltration
('EXFILTRATION & IMPACT', 'Data theft and system impact activities', 'ArrowDownTrayIcon',
 'IMPACT-001', 'Data Exfiltration', 'Unauthorized data theft and information leakage',
 'IMPACT-001-SUB-03', 'File Exfiltration',
 'critical', 1, 'TA0010', 'Exfiltration',
 'system', TRUE);
```

---

## PHASE 3: MAPPING TABLE UPDATES

### 3.1 Map Suricata Classtypes to Subcategories

**File:** `migrations/046_map_suricata_subcategories.sql`

```sql
-- ============================================================================
-- Migration 046: Map Suricata Classtypes to Subcategories
-- ============================================================================

-- ACCESS-001: Brute Force Subcategories
UPDATE suricata_taxonomy_mapping
SET subcategory_id = 'ACCESS-001-SUB-12', subcategory_name = 'Default Credentials'
WHERE suricata_classtype = 'default-login-attempt' AND is_active = TRUE;

UPDATE suricata_taxonomy_mapping
SET subcategory_id = 'ACCESS-001-SUB-03', subcategory_name = 'HTTP Brute Force'
WHERE suricata_classtype = 'suspicious-login' AND is_active = TRUE;

-- ACCESS-003: Web App Attack Subcategories
UPDATE suricata_taxonomy_mapping
SET subcategory_id = 'ACCESS-003-SUB-01', subcategory_name = 'SQL Injection'
WHERE suricata_classtype = 'sql-injection' AND is_active = TRUE;

UPDATE suricata_taxonomy_mapping
SET subcategory_id = 'ACCESS-003-SUB-02', subcategory_name = 'XSS Attack'
WHERE suricata_classtype = 'xss' AND is_active = TRUE;

UPDATE suricata_taxonomy_mapping
SET subcategory_id = 'ACCESS-003-SUB-03', subcategory_name = 'Directory Traversal'
WHERE suricata_classtype = 'directory-traversal' AND is_active = TRUE;

UPDATE suricata_taxonomy_mapping
SET subcategory_id = 'ACCESS-003-SUB-04', subcategory_name = 'HTTP Method Attack'
WHERE suricata_classtype = 'http-method' AND is_active = TRUE;

UPDATE suricata_taxonomy_mapping
SET subcategory_id = 'ACCESS-003-SUB-05', subcategory_name = 'Generic Web Attack'
WHERE suricata_classtype IN ('web-application-attack', 'web-application-activity', 'et-attack')
AND is_active = TRUE;

-- POLICY-003: Suspicious Traffic Subcategories
UPDATE suricata_taxonomy_mapping
SET subcategory_id = 'POLICY-003-SUB-01', subcategory_name = 'Generic Suspicious'
WHERE suricata_classtype IN ('Misc Attack', 'misc-activity') AND is_active = TRUE;

UPDATE suricata_taxonomy_mapping
SET subcategory_id = 'POLICY-003-SUB-02', subcategory_name = 'Bad Traffic'
WHERE suricata_classtype = 'Potentially Bad Traffic' AND is_active = TRUE;

UPDATE suricata_taxonomy_mapping
SET subcategory_id = 'POLICY-003-SUB-03', subcategory_name = 'Not Suspicious'
WHERE suricata_classtype = 'Not Suspicious Traffic' AND is_active = TRUE;

-- RECON-004: Vulnerability Scanning Subcategories
UPDATE suricata_taxonomy_mapping
SET subcategory_id = 'RECON-004-SUB-01', subcategory_name = 'Generic Scan'
WHERE suricata_classtype IN ('bad-unknown', 'misc-activity') AND category_id = 'RECON-004' AND is_active = TRUE;

-- IMPACT-001: Data Exfiltration Subcategories
UPDATE suricata_taxonomy_mapping
SET subcategory_id = 'IMPACT-001-SUB-01', subcategory_name = 'Information Leak'
WHERE suricata_classtype IN ('information-leak', 'Attempted Information Leak') AND is_active = TRUE;

UPDATE suricata_taxonomy_mapping
SET subcategory_id = 'IMPACT-001-SUB-02', subcategory_name = 'Data Theft'
WHERE suricata_classtype = 'data-loss' AND is_active = TRUE;
```

### 3.2 Map CrowdSec Scenarios to Subcategories

**File:** `migrations/047_map_crowdsec_subcategories.sql`

```sql
-- ============================================================================
-- Migration 047: Map CrowdSec Scenarios to Subcategories
-- ============================================================================

-- ACCESS-001: Brute Force Subcategories - SSH
UPDATE crowdsec_taxonomy_mapping
SET subcategory_id = 'ACCESS-001-SUB-01', subcategory_name = 'SSH Brute Force'
WHERE crowdsec_scenario IN ('crowdsecurity/ssh-bf', 'crowdsecurity/ssh-slow-bf') AND is_active = TRUE;

-- ACCESS-001: Brute Force Subcategories - RDP
UPDATE crowdsec_taxonomy_mapping
SET subcategory_id = 'ACCESS-001-SUB-02', subcategory_name = 'RDP Brute Force'
WHERE crowdsec_scenario = 'crowdsecurity/rdp-bf' AND is_active = TRUE;

-- ACCESS-001: Brute Force Subcategories - HTTP
UPDATE crowdsec_taxonomy_mapping
SET subcategory_id = 'ACCESS-001-SUB-03', subcategory_name = 'HTTP Brute Force'
WHERE crowdsec_scenario = 'crowdsecurity/http-bf' AND is_active = TRUE;

-- ACCESS-001: Brute Force Subcategories - FTP
UPDATE crowdsec_taxonomy_mapping
SET subcategory_id = 'ACCESS-001-SUB-04', subcategory_name = 'FTP Brute Force'
WHERE crowdsec_scenario = 'crowdsecurity/ftp-bf' AND is_active = TRUE;

-- ACCESS-001: Brute Force Subcategories - Database
UPDATE crowdsec_taxonomy_mapping
SET subcategory_id = 'ACCESS-001-SUB-05', subcategory_name = 'Database Brute Force'
WHERE crowdsec_scenario IN ('crowdsecurity/mysql-bf', 'crowdsecurity/postgres-bf', 'crowdsecurity/mongodb-bf')
AND is_active = TRUE;

-- ACCESS-001: Brute Force Subcategories - Email
UPDATE crowdsec_taxonomy_mapping
SET subcategory_id = 'ACCESS-001-SUB-06', subcategory_name = 'Email Brute Force'
WHERE crowdsec_scenario = 'crowdsecurity/smtp-bf' AND is_active = TRUE;

-- ACCESS-001: Brute Force Subcategories - VPN
UPDATE crowdsec_taxonomy_mapping
SET subcategory_id = 'ACCESS-001-SUB-07', subcategory_name = 'VPN Brute Force'
WHERE crowdsec_scenario IN ('crowdsecurity/vpn-bf', 'crowdsecurity/ipsec-bf') AND is_active = TRUE;

-- ACCESS-001: Brute Force Subcategories - SMB
UPDATE crowdsec_taxonomy_mapping
SET subcategory_id = 'ACCESS-001-SUB-08', subcategory_name = 'SMB Brute Force'
WHERE crowdsec_scenario = 'crowdsecurity/smb-bf' AND is_active = TRUE;

-- ACCESS-001: Brute Force Subcategories - API
UPDATE crowdsec_taxonomy_mapping
SET subcategory_id = 'ACCESS-001-SUB-09', subcategory_name = 'API Brute Force'
WHERE crowdsec_scenario = 'crowdsecurity/http-api-bruteforce' AND is_active = TRUE;

-- ACCESS-001: Brute Force Subcategories - Container
UPDATE crowdsec_taxonomy_mapping
SET subcategory_id = 'ACCESS-001-SUB-10', subcategory_name = 'Container Brute Force'
WHERE crowdsec_scenario IN ('crowdsecurity/docker-bf', 'crowdsecurity/kubernetes-bf') AND is_active = TRUE;

-- ACCESS-001: Brute Force Subcategories - CMS
UPDATE crowdsec_taxonomy_mapping
SET subcategory_id = 'ACCESS-001-SUB-11', subcategory_name = 'CMS Brute Force'
WHERE crowdsec_scenario IN (
    'crowdsecurity/http-bf-wordpress',
    'crowdsecurity/drupal-bf',
    'crowdsecurity/joomla-bf',
    'crowdsecurity/magento-bf'
) AND is_active = TRUE;

-- ACCESS-003: Web App Attack Subcategories
UPDATE crowdsec_taxonomy_mapping
SET subcategory_id = 'ACCESS-003-SUB-06', subcategory_name = 'Malicious User Agent'
WHERE crowdsec_scenario = 'crowdsecurity/http-bad-user-agent' AND is_active = TRUE;

UPDATE crowdsec_taxonomy_mapping
SET subcategory_id = 'ACCESS-003-SUB-07', subcategory_name = 'Path Traversal'
WHERE crowdsec_scenario = 'crowdsecurity/http-path-traversal-probing' AND is_active = TRUE;

-- RECON-004: Vulnerability Scanning Subcategories
UPDATE crowdsec_taxonomy_mapping
SET subcategory_id = 'RECON-004-SUB-02', subcategory_name = 'Web Vulnerability Scan'
WHERE crowdsec_scenario IN ('crowdsecurity/http-crawl-non_statics', 'crowdsecurity/http-probing')
AND is_active = TRUE;

UPDATE crowdsec_taxonomy_mapping
SET subcategory_id = 'RECON-004-SUB-03', subcategory_name = 'Automated Scanner'
WHERE crowdsec_scenario = 'crowdsecurity/http-sensitive-files' AND is_active = TRUE;
```

---

## PHASE 4: BACKEND INTEGRATION

### 4.1 Update Repository GetAlerts Query

**File:** `cmd/gateway/suricata_repository.go`

**Modify GetAlerts() SELECT query:**

```go
// BEFORE (existing fields)
queryBuilder.WriteString(`
    SELECT id, alert_id, ..., created_at,
           threat_domain, threat_category_id, threat_category_name, threat_severity,
           threat_priority, mitre_tactic_id, classification_confidence, classified_at
    FROM suricata_alerts WHERE agent_id = $1`)

// AFTER (add subcategory fields)
queryBuilder.WriteString(`
    SELECT id, alert_id, ..., created_at,
           threat_domain, threat_category_id, threat_category_name, threat_severity,
           threat_priority, mitre_tactic_id, classification_confidence, classified_at,
           threat_subcategory_id, threat_subcategory_name
    FROM suricata_alerts WHERE agent_id = $1`)
```

### 4.2 Update Repository RecordAlert Logic

**File:** `cmd/gateway/suricata_repository.go`

**Modify RecordAlert() to classify subcategory:**

```go
// AFTER classifying category, add subcategory classification
if alert.Category != "" {
    taxonomyRepo := NewTaxonomyRepository(r.getDB)
    mapping, err := taxonomyRepo.ClassifySuricataAlert(ctx, alert.Category)
    if err == nil && mapping != nil {
        threatDomain = sql.NullString{String: mapping.ThreatDomain, Valid: true}
        threatCategoryID = sql.NullString{String: mapping.CategoryID, Valid: true}
        threatCategoryName = sql.NullString{String: mapping.CategoryName, Valid: true}
        // ... existing fields ...

        // NEW: Add subcategory if available
        if mapping.SubcategoryID != "" {
            threatSubcategoryID = sql.NullString{String: mapping.SubcategoryID, Valid: true}
            threatSubcategoryName = sql.NullString{String: mapping.SubcategoryName, Valid: true}
        }
    }
}

// Update INSERT query to include subcategory fields
query := `INSERT INTO suricata_alerts (
    ..., threat_domain, threat_category_id, threat_category_name, ...,
    threat_subcategory_id, threat_subcategory_name
) VALUES (...)`
```

### 4.3 Extend TaxonomyRepository

**File:** `cmd/gateway/taxonomy_repository.go`

**Add subcategory fields to TaxonomyMapping struct:**

```go
type TaxonomyMapping struct {
    ThreatDomain     string
    CategoryID       string
    CategoryName     string
    Severity         string
    Priority         int
    MitreTacticID    string
    ConfidenceScore  float64
    MappingSource    string
    // NEW: Subcategory fields
    SubcategoryID    string
    SubcategoryName  string
}
```

**Update ClassifySuricataAlert query:**

```go
func (r *TaxonomyRepository) ClassifySuricataAlert(ctx context.Context, classtype string) (*TaxonomyMapping, error) {
    query := `
        SELECT t.threat_domain, t.category_id, t.category_name, t.severity, t.priority,
               COALESCE(t.mitre_tactic_id, ''), m.confidence_score,
               COALESCE(m.subcategory_id, ''), COALESCE(m.subcategory_name, '')
        FROM suricata_taxonomy_mapping m
        JOIN unified_threat_taxonomy t ON m.category_id = t.category_id
        WHERE m.suricata_classtype = $1 AND m.is_active = TRUE
        LIMIT 1`

    mapping := &TaxonomyMapping{MappingSource: "suricata"}
    err := r.getDB().QueryRowContext(ctx, query, classtype).Scan(
        &mapping.ThreatDomain,
        &mapping.CategoryID,
        &mapping.CategoryName,
        &mapping.Severity,
        &mapping.Priority,
        &mapping.MitreTacticID,
        &mapping.ConfidenceScore,
        &mapping.SubcategoryID,    // NEW
        &mapping.SubcategoryName,  // NEW
    )

    return mapping, err
}
```

### 4.4 Update API Response Types

**File:** `cmd/gateway/suricata_api_types.go`

**Add subcategory fields to SuricataAlertData:**

```go
type SuricataAlertData struct {
    // ... existing fields ...

    // Unified Threat Taxonomy Fields
    ThreatDomain             *string    `json:"threat_domain,omitempty"`
    ThreatCategoryID         *string    `json:"threat_category_id,omitempty"`
    ThreatCategoryName       *string    `json:"threat_category_name,omitempty"`
    ThreatSeverity           *string    `json:"threat_severity,omitempty"`
    ThreatPriority           *int       `json:"threat_priority,omitempty"`
    MitreTacticID            *string    `json:"mitre_tactic_id,omitempty"`
    ClassificationConfidence *float64   `json:"classification_confidence,omitempty"`
    ClassifiedAt             *time.Time `json:"classified_at,omitempty"`

    // NEW: Subcategory fields
    ThreatSubcategoryID      *string    `json:"threat_subcategory_id,omitempty"`
    ThreatSubcategoryName    *string    `json:"threat_subcategory_name,omitempty"`
}
```

**File:** `cmd/gateway/suricata_api_query_handlers.go`

**Add subcategory fields to API response mapping:**

```go
alertData = append(alertData, SuricataAlertData{
    // ... existing fields ...
    ThreatDomain:             alert.ThreatDomain,
    ThreatCategoryID:         alert.ThreatCategoryID,
    ThreatCategoryName:       alert.ThreatCategoryName,
    // ... existing taxonomy fields ...

    // NEW: Subcategory fields
    ThreatSubcategoryID:      alert.ThreatSubcategoryID,
    ThreatSubcategoryName:    alert.ThreatSubcategoryName,
})
```

### 4.5 Update SuricataAlert Struct

**File:** `cmd/gateway/suricata_models.go`

```go
type SuricataAlert struct {
    // ... existing fields ...

    // Unified Threat Taxonomy Fields
    ThreatDomain             *string    `db:"threat_domain" json:"threat_domain,omitempty"`
    ThreatCategoryID         *string    `db:"threat_category_id" json:"threat_category_id,omitempty"`
    ThreatCategoryName       *string    `db:"threat_category_name" json:"threat_category_name,omitempty"`
    ThreatSeverity           *string    `db:"threat_severity" json:"threat_severity,omitempty"`
    ThreatPriority           *int       `db:"threat_priority" json:"threat_priority,omitempty"`
    MitreTacticID            *string    `db:"mitre_tactic_id" json:"mitre_tactic_id,omitempty"`
    ClassificationConfidence *float64   `db:"classification_confidence" json:"classification_confidence,omitempty"`
    ClassifiedAt             *time.Time `db:"classified_at" json:"classified_at,omitempty"`

    // NEW: Subcategory fields
    ThreatSubcategoryID      *string    `db:"threat_subcategory_id" json:"threat_subcategory_id,omitempty"`
    ThreatSubcategoryName    *string    `db:"threat_subcategory_name" json:"threat_subcategory_name,omitempty"`
}
```

---

## PHASE 5: FRONTEND INTEGRATION

### 5.1 Update ThreatCategoryBadge Component

**File:** `frontend/src/components/security/ThreatCategoryBadge.vue`

**Add subcategoryName prop:**

```vue
<template>
  <span
    v-if="displayName"
    :class="badgeClasses"
    class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded text-xs font-medium"
    :title="tooltipText"
  >
    <component v-if="showIcon && domainIconComponent" :is="domainIconComponent" class="h-3 w-3" />
    <span>{{ displayName }}</span>
  </span>
</template>

<script setup>
import { computed } from 'vue'
import {
  MagnifyingGlassIcon,
  LockClosedIcon,
  BoltIcon,
  LinkIcon,
  ArrowDownTrayIcon,
  ClipboardDocumentListIcon,
  ShieldExclamationIcon
} from '@heroicons/vue/24/outline'

const props = defineProps({
  domain: { type: String, default: null },
  categoryId: { type: String, default: null },
  categoryName: { type: String, required: true },
  subcategoryName: { type: String, default: null },  // NEW
  severity: { type: String, default: null },
  showIcon: { type: Boolean, default: true }
})

// Display subcategory if available, else category
const displayName = computed(() => {
  return props.subcategoryName || props.categoryName
})

const tooltipText = computed(() => {
  const parts = []
  if (props.domain) parts.push(`Domain: ${props.domain}`)
  if (props.categoryId) parts.push(`Category: ${props.categoryName}`)
  if (props.subcategoryName) parts.push(`Subcategory: ${props.subcategoryName}`)
  if (props.severity) parts.push(`Severity: ${props.severity}`)
  return parts.join(' | ')
})

// ... rest of component unchanged
</script>
```

### 5.2 Update SuricataAlertCard Component

**File:** `frontend/src/components/security/SuricataAlertCard.vue`

**Pass subcategory to badge:**

```vue
<ThreatCategoryBadge
  v-if="alert.threat_category_name"
  :domain="alert.threat_domain"
  :category-id="alert.threat_category_id"
  :category-name="alert.threat_category_name"
  :subcategory-name="alert.threat_subcategory_name"
  :severity="alert.threat_severity"
/>
```

### 5.3 Update SuricataAlertDetailModal Component

**File:** `frontend/src/components/security/SuricataAlertDetailModal.vue`

**Update Threat Category display in Alert Information:**

```vue
<div v-if="alert.threat_category_name" class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
  <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">Threat Category</label>
  <ThreatCategoryBadge
    :domain="alert.threat_domain"
    :category-id="alert.threat_category_id"
    :category-name="alert.threat_category_name"
    :subcategory-name="alert.threat_subcategory_name"
    :severity="alert.threat_severity"
  />
</div>
```

**Add Subcategory field in Threat Classification section (optional):**

```vue
<div v-if="alert.threat_subcategory_name" class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
  <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">Subcategory</label>
  <p class="text-sm font-medium text-gray-900 dark:text-white">{{ alert.threat_subcategory_name }}</p>
</div>
```

---

## PHASE 6: DATA BACKFILL

### 6.1 Backfill Existing Alerts

**File:** `scripts/backfill_alert_subcategories.sql`

```sql
-- ============================================================================
-- Backfill Existing Alerts with Subcategory Classification
-- ============================================================================

-- Update suricata_alerts with subcategory from mappings
UPDATE suricata_alerts sa
SET
    threat_subcategory_id = m.subcategory_id,
    threat_subcategory_name = m.subcategory_name
FROM suricata_taxonomy_mapping m
WHERE sa.category = m.suricata_classtype
  AND m.is_active = TRUE
  AND m.subcategory_id IS NOT NULL
  AND sa.threat_subcategory_id IS NULL;

-- Verify backfill
SELECT
    COUNT(*) as total_alerts,
    COUNT(threat_category_name) as category_classified,
    COUNT(threat_subcategory_name) as subcategory_classified,
    ROUND(COUNT(threat_subcategory_name) * 100.0 / NULLIF(COUNT(threat_category_name), 0), 2) as subcategory_coverage_pct
FROM suricata_alerts;
```

### 6.2 Backfill CrowdSec Decisions

**File:** `scripts/backfill_crowdsec_subcategories.sql`

```sql
-- Update crowdsec_decisions with subcategory from mappings
UPDATE crowdsec_decisions cd
SET
    threat_subcategory_id = m.subcategory_id,
    threat_subcategory_name = m.subcategory_name
FROM crowdsec_taxonomy_mapping m
WHERE cd.scenario = m.crowdsec_scenario
  AND m.is_active = TRUE
  AND m.subcategory_id IS NOT NULL
  AND cd.threat_subcategory_id IS NULL;

-- Verify backfill
SELECT
    COUNT(*) as total_decisions,
    COUNT(threat_category_name) as category_classified,
    COUNT(threat_subcategory_name) as subcategory_classified,
    ROUND(COUNT(threat_subcategory_name) * 100.0 / NULLIF(COUNT(threat_category_name), 0), 2) as subcategory_coverage_pct
FROM crowdsec_decisions;
```

---

## PHASE 7: TESTING & VERIFICATION

### 7.1 Database Verification

```sql
-- Verify subcategory taxonomy structure
SELECT
    threat_domain,
    category_id,
    category_name,
    subcategory_id,
    subcategory_name,
    severity
FROM unified_threat_taxonomy
WHERE subcategory_id IS NOT NULL
ORDER BY threat_domain, category_id, subcategory_id;

-- Verify mapping coverage
SELECT
    'Suricata' as source,
    COUNT(*) as total_mappings,
    COUNT(subcategory_id) as with_subcategory,
    ROUND(COUNT(subcategory_id) * 100.0 / COUNT(*), 2) as coverage_pct
FROM suricata_taxonomy_mapping
WHERE is_active = TRUE
UNION ALL
SELECT
    'CrowdSec' as source,
    COUNT(*) as total_mappings,
    COUNT(subcategory_id) as with_subcategory,
    ROUND(COUNT(subcategory_id) * 100.0 / COUNT(*), 2) as coverage_pct
FROM crowdsec_taxonomy_mapping
WHERE is_active = TRUE;

-- Verify alert classification
SELECT
    threat_domain,
    threat_category_name,
    threat_subcategory_name,
    COUNT(*) as alert_count
FROM suricata_alerts
WHERE threat_subcategory_name IS NOT NULL
GROUP BY threat_domain, threat_category_name, threat_subcategory_name
ORDER BY alert_count DESC
LIMIT 20;
```

### 7.2 API Verification

```bash
# Test Suricata alerts API includes subcategories
curl -H "Authorization: Bearer YOUR_TOKEN" \
  "http://localhost:8090/api/v1/admin/suricata/alerts?agent_id=agent-privycs-dev&limit=1" \
  | jq '.alerts[0] | {
      category: .threat_category_name,
      subcategory: .threat_subcategory_name,
      severity: .threat_severity
    }'

# Expected output:
# {
#   "category": "Brute Force",
#   "subcategory": "SSH Brute Force",
#   "severity": "high"
# }
```

### 7.3 Frontend Verification

1. Open `https://app.privycs.com/security`
2. Tab "Intrusion"
3. **Expected:** Alert badges show subcategory names (e.g., "SSH Brute Force" instead of just "Brute Force")
4. Click on alert → Detail Modal
5. **Expected:** Tooltip shows Category + Subcategory
6. **Expected:** Threat Classification section shows subcategory field (optional)

---

## ROLLBACK PLAN

### Complete Rollback

```sql
-- Remove subcategory fields from alerts
ALTER TABLE suricata_alerts
DROP COLUMN IF EXISTS threat_subcategory_id,
DROP COLUMN IF EXISTS threat_subcategory_name;

ALTER TABLE crowdsec_decisions
DROP COLUMN IF EXISTS threat_subcategory_id,
DROP COLUMN IF EXISTS threat_subcategory_name;

-- Remove subcategory fields from mappings
ALTER TABLE suricata_taxonomy_mapping
DROP COLUMN IF EXISTS subcategory_id,
DROP COLUMN IF EXISTS subcategory_name;

ALTER TABLE crowdsec_taxonomy_mapping
DROP COLUMN IF EXISTS subcategory_id,
DROP COLUMN IF EXISTS subcategory_name;

ALTER TABLE blocklist_taxonomy_mapping
DROP COLUMN IF EXISTS subcategory_id,
DROP COLUMN IF EXISTS subcategory_name;

-- Delete subcategory taxonomy entries
DELETE FROM unified_threat_taxonomy
WHERE subcategory_id IS NOT NULL;
```

---

## IMPLEMENTATION CHECKLIST

### Database (Migrations 043-047)
- [ ] Run migration 043: Add subcategory to mapping tables
- [ ] Run migration 044: Add subcategory to alert tables
- [ ] Run migration 045: Seed high priority subcategories
- [ ] Run migration 046: Map Suricata classtypes to subcategories
- [ ] Run migration 047: Map CrowdSec scenarios to subcategories

### Backend (Go Code)
- [ ] Update `suricata_models.go`: Add subcategory fields to SuricataAlert struct
- [ ] Update `suricata_api_types.go`: Add subcategory fields to SuricataAlertData
- [ ] Update `taxonomy_repository.go`: Add subcategory to TaxonomyMapping struct
- [ ] Update `taxonomy_repository.go`: Extend ClassifySuricataAlert query
- [ ] Update `taxonomy_repository.go`: Extend ClassifyCrowdSecDecision query
- [ ] Update `suricata_repository.go`: Add subcategory to RecordAlert INSERT
- [ ] Update `suricata_repository.go`: Add subcategory to GetAlerts SELECT
- [ ] Update `suricata_api_query_handlers.go`: Map subcategory in API response
- [ ] Update `crowdsec_types.go`: Add subcategory to CrowdSecDecision struct
- [ ] Update `crowdsec_repository.go`: Add subcategory to CreateDecision
- [ ] Update `crowdsec_repository.go`: Add subcategory to GetActiveDecisions
- [ ] Compile gateway: `go build -o bin/gateway cmd/gateway/*.go`

### Frontend (Vue Components)
- [ ] Update `ThreatCategoryBadge.vue`: Add subcategoryName prop
- [ ] Update `ThreatCategoryBadge.vue`: Display subcategory if available
- [ ] Update `SuricataAlertCard.vue`: Pass subcategory to badge
- [ ] Update `SuricataAlertDetailModal.vue`: Pass subcategory to badge
- [ ] Deploy frontend: `./deploy-frontend.sh`

### Data Migration
- [ ] Run backfill script for Suricata alerts
- [ ] Run backfill script for CrowdSec decisions
- [ ] Verify subcategory coverage (target: 70%+)

### Testing
- [ ] Database verification queries
- [ ] API response verification
- [ ] Frontend display verification
- [ ] End-to-end classification test

### Deployment
- [ ] Stop system: `./privycs-stop.sh`
- [ ] Start system: `./privycs-start.sh`
- [ ] Verify gateway logs for errors
- [ ] Verify new alerts get subcategories

---

## SUCCESS CRITERIA

1. ✅ **Database:** 30+ subcategories seeded successfully
2. ✅ **Mappings:** 70%+ of Suricata/CrowdSec mappings have subcategories
3. ✅ **Alerts:** New alerts automatically classified with subcategories
4. ✅ **Backfill:** 70%+ of existing alerts have subcategories
5. ✅ **API:** Subcategory fields present in all alert responses
6. ✅ **Frontend:** Subcategories displayed in badges and modals
7. ✅ **Performance:** No degradation (P95 < 300ms maintained)
8. ✅ **Backwards Compatibility:** Alerts without subcategories still work

---

## ESTIMATED TIMELINE

**Total Time:** 12-15 hours (1.5-2 days)

- **Phase 1 (Database):** 1-2 hours
- **Phase 2 (Seed Data):** 2-3 hours
- **Phase 3 (Mappings):** 2-3 hours
- **Phase 4 (Backend):** 3-4 hours
- **Phase 5 (Frontend):** 2-3 hours
- **Phase 6 (Backfill):** 1-2 hours
- **Phase 7 (Testing):** 2-3 hours

**Recommended Approach:** Implement Phases 1-3 first (database foundation), test thoroughly, then proceed with Phases 4-7 (application integration).

---

## CONCLUSION

This implementation plan provides a **complete, production-ready roadmap** for adding subcategory support to the Unified Threat Taxonomy. The phased approach ensures:

1. **Zero Downtime:** Additive changes only
2. **Backwards Compatibility:** Existing functionality preserved
3. **High Coverage:** 70%+ subcategory classification
4. **Clean Architecture:** CLAUDE.md compliant
5. **Testable:** Comprehensive verification at each phase

All code follows existing patterns, maintains consistency, and extends (not replaces) current taxonomy implementation.
