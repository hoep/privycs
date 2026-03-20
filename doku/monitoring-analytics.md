# Monitoring & Analytics

[Back to Index](README.md) | [Overview](overview.md) | [Database Schema](database-schema.md) | [Agent Architecture](agent-architecture.md)

---

## Overview

Privycs provides a multi-layered monitoring stack: real-time dashboard, per-site health metrics, VPN analytics, security analytics, fragmentation monitoring, and a configurable 4-tier data retention pipeline. All metrics are collected by agents and stored in PostgreSQL with automatic aggregation.

---

## Dashboard

**Route**: `/dashboard`

The main dashboard provides an at-a-glance view of the entire VPN infrastructure.

**Stat Cards (4):**
| Card | Data | Details |
|------|------|---------|
| Sites Health | Healthy / Degraded / Connected | Color-coded counts |
| VPN Status | WireGuard / OpenVPN / IPSec | Protocol breakdown with counts |
| Traffic | 24h bandwidth | Total RX/TX formatted |
| Alerts | Active alert count | Severity breakdown |

**Additional Widgets:**
- Mini latency chart (per-agent lines)
- Average CPU, memory, latency across all agents
- Mass Delete Indicator (if bulk operations pending)
- WebSocket-driven real-time updates

---

## Per-Site Monitoring

### Site Detail Overview

**Route**: `/sites/{agent-id}`

Each site has a monitoring overview with:
- Agent status (active/inactive)
- Last seen timestamp
- Public IPv4/IPv6 addresses
- FQDN and endpoint preference

### Configuration Sub-Tabs

**Route**: `/sites/{agent-id}/config/*`

14 configuration sub-tabs provide deep per-agent management:

| Tab | Purpose |
|-----|---------|
| Endpoints | Public IP, FQDN, endpoint preference |
| System | Hostname, timezone, general config |
| VPN Software | WireGuard/OpenVPN/strongSwan installation |
| Monitoring Intervals | Collection frequency per metric type |
| VPN | Interface-specific VPN configuration |
| Firewall | iptables rules management |
| Security | CrowdSec + Suricata deployment and config |
| Routing | Route tables and policy routing |
| Drift Detection | Configuration drift monitoring |
| History | Configuration change timeline |
| Overlay | Overlay provider and namespace config |
| DNS | CoreDNS + dnsmasq configuration |
| NAT Traversal | TCP tunnel configuration |

### Monitoring Tab

Real-time metrics charts:
- CPU usage over time
- Memory usage over time
- Disk usage
- Network bandwidth (per-interface)
- VPN peer connections
- Latency to gateway

---

## Analytics

**Route**: `/analytics/:tab(security|network|vpn|peers|fragmentation)`

### Security Analytics Tab

- Threat trends over time (bans, alerts)
- Top attacked scenarios
- Attack source geographic distribution
- Decision type breakdown (ban, captcha, throttle)

### Network Analytics Tab

- Bandwidth by interface
- Packet rates
- Error rates
- Traffic patterns over time

### VPN Analytics Tab

- Connection counts over time
- Protocol distribution
- Bandwidth per VPN protocol
- Client connection duration

### Peers Analytics Tab

- Peer uptime heatmaps (showing connection patterns)
- Handshake distribution charts
- Per-peer bandwidth trends
- Connection stability metrics

### Fragmentation Analytics Tab

- IP fragmentation events
- MTU analysis per interface
- Fragment creation/reassembly failure rates
- Per-interface TX errors and drops
- Recommended MTU settings

---

## Alerts

**Route**: `/alerts`

Real-time security alerts aggregated from CrowdSec and Suricata across all sites.

**Stat Cards (4, severity-colored):**
| Card | Color |
|------|-------|
| Critical Alerts | Red (error-*) |
| High Severity | Orange (warning-*) |
| Medium Severity | Yellow |
| Low Severity | Blue (info-*) |

**Alert Table (5 columns, compressed from 7):**
| Column | Content |
|--------|---------|
| Time | Alert timestamp |
| Agent + IP | Agent name with source IP (2-line cell) |
| Scenario + Category | Detection scenario with threat category (2-line cell) |
| Severity | Severity badge with color |
| Actions | View detail button |

**Features:**
- Severity filter buttons
- Time range selector
- Refresh button
- Alert detail modal (SuricataAlertDetailModal)
- Real-time WebSocket updates

---

## Metrics Collection Pipeline

### Agent Collectors

| Collector | Interval | WebSocket Message | DB Table |
|-----------|----------|-------------------|----------|
| System Metrics | 30s | `system_metrics` | system_metrics_timeseries |
| VPN Metrics | 60s | `vpn_comprehensive` | wireguard_metrics_timeseries |
| Peer Traffic | included in VPN | `peer_traffic` | peer_traffic_metrics |
| Network Metrics | included in system | `system_metrics` | network_metrics_timeseries |
| Security Metrics | 10s | `security_metrics` | security_metrics_common |
| Fragmentation | included in VPN | `vpn_comprehensive` | fragmentation_metrics_timeseries |
| Traffic Flows | 60s | `traffic_flow_report` | traffic_flows_timeseries |
| Latency | 30s | `latency_measurement` | site_latency |

### Configurable Intervals

**Route**: `/sites/{agent-id}/config/monitoring-intervals`

Each metric type's collection frequency can be adjusted per agent:
| Metric Type | Default | Range |
|-------------|---------|-------|
| System metrics | 30s | 10s - 5min |
| VPN metrics | 60s | 15s - 5min |
| Security metrics | 10s | 5s - 60s |
| Latency | 30s | 10s - 5min |

---

## Data Retention

### 4-Tier Aggregation Pipeline

```
Raw Data (6h or 24h depending on type)
    | Aggregation (SUM counters, AVG gauges, MAX peaks)
    v
1-Minute Buckets (7 days)
    | Further aggregation
    v
5-Minute Buckets (30 days)
    | Further aggregation
    v
Hourly Buckets (365 days)
    | Cleanup (expired data deleted)
    v
Gone
```

### Metric-Specific Tiers

| Metric | Raw | 1min | 5min | Hourly |
|--------|-----|------|------|--------|
| Peer Traffic | 6h | 7d | 30d | 365d |
| WireGuard Metrics | 6h | 7d | 30d | 365d |
| Network Metrics | 24h | - | 30d | 365d |
| System Metrics | 24h | - | 30d | 365d |
| Security Metrics | 24h | - | 30d | 365d |
| Fragmentation | 6h | 7d | 30d | 365d |
| Traffic Flows | 6h | 7d | 30d | 365d |

### Retention Presets

**Route**: `/settings/data-retention`

| Preset | Raw | 1min | 5min | Hourly |
|--------|-----|------|------|--------|
| Minimal Storage | 2h | 2d | 7d | 90d |
| Balanced (default) | 6h | 7d | 30d | 365d |
| Compliance 365 | 24h | 14d | 60d | 365d |
| Extended 730 | 48h | 30d | 90d | 730d |
| Custom | User-defined | User-defined | User-defined | User-defined |

### Per-Table Overrides

Individual tables can have custom retention settings that override the global preset:

| Setting | Description |
|---------|-------------|
| Table Name | Specific timeseries table |
| Enabled | Override active |
| Raw Retention Hours | Override raw tier |
| 1min Retention Days | Override 1-minute tier |
| 5min Retention Days | Override 5-minute tier |
| Hourly Retention Days | Override hourly tier |

### Storage Efficiency

| Table | Raw Size | With Retention | Reduction |
|-------|----------|---------------|-----------|
| Peer Traffic | 8.4 GB | 119 MB | 99.8% |
| WireGuard Metrics | 5.6 GB | 106 MB | 99.7% |
| Network Metrics | 1.3 GB | 37 MB | 99.6% |
| System Metrics | 518 MB | 18 MB | 99.5% |
| **Total (1 year)** | **~130 GB** | **~2.5 GB** | **98.3%** |

### Aggregation Schedule (pg_cron)

| Job | Schedule | Description |
|-----|----------|-------------|
| Raw -> 1min | Hourly at :05 | Aggregate raw to 1-minute buckets |
| 1min -> 5min | Daily at 03:10 | Aggregate 1-min to 5-min buckets |
| 5min -> hourly | Daily at 03:30 | Aggregate 5-min to hourly buckets |
| Raw cleanup | Hourly at :10 | Delete expired raw data |
| 1min cleanup | Daily at 03:15 | Delete expired 1-min data |
| 5min cleanup | Daily at 03:35 | Delete expired 5-min data |
| Hourly cleanup | Monthly (1st) at 04:00 | Delete expired hourly data |
| Storage snapshot | Daily at 01:00 | Capture per-table storage sizes |

### API Endpoints

| Method | Endpoint | Purpose |
|--------|----------|---------|
| GET | `/api/v1/settings/data-retention` | Get retention config |
| PUT | `/api/v1/settings/data-retention` | Update retention config |
| GET | `/api/v1/settings/data-retention/presets` | Available presets |
| GET | `/api/v1/settings/data-retention/storage` | Current storage stats |
| GET | `/api/v1/settings/data-retention/storage/history` | Storage trend history |
| GET | `/api/v1/settings/data-retention/tables` | Per-table config |
| PUT | `/api/v1/settings/data-retention/tables/{name}` | Update table config |
| POST | `/api/v1/settings/data-retention/cleanup` | Manual cleanup trigger |
| POST | `/api/v1/settings/data-retention/aggregate` | Manual aggregation |

---

## Prometheus Endpoint

**Endpoint**: `/metrics`

Privycs exposes a Prometheus-compatible metrics endpoint in exposition format.

**Metric Categories:**
- `privycs_agent_*` - Per-agent health metrics
- `privycs_vpn_*` - VPN connection metrics
- `privycs_security_*` - Security event metrics
- `privycs_system_*` - System resource metrics

Allows integration with Grafana, Prometheus, and other monitoring tools.

---

## Notification System

### Notification Thresholds

| Parameter | Description |
|-----------|-------------|
| CPU Threshold | Alert when CPU usage exceeds % |
| Memory Threshold | Alert when memory usage exceeds % |
| Disk Threshold | Alert when disk usage exceeds % |
| Latency Threshold | Alert when latency exceeds ms |
| Connection Threshold | Alert when too many connections |

**Note**: Thresholds in the `notification_thresholds` database table override code defaults. Always check DB values when debugging.

### Notification Channels

| Channel | Configuration |
|---------|--------------|
| Pushover | API token, user key, priority levels |
| Email | SMTP host, port, credentials, TLS |

### Flapping Detection

The notification system includes flap suppression:
- `FlappingDetector` tracks rapid state changes
- `shouldSuppressFlapping()` prevents notification storms
- Cooldown keys unify connect/disconnect events

---

## Configuration Drift Detection

Agents automatically detect when their running configuration diverges from the expected state defined in the gateway.

**Monitored:**
- WireGuard interface configuration
- iptables rules
- DNS configuration
- Routing tables

**Detection Method:**
- Agent periodically checks actual system state
- Compares with last pushed configuration
- Reports `drift_detected` WebSocket message if mismatch found

**Display**: Available in site config under "Drift Detection" tab.
