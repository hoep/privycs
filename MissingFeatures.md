# Privycs Feature Roadmap

**Version:** 1.0.0
**Datum:** 24. March 2026
**Status:** Aktive Planung

---

## Tier 1 -- Produktionsreife

Diese Features sind Voraussetzung fuer einen stabilen Produktions-Release.

### 1.1 Automatische Backups + Schneller Restore -- ERLEDIGT

**Status:** ABGESCHLOSSEN (v0.7.6.233, 24. Maerz 2026)

Implementiert:
- Automatischer pg_dump Scheduler (taeglich, konfigurierbare Uhrzeit)
- 3 unabhaengige Backup-Typen: DB, Gateway Config, Agent Config
- Per-Typ Retention Policies (1-365 Tage, unabhaengig konfigurierbar)
- Remote Agent Retention via WebSocket delete commands
- Frontend: Auto-Backup Panel unter Settings > Maintenance
- API: GET/PUT /api/v1/backup/schedule, POST run-now, POST retention-now
- Notification Integration (maintenance category)
- Dokumentierte Restore-Prozeduren (DB, Gateway, Agent, Full DR)

Offen fuer spaeter:
- Verschluesselung der Backup-Dateien mit Master Key
- Remote-Storage Upload (S3, SFTP)
- install.sh --restore Integration
- SHA-256 Integrity Check

### 1.2 Config Export/Import

**Prioritaet:** HOCH
**Aufwand:** 2-3 Tage

Gesamte Privycs-Konfiguration als verschluesseltes Archiv exportierbar.
Server-Migration ohne Neueinrichtung.

**Scope:**
- Export: DB Schema + Daten, WireGuard .conf Dateien, SSL Zertifikate, secrets.env, nginx Configs, CrowdSec/Suricata Configs
- Import: Validierung, Konflikt-Erkennung (existierende Daten), Merge oder Replace
- Frontend: Export/Import Buttons unter /settings/maintenance
- CLI: `privycs-gateway export config.tar.gz` / `privycs-gateway import config.tar.gz`
- Verschluesselung mit Passwort oder Master Key

### 1.3 Notification Channels -- ERLEDIGT

**Status:** ABGESCHLOSSEN (v0.7.6.232, 24. Maerz 2026)

Implementiert:
- Telegram Bot Integration (Bot Token + Chat ID, validate, test)
- Webhook (HTTP POST mit JSON Payload, HMAC-SHA256 Signing)
- Per-Category Routing (6 Kategorien pro Channel)
- Critical Event Override
- Frontend: TelegramWebhookSettings.vue unter User Settings > Notifications
- API: 7 Endpoints fuer Telegram/Webhook CRUD + Test + Validate
- Encrypted token storage (AES-256-GCM)

Offen: E-Mail Alert Templates (SMTP Config existiert, Templates fehlen)

### 1.4 Zertifikat-Management Dashboard

**Prioritaet:** HOCH
**Aufwand:** 2 Tage

Zentrale Uebersicht aller Zertifikate mit Ablauf-Warnungen.

**Scope:**
- Let's Encrypt Auto-Renewal Status und naechster Renewal-Termin
- CA Zertifikate: Ablaufdatum, Aussteller, Verwendung
- IPSec Client Zertifikate: Status, Ablauf, Revocation
- OpenVPN CA + Client Certs: Status, Ablauf
- Warnung 30/14/7 Tage vor Ablauf (Notification Channel)
- Frontend: Zertifikat-Tabelle unter /settings/ssl oder eigene Seite

### 1.5 Audit Log UI -- ERLEDIGT

**Status:** ABGESCHLOSSEN (v0.7.6.232, 24. Maerz 2026)

Implementiert:
- Durchsuchbare Tabelle mit HeadlessUI Filter-Dropdowns
- Filter: Suchtext, Event Type, Success/Failure, Zeitraum (1h/6h/24h/7d/30d/all)
- Sortierbar nach allen Spalten (ChevronDown/Up/UpDown Icons)
- Stats Cards (Total Events, Today, Failed, Unique IPs) -- reagieren auf Filter
- Pagination im Card Header
- CSV Export
- API: GET /api/v1/audit/log, GET /api/v1/audit/stats, GET /api/v1/audit/export
- Frontend: /security/audit (AuditLogView.vue)

---

## Tier 2 -- Stabilisierung

Technische Schuld und Qualitaetsverbesserungen fuer langfristige Wartbarkeit.

### 2.1 Go Vet/Lint Cleanup -- ERLEDIGT

**Status:** ABGESCHLOSSEN (v0.7.6.232, 24. Maerz 2026)

Behoben:
- peer_status_manager.go: 40 Zeilen unreachable dead code entfernt
- routing_sync_handler_test.go: Duplicate contains() entfernt
- openvpn/manager.go: Missing strings import hinzugefuegt
- IPv6 net.JoinHostPort Fixes in openvpn_management_client.go und service_health_checker.go

### 2.2 Makefile Fix -- ERLEDIGT

**Status:** ABGESCHLOSSEN (v0.7.6.232, 24. Maerz 2026)

Behoben:
- 4 duplizierte Targets entfernt (security-scan, deps, docker-build, clean)
- Zero Makefile warnings
- ldflags Single-Line Format funktional

### 2.3 Performance Profile Fixes

**Prioritaet:** MITTEL
**Aufwand:** 2 Tage

**Bekannte Gaps:**
- sysctl Profiles (small/medium/large) setzen `fs.file-max` global, aber `LimitNOFILE` in systemd Units wird nicht angepasst
- `config/systemd/privycs-gateway.service` im Repo hat `LimitNOFILE=1024` (gefaehrlich niedrig)
- `install.sh` generiert `LimitNOFILE=65535` (korrekt), aber Profile-Aenderungen aktualisieren systemd nicht
- Packages und Kernel Module Felder im System Config sind TODO Stubs
- Keine Validierung ob gesetzte sysctl Werte tatsaechlich angenommen wurden

### 2.4 Agent Auto-Update Verbesserung

**Prioritaet:** MITTEL
**Aufwand:** 2-3 Tage

**Fehlend:**
- Kein Rollback bei fehlgeschlagenem Update (Binary Backup vor Replace)
- Kein Health-Check nach Update (Gateway pruefen ob Agent nach Restart gesund)
- Kein Staging (Update auf einem Agent testen bevor alle aktualisiert werden)
- Kein Changelog/Release Notes Display im Frontend
- Version-Pinning (bestimmte Agents auf bestimmter Version halten)

### 2.5 Error Handling Konsistenz

**Prioritaet:** NIEDRIG
**Aufwand:** 2 Tage

**Problem:**
- Inkonsistente API Error Responses:
  - Manche: `{"error":"message"}`
  - Manche: `{"success":false,"message":"..."}`
  - Manche: Plain Text HTTP Error
  - Manche: `{"status":"error","data":{"message":"..."}}`
- Fehlende CORS Headers bei einigen Error Responses
- Fehlende Request Validation bei einigen Endpoints (akzeptieren leere Bodies)

---

## Tier 3 -- Feature-Erweiterungen

Differenzierende Features die Privycs von Alternativen abheben.

### 3.1 Dashboard Redesign

**Prioritaet:** MITTEL
**Aufwand:** 3-4 Tage

**Vision:**
- Quick-Status aller Sites auf einer interaktiven Karte (GeoIP basiert)
- Top-5 Security Events (CrowdSec + Suricata) mit Live-Updates
- Bandwidth-Trend (letzte 24h, 7d, 30d) aggregiert ueber alle Agents
- Connected Clients Counter mit Trend-Indikator
- System Health Score (Composite aus CPU, Memory, Disk, VPN Status)
- Anpassbare Widget-Anordnung (Drag & Drop)

### 3.2 API Key Management

**Prioritaet:** MITTEL
**Aufwand:** 2-3 Tage

**Scope:**
- Multiple API Keys pro User (nicht nur JWT Session Token)
- Scopes: read-only, write, admin
- Key Rotation (neuen Key generieren, alten invalidieren)
- Usage Tracking: Requests pro Key, letzte Nutzung
- Ablaufdatum pro Key
- Frontend: API Key Verwaltung unter /user-settings/api-keys

### 3.3 Bulk Operations

**Prioritaet:** MITTEL
**Aufwand:** 2 Tage

**Scope:**
- Multi-Select in Peer/Client Listen
- Bulk Enable/Disable Peers
- Bulk Assign User zu Peers
- Bulk Delete mit Confirmation
- Bulk Export Configs als ZIP (alle ausgewaehlten Peers)
- Bulk MTU Discovery (alle ausgewaehlten Peers)

### 3.4 Network Topology Visualisierung

**Prioritaet:** NIEDRIG
**Aufwand:** 4-5 Tage

**Vision:**
- Interaktive Netzwerk-Karte mit Nodes (Sites, Agents, Clients)
- Verbindungslinien zwischen Sites (WireGuard, IPSec, OpenVPN)
- Overlay Provider Exits als Cloud-Nodes
- Client Locations via GeoIP
- Live Status: Farbe zeigt Verbindungsstatus (gruen/gelb/rot)
- Click auf Node zeigt Details (MTU, Latenz, Bandwidth)
- Technologie: Vue Flow oder D3.js

### 3.5 Scheduled Tasks

**Prioritaet:** NIEDRIG
**Aufwand:** 2-3 Tage

**Scope:**
- Interface Auto-Restart (z.B. taeglich 03:00 fuer Provider-Tunnel Refresh)
- Automatischer CrowdSec Ban Cleanup (Bans aelter als X Tage entfernen)
- Geplante Maintenance Windows (Agents in Maintenance-Modus, keine Alerts)
- Geplante Config Sync (z.B. Whitelist Update alle 6 Stunden)
- Frontend: Cron-aehnliche Konfiguration unter /settings/scheduled-tasks

---

## Tier 4 -- Enterprise Features

Features fuer zahlende Enterprise-Kunden. Erst implementieren wenn Business Case vorhanden.

### 4.1 Multi-Tenancy

**Aufwand:** 10+ Tage

Mehrere Organisationen auf einer Instanz. Isolierte Daten, eigene User, eigene Agents.
Requires: Tenant-ID in jeder DB-Tabelle, Row-Level Security, Tenant-Switching UI.

### 4.2 High Availability (komplett)

**Aufwand:** 25-40 Tage

Active-Passive Failover: Agent Key Sync, Namespace Pre-Staging, DB Replication, optional Relay Proxy.
Siehe HA Konzept-Dokument fuer Details.

### 4.3 SAML/LDAP Integration

**Aufwand:** 5-7 Tage

Enterprise SSO. OAuth existiert bereits, SAML 2.0 und LDAP/AD fehlen.
Requires: SAML SP Implementation, LDAP Bind, Group-to-Role Mapping.

### 4.4 Compliance Report Generator

**Aufwand:** 3-4 Tage

Automatisch generierte PDF Reports fuer GDPR/SOC2 Audits.
Daten existieren (Audit Log, Encryption Status, Access Controls). Report-Template und PDF-Generator fehlen.

### 4.5 Mobile App

**Aufwand:** 20+ Tage

Native iOS/Android App fuer Admins. Push Notifications, Quick-Status, Peer Management.
Alternative: Progressive Web App (PWA) -- deutlich weniger Aufwand (~5 Tage).

---

## Bewusst NICHT auf der Roadmap

| Feature | Grund |
|---------|-------|
| Relay Binary (UDP Proxy) | Nur relevant fuer HA, aktuell kein Bedarf |
| Active-Active Load Balancing | WireGuard Design (Key-Binding) verhindert das |
| Kubernetes Deployment | Overkill fuer Self-Hosted Zielgruppe |
| SaaS/Cloud Version | Anderes Geschaeftsmodell, andere Architektur |
| WireGuard Kernel Module Management | Agents setzen installiertes WireGuard voraus |
| Custom VPN Protocol | Bestehendes Multi-Protocol Setup ist ausreichend |

---

## Zeitplan-Schaetzung

| Tier | Features | Aufwand | Kumulativ |
|------|----------|---------|-----------|
| Tier 1 | 5 Features | ~12 Tage | 12 Tage |
| Tier 2 | 5 Features | ~8 Tage | 20 Tage |
| Tier 3 | 5 Features | ~15 Tage | 35 Tage |
| Tier 4 | 5 Features | ~65 Tage | 100 Tage |

**Empfehlung:** Tier 1 + 2 als naechsten Sprint (4 Wochen), Tier 3 als Folge-Sprint.
