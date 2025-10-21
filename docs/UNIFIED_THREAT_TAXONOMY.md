# UNIFIED THREAT TAXONOMY - PRIVYCS 2.0

**Konsolidierte Bedrohungskategorisierung für Suricata IDS + CrowdSec**

## EXECUTIVE SUMMARY

Dieses Dokument definiert eine **einheitliche Threat Taxonomy**, die Bedrohungen von Suricata IDS und CrowdSec in eine gemeinsame, hierarchische Struktur konsolidiert.

**Ziele:**
- Einheitliche Visualisierung im Dashboard
- Konsistente Alerting-Logik
- Vereinfachte Reporting-Struktur
- MITRE ATT&CK Framework Alignment

---

## ARCHITEKTUR-ÜBERSICHT

### 4-EBENEN HIERARCHIE

```
Level 1: THREAT DOMAIN (6 Kategorien)
    ↓
Level 2: THREAT CATEGORY (24 Kategorien)
    ↓
Level 3: THREAT TYPE (Suricata classtype / CrowdSec scenario)
    ↓
Level 4: SIGNATURE (Spezifische Rule/Pattern)
```

---

## LEVEL 1: THREAT DOMAINS (6 Hauptkategorien)

| ID | Domain (Englisch - Primary) | Domain (Deutsch - Display) | Icon | Severity | MITRE |
|----|----------------------------|---------------------------|------|----------|-------|
| 1 | **RECONNAISSANCE** | Aufklärung | 🔍 | Low - Medium | TA0043 (Reconnaissance) |
| 2 | **UNAUTHORIZED ACCESS** | Erstzugriff | 🚪 | Medium - High | TA0001 (Initial Access) |
| 3 | **EXECUTION & EXPLOITATION** | Code-Ausführung | ⚡ | High - Critical | TA0002 (Execution), TA0004 (Privilege Escalation) |
| 4 | **COMMAND & CONTROL** | Fernsteuerung | 🔗 | Critical | TA0011 (Command and Control), TA0003 (Persistence) |
| 5 | **EXFILTRATION & IMPACT** | Datendiebstahl & Sabotage | 💣 | High - Critical | TA0010 (Exfiltration), TA0040 (Impact) |
| 6 | **POLICY & REPUTATION** | Bekannte Bedrohungen | 📋 | Low - Medium | N/A (Infrastructure Security) |

### 1. **RECONNAISSANCE** 🔍
- **Deutsch:** Aufklärung
- **Beschreibung:** Scanning, Enumeration, Information Gathering
- **Severity:** Low - Medium
- **MITRE:** TA0043 (Reconnaissance)
- **Beispiele:** Port Scans, SSH Scans, Service Discovery

### 2. **UNAUTHORIZED ACCESS** 🚪
- **Deutsch:** Erstzugriff
- **Beschreibung:** Brute Force, Exploitation, Credential Attacks
- **Severity:** Medium - High
- **MITRE:** TA0001 (Initial Access)
- **Beispiele:** SSH Brute Force, HTTP Exploits, CVE Exploitation

### 3. **EXECUTION & EXPLOITATION** ⚡
- **Deutsch:** Code-Ausführung
- **Beschreibung:** Code Execution, Privilege Escalation, Backdoors
- **Severity:** High - Critical
- **MITRE:** TA0002 (Execution), TA0004 (Privilege Escalation)
- **Beispiele:** Shellcode, RCE, Privilege Gain

### 4. **COMMAND & CONTROL** 🔗
- **Deutsch:** Fernsteuerung
- **Beschreibung:** Command & Control Communication, Trojans, Beaconing
- **Severity:** Critical
- **MITRE:** TA0011 (Command and Control), TA0003 (Persistence)
- **Beispiele:** C2 Domains, Trojan Activity, Backdoor Communication

### 5. **EXFILTRATION & IMPACT** 💣
- **Deutsch:** Datendiebstahl & Sabotage
- **Beschreibung:** Data Theft, DoS, Destructive Actions
- **Severity:** High - Critical
- **MITRE:** TA0010 (Exfiltration), TA0040 (Impact)
- **Beispiele:** Data Exfiltration, DDoS, Ransomware

### 6. **POLICY & REPUTATION** 📋
- **Deutsch:** Bekannte Bedrohungen
- **Beschreibung:** Policy Violations, Threat Intelligence Feeds
- **Severity:** Low - Medium
- **MITRE:** N/A (Infrastructure Security)
- **Beispiele:** Blocklists (Spamhaus, Dshield), Bad User Agents

---

## LEVEL 2: THREAT CATEGORIES (24 Kategorien)

### RECONNAISSANCE (Domain 1)

| Category ID | Name                    | Severity | Description                          |
|-------------|-------------------------|----------|--------------------------------------|
| RECON-001   | Network Scanning        | Low      | Port scans, host discovery           |
| RECON-002   | Service Enumeration     | Low      | SSH/HTTP/DB service probing          |
| RECON-003   | Vulnerability Scanning  | Medium   | Automated vulnerability scanners     |
| RECON-004   | Information Disclosure  | Medium   | Version detection, config leaks      |

### UNAUTHORIZED ACCESS (Domain 2)

| Category ID | Name                    | Severity | Description                          |
|-------------|-------------------------|----------|--------------------------------------|
| ACCESS-001  | Brute Force             | Medium   | Password guessing attacks            |
| ACCESS-002  | CVE Exploitation        | High     | Known vulnerability exploitation     |
| ACCESS-003  | Web Application Attack  | High     | SQLi, XSS, RCE on web apps           |
| ACCESS-004  | Protocol Abuse          | Medium   | Protocol-level attacks               |

### EXECUTION & EXPLOITATION (Domain 3)

| Category ID | Name                    | Severity | Description                          |
|-------------|-------------------------|----------|--------------------------------------|
| EXEC-001    | Code Execution          | Critical | Remote/Local code execution          |
| EXEC-002    | Shellcode Detection     | Critical | Shellcode in traffic                 |
| EXEC-003    | Privilege Escalation    | High     | User → Admin/Root escalation         |
| EXEC-004    | Backdoor Activity       | Critical | Backdoor installation/usage          |

### COMMAND & CONTROL (Domain 4)

| Category ID | Name                    | Severity | Description                          |
|-------------|-------------------------|----------|--------------------------------------|
| C2-001      | Command & Control       | Critical | C2 server communication              |
| C2-002      | Trojan Activity         | Critical | Trojan horse detection               |
| C2-003      | Domain-based C2         | Critical | DNS-based C2 channels                |
| C2-004      | Botnet Communication    | High     | Botnet C&C traffic                   |

### EXFILTRATION & IMPACT (Domain 5)

| Category ID | Name                    | Severity | Description                          |
|-------------|-------------------------|----------|--------------------------------------|
| IMPACT-001  | Denial of Service       | High     | DoS/DDoS attacks                     |
| IMPACT-002  | Data Exfiltration       | Critical | Unauthorized data transfer           |
| IMPACT-003  | Ransomware              | Critical | Ransomware indicators                |
| IMPACT-004  | Destructive Malware     | Critical | Wipers, destructive payloads         |

### POLICY & REPUTATION (Domain 6)

| Category ID | Name                    | Severity | Description                          |
|-------------|-------------------------|----------|--------------------------------------|
| POLICY-001  | Threat Intelligence     | Medium   | Blocklist/reputation hits            |
| POLICY-002  | Policy Violation        | Low      | Corporate policy violations          |
| POLICY-003  | Suspicious Activity     | Low      | Potentially unwanted programs        |
| POLICY-004  | Proxy/VPN Usage         | Low      | Open proxy, anonymization            |

---

## MAPPING: SURICATA CLASSTYPES → UNIFIED TAXONOMY

### Reconnaissance Domain

| Suricata Classtype           | Unified Category | Category ID | Priority |
|------------------------------|------------------|-------------|----------|
| attempted-recon              | Network Scanning | RECON-001   | 2        |
| successful-recon-limited     | Service Enum     | RECON-002   | 2        |
| successful-recon-largescale  | Vuln Scanning    | RECON-003   | 2        |
| network-scan                 | Network Scanning | RECON-001   | 3        |
| bad-unknown                  | Vuln Scanning    | RECON-003   | 2        |

### Unauthorized Access Domain

| Suricata Classtype           | Unified Category | Category ID | Priority |
|------------------------------|------------------|-------------|----------|
| suspicious-login             | Brute Force      | ACCESS-001  | 2        |
| web-application-attack       | Web App Attack   | ACCESS-003  | 1        |
| web-application-activity     | Web App Attack   | ACCESS-003  | 2        |

### Execution & Exploitation Domain

| Suricata Classtype           | Unified Category | Category ID | Priority |
|------------------------------|------------------|-------------|----------|
| attempted-admin              | Priv Escalation  | EXEC-003    | 1        |
| successful-admin             | Priv Escalation  | EXEC-003    | 1        |
| attempted-user               | Priv Escalation  | EXEC-003    | 1        |
| successful-user              | Priv Escalation  | EXEC-003    | 1        |
| shellcode-detect             | Shellcode        | EXEC-002    | 1        |
| system-call-detect           | Code Execution   | EXEC-001    | 2        |

### Command & Control Domain

| Suricata Classtype           | Unified Category | Category ID | Priority |
|------------------------------|------------------|-------------|----------|
| trojan-activity              | Trojan Activity  | C2-002      | 1        |
| command-and-control          | C2 Communication | C2-001      | 1        |
| domain-c2                    | Domain C2        | C2-003      | 1        |

### Exfiltration & Impact Domain

| Suricata Classtype           | Unified Category | Category ID | Priority |
|------------------------------|------------------|-------------|----------|
| attempted-dos                | DoS Attack       | IMPACT-001  | 2        |
| successful-dos               | DoS Attack       | IMPACT-001  | 2        |
| denial-of-service            | DoS Attack       | IMPACT-001  | 2        |

### Policy & Reputation Domain

| Suricata Classtype           | Unified Category | Category ID | Priority |
|------------------------------|------------------|-------------|----------|
| misc-attack                  | Threat Intel     | POLICY-001  | 2        |
| misc-activity                | Suspicious       | POLICY-003  | 3        |
| not-suspicious               | Policy Violation | POLICY-002  | 3        |
| unknown                      | Suspicious       | POLICY-003  | 3        |

### Protocol-Specific

| Suricata Classtype              | Unified Category | Category ID | Priority |
|---------------------------------|------------------|-------------|----------|
| protocol-command-decode         | Protocol Abuse   | ACCESS-004  | 3        |
| non-standard-protocol           | Protocol Abuse   | ACCESS-004  | 2        |
| rpc-portmap-decode              | Service Enum     | RECON-002   | 2        |
| suspicious-filename-detect      | Info Disclosure  | RECON-004   | 2        |
| string-detect                   | Info Disclosure  | RECON-004   | 3        |
| unusual-client-port-connection  | Suspicious       | POLICY-003  | 2        |
| tcp-connection                  | Policy Violation | POLICY-002  | 4        |

---

## MAPPING: CROWDSEC SCENARIOS → UNIFIED TAXONOMY

### Reconnaissance Domain

| CrowdSec Scenario                    | Unified Category | Category ID | Priority |
|--------------------------------------|------------------|-------------|----------|
| (Suricata: "ET SCAN *")              | Network Scanning | RECON-001   | 2        |
| (Suricata: "Potential SSH Scan")     | Service Enum     | RECON-002   | 2        |

### Unauthorized Access Domain

| CrowdSec Scenario                    | Unified Category | Category ID | Priority |
|--------------------------------------|------------------|-------------|----------|
| crowdsecurity/ssh-bf                 | Brute Force      | ACCESS-001  | High     |
| crowdsecurity/ssh-slow-bf            | Brute Force      | ACCESS-001  | High     |
| crowdsecurity/http-sensitive-files   | Info Disclosure  | RECON-004   | Medium   |
| crowdsecurity/CVE-2017-9841          | CVE Exploit      | ACCESS-002  | Critical |
| crowdsecurity/CVE-2019-18935         | CVE Exploit      | ACCESS-002  | Critical |
| crowdsecurity/CVE-2022-41082         | CVE Exploit      | ACCESS-002  | Critical |
| crowdsecurity/http-cve-2021-41773    | CVE Exploit      | ACCESS-002  | Critical |
| crowdsecurity/http-cve-2021-42013    | CVE Exploit      | ACCESS-002  | Critical |
| crowdsecurity/thinkphp-cve-2018-20062| CVE Exploit      | ACCESS-002  | Critical |

### Execution & Exploitation Domain

| CrowdSec Scenario                    | Unified Category | Category ID | Priority |
|--------------------------------------|------------------|-------------|----------|
| crowdsecurity/http-backdoors-attempts| Backdoor         | EXEC-004    | Critical |
| crowdsecurity/netgear_rce            | Code Execution   | EXEC-001    | Critical |

### Policy & Reputation Domain

| CrowdSec Scenario                    | Unified Category | Category ID | Priority |
|--------------------------------------|------------------|-------------|----------|
| crowdsecurity/http-bad-user-agent    | Suspicious       | POLICY-003  | Low      |
| crowdsecurity/http-open-proxy        | Proxy Usage      | POLICY-004  | Low      |
| crowdsecurity/suricata-major-severity| Threat Intel     | POLICY-001  | High     |

### Threat Intelligence (Suricata-origin in CrowdSec)

| CrowdSec Scenario Pattern            | Unified Category | Category ID | Priority |
|--------------------------------------|------------------|-------------|----------|
| "ET DROP Dshield *"                  | Threat Intel     | POLICY-001  | Medium   |
| "ET DROP Spamhaus *"                 | Threat Intel     | POLICY-001  | Medium   |
| "ET COMPROMISED *"                   | Threat Intel     | POLICY-001  | High     |
| "ET CINS Active Threat *"            | Threat Intel     | POLICY-001  | Medium   |

---

## DATABASE SCHEMA

### Neue Tabelle: `unified_threat_taxonomy`

```sql
CREATE TABLE unified_threat_taxonomy (
    id SERIAL PRIMARY KEY,

    -- Level 1: Domain (Englisch - Primary)
    threat_domain VARCHAR(50) NOT NULL, -- 'RECONNAISSANCE', 'UNAUTHORIZED ACCESS', 'EXECUTION & EXPLOITATION', 'COMMAND & CONTROL', 'EXFILTRATION & IMPACT', 'POLICY & REPUTATION'
    domain_description TEXT,

    -- Level 2: Category
    category_id VARCHAR(20) NOT NULL UNIQUE,
    category_name VARCHAR(100) NOT NULL,
    category_description TEXT,

    -- Severity & Priority
    base_severity VARCHAR(20) NOT NULL, -- critical, high, medium, low
    priority INTEGER NOT NULL, -- 1 (highest) - 4 (lowest)

    -- MITRE ATT&CK Mapping
    mitre_tactic VARCHAR(50),
    mitre_technique VARCHAR(50),

    -- Metadata
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Index für schnelle Lookups
CREATE INDEX idx_taxonomy_category ON unified_threat_taxonomy(category_id);
CREATE INDEX idx_taxonomy_domain ON unified_threat_taxonomy(threat_domain);

-- DOMAIN VALUES (Englisch):
-- 'RECONNAISSANCE'
-- 'UNAUTHORIZED ACCESS'
-- 'EXECUTION & EXPLOITATION'
-- 'COMMAND & CONTROL'
-- 'EXFILTRATION & IMPACT'
-- 'POLICY & REPUTATION'
```

### Mapping-Tabelle: `threat_source_mapping`

```sql
CREATE TABLE threat_source_mapping (
    id SERIAL PRIMARY KEY,

    -- Source Information
    source_type VARCHAR(20) NOT NULL, -- 'suricata_classtype', 'crowdsec_scenario'
    source_value TEXT NOT NULL, -- e.g., 'attempted-recon', 'crowdsecurity/ssh-bf'

    -- Unified Taxonomy Reference
    category_id VARCHAR(20) NOT NULL REFERENCES unified_threat_taxonomy(category_id),

    -- Pattern Matching (für Suricata signatures)
    pattern_match TEXT, -- Regex pattern for signature matching

    -- Override-Optionen
    severity_override VARCHAR(20), -- Falls Source-Severity abweicht
    custom_priority INTEGER,

    -- Metadata
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),

    UNIQUE(source_type, source_value)
);

CREATE INDEX idx_source_mapping_type ON threat_source_mapping(source_type);
CREATE INDEX idx_source_mapping_category ON threat_source_mapping(category_id);
```

### Erweiterte Alert-Tabellen

```sql
-- Erweitere suricata_alerts
ALTER TABLE suricata_alerts ADD COLUMN IF NOT EXISTS unified_category_id VARCHAR(20);
ALTER TABLE suricata_alerts ADD COLUMN IF NOT EXISTS threat_domain VARCHAR(50);
CREATE INDEX idx_suricata_unified_category ON suricata_alerts(unified_category_id);

-- Erweitere crowdsec_decisions
ALTER TABLE crowdsec_decisions ADD COLUMN IF NOT EXISTS unified_category_id VARCHAR(20);
ALTER TABLE crowdsec_decisions ADD COLUMN IF NOT EXISTS threat_domain VARCHAR(50);
CREATE INDEX idx_crowdsec_unified_category ON crowdsec_decisions(unified_category_id);
```

---

## IMPLEMENTATION PLAN

### Phase 1: Database Setup (1-2 Tage)

1. **Create Taxonomy Tables**
   ```sql
   -- Create unified_threat_taxonomy table
   -- Create threat_source_mapping table
   -- Insert 24 base categories
   ```

2. **Populate Mapping Data**
   ```sql
   -- Insert Suricata classtype mappings (30+ entries)
   -- Insert CrowdSec scenario mappings (14+ entries)
   -- Insert pattern-based mappings für Suricata signatures
   ```

3. **Alter Existing Tables**
   ```sql
   -- Add unified_category_id to suricata_alerts
   -- Add unified_category_id to crowdsec_decisions
   -- Create indexes
   ```

### Phase 2: Backend Service (2-3 Tage)

1. **Taxonomy Service** (`cmd/gateway/unified_taxonomy_service.go`)
   - `ClassifyAlert(source, classtype, signature) → category_id`
   - `GetThreatDomain(category_id) → domain`
   - `GetSeverity(category_id, source_severity) → unified_severity`

2. **Migration Script**
   - Backfill existing alerts with unified categories
   - Update historical data

3. **API Endpoints**
   ```go
   GET  /api/v1/taxonomy/domains          // List all 6 domains
   GET  /api/v1/taxonomy/categories       // List all 24 categories
   GET  /api/v1/taxonomy/stats            // Alert distribution
   POST /api/v1/taxonomy/classify         // Classify single alert
   ```

### Phase 3: Frontend Integration (2-3 Tage)

1. **Dashboard Widgets**
   - **Threat Domain Pie Chart** (6 slices)
   - **Top 10 Categories Bar Chart**
   - **Timeline by Domain** (Stacked area chart)

2. **Filter Components**
   - Domain Filter (6 checkboxes)
   - Category Filter (24 checkboxes, grouped by domain)
   - Source Filter (Suricata/CrowdSec toggle)

3. **Alert Tables**
   - Add "Domain" column
   - Add "Category" column
   - Color coding by severity

### Phase 4: Reporting & Analytics (1-2 Tage)

1. **Unified Reports**
   - Alerts by Threat Domain (last 7/30 days)
   - Category Trends (time-series)
   - Source Comparison (Suricata vs CrowdSec coverage)

2. **Export Functions**
   - CSV/JSON export with unified categories
   - MITRE ATT&CK Navigator export

---

## VISUALISIERUNG EXAMPLES

### Dashboard Layout

```
┌─────────────────────────────────────────────────────────────┐
│  THREAT OVERVIEW - LAST 24H                                 │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  ┌─────────────────┐  ┌─────────────────────────────────┐  │
│  │ THREAT DOMAINS  │  │  TOP 10 CATEGORIES              │  │
│  │                 │  │                                 │  │
│  │  🔍 Recon: 421  │  │  ████████ POLICY-001 (787)     │  │
│  │  🚪 Access: 250 │  │  ██████ ACCESS-001 (186)       │  │
│  │  ⚡ Exec: 56    │  │  █████ RECON-002 (114)         │  │
│  │  🔗 C2: 12      │  │  ████ ACCESS-003 (110)         │  │
│  │  💣 Impact: 4   │  │  ███ RECON-003 (87)            │  │
│  │  📋 Policy: 1940│  │  ...                           │  │
│  └─────────────────┘  └─────────────────────────────────┘  │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │  THREAT TIMELINE (Stacked Area)                     │   │
│  │                                                     │   │
│  │     ▲                                               │   │
│  │  2000│         ████████████ Policy                  │   │
│  │     │        ████                                   │   │
│  │  1000│       ██ Recon                               │   │
│  │     │      ██                                       │   │
│  │    0└──────────────────────────────────────────────▶│   │
│  │       00:00  06:00  12:00  18:00  24:00            │   │
│  └─────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
```

### Alert Table with Unified Taxonomy

```
┌──────────────────────────────────────────────────────────────────────────────┐
│ Time     │ Domain        │ Category      │ Source   │ IP          │ Severity │
├──────────────────────────────────────────────────────────────────────────────┤
│ 13:45:22 │ 🔍 Recon      │ RECON-001     │ Suricata │ 192.0.2.1   │ Medium   │
│ 13:44:18 │ 🚪 Access     │ ACCESS-001    │ CrowdSec │ 192.0.2.2   │ High     │
│ 13:42:55 │ 📋 Policy     │ POLICY-001    │ Suricata │ 192.0.2.3   │ Medium   │
│ 13:40:33 │ ⚡ Exec       │ EXEC-003      │ Suricata │ 192.0.2.4   │ Critical │
└──────────────────────────────────────────────────────────────────────────────┘
```

---

## BEISPIEL: CLASSIFICATION WORKFLOW

### Input: Suricata Alert

```json
{
  "signature": "ET SCAN Potential SSH Scan",
  "category": "Attempted Information Leak",
  "classtype": "attempted-recon",
  "severity": "high"
}
```

### Classification Process

1. **Lookup in `threat_source_mapping`**
   - `source_type = 'suricata_classtype'`
   - `source_value = 'attempted-recon'`
   - **Result:** `category_id = 'RECON-001'`

2. **Lookup in `unified_threat_taxonomy`**
   - `category_id = 'RECON-001'`
   - **Result:**
     - `threat_domain = 'RECONNAISSANCE'` (Englisch - Primary)
     - `category_name = 'Network Scanning'`
     - `base_severity = 'low'`
     - `priority = 2`

3. **Severity Resolution**
   - Source severity: `high`
   - Base severity: `low`
   - **Final:** Use `high` (source wins for escalation)

### Output: Unified Alert

```json
{
  "signature": "ET SCAN Potential SSH Scan",
  "source": "suricata",
  "threat_domain": "RECONNAISSANCE",
  "threat_domain_de": "Aufklärung",
  "category_id": "RECON-001",
  "category_name": "Network Scanning",
  "severity": "high",
  "priority": 2,
  "mitre_tactic": "TA0043"
}
```

---

## BENEFITS

### 1. Einheitliche Visualisierung
- **Vor:** Separate charts für Suricata + CrowdSec
- **Nach:** Konsolidiertes Dashboard mit 6 Threat Domains

### 2. Besseres Threat Understanding
- **Vor:** "Misc Attack" (unklar)
- **Nach:** "POLICY-001: Threat Intelligence" (präzise)

### 3. MITRE ATT&CK Alignment
- Direkte Zuordnung zu Taktiken (TA0043, etc.)
- Export zu ATT&CK Navigator
- Compliance Reporting vereinfacht

### 4. Flexible Erweiterbarkeit
- Neue Suricata Rules → Auto-Classification via pattern matching
- Neue CrowdSec Scenarios → Einfache Mapping-Einträge
- Custom Scenarios → Eigene Categories definierbar

### 5. Performance
- Indexed lookups (category_id)
- Pre-computed domain assignments
- Effiziente Aggregation für Dashboards

---

## MAINTENANCE

### Neue Suricata Rules

```sql
-- Pattern-based auto-classification
INSERT INTO threat_source_mapping (source_type, source_value, category_id, pattern_match)
VALUES ('suricata_pattern', 'ET SCAN.*SSH', 'RECON-002', 'ET SCAN.*SSH.*');
```

### Neue CrowdSec Scenarios

```sql
INSERT INTO threat_source_mapping (source_type, source_value, category_id)
VALUES ('crowdsec_scenario', 'crowdsecurity/new-scenario', 'ACCESS-002');
```

### Custom Categories

```sql
-- Add new category
INSERT INTO unified_threat_taxonomy
(threat_domain, category_id, category_name, base_severity, priority, mitre_tactic)
VALUES
('RECONNAISSANCE', 'RECON-005', 'Cloud Service Enumeration', 'medium', 2, 'TA0043');
```

---

## MIGRATION STRATEGY

### Backfill Existing Data

```sql
-- Update suricata_alerts with unified categories
UPDATE suricata_alerts sa
SET
    unified_category_id = tsm.category_id,
    threat_domain = utt.threat_domain
FROM
    threat_source_mapping tsm
    JOIN unified_threat_taxonomy utt ON tsm.category_id = utt.category_id
WHERE
    tsm.source_type = 'suricata_classtype'
    AND tsm.source_value = (
        SELECT classtype
        FROM classification.config
        WHERE category = sa.category
        LIMIT 1
    );

-- Update crowdsec_decisions with unified categories
UPDATE crowdsec_decisions cd
SET
    unified_category_id = tsm.category_id,
    threat_domain = utt.threat_domain
FROM
    threat_source_mapping tsm
    JOIN unified_threat_taxonomy utt ON tsm.category_id = utt.category_id
WHERE
    tsm.source_type = 'crowdsec_scenario'
    AND cd.scenario LIKE tsm.source_value || '%';
```

---

## CONCLUSION

Diese **Unified Threat Taxonomy** bietet:

✅ **Konsistenz** - Einheitliche Kategorisierung über alle Quellen
✅ **Klarheit** - Verständliche 6-Domain Struktur
✅ **Flexibilität** - Einfache Erweiterung für neue Threats
✅ **Compliance** - MITRE ATT&CK Alignment
✅ **Performance** - Optimierte DB-Schema mit Indexes

**Next Steps:**
1. Review und Approval der Taxonomy
2. Database Migration (Phase 1)
3. Backend Implementation (Phase 2)
4. Frontend Integration (Phase 3)
