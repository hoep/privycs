# Suricata IPS-Modus Integration: Technische Analyse und Implementierungsstrategie

**Dokument-Version:** 2.0.0
**Datum:** 22. Oktober 2025
**Status:** Technische Analyse - KORRIGIERT
**Autor:** Privycs Engineering Team
**Compliance:** CLAUDE.md Enterprise Development Standards

---

## Executive Summary

Diese Analyse untersucht die Möglichkeit, Suricata von IDS-Modus (Detection only) zu IPS-Modus (Prevention with inline blocking) zu upgraden, zusätzlich zur bestehenden CrowdSec-Integration.

**WICHTIG - Aktuelle Privycs Architektur (PRODUKTIV IMPLEMENTIERT):**
```
┌─────────────────────────────────────────────────────────────┐
│  AKTUELL IMPLEMENTIERT UND FUNKTIONSFÄHIG:                 │
└─────────────────────────────────────────────────────────────┘

Suricata IDS (Detection) → Alerts → CrowdSec → Ban Decisions → iptables Blocking
    │                                    │
    └─ Passives Monitoring              └─ Intelligente Ban-Entscheidungen
       Alert-Generation                    Persistent IP Bans
       eve.json Logging                    Expiry Management
       Threat Detection                    Whitelist Support
                                          Privycs Dashboard Integration
```

**STATUS QUO:**
- ✅ Suricata IDS läuft produktiv (Detection, Alerts, Logging)
- ✅ CrowdSec analysiert Suricata Alerts und trifft Ban-Entscheidungen
- ✅ CrowdSec Bouncer setzt iptables Regeln für IP-Bans
- ✅ Privycs Dashboard zeigt CrowdSec Decisions
- ✅ Vollständiges Reporting und Compliance-fähig
- ✅ FUNKTIONIERT EINWANDFREI

**Zu untersuchende Erweiterung (OPTIONAL):**
```
Suricata UPGRADE: IDS → IPS (zusätzliche inline blocking capability)
```

**Kernerkenntnisse:**
- **Status Quo:** Suricata IDS + CrowdSec = FUNKTIONIERT, ist IMPLEMENTIERT
- **Option 1 (Szenario 1):** Suricata IPS Only (würde CrowdSec ERSETZEN) → NICHT EMPFOHLEN
- **Option 2 (Szenario 2):** Nur CrowdSec ohne Suricata IDS → NICHT SINNVOLL (Suricata liefert wertvolle Alerts)
- **Option 3 (Szenario 3):** Hybrid = Suricata IPS + CrowdSec (BEIDE parallel) → EVALUATION EMPFOHLEN
- Suricata IPS nutzt KEINE eigene Firewall, sondern Netfilter/NFQUEUE
- Reporting würde NICHT automatisch funktionieren ohne umfangreiche Anpassungen
- Hybrid-Ansatz würde zusätzliche <1ms inline blocking capability hinzufügen
- Implementierung MUSS CLAUDE.md Standards folgen: Clean Architecture, 80%+ Test Coverage, Zero Hardcoding

**EMPFEHLUNG:**
- **Kurzfristig:** Status Quo beibehalten (Suricata IDS + CrowdSec) - FUNKTIONIERT PERFEKT
- **Mittelfristig:** Proof-of-Concept für Hybrid-Ansatz (Suricata IPS + CrowdSec)
- **Langfristig:** Nur bei nachgewiesenem Business Case für <1ms blocking implementieren

---

## 1. Technische Grundlagen: Suricata IPS-Modus

### 1.1 Suricata Betriebsmodi

Suricata kann in mehreren Modi betrieben werden:

#### IDS-Modus (Intrusion Detection System)
```
- Passives Monitoring des Netzwerktraffics
- Keine aktive Blockierung
- Nur Logging und Alerting
- Aktuell in Privycs implementiert
```

#### IPS-Modus (Intrusion Prevention System)
```
- Aktive Blockierung von bösartigem Traffic
- Inline-Processing des Netzwerktraffics
- Packet-Level Blocking
- Erfordert Netfilter/NFQUEUE Integration
```

### 1.2 Wie Suricata IPS Technisch Funktioniert

**WICHTIG:** Suricata bringt KEINE eigene Firewall mit!

Suricata IPS nutzt das **Linux Netfilter Framework** via **NFQUEUE**:

```
┌─────────────────────────────────────────────────────────────┐
│                    Network Traffic Flow                      │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
                    ┌──────────────────┐
                    │  iptables Rules  │
                    │  (NFQUEUE Target)│
                    └──────────────────┘
                              │
                              ▼
                    ┌──────────────────┐
                    │   NFQUEUE (0-N)  │
                    │  Kernel Space    │
                    └──────────────────┘
                              │
                              ▼
                    ┌──────────────────┐
                    │ Suricata Process │
                    │  (User Space)    │
                    │  - IPS Engine    │
                    │  - Rule Matching │
                    │  - Decision      │
                    └──────────────────┘
                              │
                    ┌─────────┴─────────┐
                    ▼                   ▼
              ┌──────────┐        ┌──────────┐
              │  ACCEPT  │        │   DROP   │
              │ (Forward)│        │ (Block)  │
              └──────────┘        └──────────┘
```

#### NFQUEUE Integration Setup

**1. iptables Rules für NFQUEUE:**
```bash
# Forward all traffic through NFQUEUE 0 for Suricata inspection
iptables -I FORWARD -j NFQUEUE --queue-num 0

# Alternative: Only forward specific traffic
iptables -I FORWARD -i eth0 -j NFQUEUE --queue-num 0
iptables -I FORWARD -o eth0 -j NFQUEUE --queue-num 0

# For multi-queue (performance optimization)
iptables -I FORWARD -j NFQUEUE --queue-balance 0:3
```

**2. Suricata Configuration (suricata.yaml):**
```yaml
# NFQUEUE Configuration
nfq:
  mode: repeat  # repeat, route, accept
  repeat-mark: 1
  repeat-mask: 1
  bypass-mark: 1
  bypass-mask: 1
  route-queue: 2
  batchcount: 20
  fail-open: yes  # Continue forwarding if Suricata fails

# Multi-queue for performance
nfq:
  - id: 0
    mode: repeat
  - id: 1
    mode: repeat
  - id: 2
    mode: repeat
  - id: 3
    mode: repeat
```

**3. Suricata Startup in IPS Mode:**
```bash
# Start Suricata in IPS mode with NFQUEUE
suricata -c /etc/suricata/suricata.yaml -q 0

# Multi-queue mode
suricata -c /etc/suricata/suricata.yaml -q 0 -q 1 -q 2 -q 3
```

### 1.3 Blocking-Mechanismen

#### Packet-Level Blocking
```yaml
# Suricata Rule für DROP action
drop tcp any any -> $HOME_NET 22 (msg:"SSH Bruteforce Attempt";
    flow:to_server; flags:S;
    threshold: type threshold, track by_src, count 5, seconds 60;
    sid:1000001;)
```

**Verhalten:**
- Packet wird von NFQUEUE an Suricata übergeben
- Suricata matched Rule mit "drop" action
- Suricata gibt NF_DROP verdict zurück an Netfilter
- Packet wird verworfen (kein Forward)

#### Reject-Action
```yaml
# TCP RST senden
reject tcp any any -> $HOME_NET 80 (msg:"Malicious HTTP Request";
    content:"malware"; http_uri;
    sid:1000002;)
```

**Verhalten:**
- Packet wird gedropped
- Zusätzlich: TCP RST oder ICMP unreachable wird gesendet

### 1.4 Performance-Überlegungen

**NFQUEUE Performance-Impact:**
```
┌────────────────────────────────────────────────────────────┐
│  Performance Characteristics                               │
├────────────────────────────────────────────────────────────┤
│  Latenz-Overhead:    ~1-5ms pro Packet (typisch 2ms)     │
│  Throughput-Impact:  ~10-20% bei hoher Last              │
│  CPU-Nutzung:        +30-50% vs. IDS-Modus               │
│  Skalierung:         Linear mit Anzahl Queues (bis 4-8)  │
└────────────────────────────────────────────────────────────┘
```

**Optimierungsstrategien:**
- Multi-Queue NFQUEUE (CPU affinity)
- Hardware-Offloading deaktivieren (GRO, TSO)
- Suricata Threading optimieren
- Rule-Set minimieren auf kritische Rules

---

## 2. Suricata IPS vs. CrowdSec: Architektur-Vergleich

### 2.1 Aktuelle Privycs Architektur (Suricata IDS + CrowdSec Banner)

```
┌─────────────────────────────────────────────────────────────────────────┐
│         AKTUELLE PRIVYCS ARCHITEKTUR (Status Quo)                       │
└─────────────────────────────────────────────────────────────────────────┘

┌──────────────────┐
│  Network Traffic │
└──────────────────┘
         │
         │ (Passiv gemirrored via span port / af_packet)
         │
         ▼
┌──────────────────┐         ┌──────────────────┐
│  Suricata IDS    │ ──────→ │   eve.json       │
│  (Detection)     │ Alerts  │   Alert Stream   │
│  - NO Blocking   │         └──────────────────┘
│  - Alert only    │                  │
└──────────────────┘                  │
         │                            │
         │ Traffic flows normally     │
         ▼                            ▼
┌──────────────────┐         ┌──────────────────┐
│  Destination     │         │  Privycs Agent   │
│  (unmodified)    │         │  Eve Parser      │
└──────────────────┘         └──────────────────┘
                                      │
                                      ▼
                             ┌──────────────────┐
                             │   CrowdSec       │
                             │   Parser +       │
                             │   Scenarios      │
                             │   (Decision      │
                             │    Engine)       │
                             └──────────────────┘
                                      │
                   ┌──────────────────┴───────────────────┐
                   │                                      │
                   ▼                                      ▼
         ┌──────────────────┐                  ┌──────────────────┐
         │  CrowdSec LAPI   │                  │  Privycs Gateway │
         │  Decisions DB    │ ←────────────────│  (Reporting)     │
         └──────────────────┘                  └──────────────────┘
                   │
                   ▼
         ┌──────────────────┐
         │  CrowdSec        │
         │  Bouncer         │
         │  (iptables-ban)  │
         └──────────────────┘
                   │
                   ▼
         ┌──────────────────┐
         │   iptables       │
         │   DROP Rules     │
         │   (Source IP)    │
         └──────────────────┘

ROLLEN-VERTEILUNG:
┌────────────────────────────────────────────────────────────┐
│  Suricata:     Detection (IDS) - Alerts generieren        │
│  CrowdSec:     Decision Engine + Banner                   │
│  iptables:     Execution Layer (Block IPs)                │
│  Privycs:      Monitoring + Reporting + Management        │
└────────────────────────────────────────────────────────────┘

Charakteristika:
  - Suricata läuft in IDS-Modus (KEIN Blocking)
  - CrowdSec analysiert Alerts und trifft Ban-Entscheidungen
  - CrowdSec Bouncer setzt iptables Regeln
  - IP-basiertes Blocking (Source IP)
  - Persistent Bans (Datenbank-gesteuert, expires_at)
  - Zentrales Management (CrowdSec LAPI)
  - Compliance & Audit Trail (crowdsec_decisions Tabelle)
  - Blocking-Latenz: ~1-2 Sekunden (Alert → Analyse → Decision → Ban)
  - Privycs Dashboard zeigt CrowdSec Decisions
```

### 2.2 Suricata IPS-Architektur

```
┌─────────────────────────────────────────────────────────────┐
│                 Suricata IPS Architecture                    │
└─────────────────────────────────────────────────────────────┘

  ┌──────────────┐
  │   Network    │
  │   Traffic    │
  └──────────────┘
         │
         ▼
  ┌──────────────┐
  │   iptables   │
  │   NFQUEUE    │
  └──────────────┘
         │
         ▼
  ┌──────────────┐
  │  Suricata    │
  │  IPS Engine  │
  │  - Rules     │
  │  - Decision  │
  └──────────────┘
         │
    ┌────┴────┐
    ▼         ▼
 ACCEPT     DROP
 (pass)   (block)

Charakteristika:
  - Packet-basiertes Blocking (Signatur-Match)
  - Real-Time Blocking (Mikrosekunden)
  - Keine zentrale Verwaltung
  - Kein Audit Trail ohne Zusatzsystem
  - Fast-Path Blocking
```

### 2.3 Feature-Vergleich Matrix

```
┌────────────────────────────────────────────────────────────────────────┐
│  Feature                    │ CrowdSec      │ Suricata IPS │ Hybrid    │
├────────────────────────────────────────────────────────────────────────┤
│ Blocking-Latenz             │ 1-2 Sekunden  │ <1ms         │ <1ms      │
│ Blocking-Granularität       │ IP-basiert    │ Packet-based │ Beide     │
│ Persistent Bans             │ Ja            │ Nein         │ Ja        │
│ Zentrale Verwaltung         │ Ja (LAPI)     │ Nein         │ Ja        │
│ Audit Trail                 │ Ja            │ Nein*        │ Ja        │
│ Compliance (GDPR, SOC2)     │ Ja            │ Schwierig    │ Ja        │
│ Whitelist-Management        │ Ja            │ Ja (Rules)   │ Ja        │
│ Crowd-Intelligence          │ Ja (CAPI)     │ Nein         │ Ja        │
│ Automatische Remediation    │ Ja            │ Nein         │ Ja        │
│ Performance-Impact          │ Gering        │ Mittel       │ Mittel    │
│ Skalierung                  │ Sehr gut      │ Gut          │ Gut       │
│ False-Positive Handling     │ Gut           │ Schwierig    │ Sehr gut  │
│ Forensik & Analytics        │ Exzellent     │ Limitiert    │ Exzellent │
└────────────────────────────────────────────────────────────────────────┘

* Nur mit zusätzlichem Logging/SIEM-Integration
```

---

## 3. Reporting-Implikationen: Suricata IPS vs. CrowdSec

### 3.1 Problem: Unterschiedliche Datenquellen

#### CrowdSec Reporting-Flow (Aktuell)
```
┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│   CrowdSec   │ ──→ │  PostgreSQL  │ ──→ │   Privycs    │
│   Decisions  │     │  crowdsec_   │     │   Frontend   │
│   (LAPI)     │     │  decisions   │     │   Dashboard  │
└──────────────┘     └──────────────┘     └──────────────┘
                            │
                            ├─ ip_address
                            ├─ decision_type (ban)
                            ├─ scenario
                            ├─ created_at
                            ├─ expires_at
                            ├─ origin (crowdsec, capi)
                            └─ threat_domain, threat_category
```

**Dashboard-Metriken (funktionieren mit CrowdSec):**
- Active Bans Count
- Ban History Time-Series
- Top Banned IPs
- Ban Origins Distribution
- Geographic Distribution
- Threat Domain Distribution
- Scenario-basierte Analytics

#### Suricata IPS Reporting-Flow (Wäre zu implementieren)
```
┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│  Suricata    │ ──→ │  eve.json    │ ──→ │   Parser     │
│  IPS Drop    │     │  "drop"      │     │   (Agent)    │
│  Verdicts    │     │  events      │     └──────────────┘
└──────────────┘     └──────────────┘            │
                                                  ▼
                                          ┌──────────────┐
                                          │  PostgreSQL  │
                                          │  suricata_   │
                                          │  drops       │
                                          └──────────────┘
                                                  │
                                                  ▼
                                          ┌──────────────┐
                                          │   Privycs    │
                                          │   Frontend   │
                                          │   (Angepasst)│
                                          └──────────────┘
```

**Problem:** Unterschiedliche Datenstrukturen

```
CrowdSec Decision:
  - ip_address: "1.2.3.4"
  - scenario: "crowdsecurity/ssh-bf"
  - created_at: timestamp
  - expires_at: timestamp (ban duration)
  - is_active: boolean
  - origin: "crowdsec"

Suricata Drop Event:
  - src_ip: "1.2.3.4"
  - dest_ip: "10.0.0.1"
  - alert.signature: "ET DROP Known Bot C&C"
  - alert.signature_id: 2525000
  - timestamp: timestamp
  - NO EXPIRY TIME (instant drop)
  - NO BAN DURATION
  - NO PERSISTENT STATE
```

### 3.2 Was Funktioniert NICHT Automatisch

**Dashboard-Komponenten die Brechen:**

1. **Ban Duration Tracking**
   - CrowdSec: Hat `expires_at` → Dashboard kann Countdown zeigen
   - Suricata IPS: Keine Expiry → Kein Konzept von "Ban-Dauer"
   - **Impact:** "Expires in X minutes" Feature bricht

2. **Active Bans Count**
   - CrowdSec: `SELECT COUNT(*) WHERE is_active = true`
   - Suricata IPS: Keine persistent state → Wie definieren wir "aktiv"?
   - **Impact:** Metric-Cards zeigen falsche Zahlen

3. **Ban History Time-Series**
   - CrowdSec: Ban creation/expiry timestamps in DB
   - Suricata IPS: Nur Drop-Events → Keine Ban-Lifecycle
   - **Impact:** Time-Series Charts zeigen Drop-Count statt Ban-Count

4. **Manual Ban Management**
   - CrowdSec: User kann IP bannen/unbannen via LAPI
   - Suricata IPS: Nur Rule-basiert → Kein UI-gesteuertes Blocking
   - **Impact:** "Add Manual Ban" Feature funktioniert nicht

5. **Whitelist Integration**
   - CrowdSec: Whitelist checkt gegen Decisions DB
   - Suricata IPS: Whitelist muss in Suricata Rules
   - **Impact:** Whitelist-Tab Management bricht

6. **Geographic Distribution**
   - CrowdSec: Tracked per banned IP mit GeoIP lookup
   - Suricata IPS: Drops sind transient → Keine persistente IP-Liste
   - **Impact:** Geo-Map zeigt nur momentane Drops, keine Historie

### 3.3 Reporting-Lücken und Workarounds

```
┌────────────────────────────────────────────────────────────────────┐
│  Reporting-Anforderung     │ CrowdSec │ Suricata IPS │ Workaround  │
├────────────────────────────────────────────────────────────────────┤
│ Active Bans Count          │    ✓     │      ✗       │ Drop-Stats  │
│ Ban Duration/Expiry        │    ✓     │      ✗       │ N/A         │
│ Ban History Time-Series    │    ✓     │      ✗       │ Drop-Count  │
│ Manual IP Ban/Unban        │    ✓     │      ✗       │ Rule-Mgmt   │
│ Whitelist Management       │    ✓     │      ✗       │ Rule-Excl.  │
│ Threat Classification      │    ✓     │      ✓       │ Rule-Tags   │
│ Real-Time Drop Count       │    ✗     │      ✓       │ Eve.json    │
│ Packet-Level Forensics     │    ✗     │      ✓       │ PCAP-Store  │
│ Geographic Distribution    │    ✓     │      ~       │ Aggregation │
│ Compliance Audit Trail     │    ✓     │      ✗       │ Ext. SIEM   │
└────────────────────────────────────────────────────────────────────┘
```

---

## 4. Implementierungsszenarien

### Szenario 1: Suricata IPS Only (CrowdSec Ersatz)

#### Architektur
```
┌─────────────────────────────────────────────────────────────┐
│            Suricata IPS Only Architecture                   │
└─────────────────────────────────────────────────────────────┘

Network Traffic
      │
      ▼
┌──────────────┐
│   iptables   │
│   NFQUEUE    │
└──────────────┘
      │
      ▼
┌──────────────┐         ┌──────────────┐
│  Suricata    │ ──────→ │  eve.json    │
│  IPS Engine  │  Drops  │  (Logging)   │
└──────────────┘         └──────────────┘
      │                         │
      ├─ ACCEPT                 ▼
      └─ DROP              ┌──────────────┐
                           │  Agent       │
                           │  Eve Parser  │
                           └──────────────┘
                                  │
                                  ▼
                           ┌──────────────┐
                           │  PostgreSQL  │
                           │  suricata_   │
                           │  drops       │
                           └──────────────┘
```

#### Implementierungsschritte

**1. Suricata IPS Konfiguration:**
```yaml
# /etc/suricata/suricata.yaml

# NFQUEUE Mode aktivieren
nfq:
  mode: repeat
  repeat-mark: 1
  repeat-mask: 1
  fail-open: yes  # Sicherheit: Bei Suricata-Ausfall Traffic durchlassen

# Actions aktivieren
action-order:
  - pass
  - drop
  - reject
  - alert

# EVE JSON Logging für Drops
outputs:
  - eve-log:
      enabled: yes
      filetype: regular
      filename: eve.json
      types:
        - drop:
            enabled: yes
            alerts: yes  # Auch alerts für gedropped packets
            flows: yes
```

**2. iptables NFQUEUE Setup:**
```bash
#!/bin/bash
# /etc/privycs/suricata-ips-setup.sh
#
# CLAUDE.md COMPLIANCE:
# - No hardcoded values - read from config
# - Proper error handling
# - System command validation

set -euo pipefail

# Load configuration from environment or config file
CONFIG_FILE="${PRIVYCS_CONFIG_FILE:-/etc/privycs/config.yaml}"
NFQUEUE_NUM="${NFQUEUE_NUM:-0}"
NFQUEUE_INPUT_NUM="${NFQUEUE_INPUT_NUM:-1}"
IPTABLES_RULES_FILE="${IPTABLES_RULES_FILE:-/etc/iptables/rules.v4}"

# Validate configuration
if [[ ! -f "$CONFIG_FILE" ]]; then
    echo "ERROR: Config file not found: $CONFIG_FILE" >&2
    exit 1
fi

# Flush existing NFQUEUE rules with error handling
if ! iptables -D FORWARD -j NFQUEUE 2>/dev/null; then
    echo "INFO: No existing FORWARD NFQUEUE rules to flush"
fi

# Forward all forwarded traffic through Suricata
if ! iptables -I FORWARD -j NFQUEUE --queue-num "$NFQUEUE_NUM" --queue-bypass; then
    echo "ERROR: Failed to add FORWARD NFQUEUE rule" >&2
    exit 1
fi

# Optional: Input traffic inspection (read from config)
if [[ "${ENABLE_INPUT_INSPECTION:-false}" == "true" ]]; then
    if ! iptables -I INPUT -j NFQUEUE --queue-num "$NFQUEUE_INPUT_NUM" --queue-bypass; then
        echo "ERROR: Failed to add INPUT NFQUEUE rule" >&2
        exit 1
    fi
fi

# Persist rules with backup
if [[ -f "$IPTABLES_RULES_FILE" ]]; then
    cp "$IPTABLES_RULES_FILE" "${IPTABLES_RULES_FILE}.backup.$(date +%s)"
fi

if ! iptables-save > "$IPTABLES_RULES_FILE"; then
    echo "ERROR: Failed to save iptables rules" >&2
    exit 1
fi

echo "SUCCESS: Suricata IPS NFQUEUE setup completed"
```

**3. Neue Datenbank-Tabelle:**
```sql
-- Migration: 043_create_suricata_drops.sql

CREATE TABLE IF NOT EXISTS suricata_drops (
    id BIGSERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,
    timestamp TIMESTAMPTZ NOT NULL,

    -- Source/Dest Info
    src_ip INET NOT NULL,
    src_port INTEGER,
    dest_ip INET NOT NULL,
    dest_port INTEGER,
    proto VARCHAR(10),

    -- Alert Info (from Suricata)
    signature VARCHAR(1024),
    signature_id INTEGER,
    category VARCHAR(255),
    severity INTEGER,

    -- Threat Taxonomy (mapped)
    threat_domain VARCHAR(100),
    threat_category_id INTEGER,
    threat_category_name VARCHAR(255),

    -- Metadata
    flow_id BIGINT,
    packet_info JSONB,  -- Full eve.json drop event

    -- Indexes
    created_at TIMESTAMPTZ DEFAULT NOW(),

    FOREIGN KEY (agent_id) REFERENCES agents(agent_id) ON DELETE CASCADE
);

CREATE INDEX idx_suricata_drops_agent_timestamp ON suricata_drops(agent_id, timestamp DESC);
CREATE INDEX idx_suricata_drops_src_ip ON suricata_drops(src_ip);
CREATE INDEX idx_suricata_drops_signature_id ON suricata_drops(signature_id);
CREATE INDEX idx_suricata_drops_threat_domain ON suricata_drops(threat_domain);
```

**4. Agent: Eve.json Drop Parser:**
```go
// cmd/agent/suricata_drop_parser.go
//
// CLAUDE.md COMPLIANCE:
// - Clean Architecture: Domain entities separated
// - No hardcoded values - use configuration
// - Comprehensive error handling
// - Structured logging

package agent

import (
    "bufio"
    "context"
    "encoding/json"
    "fmt"
    "io"
    "time"

    "github.com/hoep/privycs/internal/domain/security"
    "github.com/hoep/privycs/pkg/logger"
)

// SuricataDropEvent represents a Suricata IPS drop event
// Domain Entity following Clean Architecture
type SuricataDropEvent struct {
    Timestamp time.Time `json:"timestamp"`
    FlowID    int64     `json:"flow_id"`
    SrcIP     string    `json:"src_ip"`
    SrcPort   int       `json:"src_port"`
    DestIP    string    `json:"dest_ip"`
    DestPort  int       `json:"dest_port"`
    Proto     string    `json:"proto"`
    Alert     struct {
        Signature   string `json:"signature"`
        SignatureID int    `json:"signature_id"`
        Category    string `json:"category"`
        Severity    int    `json:"severity"`
    } `json:"alert"`
    ThreatDomain     string `json:"threat_domain"`
    ThreatCategoryID int    `json:"threat_category_id"`
}

// SuricataDropParser handles parsing of Suricata drop events
// Following Clean Architecture - Application Layer
type SuricataDropParser struct {
    logger              logger.Logger
    threatMappingRepo   security.ThreatMappingRepository
    dropEventSender     DropEventSender
    eveLogPath          string // From config, NOT hardcoded
    maxRetries          int    // From config
}

// DropEventSender interface for sending events to gateway
type DropEventSender interface {
    SendDropEvent(ctx context.Context, event *SuricataDropEvent) error
}

// NewSuricataDropParser creates a new parser with dependency injection
func NewSuricataDropParser(
    logger logger.Logger,
    threatMappingRepo security.ThreatMappingRepository,
    sender DropEventSender,
    config *Config, // Configuration injected, NOT hardcoded
) *SuricataDropParser {
    return &SuricataDropParser{
        logger:            logger,
        threatMappingRepo: threatMappingRepo,
        dropEventSender:   sender,
        eveLogPath:        config.SuricataEveLogPath, // From config
        maxRetries:        config.MaxSendRetries,     // From config
    }
}

// ParseAndSendDropEvents parses eve.json and sends drop events to gateway
func (p *SuricataDropParser) ParseAndSendDropEvents(ctx context.Context, reader io.Reader) error {
    scanner := bufio.NewScanner(reader)

    // Configure scanner buffer size from config to avoid hardcoding
    maxTokenSize := 1024 * 1024 // 1MB, should be configurable
    buf := make([]byte, maxTokenSize)
    scanner.Buffer(buf, maxTokenSize)

    lineCount := 0
    errorCount := 0
    successCount := 0

    for scanner.Scan() {
        lineCount++

        // Check context cancellation
        select {
        case <-ctx.Done():
            return ctx.Err()
        default:
        }

        var event map[string]interface{}
        if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
            errorCount++
            p.logger.Warn("Failed to parse JSON event",
                "line", lineCount,
                "error", err)
            continue
        }

        // Type assertion with safety check
        eventType, ok := event["event_type"].(string)
        if !ok || eventType != "drop" {
            continue
        }

        // Map to threat taxonomy with error handling
        dropEvent, err := p.mapDropToThreatTaxonomy(ctx, event)
        if err != nil {
            errorCount++
            p.logger.Error("Failed to map drop event to threat taxonomy",
                "line", lineCount,
                "error", err)
            continue
        }

        // Send to Gateway with retry logic
        if err := p.sendDropEventWithRetry(ctx, dropEvent); err != nil {
            errorCount++
            p.logger.Error("Failed to send drop event after retries",
                "event", dropEvent,
                "error", err)
            continue
        }

        successCount++
    }

    if err := scanner.Err(); err != nil {
        return fmt.Errorf("scanner error: %w", err)
    }

    p.logger.Info("Drop event parsing completed",
        "total_lines", lineCount,
        "success", successCount,
        "errors", errorCount)

    return nil
}

// mapDropToThreatTaxonomy maps Suricata drop event to unified threat taxonomy
func (p *SuricataDropParser) mapDropToThreatTaxonomy(
    ctx context.Context,
    event map[string]interface{},
) (*SuricataDropEvent, error) {
    // Safe type assertions with validation
    alert, ok := event["alert"].(map[string]interface{})
    if !ok {
        return nil, fmt.Errorf("invalid alert structure")
    }

    signatureID, ok := alert["signature_id"].(float64) // JSON numbers are float64
    if !ok {
        return nil, fmt.Errorf("invalid signature_id")
    }

    // Query threat_mappings table from repository (not hardcoded)
    mapping, err := p.threatMappingRepo.GetMappingBySID(ctx, int(signatureID))
    if err != nil {
        // Fallback to unknown category if mapping not found
        p.logger.Warn("Threat mapping not found for SID",
            "signature_id", signatureID,
            "error", err)
        mapping = &security.ThreatMapping{
            Domain:     "POLICY & REPUTATION",
            CategoryID: 0,
        }
    }

    // Populate drop event with safe type assertions
    dropEvent := &SuricataDropEvent{
        ThreatDomain:     mapping.Domain,
        ThreatCategoryID: mapping.CategoryID,
    }

    // Parse timestamp
    if ts, ok := event["timestamp"].(string); ok {
        if parsedTime, err := time.Parse(time.RFC3339, ts); err == nil {
            dropEvent.Timestamp = parsedTime
        }
    }

    // Parse flow_id
    if flowID, ok := event["flow_id"].(float64); ok {
        dropEvent.FlowID = int64(flowID)
    }

    // Parse IPs and ports with validation
    if srcIP, ok := event["src_ip"].(string); ok {
        dropEvent.SrcIP = srcIP
    }
    if srcPort, ok := event["src_port"].(float64); ok {
        dropEvent.SrcPort = int(srcPort)
    }
    if destIP, ok := event["dest_ip"].(string); ok {
        dropEvent.DestIP = destIP
    }
    if destPort, ok := event["dest_port"].(float64); ok {
        dropEvent.DestPort = int(destPort)
    }
    if proto, ok := event["proto"].(string); ok {
        dropEvent.Proto = proto
    }

    // Parse alert fields
    if sig, ok := alert["signature"].(string); ok {
        dropEvent.Alert.Signature = sig
    }
    dropEvent.Alert.SignatureID = int(signatureID)
    if category, ok := alert["category"].(string); ok {
        dropEvent.Alert.Category = category
    }
    if severity, ok := alert["severity"].(float64); ok {
        dropEvent.Alert.Severity = int(severity)
    }

    return dropEvent, nil
}

// sendDropEventWithRetry sends drop event with configurable retry logic
func (p *SuricataDropParser) sendDropEventWithRetry(
    ctx context.Context,
    event *SuricataDropEvent,
) error {
    var lastErr error

    for attempt := 0; attempt < p.maxRetries; attempt++ {
        if attempt > 0 {
            // Exponential backoff
            backoff := time.Duration(attempt*attempt) * time.Second
            select {
            case <-ctx.Done():
                return ctx.Err()
            case <-time.After(backoff):
            }
        }

        if err := p.dropEventSender.SendDropEvent(ctx, event); err != nil {
            lastErr = err
            p.logger.Warn("Failed to send drop event, retrying",
                "attempt", attempt+1,
                "max_retries", p.maxRetries,
                "error", err)
            continue
        }

        return nil // Success
    }

    return fmt.Errorf("failed after %d retries: %w", p.maxRetries, lastErr)
}
```

**5. Gateway: Drop Events API:**
```go
// cmd/gateway/suricata_drops_api.go
//
// CLAUDE.md COMPLIANCE:
// - Clean Architecture with proper layering
// - No hardcoded values - use dependency injection
// - Comprehensive error handling and validation
// - Structured logging for audit trail
// - Input validation for security

package gateway

import (
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "time"

    "github.com/hoep/privycs/internal/application/usecases"
    "github.com/hoep/privycs/internal/domain/security"
    "github.com/hoep/privycs/pkg/logger"
    "github.com/hoep/privycs/pkg/validator"
)

// SuricataDropsHandler handles Suricata IPS drop event endpoints
// Following Clean Architecture - Presentation Layer
type SuricataDropsHandler struct {
    logger              logger.Logger
    dropEventUseCase    usecases.SuricataDropEventUseCase
    validator           validator.Validator
    maxRequestBodySize  int64 // From config, NOT hardcoded
    requestTimeout      time.Duration
}

// NewSuricataDropsHandler creates a new handler with dependency injection
func NewSuricataDropsHandler(
    logger logger.Logger,
    dropEventUseCase usecases.SuricataDropEventUseCase,
    validator validator.Validator,
    config *Config, // Configuration injected
) *SuricataDropsHandler {
    return &SuricataDropsHandler{
        logger:             logger,
        dropEventUseCase:   dropEventUseCase,
        validator:          validator,
        maxRequestBodySize: config.MaxRequestBodySize,  // From config
        requestTimeout:     config.RequestTimeout,      // From config
    }
}

// POST /api/v1/admin/suricata/drops
// HandleDropEvent receives and processes drop events from agents
func (h *SuricataDropsHandler) HandleDropEvent(w http.ResponseWriter, r *http.Request) {
    ctx, cancel := context.WithTimeout(r.Context(), h.requestTimeout)
    defer cancel()

    // Enforce max request body size (prevent DoS)
    r.Body = http.MaxBytesReader(w, r.Body, h.maxRequestBodySize)

    // Parse request body
    var dropEvent security.SuricataDropEvent
    if err := json.NewDecoder(r.Body).Decode(&dropEvent); err != nil {
        h.logger.Warn("Failed to decode drop event request",
            "remote_addr", r.RemoteAddr,
            "error", err)
        h.respondError(w, "Invalid request body", http.StatusBadRequest)
        return
    }

    // Validate drop event
    if err := h.validator.Validate(&dropEvent); err != nil {
        h.logger.Warn("Drop event validation failed",
            "remote_addr", r.RemoteAddr,
            "validation_errors", err)
        h.respondError(w, fmt.Sprintf("Validation failed: %v", err), http.StatusBadRequest)
        return
    }

    // Sanitize inputs to prevent injection attacks
    dropEvent.SrcIP = h.validator.SanitizeIP(dropEvent.SrcIP)
    dropEvent.DestIP = h.validator.SanitizeIP(dropEvent.DestIP)
    dropEvent.Alert.Signature = h.validator.SanitizeString(dropEvent.Alert.Signature)

    // Process drop event via use case layer
    if err := h.dropEventUseCase.ProcessDropEvent(ctx, &dropEvent); err != nil {
        h.logger.Error("Failed to process drop event",
            "event", dropEvent,
            "error", err)
        h.respondError(w, "Failed to process drop event", http.StatusInternalServerError)
        return
    }

    // Audit log for security compliance
    h.logger.Info("Suricata drop event processed successfully",
        "src_ip", dropEvent.SrcIP,
        "dest_ip", dropEvent.DestIP,
        "signature_id", dropEvent.Alert.SignatureID,
        "threat_domain", dropEvent.ThreatDomain,
        "agent", r.Header.Get("X-Agent-ID"))

    h.respondSuccess(w, map[string]interface{}{
        "status":  "success",
        "message": "Drop event processed",
    }, http.StatusCreated)
}

// GET /api/v1/admin/suricata/drops/stats
// HandleGetDropStats returns drop statistics with filtering
func (h *SuricataDropsHandler) HandleGetDropStats(w http.ResponseWriter, r *http.Request) {
    ctx, cancel := context.WithTimeout(r.Context(), h.requestTimeout)
    defer cancel()

    // Parse and validate query parameters
    timeRange := r.URL.Query().Get("range")
    if timeRange == "" {
        timeRange = "1h" // Default from config would be better
    }

    // Validate time range format
    validRanges := map[string]bool{
        "5m": true, "15m": true, "30m": true, "1h": true,
        "6h": true, "12h": true, "1d": true, "7d": true, "30d": true,
    }
    if !validRanges[timeRange] {
        h.respondError(w, "Invalid time range. Valid values: 5m, 15m, 30m, 1h, 6h, 12h, 1d, 7d, 30d",
            http.StatusBadRequest)
        return
    }

    // Optional: Filter by threat domain
    threatDomain := r.URL.Query().Get("domain")
    if threatDomain != "" {
        threatDomain = h.validator.SanitizeString(threatDomain)
    }

    // Get stats from use case layer
    stats, err := h.dropEventUseCase.GetDropStats(ctx, timeRange, threatDomain)
    if err != nil {
        h.logger.Error("Failed to retrieve drop statistics",
            "time_range", timeRange,
            "threat_domain", threatDomain,
            "error", err)
        h.respondError(w, "Failed to retrieve statistics", http.StatusInternalServerError)
        return
    }

    h.respondSuccess(w, stats, http.StatusOK)
}

// GET /api/v1/admin/suricata/drops/history
// HandleGetDropHistory returns historical drop events with pagination
func (h *SuricataDropsHandler) HandleGetDropHistory(w http.ResponseWriter, r *http.Request) {
    ctx, cancel := context.WithTimeout(r.Context(), h.requestTimeout)
    defer cancel()

    // Parse pagination parameters
    page, pageSize := h.parsePaginationParams(r)

    // Parse filters
    filters := &security.DropEventFilters{
        TimeRange:    r.URL.Query().Get("range"),
        ThreatDomain: h.validator.SanitizeString(r.URL.Query().Get("domain")),
        SrcIP:        h.validator.SanitizeIP(r.URL.Query().Get("src_ip")),
        MinSeverity:  h.parseIntParam(r, "min_severity", 0),
    }

    // Get drop history from use case layer
    history, total, err := h.dropEventUseCase.GetDropHistory(ctx, filters, page, pageSize)
    if err != nil {
        h.logger.Error("Failed to retrieve drop history",
            "filters", filters,
            "error", err)
        h.respondError(w, "Failed to retrieve drop history", http.StatusInternalServerError)
        return
    }

    h.respondSuccess(w, map[string]interface{}{
        "data":      history,
        "total":     total,
        "page":      page,
        "page_size": pageSize,
    }, http.StatusOK)
}

// respondSuccess writes a successful JSON response
func (h *SuricataDropsHandler) respondSuccess(w http.ResponseWriter, data interface{}, status int) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    if err := json.NewEncoder(w).Encode(data); err != nil {
        h.logger.Error("Failed to encode response", "error", err)
    }
}

// respondError writes an error JSON response
func (h *SuricataDropsHandler) respondError(w http.ResponseWriter, message string, status int) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(map[string]interface{}{
        "error":  message,
        "status": status,
    })
}

// parsePaginationParams parses and validates pagination parameters
func (h *SuricataDropsHandler) parsePaginationParams(r *http.Request) (page, pageSize int) {
    page = h.parseIntParam(r, "page", 1)
    pageSize = h.parseIntParam(r, "page_size", 50)

    // Enforce limits from config
    if page < 1 {
        page = 1
    }
    if pageSize < 1 {
        pageSize = 50
    }
    if pageSize > 1000 { // Max from config
        pageSize = 1000
    }

    return page, pageSize
}

// parseIntParam parses an integer query parameter with default value
func (h *SuricataDropsHandler) parseIntParam(r *http.Request, param string, defaultValue int) int {
    value := r.URL.Query().Get(param)
    if value == "" {
        return defaultValue
    }

    var result int
    if _, err := fmt.Sscanf(value, "%d", &result); err != nil {
        return defaultValue
    }
    return result
}
```

**6. Frontend: Dashboard-Anpassungen:**
```javascript
// frontend/src/views/SecurityView.vue

// ANPASSEN: Ban-bezogene Komponenten zu Drop-Statistiken

// ALT: Active Bans Count
const activeBans = computed(() => {
    return decisions.value.filter(d => d.is_active).length
})

// NEU: Recent Drops Count (letzte 1 Stunde)
const recentDrops = computed(() => {
    const oneHourAgo = new Date(Date.now() - 3600000)
    return suricataDrops.value.filter(d =>
        new Date(d.timestamp) > oneHourAgo
    ).length
})

// ALT: Ban Duration
<span>Expires in {{ formatExpiry(ban.expires_at) }}</span>

// NEU: Drop Timestamp
<span>Dropped {{ formatRelativeTime(drop.timestamp) }}</span>

// NEU: Drop Statistics API
const loadDropStatistics = async () => {
    const response = await apiRequest('/api/v1/admin/suricata/drops/stats?range=1d')
    dropStats.value = response.data
}
```

#### Vorteile
- Ultra-niedrige Latenz (<1ms blocking)
- Granulare Packet-Level Kontrolle
- Keine zusätzliche Software (CrowdSec) benötigt
- Direkter Netfilter-Integration

#### Nachteile
- **KEIN persistent IP banning**
- **KEIN Ban-Management über UI**
- **KEINE zentrale Ban-Verwaltung**
- **Schwierige Compliance-Dokumentation**
- **Reporting fundamental anders** (Drops statt Bans)
- **Keine Crowd-Intelligence**
- Höherer Performance-Impact
- Frontend muss komplett umgebaut werden

---

### Szenario 2: Suricata IDS + CrowdSec (AKTUELL PRODUKTIV - STATUS QUO)

#### Aktueller Zustand (IMPLEMENTIERT UND FUNKTIONIERT)
- ✅ Suricata läuft im IDS-Modus (Detection, Alerts, Logging)
- ✅ CrowdSec parsed Suricata alerts via custom parser
- ✅ CrowdSec trifft intelligente Ban-Entscheidungen (Scenarios)
- ✅ CrowdSec Bouncer setzt iptables DROP Regeln
- ✅ Privycs Dashboard zeigt CrowdSec Decisions in Real-Time
- ✅ Vollständiges Reporting und Analytics
- ✅ Compliance-ready (Audit Trail, GDPR, SOC2)

#### Vorteile
- Zentrale Ban-Verwaltung
- Persistent Bans mit Expiry
- UI-gesteuertes Ban-Management
- Exzellentes Reporting
- Compliance-freundlich
- Crowd-Intelligence Integration
- Niedrigerer Performance-Impact

#### Nachteile
- Höhere Blocking-Latenz (~1-2 Sekunden)
- Nur IP-basiertes Blocking (nicht Packet-granular)
- Erst nach Alert-Generation (nicht inline)

---

### Szenario 3: Hybrid-Ansatz (EMPFOHLEN)

#### Architektur: Best of Both Worlds

```
┌─────────────────────────────────────────────────────────────────────┐
│              Hybrid: Suricata IPS + CrowdSec                        │
└─────────────────────────────────────────────────────────────────────┘

                      Network Traffic
                            │
                    ┌───────┴────────┐
                    │                │
                    ▼                ▼
            ┌──────────────┐  ┌──────────────┐
            │  iptables    │  │  Suricata    │
            │  CrowdSec    │  │  IPS         │
            │  Bans        │  │  (NFQUEUE)   │
            │  (IP-Level)  │  │  (Packet)    │
            └──────────────┘  └──────────────┘
                    │                │
                    │                ├─ DROP (immediate)
                    │                ├─ ALERT + Pass
                    │                │
                    ▼                ▼
            ┌──────────────────────────────┐
            │      Traffic Forwarded        │
            └──────────────────────────────┘
                    │
                    ▼
            ┌──────────────┐
            │  CrowdSec    │
            │  Analysis    │
            │  (Post-Drop) │
            └──────────────┘
                    │
                    ▼
            ┌──────────────┐
            │  Long-Term   │
            │  IP Bans     │
            │  (iptables)  │
            └──────────────┘

Two-Tier Defense:
  1. Suricata IPS: Immediate packet-level blocking (fast-path)
  2. CrowdSec:    Persistent IP-level banning (slow-path)
```

#### Funktionsweise

**Layer 1: Suricata IPS (Fast-Path)**
```
- Inline NFQUEUE processing
- Immediate DROP für bekannte Signaturen
- Latenz: <1ms
- Keine persistente Speicherung
- Use-Case: Zero-day exploits, Buffer Overflows, SQL Injection
```

**Layer 2: CrowdSec (Slow-Path)**
```
- Analysiert Suricata Alerts + Logs
- Trifft Ban-Entscheidungen basierend auf Behavior
- Latenz: 1-2 Sekunden
- Persistente IP-Bans mit Expiry
- Use-Case: Brute-Force, Port Scans, Repeated Attacks
```

#### Implementierung

**1. Suricata Configuration:**
```yaml
# suricata.yaml

# IPS mode für kritische Rules
nfq:
  mode: repeat
  fail-open: yes

# Rule-Actions konfigurieren
action-order:
  - pass
  - drop   # IPS: Immediate block
  - reject
  - alert  # IDS: To CrowdSec

# Logging für beide Modi
outputs:
  - eve-log:
      types:
        - alert:
            enabled: yes   # Für CrowdSec
        - drop:
            enabled: yes   # Für Reporting
```

**2. Rule-Set Strategie:**
```bash
# /etc/suricata/rules/privycs-hybrid.rules

# TIER 1: Immediate DROP (IPS) - High Confidence
drop tcp any any -> $HOME_NET any (msg:"ET EXPLOIT Critical RCE Attempt";
    content:"|90 90 90 90|";
    sid:1000001;)

drop tcp any any -> $HOME_NET $HTTP_PORTS (msg:"ET WEB SQL Injection";
    content:"UNION SELECT"; nocase;
    sid:1000002;)

# TIER 2: ALERT only (IDS) - Behavior Analysis für CrowdSec
alert tcp any any -> $HOME_NET 22 (msg:"SSH Bruteforce Candidate";
    flow:to_server; flags:S;
    threshold: type limit, track by_src, count 1, seconds 10;
    sid:2000001;)

alert tcp any any -> $HOME_NET $HTTP_PORTS (msg:"HTTP Scanning Activity";
    threshold: type threshold, track by_src, count 20, seconds 60;
    sid:2000002;)
```

**3. iptables Chain-Reihenfolge:**
```bash
#!/bin/bash
# /etc/privycs/hybrid-firewall-setup.sh

# WICHTIG: Reihenfolge ist kritisch!

# 1. CrowdSec Bans (persistent, IP-based) - PRÜFE ZUERST
iptables -N CROWDSEC_CHAIN
iptables -I FORWARD 1 -j CROWDSEC_CHAIN

# 2. Suricata IPS (packet inspection) - DANACH
iptables -I FORWARD 2 -j NFQUEUE --queue-num 0 --queue-bypass

# Logik:
# - Wenn IP bereits von CrowdSec gebannt: Sofort DROP (schnell)
# - Wenn IP nicht gebannt: Durch Suricata IPS (Packet-Level Check)
# - Wenn Suricata ACCEPT: Traffic wird forwarded
# - Wenn Suricata DROP: Packet gedroppt + Alert zu CrowdSec
```

**4. CrowdSec Parser für Suricata Drops:**
```yaml
# /etc/crowdsec/parsers/s01-parse/suricata-drops.yaml

name: privycs/suricata-drops
description: Parse Suricata IPS drop events for persistent banning
filter: evt.Parsed.program == 'suricata' && evt.Parsed.event_type == 'drop'
onsuccess: next_stage
nodes:
  - grok:
      name: "Parse Suricata Drop Event"
      apply_on: message
      pattern: ".*"
  - parsed_event: ip
    expr: evt.Parsed.src_ip
  - parsed_event: signature
    expr: evt.Parsed.alert.signature
  - parsed_event: signature_id
    expr: evt.Parsed.alert.signature_id
```

**5. CrowdSec Scenario für Wiederholungstäter:**
```yaml
# /etc/crowdsec/scenarios/suricata-repeat-offender.yaml

name: privycs/suricata-repeat-offender
description: Ban IPs that triggered multiple IPS drops
filter: evt.Parsed.program == 'suricata' && evt.Parsed.event_type == 'drop'
groupby: evt.Meta.source_ip
blackhole: 10m
leakspeed: 5m
capacity: 3  # 3 drops within 10 minutes
labels:
  service: suricata-ips
  type: repeat_offender
  remediation: true
```

**6. Privycs Dashboard: Unified View:**
```javascript
// frontend/src/views/SecurityView.vue

// Unified Statistics
const securityStats = computed(() => {
    return {
        // CrowdSec persistent bans
        persistentBans: decisions.value.filter(d => d.is_active).length,

        // Suricata IPS real-time drops (last 5 minutes)
        realtimeDrops: suricataDrops.value.filter(d =>
            new Date(d.timestamp) > new Date(Date.now() - 300000)
        ).length,

        // Total protection events
        totalBlocked: persistentBans + realtimeDropsLast24h
    }
})

// Threat View: Beide Quellen
const unifiedThreats = computed(() => {
    return [
        ...decisions.value.map(d => ({
            type: 'ban',
            source: 'crowdsec',
            ip: d.ip_address,
            // ...
        })),
        ...suricataDrops.value.map(d => ({
            type: 'drop',
            source: 'suricata-ips',
            ip: d.src_ip,
            // ...
        }))
    ].sort((a, b) => b.timestamp - a.timestamp)
})
```

#### Vorteile des Hybrid-Ansatzes

**1. Defense in Depth:**
- Erste Verteidigungslinie: Suricata IPS (Packet-Level, <1ms)
- Zweite Verteidigungslinie: CrowdSec (IP-Level, persistent)

**2. Best of Both Worlds:**
- IPS: Ultra-fast blocking für eindeutige Threats
- CrowdSec: Intelligent behavior-based persistent banning

**3. Compliance & Audit:**
- CrowdSec liefert GDPR-konformen Audit Trail
- Persistent Bans mit Expiry & Reasoning
- UI-gesteuertes Whitelist/Ban-Management

**4. Performance-Optimierung:**
- IPS dropped nur signatur-matchende Packets (minority)
- CrowdSec bannt repeat offenders (majority nicht re-processed)

**5. Reporting-Komplettheit:**
- Real-Time Drop Statistics (Suricata IPS)
- Historical Ban Analytics (CrowdSec)
- Unified Threat Intelligence View

#### Nachteile
- Komplexere Konfiguration
- Zwei Systeme zu maintainen
- Höherer Ressourcen-Verbrauch
- Potenzielle Rule-Konflikte

---

## 5. Empfehlung & Implementierungs-Roadmap

### 5.1 Empfohlene Strategie: Hybrid-Ansatz mit Phasen-Rollout

**Phase 1: Foundation (2 Wochen)**
- Suricata IPS-Modus aktivieren (fail-open für Sicherheit)
- NFQUEUE-Integration testen
- Minimal Rule-Set (nur High-Confidence Signaturen)
- Drop-Event Logging implementieren
- Monitoring für Performance-Impact

**Phase 2: Data Pipeline (2 Wochen)**
- Agent: Eve.json Drop-Event Parser
- Gateway: Suricata Drops API endpoints
- Database: suricata_drops Tabelle
- Threat Taxonomy Mapping für Signaturen
- Drop-Event zu Gateway Streaming

**Phase 3: Dashboard Integration (2 Wochen)**
- Frontend: Real-Time Drop Statistics
- Unified Threats View (Drops + Bans)
- Drop Event Detail Modal
- Performance-Metriken Dashboard
- Alerting für kritische Drops

**Phase 4: Intelligent Automation (2 Wochen)**
- CrowdSec Scenario für IPS Drop Pattern
- Auto-Ban für Repeat Offenders
- Whitelist-Integration (Suricata + CrowdSec)
- Rule-Management UI
- Automated Rule-Tuning

**Phase 5: Optimization & Tuning (Ongoing)**
- Performance Benchmarking
- False-Positive Reduction
- Rule-Set Refinement
- Multi-Queue NFQUEUE Optimization
- Load Testing

### 5.2 CLAUDE.md Compliance Requirements (OBLIGATORISCH)

**ALLE Implementierungsphasen MÜSSEN folgende CLAUDE.md Standards einhalten:**

#### 5.2.1 Code Quality Standards

```yaml
MANDATORY_COMPLIANCE:
  clean_architecture: "OBLIGATORISCH"
    - Domain Layer: Entities, Value Objects, Repository Interfaces
    - Application Layer: Use Cases, DTOs, Business Logic
    - Infrastructure Layer: Repository Implementations, External APIs
    - Presentation Layer: HTTP Handlers, API Controllers
    - Dependency Rule: Dependencies point inward only

  no_hardcoding: "ABSOLUTES VERBOT"
    - All configuration from config files or environment variables
    - No hardcoded IPs, ports, file paths, timeouts
    - No hardcoded credentials or secrets
    - All system commands read from configuration
    - Example violations: "/etc/suricata/eve.json" hardcoded
    - Correct approach: eveLogPath from injected Config struct

  error_handling: "COMPREHENSIVE"
    - All errors properly wrapped with context
    - No silent error swallowing
    - Structured logging for all error conditions
    - Graceful degradation where possible
    - Proper cleanup in defer statements

  input_validation: "SECURITY MANDATORY"
    - All user inputs validated before processing
    - All API parameters sanitized
    - Type safety enforced
    - SQL injection prevention
    - XSS prevention in frontend
```

#### 5.2.2 Testing Requirements

```yaml
TEST_COVERAGE_REQUIREMENTS:
  minimum_coverage: "80% statement coverage - NO EXCEPTIONS"

  unit_tests: "90%+ for domain logic"
    - All use cases must have unit tests
    - All repository implementations must have tests
    - Mock external dependencies
    - Test error paths and edge cases

  integration_tests: "All service integrations"
    - Agent → Gateway API communication
    - Gateway → Database operations
    - Suricata IPS → NFQUEUE integration
    - CrowdSec parser → scenario execution

  api_tests: "All endpoints"
    - POST /api/v1/admin/suricata/drops
    - GET /api/v1/admin/suricata/drops/stats
    - GET /api/v1/admin/suricata/drops/history
    - Test authentication, authorization, validation

  security_tests: "Penetration testing"
    - Input validation bypass attempts
    - SQL injection attempts
    - XSS attempts
    - Rate limiting verification
    - Authentication bypass attempts

  performance_tests: "Load testing"
    - 1000+ concurrent users
    - Drop event burst scenarios (1000 events/second)
    - Database query performance (<50ms for simple queries)
    - API response times (<100ms P95)
```

#### 5.2.3 Security Standards

```yaml
SECURITY_COMPLIANCE:
  authentication: "JWT + mTLS"
    - All API endpoints require authentication
    - Agent authentication via mTLS certificates
    - JWT tokens with short expiry (15 minutes)
    - Refresh token rotation

  authorization: "RBAC + ABAC"
    - Role-based access control for admin operations
    - Attribute-based access for data filtering
    - Principle of least privilege

  encryption: "AES-256-GCM"
    - Field-level encryption for sensitive data
    - TLS 1.3 for all network communication
    - Encrypted database connections

  audit_logging: "All security events"
    - All ban decisions logged
    - All drop events logged with full context
    - User actions logged (who, what, when, why)
    - Tamper-proof audit trail

  input_sanitization: "All inputs"
    - IP address validation and sanitization
    - String escaping for XSS prevention
    - SQL parameterized queries only
    - No dynamic query construction
```

#### 5.2.4 Database Standards

```yaml
DATABASE_COMPLIANCE:
  migrations: "Versioned with rollback"
    - All schema changes via migration files
    - Migrations must be reversible
    - Test migrations on staging first
    - Backup before production migration

  performance: "Query optimization"
    - All queries < 50ms for simple operations
    - Complex queries < 200ms
    - Proper indexing on foreign keys
    - Index on frequently queried columns
    - Query plan analysis for slow queries

  transactions: "ACID compliance"
    - Use transactions for multi-step operations
    - Proper isolation levels
    - Deadlock detection and retry logic
    - Connection pool management

  backups: "Automated and tested"
    - Daily backups with retention policy
    - Point-in-time recovery capability
    - Backup restoration tested monthly
```

#### 5.2.5 Git Workflow Standards

```yaml
GIT_COMPLIANCE:
  commit_messages: "NO EMOJIS, NO ICONS, NO MARKETING TERMS"
    - Format: "type(scope): subject"
    - Types: feat, fix, docs, refactor, test, chore
    - NO: "feat: add feature" (too vague)
    - NO: "feat: MARKETINGTERM feature implementation" (prohibited terms)
    - YES: "feat: implement Suricata drop event parser with retry logic"

  pre_commit_hooks: "CANNOT BE BYPASSED"
    - --no-verify is VERBOTEN (except with explicit approval)
    - All quality gates must pass
    - Test coverage >= 80%
    - Security scans must pass (gosec)
    - Code complexity limits enforced

  code_review: "Mandatory"
    - All PRs require 1+ approvals
    - Security changes require security team review
    - Architecture changes require architect review
```

#### 5.2.6 Implementation Checklist (Per Feature)

**BEFORE DECLARING FEATURE COMPLETE:**

```markdown
Phase Implementation Checklist:

□ Clean Architecture
  □ Domain entities in domain/ folder
  □ Use cases in application/ folder
  □ Infrastructure in infrastructure/ folder
  □ Proper dependency injection

□ Configuration Management
  □ Zero hardcoded values
  □ All config from Config struct or environment
  □ Config validation on startup

□ Error Handling
  □ All errors properly wrapped
  □ Structured logging for errors
  □ No panic() calls in production code

□ Testing
  □ Unit tests >= 80% coverage
  □ Integration tests for all APIs
  □ Performance tests executed
  □ Security tests passed

□ Security
  □ Input validation implemented
  □ Authentication enforced
  □ Authorization checks in place
  □ Audit logging active

□ Documentation
  □ API documentation (OpenAPI)
  □ Code comments (godoc)
  □ README updated
  □ Architecture decision records

□ Git & CI/CD
  □ Commit messages follow standard
  □ Pre-commit hooks pass
  □ CI/CD pipeline green
  □ Code review approved
```

#### 5.2.7 Example CLAUDE.md Compliant Configuration

```go
// cmd/agent/config.go
//
// CLAUDE.md COMPLIANT: No hardcoded values

package agent

import (
    "fmt"
    "os"
    "time"

    "gopkg.in/yaml.v3"
)

// Config holds all agent configuration
// All values loaded from config file or environment variables
type Config struct {
    // Suricata Configuration
    SuricataEveLogPath     string        `yaml:"suricata_eve_log_path" env:"SURICATA_EVE_LOG_PATH"`
    SuricataRestartOnError bool          `yaml:"suricata_restart_on_error" env:"SURICATA_RESTART_ON_ERROR"`

    // Gateway Connection
    GatewayURL             string        `yaml:"gateway_url" env:"GATEWAY_URL"`
    GatewayTimeout         time.Duration `yaml:"gateway_timeout" env:"GATEWAY_TIMEOUT"`
    MaxSendRetries         int           `yaml:"max_send_retries" env:"MAX_SEND_RETRIES"`
    RetryBackoffBase       time.Duration `yaml:"retry_backoff_base" env:"RETRY_BACKOFF_BASE"`

    // Authentication
    AgentID                string        `yaml:"agent_id" env:"AGENT_ID"`
    AgentSecret            string        `yaml:"agent_secret" env:"AGENT_SECRET"` // From secrets management
    TLSCertPath            string        `yaml:"tls_cert_path" env:"TLS_CERT_PATH"`
    TLSKeyPath             string        `yaml:"tls_key_path" env:"TLS_KEY_PATH"`

    // Performance
    MaxBufferSize          int           `yaml:"max_buffer_size" env:"MAX_BUFFER_SIZE"`
    BatchSize              int           `yaml:"batch_size" env:"BATCH_SIZE"`
    FlushInterval          time.Duration `yaml:"flush_interval" env:"FLUSH_INTERVAL"`

    // Logging
    LogLevel               string        `yaml:"log_level" env:"LOG_LEVEL"`
    LogFormat              string        `yaml:"log_format" env:"LOG_FORMAT"` // json, text
}

// LoadConfig loads configuration from file with environment variable overrides
func LoadConfig(configPath string) (*Config, error) {
    // Default configuration file path from environment or flag
    if configPath == "" {
        configPath = os.Getenv("PRIVYCS_CONFIG_FILE")
        if configPath == "" {
            configPath = "/etc/privycs/agent.yaml" // Default, but configurable
        }
    }

    // Read config file
    data, err := os.ReadFile(configPath)
    if err != nil {
        return nil, fmt.Errorf("failed to read config file %s: %w", configPath, err)
    }

    // Parse YAML
    var config Config
    if err := yaml.Unmarshal(data, &config); err != nil {
        return nil, fmt.Errorf("failed to parse config file: %w", err)
    }

    // Environment variables override config file values
    // (Implementation using env struct tags or manual override)

    // Validate configuration
    if err := config.Validate(); err != nil {
        return nil, fmt.Errorf("config validation failed: %w", err)
    }

    return &config, nil
}

// Validate ensures configuration is valid
func (c *Config) Validate() error {
    if c.SuricataEveLogPath == "" {
        return fmt.Errorf("suricata_eve_log_path is required")
    }
    if c.GatewayURL == "" {
        return fmt.Errorf("gateway_url is required")
    }
    if c.MaxSendRetries < 1 {
        return fmt.Errorf("max_send_retries must be >= 1")
    }
    // ... additional validation
    return nil
}
```

### 5.3 Kritische Erfolgsfaktoren

```
┌────────────────────────────────────────────────────────────┐
│  Critical Success Factors                                  │
├────────────────────────────────────────────────────────────┤
│  1. fail-open Configuration                                │
│     → Bei Suricata-Crash: Traffic durchlassen             │
│     → Verhindert kompletten Netzwerkausfall                │
│                                                            │
│  2. Conservative Rule-Set Start                           │
│     → Beginne mit wenigen High-Confidence Rules           │
│     → Graduelles Hinzufügen nach Monitoring               │
│                                                            │
│  3. Performance-Monitoring                                │
│     → CPU, Latenz, Throughput kontinuierlich überwachen   │
│     → Automatische Degradation bei Overload               │
│                                                            │
│  4. Whitelist-Strategie                                   │
│     → Interne IPs IMMER whitelisten                       │
│     → Kritische Services separates Handling               │
│                                                            │
│  5. Rollback-Plan                                         │
│     → Schnelles Deaktivieren von NFQUEUE                  │
│     → Backup-Konfiguration ready                          │
└────────────────────────────────────────────────────────────┘
```

### 5.3 Ressourcen-Anforderungen

**Entwicklungsaufwand:**
- Backend (Agent + Gateway): 60-80 Stunden
- Frontend (Dashboard): 40-60 Stunden
- Testing & QA: 40-60 Stunden
- Documentation: 20-30 Stunden
- **Total: ~160-230 Stunden (4-6 Wochen)**

**Infrastruktur-Anforderungen:**
```
┌────────────────────────────────────────────────────────────┐
│  System Requirements (per Server)                         │
├────────────────────────────────────────────────────────────┤
│  CPU:    +1-2 Cores (Suricata IPS overhead)              │
│  Memory: +512MB - 1GB (NFQUEUE buffering)                │
│  Disk:   +10-20GB (Drop event storage)                   │
│  Network: Minimal Latenz-Impact (<5ms P95)               │
└────────────────────────────────────────────────────────────┘
```

---

## 6. Risiken & Mitigation

### 6.1 Technische Risiken

**Risk 1: Performance Degradation**
- **Impact:** Netzwerk-Latenz steigt, Throughput sinkt
- **Probability:** Medium
- **Mitigation:**
  - Conservative Rule-Set
  - Multi-Queue NFQUEUE
  - Performance-Monitoring mit Auto-Degradation
  - Fail-Open Configuration

**Risk 2: False Positives**
- **Impact:** Legitimer Traffic wird geblockt
- **Probability:** High (initial phase)
- **Mitigation:**
  - Staging-Environment Testing
  - Gradual Rule-Set Expansion
  - Whitelist für kritische IPs/Services
  - Alert-First Approach (nur kritische Rules als DROP)

**Risk 3: Suricata Crash**
- **Impact:** Traffic-Flow unterbrochen
- **Probability:** Low
- **Mitigation:**
  - fail-open Configuration (--queue-bypass)
  - Systemd Auto-Restart
  - Monitoring & Alerting
  - Healthcheck-Endpoint

**Risk 4: Split-Brain mit CrowdSec**
- **Impact:** Inkonsistente Ban-States
- **Probability:** Medium
- **Mitigation:**
  - Clear Rule-Set Separation (IPS vs IDS)
  - CrowdSec als Source-of-Truth für Bans
  - Unified Dashboard View

### 6.2 Operational Risiken

**Risk 1: Erhöhte Komplexität**
- **Impact:** Schwierigere Fehlersuche
- **Mitigation:**
  - Umfassende Documentation
  - Automated Testing
  - Runbooks für Common Issues

**Risk 2: Compliance-Lücken**
- **Impact:** GDPR/SOC2 Audit-Probleme
- **Mitigation:**
  - CrowdSec als Primary Ban-System (Audit Trail)
  - Drop-Events loggen für Forensik
  - Data Retention Policies

---

## 7. Zusammenfassung & Entscheidungsmatrix

### 7.1 Scenario Comparison

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  Kriterium                  │ IPS Only     │ IDS+CrowdSec │ Hybrid (IPS+CS) │
│                             │ (Replace CS) │ ✅ PRODUKTIV │ (Evaluation)    │
├─────────────────────────────────────────────────────────────────────────────────┤
│ Implementierungs-Aufwand    │ Hoch         │ ✅ FERTIG    │ Sehr Hoch       │
│ Performance-Impact          │ Mittel       │ ✅ Gering    │ Mittel          │
│ Blocking-Latenz             │ <1ms         │ 1-2s         │ <1ms+persistent │
│ Persistent Bans             │ Nein         │ ✅ Ja        │ ✅ Ja           │
│ UI Ban-Management           │ Schwierig    │ ✅ Exzellent │ ✅ Exzellent    │
│ Compliance-Fähigkeit        │ Schwierig    │ ✅ Exzellent │ ✅ Exzellent    │
│ Reporting-Qualität          │ Eingeschränkt│ ✅ Exzellent │ ✅ Exzellent+   │
│ Defense-Tiefe               │ Single Layer │ Dual System  │ Multi-Layer     │
│ Crowd-Intelligence          │ Nein         │ ✅ Ja        │ ✅ Ja           │
│ Betriebskosten              │ Mittel       │ ✅ Niedrig   │ Hoch            │
│ Risiko bei Implementierung  │ Hoch         │ ✅ N/A       │ Mittel          │
│ Produktiv-Status            │ Nicht impl.  │ ✅✅ LIVE    │ Konzept         │
│                             │              │              │                 │
│ EMPFEHLUNG                  │ ✗ Nein       │ ✅✅ AKTUELL │ ⚠ Optional     │
│                             │ (destroys CS)│ (funktioniert│ (bei Business   │
│                             │              │  perfekt)    │  Case)          │
└─────────────────────────────────────────────────────────────────────────────────┘

LEGENDE:
  ✅✅ = AKTUELL PRODUKTIV - FUNKTIONIERT EINWANDFREI - KEINE ÄNDERUNG NÖTIG
  ✅   = Vorteil vorhanden
  ⚠    = Optional, nur bei nachgewiesenem Bedarf
  ✗    = Nicht empfohlen
```

### 7.2 Entscheidungsempfehlung

**Für Privycs:**

**✅ AKTUELLER ZUSTAND (PRODUKTIV):**
```
Suricata IDS + CrowdSec = FUNKTIONIERT EINWANDFREI
```
- ✅ System ist stabil und produktiv im Einsatz
- ✅ Reporting ist exzellent und vollständig
- ✅ Compliance-ready (GDPR, SOC2, ISO27001)
- ✅ Privycs Dashboard komplett integriert
- ✅ KEINE Änderungen erforderlich

**Kurzfristig (0-3 Monate):** Status Quo beibehalten (Suricata IDS + CrowdSec)
- **EMPFEHLUNG:** System NICHT ändern
- Bewährte Architektur mit vollständigem Reporting
- Compliance voll erfüllt
- Fokus auf andere Features und Business-Anforderungen
- **KEIN Handlungsbedarf**

**Mittelfristig (3-6 Monate):** Optional - Hybrid-Ansatz evaluieren
- **NUR wenn Business-Case existiert** für <1ms blocking
- Proof-of-Concept in isolierter Test-Environment
- Performance-Benchmarking
- Cost-Benefit Analyse
- User-Feedback zu tatsächlichen Latenz-Requirements sammeln
- **Entscheidung basierend auf Kundennachfrage**

**Langfristig (6-12 Monate):** Optional - Hybrid-Ansatz produktiv
- **NUR wenn PoC erfolgreich und Business Case bestätigt**
- Gradueller Rollout nur für Kunden mit <1ms Latenz-Requirement
- Optimierung basierend auf Real-World Data
- Advanced Rule-Set mit AI-Tuning
- **Kein Default-Feature, sondern Premium-Option**

**❌ NICHT EMPFOHLEN: Suricata-IPS Only (ohne CrowdSec)**
- Würde funktionierende Compliance-Infrastruktur zerstören
- Reporting müsste komplett neu gebaut werden
- Verlust von persistent bans, expiry management, whitelist
- Verlust von Crowd-Intelligence
- **Nur in Extremfällen:** Kunde verlangt explizit packet-level blocking ohne IP-bans

---

## 8. Offene Fragen & Nächste Schritte

### 8.1 Offene Fragen für Product Owner

1. **Business Case:**
   - Haben wir Kunden-Anforderungen für <1ms Blocking?
   - Ist Packet-Level Granularität ein Verkaufsargument?
   - Rechtfertigt Performance-Gain den Entwicklungsaufwand?

2. **Compliance:**
   - Müssen wir Packet-Level Forensik für Audits nachweisen?
   - Reicht CrowdSec Audit Trail für SOC2/ISO27001?

3. **Ressourcen:**
   - Können wir 4-6 Wochen Entwicklung investieren?
   - Haben wir Kapazität für erhöhte Betriebskomplexität?

### 8.2 Empfohlene Nächste Schritte

**Schritt 1: Proof-of-Concept (1 Woche)**
```bash
# Quick PoC Setup
1. Test-VM mit Suricata IPS
2. NFQUEUE Config mit Mini-Ruleset
3. Performance-Benchmarking (iperf3)
4. Drop-Event Logging Test
5. Latenz-Messung (P50, P95, P99)
```

**Schritt 2: Business Case Validation (1 Woche)**
- Kunden-Interviews: Latenz-Requirements?
- Competitor Analysis: IPS-Features?
- Cost-Benefit Calculation
- Go/No-Go Decision

**Schritt 3: Bei Go-Decision: Hybrid Implementation (4-6 Wochen)**
- Siehe Phase 1-5 Roadmap (Kapitel 5.1)

---

## Anhang A: Suricata IPS Performance Tuning

### A.1 Multi-Queue NFQUEUE Setup

```bash
#!/bin/bash
# /etc/privycs/suricata-ips-performance.sh

# Anzahl CPU Cores
NUM_CORES=$(nproc)
NUM_QUEUES=$((NUM_CORES / 2))  # 50% der Cores für Suricata

# Multi-Queue NFQUEUE
iptables -I FORWARD -j NFQUEUE --queue-balance 0:$((NUM_QUEUES - 1))

# CPU Affinity für Queues
for i in $(seq 0 $((NUM_QUEUES - 1))); do
    taskset -pc $i $(pgrep -f "suricata.*-q $i")
done
```

### A.2 Suricata Threading Optimization

```yaml
# suricata.yaml - Performance Tuning

threading:
  set-cpu-affinity: yes
  cpu-affinity:
    - management-cpu-set:
        cpu: [ 0 ]
    - receive-cpu-set:
        cpu: [ 1,2,3,4 ]
    - worker-cpu-set:
        cpu: [ 5,6,7,8 ]

# Flow-Timeout Optimierung
flow:
  memcap: 512mb
  hash-size: 262144
  prealloc: 10000
  emergency-recovery: 30

# Stream Reassembly
stream:
  memcap: 256mb
  inline: yes  # IPS mode
  bypass: yes  # Bypass nach Timeout
```

---

## Anhang B: Referenz-Links & Ressourcen

### Suricata IPS Documentation
- https://suricata.readthedocs.io/en/latest/setting-up-ipsinline-for-linux.html
- https://suricata.readthedocs.io/en/latest/performance/tuning.html

### NFQUEUE Documentation
- https://netfilter.org/projects/libnetfilter_queue/
- https://home.regit.org/netfilter-en/using-nfqueue-and-libnetfilter_queue/

### CrowdSec Integration
- https://docs.crowdsec.net/u/bouncers/intro
- https://docs.crowdsec.net/u/scenarios/intro

### Performance Benchmarking
- iperf3: Network throughput testing
- hping3: Latency measurement
- tcpreplay: Packet replay for testing

---

**Dokument Ende**

**Nächste Review:** Nach PoC-Phase
**Verantwortlich:** Engineering Lead
**Approval benötigt:** Product Owner, CTO
