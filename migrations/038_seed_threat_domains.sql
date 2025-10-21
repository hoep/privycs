-- Migration: 038_seed_threat_domains.sql
-- Description: Populate 6 threat domains and 24 unified categories
-- Author: Privycs Security Team
-- Date: 2025-10-21
-- Compliance: Based on MITRE ATT&CK framework

-- ============================================================================
-- DOMAIN 1: RECONNAISSANCE
-- ============================================================================

INSERT INTO unified_threat_taxonomy (
    threat_domain, domain_description, domain_icon,
    category_id, category_name, category_description,
    severity, priority,
    mitre_tactic_id, mitre_tactic_name,
    created_by, is_active
) VALUES
-- RECON-001: Network Scanning
(
    'RECONNAISSANCE',
    'Information gathering and network reconnaissance activities',
    '🔍',
    'RECON-001',
    'Network Scanning',
    'Port scanning, network mapping, service enumeration',
    'medium',
    2,
    'TA0043',
    'Reconnaissance',
    'system',
    TRUE
),
-- RECON-002: Host Discovery
(
    'RECONNAISSANCE',
    'Information gathering and network reconnaissance activities',
    '🔍',
    'RECON-002',
    'Host Discovery',
    'Ping sweeps, ARP scanning, host enumeration',
    'low',
    3,
    'TA0043',
    'Reconnaissance',
    'system',
    TRUE
),
-- RECON-003: Service Detection
(
    'RECONNAISSANCE',
    'Information gathering and network reconnaissance activities',
    '🔍',
    'RECON-003',
    'Service Detection',
    'Banner grabbing, version detection, OS fingerprinting',
    'medium',
    2,
    'TA0043',
    'Reconnaissance',
    'system',
    TRUE
),
-- RECON-004: Vulnerability Scanning
(
    'RECONNAISSANCE',
    'Information gathering and network reconnaissance activities',
    '🔍',
    'RECON-004',
    'Vulnerability Scanning',
    'Automated vulnerability scanners, security auditing tools',
    'medium',
    2,
    'TA0043',
    'Reconnaissance',
    'system',
    TRUE
);

-- ============================================================================
-- DOMAIN 2: UNAUTHORIZED ACCESS
-- ============================================================================

INSERT INTO unified_threat_taxonomy (
    threat_domain, domain_description, domain_icon,
    category_id, category_name, category_description,
    severity, priority,
    mitre_tactic_id, mitre_tactic_name,
    created_by, is_active
) VALUES
-- ACCESS-001: Brute Force
(
    'UNAUTHORIZED ACCESS',
    'Attempts to gain unauthorized access to systems',
    '🚪',
    'ACCESS-001',
    'Brute Force',
    'Password guessing, credential stuffing, brute force authentication attacks',
    'high',
    1,
    'TA0001',
    'Initial Access',
    'system',
    TRUE
),
-- ACCESS-002: Credential Attack
(
    'UNAUTHORIZED ACCESS',
    'Attempts to gain unauthorized access to systems',
    '🚪',
    'ACCESS-002',
    'Credential Attack',
    'Credential theft, password spraying, credential harvesting',
    'high',
    1,
    'TA0001',
    'Initial Access',
    'system',
    TRUE
),
-- ACCESS-003: Web App Attack
(
    'UNAUTHORIZED ACCESS',
    'Attempts to gain unauthorized access to systems',
    '🚪',
    'ACCESS-003',
    'Web App Attack',
    'SQL injection, XSS, CSRF, path traversal, web application exploits',
    'high',
    1,
    'TA0001',
    'Initial Access',
    'system',
    TRUE
),
-- ACCESS-004: Protocol Exploit
(
    'UNAUTHORIZED ACCESS',
    'Attempts to gain unauthorized access to systems',
    '🚪',
    'ACCESS-004',
    'Protocol Exploit',
    'Protocol vulnerabilities, SMB exploits, RDP attacks',
    'critical',
    1,
    'TA0001',
    'Initial Access',
    'system',
    TRUE
);

-- ============================================================================
-- DOMAIN 3: EXECUTION & EXPLOITATION
-- ============================================================================

INSERT INTO unified_threat_taxonomy (
    threat_domain, domain_description, domain_icon,
    category_id, category_name, category_description,
    severity, priority,
    mitre_tactic_id, mitre_tactic_name,
    created_by, is_active
) VALUES
-- EXEC-001: Code Execution
(
    'EXECUTION & EXPLOITATION',
    'Malicious code execution and exploitation attempts',
    '⚡',
    'EXEC-001',
    'Code Execution',
    'Remote code execution, arbitrary code execution, command injection',
    'critical',
    1,
    'TA0002',
    'Execution',
    'system',
    TRUE
),
-- EXEC-002: Exploit Attempt
(
    'EXECUTION & EXPLOITATION',
    'Malicious code execution and exploitation attempts',
    '⚡',
    'EXEC-002',
    'Exploit Attempt',
    'CVE exploitation, zero-day exploits, buffer overflow attacks',
    'critical',
    1,
    'TA0002',
    'Execution',
    'system',
    TRUE
),
-- EXEC-003: Shellcode Activity
(
    'EXECUTION & EXPLOITATION',
    'Malicious code execution and exploitation attempts',
    '⚡',
    'EXEC-003',
    'Shellcode Activity',
    'Shellcode execution, payload delivery, staged attacks',
    'critical',
    1,
    'TA0002',
    'Execution',
    'system',
    TRUE
),
-- EXEC-004: Privilege Escalation
(
    'EXECUTION & EXPLOITATION',
    'Malicious code execution and exploitation attempts',
    '⚡',
    'EXEC-004',
    'Privilege Escalation',
    'Privilege escalation attempts, root/admin access attempts',
    'critical',
    1,
    'TA0004',
    'Privilege Escalation',
    'system',
    TRUE
);

-- ============================================================================
-- DOMAIN 4: COMMAND & CONTROL
-- ============================================================================

INSERT INTO unified_threat_taxonomy (
    threat_domain, domain_description, domain_icon,
    category_id, category_name, category_description,
    severity, priority,
    mitre_tactic_id, mitre_tactic_name,
    created_by, is_active
) VALUES
-- C2-001: C2 Communication
(
    'COMMAND & CONTROL',
    'Command and control infrastructure and communication',
    '🔗',
    'C2-001',
    'C2 Communication',
    'Command and control server communication, beaconing, C2 callbacks',
    'critical',
    1,
    'TA0011',
    'Command and Control',
    'system',
    TRUE
),
-- C2-002: Trojan Activity
(
    'COMMAND & CONTROL',
    'Command and control infrastructure and communication',
    '🔗',
    'C2-002',
    'Trojan Activity',
    'Trojan horse activity, backdoor communication, remote access trojans',
    'critical',
    1,
    'TA0011',
    'Command and Control',
    'system',
    TRUE
),
-- C2-003: Domain C2
(
    'COMMAND & CONTROL',
    'Command and control infrastructure and communication',
    '🔗',
    'C2-003',
    'Domain C2',
    'C2 domain connections, known malicious domains, DGA domains',
    'critical',
    1,
    'TA0011',
    'Command and Control',
    'system',
    TRUE
),
-- C2-004: Persistence Mechanism
(
    'COMMAND & CONTROL',
    'Command and control infrastructure and communication',
    '🔗',
    'C2-004',
    'Persistence Mechanism',
    'Persistence techniques, startup hooks, scheduled tasks',
    'high',
    1,
    'TA0003',
    'Persistence',
    'system',
    TRUE
);

-- ============================================================================
-- DOMAIN 5: EXFILTRATION & IMPACT
-- ============================================================================

INSERT INTO unified_threat_taxonomy (
    threat_domain, domain_description, domain_icon,
    category_id, category_name, category_description,
    severity, priority,
    mitre_tactic_id, mitre_tactic_name,
    created_by, is_active
) VALUES
-- IMPACT-001: Data Exfiltration
(
    'EXFILTRATION & IMPACT',
    'Data theft and system impact activities',
    '💣',
    'IMPACT-001',
    'Data Exfiltration',
    'Data theft, unauthorized data transfer, sensitive data leakage',
    'critical',
    1,
    'TA0010',
    'Exfiltration',
    'system',
    TRUE
),
-- IMPACT-002: Denial of Service
(
    'EXFILTRATION & IMPACT',
    'Data theft and system impact activities',
    '💣',
    'IMPACT-002',
    'Denial of Service',
    'DoS attacks, DDoS attacks, resource exhaustion',
    'high',
    1,
    'TA0040',
    'Impact',
    'system',
    TRUE
),
-- IMPACT-003: Destructive Activity
(
    'EXFILTRATION & IMPACT',
    'Data theft and system impact activities',
    '💣',
    'IMPACT-003',
    'Destructive Activity',
    'Data destruction, disk wiping, system sabotage',
    'critical',
    1,
    'TA0040',
    'Impact',
    'system',
    TRUE
),
-- IMPACT-004: Ransomware
(
    'EXFILTRATION & IMPACT',
    'Data theft and system impact activities',
    '💣',
    'IMPACT-004',
    'Ransomware',
    'Ransomware activity, file encryption, ransom demands',
    'critical',
    1,
    'TA0040',
    'Impact',
    'system',
    TRUE
);

-- ============================================================================
-- DOMAIN 6: POLICY & REPUTATION
-- ============================================================================

INSERT INTO unified_threat_taxonomy (
    threat_domain, domain_description, domain_icon,
    category_id, category_name, category_description,
    severity, priority,
    mitre_tactic_id, mitre_tactic_name,
    created_by, is_active
) VALUES
-- POLICY-001: Known Malicious IP
(
    'POLICY & REPUTATION',
    'Policy violations and reputation-based threat intelligence',
    '📋',
    'POLICY-001',
    'Known Malicious IP',
    'Blocklisted IPs, known attackers, malicious infrastructure',
    'high',
    2,
    NULL,
    NULL,
    'system',
    TRUE
),
-- POLICY-002: Policy Violation
(
    'POLICY & REPUTATION',
    'Policy violations and reputation-based threat intelligence',
    '📋',
    'POLICY-002',
    'Policy Violation',
    'Security policy violations, compliance violations, access control violations',
    'medium',
    2,
    NULL,
    NULL,
    'system',
    TRUE
),
-- POLICY-003: Suspicious Traffic
(
    'POLICY & REPUTATION',
    'Policy violations and reputation-based threat intelligence',
    '📋',
    'POLICY-003',
    'Suspicious Traffic',
    'Anomalous traffic patterns, unusual protocols, suspicious connections',
    'medium',
    3,
    NULL,
    NULL,
    'system',
    TRUE
),
-- POLICY-004: Geo-blocked Region
(
    'POLICY & REPUTATION',
    'Policy violations and reputation-based threat intelligence',
    '📋',
    'POLICY-004',
    'Geo-blocked Region',
    'Traffic from blocked countries or regions, geofencing violations',
    'low',
    4,
    NULL,
    NULL,
    'system',
    TRUE
);

-- ============================================================================
-- VERIFICATION QUERIES
-- ============================================================================

-- Count domains and categories
-- SELECT
--     threat_domain,
--     COUNT(*) as category_count,
--     STRING_AGG(category_id, ', ' ORDER BY category_id) as categories
-- FROM unified_threat_taxonomy
-- WHERE is_active = TRUE
-- GROUP BY threat_domain
-- ORDER BY threat_domain;

-- Verify severity distribution
-- SELECT
--     severity,
--     COUNT(*) as count,
--     ROUND(COUNT(*) * 100.0 / (SELECT COUNT(*) FROM unified_threat_taxonomy WHERE is_active = TRUE), 2) as percentage
-- FROM unified_threat_taxonomy
-- WHERE is_active = TRUE
-- GROUP BY severity
-- ORDER BY
--     CASE severity
--         WHEN 'critical' THEN 1
--         WHEN 'high' THEN 2
--         WHEN 'medium' THEN 3
--         WHEN 'low' THEN 4
--     END;

-- Verify MITRE coverage
-- SELECT
--     mitre_tactic_id,
--     mitre_tactic_name,
--     COUNT(*) as category_count
-- FROM unified_threat_taxonomy
-- WHERE is_active = TRUE AND mitre_tactic_id IS NOT NULL
-- GROUP BY mitre_tactic_id, mitre_tactic_name
-- ORDER BY mitre_tactic_id;
