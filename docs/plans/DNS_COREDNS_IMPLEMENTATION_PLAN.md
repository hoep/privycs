# CoreDNS Implementation Plan

**Datum:** 2025-12-18
**Status:** DRAFT - Awaiting Approval
**Autor:** Claude Code
**Compliance:** CLAUDE.md konform

---

## 1. Übersicht

### Ziel
Implementierung eines site-spezifischen DNS-Management-Systems mit CoreDNS, wobei:
- **Agent** den lokalen CoreDNS-Server betreibt und konfiguriert
- **Gateway** die DNS-Konfiguration verwaltet und via WebSocket an Agents pusht
- **Namespaces** den lokalen CoreDNS als DNS-Resolver verwenden

### Architektur-Prinzipien (CLAUDE.md Compliance)
- WebSocket-only Kommunikation zwischen Agent und Gateway
- Nur Gateway kommuniziert mit der Datenbank
- Auth-Middleware für alle API-Endpoints
- Clean Architecture (Domain → Application → Infrastructure)
- 80%+ Test Coverage
- Keine hardcodierten Werte

---

## 2. Komponenten-Architektur

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                                  GATEWAY                                        │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  ┌─────────────────────┐    ┌─────────────────────┐    ┌──────────────────┐    │
│  │   DNS Config API    │    │   WebSocket Handler │    │    Database      │    │
│  │  (Auth-Protected)   │───▶│  (Config Push)      │    │   (PostgreSQL)   │    │
│  └─────────────────────┘    └──────────┬──────────┘    └────────┬─────────┘    │
│                                        │                        │              │
│  Endpoints:                            │                        │              │
│  - GET/POST/PUT/DELETE                 │                        │              │
│    /api/v1/sites/{id}/dns              │                        │              │
│  - GET /api/v1/dns/metrics             │                        │              │
│                                        │                        │              │
└────────────────────────────────────────┼────────────────────────┼──────────────┘
                                         │ WebSocket              │
                                         │ (dns_config_sync)      │
                                         ▼                        │
┌─────────────────────────────────────────────────────────────────┼──────────────┐
│                                  AGENT                          │              │
├─────────────────────────────────────────────────────────────────┼──────────────┤
│                                                                 │              │
│  ┌─────────────────────┐    ┌─────────────────────┐            │              │
│  │  WebSocket Handler  │    │   CoreDNS Manager   │            │              │
│  │  (Config Receive)   │───▶│  (Start/Stop/Reload)│            │              │
│  └─────────────────────┘    └──────────┬──────────┘            │              │
│                                        │                        │              │
│  ┌─────────────────────┐    ┌──────────▼──────────┐            │              │
│  │  Metrics Collector  │◀───│   Corefile Generator│            │              │
│  │  (Prometheus Pull)  │    │                     │            │              │
│  └─────────────────────┘    └─────────────────────┘            │              │
│                                        │                        │              │
│                              ┌─────────▼─────────┐              │              │
│                              │     CoreDNS       │              │              │
│                              │   (Port 53)       │              │              │
│                              └─────────┬─────────┘              │              │
│                                        │                        │              │
│  ┌─────────────────────────────────────▼────────────────────┐   │              │
│  │                    VPN Namespaces                        │   │              │
│  │   ns-DE-FRA-MV-001  │  ns-US-NYC-MV-302  │  ...          │   │              │
│  │   resolv.conf:      │  resolv.conf:      │               │   │              │
│  │   nameserver 127.0.0.1 (oder 10.200.x.1)                 │   │              │
│  └──────────────────────────────────────────────────────────┘   │              │
│                                                                 │              │
└─────────────────────────────────────────────────────────────────┴──────────────┘
```

---

## 3. Datenbank-Schema

### Neue Tabelle: `dns_configurations`

```sql
CREATE TABLE dns_configurations (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(100) NOT NULL REFERENCES agents(id),

    -- Upstream DNS Servers (site-spezifisch)
    upstream_servers JSONB NOT NULL DEFAULT '["1.1.1.1", "8.8.8.8"]',

    -- DNS Options
    cache_ttl INTEGER DEFAULT 300,
    dnssec_enabled BOOLEAN DEFAULT true,
    logging_enabled BOOLEAN DEFAULT true,

    -- Custom Zones (optional)
    custom_zones JSONB DEFAULT '[]',
    -- Format: [{"zone": "privycs.local", "records": [{"name": "gateway", "type": "A", "value": "10.100.10.150"}]}]

    -- Search Domains
    search_domains JSONB DEFAULT '[]',

    -- Status
    is_active BOOLEAN DEFAULT true,
    last_sync_at TIMESTAMP WITH TIME ZONE,
    sync_status VARCHAR(20) DEFAULT 'pending',

    -- Audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(100),
    updated_by VARCHAR(100),

    UNIQUE(agent_id)
);

CREATE INDEX idx_dns_config_agent ON dns_configurations(agent_id);
```

### Neue Tabelle: `dns_metrics` (für Monitoring)

```sql
CREATE TABLE dns_metrics (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(100) NOT NULL,

    -- Metrics
    queries_total BIGINT DEFAULT 0,
    queries_per_second FLOAT DEFAULT 0,
    cache_hits BIGINT DEFAULT 0,
    cache_misses BIGINT DEFAULT 0,
    cache_hit_ratio FLOAT DEFAULT 0,

    -- Error Tracking
    upstream_errors BIGINT DEFAULT 0,
    nxdomain_count BIGINT DEFAULT 0,
    servfail_count BIGINT DEFAULT 0,

    -- Latency
    avg_response_time_ms FLOAT DEFAULT 0,
    p95_response_time_ms FLOAT DEFAULT 0,

    -- Timestamp
    recorded_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_dns_metrics_agent_time ON dns_metrics(agent_id, recorded_at DESC);
```

---

## 4. Gateway Implementation

### 4.1 Domain Layer

**File:** `cmd/gateway/dns_domain.go`

```
Entities:
- DNSConfiguration (agent_id, upstream_servers, cache_ttl, dnssec, custom_zones)
- DNSMetrics (queries, cache_hits, latency)
- DNSZone (zone_name, records)
- DNSRecord (name, type, value, ttl)

Value Objects:
- UpstreamServer (address, port, protocol)
- CacheSettings (ttl, max_size)
```

### 4.2 API Endpoints

**File:** `cmd/gateway/dns_api.go`

| Method | Endpoint | Auth | Beschreibung |
|--------|----------|------|--------------|
| GET | `/api/v1/sites/{agent_id}/dns` | Admin | DNS-Konfiguration abrufen |
| POST | `/api/v1/sites/{agent_id}/dns` | Admin | DNS-Konfiguration erstellen |
| PUT | `/api/v1/sites/{agent_id}/dns` | Admin | DNS-Konfiguration aktualisieren |
| DELETE | `/api/v1/sites/{agent_id}/dns` | Admin | DNS-Konfiguration löschen |
| GET | `/api/v1/dns/metrics` | Admin | Alle DNS-Metriken abrufen |
| GET | `/api/v1/sites/{agent_id}/dns/metrics` | Admin | Site-spezifische Metriken |
| POST | `/api/v1/sites/{agent_id}/dns/sync` | Admin | Manueller Config-Sync triggern |

### 4.3 WebSocket Message Types

**File:** `cmd/gateway/dns_websocket_handler.go`

```go
// Gateway → Agent
type DNSConfigSyncMessage struct {
    Type      string           `json:"type"`      // "dns_config_sync"
    AgentID   string           `json:"agent_id"`
    Config    DNSConfiguration `json:"config"`
    Timestamp int64            `json:"timestamp"`
}

// Agent → Gateway
type DNSConfigAckMessage struct {
    Type      string `json:"type"`      // "dns_config_ack"
    AgentID   string `json:"agent_id"`
    Success   bool   `json:"success"`
    Error     string `json:"error,omitempty"`
    Timestamp int64  `json:"timestamp"`
}

// Agent → Gateway
type DNSMetricsMessage struct {
    Type      string     `json:"type"`      // "dns_metrics"
    AgentID   string     `json:"agent_id"`
    Metrics   DNSMetrics `json:"metrics"`
    Timestamp int64      `json:"timestamp"`
}
```

---

## 5. Agent Implementation

### 5.1 CoreDNS Manager

**File:** `cmd/agent/coredns_manager.go`

```
Responsibilities:
- CoreDNS Binary Management (Start/Stop/Reload)
- Corefile Generation aus Gateway-Config
- Health Checks
- Graceful Reload ohne DNS-Ausfall
```

### 5.2 Corefile Generator

**File:** `cmd/agent/coredns_config_generator.go`

```
Input: DNSConfiguration from Gateway
Output: /etc/coredns/Corefile

Template:
.:53 {
    forward . {upstream_servers}
    cache {cache_ttl}
    prometheus :9153
    log
    errors
    health :8080
    ready :8081
}

{custom_zones}
```

### 5.3 WebSocket Handlers

**File:** `cmd/agent/dns_websocket_handler.go`

```
Handlers:
- handleDNSConfigSync() - Empfängt Config, generiert Corefile, reloaded CoreDNS
- sendDNSMetrics() - Sammelt Prometheus Metrics, sendet an Gateway
- sendDNSConfigAck() - Bestätigt Config-Sync an Gateway
```

### 5.4 Namespace DNS Integration

**File:** `cmd/agent/namespace_dns_resolver.go`

```
Responsibilities:
- Setzt resolv.conf in Namespaces auf lokalen CoreDNS
- Option A: nameserver 127.0.0.1 (wenn CoreDNS auf 0.0.0.0:53)
- Option B: nameserver 10.200.x.1 (wenn CoreDNS nur auf veth-Interface)
```

---

## 6. Datei-Struktur

```
cmd/
├── gateway/
│   ├── dns_domain.go              # Domain Entities
│   ├── dns_repository.go          # Database Operations
│   ├── dns_api.go                 # REST API Endpoints
│   ├── dns_api_test.go            # API Tests
│   ├── dns_websocket_handler.go   # WebSocket Handlers
│   └── dns_websocket_test.go      # WebSocket Tests
│
└── agent/
    ├── coredns_manager.go         # CoreDNS Lifecycle
    ├── coredns_manager_test.go    # Manager Tests
    ├── coredns_config_generator.go # Corefile Generation
    ├── coredns_config_test.go     # Config Tests
    ├── dns_websocket_handler.go   # WebSocket Handlers
    ├── dns_metrics_collector.go   # Prometheus Scraper
    └── namespace_dns_resolver.go  # Namespace Integration

scripts/
└── coredns/
    ├── install_coredns.sh         # Installation Script
    └── coredns.service            # Systemd Service File
```

---

## 7. Implementierungs-Reihenfolge

### Phase 1: Gateway Database & API (Tag 1-2)
1. Database Migration erstellen
2. DNS Domain Entities implementieren
3. DNS Repository implementieren
4. REST API Endpoints implementieren
5. Auth Middleware integrieren
6. Unit Tests schreiben

### Phase 2: Gateway WebSocket (Tag 2-3)
1. WebSocket Message Types definieren
2. Config Sync Handler implementieren
3. Metrics Receive Handler implementieren
4. Integration mit bestehendem WebSocket Router
5. Tests schreiben

### Phase 3: Agent CoreDNS Manager (Tag 3-4)
1. CoreDNS Installation Script
2. CoreDNS Manager implementieren
3. Corefile Generator implementieren
4. Health Check Integration
5. Tests schreiben

### Phase 4: Agent WebSocket & Metrics (Tag 4-5)
1. Config Receive Handler implementieren
2. Prometheus Metrics Collector implementieren
3. Integration mit bestehendem Agent WebSocket
4. Tests schreiben

### Phase 5: Namespace Integration (Tag 5-6)
1. Namespace DNS Resolver implementieren
2. Integration mit Overlay Startup
3. Integration Tests
4. End-to-End Tests

### Phase 6: Frontend UI (Tag 6-7)
1. DNS Configuration Page
2. DNS Metrics Dashboard
3. Site-spezifische DNS Settings

---

## 8. Test-Strategie

### Unit Tests (80%+ Coverage)
- DNS Domain Entity Validation
- Corefile Generation
- API Request/Response Handling
- WebSocket Message Parsing

### Integration Tests
- Gateway API → Database
- Agent → CoreDNS Lifecycle
- WebSocket Communication

### End-to-End Tests
- Full Config Sync Flow
- Namespace DNS Resolution
- Failover Scenarios

---

## 9. Sicherheitsaspekte

### API Security
- Alle Endpoints hinter Auth-Middleware (RequireAdmin)
- Rate Limiting auf DNS Config Endpoints
- Input Validation für alle Felder
- Sanitization von DNS Server Adressen

### CoreDNS Security
- CoreDNS läuft als non-root User
- Binding nur auf localhost oder interne Interfaces
- DNSSEC Validation aktiviert
- Logging für Audit Trail

### WebSocket Security
- Nur authentifizierte Agents können Config empfangen
- Message Validation auf beiden Seiten
- Replay Protection via Timestamps

---

## 10. Monitoring & Alerting

### Prometheus Metrics
- `coredns_dns_requests_total`
- `coredns_dns_response_time_seconds`
- `coredns_cache_hits_total`
- `coredns_cache_misses_total`
- `coredns_upstream_healthcheck_failures_total`

### Alerts
- CoreDNS Down
- High DNS Latency (>100ms)
- Low Cache Hit Ratio (<50%)
- Upstream DNS Failures

---

## 11. Rollback-Strategie

### Bei Problemen
1. Unbound bleibt als Fallback installiert
2. Feature Flag für DNS System (unbound/coredns)
3. Automatischer Fallback wenn CoreDNS unhealthy
4. Database Migration mit Rollback Script

---

## 12. Offene Fragen

1. **CoreDNS Binary Management**:
   - Soll CoreDNS als Systemd Service oder vom Agent direkt gestartet werden?
   - Empfehlung: Systemd Service, Agent triggert nur Reload

2. **Multi-CoreDNS Instanzen**:
   - Eine CoreDNS Instanz pro Agent oder pro Namespace?
   - Empfehlung: Eine pro Agent, alle Namespaces nutzen diese

3. **DNS-over-HTTPS/TLS**:
   - Soll DoH/DoT zu Upstream DNS unterstützt werden?
   - Empfehlung: Phase 2 Feature

---

## Approval

- [ ] Architektur Review
- [ ] Security Review
- [ ] Code Review Assignees
- [ ] Timeline Confirmed
