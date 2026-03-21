# Threat Detection and Intelligence

**Version:** 0.6.2.1
**Last Updated:** October 23, 2025
**Status:** Production Feature
**Compliance:** Enterprise-Grade Security Monitoring

---

## Table of Contents

1. [Overview](#overview)
2. [Architecture](#architecture)
3. [Suricata IDS Integration](#suricata-ids-integration)
4. [CrowdSec Integration](#crowdsec-integration)
5. [Threat Taxonomy](#threat-taxonomy)
6. [Auto-Ban System](#auto-ban-system)
7. [Geo-Blocking](#geo-blocking)
8. [Alert Processing](#alert-processing)
9. [Ban Management](#ban-management)
10. [Dashboard Integration](#dashboard-integration)
11. [File Locations](#file-locations)
12. [API Reference](#api-reference)
13. [Database Schema](#database-schema)
14. [Configuration](#configuration)
15. [Troubleshooting](#troubleshooting)

---

## Overview

The Privycs 2.0 Threat Detection system provides comprehensive network security monitoring by integrating Suricata IDS (Intrusion Detection System) and CrowdSec (Intrusion Prevention System). This combination enables passive threat detection, intelligent decision-making, and automated response to security threats.

### Key Features

- Passive network traffic monitoring with Suricata IDS
- Real-time alert generation from 61,555+ security rules
- Intelligent threat classification with unified taxonomy
- Automated IP ban management via CrowdSec
- Community threat intelligence sharing
- Geo-blocking capabilities
- Auto-ban functionality for critical threats
- Comprehensive audit logging
- Real-time dashboard integration

### System Components

```
Suricata IDS  →  Alert Generation  →  Threat Taxonomy  →  CrowdSec  →  iptables Ban
     ↓                 ↓                     ↓              ↓               ↓
 Traffic           EVE JSON           Classification   Decision      Firewall
 Analysis          Logging            & Mapping        Engine        Enforcement
```

### Related Documentation

- [Platform Overview](PLATFORM_OVERVIEW.md) - System architecture
- [API Reference](API_REFERENCE.md) - Complete API endpoints
- [IPS Analysis](IPS_ANALYSIS.md) - Intrusion Prevention capabilities
- [Security Architecture](SECURITY_ARCHITECTURE.md) - Security design

---

## Architecture

### Component Overview

```
┌─────────────────────────────────────────────────────────────┐
│                    Frontend (Vue 3)                          │
│  - Threat Dashboard                                          │
│  - Alert Visualization                                       │
│  - Ban Management Interface                                  │
│  - Geographic Threat Map                                     │
│  - Real-time Alert Stream                                    │
└─────────────────────────────────────────────────────────────┘
                            │
                            │ HTTP REST API + WebSocket
                            ▼
┌─────────────────────────────────────────────────────────────┐
│                Gateway Service (Go)                          │
│  - Alert Processing Engine                                   │
│  - Threat Taxonomy Classification                            │
│  - CrowdSec Decision Management                              │
│  - Auto-Ban Logic                                            │
│  - Geo-Blocking Rules                                        │
│  - PostgreSQL Database for State                             │
│  - Real-time Alert Broadcasting                              │
└─────────────────────────────────────────────────────────────┘
                            │
                            │ WebSocket Communication
                            │
        ┌───────────────────┼───────────────────┐
        │                   │                   │
        ▼                   ▼                   ▼
┌──────────────┐    ┌──────────────┐    ┌──────────────┐
│  Agent 1     │    │  Agent 2     │    │  Agent N     │
│              │    │              │    │              │
│ Suricata     │    │ Suricata     │    │ Suricata     │
│ IDS          │    │ IDS          │    │ IDS          │
│ - Monitor    │    │ - Monitor    │    │ - Monitor    │
│ - EVE Log    │    │ - EVE Log    │    │ - EVE Log    │
│              │    │              │    │              │
│ CrowdSec     │    │ CrowdSec     │    │ CrowdSec     │
│ Bouncer      │    │ Bouncer      │    │ Bouncer      │
│ - iptables   │    │ - iptables   │    │ - iptables   │
│ - Decisions  │    │ - Decisions  │    │ - Decisions  │
└──────────────┘    └──────────────┘    └──────────────┘
```

### Data Flow

**Alert Flow (Suricata):**
```
1. Network packet arrives at monitored interface
2. Suricata analyzes packet against 61,555+ rules
3. If match found, alert generated in eve.json
4. Agent monitors eve.json (tail -f behavior)
5. Agent parses alert and sends to Gateway via WebSocket
6. Gateway classifies alert using threat taxonomy
7. Gateway stores alert in database
8. If critical/high severity, triggers auto-ban check
9. Gateway broadcasts alert to Frontend via WebSocket
10. Dashboard displays alert in real-time
```

**Ban Flow (CrowdSec):**
```
1. CrowdSec scenario detects attack pattern (e.g., SSH brute force)
2. CrowdSec creates ban decision
3. Agent monitors CrowdSec decisions (cscli decisions list)
4. Agent sends decision to Gateway via WebSocket
5. Gateway stores decision in database
6. Gateway broadcasts decision to all agents
7. Agents apply iptables ban rules locally
8. Banned IP blocked at firewall level
9. Decision expires automatically or manually removed
```

---

## Suricata IDS Integration

### Suricata Overview

Suricata is a high-performance Network IDS, IPS, and Network Security Monitoring engine.

**Key capabilities:**
- Protocol detection and analysis
- File extraction and analysis
- HTTP logging and analysis
- TLS/SSL certificate logging
- DNS query logging
- SSH, SMTP, FTP protocol analysis
- Signature-based detection (61,555+ rules)
- Anomaly detection

### EVE JSON Log Format

Suricata logs events in EVE (Extensible Event Format) JSON.

**EVE log location:** `/var/log/suricata/eve.json`

**Event types:**
- `alert` - Security alert from rule match
- `stats` - Performance statistics
- `http` - HTTP transaction logs
- `dns` - DNS query logs
- `tls` - TLS/SSL connection logs
- `ssh` - SSH connection logs
- `flow` - Network flow logs
- `fileinfo` - File extraction metadata

### Alert Event Structure

```json
{
  "timestamp": "2025-10-23T12:00:00.123456+0000",
  "flow_id": 1234567890,
  "in_iface": "eth0",
  "event_type": "alert",
  "src_ip": "192.0.2.10",
  "src_port": 54321,
  "dest_ip": "10.0.0.5",
  "dest_port": 22,
  "proto": "TCP",
  "alert": {
    "action": "allowed",
    "gid": 1,
    "signature_id": 2001219,
    "rev": 20,
    "signature": "ET SCAN Potential SSH Scan",
    "category": "Attempted Information Leak",
    "severity": 2
  },
  "payload_printable": "SSH-2.0-OpenSSH_7.4\\r\\n"
}
```

### Alert Severity Mapping

**Suricata severity levels (1-4):**
```
1 = Critical (highest priority)
2 = High
3 = Medium
4 = Low
```

**Privycs severity mapping:**
```
Suricata 1-2 → critical/high (forwarded to Gateway)
Suricata 3   → medium (filtered locally)
Suricata 4   → low (filtered locally)
```

### Agent-Side Alert Processing

**File:** `cmd/agent/suricata_reporter.go`

**Process:**
1. Monitor `/var/log/suricata/eve.json` (tail -f behavior)
2. Parse JSON events line-by-line
3. Filter alerts by severity (only high/critical forwarded)
4. Batch alerts (10 alerts or 5 seconds)
5. Send batch to Gateway via WebSocket
6. Track file position for resume after restart

**Alert filtering logic:**
```go
// Only send high and critical alerts to Gateway
func (r *SuricataReporter) handleAlertEvent(alert map[string]interface{}) {
    severity := r.extractSeverity(alert)

    if severity != "high" && severity != "critical" {
        // Log locally but don't send to Gateway
        log.Printf("[ALERT-FILTERED] Suricata: %s (severity=%s)",
            signature, severity)
        return
    }

    // Add to buffer and send to Gateway
    r.alertBuffer = append(r.alertBuffer, alert)

    if len(r.alertBuffer) >= 10 {
        r.flushAlertBuffer()
    }
}
```

### Gateway-Side Alert Processing

**File:** `cmd/gateway/suricata_websocket_handler.go`

**Process:**
1. Receive alert from Agent via WebSocket
2. Validate alert structure
3. Classify using threat taxonomy
4. Store in database
5. Check auto-ban criteria
6. Broadcast to Frontend via WebSocket

**Taxonomy classification:**
```go
func (g *Gateway) classifyAlert(alert SuricataAlert) string {
    // Query taxonomy mapping
    var categoryID string
    err := g.db.QueryRow(`
        SELECT category_id
        FROM suricata_taxonomy_mapping
        WHERE suricata_classtype = $1
        AND is_active = TRUE
    `, alert.Category).Scan(&categoryID)

    if err != nil {
        // Fallback to generic classification
        return "UNKNOWN"
    }

    return categoryID
}
```

### Ruleset Management

**Default rulesets:**
- Emerging Threats Open (ET Open)
- Suricata-specific rules
- Community-contributed rules

**Ruleset locations:**
```
/var/lib/suricata/rules/
├── suricata.rules           # Main ruleset
├── emerging-*.rules          # Emerging Threats categories
└── custom.rules              # User-defined rules
```

**Rule update process:**
```bash
# Update rulesets via suricata-update
sudo suricata-update

# Reload Suricata with new rules (no downtime)
sudo suricatasc -c reload-rules

# Verify rule count
sudo suricatasc -c ruleset-stats
```

**Agent-side rule updates:**
1. Gateway sends `update_suricata_rules` command
2. Agent executes `suricata-update`
3. Agent reloads Suricata service
4. Agent reports new rule count to Gateway

---

## CrowdSec Integration

### CrowdSec Overview

CrowdSec is a collaborative IPS that analyzes visitor behavior and provides an adapted response to attacks.

**Key capabilities:**
- Log parsing and behavior analysis
- Attack scenario detection
- Collaborative threat intelligence
- Automatic and manual ban decisions
- Ban expiry management
- Bouncer integration (iptables, nginx, etc.)

### Architecture Components

**Local API (LAPI):**
- Decision engine
- Alert database
- Scenario processing
- Bouncer communication

**Bouncer:**
- Enforcement component
- Reads decisions from LAPI
- Applies iptables rules
- Synchronizes with Gateway

**Central API (CAPI):**
- Community threat intelligence
- Crowdsourced IP reputation
- Block list sharing

### Decision Types

**Ban:**
```yaml
Type: ban
Effect: Block all traffic from IP
Duration: Configurable (default: 4 hours)
Enforcement: iptables DROP rule
Use case: Confirmed malicious activity
```

**Captcha:**
```yaml
Type: captcha
Effect: Challenge user with CAPTCHA
Duration: Until passed
Enforcement: HTTP bouncer (nginx, etc.)
Use case: Suspected bot activity
```

**Throttle:**
```yaml
Type: throttle
Effect: Rate limit requests
Duration: Configurable
Enforcement: HTTP bouncer
Use case: Aggressive scraping
```

### Scenario Detection

**Common scenarios:**
```
crowdsecurity/ssh-bf              - SSH brute force
crowdsecurity/http-bf-wordpress   - WordPress login brute force
crowdsecurity/http-crawl-non_statics - Aggressive crawling
crowdsecurity/http-probing        - Web vulnerability scanning
crowdsecurity/http-bad-user-agent - Malicious user agents
firewallservices/pf-scan-multi_ports - Port scanning
```

**Custom Suricata scenario:**
```yaml
# /etc/crowdsec/scenarios/suricata-critical.yaml
type: trigger
name: privycs/suricata-critical-ban
description: Auto-ban IPs triggering critical Suricata alerts
filter: evt.Meta.log_type == 'suricata_alert' && evt.Meta.severity == 'critical'
blackhole: 4h
labels:
  remediation: true
  service: suricata
```

### Agent-Side Decision Monitoring

**File:** `cmd/agent/crowdsec_reporter.go`

**Full sync approach:**
```go
func (r *CrowdSecReporter) syncDecisions() {
    // Get all active decisions from CrowdSec
    cmd := exec.Command("sudo", "cscli", "decisions", "list", "-o", "json", "--limit", "0")
    output, err := cmd.CombinedOutput()

    // Parse decisions
    var decisionsData []map[string]interface{}
    json.Unmarshal(output, &decisionsData)

    // Send full sync to Gateway
    fullSyncMsg := GatewayMessage{
        Type: "crowdsec_decisions_full_sync",
        Data: map[string]interface{}{
            "decisions": allDecisions,
            "total": len(allDecisions),
        },
    }

    r.agent.SendMessage(fullSyncMsg)
}
```

**Metrics collection:**
```go
func (r *CrowdSecReporter) collectMetrics() map[string]interface{} {
    return map[string]interface{}{
        "total_decisions":    getTotalDecisions(),
        "active_bans":        getBanCount(),
        "ssh_bruteforce":     getScenarioCount("ssh-bf"),
        "http_scan":          getScenarioCount("http-scan"),
        "collections_count":  getCollectionsCount(),
        "scenarios_count":    getScenariosCount(),
    }
}
```

### Gateway-Side Decision Management

**File:** `cmd/gateway/crowdsec_repository.go`

**Decision reconciliation:**
```go
func (r *CrowdSecRepository) ReconcileDecisions(agentID string, incomingDecisions []Decision) {
    // Get existing decisions for agent
    existingDecisions := r.GetAgentDecisions(agentID)

    // Find decisions to add (in incoming, not in existing)
    toAdd := findNewDecisions(incomingDecisions, existingDecisions)

    // Find decisions to remove (in existing, not in incoming)
    toRemove := findExpiredDecisions(existingDecisions, incomingDecisions)

    // Apply changes
    for _, decision := range toAdd {
        r.AddDecision(decision)
    }

    for _, decision := range toRemove {
        r.MarkDecisionExpired(decision.ID)
    }
}
```

---

## Threat Taxonomy

### Taxonomy Overview

The unified threat taxonomy provides consistent classification across Suricata alerts, CrowdSec scenarios, and threat intelligence feeds.

**Taxonomy structure:**
```
Level 1: Threat Domain (6 domains)
    ↓
Level 2: Category (48+ categories)
    ↓
Level 3: Sub-Category (future expansion)
    ↓
Level 4: Specific Indicators (Suricata/CrowdSec mappings)
```

### Six Threat Domains

#### 1. RECONNAISSANCE
```yaml
Description: Information gathering and network mapping
Icon: 🔍
Categories:
  - RECON-001: Network Scanning
  - RECON-002: Port Scanning
  - RECON-003: Service Enumeration
  - RECON-004: Vulnerability Scanning
  - RECON-005: DNS Reconnaissance
  - RECON-006: OS Fingerprinting
MITRE Tactic: TA0043 (Reconnaissance)
Severity: Low to Medium
```

**Example Suricata mappings:**
- `ET SCAN Potential SSH Scan` → RECON-001
- `ET SCAN Suspicious inbound to mySQL port` → RECON-002
- `ET SCAN NMAP -sS window` → RECON-001

#### 2. UNAUTHORIZED ACCESS
```yaml
Description: Authentication attacks and unauthorized entry
Icon: 🔐
Categories:
  - ACCESS-001: Brute Force Attack (SSH)
  - ACCESS-002: Brute Force Attack (HTTP)
  - ACCESS-003: Brute Force Attack (FTP)
  - ACCESS-004: Credential Stuffing
  - ACCESS-005: Default Credentials
  - ACCESS-006: SQL Injection
  - ACCESS-007: Command Injection
  - ACCESS-008: Authentication Bypass
MITRE Tactic: TA0001 (Initial Access)
Severity: High to Critical
```

**Example CrowdSec mappings:**
- `crowdsecurity/ssh-bf` → ACCESS-001
- `crowdsecurity/http-bf-wordpress` → ACCESS-002
- `crowdsecurity/ftp-bf` → ACCESS-003

#### 3. EXECUTION & EXPLOITATION
```yaml
Description: Code execution and vulnerability exploitation
Icon: ⚡
Categories:
  - EXEC-001: Remote Code Execution (RCE)
  - EXEC-002: Buffer Overflow
  - EXEC-003: Zero-Day Exploitation
  - EXEC-004: CVE Exploitation (Known Vulns)
  - EXEC-005: Malicious File Upload
  - EXEC-006: Script Injection (XSS)
  - EXEC-007: Deserialization Attack
MITRE Tactic: TA0002 (Execution)
Severity: Critical
```

**Example Suricata mappings:**
- `ET EXPLOIT Apache Struts RCE` → EXEC-001
- `ET WEB_SERVER PHP Code Injection` → EXEC-001
- `ET CURRENT_EVENTS CVE-2023-XXXXX` → EXEC-004

#### 4. COMMAND & CONTROL
```yaml
Description: Malware communication and botnet activity
Icon: 🤖
Categories:
  - C2-001: Botnet Traffic
  - C2-002: Trojan Communication
  - C2-003: Backdoor Connection
  - C2-004: Tunneling Protocol Abuse
  - C2-005: DNS Tunneling
  - C2-006: Encrypted C2 Channel
MITRE Tactic: TA0011 (Command and Control)
Severity: High to Critical
```

**Example Suricata mappings:**
- `ET MALWARE Known Botnet Traffic` → C2-001
- `ET TROJAN Observed Malicious SSL Cert` → C2-002
- `ET DNS Query to Known C2 Domain` → C2-005

#### 5. EXFILTRATION & IMPACT
```yaml
Description: Data theft and destructive operations
Icon: 💥
Categories:
  - EXFIL-001: Large Data Transfer
  - EXFIL-002: Sensitive File Access
  - EXFIL-003: Database Dump
  - IMPACT-001: Ransomware Activity
  - IMPACT-002: Data Destruction
  - IMPACT-003: Denial of Service (DoS)
  - IMPACT-004: Distributed DoS (DDoS)
MITRE Tactic: TA0010 (Exfiltration), TA0040 (Impact)
Severity: Critical
```

**Example Suricata mappings:**
- `ET POLICY Outbound Large Data Transfer` → EXFIL-001
- `ET DOS Potential DDoS Attack` → IMPACT-004
- `ET INFO Ransomware File Extension Detected` → IMPACT-001

#### 6. POLICY & REPUTATION
```yaml
Description: Policy violations and reputation-based blocks
Icon: 📋
Categories:
  - POLICY-001: Tor Exit Node
  - POLICY-002: VPN/Proxy Usage
  - POLICY-003: Geo-IP Block
  - POLICY-004: Known Bad Reputation
  - POLICY-005: Blacklisted IP/Domain
  - POLICY-006: Cryptocurrency Mining
  - POLICY-007: P2P Traffic
MITRE Tactic: N/A (Policy enforcement)
Severity: Low to Medium
```

**Example CrowdSec mappings:**
- `crowdsec/tor-exit-node` → POLICY-001
- `crowdsec/blacklisted-ip` → POLICY-005

### Taxonomy Database Tables

**Core taxonomy table:**
```sql
CREATE TABLE unified_threat_taxonomy (
    id SERIAL PRIMARY KEY,
    threat_domain VARCHAR(50) NOT NULL,
    category_id VARCHAR(20) NOT NULL UNIQUE,
    category_name VARCHAR(100) NOT NULL,
    severity VARCHAR(20) NOT NULL,
    priority INTEGER NOT NULL,
    mitre_tactic_id VARCHAR(10),
    mitre_technique_id VARCHAR(10),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
```

**Suricata mapping table:**
```sql
CREATE TABLE suricata_taxonomy_mapping (
    id SERIAL PRIMARY KEY,
    suricata_classtype VARCHAR(100) NOT NULL UNIQUE,
    category_id VARCHAR(20) NOT NULL,
    confidence_score DECIMAL(3,2) DEFAULT 1.0,
    FOREIGN KEY (category_id) REFERENCES unified_threat_taxonomy(category_id)
);
```

**CrowdSec mapping table:**
```sql
CREATE TABLE crowdsec_taxonomy_mapping (
    id SERIAL PRIMARY KEY,
    crowdsec_scenario VARCHAR(200) NOT NULL UNIQUE,
    category_id VARCHAR(20) NOT NULL,
    confidence_score DECIMAL(3,2) DEFAULT 1.0,
    FOREIGN KEY (category_id) REFERENCES unified_threat_taxonomy(category_id)
);
```

### MITRE ATT&CK Mapping

**Integrated MITRE tactics:**
```
TA0043 - Reconnaissance
TA0001 - Initial Access
TA0002 - Execution
TA0003 - Persistence
TA0004 - Privilege Escalation
TA0011 - Command and Control
TA0010 - Exfiltration
TA0040 - Impact
```

**Taxonomy query with MITRE:**
```sql
SELECT
    threat_domain,
    category_name,
    severity,
    mitre_tactic_id,
    mitre_tactic_name,
    mitre_technique_id
FROM unified_threat_taxonomy
WHERE category_id = 'ACCESS-001';

-- Result:
-- UNAUTHORIZED ACCESS | Brute Force Attack (SSH) | high | TA0001 | Initial Access | T1110
```

---

## Auto-Ban System

### Auto-Ban Overview

The auto-ban system automatically blocks IPs that trigger critical Suricata alerts or match specific attack patterns.

**Trigger conditions:**
1. Critical severity Suricata alert
2. Multiple high-severity alerts from same IP (threshold)
3. Known malicious pattern (malware, exploit)
4. Reputation-based blacklist match

### Auto-Ban Flow

**Process:**
```
1. Suricata alert received by Gateway
2. Alert classified using threat taxonomy
3. Check if alert matches auto-ban criteria
4. If match:
   a. Create CrowdSec decision (manual type)
   b. Store decision in database
   c. Send decision to all agents via WebSocket
   d. Agents apply iptables ban
   e. Log auto-ban event for audit
5. Ban expires after configured duration
```

**Implementation:**
```go
// cmd/gateway/suricata_autoban_service.go

func (s *AutoBanService) CheckAndBan(alert SuricataAlert) {
    // Check if auto-ban enabled
    if !s.isAutoBanEnabled() {
        return
    }

    // Check severity threshold
    if alert.Severity != "critical" {
        return
    }

    // Check category patterns
    if s.matchesAutoBanPattern(alert.CategoryID) {
        s.createBanDecision(alert.SourceIP, alert.CategoryID, "4h")
    }
}

func (s *AutoBanService) createBanDecision(ip, reason, duration string) {
    decision := CrowdSecDecision{
        IP: ip,
        Type: "ban",
        Reason: reason,
        Duration: duration,
        Origin: "suricata-autoban",
        Scenario: "privycs/suricata-critical-ban",
    }

    // Store in database
    s.repo.AddDecision(decision)

    // Broadcast to all agents
    s.gateway.BroadcastDecision(decision)

    // Log event
    log.Printf("[AUTOBAN] Banned %s for %s (duration: %s)", ip, reason, duration)
}
```

### Auto-Ban Configuration

**Gateway configuration:**
```yaml
# /etc/privycs/gateway.yaml
threat_detection:
  auto_ban:
    enabled: true
    duration: 4h
    severity_threshold: critical
    categories:
      - EXEC-001  # RCE
      - EXEC-004  # CVE Exploitation
      - C2-001    # Botnet Traffic
      - C2-002    # Trojan Communication
      - IMPACT-001 # Ransomware
```

**Threshold-based auto-ban:**
```yaml
threat_detection:
  auto_ban_threshold:
    enabled: true
    window: 5m
    threshold: 10
    severity: high
    action: ban_4h
```

**Behavior:**
- If same IP triggers 10+ high-severity alerts in 5 minutes
- Automatically ban IP for 4 hours
- Alert administrator via notification

### Whitelist Management

**Whitelist prevents auto-ban for trusted IPs:**
```sql
CREATE TABLE autoban_whitelist (
    id SERIAL PRIMARY KEY,
    ip_address INET NOT NULL UNIQUE,
    cidr_range CIDR,
    reason TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(255)
);

-- Add whitelist entry
INSERT INTO autoban_whitelist (ip_address, reason, created_by)
VALUES ('10.0.0.5', 'Internal security scanner', 'admin@example.com');
```

**Whitelist check:**
```go
func (s *AutoBanService) isWhitelisted(ip string) bool {
    var count int
    err := s.db.QueryRow(`
        SELECT COUNT(*) FROM autoban_whitelist
        WHERE ip_address = $1 OR $1 << cidr_range
    `, ip).Scan(&count)

    return count > 0
}
```

---

## Geo-Blocking

### Geo-Blocking Overview

Geo-blocking allows blocking traffic from specific countries based on GeoIP lookups.

**Use cases:**
- Block traffic from high-risk countries
- Compliance with regional restrictions
- Reduce attack surface
- Prevent credential stuffing from foreign IPs

### GeoIP Database

**Database:** MaxMind GeoLite2-Country

**Installation:**
```bash
# Install geoipupdate tool
sudo apt install geoipupdate

# Configure MaxMind account
sudo nano /etc/GeoIP.conf
# Add AccountID and LicenseKey

# Download database
sudo geoipupdate

# Database location
/usr/share/GeoIP/GeoLite2-Country.mmdb
```

### Geo-Blocking Configuration

**Agent configuration:**
```yaml
# /etc/privycs/agent.yaml
crowdsec:
  geo_blocking:
    enabled: true
    mode: blacklist  # or whitelist
    countries:
      - CN  # China
      - RU  # Russia
      - KP  # North Korea
      - IR  # Iran
    whitelist_local: true  # Always allow RFC1918
```

**CrowdSec scenario:**
```yaml
# /etc/crowdsec/scenarios/geo-block.yaml
type: trigger
name: privycs/geo-block
description: Block traffic from blocked countries
filter: |
  evt.Meta.country in ['CN', 'RU', 'KP', 'IR'] &&
  !evt.Meta.ip_is_private
blackhole: 24h
labels:
  remediation: true
  service: geo-blocking
```

### Geo-Lookup Integration

**Agent-side lookup:**
```go
import "github.com/oschwald/geoip2-golang"

func lookupCountry(ip string) (string, error) {
    db, err := geoip2.Open("/usr/share/GeoIP/GeoLite2-Country.mmdb")
    if err != nil {
        return "", err
    }
    defer db.Close()

    record, err := db.Country(net.ParseIP(ip))
    if err != nil {
        return "", err
    }

    return record.Country.IsoCode, nil
}
```

**Gateway API:**
```go
// GET /api/v1/threats/geoip/{ip}
func (g *Gateway) HandleGeoIPLookup(w http.ResponseWriter, r *http.Request) {
    ip := mux.Vars(r)["ip"]

    country, err := g.geoIPService.Lookup(ip)
    if err != nil {
        http.Error(w, "Lookup failed", http.StatusInternalServerError)
        return
    }

    response := map[string]interface{}{
        "ip": ip,
        "country_code": country.IsoCode,
        "country_name": country.Name,
        "is_blocked": g.isCountryBlocked(country.IsoCode),
    }

    json.NewEncoder(w).Encode(response)
}
```

### Dashboard Geo-Visualization

**Frontend:** `frontend/src/views/threats/ThreatMap.vue`

**Features:**
- Interactive world map (Leaflet.js)
- Color-coded countries by threat level
- Real-time alert markers
- Clickable regions for details
- Country-specific statistics

**Data aggregation:**
```sql
-- Get threat count by country (last 24 hours)
SELECT
    country_code,
    COUNT(*) as alert_count,
    COUNT(DISTINCT source_ip) as unique_ips,
    MAX(severity) as max_severity
FROM suricata_alerts
WHERE timestamp > NOW() - INTERVAL '24 hours'
GROUP BY country_code
ORDER BY alert_count DESC
LIMIT 50;
```

---

## Alert Processing

### Alert Lifecycle

```
1. Detection (Suricata)
   ↓
2. Transmission (Agent → Gateway)
   ↓
3. Classification (Threat Taxonomy)
   ↓
4. Storage (PostgreSQL)
   ↓
5. Analysis (Auto-Ban Check)
   ↓
6. Broadcast (WebSocket → Frontend)
   ↓
7. Display (Dashboard)
   ↓
8. Retention (90 days)
```

### Alert Deduplication

**Problem:** Same alert repeated many times (e.g., port scan)

**Solution:** Alert aggregation
```sql
-- Aggregate identical alerts in 5-minute windows
SELECT
    signature,
    source_ip,
    dest_ip,
    COUNT(*) as count,
    MIN(timestamp) as first_seen,
    MAX(timestamp) as last_seen,
    AVG(severity_numeric) as avg_severity
FROM suricata_alerts
WHERE timestamp > NOW() - INTERVAL '5 minutes'
GROUP BY signature, source_ip, dest_ip
HAVING COUNT(*) > 1;
```

**Aggregated alert format:**
```json
{
  "alert_type": "aggregated",
  "signature": "ET SCAN Potential SSH Scan",
  "source_ip": "192.0.2.10",
  "count": 127,
  "first_seen": "2025-10-23T12:00:00Z",
  "last_seen": "2025-10-23T12:04:30Z",
  "representative_alert_id": "alert-uuid-123"
}
```

### Alert Enrichment

**Enrichment data added by Gateway:**
```
1. GeoIP lookup (country, city, ASN)
2. Threat taxonomy classification
3. MITRE ATT&CK mapping
4. Historical context (repeat offender?)
5. Reputation score (from threat intel feeds)
6. Related alerts (same IP, same campaign)
```

**Enriched alert example:**
```json
{
  "alert_id": "alert-uuid-123",
  "signature": "ET MALWARE Known Botnet Traffic",
  "source_ip": "198.51.100.10",
  "dest_ip": "10.0.0.5",
  "severity": "critical",
  "taxonomy": {
    "domain": "COMMAND & CONTROL",
    "category_id": "C2-001",
    "category_name": "Botnet Traffic",
    "mitre_tactic": "TA0011",
    "mitre_technique": "T1071"
  },
  "geoip": {
    "country": "RU",
    "country_name": "Russia",
    "city": "Moscow",
    "asn": "AS12345",
    "org": "Example Hosting Ltd"
  },
  "reputation": {
    "score": 95,
    "sources": ["AbuseIPDB", "AlienVault OTX"],
    "first_seen": "2025-09-15",
    "last_activity": "2025-10-22"
  },
  "context": {
    "repeat_offender": true,
    "previous_alerts": 42,
    "related_campaign": "Operation XYZ"
  }
}
```

### Alert Filtering

**Frontend filtering options:**
```
- Severity: critical, high, medium, low
- Domain: All 6 threat domains
- Category: Specific categories
- Source IP: Filter by IP/CIDR
- Destination IP: Filter by IP/CIDR
- Time range: Last hour, 24h, 7d, 30d, custom
- Agent: Specific agent or all agents
- Status: Active, acknowledged, resolved
```

**Backend filter query:**
```sql
SELECT * FROM suricata_alerts
WHERE
    ($1::text IS NULL OR severity = $1) AND
    ($2::text IS NULL OR category_id = $2) AND
    ($3::inet IS NULL OR source_ip = $3) AND
    ($4::timestamptz IS NULL OR timestamp >= $4) AND
    ($5::timestamptz IS NULL OR timestamp <= $5) AND
    ($6::text IS NULL OR agent_id = $6)
ORDER BY timestamp DESC
LIMIT 100;
```

---

## Ban Management

### Manual Ban Operations

**Add manual ban:**
```bash
# Via cscli on agent
sudo cscli decisions add --ip 192.0.2.10 --duration 24h --reason "Manual investigation"

# Via Privycs API
POST /api/v1/crowdsec/decisions
{
  "ip_address": "192.0.2.10",
  "type": "ban",
  "duration": "24h",
  "reason": "Manual investigation",
  "scope": "Ip"
}
```

**Remove ban:**
```bash
# Via cscli on agent
sudo cscli decisions delete --ip 192.0.2.10

# Via Privycs API
DELETE /api/v1/crowdsec/decisions/{decision_id}
```

**List active bans:**
```bash
# Via cscli on agent
sudo cscli decisions list

# Via Privycs API
GET /api/v1/crowdsec/decisions?status=active
```

### Ban Expiry Management

**Automatic expiry:**
```go
// Background job runs every minute
func (r *CrowdSecRepository) ExpireOldDecisions() {
    _, err := r.db.Exec(`
        UPDATE crowdsec_decisions
        SET is_active = FALSE,
            expired_at = NOW()
        WHERE is_active = TRUE
          AND expires_at < NOW()
    `)

    if err != nil {
        log.Printf("[ERROR] Failed to expire decisions: %v", err)
    }
}
```

**Manual expiry extension:**
```sql
-- Extend decision expiry by 24 hours
UPDATE crowdsec_decisions
SET expires_at = expires_at + INTERVAL '24 hours'
WHERE decision_id = 'decision-uuid-123';
```

### Ban Synchronization

**Full sync mechanism:**
```
Every 60 seconds:
1. Agent queries CrowdSec: cscli decisions list -o json --limit 0
2. Agent sends full list to Gateway
3. Gateway compares with database
4. Gateway identifies new decisions (add)
5. Gateway identifies removed decisions (expire)
6. Gateway broadcasts changes to all other agents
7. Agents apply iptables changes
```

**Conflict resolution:**
```
If decision exists in CrowdSec but not in database:
  → Add to database (trust agent as source of truth)

If decision exists in database but not in CrowdSec:
  → Mark as expired in database (CrowdSec has removed it)

If decision exists in both but attributes differ:
  → Update database with CrowdSec values
```

### iptables Integration

**Ban enforcement via iptables:**
```bash
# Add ban rule
sudo iptables -I INPUT -s 192.0.2.10 -j DROP
sudo iptables -I FORWARD -s 192.0.2.10 -j DROP

# Remove ban rule
sudo iptables -D INPUT -s 192.0.2.10 -j DROP
sudo iptables -D FORWARD -s 192.0.2.10 -j DROP

# List banned IPs
sudo iptables -L INPUT -v -n | grep DROP
```

**ipset mode (performance optimization):**
```bash
# Create ipset for CrowdSec bans
sudo ipset create crowdsec-blacklists hash:ip timeout 0

# Add IP to ipset
sudo ipset add crowdsec-blacklists 192.0.2.10

# iptables rule using ipset
sudo iptables -I INPUT -m set --match-set crowdsec-blacklists src -j DROP

# List ipset members
sudo ipset list crowdsec-blacklists
```

---

## Dashboard Integration

### Real-Time Alert Stream

**Frontend:** `frontend/src/views/threats/AlertStream.vue`

**Features:**
- Live alert feed (WebSocket)
- Auto-scroll and pause controls
- Severity color coding
- Expandable alert details
- Quick actions (ban IP, whitelist, investigate)

**WebSocket subscription:**
```javascript
// frontend/src/composables/useAlertStream.js
export function useAlertStream() {
  const alerts = ref([])

  onMounted(() => {
    websocket.on('suricata_alert', (alert) => {
      alerts.value.unshift(alert)

      // Keep only last 100 alerts
      if (alerts.value.length > 100) {
        alerts.value.pop()
      }
    })
  })

  return { alerts }
}
```

### Threat Statistics

**Dashboard widgets:**
```
1. Total Alerts (last 24h)
2. Critical Alerts Count
3. Active Bans Count
4. Top Threat Categories (pie chart)
5. Alert Timeline (line chart)
6. Top Attacker IPs (table)
7. Geographic Distribution (world map)
8. MITRE ATT&CK Coverage (heatmap)
```

**Statistics API:**
```
GET /api/v1/threats/statistics?period=24h

Response:
{
  "period": "24h",
  "total_alerts": 1523,
  "critical_alerts": 12,
  "high_alerts": 145,
  "medium_alerts": 876,
  "low_alerts": 490,
  "active_bans": 38,
  "unique_source_ips": 247,
  "top_categories": [
    {"category": "Network Scanning", "count": 512},
    {"category": "Brute Force Attack (SSH)", "count": 289},
    {"category": "Web Vulnerability Scan", "count": 156}
  ],
  "top_attacker_ips": [
    {"ip": "192.0.2.10", "country": "CN", "alert_count": 127},
    {"ip": "198.51.100.20", "country": "RU", "alert_count": 89}
  ]
}
```

### Alert Details View

**Frontend:** `frontend/src/views/threats/AlertDetail.vue`

**Displays:**
- Full alert JSON
- Taxonomy classification
- MITRE ATT&CK details
- GeoIP information
- Packet payload (if available)
- Related alerts from same IP
- Timeline visualization
- Recommended actions

**Actions available:**
- Ban source IP
- Whitelist source IP
- Mark as false positive
- Create firewall rule
- Export as PCAP
- Share with threat intelligence

---

## File Locations

### Backend Files

**Gateway Service:**
```
cmd/gateway/
├── suricata_websocket_handler.go        # Alert processing
├── suricata_repository.go               # Database operations
├── suricata_autoban_service.go          # Auto-ban logic
├── suricata_types.go                    # Type definitions
├── crowdsec_repository.go               # Decision management
├── crowdsec_api_agent_http.go           # Agent HTTP API
├── crowdsec_api_admin_http.go           # Admin HTTP API
├── taxonomy_repository.go               # Taxonomy queries
└── taxonomy_api_handlers.go             # Taxonomy API
```

**Agent Service:**
```
cmd/agent/
├── suricata_reporter.go                 # Alert monitoring
├── suricata_reporter_helpers.go         # Helper functions
├── suricata_commands.go                 # Suricata control
├── suricata_config_manager.go           # Configuration
├── crowdsec_reporter.go                 # Decision monitoring
├── crowdsec_commands.go                 # CrowdSec control
└── crowdsec_parser_writer.go            # Decision parsing
```

### Frontend Files

```
frontend/src/
├── views/
│   └── threats/
│       ├── AlertStream.vue              # Live alert feed
│       ├── AlertDetail.vue              # Alert details
│       ├── BanManagement.vue            # Ban management
│       ├── ThreatMap.vue                # Geographic visualization
│       └── ThreatDashboard.vue          # Overview dashboard
├── services/
│   ├── threatApi.ts                     # Threat API client
│   └── crowdsecApi.ts                   # CrowdSec API client
└── composables/
    └── useAlertStream.js                # Alert stream composable
```

### Configuration Files

**Suricata Configuration:**
```
/etc/suricata/
├── suricata.yaml                        # Main configuration
├── threshold.config                     # Alert thresholds
├── classification.config                # Alert classifications
└── rules/
    ├── suricata.rules                   # Rule files
    └── local.rules                      # Custom rules
```

**CrowdSec Configuration:**
```
/etc/crowdsec/
├── config.yaml                          # Main configuration
├── acquis.yaml                          # Log sources
├── profiles.yaml                        # Decision profiles
├── scenarios/                           # Scenario definitions
│   └── suricata-critical.yaml
├── parsers/                             # Log parsers
└── collections/                         # Installed collections
```

### Log Files

```
/var/log/
├── suricata/
│   ├── eve.json                         # EVE JSON log (primary)
│   ├── fast.log                         # Fast alert log
│   ├── stats.log                        # Performance stats
│   └── suricata.log                     # Suricata daemon log
├── crowdsec/
│   └── crowdsec.log                     # CrowdSec log
└── privycs/
    ├── gateway.log                      # Gateway log
    └── agent.log                        # Agent log
```

---

## API Reference

### Threat Alert Endpoints

```
GET    /api/v1/threats/alerts
       List threat alerts with filtering

GET    /api/v1/threats/alerts/{id}
       Get specific alert details

POST   /api/v1/threats/alerts/{id}/acknowledge
       Mark alert as acknowledged

POST   /api/v1/threats/alerts/{id}/resolve
       Mark alert as resolved

GET    /api/v1/threats/statistics
       Get threat statistics

GET    /api/v1/threats/timeline
       Get alert timeline data

GET    /api/v1/threats/geoip/{ip}
       Lookup GeoIP information for IP
```

### CrowdSec Decision Endpoints

```
GET    /api/v1/crowdsec/decisions
       List active ban decisions

POST   /api/v1/crowdsec/decisions
       Create manual ban decision

DELETE /api/v1/crowdsec/decisions/{id}
       Remove ban decision

GET    /api/v1/crowdsec/decisions/{id}
       Get decision details

POST   /api/v1/crowdsec/decisions/{id}/extend
       Extend decision expiry

GET    /api/v1/crowdsec/metrics
       Get CrowdSec metrics
```

### Taxonomy Endpoints

```
GET    /api/v1/taxonomy/domains
       List all threat domains

GET    /api/v1/taxonomy/categories
       List all categories

GET    /api/v1/taxonomy/categories/{id}
       Get category details with mappings

GET    /api/v1/taxonomy/mitre
       Get MITRE ATT&CK mappings
```

### Suricata Control Endpoints

```
POST   /api/v1/suricata/{agentId}/update-rules
       Update Suricata rulesets

POST   /api/v1/suricata/{agentId}/reload
       Reload Suricata service

GET    /api/v1/suricata/{agentId}/status
       Get Suricata status

POST   /api/v1/suricata/{agentId}/config
       Update Suricata configuration
```

### WebSocket Messages

**Alert message (Agent → Gateway):**
```json
{
  "type": "suricata_alert",
  "agent_id": "agent-uuid-123",
  "timestamp": "2025-10-23T12:00:00Z",
  "data": {
    "alert_id": "suricata-20251023120000-1234567890",
    "signature": "ET SCAN Potential SSH Scan",
    "source_ip": "192.0.2.10",
    "dest_ip": "10.0.0.5",
    "severity": "high",
    "category": "Attempted Information Leak"
  }
}
```

**Decision sync message (Agent → Gateway):**
```json
{
  "type": "crowdsec_decisions_full_sync",
  "agent_id": "agent-uuid-123",
  "timestamp": "2025-10-23T12:00:00Z",
  "data": {
    "decisions": [
      {
        "decision_id": "12345",
        "ip_address": "192.0.2.10",
        "decision_type": "ban",
        "origin": "crowdsec",
        "scenario": "crowdsecurity/ssh-bf",
        "duration": "4h",
        "expires_at": "2025-10-23T16:00:00Z"
      }
    ],
    "total": 38
  }
}
```

---

## Database Schema

### Suricata Tables

```sql
CREATE TABLE suricata_alerts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    agent_id UUID NOT NULL REFERENCES agents(id),
    alert_id VARCHAR(255) UNIQUE,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    flow_id BIGINT,
    source_ip INET NOT NULL,
    source_port INTEGER,
    dest_ip INET NOT NULL,
    dest_port INTEGER,
    proto VARCHAR(10),
    signature TEXT NOT NULL,
    signature_id INTEGER,
    category VARCHAR(100),
    severity VARCHAR(20),

    -- Taxonomy classification
    category_id VARCHAR(20) REFERENCES unified_threat_taxonomy(category_id),
    threat_domain VARCHAR(50),

    -- GeoIP enrichment
    country_code VARCHAR(2),
    country_name VARCHAR(100),
    asn VARCHAR(20),

    -- Metadata
    payload_printable TEXT,
    http_data JSONB,
    metadata JSONB,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    INDEX idx_suricata_alerts_timestamp (timestamp DESC),
    INDEX idx_suricata_alerts_source_ip (source_ip),
    INDEX idx_suricata_alerts_severity (severity),
    INDEX idx_suricata_alerts_category (category_id)
);
```

### CrowdSec Tables

```sql
CREATE TABLE crowdsec_decisions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    agent_id UUID NOT NULL REFERENCES agents(id),
    decision_id VARCHAR(255),
    ip_address INET NOT NULL,
    decision_type VARCHAR(20) NOT NULL,
    origin VARCHAR(50) NOT NULL,
    scenario VARCHAR(200),
    scope VARCHAR(20) DEFAULT 'Ip',
    value VARCHAR(255),
    duration VARCHAR(50),
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP WITH TIME ZONE,
    expired_at TIMESTAMP WITH TIME ZONE,

    INDEX idx_crowdsec_decisions_ip (ip_address),
    INDEX idx_crowdsec_decisions_active (is_active),
    INDEX idx_crowdsec_decisions_expires (expires_at)
);
```

### Taxonomy Tables

See [Threat Taxonomy](#threat-taxonomy) section for complete schema.

---

## Configuration

### Agent Configuration

```yaml
# /etc/privycs/agent.yaml
suricata:
  enabled: true
  eve_log_path: /var/log/suricata/eve.json
  config_path: /etc/suricata/suricata.yaml
  interface: eth0
  home_net: 10.0.0.0/8
  monitor_interval: 10s
  alert_batch_size: 10
  alert_batch_delay: 5s

crowdsec:
  enabled: true
  lapi_url: http://localhost:8080
  lapi_key: your-lapi-key-here
  bouncer_key: your-bouncer-key-here
  sync_interval: 60s
  collections:
    - crowdsecurity/linux
    - crowdsecurity/sshd
    - crowdsecurity/http-cve
```

### Gateway Configuration

```yaml
# /etc/privycs/gateway.yaml
threat_detection:
  auto_ban:
    enabled: true
    duration: 4h
    severity_threshold: critical
    whitelist:
      - 10.0.0.0/8
      - 172.16.0.0/12
      - 192.168.0.0/16

  geo_blocking:
    enabled: false
    mode: blacklist
    countries: []

  alert_retention: 90d
  decision_retention: 1y
```

---

## Troubleshooting

### Suricata Not Detecting Threats

**Symptoms:** No alerts in eve.json

**Diagnostic steps:**
```bash
# 1. Check Suricata service status
sudo systemctl status suricata

# 2. Check Suricata logs for errors
sudo tail -f /var/log/suricata/suricata.log

# 3. Verify interface is being monitored
sudo suricatasc -c iface-list

# 4. Check rule count
sudo suricatasc -c ruleset-stats

# 5. Test with known malicious traffic
curl http://testmyids.com
```

**Common causes:**
- Suricata not running
- Wrong interface configured
- No rules loaded
- Rules not enabled
- Insufficient permissions

### Alerts Not Reaching Gateway

**Symptoms:** Suricata generating alerts but not visible in dashboard

**Diagnostic steps:**
```bash
# 1. Check agent logs
tail -f /var/log/privycs-agent.log | grep suricata

# 2. Verify WebSocket connection
# Gateway logs should show agent connection

# 3. Check alert filtering
# Medium/low alerts filtered locally

# 4. Test alert transmission
# Trigger critical alert and monitor logs
```

### CrowdSec Bans Not Applied

**Symptoms:** Decision created but IP not blocked

**Diagnostic steps:**
```bash
# 1. Check CrowdSec bouncer status
sudo cscli bouncers list

# 2. Verify decision exists
sudo cscli decisions list

# 3. Check iptables rules
sudo iptables -L INPUT -v -n | grep DROP

# 4. Test ban manually
sudo cscli decisions add --ip 1.2.3.4 --duration 1h
sudo iptables -L INPUT -v -n | grep 1.2.3.4
```

**Common causes:**
- Bouncer not running
- iptables service not available
- Decision expired before sync
- WebSocket disconnected
- Agent permissions insufficient

### High False Positive Rate

**Symptoms:** Too many alerts for legitimate traffic

**Solutions:**
```
1. Tune Suricata rules:
   - Disable noisy signatures
   - Adjust threshold.config
   - Create suppress.config

2. Whitelist internal scanners:
   - Security tools
   - Backup systems
   - Monitoring systems

3. Adjust alert severity:
   - Reclassify medium → low
   - Filter by category

4. Custom rule modifications:
   - Refine signature patterns
   - Add exception logic
```

---

**Version:** 0.6.2.1
**Last Updated:** October 23, 2025
**Status:** Production Feature

For API integration details, see [API_REFERENCE.md](API_REFERENCE.md).

For platform overview, see [PLATFORM_OVERVIEW.md](PLATFORM_OVERVIEW.md).

For security architecture, see [SECURITY_ARCHITECTURE.md](SECURITY_ARCHITECTURE.md).
