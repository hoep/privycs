-- Migration: 041_seed_blocklist_mappings.sql
-- Description: Map threat intelligence blocklists to unified threat taxonomy
-- Author: Privycs Security Team
-- Date: 2025-10-21
-- Coverage: Major threat intelligence providers

-- ============================================================================
-- SPAMHAUS BLOCKLISTS
-- ============================================================================

INSERT INTO blocklist_taxonomy_mapping (
    provider_name, blocklist_name, provider_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('Spamhaus', 'DROP', 'Spamhaus Don''t Route Or Peer - Known hijacked/leased netblocks', 'POLICY-001', 1.0, 2, 'system', TRUE),
('Spamhaus', 'EDROP', 'Spamhaus Extended DROP list', 'POLICY-001', 1.0, 2, 'system', TRUE),
('Spamhaus', 'ASN-DROP', 'Spamhaus ASN DROP list - Malicious ASNs', 'POLICY-001', 0.9, 2, 'system', TRUE),
('Spamhaus', 'SBL', 'Spamhaus Block List - Spam sources', 'POLICY-002', 0.8, 3, 'system', TRUE),
('Spamhaus', 'XBL', 'Spamhaus Exploits Block List - Compromised machines', 'C2-004', 0.9, 2, 'system', TRUE),
('Spamhaus', 'PBL', 'Spamhaus Policy Block List - Dynamic IPs', 'POLICY-003', 0.6, 4, 'system', TRUE);

-- ============================================================================
-- DSHIELD (SANS ISC) BLOCKLISTS
-- ============================================================================

INSERT INTO blocklist_taxonomy_mapping (
    provider_name, blocklist_name, provider_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('Dshield', 'Top Attackers', 'SANS ISC Top Attacking IPs', 'POLICY-001', 0.9, 2, 'system', TRUE),
('Dshield', 'Block List', 'SANS ISC recommended block list', 'POLICY-001', 0.9, 2, 'system', TRUE);

-- ============================================================================
-- ABUSEIPDB
-- ============================================================================

INSERT INTO blocklist_taxonomy_mapping (
    provider_name, blocklist_name, provider_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('AbuseIPDB', 'High Confidence', 'AbuseIPDB high confidence malicious IPs (100% confidence)', 'POLICY-001', 1.0, 2, 'system', TRUE),
('AbuseIPDB', 'Medium Confidence', 'AbuseIPDB medium confidence malicious IPs (75-99%)', 'POLICY-001', 0.8, 3, 'system', TRUE);

-- ============================================================================
-- FEODO TRACKER (Abuse.ch)
-- ============================================================================

INSERT INTO blocklist_taxonomy_mapping (
    provider_name, blocklist_name, provider_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('Feodo Tracker', 'C2 Servers', 'Feodo/Emotet/Dridex C2 servers', 'C2-001', 1.0, 1, 'system', TRUE),
('Feodo Tracker', 'Botnet IPs', 'Known botnet infrastructure', 'C2-001', 1.0, 1, 'system', TRUE);

-- ============================================================================
-- URLHAUS (Abuse.ch)
-- ============================================================================

INSERT INTO blocklist_taxonomy_mapping (
    provider_name, blocklist_name, provider_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('URLhaus', 'Malware Distribution', 'Malware distribution sites', 'C2-002', 1.0, 1, 'system', TRUE),
('URLhaus', 'Phishing Sites', 'Known phishing URLs', 'ACCESS-002', 0.9, 2, 'system', TRUE);

-- ============================================================================
-- SSLBL (Abuse.ch)
-- ============================================================================

INSERT INTO blocklist_taxonomy_mapping (
    provider_name, blocklist_name, provider_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('SSLBL', 'Malicious SSL Certs', 'Botnet SSL/TLS certificates', 'C2-001', 1.0, 1, 'system', TRUE);

-- ============================================================================
-- THREATFOX (Abuse.ch)
-- ============================================================================

INSERT INTO blocklist_taxonomy_mapping (
    provider_name, blocklist_name, provider_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('ThreatFox', 'IOC Database', 'Indicators of Compromise database', 'POLICY-001', 0.9, 2, 'system', TRUE);

-- ============================================================================
-- BLOCKLIST.DE
-- ============================================================================

INSERT INTO blocklist_taxonomy_mapping (
    provider_name, blocklist_name, provider_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('Blocklist.de', 'SSH Attackers', 'SSH brute force attackers', 'ACCESS-001', 0.9, 2, 'system', TRUE),
('Blocklist.de', 'Mail Attackers', 'Email brute force attackers', 'ACCESS-001', 0.9, 2, 'system', TRUE),
('Blocklist.de', 'Apache Attackers', 'Web server attackers', 'ACCESS-003', 0.9, 2, 'system', TRUE),
('Blocklist.de', 'FTP Attackers', 'FTP brute force attackers', 'ACCESS-001', 0.9, 2, 'system', TRUE);

-- ============================================================================
-- GREENSNOW
-- ============================================================================

INSERT INTO blocklist_taxonomy_mapping (
    provider_name, blocklist_name, provider_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('GreenSnow', 'Blacklist', 'GreenSnow malicious IP blacklist', 'POLICY-001', 0.8, 3, 'system', TRUE);

-- ============================================================================
-- CINSSCORE (CI Army)
-- ============================================================================

INSERT INTO blocklist_taxonomy_mapping (
    provider_name, blocklist_name, provider_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('CINSScore', 'Threat List', 'CI Army threat intelligence list', 'POLICY-001', 0.8, 3, 'system', TRUE);

-- ============================================================================
-- ALIENVAULT OTX
-- ============================================================================

INSERT INTO blocklist_taxonomy_mapping (
    provider_name, blocklist_name, provider_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('AlienVault', 'OTX Reputation', 'AlienVault Open Threat Exchange reputation', 'POLICY-001', 0.9, 2, 'system', TRUE),
('AlienVault', 'Malware IPs', 'Known malware distribution IPs', 'C2-002', 1.0, 1, 'system', TRUE),
('AlienVault', 'C2 IPs', 'Command and control infrastructure', 'C2-001', 1.0, 1, 'system', TRUE);

-- ============================================================================
-- TALOS (Cisco)
-- ============================================================================

INSERT INTO blocklist_taxonomy_mapping (
    provider_name, blocklist_name, provider_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('Talos', 'IP Blacklist', 'Cisco Talos IP reputation blacklist', 'POLICY-001', 0.9, 2, 'system', TRUE);

-- ============================================================================
-- EMERGING THREATS (Proofpoint)
-- ============================================================================

INSERT INTO blocklist_taxonomy_mapping (
    provider_name, blocklist_name, provider_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('Emerging Threats', 'Compromised IPs', 'Known compromised hosts', 'C2-004', 0.9, 2, 'system', TRUE),
('Emerging Threats', 'C2 Servers', 'Command and control servers', 'C2-001', 1.0, 1, 'system', TRUE),
('Emerging Threats', 'Malware IPs', 'Malware distribution infrastructure', 'C2-002', 1.0, 1, 'system', TRUE);

-- ============================================================================
-- STOPFORUMSPAM
-- ============================================================================

INSERT INTO blocklist_taxonomy_mapping (
    provider_name, blocklist_name, provider_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('StopForumSpam', 'Spam IPs', 'Forum spam source IPs', 'POLICY-002', 0.7, 4, 'system', TRUE);

-- ============================================================================
-- HONEYPOT PROJECT (Project Honey Pot)
-- ============================================================================

INSERT INTO blocklist_taxonomy_mapping (
    provider_name, blocklist_name, provider_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('Project Honey Pot', 'Harvesters', 'Email harvester IPs', 'RECON-001', 0.8, 3, 'system', TRUE),
('Project Honey Pot', 'Comment Spammers', 'Comment spam sources', 'POLICY-002', 0.7, 4, 'system', TRUE),
('Project Honey Pot', 'Suspicious IPs', 'Suspicious activity IPs', 'POLICY-003', 0.7, 3, 'system', TRUE);

-- ============================================================================
-- FIREHOL BLOCKLISTS
-- ============================================================================

INSERT INTO blocklist_taxonomy_mapping (
    provider_name, blocklist_name, provider_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('FireHOL', 'Level1', 'FireHOL Level 1 - Aggregated blacklist', 'POLICY-001', 0.9, 2, 'system', TRUE),
('FireHOL', 'Level2', 'FireHOL Level 2 - Extended blacklist', 'POLICY-001', 0.8, 3, 'system', TRUE),
('FireHOL', 'Level3', 'FireHOL Level 3 - Comprehensive blacklist', 'POLICY-001', 0.7, 3, 'system', TRUE),
('FireHOL', 'Webserver', 'FireHOL webserver attackers', 'ACCESS-003', 0.9, 2, 'system', TRUE);

-- ============================================================================
-- TOR EXIT NODES
-- ============================================================================

INSERT INTO blocklist_taxonomy_mapping (
    provider_name, blocklist_name, provider_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('Tor Project', 'Exit Nodes', 'Tor network exit nodes (policy enforcement)', 'POLICY-003', 0.5, 4, 'system', TRUE);

-- ============================================================================
-- VPN/PROXY LISTS
-- ============================================================================

INSERT INTO blocklist_taxonomy_mapping (
    provider_name, blocklist_name, provider_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('IPsum', 'Aggregated', 'IPsum aggregated threat intelligence', 'POLICY-001', 0.8, 3, 'system', TRUE),
('Stamparm', 'Malicious IPs', 'Stamparm malicious IP aggregator', 'POLICY-001', 0.8, 3, 'system', TRUE);

-- ============================================================================
-- RANSOMWARE TRACKERS
-- ============================================================================

INSERT INTO blocklist_taxonomy_mapping (
    provider_name, blocklist_name, provider_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('Ransomware Tracker', 'Payment Sites', 'Ransomware payment/distribution sites', 'IMPACT-004', 1.0, 1, 'system', TRUE),
('Ransomware Tracker', 'C2 Servers', 'Ransomware command and control', 'C2-001', 1.0, 1, 'system', TRUE);

-- ============================================================================
-- CRYPTOJACKING LISTS
-- ============================================================================

INSERT INTO blocklist_taxonomy_mapping (
    provider_name, blocklist_name, provider_description, category_id, confidence_score, mapping_priority, mapped_by, is_active
) VALUES
('CoinBlocker', 'Mining Pools', 'Cryptocurrency mining pool domains', 'C2-004', 0.8, 3, 'system', TRUE);

-- ============================================================================
-- VERIFICATION QUERIES
-- ============================================================================

-- Count mappings per provider
-- SELECT
--     provider_name,
--     COUNT(*) as blocklist_count,
--     ROUND(AVG(confidence_score), 2) as avg_confidence
-- FROM blocklist_taxonomy_mapping
-- WHERE is_active = TRUE
-- GROUP BY provider_name
-- ORDER BY blocklist_count DESC;

-- Show high-confidence critical threat blocklists
-- SELECT
--     b.provider_name,
--     b.blocklist_name,
--     t.threat_domain,
--     t.category_name,
--     t.severity,
--     b.confidence_score
-- FROM blocklist_taxonomy_mapping b
-- JOIN unified_threat_taxonomy t ON b.category_id = t.category_id
-- WHERE b.is_active = TRUE AND t.severity IN ('critical', 'high') AND b.confidence_score >= 0.9
-- ORDER BY t.severity DESC, b.confidence_score DESC;

-- Verify domain coverage
-- SELECT
--     t.threat_domain,
--     COUNT(b.id) as blocklist_count
-- FROM blocklist_taxonomy_mapping b
-- JOIN unified_threat_taxonomy t ON b.category_id = t.category_id
-- WHERE b.is_active = TRUE
-- GROUP BY t.threat_domain
-- ORDER BY t.threat_domain;
