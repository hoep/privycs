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

### 1.2 Config Export/Import -- GESTRICHEN

**Grund:** Durch das Backup-System (1.1) vollstaendig abgedeckt. DB Dump + Gateway Tar + Agent Tar
enthalten alle Konfigurationsdaten. Server-Migration = Restore auf frischen Server.
Selektiver Merge in bestehende Instanz ist ein Nischen-Szenario ohne aktuellen Bedarf.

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

### 1.4 Zertifikat-Management Dashboard -- GESTRICHEN

**Grund:** Zertifikat-Ablauf-Warnungen laufen bereits ueber das Notification System (certificate_expiry
Kategorie). IPSec/OpenVPN Cert Status ist in den jeweiligen Interface-Detailseiten einsehbar.
Ein separates Dashboard wuerde vorhandene Informationen nur duplizieren.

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

### 2.3 Performance Profile Fixes -- ERLEDIGT

**Status:** ABGESCHLOSSEN (v0.7.6.241, 25. Maerz 2026)

Behoben:
- Agent liest fs.file-max beim Start und synchronisiert systemd LimitNOFILE via Drop-In Override
- install.sh liest aktuellen fs.file-max statt hardcoded 65535 (Minimum 65535)
- systemd Template im Repo mit erklaerenden Kommentaren
- syncFDLimitsFromSystem() laeuft bei jedem Agent-Start (auch nach Reboot)

Offen: Packages/Kernel Module Felder im System Config sind weiterhin TODO Stubs

### 2.4 Agent Auto-Update Verbesserung -- ERLEDIGT

**Status:** ABGESCHLOSSEN (v0.7.6.241, 25. Maerz 2026)

Implementiert:
- Automatischer Rollback bei Crash nach Update (Marker-File + Timer-basierte Erkennung)
- Post-Update Health Check (10s Stabilisierung, 4 Checks: Config, WebSocket, WireGuard, systemd)
- Health-Status an Gateway (healthy/degraded/rollback)
- Gateway wartet auf Health-Check vor Completion (60s Timeout, dann completed_no_health_check)
- Rollback-Erkennung und Reporting an Gateway

Offen: Staging (einzelner Agent zuerst), Changelog/Release Notes, Version-Pinning

### 2.5 Error Handling Konsistenz -- ERLEDIGT

**Status:** ABGESCHLOSSEN (v0.7.6.241, 25. Maerz 2026)

Behoben:
- Alle http.Error() Aufrufe durch respondWithError() ersetzt (130 Dateien)
- Einheitliches JSON Format: {"success": false, "message": "...", "error": "..."}
- CORS-sichere Responses ueberall (Content-Type: application/json)
- 6 unused fmt Imports entfernt

---

## Tier 3 -- Feature-Erweiterungen

Differenzierende Features die Privycs von Alternativen abheben.

### 3.1 Dashboard Improvements -- ERLEDIGT

**Status:** ABGESCHLOSSEN (v0.7.6.252, 25. Maerz 2026)

Implementiert (inkrementell statt Full-Redesign):
- Bandwidth History Chart (Upload/Download gespiegelt, 24h/7d/30d, Theme-Farben)
- Security Events Panel mit Zeitfilter (1h/24h/7d/All), CrowdSec Decisions
- Certificate Expiry Panel mit Fortschrittsbalken pro Domain
- Security Badge im Header mit aktiver Ban-Anzahl
- Bandwidth Legende mit Live-Durchschnittswerten
- Quick Actions erweitert (Backups + Updates)
- Backend: bandwidth history + geo API Endpoints

Offen: GeoIP-Karte (braucht mehr Sites), Widget-Anordnung, Health Score Widget

### 3.2 API Key Management -- ERLEDIGT

**Status:** ABGESCHLOSSEN (v0.7.6.258, 26. Maerz 2026)

Implementiert:
- api_keys Tabelle mit SHA-256 Hash, Scopes, Usage Tracking, Ablaufdatum
- Key Format: pvcs_ + 32 hex chars, Prefix fuer Anzeige
- POST/GET/DELETE /api/v1/auth/api-keys Endpoints
- Auth Middleware erkennt pvcs_ Prefix und validiert per Hash-Lookup
- Scopes: read, write, admin (admin nur fuer Admin-User)
- Request Counter und Last-Used Tracking
- Soft-Delete via revoked_at (Audit Trail bleibt)

Offen: Frontend UI unter /user-settings/api-keys

### 3.3 Bulk Operations -- ERLEDIGT

**Status:** ABGESCHLOSSEN (v0.7.6.258, 26. Maerz 2026)

Implementiert (Backend existierte bereits, Frontend-Stubs ausgefuellt):
- Multi-Select Checkboxes in Peer-Tabellen (Clients + Exit Points)
- Floating Bulk Action Bar mit Slide-Up Animation
- Bulk Delete mit Confirmation und Progress
- Bulk Export Configs (pro Peer Download + Concatenation)
- Bulk Keep-Alive Update mit Modal Dialog
- MassDeleteIndicator Integration

Offen: Bulk Assign User, Bulk MTU Discovery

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
