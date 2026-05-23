-- Migration: 039_seed_suricata_mappings.sql
-- Description: Map Suricata classtypes to unified threat taxonomy
-- Author: Privycs Security Team
-- Date: 2025-10-21
-- Coverage: 61,555+ Suricata IDS rules

-- ============================================================================
-- RECONNAISSANCE DOMAIN MAPPINGS
-- ============================================================================

INSERT INTO suricata_taxonomy_mapping (
    suricata_classtype, suricata_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('attempted-recon', 'Attempted reconnaissance activity', 'RECON-001', 1.0, 2, 'system', TRUE),
('successful-recon-limited', 'Successful limited reconnaissance', 'RECON-003', 1.0, 2, 'system', TRUE),
('successful-recon-largescale', 'Successful large-scale reconnaissance', 'RECON-004', 1.0, 2, 'system', TRUE),
('network-scan', 'Network scanning activity', 'RECON-001', 1.0, 3, 'system', TRUE),
('bad-unknown', 'Unknown potentially bad traffic', 'RECON-004', 0.7, 2, 'system', TRUE),
('rpc-portmap-decode', 'RPC portmap service enumeration', 'RECON-003', 0.9, 2, 'system', TRUE),
('suspicious-filename-detect', 'Suspicious filename detected', 'RECON-004', 0.8, 2, 'system', TRUE),
('string-detect', 'Suspicious string pattern detected', 'RECON-004', 0.7, 3, 'system', TRUE);

-- ============================================================================
-- UNAUTHORIZED ACCESS DOMAIN MAPPINGS
-- ============================================================================

INSERT INTO suricata_taxonomy_mapping (
    suricata_classtype, suricata_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('suspicious-login', 'Suspicious authentication attempt', 'ACCESS-001', 1.0, 2, 'system', TRUE),
('web-application-attack', 'Web application attack detected', 'ACCESS-003', 1.0, 1, 'system', TRUE),
('web-application-activity', 'Web application suspicious activity', 'ACCESS-003', 0.9, 2, 'system', TRUE),
('protocol-command-decode', 'Suspicious protocol command', 'ACCESS-004', 0.9, 3, 'system', TRUE),
('non-standard-protocol', 'Non-standard protocol usage', 'ACCESS-004', 0.8, 2, 'system', TRUE);

-- ============================================================================
-- EXECUTION & EXPLOITATION DOMAIN MAPPINGS
-- ============================================================================

INSERT INTO suricata_taxonomy_mapping (
    suricata_classtype, suricata_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('attempted-admin', 'Attempted administrator privilege gain', 'EXEC-004', 1.0, 1, 'system', TRUE),
('successful-admin', 'Successful administrator privilege gain', 'EXEC-004', 1.0, 1, 'system', TRUE),
('attempted-user', 'Attempted user privilege gain', 'EXEC-004', 1.0, 1, 'system', TRUE),
('successful-user', 'Successful user privilege gain', 'EXEC-004', 1.0, 1, 'system', TRUE),
('shellcode-detect', 'Shellcode execution detected', 'EXEC-003', 1.0, 1, 'system', TRUE),
('system-call-detect', 'Suspicious system call detected', 'EXEC-001', 1.0, 2, 'system', TRUE);

-- ============================================================================
-- COMMAND & CONTROL DOMAIN MAPPINGS
-- ============================================================================

INSERT INTO suricata_taxonomy_mapping (
    suricata_classtype, suricata_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('trojan-activity', 'Trojan horse activity detected', 'C2-002', 1.0, 1, 'system', TRUE),
('command-and-control', 'Command and control communication', 'C2-001', 1.0, 1, 'system', TRUE),
('domain-c2', 'Domain-based C2 communication', 'C2-003', 1.0, 1, 'system', TRUE);

-- ============================================================================
-- EXFILTRATION & IMPACT DOMAIN MAPPINGS
-- ============================================================================

INSERT INTO suricata_taxonomy_mapping (
    suricata_classtype, suricata_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('attempted-dos', 'Attempted denial of service', 'IMPACT-002', 1.0, 2, 'system', TRUE),
('successful-dos', 'Successful denial of service', 'IMPACT-002', 1.0, 2, 'system', TRUE),
('denial-of-service', 'Denial of service attack', 'IMPACT-002', 1.0, 2, 'system', TRUE);

-- ============================================================================
-- POLICY & REPUTATION DOMAIN MAPPINGS
-- ============================================================================

INSERT INTO suricata_taxonomy_mapping (
    suricata_classtype, suricata_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('misc-attack', 'Miscellaneous attack', 'POLICY-001', 0.8, 2, 'system', TRUE),
('misc-activity', 'Miscellaneous suspicious activity', 'POLICY-003', 0.7, 3, 'system', TRUE),
('not-suspicious', 'Not suspicious traffic (policy monitoring)', 'POLICY-002', 0.5, 3, 'system', TRUE),
('unknown', 'Unknown traffic pattern', 'POLICY-003', 0.6, 3, 'system', TRUE),
('unusual-client-port-connection', 'Unusual client port connection', 'POLICY-003', 0.7, 2, 'system', TRUE),
('tcp-connection', 'TCP connection monitoring', 'POLICY-002', 0.5, 4, 'system', TRUE);

-- ============================================================================
-- ADDITIONAL COMMON SURICATA CLASSTYPES
-- ============================================================================

INSERT INTO suricata_taxonomy_mapping (
    suricata_classtype, suricata_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
-- Network Policy
('policy-violation', 'Security policy violation', 'POLICY-002', 1.0, 2, 'system', TRUE),
('default-login-attempt', 'Default credential usage attempt', 'ACCESS-001', 1.0, 1, 'system', TRUE),

-- Exploitation
('exploit-kit', 'Exploit kit activity', 'EXEC-002', 1.0, 1, 'system', TRUE),
('exploit', 'Generic exploit attempt', 'EXEC-002', 1.0, 1, 'system', TRUE),

-- Malware
('malware', 'Malware detected', 'C2-002', 1.0, 1, 'system', TRUE),
('virus', 'Virus detected', 'C2-002', 1.0, 1, 'system', TRUE),
('worm', 'Worm activity detected', 'C2-002', 1.0, 1, 'system', TRUE),

-- Phishing and Social Engineering
('social-engineering', 'Social engineering attempt', 'ACCESS-002', 1.0, 2, 'system', TRUE),
('phishing', 'Phishing attempt detected', 'ACCESS-002', 1.0, 2, 'system', TRUE),

-- Data Exfiltration
('data-loss', 'Potential data loss/exfiltration', 'IMPACT-001', 1.0, 1, 'system', TRUE),
('information-leak', 'Information leakage detected', 'IMPACT-001', 0.9, 2, 'system', TRUE),

-- Crypto and Ransomware
('crypto-mining', 'Cryptocurrency mining activity', 'C2-004', 0.9, 2, 'system', TRUE),
('ransomware', 'Ransomware activity detected', 'IMPACT-004', 1.0, 1, 'system', TRUE),

-- SCADA/ICS Specific
('scada-attack', 'SCADA/ICS system attack', 'EXEC-001', 1.0, 1, 'system', TRUE),

-- DNS Related
('dns-query', 'Suspicious DNS query', 'POLICY-003', 0.6, 3, 'system', TRUE),
('dns-tunneling', 'DNS tunneling detected', 'C2-001', 1.0, 1, 'system', TRUE),

-- HTTP/Web Related
('http-method', 'Suspicious HTTP method', 'ACCESS-003', 0.8, 2, 'system', TRUE),
('sql-injection', 'SQL injection attempt', 'ACCESS-003', 1.0, 1, 'system', TRUE),
('xss', 'Cross-site scripting attempt', 'ACCESS-003', 1.0, 1, 'system', TRUE),
('directory-traversal', 'Directory traversal attempt', 'ACCESS-003', 1.0, 1, 'system', TRUE),

-- Protocol Abuse
('smtp-spam', 'SMTP spam activity', 'POLICY-002', 0.7, 3, 'system', TRUE),
('icmp-flood', 'ICMP flood attack', 'IMPACT-002', 1.0, 2, 'system', TRUE),
('syn-flood', 'SYN flood attack', 'IMPACT-002', 1.0, 2, 'system', TRUE),

-- Botnet Activity
('botnet', 'Botnet activity detected', 'C2-001', 1.0, 1, 'system', TRUE),
('bot-command', 'Bot command detected', 'C2-001', 1.0, 1, 'system', TRUE);

-- ============================================================================
-- ET (Emerging Threats) SPECIFIC CLASSTYPES
-- ============================================================================

INSERT INTO suricata_taxonomy_mapping (
    suricata_classtype, suricata_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
-- ET Scan Patterns
('et-scan', 'Emerging Threats scanning activity', 'RECON-001', 1.0, 2, 'system', TRUE),
('et-attack', 'Emerging Threats attack signature', 'ACCESS-003', 1.0, 1, 'system', TRUE),
('et-policy', 'Emerging Threats policy violation', 'POLICY-002', 0.8, 2, 'system', TRUE),
('et-info', 'Emerging Threats informational', 'POLICY-003', 0.5, 4, 'system', TRUE),

-- Compromise Indicators
('compromised-host', 'Compromised host detected', 'C2-004', 1.0, 1, 'system', TRUE),
('compromised-server', 'Compromised server detected', 'C2-004', 1.0, 1, 'system', TRUE);

-- ============================================================================
-- VERIFICATION QUERIES
-- ============================================================================

-- Count mappings per domain
-- SELECT
--     t.threat_domain,
--     COUNT(m.id) as mapping_count,
--     ROUND(AVG(m.confidence_score), 2) as avg_confidence
-- FROM suricata_taxonomy_mapping m
-- JOIN unified_threat_taxonomy t ON m.category_id = t.category_id
-- WHERE m.is_active = TRUE
-- GROUP BY t.threat_domain
-- ORDER BY t.threat_domain;

-- Show all mappings with taxonomy details
-- SELECT
--     m.suricata_classtype,
--     t.threat_domain,
--     t.category_name,
--     m.category_id,
--     t.severity,
--     m.mapping_priority,
--     m.confidence_score
-- FROM suricata_taxonomy_mapping m
-- JOIN unified_threat_taxonomy t ON m.category_id = t.category_id
-- WHERE m.is_active = TRUE
-- ORDER BY t.threat_domain, m.mapping_priority, m.suricata_classtype;

-- Find unmapped Suricata classtypes (requires actual Suricata alerts table)
-- SELECT DISTINCT classtype
-- FROM suricata_alerts
-- WHERE classtype NOT IN (
--     SELECT suricata_classtype FROM suricata_taxonomy_mapping WHERE is_active = TRUE
-- )
-- LIMIT 50;
