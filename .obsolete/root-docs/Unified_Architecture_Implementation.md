# Unified Architecture Implementation Plan

**Version:** 1.0.0
**Datum:** 2026-01-10
**Status:** BESTANDSANALYSE ABGESCHLOSSEN - Portierungsplan erstellt
**Basierend auf:** Unified_Architecture.md v1.0.0

---

## EXECUTIVE SUMMARY

Dieses Dokument enthält die exakte Bestandsanalyse des aktuellen Agent- und Gateway-Codes sowie einen detaillierten Portierungsplan zur Unified VPN Architecture. **ALLE funktionierenden Features werden beibehalten.**

**Kritische Regel:** Keine bestehende Funktionalität darf entfernt werden. Die Migration erfolgt additiv - neue unified Endpoints werden hinzugefuegt, bestehende bleiben erhalten bis zur vollstaendigen Migration.

---

## PART 1: AGENT BESTANDSANALYSE

### 1.1 Gesamtstatistik

| Metrik | Wert |
|--------|------|
| **Anzahl Go-Dateien** | 127 |
| **Geschaetzte LOC** | ~66,000 |
| **Test-Dateien** | ~35 |
| **Funktionale Domaenen** | 11 |

### 1.2 Funktionale Domaenen - Detailliert

#### 1.2.1 Core WebSocket Communication (11 Dateien, ~3,932 LOC)

**Dateien:**
```
websocket_agent.go                    - Hauptklasse, WebSocket-Client
websocket_agent_adapter.go            - Adapter-Pattern fuer Gateway-Kommunikation
websocket_agent_autostart.go          - Autostart-Logik bei Agent-Start
websocket_agent_commands.go           - Command-Router (95+ Commands)
websocket_agent_connection.go         - Verbindungsmanagement, Reconnect
websocket_agent_handlers.go           - Legacy-Handler
websocket_agent_senders.go            - Message-Sende-Funktionen
websocket_agent_types.go              - Type-Definitionen
websocket_collector.go                - Metrics-Collection
websocket_latency_monitor.go          - Latenz-Ueberwachung
websocket_vpn_methods.go              - VPN-spezifische WebSocket-Methoden
```

**Beibehaltene Features:**
- WebSocket-Only Kommunikation mit Gateway
- Automatische Reconnection mit Backoff
- Command-Acknowledgment-System
- Heartbeat/Ping-Pong
- Message-Batching fuer Metriken

**WebSocket Message Types (Agent -> Gateway):**
```
route_discovery, interface_state_change, peer_connected, peer_disconnected,
config_applied, drift_detected, active_firewall_rules_response,
crowdsec_status_update, crowdsec_metrics, crowdsec_alert, crowdsec_decision,
suricata_install_progress, suricata_status_update, suricata_alert,
security_metrics_update, openvpn_status_update, openvpn_client_connect,
openvpn_client_disconnect, openvpn_client_stats, openvpn_status_sync,
ovpn_overlay_status_update, ovpn_overlay_sync, ovpn_overlay_activated,
ovpn_overlay_deactivated, overlay_shield_metrics, system_activity_event,
command_ack, command_start, command_complete, update_check_result,
upgrade_output, upgrade_complete
```

---

#### 1.2.2 WireGuard Operations (25 Dateien, ~6,873 LOC)

**Dateien:**
```
websocket_agent_wireguard.go          - WireGuard Interface-Management
websocket_agent_wireguard_keygen.go   - Key-Generierung (wg genkey/pubkey)
websocket_agent_peer_add.go           - Peer hinzufuegen
websocket_agent_peer_add_test.go
websocket_agent_peer_delete.go        - Peer entfernen
websocket_agent_peer_delete_test.go
wireguard_cache_manager.go            - Peer-Caching
wireguard_kernel_monitor.go           - Kernel-Module-Monitoring
wireguard_kernel_monitor_test.go
wireguard_encryption_test.go
interface_stats_collector.go          - Interface-Statistiken
vpn_metrics_collector.go              - VPN-Metriken-Sammlung
```

**Agent Commands (Gateway -> Agent):**
```go
// WireGuard Interface Commands
"start_wireguard_interface"           // sudo wg-quick up <interface>
"stop_wireguard_interface"            // sudo wg-quick down <interface>
"restart_wireguard_interface"         // sudo wg-quick down && up
"delete_wireguard_interface"          // Entfernt Interface + Config
"update_wireguard_config"             // Aktualisiert /etc/wireguard/*.conf

// WireGuard Peer Commands
"add_wireguard_peer"                  // sudo wg set <iface> peer <key>
"delete_peer"                         // sudo wg set <iface> peer <key> remove
"remove_wireguard_peer"               // Alias fuer delete_peer

// Key Generation
"generate_wireguard_keypair"          // sudo wg genkey | tee | wg pubkey
```

**Beibehaltene Features:**
- wg-quick Integration (up/down/restart)
- Dynamische Peer-Verwaltung via wg set
- Key-Generierung mit sudo
- Kernel-Module-Ueberwachung
- Interface-Statistiken (transfer_rx/tx, last_handshake)

---

#### 1.2.3 OpenVPN Operations (13 Dateien, ~7,528 LOC)

**Dateien:**
```
websocket_agent_openvpn.go            - OpenVPN Interface-Management
websocket_agent_openvpn_client.go     - Client-Operationen
websocket_agent_openvpn_pki.go        - PKI/Zertifikat-Operationen
openvpn_config_generator.go           - Server-Config-Generierung
openvpn_config_generator_test.go
openvpn_config_monitor.go             - Config-Ueberwachung
openvpn_log_monitor.go                - Log-Parsing, Client-Events
openvpn_management_client.go          - Management-Interface-Client
openvpn_metrics_collector.go          - Metriken-Sammlung
openvpn_pki.go                        - PKI-Utilities (EasyRSA)
```

**Agent Commands (Gateway -> Agent):**
```go
// OpenVPN Interface Commands
"openvpn_create_interface"            // Erstellt Server-Config + systemd
"openvpn_update_interface"            // Aktualisiert Server-Config
"openvpn_delete_interface"            // Entfernt Interface + systemd
"openvpn_start"                       // sudo systemctl start openvpn-server@<name>
"openvpn_stop"                        // sudo systemctl stop openvpn-server@<name>
"openvpn_restart"                     // sudo systemctl restart
"openvpn_reload"                      // sudo systemctl reload (SIGHUP)
"openvpn_status"                      // Liest Status-File
"openvpn_set_autostart"               // sudo systemctl enable/disable

// OpenVPN Client Commands
"openvpn_generate_client_cert"        // EasyRSA gen-req + sign-req
"openvpn_create_client"               // Alias
"openvpn_update_client_ccd"           // Client-Config-Directory update
"openvpn_revoke_client"               // EasyRSA revoke + gen-crl
"openvpn_revoke_cert"                 // Alias
"openvpn_delete_client"               // Revoke + Cleanup
"openvpn_disconnect_client"           // Management: kill <cn>
"openvpn_regenerate_cert"             // Revoke + Neuausstellung
"openvpn_update_crl"                  // gen-crl

// OpenVPN PKI Commands
"openvpn_create_ca"                   // EasyRSA init-pki + build-ca
"openvpn_generate_server_cert"        // EasyRSA gen-req + sign-req server
"openvpn_generate_dh"                 // EasyRSA gen-dh
"openvpn_generate_tls_auth"           // openvpn --genkey tls-auth
"openvpn_get_pki_data"                // Liest PKI-Daten fuer Import
```

**Beibehaltene Features:**
- EasyRSA Integration fuer PKI
- Management Interface Client (TCP)
- Status-File Parsing
- Client Connect/Disconnect Events
- CCD (Client Config Directory) Support
- systemd Service Management

---

#### 1.2.4 Overlay/Namespace Operations (21 Dateien, ~11,006 LOC)

**WireGuard Overlay Dateien:**
```
websocket_agent_overlay.go                    - Haupt-Overlay-Handler
websocket_agent_overlay_namespace.go          - Namespace-Management
websocket_agent_overlay_routing.go            - Routing-Setup
websocket_agent_overlay_routing_sync.go       - Routing-Sync mit Gateway
websocket_agent_overlay_client_routing.go     - Client-Routing (Shield)
websocket_agent_overlay_config_sync.go        - Config-Sync
websocket_agent_overlay_delete.go             - Namespace-Loeschung
websocket_agent_overlay_rename.go             - Namespace-Umbenennung
overlay_startup.go                            - Autostart-Manager
overlay_state.go                              - State-Management
overlay_config.go                             - Config-Loading
overlay_dns_resolution.go                     - DNS in Namespaces
overlay_endpoint_routes.go                    - Endpoint-Routing
overlay_health_recovery.go                    - Health-Recovery
```

**OpenVPN Overlay Dateien:**
```
websocket_agent_ovpn_overlay_namespace.go     - OpenVPN Namespace-Management
ovpn_overlay_startup.go                       - OpenVPN Overlay Autostart
ovpn_overlay_state.go                         - OpenVPN Overlay State
ovpn_overlay_config.go                        - OpenVPN Overlay Config
ovpn_overlay_health_recovery.go               - Health-Recovery
```

**Cross-Protocol Routing:**
```
websocket_agent_cross_protocol_routing.go     - OpenVPN -> WireGuard Routing
```

**Agent Commands (Gateway -> Agent):**
```go
// WireGuard Overlay Namespace Commands
"overlay_namespace_create"            // ip netns add + veth setup
"overlay_namespace_setup_routing"     // ip rule + ip route in ns
"overlay_namespace_start_wireguard"   // wg-quick up in namespace
"overlay_namespace_stop_wireguard"    // wg-quick down in namespace
"overlay_namespace_delete"            // Cleanup + ip netns del
"overlay_namespace_status"            // Status abfragen
"overlay_namespace_activate"          // Aktiviert Exit-Point
"overlay_namespace_deactivate"        // Deaktiviert Exit-Point
"overlay_namespace_sync"              // Sync State mit System
"overlay_namespace_list"              // Liste aller Namespaces
"overlay_config_sync"                 // Config von Gateway synchronisieren
"delete_overlay_namespace"            // Alias
"rename_overlay_namespace"            // Umbenennen

// OpenVPN Overlay Commands
"ovpn_overlay_namespace_create"       // Namespace fuer OpenVPN Exit
"ovpn_overlay_setup_routing"          // Routing-Setup
"ovpn_overlay_start"                  // openvpn in namespace starten
"ovpn_overlay_stop"                   // openvpn in namespace stoppen
"ovpn_overlay_namespace_delete"       // Cleanup
"ovpn_overlay_status"                 // Status
"ovpn_overlay_activate"               // Aktivieren
"ovpn_overlay_deactivate"             // Deaktivieren
"ovpn_overlay_list"                   // Liste
"ovpn_overlay_config_sync"            // Config-Sync
"ovpn_overlay_rename"                 // Umbenennen

// Client Routing Commands (Shield)
"setup_overlay_client_routing"        // Policy Routing fuer Client
"update_overlay_client_bypass_networks" // Bypass-Netzwerke
"remove_overlay_client_routing"       // Routing entfernen
"get_overlay_client_routing_status"   // Status
"sync_bypass_routing_table"           // Bypass-Sync
"rotate_round_robin_exit"             // Round-Robin Exit-Wechsel

// Cross-Protocol Routing (OpenVPN -> WireGuard)
"apply_cross_protocol_routing"        // OpenVPN Client -> WireGuard Exit
"remove_cross_protocol_routing"       // Routing entfernen

// Shield Provider Link
"shield_provider_link_activate"       // Provider-Link aktivieren
"shield_provider_link_deactivate"     // Provider-Link deaktivieren
"shield_update_bypass_networks"       // Bypass-Netzwerke aktualisieren
```

**Beibehaltene Features:**
- Linux Network Namespaces (ip netns)
- veth-Pair Setup (v0-<peerId>)
- Policy-Based Routing (fwmark, ip rule)
- Cross-Protocol Routing (OpenVPN -> WireGuard)
- Autostart bei Agent-Start
- Health-Recovery bei Exit-Ausfall
- Round-Robin Exit-Rotation
- Bypass-Networks fuer direkten Zugriff

---

#### 1.2.5 Security Services (21 Dateien, ~9,037 LOC)

**CrowdSec Dateien:**
```
crowdsec_commands.go                  - CrowdSec Command Handler
crowdsec_helpers.go                   - Helper-Funktionen
crowdsec_init.go                      - Initialisierung
crowdsec_init_test.go
crowdsec_parser_writer.go             - Parser/Config-Writer
crowdsec_parser_writer_ipv6_test.go
crowdsec_reporter.go                  - Metrics-Reporter
crowdsec_settings_handler.go          - Settings-Handler
crowdsec_whitelist_handler.go         - Whitelist-Handler
crowdsec_whitelist_watcher.go         - Whitelist-File-Watcher
```

**Suricata Dateien:**
```
suricata_commands.go                  - Suricata Command Handler
suricata_commands_helpers.go          - Helper-Funktionen
suricata_commands_update.go           - Update-Commands
suricata_config_manager.go            - Config-Management
suricata_install.go                   - Installation
suricata_reporter.go                  - Metrics-Reporter
suricata_reporter_helpers.go          - Reporter-Helpers
```

**Security Metrics:**
```
security_metrics_collector.go         - Security-Metriken-Sammlung
security_metrics_process.go           - Metriken-Verarbeitung
```

**Firewall:**
```
config_firewall.go                    - Firewall-Konfiguration
config_firewall_monitor.go            - Firewall-Monitoring
config_firewall_monitor_test.go
system_info_firewall.go               - Firewall-Systeminfo
```

**Agent Commands (Gateway -> Agent):**
```go
// CrowdSec Commands
"crowdsec_deploy"                     // Installation + Konfiguration
"crowdsec_block_ip"                   // cscli decisions add
"crowdsec_unblock_ip"                 // cscli decisions delete
"crowdsec_check_update"               // Update-Check
"crowdsec_perform_update"             // apt/yum update crowdsec
"crowdsec_whitelist_sync"             // Whitelist synchronisieren

// Suricata Commands
"suricata_install"                    // Installation
"suricata_start"                      // sudo systemctl start suricata
"suricata_stop"                       // sudo systemctl stop suricata
"suricata_restart"                    // sudo systemctl restart suricata
"suricata_get_status"                 // Status abfragen
"suricata_get_alerts"                 // Alerts lesen
"suricata_reload_rules"               // suricata-update + reload
"suricata_check_update"               // Update-Check
"suricata_update"                     // Update durchfuehren
"suricata_check_ruleset_update"       // Ruleset-Update-Check
"suricata_update_rules"               // suricata-update
```

**Beibehaltene Features:**
- CrowdSec Integration (Bouncer, Decisions, Alerts)
- Suricata IDS/IPS Integration
- Firewall-Rule-Monitoring
- Security-Metrics-Collection
- Whitelist-Management
- Auto-Update Capabilities

---

#### 1.2.6 System Monitoring (32 Dateien, ~8,289 LOC)

**Dateien:**
```
system_metrics_collector.go           - System-Metriken (CPU, RAM, Disk)
metrics_calculation.go                - Metriken-Berechnung
metrics_collection_test.go
interface_stats_collector.go          - Interface-Statistiken
shield_metrics_collector.go           - Shield-Metriken
public_ip_detector.go                 - Public IP Detection
public_ip_reporter.go                 - Public IP Reporting
log_batcher.go                        - Log-Batching
log_integration.go                    - Log-Integration
agent_health.go                       - Health-Checks
agent_health_test.go
latency_measurement.go                - Latenz-Messung
route_discovery.go                    - Route-Discovery
routing_sync_handler.go               - Routing-Sync
routing_sync_handler_test.go
routing_verification.go               - Routing-Verifikation
routing_verification_test.go
```

**Agent Commands (Gateway -> Agent):**
```go
"detect_public_ip"                    // curl ifconfig.me / ip-api.com
"get_status"                          // Allgemeiner Status
"system_check_updates"                // apt/yum check-update
"system_upgrade"                      // apt/yum upgrade
```

**Beibehaltene Features:**
- CPU/RAM/Disk Metriken
- Network Interface Statistiken
- Public IP Detection (Multi-Provider)
- Latenz-Messung zu Endpoints
- Route-Discovery
- System-Update-Management

---

#### 1.2.7 Configuration (8 Dateien, ~1,661 LOC)

**Dateien:**
```
config.go                             - Haupt-Konfiguration
config_loader.go                      - Config-Loading
config_loader_test.go
config_test.go
config_ssh.go                         - SSH-Konfiguration
config_network_test.go
```

**Beibehaltene Features:**
- JSON-Config-Loading
- Environment-Variable Override
- SSH-Tunnel-Konfiguration

---

#### 1.2.8 DNS Operations (3 Dateien, ~1,183 LOC)

**Dateien:**
```
coredns_manager.go                    - CoreDNS Management
coredns_corefile_generator.go         - Corefile-Generierung
```

**Agent Commands (Gateway -> Agent):**
```go
// DNS Commands (implizit in anderen Handlern)
- Namespace-DNS-Setup (in overlay_dns_resolution.go)
- Split-DNS Konfiguration
```

**Beibehaltene Features:**
- CoreDNS Integration
- Split-DNS fuer Namespaces
- DNS-Resolver-Konfiguration

---

### 1.3 Agent Commands - Vollstaendige Liste

**Gesamtzahl:** 95+ Commands

| Kategorie | Anzahl | Commands |
|-----------|--------|----------|
| WireGuard Interface | 5 | start, stop, restart, delete, update_config |
| WireGuard Peer | 3 | add, delete, remove |
| WireGuard Key | 1 | generate_keypair |
| OpenVPN Interface | 8 | create, update, delete, start, stop, restart, reload, status |
| OpenVPN Client | 8 | generate_cert, create, update_ccd, revoke, delete, disconnect, regenerate, update_crl |
| OpenVPN PKI | 5 | create_ca, generate_server_cert, generate_dh, generate_tls_auth, get_pki_data |
| WG Overlay Namespace | 12 | create, setup_routing, start_wg, stop_wg, delete, status, activate, deactivate, sync, list, rename |
| OpenVPN Overlay | 11 | create, setup_routing, start, stop, delete, status, activate, deactivate, list, config_sync, rename |
| Client Routing | 6 | setup, update_bypass, remove, get_status, sync_bypass, rotate_exit |
| Cross-Protocol | 2 | apply, remove |
| Shield Provider | 3 | activate, deactivate, update_bypass |
| CrowdSec | 6 | deploy, block_ip, unblock_ip, check_update, perform_update, whitelist_sync |
| Suricata | 10 | install, start, stop, restart, get_status, get_alerts, reload_rules, check_update, update, update_rules |
| System | 5 | check_updates, upgrade, detect_public_ip, get_status, restart_service |
| Overlay General | 3 | configure, switch_endpoint, multi_hop_setup |
| Interface Import | 1 | interface_import_conf |
| Autostart | 2 | set_interface_autostart, set_overlay_autostart |

---

## PART 2: GATEWAY BESTANDSANALYSE

### 2.1 Gesamtstatistik

| Metrik | Wert |
|--------|------|
| **Anzahl Go-Dateien** | 449 |
| **Geschaetzte LOC** | ~154,911 |
| **Test-Dateien** | ~70 |
| **Funktionale Domaenen** | 17 |

### 2.2 Funktionale Domaenen - Detailliert

#### 2.2.1 Core WebSocket (24 Dateien, ~6,852 LOC)

**Dateien:**
```
websocket_message_router.go           - Message-Routing zu Handlern
websocket_interface_handlers.go       - Interface-Event-Handler
websocket_peer_handlers.go            - Peer-Event-Handler
websocket_peer_connected_handler.go   - Peer-Connect-Events
websocket_peer_disconnected_handler.go - Peer-Disconnect-Events
websocket_openvpn_handlers.go         - OpenVPN-Event-Handler
websocket_openvpn_client_connected_handler.go - OpenVPN Client-Events
websocket_openvpn_overlay_handlers.go - OpenVPN Overlay Events
websocket_openvpn_config_sync.go      - OpenVPN Config-Sync
websocket_wireguard_sync.go           - WireGuard Sync
websocket_routing_sync.go             - Routing-Sync
websocket_special_handlers.go         - Spezial-Handler
websocket_system_activity_handler.go  - System-Activity
websocket_shield_handler.go           - Shield-Handler
websocket_metrics_calculator.go       - Metrics-Berechnung
websocket_metrics_handler.go          - Metrics-Handler
```

**Beibehaltene Features:**
- Bidirektionale Echtzeit-Kommunikation
- Agent-Connection-Management
- Event-Broadcasting zu Frontends
- Message-Routing nach Type

---

#### 2.2.2 Authentication/Authorization (32 Dateien, ~10,814 LOC)

**Dateien:**
```
auth_service.go                       - Auth-Service-Logik
auth_endpoints.go                     - Login/Logout/Refresh
auth_middleware.go                    - JWT-Middleware
auth_database.go                      - User-DB-Operationen
auth_database_sessions.go             - Session-Management
auth_migration.go                     - DB-Migrationen
auth_seeder.go                        - Initial-User-Seeding
auth_integration.go                   - Integration-Tests
oauth_provider_manager.go             - OAuth2-Provider
oauth_processor.go                    - OAuth-Verarbeitung
oauth_api.go                          - OAuth-API-Endpoints
passkey_api.go                        - WebAuthn/Passkey
passkey_service.go                    - Passkey-Service
totp_api.go                           - TOTP/MFA
totp_service.go                       - TOTP-Service
```

**Beibehaltene Features:**
- JWT-basierte Authentication
- OAuth2 (Google, GitHub, etc.)
- WebAuthn/Passkey Support
- TOTP/MFA
- Session-Management
- Role-Based Access Control

---

#### 2.2.3 WireGuard API (29 Dateien, ~10,150 LOC)

**Dateien:**
```
wireguard_api_routes.go               - Route-Registrierung
wireguard_keygen_api.go               - Key-Generierung API
wireguard_client_config.go            - Client-Config-Generator
wireguard_peer_create.go              - Peer-Erstellung
wireguard_upsert_operations.go        - Upsert-Operationen
wireguard_sync_handler.go             - Sync-Handler
wireguard_integration.go              - Integration-Logic
interfaces_api.go                     - Interface-API
interfaces_handlers_crud.go           - CRUD-Handler
interfaces_control.go                 - Start/Stop/Restart
interfaces_types.go                   - Type-Definitionen
interfaces_validation.go              - Validierung
interfaces_helpers.go                 - Helper-Funktionen
interfaces_peers_api.go               - Peers-API
interfaces_role_mode_api.go           - Role/Mode-API
interfaces_autostart_api.go           - Autostart-API
interfaces_nat_preservation.go        - NAT-Preservation
interfaces_adapter_bridge.go          - Adapter-Bridge
interfaces_config_integration.go      - Config-Integration
peers_api.go                          - Peers-CRUD
peers_geo_api.go                      - Geo-Lokalisierung
peers_rename_api.go                   - Peer-Umbenennung
peer_templates_api.go                 - Peer-Templates
peer_analytics_api.go                 - Peer-Analytics
peer_bypass_networks_helper.go        - Bypass-Networks
peer_event_batcher.go                 - Event-Batching
peer_key_import.go                    - Key-Import
vpn_peers_api_routes.go               - VPN-Peers-Routes
vpn_peers_bulk_api.go                 - Bulk-Operationen
vpn_peers_repository.go               - Repository
```

**API Endpoints:**
```
GET    /api/v1/wireguard/interfaces
POST   /api/v1/wireguard/interfaces
GET    /api/v1/wireguard/interfaces/{id}
PUT    /api/v1/wireguard/interfaces/{id}
DELETE /api/v1/wireguard/interfaces/{id}
POST   /api/v1/wireguard/interfaces/{id}/start
POST   /api/v1/wireguard/interfaces/{id}/stop
POST   /api/v1/wireguard/interfaces/{id}/restart
GET    /api/v1/wireguard/interfaces/{id}/peers
POST   /api/v1/wireguard/interfaces/{id}/peers
GET    /api/v1/wireguard/peers/{id}
PUT    /api/v1/wireguard/peers/{id}
DELETE /api/v1/wireguard/peers/{id}
POST   /api/v1/wireguard/keypair
GET    /api/v1/wireguard/peers/{id}/config
... (weitere ~30 Endpoints)
```

**Beibehaltene Features:**
- Interface CRUD
- Peer CRUD
- Key-Generierung
- Client-Config-Download
- Geo-Lokalisierung
- Role/Mode-Konfiguration
- Autostart-Management

---

#### 2.2.4 OpenVPN API (25 Dateien, ~11,158 LOC)

**Dateien:**
```
openvpn_api_routes.go                 - Route-Registrierung (41 Routes!)
openvpn_types.go                      - Type-Definitionen
openvpn_interfaces_api.go             - Interface-API
openvpn_interfaces_control.go         - Start/Stop/Restart
openvpn_interfaces_repository.go      - Repository
openvpn_interfaces_repository_queries.go - SQL-Queries
openvpn_clients_api.go                - Clients-API
openvpn_clients_repository.go         - Repository
openvpn_clients_repository_queries.go - SQL-Queries
openvpn_ca_repository.go              - CA-Repository
openvpn_ca_repository_queries.go      - SQL-Queries
openvpn_pki_api.go                    - PKI-API
openvpn_client_config_api.go          - Client-Config-API
openvpn_client_config_generator.go    - Config-Generator
openvpn_client_templates_api.go       - Client-Templates
openvpn_analytics_api.go              - Analytics
openvpn_analytics_repository.go       - Analytics-Repository
openvpn_geo_api.go                    - Geo-API
openvpn_hooks_api.go                  - Hooks-API
openvpn_repository_types.go           - Repository-Types
openvpn_overlay_api_handlers.go       - Overlay-Handler (2,066 LOC!)
openvpn_overlay_api_routes.go         - Overlay-Routes
openvpn_overlay_template_api_handlers.go - Template-Handler
```

**API Endpoints (41 Routes):**
```
// Interface Management
GET    /api/v1/openvpn/interfaces
POST   /api/v1/openvpn/interfaces
GET    /api/v1/openvpn/interfaces/{id}
PUT    /api/v1/openvpn/interfaces/{id}
DELETE /api/v1/openvpn/interfaces/{id}
POST   /api/v1/openvpn/interfaces/{id}/start
POST   /api/v1/openvpn/interfaces/{id}/stop
POST   /api/v1/openvpn/interfaces/{id}/restart

// Client Management
GET    /api/v1/openvpn/clients
POST   /api/v1/openvpn/clients
GET    /api/v1/openvpn/clients/{id}
PUT    /api/v1/openvpn/clients/{id}
DELETE /api/v1/openvpn/clients/{id}
POST   /api/v1/openvpn/clients/{id}/disconnect
GET    /api/v1/openvpn/clients/{id}/config

// PKI Management
GET    /api/v1/openvpn/cas
POST   /api/v1/openvpn/cas
GET    /api/v1/openvpn/cas/{id}
DELETE /api/v1/openvpn/cas/{id}
POST   /api/v1/openvpn/cas/{id}/generate-server-cert
POST   /api/v1/openvpn/cas/{id}/generate-dh
POST   /api/v1/openvpn/cas/{id}/generate-tls-auth

// Overlay Management
GET    /api/v1/openvpn/overlay/exits
POST   /api/v1/openvpn/overlay/exits
GET    /api/v1/openvpn/overlay/exits/{id}
DELETE /api/v1/openvpn/overlay/exits/{id}
POST   /api/v1/openvpn/overlay/exits/{id}/activate
POST   /api/v1/openvpn/overlay/exits/{id}/deactivate
... (weitere ~15 Endpoints)
```

**Beibehaltene Features:**
- Interface CRUD
- Client CRUD
- PKI/CA Management
- Certificate Generation/Revocation
- Client-Config-Download
- Overlay Exit Management
- Analytics & Geo-Tracking

---

#### 2.2.5 Overlay Routing (35 Dateien, ~16,692 LOC)

**Dateien:**
```
overlay_client_routing.go             - Client-Routing-Engine (1,355 LOC)
overlay_client_routing_api.go         - Client-Routing-API (1,057 LOC)
overlay_exit_assignment_api.go        - Exit-Assignment
overlay_history_api.go                - Routing-History
overlay_interface_import_api.go       - Interface-Import
overlay_namespace_api.go              - Namespace-API
overlay_namespace_manager.go          - Namespace-Manager
overlay_policy_routing.go             - Policy-Routing
overlay_provider_api.go               - Provider-API
overlay_provider_api_routes.go        - Provider-Routes
overlay_providers_simplified_api.go   - Simplified-API
overlay_routing_api.go                - Routing-API
overlay_routing_api_helpers.go        - Routing-Helpers
overlay_routing_api_routes.go         - Routing-Routes
overlay_subnet_allocator.go           - Subnet-Allocator
overlay_wireguard_config_generator.go - WG-Config-Generator
unified_routing_api.go                - Unified-Routing-API
unified_routing_engine.go             - Unified-Routing-Engine (1,200 LOC)
unified_routing_engine_cross_protocol.go - Cross-Protocol (720 LOC)
routing_repository.go                 - Repository
routing_wireguard_sync.go             - WG-Sync
cross_protocol_routing_types.go       - Cross-Protocol-Types
```

**Beibehaltene Features:**
- Policy-Based Routing
- Multi-Exit-Support
- Round-Robin Rotation
- Geo-Nearest Selection
- Cross-Protocol Routing
- Bypass-Networks
- Health-Based Failover

---

#### 2.2.6 Security (82 Dateien, ~28,560 LOC)

**CrowdSec (28 Dateien):**
```
crowdsec_api_admin_http.go            - Admin-API
crowdsec_api_agent_http.go            - Agent-API
crowdsec_api_websocket.go             - WebSocket-Events
crowdsec_api_broadcasts.go            - Broadcasts
crowdsec_repository.go                - Repository (841 LOC)
crowdsec_whitelist_api.go             - Whitelist-API
crowdsec_whitelist_repository.go      - Whitelist-Repository
crowdsec_settings_api.go              - Settings-API
... (weitere 20 Dateien)
```

**Suricata (29 Dateien):**
```
suricata_api_handlers.go              - API-Handler
suricata_repository.go                - Repository
suricata_websocket_handler.go         - WebSocket
suricata_websocket_events.go          - Events
suricata_autoban_service.go           - Auto-Ban
suricata_deployment_validator.go      - Deployment-Validierung
... (weitere 23 Dateien)
```

**Shield & Access Control:**
```
shield_api.go                         - Shield-API
shield_provider_link_api.go           - Provider-Link (1,172 LOC)
access_control_allowed_ips.go         - IP-Whitelisting
access_control_api_routes.go          - API-Routes
access_control_repository.go          - Repository (859 LOC)
security_validator.go                 - Validierung
security_metrics_api.go               - Metrics-API
security_metrics_repository.go        - Metrics-Repository
```

**Beibehaltene Features:**
- CrowdSec Dashboard
- Suricata Dashboard
- Threat Detection
- Auto-Ban/Block
- Whitelist-Management
- Security-Metrics

---

#### 2.2.7 Agent Management (20 Dateien, ~5,481 LOC)

**Dateien:**
```
agent_manager.go                      - Agent-Lifecycle
agent_connection.go                   - Connection-Management
agent_config_admin_mutate.go          - Config-Mutations
agent_config_admin_query.go           - Config-Queries
agent_config_agent_api.go             - Agent-Side-API
agent_config_agent_api_handlers.go    - Handler
agent_config_endpoints.go             - Endpoints
agent_config_helpers.go               - Helpers
agent_config_report.go                - Reporting
agent_config_routes.go                - Routes
agent_config_types.go                 - Types
agent_key_manager.go                  - Key-Management
agent_metrics_api.go                  - Metrics-API
agent_metrics_history.go              - Metrics-History
agent_metrics_agent_specific.go       - Agent-Specific
agent_overlay_config_api.go           - Overlay-Config
agent_updates_api.go                  - Updates-API
agent_logs_api.go                     - Logs-API
agent_intervals_api.go                - Intervals-API
agent_command_sync.go                 - Command-Sync
```

**Beibehaltene Features:**
- Multi-Agent-Management
- Agent-Configuration
- Agent-Metrics-History
- Agent-Updates
- Agent-Logs

---

### 2.3 Gateway API Routes - Zusammenfassung

| Kategorie | Anzahl Routes | Datei |
|-----------|---------------|-------|
| WireGuard Interfaces | ~15 | wireguard_api_routes.go |
| WireGuard Peers | ~20 | vpn_peers_api_routes.go |
| OpenVPN Interfaces | ~10 | openvpn_api_routes.go |
| OpenVPN Clients | ~15 | openvpn_api_routes.go |
| OpenVPN PKI | ~10 | openvpn_api_routes.go |
| OpenVPN Overlay | ~15 | openvpn_overlay_api_routes.go |
| Overlay Routing | ~25 | overlay_routing_api_routes.go |
| Overlay Provider | ~15 | overlay_provider_api_routes.go |
| Security (CrowdSec) | ~20 | crowdsec_api_admin_http.go |
| Security (Suricata) | ~15 | suricata_api_handlers.go |
| Agent Management | ~20 | agent_config_routes.go |
| Auth | ~15 | auth_endpoints.go |
| **GESAMT** | **~195** | |

---

## PART 3: PORTIERUNGSPLAN

### 3.1 Grundprinzipien

1. **ADDITIV WAEHREND TRANSITION** - Neue unified Endpoints werden parallel entwickelt
2. **FEATURE PARITY** - Alle bestehenden Features muessen in unified API verfuegbar sein
3. **AUSFUEHRLICHE TESTS** - Vollstaendige Test-Coverage vor Legacy-Entfernung
4. **LEGACY DEPRECATION** - Nach erfolgreicher Migration wird alter Code entfernt
5. **KEIN DOPPELTER CODE** - Ziel ist EINE Codebasis, nicht zwei parallele

**MIGRATIONS-STRATEGIE:**
```
Phase 1-4: Unified API parallel entwickeln + testen
Phase 5:   Frontend komplett auf unified API migrieren
Phase 6:   Legacy-Endpoints deprecaten (Warnings)
Phase 7:   Legacy-Code entfernen nach Testphase
```

### 3.2 Phase 1: Foundation (Woche 1-2)

#### 3.2.1 Neue Dateien erstellen

**Gateway:**
```
cmd/gateway/unified_vpn_types.go              # Unified Request/Response Types
cmd/gateway/unified_vpn_repository.go         # Unified Query Layer
cmd/gateway/unified_vpn_api_routes.go         # Route Registration
cmd/gateway/unified_vpn_handlers.go           # Handler Stubs
cmd/gateway/unified_vpn_interface_handlers.go # Interface CRUD
cmd/gateway/unified_vpn_connection_handlers.go # Connection CRUD
```

**Database Migration:**
```sql
-- migrations/080_unified_vpn_views.sql
CREATE VIEW unified_vpn_interfaces AS ...
CREATE VIEW unified_vpn_connections AS ...
```

#### 3.2.2 Unified Types (unified_vpn_types.go)

```go
// UnifiedVPNInterface - Protokoll-agnostische Interface-Repraesentation
type UnifiedVPNInterface struct {
    ID                  int       `json:"id"`
    Protocol            string    `json:"protocol"` // wireguard, openvpn, ipsec
    AgentID             string    `json:"agent_id"`
    InterfaceName       string    `json:"interface_name"`
    InterfaceRole       string    `json:"interface_role"`
    InterfaceMode       string    `json:"interface_mode"`
    ListenPort          int       `json:"listen_port"`
    Status              string    `json:"status"`
    ConnectionCount     int       `json:"connection_count"`

    // Overlay-Felder (alle Protokolle)
    OverlayProviderInterfaceID *int   `json:"overlay_provider_interface_id,omitempty"`
    OverlayRoutingPolicy       string `json:"overlay_routing_policy,omitempty"`

    // Protokoll-spezifische Daten (polymorph)
    ProtocolConfig      interface{} `json:"protocol_config"`

    CreatedAt           time.Time `json:"created_at"`
    UpdatedAt           time.Time `json:"updated_at"`
}

// UnifiedVPNConnection - Peers/Clients vereinheitlicht
type UnifiedVPNConnection struct {
    ID                  int       `json:"id"`
    Protocol            string    `json:"protocol"`
    InterfaceID         int       `json:"interface_id"`
    InterfaceName       string    `json:"interface_name"`
    ConnectionName      string    `json:"connection_name"`
    IsConnected         bool      `json:"is_connected"`
    Endpoint            string    `json:"endpoint,omitempty"`
    AssignedNetworks    string    `json:"assigned_networks,omitempty"`
    TransferRX          int64     `json:"transfer_rx"`
    TransferTX          int64     `json:"transfer_tx"`
    LastHandshake       *time.Time `json:"last_handshake,omitempty"`

    // Protokoll-spezifisch
    ProtocolConfig      interface{} `json:"protocol_config"`

    CreatedAt           time.Time `json:"created_at"`
    UpdatedAt           time.Time `json:"updated_at"`
}
```

#### 3.2.3 Unified API Routes

**Neue Endpoints (ZUSAETZLICH zu bestehenden):**
```
# Unified Interfaces
GET    /api/v1/vpn/interfaces              # Liste aller VPN-Interfaces
POST   /api/v1/vpn/interfaces              # Neues Interface (protocol dispatch)
GET    /api/v1/vpn/interfaces/{id}         # Einzelnes Interface
PUT    /api/v1/vpn/interfaces/{id}         # Update Interface
DELETE /api/v1/vpn/interfaces/{id}         # Delete Interface
POST   /api/v1/vpn/interfaces/{id}/start   # Start Interface
POST   /api/v1/vpn/interfaces/{id}/stop    # Stop Interface
POST   /api/v1/vpn/interfaces/{id}/restart # Restart Interface
GET    /api/v1/vpn/interfaces/{id}/status  # Status Interface

# Unified Connections
GET    /api/v1/vpn/connections                    # Alle Connections
GET    /api/v1/vpn/interfaces/{id}/connections    # Connections pro Interface
POST   /api/v1/vpn/interfaces/{id}/connections    # Neue Connection
GET    /api/v1/vpn/connections/{id}               # Einzelne Connection
PUT    /api/v1/vpn/connections/{id}               # Update Connection
DELETE /api/v1/vpn/connections/{id}               # Delete Connection
POST   /api/v1/vpn/connections/{id}/disconnect    # Disconnect

# Protocol-Specific (delegiert an bestehende Handler)
POST   /api/v1/vpn/protocols/wireguard/keypair    # -> wireguard_keygen_api.go
GET    /api/v1/vpn/protocols/openvpn/cas          # -> openvpn_pki_api.go
POST   /api/v1/vpn/protocols/openvpn/cas          # -> openvpn_pki_api.go
```

### 3.3 Phase 2: Agent Command Mapping (Woche 3)

**Keine neuen Agent-Commands noetig!**

Die unified API im Gateway dispatched basierend auf `protocol` zu den bestehenden Commands:

```go
func (g *Gateway) HandleStartUnifiedVPNInterface(w http.ResponseWriter, r *http.Request) {
    // ... parse request, get interface from DB ...

    switch iface.Protocol {
    case "wireguard":
        // Sendet bestehenden "start_wireguard_interface" Command
        g.sendCommandToAgent(agentID, "start_wireguard_interface", map[string]interface{}{
            "interface_name": iface.InterfaceName,
        })
    case "openvpn":
        // Sendet bestehenden "openvpn_start" Command
        g.sendCommandToAgent(agentID, "openvpn_start", map[string]interface{}{
            "interface_name": iface.InterfaceName,
        })
    case "ipsec":
        // Zukuenftig: "ipsec_start_tunnel" Command
    }
}
```

### 3.4 Phase 3: Frontend Migration (Woche 4-6)

#### 3.4.1 Neue Service Layer

```javascript
// frontend/src/services/vpnServiceAdapter.js

import { wireguardApi } from './api/wireguardApi'
import { openvpnApi } from './api/openvpnApi'

export const vpnServiceAdapter = {
    // Unified Interface Operations
    async getInterfaces(filters = {}) {
        const response = await api.get('/api/v1/vpn/interfaces', { params: filters })
        return response.data
    },

    async createInterface(data) {
        return api.post('/api/v1/vpn/interfaces', data)
    },

    async startInterface(id) {
        return api.post(`/api/v1/vpn/interfaces/${id}/start`)
    },

    // Protocol-specific delegation for features not in unified API
    async generateWireGuardKeyPair() {
        return wireguardApi.generateKeyPair()
    },

    async getOpenVPNCAs() {
        return openvpnApi.getCAs()
    }
}
```

#### 3.4.2 Neue Vue Views

```
frontend/src/views/vpn/
├── VPNInterfacesView.vue       # Unified Interface List
├── VPNInterfaceDetail.vue      # Unified Interface Detail
├── VPNConnectionsView.vue      # Unified Connections List
└── pki/
    ├── PKIManagement.vue       # OpenVPN PKI (bleibt separat)
    └── CADetail.vue
```

### 3.5 Phase 4: IPSec Integration (Woche 7-9)

#### 3.5.1 Neue Agent Commands

```go
// cmd/agent/websocket_agent_ipsec.go (NEU)

"ipsec_create_tunnel"     // sudo ipsec auto --add <tunnel>
"ipsec_delete_tunnel"     // sudo ipsec auto --delete <tunnel>
"ipsec_start_tunnel"      // sudo ipsec auto --up <tunnel>
"ipsec_stop_tunnel"       // sudo ipsec auto --down <tunnel>
"ipsec_rekey_tunnel"      // sudo ipsec auto --rekey <tunnel>
"ipsec_status"            // sudo ipsec statusall
```

#### 3.5.2 Neue Gateway Components

```go
// Neue Dateien
cmd/gateway/ipsec_types.go
cmd/gateway/ipsec_repository.go
cmd/gateway/ipsec_api_handlers.go  // Implementiert unified API fuer IPSec
```

#### 3.5.3 Database Schema

```sql
-- migrations/081_ipsec_tables.sql

CREATE TABLE ipsec_tunnels (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(64) NOT NULL,
    tunnel_name VARCHAR(64) NOT NULL,
    local_subnet CIDR NOT NULL,
    remote_subnet CIDR NOT NULL,
    remote_gateway INET NOT NULL,
    ike_version INTEGER DEFAULT 2,
    encryption_algorithm VARCHAR(32),
    hash_algorithm VARCHAR(32),
    dh_group INTEGER,
    lifetime_seconds INTEGER,
    status VARCHAR(32) DEFAULT 'inactive',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Add to unified view
ALTER VIEW unified_vpn_interfaces AS
... UNION ALL
SELECT 'ipsec' AS protocol, ...
FROM ipsec_tunnels;
```

### 3.6 Phase 5: Frontend Complete Migration (Woche 10)

#### 3.6.1 Alle Views auf Unified API umstellen

- [ ] `InterfacesView.vue` -> `VPNInterfacesView.vue` (unified)
- [ ] `PeersView.vue` -> `VPNConnectionsView.vue` (unified)
- [ ] `OpenVPNInterfaces.vue` -> entfernen (unified ersetzt)
- [ ] `OpenVPNClients.vue` -> entfernen (unified ersetzt)
- [ ] Alle API-Calls auf `vpnServiceAdapter.js` umstellen
- [ ] Legacy-Views in `_deprecated/` verschieben

#### 3.6.2 Legacy-Service-Dateien deprecaten

- [ ] `interfacesApi.js` -> deprecation warning hinzufuegen
- [ ] `openvpnApi.js` -> deprecation warning hinzufuegen
- [ ] Re-exports fuer Backwards-Compatibility (temporaer)

---

### 3.7 Phase 6: Legacy Deprecation (Woche 11)

#### 3.7.1 Gateway Legacy-Endpoints deprecaten

- [ ] Deprecation-Header auf alle alten Endpoints:
  - `/api/v1/wireguard/*` -> `Deprecated: Use /api/v1/vpn/interfaces`
  - `/api/v1/openvpn/interfaces/*` -> `Deprecated: Use /api/v1/vpn/interfaces`
  - `/api/v1/openvpn/clients/*` -> `Deprecated: Use /api/v1/vpn/connections`
- [ ] Logging aller Legacy-Endpoint-Aufrufe
- [ ] Monitoring: Wer nutzt noch Legacy-Endpoints?

#### 3.7.2 Testphase

- [ ] 1 Woche Parallel-Betrieb mit Monitoring
- [ ] Alle Features via unified API verifizieren
- [ ] Performance-Vergleich legacy vs unified
- [ ] Keine Regressions in Produktion

---

### 3.8 Phase 7: Legacy Code Removal (Woche 12)

#### 3.8.1 Gateway Legacy-Dateien entfernen

**Zu entfernende Dateien (nach erfolgreicher Migration):**
```
# WireGuard Legacy (wird durch unified ersetzt)
cmd/gateway/wireguard_api_routes.go          # -> unified_vpn_api_routes.go
cmd/gateway/interfaces_api.go                # -> unified_vpn_handlers.go
cmd/gateway/interfaces_handlers_crud.go      # -> unified_vpn_interface_handlers.go
cmd/gateway/interfaces_control.go            # -> unified dispatch
cmd/gateway/peers_api.go                     # -> unified_vpn_connection_handlers.go

# OpenVPN Legacy (wird durch unified ersetzt)
cmd/gateway/openvpn_api_routes.go            # -> unified_vpn_api_routes.go
cmd/gateway/openvpn_interfaces_api.go        # -> unified_vpn_handlers.go
cmd/gateway/openvpn_clients_api.go           # -> unified_vpn_connection_handlers.go

# BEHALTEN (protokoll-spezifisch, nicht dupliziert):
cmd/gateway/openvpn_pki_api.go               # PKI bleibt separat
cmd/gateway/openvpn_ca_repository.go         # CA-Management bleibt
cmd/gateway/wireguard_keygen_api.go          # Key-Gen bleibt
cmd/gateway/wireguard_client_config.go       # Config-Download bleibt
```

#### 3.8.2 Frontend Legacy-Dateien entfernen

**Zu entfernende Dateien:**
```
# Legacy Views
frontend/src/views/InterfacesView.vue        # -> VPNInterfacesView.vue
frontend/src/views/PeersView.vue             # -> VPNConnectionsView.vue
frontend/src/views/vpn/openvpn/OpenVPNInterfaces.vue
frontend/src/views/vpn/openvpn/OpenVPNClients.vue

# Legacy Services
frontend/src/services/interfacesApi.js       # -> vpnServiceAdapter.js
frontend/src/services/openvpnApi.js          # Refactored, nur PKI behalten

# BEHALTEN:
frontend/src/views/vpn/openvpn/OpenVPNPKI.vue  # PKI bleibt separat
frontend/src/views/vpn/openvpn/OpenVPNCADetail.vue
```

#### 3.8.3 Agent - KEINE Aenderungen

**Agent-Code bleibt unveraendert!**
- Alle 95+ Commands bleiben bestehen
- Gateway dispatched unified -> protocol-specific commands
- Keine Duplikation im Agent

---

### 3.9 Migrations-Checkliste (Komplett)

#### Phase 1: Foundation (Woche 1-2)
- [ ] `unified_vpn_types.go` erstellen
- [ ] `unified_vpn_repository.go` erstellen
- [ ] `unified_vpn_api_routes.go` erstellen
- [ ] `unified_vpn_handlers.go` erstellen
- [ ] Database Migration `080_unified_vpn_views.sql`
- [ ] Unit Tests fuer unified types
- [ ] Integration Tests fuer unified handlers

#### Phase 2: Agent Integration (Woche 3)
- [ ] Protocol-Dispatch in unified handlers
- [ ] Verify alle bestehenden Commands funktionieren
- [ ] Test WireGuard via unified API
- [ ] Test OpenVPN via unified API

#### Phase 3: Frontend (Woche 4-6)
- [ ] `vpnServiceAdapter.js` erstellen
- [ ] `VPNInterfacesView.vue` erstellen
- [ ] `VPNInterfaceDetail.vue` erstellen
- [ ] `VPNConnectionsView.vue` erstellen
- [ ] Router-Updates

#### Phase 4: IPSec (Woche 7-9)
- [ ] `websocket_agent_ipsec.go` erstellen
- [ ] `ipsec_types.go` erstellen
- [ ] `ipsec_repository.go` erstellen
- [ ] `ipsec_api_handlers.go` erstellen
- [ ] Database Migration `081_ipsec_tables.sql`
- [ ] Frontend IPSec-Felder
- [ ] Tests

#### Phase 5: Frontend Complete Migration (Woche 10)
- [ ] Alle Views auf unified API umstellen
- [ ] Legacy-Views deprecaten
- [ ] E2E Tests komplett

#### Phase 6: Legacy Deprecation (Woche 11)
- [ ] Deprecation-Header auf Legacy-Endpoints
- [ ] Monitoring aktivieren
- [ ] 1 Woche Testbetrieb

#### Phase 7: Legacy Code Removal (Woche 12)
- [ ] Gateway Legacy-Dateien entfernen (~15 Dateien)
- [ ] Frontend Legacy-Dateien entfernen (~8 Dateien)
- [ ] Final Cleanup und Dokumentation
- [ ] Release Notes

---

## PART 4: FEATURE PRESERVATION MATRIX

### 4.1 WireGuard Features

| Feature | Current Implementation | Unified Implementation | Status |
|---------|----------------------|------------------------|--------|
| Interface CRUD | interfaces_api.go | unified_vpn_handlers.go (dispatch) | PRESERVE |
| Peer CRUD | peers_api.go | unified_vpn_connection_handlers.go | PRESERVE |
| Key Generation | wireguard_keygen_api.go | /api/v1/vpn/protocols/wireguard/keypair | PRESERVE |
| Client Config Download | wireguard_client_config.go | KEEP SEPARATE | PRESERVE |
| Interface Start/Stop | interfaces_control.go | unified dispatch | PRESERVE |
| Overlay Namespace | websocket_agent_overlay_namespace.go | KEEP AS-IS | PRESERVE |
| Cross-Protocol Routing | websocket_agent_cross_protocol_routing.go | KEEP AS-IS | PRESERVE |

### 4.2 OpenVPN Features

| Feature | Current Implementation | Unified Implementation | Status |
|---------|----------------------|------------------------|--------|
| Interface CRUD | openvpn_interfaces_api.go | unified dispatch | PRESERVE |
| Client CRUD | openvpn_clients_api.go | unified dispatch | PRESERVE |
| PKI/CA Management | openvpn_pki_api.go | KEEP SEPARATE | PRESERVE |
| Certificate Generation | websocket_agent_openvpn_pki.go | KEEP AS-IS | PRESERVE |
| Client Config Download | openvpn_client_config_generator.go | KEEP SEPARATE | PRESERVE |
| Overlay Exit Management | openvpn_overlay_api_handlers.go | KEEP SEPARATE | PRESERVE |
| Client Connect Events | openvpn_log_monitor.go | KEEP AS-IS | PRESERVE |
| Cross-Protocol Routing | unified_routing_engine_cross_protocol.go | KEEP AS-IS | PRESERVE |

### 4.3 Overlay/Routing Features

| Feature | Current Implementation | Unified Implementation | Status |
|---------|----------------------|------------------------|--------|
| Namespace Management | overlay_namespace_manager.go | KEEP AS-IS | PRESERVE |
| Policy Routing | overlay_policy_routing.go | KEEP AS-IS | PRESERVE |
| Client Routing (Shield) | overlay_client_routing.go | KEEP AS-IS | PRESERVE |
| Exit Assignment | overlay_exit_assignment_api.go | KEEP AS-IS | PRESERVE |
| Round-Robin Rotation | round_robin_rotation_worker.go | KEEP AS-IS | PRESERVE |
| Health-Based Failover | overlay_exit_health_rerouter.go | KEEP AS-IS | PRESERVE |
| Bypass Networks | peer_bypass_networks_helper.go | KEEP AS-IS | PRESERVE |

### 4.4 Security Features

| Feature | Current Implementation | Unified Implementation | Status |
|---------|----------------------|------------------------|--------|
| CrowdSec Integration | crowdsec_*.go (28 files) | KEEP AS-IS | PRESERVE |
| Suricata Integration | suricata_*.go (29 files) | KEEP AS-IS | PRESERVE |
| Security Metrics | security_metrics_*.go | KEEP AS-IS | PRESERVE |
| Access Control | access_control_*.go | KEEP AS-IS | PRESERVE |
| Shield Provider | shield_*.go | KEEP AS-IS | PRESERVE |

---

## PART 5: RISIKOBEWERTUNG

### 5.1 Hohe Risiken

| Risiko | Mitigation |
|--------|------------|
| Datenbank-Views Performance | Index-Optimierung, Query-Caching |
| API-Kompatibilitaet | Umfangreiche Integration-Tests |
| Agent-Command-Timing | Bestehende Commands unberuehrt |

### 5.2 Mittlere Risiken

| Risiko | Mitigation |
|--------|------------|
| Frontend-Migration Bugs | Schrittweise Migration, Feature-Flags |
| Type-Mismatch | Strikte TypeScript-Typen |
| Auth-Middleware-Konsistenz | Template von openvpn_api_routes.go |

### 5.3 Niedrige Risiken

| Risiko | Mitigation |
|--------|------------|
| Legacy-Endpoint-Nutzung | Redirects, Deprecation-Warnings |
| Dokumentations-Drift | Auto-generierte OpenAPI-Specs |

---

## ZUSAMMENFASSUNG

### Bestandsanalyse

| Komponente | Dateien | LOC | Commands/Endpoints |
|------------|---------|-----|-------------------|
| Agent | 127 | ~66,000 | 95+ Commands |
| Gateway | 449 | ~154,911 | 195+ Endpoints |
| **GESAMT** | **576** | **~221,000** | **290+** |

### Portierungsaufwand

| Phase | Dauer | Neue Dateien | Entfernte Dateien |
|-------|-------|--------------|-------------------|
| Phase 1: Foundation | 2 Wochen | 8 | 0 |
| Phase 2: Agent Integration | 1 Woche | 0 | 0 |
| Phase 3: Frontend | 3 Wochen | 8 | 0 |
| Phase 4: IPSec | 3 Wochen | 6 | 0 |
| Phase 5: Frontend Migration | 1 Woche | 0 | 0 |
| Phase 6: Legacy Deprecation | 1 Woche | 0 | 0 |
| Phase 7: Legacy Removal | 1 Woche | 0 | ~23 |
| **GESAMT** | **12 Wochen** | **22** | **~23** |

### Code-Reduktion nach Migration

| Komponente | Vorher | Nachher | Reduktion |
|------------|--------|---------|-----------|
| Gateway VPN-Dateien | ~54 | ~35 | -35% |
| Frontend VPN-Views | ~12 | ~6 | -50% |
| Frontend Services | ~3 | ~1 | -67% |
| **Duplizierter Code** | ~4,500 LOC | 0 | -100% |

### Kritische Erfolgsfaktoren

1. **FEATURE PARITY FIRST** - Unified API muss ALLE Features abdecken
2. **AUSFUEHRLICHE TESTS** - Vor jeder Entfernung vollstaendige Test-Coverage
3. **EINE CODEBASIS** - Ziel ist Konsolidierung, nicht Duplikation
4. **AGENT BLEIBT STABIL** - Keine Aenderungen an 95+ Commands
5. **MONITORING VOR REMOVAL** - Legacy-Nutzung tracken vor Entfernung

---

**Dokument erstellt:** 2026-01-10
**Autor:** Claude Code Analysis
**Naechster Review:** Nach Phase 1 Completion
