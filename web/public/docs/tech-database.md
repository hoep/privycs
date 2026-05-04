# Database Schema & Data Retention

[Back to Index](tech-architecture.md)

---

## Overview

Privycs uses **PostgreSQL 16+** with **pg_cron** for scheduled jobs. The schema spans **41+ migration files** covering VPN protocols, timeseries metrics, security, routing, and compliance. A 4-tier aggregation pipeline provides ~98% storage reduction.

---

## Aggregation Pipeline

```mermaid
aggregation-pipeline
```

### Metrics Tables

| Table Family | Raw Rate | Raw Retention | 1min | 5min | Hourly | Reduction |
|-------------|----------|---------------|------|------|--------|-----------|
| `peer_traffic_metrics` | 258/min | 6h (92 MB) | 7d (10 MB) | 30d (9 MB) | 365d (8 MB) | 99.8% |
| `wireguard_metrics_timeseries` | 219/min | 6h (79 MB) | 7d (10 MB) | 30d (9 MB) | 365d (8 MB) | 99.7% |
| `network_metrics_timeseries` | 55/min | 24h (20 MB) | -- | 30d (9 MB) | 365d (8 MB) | 99.6% |
| `system_metrics_timeseries` | 15/min | 24h (10 MB) | -- | 30d (4 MB) | 365d (4 MB) | 99.5% |
| `security_metrics_common` | 12/min | 24h | -- | 30d | 365d | 98% |
| `fragmentation_metrics_timeseries` | 10/min | 6h | 7d | 30d | 365d | -- |
| `traffic_flows_timeseries` | 1/min | 6h | 7d | 30d | 365d | -- |

**Total projected**: 130 GB/year raw -> ~2.5 GB with retention (98% reduction)

---

## Key Tables by Feature

### VPN Protocol Tables

**WireGuard:**
- `wireguard_interfaces` -- id, agent_id, interface_name, port, private_key, public_key, address (INET), listen_port, mtu
- `wireguard_peers` -- id, interface_id (FK), public_key, allowed_ips (TEXT[]), endpoint, persistent_keepalive, peer_type, private_key_encrypted, encryption_method, wg_interface_ip, **dns_only** (BOOLEAN, default false)

**OpenVPN:**
- `openvpn_interfaces` -- Server/client interface configurations
- `openvpn_clients` -- Client certificates and provisioning
- `openvpn_overlay_exits` -- Exit pool for overlay routing, **dns_only** (BOOLEAN, default false)
- `openvpn_exit_pool` -- Exit pool for overlay load distribution

**IPSec:**
- `ipsec_interfaces` -- core interface row; **pq_safe** (BOOLEAN, default false), **ppk_id** (VARCHAR(64)), **ppk_secret_encrypted** (TEXT)
- `ipsec_connections` -- id, name, local_subnets, remote_subnets, authentication, status
- `ipsec_templates` -- Reusable connection templates
- `ipsec_eap_users` -- EAP authentication credentials
- `ipsec_peer_networks` -- Peer network definitions
- `ipsec_traffic_metrics` -- IPSec-specific traffic with aggregation

**Unified:**
- `unified_vpn_connections` -- Protocol-agnostic abstraction (type: wireguard/openvpn/ipsec, role: overlay_client/overlay_gateway/site_to_site)
- `unified_provider_exits` -- VIEW that unions WireGuard, OpenVPN and IPSec exit-point rows under a single shape: `exit_vpn_type, exit_id, exit_name, country_code, city, endpoint, health_status, latency_ms, direct_interface_id, direct_interface_name, direct_agent_id, created_at, updated_at, dns_only`. The IPSec branch hardcodes `false AS dns_only` because IPSec exits don't expose the column at the protocol-specific level. Drives `/api/v1/vpn/exits` and the unified exit-point UI.

#### `dns_only` semantics

Both `wireguard_peers.dns_only` and `openvpn_overlay_exits.dns_only`
are filtered to `false` in the gateway's auto-selection queries (geo,
latency, round-robin, failover) so DNS-only exits stay out of the
overlay-routing rotation. They remain reachable for DNS routing
policies. The same flag is exposed by the unified-view API and the
shared peer-edit modal as a single toggle.

#### `ipsec_interfaces.pq_safe` and the PPK columns

The `pq_safe` BOOLEAN flag, plus `ppk_id` (public RFC 8784 PPK
identifier) and `ppk_secret_encrypted` (AES-256-GCM-encrypted
256-bit secret), implement post-quantum protection for IPSec on a
per-interface basis. When `pq_safe = true`, the gateway generates
the PPK on interface create and persists both columns; the secret
is decrypted server-side only at swanctl push time and shipped to
the agent over the encrypted WebSocket channel. The agent renders
a `ppk` secret block plus `ppk_id` and `ppk_required = yes`
attributes in `swanctl.conf`, and strongSwan mixes the PPK into
the IKE_AUTH key derivation alongside the classical (EC)DH
agreement. See [Post-Quantum Safe Connections (RFC 8784 PPK)](vpn-ipsec.md#post-quantum-safe-connections-rfc-8784-ppk)
for the threat model and operational details.

The encryption key for `ppk_secret_encrypted` is the gateway
master key — the same key used for `wireguard_peers.private_key_encrypted`.
Restoring a backup on a gateway with a different master key
requires recreating PQ-Safe interfaces; the encrypted secrets
cannot be decrypted with a new key.

### Timeseries Table Structure

**peer_traffic_metrics (raw)**
```sql
timestamp TIMESTAMPTZ, agent_id VARCHAR(255), interface_name VARCHAR,
peer_public_key VARCHAR, rx_bytes BIGINT, tx_bytes BIGINT,
is_connected BOOLEAN, connected_ip INET, last_handshake TIMESTAMPTZ
```

**peer_traffic_metrics_1min (aggregated)**
```sql
PRIMARY KEY (time_bucket, agent_id, interface_name, peer_public_key)
rx_bytes_sum BIGINT, tx_bytes_sum BIGINT,
connected_ip INET, last_handshake_latest TIMESTAMPTZ,
connected_percent NUMERIC(5,2), sample_count INTEGER
```

**system_metrics_timeseries (raw)**
```sql
timestamp TIMESTAMPTZ, agent_id VARCHAR(255),
cpu_usage NUMERIC(5,2), memory_usage NUMERIC(5,2), disk_usage NUMERIC(5,2),
load_average_1m/5m/15m NUMERIC(4,2), swap_usage NUMERIC(5,2),
io_read_bytes BIGINT, io_write_bytes BIGINT
```

**security_metrics_common (raw)**
```sql
timestamp TIMESTAMPTZ, agent_id VARCHAR(255),
source VARCHAR CHECK ('crowdsec' | 'suricata'),
alerts_generated BIGINT, events_processed_total/ok/failed BIGINT,
block_decisions_total BIGINT, processing_success_rate NUMERIC(5,2),
memory_usage_mb NUMERIC(8,2), cpu_usage_percent NUMERIC(5,2),
active_threats INTEGER, collection_duration_ms INTEGER
```

### Security & Compliance Tables

**CrowdSec:**
- `crowdsec_decisions` -- IP, scenario, origin, duration, threat_domain, is_active, created_at, expires_at

**Device Posture:**
- `posture_policies` -- id, name, description, action (warn/block/quarantine), enabled, priority
- `posture_policy_rules` -- id, policy_id (FK), check_type, operator, expected_value
- `posture_reports` -- id, agent_id (UNIQUE), report_data (JSONB), compliance_status, violations (JSONB), last_checked
- `posture_report_history` -- PK(time, agent_id), compliance_status, violations, report_data (90-day retention)

**Check types** (enforced by the `posture_policy_rules_check_type_check` constraint):

- *Baseline*: os_version, os_name, firewall_enabled, disk_encryption, antivirus_active, kernel_version, client_version, crowdsec_enabled, ssh_bouncer_active, suricata_enabled, wireguard_installed, openvpn_installed, strongswan_installed, auto_updates_enabled
- *Patch compliance & hardening (migration 043)*: security_updates_pending, reboot_required, mac_mode, auditd_enabled, time_synced, disk_free_percent_root, ip_forwarding_enabled, days_since_last_update, ssh_root_login_disabled, crowdsec_decision_count

The constraint rejects any other identifier with a 400 at the API
layer. The full semantics of each check (return type, tri-state
"could not determine" handling, supported distros) live in the
[Device Posture & Flows](compliance.md) guide.

**Operators**: equals, not_equals, gte, lte, contains, regex

**Traffic Flows:**
- `traffic_flows_timeseries` -- PK(time, agent_id, protocol, src_ip, dst_ip, dst_port), interface_name, state, process_name, rx_bytes, tx_bytes, connection_count
- Raw uses `rx_bytes`/`tx_bytes`, aggregated uses `rx_bytes_sum`/`tx_bytes_sum`
- src_ip removed in aggregation to reduce cardinality

### Web Access Tables

- `web_pki_ca` -- Internal CA (ECDSA), ca_cert_pem, ca_key_pem, serial_counter, fingerprint_sha256
- `web_pki_certificates` -- Per-domain wildcard certs signed by internal CA
- `web_access_domains` -- base_domain (UNIQUE), wildcard_cert_path, auto_renew, is_active
- `web_access_resources` -- name, subdomain, domain_id (FK), target_host:port:protocol, health_status, health_check_path, require_mfa, allowed_user_ids/group_ids, custom_headers (JSONB)

### Connectivity Tables

- `networks` -- Named CIDR ranges (name, cidr, type, location, vlan_id)
- `network_groups` -- Logical grouping of networks
- `domain_routing_rules` -- Domain pattern, target_interface_id, priority, action, layer
- `domain_routing_templates` -- Reusable domain routing configs
- `agent_routes` -- Per-agent routing rules
- `server_networks` -- Server-side network definitions
- `excluded_networks` -- Networks excluded from VPN
- `site_to_site_links` -- UUID PK, link_name, site_a/b_agent_id, site_a/b_interface_id (FK), site_a/b_subnet, status (pending/deploying/connected/error/deleted)

### Enrollment Tables

- `connect_enrollment_tokens` -- token (64 hex), label, interface_id (FK), peer_type, tunnel_type, server_networks, dns_override, expires_at, max_uses, use_count, is_revoked
- `connect_client_credentials` -- peer_id (FK), jwt_secret (128 chars), hostname, os, arch, enrolled_via (FK), is_revoked, last_used_at

### Data Retention Configuration

- `data_retention_config` -- preset (minimal_storage/balanced/compliance_365/extended_730/custom), raw/1min/5min/hourly retention values, enabled
- `data_retention_table_config` -- Per-table overrides (table_name UNIQUE, retention values, collection_frequency_per_min)
- `data_retention_job_log` -- Audit trail (job_name, tier, status, rows_processed/deleted, space_freed_mb, error_message)
- `data_retention_storage_history` -- Daily snapshots (total_size_bytes, per_table_sizes JSONB)
- `data_retention_snapshot_config` -- interval_minutes (5-1440, default 60)

### Notification Tables

- `notification_thresholds` -- table_name, metric_name, threshold_value, action (overrides code defaults)
- `pushover_notification_settings` -- Pushover integration config

### DNS Tables

- `global_dns_settings` -- upstream_servers (TEXT[]), local_domains, cache_ttl, enabled
- `doh_providers` -- DNS-over-HTTPS provider configurations

---

## Scheduled Jobs (pg_cron)

| Job | Schedule | Function |
|-----|----------|----------|
| Peer traffic raw -> 1min | Hourly :05 | `aggregate_peer_traffic_to_1min()` |
| Peer traffic 1min -> 5min | Daily 03:10 | `aggregate_peer_traffic_1min_to_5min()` |
| Peer traffic 5min -> hourly | Daily 03:30 | `aggregate_peer_traffic_5min_to_hourly()` |
| Peer traffic raw cleanup | Hourly :15 | `cleanup_peer_traffic_raw()` |
| Peer traffic 1min cleanup | Daily 03:20 | `cleanup_peer_traffic_1min()` |
| Peer traffic 5min cleanup | Daily 03:40 | `cleanup_peer_traffic_5min()` |
| Peer traffic hourly cleanup | Monthly 1st 04:00 | `cleanup_peer_traffic_hourly()` |
| Security metrics -> 5min | Hourly :00 | `aggregate_metrics_to_5min()` |
| Security 5min -> hourly | Daily 02:00 | `aggregate_5min_to_hourly()` |
| Security raw cleanup | Hourly :10 | `cleanup_raw_metrics()` |
| Network/System/WG -> 1min | Every minute | `aggregate_*_1min()` |
| WG 1min -> 5min | Every 5 min | `aggregate_wireguard_metrics_5min()` |
| Storage snapshot | Daily 01:00 | `create_storage_snapshot()` |
| Posture history cleanup | Configurable | `cleanup_posture_report_history()` |
| Traffic flows cleanup | Per-tier | `cleanup_traffic_flows_*()` |

---

## Aggregation Safety Mechanisms

- `ON CONFLICT` clauses prevent re-aggregation of already-processed data
- Existence checks before deletion (safety gates)
- Window-based processing to avoid long locks
- `::FLOAT` cast on `EXTRACT(EPOCH...)` return values (type mismatch fix)
- Delta aggregation for counter metrics (SUM), gauge aggregation (AVG/MAX)
- Panic recovery wrappers on all worker functions

---

## Key Indexes

All timeseries tables use composite primary keys `(time, agent_id, ...)` and secondary indexes:
- `idx_*_agent_time` on `(agent_id, time DESC)` for agent-filtered queries
- `idx_*_peer_time` on `(peer_public_key, time DESC)` for peer-specific queries
- Partial indexes: `WHERE enabled = true`, `WHERE is_active = true`

### Retention Presets

| Preset | Raw | 1min | 5min | Hourly |
|--------|-----|------|------|--------|
| Minimal Storage | 2h | 2d | 7d | 90d |
| Balanced (default) | 6h | 7d | 30d | 365d |
| Compliance 365 | 24h | 14d | 60d | 365d |
| Extended 730 | 48h | 30d | 90d | 730d |

---

## Migration Files (Key Migrations)

| Range | Content |
|-------|---------|
| 001-013 | Core tables: users, agents, wireguard interfaces/peers, networks |
| 014-018 | Data retention infrastructure (config, jobs, snapshots) |
| 019-035 | Timeseries tables, aggregation functions, cleanup functions |
| 036-037 | Web PKI CA, web access resources |
| 038 | Fragmentation metrics with 3-tier pipeline |
| 039 | Posture policies, rules, reports, history |
| 040 | Traffic flows with 4-tier pipeline |
| 041 | Site-to-site links |
| 042-060 | OpenVPN tables, overlay enhancements |
| 065-066 | Notification settings, thresholds |
| 070-085 | Overlay refactoring, unified VPN views |
| 087-106 | IPSec tables, certificates, EAP, peer networks |
| 107-110 | Domain routing rules, templates, layer options |
| 111-123 | DNS providers, enrollment, NAT traversal, TCP tunnels, connect enrollment |
| 124-129 | Fixes, OpenVPN client uniqueness, China ecosystem domain-routing templates |
| 130 | IPSec post-quantum safe via RFC 8784 PPK (`ipsec_interfaces.pq_safe`, `ppk_id`, `ppk_secret_encrypted`) |
