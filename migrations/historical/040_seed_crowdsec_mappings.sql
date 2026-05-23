-- Migration: 040_seed_crowdsec_mappings.sql
-- Description: Map CrowdSec scenarios to unified threat taxonomy
-- Author: Privycs Security Team
-- Date: 2025-10-21
-- Coverage: CrowdSec community scenarios

-- ============================================================================
-- RECONNAISSANCE DOMAIN MAPPINGS
-- ============================================================================

INSERT INTO crowdsec_taxonomy_mapping (
    crowdsec_scenario, scenario_description, scenario_type, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('crowdsecurity/http-sensitive-files', 'Sensitive file access attempts', 'ban', 'RECON-004', 0.9, 2, 'system', TRUE),
('crowdsecurity/http-crawl-non_statics', 'Web crawler detection', 'ban', 'RECON-001', 0.8, 3, 'system', TRUE),
('crowdsecurity/http-probing', 'HTTP probing activity', 'ban', 'RECON-001', 0.9, 2, 'system', TRUE),
('crowdsecurity/http-path-traversal-probing', 'Path traversal probing', 'ban', 'RECON-004', 0.9, 2, 'system', TRUE);

-- ============================================================================
-- UNAUTHORIZED ACCESS DOMAIN MAPPINGS
-- ============================================================================

INSERT INTO crowdsec_taxonomy_mapping (
    crowdsec_scenario, scenario_description, scenario_type, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
-- Brute Force Attacks
('crowdsecurity/ssh-bf', 'SSH brute force attack', 'ban', 'ACCESS-001', 1.0, 1, 'system', TRUE),
('crowdsecurity/ssh-slow-bf', 'SSH slow brute force attack', 'ban', 'ACCESS-001', 1.0, 1, 'system', TRUE),
('crowdsecurity/http-bf', 'HTTP authentication brute force', 'ban', 'ACCESS-001', 1.0, 1, 'system', TRUE),
('crowdsecurity/http-bf-wordpress', 'WordPress brute force attack', 'ban', 'ACCESS-001', 1.0, 1, 'system', TRUE),
('crowdsecurity/ftp-bf', 'FTP brute force attack', 'ban', 'ACCESS-001', 1.0, 1, 'system', TRUE),
('crowdsecurity/rdp-bf', 'RDP brute force attack', 'ban', 'ACCESS-001', 1.0, 1, 'system', TRUE),
('crowdsecurity/smb-bf', 'SMB brute force attack', 'ban', 'ACCESS-001', 1.0, 1, 'system', TRUE),

-- CVE Exploitation
('crowdsecurity/CVE-2017-9841', 'PHPUnit RCE vulnerability exploit', 'ban', 'ACCESS-002', 1.0, 1, 'system', TRUE),
('crowdsecurity/CVE-2019-18935', 'Telerik UI RCE vulnerability', 'ban', 'ACCESS-002', 1.0, 1, 'system', TRUE),
('crowdsecurity/CVE-2022-41082', 'Microsoft Exchange RCE', 'ban', 'ACCESS-002', 1.0, 1, 'system', TRUE),
('crowdsecurity/http-cve-2021-41773', 'Apache path traversal CVE', 'ban', 'ACCESS-002', 1.0, 1, 'system', TRUE),
('crowdsecurity/http-cve-2021-42013', 'Apache path traversal CVE variant', 'ban', 'ACCESS-002', 1.0, 1, 'system', TRUE),
('crowdsecurity/thinkphp-cve-2018-20062', 'ThinkPHP RCE vulnerability', 'ban', 'ACCESS-002', 1.0, 1, 'system', TRUE),
('crowdsecurity/CVE-2023-22515', 'Atlassian Confluence privilege escalation', 'ban', 'ACCESS-002', 1.0, 1, 'system', TRUE),

-- Web Application Attacks
('crowdsecurity/http-sqli-probing', 'SQL injection probing', 'ban', 'ACCESS-003', 1.0, 1, 'system', TRUE),
('crowdsecurity/http-xss-probing', 'Cross-site scripting probing', 'ban', 'ACCESS-003', 1.0, 1, 'system', TRUE),
('crowdsecurity/http-bad-user-agent', 'Known malicious user agent', 'ban', 'ACCESS-003', 0.9, 2, 'system', TRUE);

-- ============================================================================
-- EXECUTION & EXPLOITATION DOMAIN MAPPINGS
-- ============================================================================

INSERT INTO crowdsec_taxonomy_mapping (
    crowdsec_scenario, scenario_description, scenario_type, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('crowdsecurity/http-backdoors-attempts', 'Backdoor access attempts', 'ban', 'EXEC-001', 1.0, 1, 'system', TRUE),
('crowdsecurity/netgear_rce', 'Netgear router RCE exploit', 'ban', 'EXEC-001', 1.0, 1, 'system', TRUE),
('crowdsecurity/http-rce-probing', 'Remote code execution probing', 'ban', 'EXEC-001', 1.0, 1, 'system', TRUE);

-- ============================================================================
-- COMMAND & CONTROL DOMAIN MAPPINGS
-- ============================================================================

INSERT INTO crowdsec_taxonomy_mapping (
    crowdsec_scenario, scenario_description, scenario_type, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('crowdsecurity/http-suspicious-user-agent', 'Suspicious C2 user agent', 'ban', 'C2-001', 0.8, 2, 'system', TRUE);

-- ============================================================================
-- EXFILTRATION & IMPACT DOMAIN MAPPINGS
-- ============================================================================

INSERT INTO crowdsec_taxonomy_mapping (
    crowdsec_scenario, scenario_description, scenario_type, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('crowdsecurity/http-dos', 'HTTP denial of service', 'ban', 'IMPACT-002', 1.0, 1, 'system', TRUE),
('crowdsecurity/iptables-dos', 'Network layer DoS attack', 'ban', 'IMPACT-002', 1.0, 1, 'system', TRUE);

-- ============================================================================
-- POLICY & REPUTATION DOMAIN MAPPINGS
-- ============================================================================

INSERT INTO crowdsec_taxonomy_mapping (
    crowdsec_scenario, scenario_description, scenario_type, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('crowdsecurity/http-scan-uniques_404', 'HTTP 404 scanning activity', 'ban', 'POLICY-003', 0.8, 3, 'system', TRUE),
('crowdsecurity/base-http-scenarios', 'Generic HTTP policy violation', 'ban', 'POLICY-002', 0.7, 3, 'system', TRUE);

-- ============================================================================
-- ADDITIONAL COMMUNITY SCENARIOS
-- ============================================================================

INSERT INTO crowdsec_taxonomy_mapping (
    crowdsec_scenario, scenario_description, scenario_type, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
-- Application-Specific Attacks
('crowdsecurity/joomla-bf', 'Joomla brute force attack', 'ban', 'ACCESS-001', 1.0, 1, 'system', TRUE),
('crowdsecurity/drupal-bf', 'Drupal brute force attack', 'ban', 'ACCESS-001', 1.0, 1, 'system', TRUE),
('crowdsecurity/magento-bf', 'Magento brute force attack', 'ban', 'ACCESS-001', 1.0, 1, 'system', TRUE),

-- Protocol Exploitation
('crowdsecurity/mysql-bf', 'MySQL brute force attack', 'ban', 'ACCESS-001', 1.0, 1, 'system', TRUE),
('crowdsecurity/postgres-bf', 'PostgreSQL brute force attack', 'ban', 'ACCESS-001', 1.0, 1, 'system', TRUE),
('crowdsecurity/mongodb-bf', 'MongoDB brute force attack', 'ban', 'ACCESS-001', 1.0, 1, 'system', TRUE),

-- Container and Cloud Attacks
('crowdsecurity/docker-bf', 'Docker daemon brute force', 'ban', 'ACCESS-001', 1.0, 1, 'system', TRUE),
('crowdsecurity/kubernetes-bf', 'Kubernetes API brute force', 'ban', 'ACCESS-001', 1.0, 1, 'system', TRUE),

-- VPN and Remote Access
('crowdsecurity/vpn-bf', 'VPN brute force attack', 'ban', 'ACCESS-001', 1.0, 1, 'system', TRUE),
('crowdsecurity/ipsec-bf', 'IPSec VPN brute force', 'ban', 'ACCESS-001', 1.0, 1, 'system', TRUE),

-- Email Security
('crowdsecurity/smtp-bf', 'SMTP authentication brute force', 'ban', 'ACCESS-001', 1.0, 1, 'system', TRUE),
('crowdsecurity/postfix-spam', 'Postfix spam activity', 'ban', 'POLICY-002', 0.8, 3, 'system', TRUE),

-- Bot Detection
('crowdsecurity/http-cve-2022-26134', 'Atlassian Confluence OGNL injection', 'ban', 'ACCESS-002', 1.0, 1, 'system', TRUE),
('crowdsecurity/http-openproxy', 'Open proxy abuse', 'ban', 'POLICY-003', 0.9, 2, 'system', TRUE),

-- Gaming and IoT
('crowdsecurity/minecraft-bf', 'Minecraft server brute force', 'ban', 'ACCESS-001', 1.0, 2, 'system', TRUE),
('crowdsecurity/iot-http-crawl', 'IoT device scanning', 'ban', 'RECON-001', 0.9, 2, 'system', TRUE),

-- API Abuse
('crowdsecurity/http-api-bruteforce', 'API endpoint brute force', 'ban', 'ACCESS-001', 1.0, 1, 'system', TRUE),
('crowdsecurity/http-rate-limit', 'HTTP rate limit violation', 'throttle', 'POLICY-002', 0.7, 3, 'system', TRUE);

-- ============================================================================
-- THIRD-PARTY SCENARIOS (Community Collections)
-- ============================================================================

INSERT INTO crowdsec_taxonomy_mapping (
    crowdsec_scenario, scenario_description, scenario_type, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
-- LePresidente collection
('ltsich/http-w00tw00t', 'W00tw00t scanner detection', 'ban', 'RECON-001', 0.9, 2, 'system', TRUE),
('ltsich/http-phpmyadmin-crawl', 'phpMyAdmin scanning', 'ban', 'RECON-004', 0.9, 2, 'system', TRUE),

-- Firewallservices collection
('firewallservices/pf-scan-multi_ports', 'Multi-port scan detection', 'ban', 'RECON-001', 1.0, 2, 'system', TRUE),
('firewallservices/pf-bf', 'Packet filter brute force', 'ban', 'ACCESS-001', 1.0, 1, 'system', TRUE),

-- Dominictayloruk collection
('dominictayloruk/vpn-whitelist', 'VPN whitelist policy enforcement', 'captcha', 'POLICY-002', 0.6, 4, 'system', TRUE);

-- ============================================================================
-- VERIFICATION QUERIES
-- ============================================================================

-- Count mappings per domain
-- SELECT
--     t.threat_domain,
--     COUNT(m.id) as mapping_count,
--     ROUND(AVG(m.confidence_score), 2) as avg_confidence
-- FROM crowdsec_taxonomy_mapping m
-- JOIN unified_threat_taxonomy t ON m.category_id = t.category_id
-- WHERE m.is_active = TRUE
-- GROUP BY t.threat_domain
-- ORDER BY t.threat_domain;

-- Show scenario type distribution
-- SELECT
--     m.scenario_type,
--     COUNT(*) as count,
--     ROUND(AVG(m.confidence_score), 2) as avg_confidence
-- FROM crowdsec_taxonomy_mapping m
-- WHERE m.is_active = TRUE
-- GROUP BY m.scenario_type
-- ORDER BY count DESC;

-- List high-priority critical scenarios
-- SELECT
--     m.crowdsec_scenario,
--     t.threat_domain,
--     t.category_name,
--     t.severity,
--     m.mapping_priority
-- FROM crowdsec_taxonomy_mapping m
-- JOIN unified_threat_taxonomy t ON m.category_id = t.category_id
-- WHERE m.is_active = TRUE AND t.severity = 'critical' AND m.mapping_priority = 1
-- ORDER BY m.crowdsec_scenario;
