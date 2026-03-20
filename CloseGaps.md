# Privycs 2.0 — Competitive Gap Analysis & Implementation Roadmap

**Datum:** 17. Maerz 2026
**Vergleich:** Privycs vs. Pangolin (Reverse Proxy) vs. Netmaker (Mesh VPN)
**Status:** Strategische Planung — Priorisierte Gaps mit konkreten Implementierungsanweisungen
**Letztes Update:** 20. Maerz 2026

---

## Zusammenfassung

Privycs hat starke Alleinstellungsmerkmale (Multi-Protocol, Overlay Shield Routing, Domain-Level DNS Routing, IDS/IPS), aber es gibt Luecken gegenueber Pangolin (Browser-basierter Zugang, Identity-first Access) und Netmaker (Auto-Mesh, Failover, granulare ACLs). Dieses Dokument beschreibt 10 priorisierte Gaps mit vollstaendigen Implementierungsanweisungen.

**Bereits implementiert (kein Gap):** Exit-Failover (Prioritaet 1) — war bereits vollstaendig vorhanden in `workers/overlay_exit_health_rerouter.go`.
**Neu implementiert (17.03.2026):** Temporary Access / TTL auf Peers (Prioritaet 2) — `peer_expiry_worker.go`, DB `expires_at` Spalte, Frontend "Access Duration" Dropdown.
**Neu implementiert (18.03.2026):** Prometheus /metrics Export (Prioritaet 3) — `prometheus_metrics.go`, 29 Metrik-Familien, 342 Zeilen Output, keine externe Abhaengigkeit.
**Neu implementiert (19.03.2026):** Browser-based Web Access / Reverse Proxy (schliesst Pangolin-Gap) — vollstaendige Implementierung:
- Web Access Reverse Proxy mit httputil.ReverseProxy, Cookie-basierter Auth, WebSocket-Support
- Automatisierte Wildcard DNS (Cloudflare API) + Wildcard TLS Zertifikate (certbot/Let's Encrypt)
- Dynamische nginx Server-Block Generierung mit sudo
- Cross-subdomain Cookie Auth (Domain=.privycs.com) fuer alle Login-Methoden (Passwort, Passkey, MFA, OAuth)
- Frontend: Resource CRUD unter /web-access, Domain/Cert-Management unter /settings/web-access
- Health Checker (30s Intervall) mit animierten Status-Dots analog zu Service Discovery
**Neu implementiert (19.03.2026):** MTU Fragmentation Monitoring und Auto-Fix:
- Korrekte MTU fuer Overlay-Clients: WireGuard 1340, OpenVPN 1320, IPSec 1320 (double encapsulation)
- OpenVPN CCD Push fuer bestehende Clients ohne Config-Redownload
- IPSec iOS TunnelMTU in mobileconfig
- ICMP FragFails/FragCreates Kernel-Counter Erfassung pro Interface
- Fragmentation Timeseries mit voller Retention Pipeline (raw/1min/5min/hourly)
- MTU Warning Badges in allen VPN-Views (WireGuard, OpenVPN, IPSec, Unified)
- Analytics Tab unter /analytics/fragmentation mit ECharts
**Neu implementiert (19.03.2026):** CoreDNS Fix fuer Shielded/Overlay Clients:
- Forward-Plugin im catch-all :5353 Block (fehlte, verursachte SERVFAIL fuer externe Domains)
**Neu implementiert (20.03.2026):** Device Posture Checks (Prioritaet 7) — Zero Trust Verification:
- Agent PostureCollector (5min konfigurierbar): 13 Check-Types (OS, Firewall, Disk Encryption, CrowdSec, Suricata, WireGuard, OpenVPN, strongSwan, Auto-Updates, Antivirus, Kernel, Client Version)
- Posture Policies mit Rules Engine (6 Operatoren: equals, not_equals, gte, lte, contains, regex)
- Enforcement Actions: warn (Notification), block (iptables FORWARD DROP), quarantine (restricted traffic)
- Compliance Dashboard unter /access-control/device-posture mit HeadlessUI Stat Cards, sortierbare Tabellen, Pagination
- Manual Posture Check Trigger per Agent, konfigurierbares Intervall unter /settings/compliance
- Posture Report History als Audit Trail (90 Tage Retention)
**Neu implementiert (20.03.2026):** Traffic Flow Logging (Prioritaet 8) — Network Flow Monitoring:
- Agent TrafficFlowCollector (60s konfigurierbar): liest /proc/net/nf_conntrack, Fallback auf ss
- 4-Tier Timeseries (raw 6h, 1min 7d, 5min 30d, hourly 365d) mit Aggregation und Cleanup
- 5 API Endpoints: paginated list, top-destinations, top-sources, by-agent, summary
- Adaptive Table Selection (1min/5min/hourly basierend auf Zeitraum)
- Frontend unter /access-control/traffic-flows mit Summary Cards, HeadlessUI Filter Dropdowns, sortierbare Tabelle mit
  Pagination (20/Seite), Zeitfilter (1H/1D/1W/1M/1Y), Agent/Protocol/ICMP Filter, Raw Data/Aggregated Badge,
  Source IP Spalte, conntrack Accounting fuer echte Byte-Counter
**Neu implementiert (20.03.2026):** CrowdSec Deployment Progress Streaming:
- CrowdSecDeploymentModal.vue mit 7-Step Progress Tracker, Live Log Console, WebSocket Streaming
- Gateway CrowdSecDeploySessionManager mit Session-basiertem Message Routing
- Hub Update + 4 Essential Collections Auto-Install (linux, sshd, iptables, base-http-scenarios)
- Fix: apt DEBIAN_FRONTEND=noninteractive, double-sudo Bug, dangerous-chars in bash -c Pipe-Commands
**Neu implementiert (20.03.2026):** Suricata Ruleset Update Fix:
- Command Routing Fix: suricata_update_rules wurde nicht an Agent zugestellt (falscher Message-Type)
- Ruleset Version Fix: zeigte "1" statt korrekter Version (YAML Parser Bug)
- Frontend WebSocket Listener fuer Update-Result mit spezifischem Feedback Toast
**Neu implementiert (20.03.2026):** Quick Site-to-Site Wizard (ersetzt Auto-Mesh, Prioritaet 5):
- 3-Step Wizard Modal: Agent-Auswahl, Netzwerk-Konfiguration mit NetworkSelector, Review und Deploy
- Gateway orchestriert vollstaendig: Endpoint-Detection, Port-Suche, WireGuard Key-Generierung,
  Interface-Deployment (role=routing), bidirektionale Peers, Handshake-Verifizierung
- DB: site_to_site_links Tracking-Tabelle fuer Lifecycle Management
- Frontend: Tab unter /vpn/unified/connections/site-to-site, Sidebar-Eintrag unter VPN mit Badge
- Link-Cards mit visuellem Site-A <-> Site-B Diagramm, Status-Badge, Delete mit Cleanup auf beiden Agents
**Neu implementiert (20.03.2026):** Security Center UX Ueberarbeitung:
- Globaler Agent-Filter (HeadlessUI Dropdown) im /security Header, wirkt auf alle 6 Tabs
  (Metrics, Bans, Intrusion, Analytics, Audit, Geo)
- Severity-basiertes Farbschema: Critical=error(rot), High=warning(orange), Medium=info(blau),
  Low=neutral(grau) -- konsistent ueber /security und /alerts
- Standard-Card-Design fuer Blocklist/Banlist Detail-Cards (kein farbiger Rand, nur farbige Schrift/Icons)
- /alerts Tabelle: 7 Spalten auf 5 komprimiert (Agent+IP merged, Scenario+Category merged, 2-zeilig)
- Backend: CrowdSec decisions/history API unterstuetzt jetzt agent_id Filter
- GeoMap: selectedAgentId Prop mit Watch fuer automatisches Reload bei Filterwechsel

---

## PRIORITAET 1: Exit-Failover (Auto-Switch bei unhealthy Exit) -- BEREITS IMPLEMENTIERT

**Gap:** Wenn ein VPN-Exit-Peer ausfaellt, bleibt der Client ohne Verbindung. Kein automatisches Umschalten.
**Referenz:** Netmaker Business Tier — "Automated Failover", "HA Gateways"
**Status:** IMPLEMENTIERT -- Kein Gap mehr.

### Implementierung (bestehend)

- `cmd/gateway/workers/overlay_exit_health_rerouter.go` (596 Zeilen) — Vollstaendiger Exit-Failover-Worker
- `cmd/gateway/direct_health_checker.go` — Namespace-Ping-Tests alle 30s, setzt health_status
- Verdrahtet in `cmd/gateway/main.go:128-136` — Worker erstellt, gestartet, mit Gateway verbunden
- Immediate-Reroute via `TriggerImmediateReroute()` Channel wenn Exit unhealthy wird
- Cross-Protocol: WireGuard + OpenVPN Exits werden ueberwacht
- Geo-Policy-bewusst: Bevorzugt Exit im gleichen Land des Clients
- Reroute-History in `overlay_endpoint_history` Tabelle geloggt
- Frontend: `broadcastExitHealthChange()` sendet WebSocket-Events an Browser-Clients
- Agent: Routing-Update via `triggerRoutingUpdate()` -> `setup_overlay_client_routing` Command

---

## PRIORITAET 2: Temporary/Just-in-Time Access (TTL auf Peers) -- IMPLEMENTIERT

**Gap:** Peers sind permanent. Kein zeitlich begrenzter VPN-Zugang.
**Referenz:** Netmaker Enterprise — "Just-in-time access"; Pangolin — "Temporary share links"
**Status:** IMPLEMENTIERT (17. Maerz 2026)

### Implementierung (neu erstellt)

**Backend:**
- DB: `expires_at TIMESTAMP WITH TIME ZONE DEFAULT NULL` auf wireguard_peers, openvpn_clients, ipsec_connections
- `cmd/gateway/peer_expiry_worker.go` — PeerExpiryWorker (60s Intervall), deaktiviert abgelaufene Peers via Agent-Commands (remove_wireguard_peer, openvpn_kill_client, ipsec_terminate_sa), sendet Notifications + Frontend-WebSocket-Events
- `cmd/gateway/peers_api.go` — expires_at in GET-Response + UPDATE-Handler (mit clear_expiry Option + 15min Minimum-Validierung)
- `cmd/gateway/interfaces_peers_api.go` — expires_at in AddPeerRequest + INSERT Query
- Alle bestehenden Peers haben expires_at = NULL (permanent, unveraendert)

**Frontend (alle 8 Add-Dialoge, alle Protokolle, alle Modi):**
- AddSimplePeerModal.vue — WireGuard "Add Simple"
- AddExtendedPeerModal.vue — WireGuard "Add Manually" + "Add from Template" (templateFirstMode)
- AddFromTemplatePeerModal.vue — WireGuard "Add from Template" (standalone)
- AddSimpleClientModal.vue — OpenVPN "Add Simple"
- AddExtendedClientModal.vue — OpenVPN "Add Manually" + "Add from Template"
- AddFromTemplateClientModal.vue — OpenVPN "Add from Template" (standalone)
- AddSimpleIPSecConnectionModal.vue — IPSec "Add Simple"
- AddExtendedIPSecConnectionModal.vue — IPSec "Add Manually" + "Add from Template"
- ConnectClientsTab.vue — "Expires" Spalte mit Countdown ("3h 24m remaining"), gelb bei < 1h
- Alle Dialoge funktionieren identisch in PeersView UND UnifiedConnectionsView

### Implementierung

#### Datenbank

```sql
ALTER TABLE wireguard_peers ADD COLUMN expires_at TIMESTAMP WITH TIME ZONE DEFAULT NULL;
ALTER TABLE openvpn_clients ADD COLUMN expires_at TIMESTAMP WITH TIME ZONE DEFAULT NULL;
ALTER TABLE ipsec_connections ADD COLUMN expires_at TIMESTAMP WITH TIME ZONE DEFAULT NULL;
```

#### Backend (cmd/gateway/)

**Neue Datei: `peer_expiry_worker.go`**

```
Zweck: Periodisch abgelaufene Peers deaktivieren.

Architektur:
- PeerExpiryWorker struct, Start() mit time.Ticker (60 Sekunden)
- expireStale():
  1. SELECT id, interface_id, public_key FROM wireguard_peers
     WHERE expires_at IS NOT NULL AND expires_at < NOW() AND is_connected = true
  2. Fuer jeden: g.SendCommandAndWait(agentID, "remove_wireguard_peer", {interface, public_key})
  3. UPDATE wireguard_peers SET is_connected = false WHERE id = $1
  4. Analoge Logik fuer openvpn_clients und ipsec_connections
  5. Notification senden: "Peer X expired and was disconnected"

Integration: startBackgroundServices() -> go g.peerExpiryWorker.Start()
```

**API-Erweiterung in `cmd/gateway/peers_api.go`:**

```
HandleUpdatePeer: expires_at Feld im updateData struct hinzufuegen.
  var updateData struct {
    ...
    ExpiresAt *time.Time `json:"expires_at"` // null = permanent, ISO8601 = TTL
  }

Validierung:
- expires_at muss in der Zukunft liegen oder null sein
- Minimum: 15 Minuten (kein versehentliches sofortiges Ablaufen)
```

#### Frontend

**AddSimplePeerModal.vue + AddExtendedPeerModal.vue:**
```
Neues Feld nach "Assigned User":
  <div>
    <label>Access Duration (Optional)</label>
    <Listbox v-model="formData.expires_in">
      Optionen: No expiry, 1 hour, 4 hours, 8 hours, 24 hours, 7 days, 30 days, Custom
    </Listbox>
  </div>

Bei Save: expires_at = expires_in ? new Date(Date.now() + expires_in * 3600000).toISOString() : null
```

**Peer-Tabellen (ConnectClientsTab.vue, PeersView.vue):**
```
Neue Spalte "Expires" mit Countdown-Anzeige:
  <td v-if="peer.expires_at">
    <span :class="isExpiringSoon(peer) ? 'text-warning-600' : 'text-text-secondary'">
      {{ formatRelativeTime(peer.expires_at) }}
    </span>
  </td>
```

---

## PRIORITAET 3: Prometheus /metrics Export -- IMPLEMENTIERT

**Gap:** Metrics sind intern in der DB. Kein Standard-Export fuer externe Monitoring-Stacks.
**Referenz:** Netmaker Business — "Prometheus/Grafana metrics exporter"
**Status:** IMPLEMENTIERT (18. Maerz 2026)

### Implementierung (neu erstellt)

- `cmd/gateway/prometheus_metrics.go` — Plain-Text Prometheus Exposition Format (keine externe Dependency)
- Route: `GET /metrics` (public, kein Auth — Standard fuer Prometheus Scraping)
- 29 Metrik-Familien, 342 Zeilen Output bei aktueller Konfiguration
- Metriken: Gateway Info/Uptime, Agents, VPN Peers/Exits/Bandwidth pro Protokoll,
  Exit-Health + Latency pro Exit-Node, System CPU/Memory/Disk/Load/Network, WebSocket-Connections
- Alle Labels mit agent_id, protocol, name, country wo relevant

### Implementierung

#### Backend (cmd/gateway/)

**Neue Datei: `prometheus_metrics.go`**

```
Zweck: /metrics Endpoint im Prometheus-Format.

Abhaengigkeit: github.com/prometheus/client_golang/prometheus/promhttp

Metriken (alle mit Labels agent_id, interface_name wo relevant):
- privycs_peers_total{protocol="wireguard|openvpn|ipsec", status="connected|disconnected"}
- privycs_peers_bandwidth_bytes{peer_id, direction="rx|tx"}
- privycs_agent_status{agent_id, status="connected|disconnected"}
- privycs_overlay_exit_health{exit_name, status="healthy|unhealthy"}
- privycs_dns_queries_total{type="internal|external"}
- privycs_notifications_sent_total{type="email|pushover"}
- privycs_api_requests_total{method, path, status_code}
- privycs_websocket_connections_active

Route-Registration:
  router.Handle("/metrics", promhttp.Handler()).Methods("GET")
  // KEIN Auth-Middleware — Standard fuer Prometheus scraping
  // Optional: IP-Whitelist oder Basic-Auth via Konfiguration
```

#### Kein Frontend noetig

Prometheus/Grafana sind externe Tools. Optional: Link zu Grafana-Dashboard in der Admin-Settings-View.

---

## PRIORITAET 4: Peer-to-Peer ACLs (Micro-Segmentierung) -- BEREITS IMPLEMENTIERT (UEBERTRIFFT ANFORDERUNG)

**Gap:** Alle Peers auf einem Interface koennen miteinander kommunizieren. Keine Einschraenkung.
**Referenz:** Netmaker — "Access Control Lists (ACLs)" mit Device-Level Policies
**Status:** BEREITS IMPLEMENTIERT — Bestehendes System uebertrifft Netmaker-ACLs.

### Analyse (18. Maerz 2026)

Das bestehende 3-Schichten Access Control System deckt Enterprise-Anforderungen vollstaendig ab:
- User-to-Network Access mit Protokoll/Port-Granularitaet (full, ssh_only, web_only, rdp_only, custom)
- Group-to-Network Access mit hierarchischen User-Groups
- Unified Access Control Matrix mit Priority-System (1-1000), DENY-ueberschreibt-ALLOW
- Zeitbasierte Grants (starts_at, expires_at) mit Auto-Cleanup
- Wildcard-Support ("All Users" + "All Networks")
- Echtzeit iptables FORWARD Chain Enforcement via WebSocket Agent-Sync
- Audit Trail (network_access_audit_log)

Peer-to-Peer Isolation (VPN-Client A kann VPN-Client B nicht erreichen) ist theoretisch ein Gap,
aber bei der Privycs-Architektur (Shield-Clients routen zum Exit, Site-to-Site hat separate AllowedIPs)
praktisch nicht relevant. Kein Implementierungsbedarf.

### Implementierung

#### Datenbank

```sql
CREATE TABLE peer_acl_rules (
  id SERIAL PRIMARY KEY,
  interface_id INTEGER NOT NULL REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,
  source_peer_id INTEGER NOT NULL REFERENCES wireguard_peers(id) ON DELETE CASCADE,
  target_peer_id INTEGER NOT NULL REFERENCES wireguard_peers(id) ON DELETE CASCADE,
  action VARCHAR(10) NOT NULL DEFAULT 'allow', -- 'allow' or 'deny'
  enabled BOOLEAN NOT NULL DEFAULT true,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
  UNIQUE(interface_id, source_peer_id, target_peer_id)
);

-- Default policy per interface
ALTER TABLE wireguard_interfaces ADD COLUMN acl_default_policy VARCHAR(10) DEFAULT 'allow';
-- 'allow' = alle duerfen miteinander, ACL-Rules sind Deny-Regeln
-- 'deny' = niemand darf, ACL-Rules sind Allow-Regeln
```

#### Backend

**Neue Datei: `cmd/gateway/peer_acl_api.go`**

```
API Endpoints:
  GET    /api/v1/interfaces/{id}/acl          — ACL-Matrix laden
  PUT    /api/v1/interfaces/{id}/acl          — ACL-Matrix speichern
  GET    /api/v1/interfaces/{id}/acl/default  — Default-Policy
  PUT    /api/v1/interfaces/{id}/acl/default  — Default-Policy aendern

Route-Registration:
  router.HandleFunc("/api/v1/interfaces/{id}/acl",
    authMiddleware.CORSMiddleware(
      authMiddleware.SecurityHeadersMiddleware(
        authMiddleware.LoggingMiddleware(
          authMiddleware.RequireAuthentication(g.HandleGetACL))))).Methods("GET", "OPTIONS")

ACL-Enforcement:
  In cmd/agent/: iptables FORWARD Rules pro Peer-Paar generieren.
  Neuer WebSocket-Command: "sync_peer_acls"
  Agent erstellt: iptables -A FORWARD -s <peer_a_ip> -d <peer_b_ip> -j DROP
```

#### Frontend

**Neue Komponente: `components/peers/PeerACLMatrix.vue`**

```
Darstellung als Checkbox-Matrix:
  Spalten = Peers, Zeilen = Peers
  Checkbox an = Kommunikation erlaubt
  Checkbox aus = Kommunikation blockiert

Oeffnen via: Button in Interface-Detail-View "Manage ACLs"
```

---

## PRIORITAET 5: Auto-Mesh Mode -- ERSETZT DURCH QUICK SITE-TO-SITE WIZARD

**Gap:** Kein automatisches Full-Mesh wo jeder Peer direkt mit jedem anderen kommunizieren kann.
**Referenz:** Netmaker Kernfeature — "Mesh Network", automatische Peer-Discovery
**Status:** ERSETZT (20. Maerz 2026) -- Quick Site-to-Site Wizard implementiert statt Full-Mesh.

**Analyse (20.03.2026):** Auto-Mesh ist architektonisch inkompatibel mit Privycs' Staerken
(Shield/Overlay Privacy, Cross-Protocol Routing, Zero-Trust ACLs). Full-Mesh skaliert O(n^2)
und widerspricht dem hierarchischen Routing-Modell. Stattdessen: Quick Site-to-Site Wizard
der den einzigen echten Mehrwert von Mesh (vereinfachte Multi-Site-Vernetzung) liefert
mit 10% des Aufwands.

**Quick Site-to-Site Wizard (implementiert):**
- 3-Step Modal: Select Sites -> Configure Networks -> Review & Deploy
- Gateway orchestriert: Endpoint-Detection, Port-Suche, Key-Generierung, Interface-Deployment,
  bidirektionale Peers, Handshake-Verifizierung -- alles in einem API-Call
- NetworkSelector Integration: Networks aus dem Connectivity-Katalog waehlen statt CIDRs tippen
- Frontend: Tab unter /vpn/unified/connections/site-to-site + Sidebar-Eintrag unter VPN
- Link Management: Erstellen, Status-Monitoring, Loeschen (entfernt Interfaces auf beiden Agents)
- WireGuard-basiert (optimale Performance fuer S2S, keine PKI noetig)

### Implementierung

#### Konzept

Neuer Interface-Modus `interface_role = 'mesh'`. In diesem Modus:
- Jeder Peer bekommt AllowedIPs aller anderen Peers
- Bei Peer-Hinzufuegen/-Entfernen: Alle anderen Peers automatisch aktualisieren
- Optional: Direkte P2P-Verbindungen via Endpoint-Propagation

#### Datenbank

```sql
-- Kein neues Schema noetig, nur neuer interface_role Wert
-- peer_type 'mesh_node' als neuer Typ in validTypes
```

#### Backend

**Neue Datei: `cmd/gateway/mesh_orchestrator.go`**

```
Zweck: AllowedIPs-Orchestrierung fuer Mesh-Interfaces.

Logik:
  Bei jedem Peer-Add/Remove auf einem mesh-Interface:
  1. Alle Peers des Interfaces laden
  2. Fuer jeden Peer: AllowedIPs = Union aller anderen Peer-IPs
  3. WireGuard Config-Update an Agent senden (wg syncconf)
  4. Optional: Endpoint-Propagation (Peer A bekommt Endpoint von Peer B)

Trigger:
  - handlePeerConnected() -> if interface_role == 'mesh' -> meshOrchestrator.resync()
  - HandleAddPeer() -> if interface_role == 'mesh' -> meshOrchestrator.resync()
  - HandleDeletePeer() -> if interface_role == 'mesh' -> meshOrchestrator.resync()

Agent-Command: "mesh_sync" mit {interface, peers: [{public_key, allowed_ips, endpoint}]}
```

#### Frontend

- Interface-Erstellung: Neuer Typ "Mesh Network" neben Standard/Overlay
- Mesh-Visualisierung: Graph-Ansicht mit Peer-Verbindungslinien
- Mesh-Status: Zeigt an welche Peers direkt verbunden sind vs. via Relay

---

## PRIORITAET 6: Browser-basierter Zugang (Reverse Proxy)

**Gap:** Privycs erfordert immer einen VPN-Client. Kein browserbasierten Zugriff auf Web-Apps.
**Referenz:** Pangolin Kernfeature — "Browser-based access to web applications"
**Aufwand:** 3-4 Wochen
**Impact:** Hoch — Wettbewerb mit Pangolin, UX fuer Gelegenheitsnutzer

### Konzept

Neuer Modus: "Web Access" — User oeffnet `https://app-name.vpn.privycs.com` im Browser ->
Privycs authentifiziert -> Reverse-Proxied den Traffic zum internen Server ueber WireGuard-Tunnel.

### Implementierung

#### Datenbank

```sql
CREATE TABLE web_access_resources (
  id SERIAL PRIMARY KEY,
  name VARCHAR(255) NOT NULL,
  subdomain VARCHAR(63) NOT NULL UNIQUE, -- z.B. "grafana" -> grafana.vpn.privycs.com
  target_host VARCHAR(255) NOT NULL,     -- z.B. "10.100.10.50"
  target_port INTEGER NOT NULL,          -- z.B. 3000
  target_protocol VARCHAR(10) DEFAULT 'http', -- http oder https
  interface_id INTEGER REFERENCES wireguard_interfaces(id),
  require_auth BOOLEAN DEFAULT true,
  allowed_roles TEXT[] DEFAULT '{}',     -- Leer = alle authentifizierten User
  ssl_mode VARCHAR(20) DEFAULT 'auto',   -- auto (Let's Encrypt), self-signed, none
  enabled BOOLEAN DEFAULT true,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

#### Backend (cmd/gateway/)

**Neue Datei: `web_access_proxy.go`**

```
Architektur:
  Wildcard-DNS: *.vpn.privycs.com -> Privycs Gateway
  Gateway erkennt Subdomain aus Host-Header
  Lookup in web_access_resources -> Target
  Auth-Check via JWT-Cookie (nicht Bearer — Browser-Kontext)
  httputil.ReverseProxy leitet Traffic an Target weiter

  Der Reverse-Proxy nutzt den WireGuard-Tunnel des Agents als Transport:
  - Gateway hat WireGuard-Interface zum Agent-Netzwerk
  - Proxy verbindet sich direkt zum internen Target via VPN-IP

Auth-Flow:
  1. User oeffnet https://grafana.vpn.privycs.com
  2. Gateway prueft JWT-Cookie
  3. Kein Cookie -> Redirect zu /auth/login?redirect=grafana.vpn.privycs.com
  4. Nach Login -> Cookie setzen -> Redirect zurueck
  5. Cookie vorhanden -> Reverse-Proxy zum Target
```

#### Frontend

**Neue View: `views/web-access/WebAccessView.vue`**
- CRUD fuer Web-Access-Ressourcen
- Subdomain, Target-Host:Port, Auth-Requirements
- Live-Status (erreichbar/nicht erreichbar via Health-Check)

---

## PRIORITAET 7: Device Posture Checks -- IMPLEMENTIERT

**Gap:** Keine Geraete-Compliance-Pruefung vor VPN-Zugang.
**Referenz:** Netmaker Enterprise — "Posture checks"
**Status:** IMPLEMENTIERT (20. Maerz 2026)

### Implementierung

#### privycs-connect Client (cmd/privycs-connect/)

**Neue Datei: `posture.go`**

```
Sammelt bei Enrollment und bei jedem "up":
- OS-Version (uname -r / ver)
- Firewall aktiv (ufw status / netsh advfirewall)
- Disk-Encryption (cryptsetup status / manage-bde -status)
- Antivirus (clamav / Windows Defender Status)
- Last OS Update Timestamp
- Client-Version

Sendet als JSON an Gateway: POST /api/v1/connect/posture-report
```

#### Backend

**Neue Datei: `cmd/gateway/posture_policy.go`**

```
Datenbank:
  CREATE TABLE posture_policies (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    interface_id INTEGER REFERENCES wireguard_interfaces(id),
    min_os_version VARCHAR(50),
    require_firewall BOOLEAN DEFAULT false,
    require_disk_encryption BOOLEAN DEFAULT false,
    require_antivirus BOOLEAN DEFAULT false,
    max_update_age_days INTEGER DEFAULT 90,
    min_client_version VARCHAR(20),
    action VARCHAR(20) DEFAULT 'warn', -- 'warn', 'block', 'quarantine'
    enabled BOOLEAN DEFAULT true
  );

API:
  GET/POST/PUT/DELETE /api/v1/posture-policies
  POST /api/v1/connect/posture-report (Auth: Connect JWT)

Bei "block": Peer wird nicht aktiviert bis Compliance erfuellt.
Bei "warn": Peer wird aktiviert aber Admin bekommt Notification.
Bei "quarantine": Peer bekommt eingeschraenkte AllowedIPs (nur Update-Server).
```

---

## PRIORITAET 8: Traffic Flow Logging -- IMPLEMENTIERT

**Gap:** Kein detailliertes Traffic-Logging (welcher Peer kontaktiert welche Ziel-IPs).
**Referenz:** Netmaker Enterprise — "Traffic logs"
**Status:** IMPLEMENTIERT (20. Maerz 2026)

### Implementierung

#### Agent (cmd/agent/)

**Neue Datei: `traffic_logger.go`**

```
Nutzt conntrack oder nflog fuer Flow-Erfassung:
  conntrack -E -o timestamp -p tcp -p udp

Aggregiert Flows pro Minute:
  {src_ip, dst_ip, dst_port, protocol, bytes, packets, timestamp}

Sendet aggregierte Flows via WebSocket an Gateway:
  Message-Type: "traffic_flow_report"
  Intervall: 60 Sekunden

WICHTIG: Nur Metadata, KEIN Payload-Logging (GDPR-Compliance).
```

#### Backend

```sql
CREATE TABLE traffic_flows (
  id BIGSERIAL PRIMARY KEY,
  agent_id VARCHAR(255) NOT NULL,
  source_ip INET NOT NULL,
  destination_ip INET NOT NULL,
  destination_port INTEGER,
  protocol VARCHAR(10),
  bytes_total BIGINT,
  packets_total BIGINT,
  recorded_at TIMESTAMP WITH TIME ZONE NOT NULL,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX idx_traffic_flows_recorded ON traffic_flows(recorded_at);
CREATE INDEX idx_traffic_flows_source ON traffic_flows(source_ip);

-- Retention: 30 Tage, danach automatisch loeschen (bestehender CleanupWorker)
```

#### Frontend

**Neue View: `views/analytics/TrafficFlowsView.vue`**
- Tabelle mit Filter nach Peer, Zeitraum, Ziel-IP
- Top-Destinations Chart
- Bandwidth-per-Destination Breakdown

---

## PRIORITAET 9: Desktop GUI App

**Gap:** privycs-connect ist CLI-only. Kein GUI fuer Windows/macOS/Linux.
**Referenz:** Netmaker Pro — Desktop & Mobile App; Pangolin — Pangolin Client
**Aufwand:** 4-6 Wochen pro Plattform
**Impact:** Mittel — UX fuer Nicht-Techniker

### Empfehlung

System-Tray-Applikation mit:
- **Tauri** (Rust + WebView) statt Electron — deutlich kleiner (< 10MB vs 200MB+)
- Frontend: Bestehende Vue 3 Komponenten wiederverwenden
- Backend: privycs-connect als Library einbinden (Go -> CGO -> Tauri FFI)

Funktionen:
- Connect/Disconnect Toggle
- Status-Anzeige (verbunden, Latenz, Bandwidth)
- Exit-Auswahl (bei Shield)
- Auto-Connect bei Systemstart
- Notification bei Disconnect

Priorisierung: Windows zuerst (groesste Zielgruppe), dann macOS, Linux hat CLI.

---

## PRIORITAET 10: Kubernetes Operator

**Gap:** Keine native K8s-Integration.
**Referenz:** Netmaker — "K8s Operator"
**Aufwand:** 3-4 Wochen
**Impact:** Niedrig (aktuell) — Cloud-Native Deployments

### Empfehlung

Helm Chart + Custom Resource Definitions (CRDs):

```yaml
apiVersion: privycs.com/v1
kind: VPNNetwork
metadata:
  name: production-vpn
spec:
  protocol: wireguard
  address: 10.100.50.0/24
  peers:
    - name: api-server
      publicKey: ...
      allowedIPs: [10.100.50.2/32]
```

Controller reconciled CRDs gegen Privycs API via REST.

---

## Privycs Alleinstellungsmerkmale (KEINE Gaps — Staerken bewahren)

Diese Features hat WEDER Pangolin NOCH Netmaker:

| Feature | Beschreibung |
|---|---|
| Multi-Protocol (WG + OVPN + IPSec) | Einzige Plattform mit 3 VPN-Protokollen + Unified UI |
| Overlay Shield Routing | Geo/Round-Robin/Latency-basierte Exit-Auswahl mit Pool-Management |
| Domain-Level DNS Routing | Per-Domain Routing-Rules mit Streaming/Cloud-Service Presets |
| Cross-Protocol Exit Routing | IPSec-Client -> OpenVPN-Exit (protokolluebergreifend) |
| IDS/IPS Integration | CrowdSec + Suricata direkt integriert |
| iOS/Android Native Profiles | mobileconfig mit DoT, .sswan mit EAP-MSCHAPv2 |
| Enterprise PKI | IPSec X.509 + OpenVPN PKI + Let's Encrypt + Profile Signing |
| Agent Architecture | Persistent WebSocket mit 50+ Message-Types, Remote Management |
| Notification System | Email + Pushover + Flapping Detection + DB-driven Thresholds |

---

## Zeitplan-Uebersicht

| Phase | Gaps | Aufwand | Zeitraum | Status |
|---|---|---|---|---|
| Phase A | ~~Exit-Failover~~ + ~~Temporary Access~~ + ~~Prometheus~~ | 2 Wochen | Sofort | KOMPLETT ERLEDIGT |
| Phase B | ~~Peer-to-Peer ACLs~~ (existiert bereits) | 0 | - | BEREITS IMPLEMENTIERT |
| Phase C | ~~Browser-Zugang (Reverse Proxy)~~ + ~~MTU/Fragmentation~~ + ~~CoreDNS Fix~~ | 3-4 Wochen | 19. Maerz 2026 | KOMPLETT ERLEDIGT |
| Phase D | ~~Device Posture~~ + ~~Traffic Logging~~ + ~~CrowdSec Deploy~~ + ~~Suricata Ruleset Fix~~ | 1 Tag | 20. Maerz 2026 | KOMPLETT ERLEDIGT |
| Phase D+ | ~~Quick Site-to-Site Wizard~~ (ersetzt Auto-Mesh Prio 5) | 0.5 Tage | 20. Maerz 2026 | KOMPLETT ERLEDIGT |
| Phase E | Desktop GUI + K8s Operator | 7-10 Wochen | Spaeter | Offen |

---

## Compliance-Hinweise

Alle Implementierungen MUESSEN den CLAUDE.md Richtlinien folgen:

- **Keine hardcodierten Werte** — alle Konfiguration aus DB oder Environment
- **Input Validation** — alle API-Eingaben validieren und sanitisieren
- **Audit Logging** — alle sicherheitsrelevanten Aktionen loggen
- **Auth-Pattern** — RequireAuthentication + CORSMiddleware + SecurityHeadersMiddleware Chain
- **DB-Zugriff** — via g.dbManager.GetDB(), prepared statements, kein SQL-Injection
- **WebSocket-Commands** — im Agent switch-Statement in websocket_agent_commands.go registrieren
- **Frontend-Services** — apiRequest() aus @/config/api.js verwenden, KEIN direktes fetch()
- **Keine Emojis** in Commit Messages oder Code-Kommentaren
- **Pre-commit Hooks** duerfen NICHT umgangen werden (kein --no-verify)
