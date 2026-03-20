# Database Schema

[Back to Index](README.md) | [Architecture](architecture.md) | [Monitoring & Analytics](monitoring-analytics.md) | [API Reference](api-reference.md)

---

## Overview

Privycs uses **PostgreSQL 16+** with **pg_cron** for scheduled jobs. The schema spans **127+ migration files** covering VPN protocols, timeseries metrics, security, routing, and compliance.

---

## Schema Organization by Feature

### 1. Authentication & Users

| Table | Purpose |
|-------|---------|
| `users` | User accounts (email, password hash, role, MFA settings) |
| `sessions` | Active JWT sessions |
| `oauth_providers` | OAuth provider configurations (Google, GitHub, Microsoft, custom) |
| `oauth_ui_enhancements` | OAuth button styling |
| `passkey_credentials` | WebAuthn/FIDO2 credentials |
| `connect_enrollments` | Device enrollment tokens |

### 2. Agent Management

| Table | Purpose |
|-------|---------|
| `agent_configurations` | Per-agent settings (JSONB), public IPs, FQDN |
| `agent_enrollments` | Agent registration tokens and enrollment state |
| `agent_logs` | Agent event/audit log |
| `device_types` | Supported device type enumeration |

### 3. WireGuard

| Table | Purpose |
|-------|---------|
| `wireguard_interfaces` | Interface configs (name, port, keys, address, MTU) |
| `wireguard_peers` | Peer configs (public key, allowed IPs, endpoint, keepalive) |
| `peer_traffic_metrics` | Raw peer traffic timeseries (6h retention) |
| `peer_traffic_metrics_1min` | 1-minute aggregation (7d) |
| `peer_traffic_metrics_5min` | 5-minute aggregation (30d) |
| `peer_traffic_metrics_hourly` | Hourly aggregation (365d) |
| `wireguard_metrics_timeseries` | Raw interface metrics (6h) |
| `wireguard_metrics_1min` | 1-minute aggregation (7d) |
| `wireguard_metrics_5min` | 5-minute aggregation (30d) |
| `wireguard_metrics_hourly` | Hourly aggregation (365d) |

### 4. OpenVPN

| Table | Purpose |
|-------|---------|
| `openvpn_interfaces` | Server/client interface configs |
| `openvpn_clients` | Client configurations and certificates |
| `openvpn_exit_pool` | Exit pool system for load distribution |

### 5. IPSec/IKEv2

| Table | Purpose |
|-------|---------|
| `ipsec_connections` | Connection configs (local/remote subnets, auth method) |
| `ipsec_templates` | Reusable connection templates |
| `ipsec_eap_users` | EAP authentication credentials |
| `ipsec_peer_networks` | Peer network definitions |
| `ipsec_traffic_metrics` | IPSec-specific traffic metrics |

### 6. Unified VPN

| Table | Purpose |
|-------|---------|
| `unified_vpn_connections` | Protocol-agnostic connection abstraction (WG/OpenVPN/IPSec) |

### 7. Overlay & Multi-Hop

| Table | Purpose |
|-------|---------|
| `overlay_providers` | External VPN provider configs (JSONB config + dynamic status) |
| `overlay_endpoints` | Endpoint definitions with history |
| `overlay_routing_policies` | Routing policy definitions |

### 8. System Metrics

| Table | Retention | Key Columns |
|-------|-----------|-------------|
| `system_metrics_timeseries` | 24h | cpu_usage, memory_usage, disk_usage, load_average, swap, io_bytes |
| `system_metrics_5min` | 30d | Aggregated AVG/MAX |
| `system_metrics_hourly` | 365d | Aggregated AVG/MAX |
| `network_metrics_timeseries` | 24h | bytes_recv/sent, packets, errors, drops per interface |
| `network_metrics_5min` | 30d | Aggregated SUM/AVG |
| `network_metrics_hourly` | 365d | Aggregated SUM/AVG |

### 9. Security Metrics

| Table | Retention | Key Columns |
|-------|-----------|-------------|
| `security_metrics_common` | 24h | source (crowdsec/suricata), alerts, events, blocks, processing_rate |
| `security_metrics_common_5min` | 30d | Aggregated |
| `security_metrics_common_hourly` | 365d | Aggregated |
| `crowdsec_decisions` | Custom | IP, scenario, origin, duration, threat_domain, is_active |

### 10. Fragmentation Metrics

| Table | Retention | Key Columns |
|-------|-----------|-------------|
| `fragmentation_metrics_timeseries` | 6h | frag_fails, frag_creates, reasm_fails, tx_errors, mtu |
| `fragmentation_metrics_1min` | 7d | MAX aggregates |
| `fragmentation_metrics_5min` | 30d | MAX aggregates |
| `fragmentation_metrics_hourly` | 365d | MAX aggregates |

### 11. Traffic Flows

| Table | Retention | Key Columns |
|-------|-----------|-------------|
| `traffic_flows_timeseries` | 6h | protocol, src_ip (INET), dst_ip (INET), dst_port, rx/tx_bytes, connections |
| `traffic_flows_1min` | 7d | Aggregated (src_ip removed), rx/tx_bytes_sum |
| `traffic_flows_5min` | 30d | Further aggregated |
| `traffic_flows_hourly` | 365d | Long-term trends |

**Note**: Raw table uses `rx_bytes`/`tx_bytes` columns; aggregated tables use `rx_bytes_sum`/`tx_bytes_sum`.

### 12. Device Posture

| Table | Purpose |
|-------|---------|
| `posture_policies` | Compliance rules (name, action [warn/block/quarantine], priority) |
| `posture_policy_rules` | Individual checks (check_type, operator, expected_value) FK to policies |
| `posture_reports` | Latest posture per agent (agent_id UNIQUE, report_data JSONB) |
| `posture_report_history` | Audit trail PK(time, agent_id), 90-day retention |

**Check Types**: os_version, firewall_enabled, disk_encryption, antivirus_active, kernel_version, client_version, crowdsec_enabled, suricata_enabled, wireguard_installed, openvpn_installed, strongswan_installed, auto_updates_enabled

**Operators**: equals, not_equals, gte, lte, contains, regex

### 13. Site-to-Site

| Table | Purpose |
|-------|---------|
| `site_to_site_links` | S2S link tracking (UUID PK, sites, interfaces, subnets, status lifecycle) |

**Status**: pending -> deploying -> connected / error -> deleted

### 14. Web Access

| Table | Purpose |
|-------|---------|
| `web_access_domains` | Base domains with wildcard cert paths |
| `web_access_resources` | Per-resource config (subdomain, target, health check, auth) |
| `web_pki_ca` | Internal CA for domain SSL |
| `web_pki_certificates` | Per-domain wildcard certificates |

### 15. Routing & Connectivity

| Table | Purpose |
|-------|---------|
| `networks` | Network catalog (name, CIDR, tags) |
| `network_groups` | Logical network grouping |
| `domain_routing_rules` | Domain-based routing rules |
| `domain_routing_policy_rules` | Policy rules with layer options |
| `domain_routing_templates` | Reusable domain routing configs |
| `access_control_rules` | RBAC access control |
| `agent_routes` | Per-agent routing rules |
| `server_networks` | Server-side network definitions |
| `excluded_networks` | Networks excluded from VPN |
| `routing_sync_log` | Route sync audit trail |

### 16. DNS

| Table | Purpose |
|-------|---------|
| `global_dns_settings` | Upstream servers, local domains, cache TTL |
| `doh_providers` | DNS-over-HTTPS provider configs |

### 17. Data Retention Infrastructure

| Table | Purpose |
|-------|---------|
| `data_retention_config` | Global retention presets and settings |
| `data_retention_table_config` | Per-table retention overrides |
| `data_retention_job_log` | Job execution audit trail |
| `data_retention_storage_history` | Daily storage snapshots |
| `data_retention_snapshot_config` | Snapshot interval settings |
| `aggregation_worker_config` | Worker task distribution |

### 18. Notifications

| Table | Purpose |
|-------|---------|
| `notification_thresholds` | Alert thresholds (overrides code defaults) |
| `pushover_notification_settings` | Pushover push notification config |

### 19. Threat Intelligence

| Table | Purpose |
|-------|---------|
| `threat_taxonomy` | Threat classification system |
| `suricata_mappings` | Suricata alert -> threat mapping |
| `crowdsec_mappings` | CrowdSec scenario -> threat mapping |
| `blocklist_mappings` | Blocklist -> threat mapping |

### 20. NAT Traversal

| Table | Purpose |
|-------|---------|
| `nat_traversal_config` | NAT hole-punching configuration |
| `tcp_tunnels` | TCP tunnel definitions |

---

## Data Retention Pipeline

### Aggregation Schedule (pg_cron)

| Job | Schedule | Operation |
|-----|----------|-----------|
| Raw -> 1min | Hourly at :05 | SUM counters, AVG gauges |
| 1min -> 5min | Daily at 03:10 | Further aggregation |
| 5min -> hourly | Daily at 03:30 | Further aggregation |
| Raw cleanup | Hourly at :10 | Delete expired raw data |
| 1min cleanup | Daily at 03:15 | Delete expired 1-min data |
| 5min cleanup | Daily at 03:35 | Delete expired 5-min data |
| Hourly cleanup | Monthly 1st at 04:00 | Delete expired hourly data |
| Storage snapshot | Daily at 01:00 | Per-table size capture |

### Aggregation Safety

- `ON CONFLICT` clauses prevent re-aggregation
- Existence checks before deletion
- Window-based processing to avoid locks
- `::FLOAT` cast on `EXTRACT(EPOCH...)` return values
- Delta aggregation for counters, AVG/MAX for gauges

### Retention Presets

| Preset | Raw | 1min | 5min | Hourly |
|--------|-----|------|------|--------|
| Minimal | 2h | 2d | 7d | 90d |
| Balanced | 6h | 7d | 30d | 365d |
| Compliance 365 | 24h | 14d | 60d | 365d |
| Extended 730 | 48h | 30d | 90d | 730d |

### Storage Projection

| State | Size |
|-------|------|
| Current raw (no retention) | ~16 GB |
| Projected 1 year (no retention) | ~130 GB |
| With retention (balanced) | ~2.5 GB |
| Reduction | 98.3% |

---

## Key Indexes

### Timeseries Tables
All timeseries tables have composite primary keys `(time/timestamp, agent_id, ...)` and secondary indexes on `(agent_id, time)` for agent-filtered queries.

### Posture Tables
- `idx_posture_reports_agent` (agent_id)
- `idx_posture_reports_status` (compliance_status)
- `idx_posture_history_agent_time` (agent_id, time)

### Traffic Flows
- `idx_traffic_flows_agent_time` (agent_id, time)

### Web Access
- `idx_web_access_resources_subdomain` (subdomain)
- `idx_web_access_resources_active` (is_active)

### Retention
- `idx_job_log_time`, `idx_job_log_status`, `idx_job_log_type`
- `idx_storage_history_date`

---

## Migration File List (Key Migrations)

| Migration | Content |
|-----------|---------|
| 001-010 | Core tables (users, agents, interfaces, peers, networks) |
| 011-015 | Overlay providers, peer templates, access control |
| 016-018 | Data retention infrastructure (config, jobs, snapshots) |
| 019-025 | Timeseries tables (peer, WG, network, system metrics) |
| 026-035 | Aggregation functions, cleanup functions, indexes |
| 036-037 | Web PKI CA, web access resources |
| 038 | Fragmentation metrics timeseries |
| 039 | Posture policies, rules, reports, history |
| 040 | Traffic flows timeseries + aggregation tiers |
| 041 | Site-to-site links |
| 042-060 | OpenVPN tables, overlay enhancements |
| 065-066 | Notification settings, thresholds |
| 070-085 | Overlay refactoring, unified VPN views |
| 087-106 | IPSec tables, certificates, EAP, peer networks |
| 107-110 | Domain routing rules, templates, layer options |
| 111-123 | DNS providers, enrollment, NAT traversal, TCP tunnels |
| 124-127 | Fixes and enhancements |

**Total**: 127+ migration files, all applied sequentially.
