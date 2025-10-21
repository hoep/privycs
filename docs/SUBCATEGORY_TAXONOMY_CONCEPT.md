# UNIFIED THREAT TAXONOMY - SUBCATEGORY CONCEPT

**Projekt:** Privycs 2.0 - Enterprise VPN Management Platform
**Feature:** Subcategory Taxonomy Extension
**Datum:** 2025-10-21
**Status:** CONCEPT DESIGN

---

## EXECUTIVE SUMMARY

This document defines a **3-level hierarchical taxonomy** with subcategories that work for both Suricata IDS and CrowdSec scenarios. The subcategory layer adds granular classification without breaking existing category mappings.

**Hierarchy:**
1. **Domain** (6 domains - existing)
2. **Category** (24 categories - existing)
3. **Subcategory** (NEW - protocol/target/method specific)

---

## DESIGN PRINCIPLES

### 1. **Protocol-Based Subcategories**
Subcategories distinguish threats by **protocol** or **service** (SSH, HTTP, RDP, FTP, etc.)

**Example:**
- Category: `ACCESS-001 Brute Force`
- Subcategories:
  - `SSH Brute Force` (crowdsecurity/ssh-bf, crowdsecurity/ssh-slow-bf)
  - `RDP Brute Force` (crowdsecurity/rdp-bf)
  - `HTTP Brute Force` (crowdsecurity/http-bf, crowdsecurity/http-bf-wordpress)
  - `Database Brute Force` (crowdsecurity/mysql-bf, crowdsecurity/postgres-bf, crowdsecurity/mongodb-bf)
  - `VPN Brute Force` (crowdsecurity/vpn-bf, crowdsecurity/ipsec-bf)

### 2. **Target-Based Subcategories**
For web attacks, subcategories distinguish by **target platform**

**Example:**
- Category: `ACCESS-003 Web App Attack`
- Subcategories:
  - `SQL Injection` (suricata: sql-injection)
  - `XSS Attack` (suricata: xss)
  - `Directory Traversal` (suricata: directory-traversal)
  - `CMS Attack` (crowdsecurity: wordpress-bf, drupal-bf, joomla-bf, magento-bf)
  - `API Attack` (crowdsecurity: http-api-bruteforce)

### 3. **Method-Based Subcategories**
For exploitation, subcategories distinguish by **attack method**

**Example:**
- Category: `EXEC-002 Exploit Attempt`
- Subcategories:
  - `CVE Exploit` (crowdsecurity: CVE-2017-*, CVE-2019-*, CVE-2022-*, CVE-2023-*)
  - `Buffer Overflow` (suricata: buffer-overflow)
  - `Code Injection` (suricata: code-injection)

### 4. **Malware-Type Subcategories**
For malware, subcategories distinguish by **malware type**

**Example:**
- Category: `C2-002 Trojan Activity`
- Subcategories:
  - `Generic Trojan` (suricata: trojan-activity)
  - `Worm` (suricata: worm)
  - `Virus` (suricata: virus)
  - `Crypto Miner` (suricata: crypto-mining)

---

## COMPLETE SUBCATEGORY TAXONOMY

### DOMAIN 1: RECONNAISSANCE

#### RECON-001: Network Scanning
**Subcategories:**
- `Port Scan` (suricata: attempted-recon, crowdsec: portscan-related)
- `Network Sweep` (suricata: network-scan)
- `Host Discovery` (crowdsec: network-discovery)

#### RECON-003: Service Detection
**Subcategories:**
- `Service Enumeration` (suricata: dns-query, rpc-decode)
- `Banner Grabbing` (suricata: service-detection)
- `Protocol Probing` (suricata: protocol-command-decode)

#### RECON-004: Vulnerability Scanning
**Subcategories:**
- `Generic Scan` (suricata: bad-unknown, misc-activity)
- `Web Vulnerability Scan` (crowdsec: http-crawl-non_statics, http-probing)
- `Automated Scanner` (crowdsec: http-sensitive-files)

---

### DOMAIN 2: UNAUTHORIZED ACCESS

#### ACCESS-001: Brute Force
**Subcategories:**
- `SSH Brute Force` (crowdsec: ssh-bf, ssh-slow-bf)
- `RDP Brute Force` (crowdsec: rdp-bf)
- `HTTP Brute Force` (crowdsec: http-bf, http-bf-wordpress, suricata: suspicious-login)
- `FTP Brute Force` (crowdsec: ftp-bf)
- `Database Brute Force` (crowdsec: mysql-bf, postgres-bf, mongodb-bf)
- `Email Brute Force` (crowdsec: smtp-bf)
- `VPN Brute Force` (crowdsec: vpn-bf, ipsec-bf)
- `SMB Brute Force` (crowdsec: smb-bf)
- `API Brute Force` (crowdsec: http-api-bruteforce)
- `Container Brute Force` (crowdsec: docker-bf, kubernetes-bf)
- `CMS Brute Force` (crowdsec: wordpress-bf, drupal-bf, joomla-bf, magento-bf)
- `Default Credentials` (suricata: default-login-attempt)

#### ACCESS-002: Credential Attack
**Subcategories:**
- `Privilege Escalation` (suricata: attempted-admin, attempted-user)
- `CVE Exploit` (crowdsec: CVE-2017-*, CVE-2019-*, CVE-2022-*, CVE-2023-*)
- `Phishing` (suricata: phishing)
- `Social Engineering` (suricata: social-engineering)

#### ACCESS-003: Web App Attack
**Subcategories:**
- `SQL Injection` (suricata: sql-injection)
- `XSS Attack` (suricata: xss)
- `Directory Traversal` (suricata: directory-traversal)
- `HTTP Method Attack` (suricata: http-method)
- `Generic Web Attack` (suricata: web-application-attack, et-attack)
- `Malicious User Agent` (crowdsec: http-bad-user-agent)
- `Path Traversal` (crowdsec: http-path-traversal-probing)

#### ACCESS-004: Protocol Exploit
**Subcategories:**
- `Protocol Anomaly` (suricata: non-standard-protocol, protocol-command-decode)
- `Protocol Violation` (suricata: protocol-violation)

---

### DOMAIN 3: EXECUTION & EXPLOITATION

#### EXEC-001: Code Execution
**Subcategories:**
- `Remote Code Execution` (crowdsec: CVE-based RCE scenarios)
- `SCADA Attack` (suricata: scada-attack)
- `ICS Attack` (suricata: ics-attack)

#### EXEC-002: Exploit Attempt
**Subcategories:**
- `CVE Exploit` (crowdsec: CVE-2017-*, CVE-2019-*, CVE-2022-*, CVE-2023-*)
- `Buffer Overflow` (suricata: buffer-overflow)
- `Known Vulnerability` (suricata: exploit-attempt)

#### EXEC-003: Shellcode Activity
**Subcategories:**
- `Shellcode Execution` (suricata: shellcode-detect)
- `Payload Delivery` (suricata: payload-delivery)

#### EXEC-004: Privilege Escalation
**Subcategories:**
- `Admin Privilege Gain` (suricata: attempted-admin)
- `User Privilege Gain` (suricata: attempted-user)
- `Kernel Exploit` (suricata: kernel-exploit)
- `CVE Privilege Escalation` (crowdsec: CVE-2023-22515)

---

### DOMAIN 4: COMMAND & CONTROL

#### C2-001: C2 Communication
**Subcategories:**
- `Bot Command` (suricata: bot-command)
- `Botnet Activity` (suricata: botnet)
- `Generic C2` (suricata: command-and-control)
- `DNS Tunneling` (suricata: dns-tunneling)

#### C2-002: Trojan Activity
**Subcategories:**
- `Generic Trojan` (suricata: trojan-activity)
- `Network Trojan` (suricata: network-trojan-detected)
- `Worm` (suricata: worm)
- `Virus` (suricata: virus)
- `Malware` (suricata: malware)

#### C2-003: Domain C2
**Subcategories:**
- `Domain-based C2` (suricata: domain-c2)
- `DGA Activity` (suricata: dga-domain)

#### C2-004: Persistence Mechanism
**Subcategories:**
- `Compromised Host` (suricata: compromised-host)
- `Compromised Server` (suricata: compromised-server)
- `Crypto Mining` (suricata: crypto-mining)

---

### DOMAIN 5: EXFILTRATION & IMPACT

#### IMPACT-001: Data Exfiltration
**Subcategories:**
- `Information Leak` (suricata: information-leak, attempted-information-leak)
- `Data Theft` (suricata: data-loss)
- `File Exfiltration` (suricata: file-exfiltration)

#### IMPACT-002: Denial of Service
**Subcategories:**
- `DoS Attack` (suricata: attempted-dos, denial-of-service)
- `DDoS Attack` (suricata: ddos-attack)
- `NTP Amplification` (suricata: ntp-ddos)
- `Resource Exhaustion` (suricata: resource-exhaustion)

#### IMPACT-003: Destructive Activity
**Subcategories:**
- `DoS Attempt` (suricata: attempted-denial-of-service)
- `System Disruption` (suricata: system-disruption)

#### IMPACT-004: Ransomware
**Subcategories:**
- `Ransomware Activity` (suricata: ransomware)
- `File Encryption` (suricata: file-encryption)

---

### DOMAIN 6: POLICY & REPUTATION

#### POLICY-001: Known Malicious IP
**Subcategories:**
- `Blocklist IP` (suricata: blocklist-match)
- `Reputation IP` (crowdsec: reputation-based)

#### POLICY-002: Policy Violation
**Subcategories:**
- `Protocol Policy` (suricata: policy-violation)
- `Access Policy` (crowdsec: access-policy-violation)
- `Geo-restriction` (crowdsec: geo-restriction)
- `Rate Limit` (crowdsec: http-rate-limit)

#### POLICY-003: Suspicious Traffic
**Subcategories:**
- `Generic Suspicious` (suricata: misc-attack, misc-activity)
- `Bad Traffic` (suricata: potentially-bad-traffic)
- `Not Suspicious` (suricata: not-suspicious-traffic) [low priority]

#### POLICY-004: Geo-blocked Region
**Subcategories:**
- `Blocked Region` (crowdsec: geo-blocked)
- `Restricted Country` (suricata: geo-restriction)

---

## IMPLEMENTATION STRATEGY

### Phase 1: Database Schema (Already Exists)
✅ `subcategory_id` VARCHAR(20)
✅ `subcategory_name` VARCHAR(100)

### Phase 2: Subcategory ID Format
**Pattern:** `{CATEGORY_ID}-SUB-{NUMBER}`

**Examples:**
- `ACCESS-001-SUB-01` = SSH Brute Force
- `ACCESS-001-SUB-02` = RDP Brute Force
- `ACCESS-001-SUB-03` = HTTP Brute Force
- `ACCESS-003-SUB-01` = SQL Injection
- `ACCESS-003-SUB-02` = XSS Attack
- `C2-002-SUB-01` = Generic Trojan
- `C2-002-SUB-02` = Worm

### Phase 3: Mapping Table Extension
Add `subcategory_id` to mapping tables:
- `suricata_taxonomy_mapping.subcategory_id`
- `crowdsec_taxonomy_mapping.subcategory_id`
- `blocklist_taxonomy_mapping.subcategory_id`

### Phase 4: Alert Table Extension
Add to alert tables:
- `suricata_alerts.threat_subcategory_id`
- `suricata_alerts.threat_subcategory_name`
- `crowdsec_decisions.threat_subcategory_id`
- `crowdsec_decisions.threat_subcategory_name`

### Phase 5: Frontend Display
**Badge Display Options:**

**Option A: Category Only (if no subcategory)**
```
[Icon] Brute Force
```

**Option B: Category + Subcategory**
```
[Icon] Brute Force → SSH
```

**Option C: Subcategory Only (if exists)**
```
[Icon] SSH Brute Force
```

**Recommendation: Option C** (show subcategory if available, else category)

---

## BENEFITS

### 1. **Granular Analysis**
Users can filter/analyze by specific attack vectors (SSH vs RDP vs HTTP brute force)

### 2. **Better Threat Intelligence**
Subcategories provide actionable intelligence (e.g., "SSH Brute Force" → block SSH from untrusted IPs)

### 3. **Protocol-Specific Rules**
Enable protocol-specific responses (e.g., rate limit HTTP brute force differently than SSH)

### 4. **CrowdSec Alignment**
CrowdSec scenarios are inherently protocol-specific, subcategories map naturally

### 5. **Backwards Compatible**
Existing category-only mappings continue to work, subcategories are optional enhancement

---

## IMPLEMENTATION PRIORITY

### High Priority Subcategories (Cover 95%+ of alerts):
1. **ACCESS-001 Brute Force** → 12 subcategories (SSH, RDP, HTTP, etc.)
2. **ACCESS-003 Web App Attack** → 7 subcategories (SQL, XSS, Traversal, etc.)
3. **POLICY-003 Suspicious Traffic** → 3 subcategories
4. **RECON-004 Vulnerability Scanning** → 3 subcategories
5. **IMPACT-001 Data Exfiltration** → 3 subcategories

### Medium Priority:
6. **ACCESS-002 Credential Attack** → 4 subcategories
7. **C2-002 Trojan Activity** → 5 subcategories
8. **IMPACT-002 Denial of Service** → 4 subcategories

### Low Priority (rare in production):
- EXEC-* categories (low alert volume)
- C2-003, C2-004 (specialized scenarios)

---

## NEXT STEPS

1. **Review & Approve** this concept
2. **Create migration scripts** to populate subcategory data
3. **Extend API responses** to include subcategory fields
4. **Update frontend components** to display subcategories
5. **Backfill existing alerts** with subcategory classification

---

## CONCLUSION

This subcategory taxonomy adds **protocol/target/method granularity** while maintaining compatibility with existing category mappings. It leverages the inherent structure of CrowdSec scenarios (protocol-specific) and Suricata classtypes (attack-method specific) to create a unified, actionable threat intelligence framework.

**Total Subcategories:** ~70-80 subcategories across 24 categories
**Coverage:** 95%+ of real-world alerts
**Complexity:** Low (subcategories are optional, categories remain primary)
