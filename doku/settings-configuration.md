# Settings & Configuration

[Back to Index](README.md) | [Overview](overview.md) | [Frontend Pages](frontend-pages.md)

---

## Overview

All system-wide settings are accessible under `/settings` with a sidebar navigation. Per-agent settings are under `/sites/{agent-id}/config/*`.

---

## Settings Navigation

**Route**: `/settings`

| Nav Item | Route | Description |
|----------|-------|-------------|
| SSL Configuration | `/settings/ssl` | TLS certificate management |
| System | `/settings/system` | General system settings |
| OAuth Providers | `/settings/oauth` | External identity providers |
| Email Settings | `/settings/email` | SMTP configuration |
| Tools | `/settings/tools` | Additional tools |
| Data Retention | `/settings/data-retention` | Retention policy config |
| DNS | `/settings/dns` | Global DNS settings |
| Threat Intelligence | `/settings/threat-intel` | Threat feed configuration |
| Maintenance | `/settings/maintenance` | Database maintenance |
| Updates | `/settings/updates` | System update management |
| NAT Traversal | `/settings/nat-traversal` | NAT traversal settings |
| Web Access | `/settings/web-access` | Reverse proxy settings |
| Compliance Reporting | `/settings/compliance` | Posture + flow intervals |

---

## SSL Configuration

**Route**: `/settings/ssl`

Manage TLS certificates for the gateway HTTPS endpoint.

| Parameter | Description |
|-----------|-------------|
| Certificate Path | Path to TLS certificate file |
| Key Path | Path to TLS private key |
| CA Bundle Path | Optional CA chain file |
| Auto-Renew | Enable Let's Encrypt auto-renewal |
| Cloudflare API Token | For DNS challenge validation |
| Cloudflare Zone ID | DNS zone for challenge |

---

## System Settings

**Route**: `/settings/system`

General platform configuration:

| Parameter | Description |
|-----------|-------------|
| Platform Name | Display name for the installation |
| Admin Email | System administrator email |
| Default Timezone | Default timezone for new agents |
| Registration Enabled | Allow new user registration |
| Session Timeout | JWT token expiration |
| Maintenance Mode | Enable/disable maintenance mode |

---

## OAuth Providers

**Route**: `/settings/oauth`

Configure external identity providers for federated authentication.

### Supported Providers

| Provider | Parameters |
|----------|-----------|
| **Google** | Client ID, Client Secret, Allowed Domains |
| **GitHub** | Client ID, Client Secret, Allowed Organizations |
| **Microsoft** | Client ID, Client Secret, Tenant ID |
| **Custom OIDC** | Discovery URL, Client ID, Client Secret, Scopes |

### Provider Parameters

| Parameter | Description |
|-----------|-------------|
| Provider Name | Display name |
| Provider Type | google / github / microsoft / custom |
| Client ID | OAuth client identifier |
| Client Secret | OAuth client secret (encrypted in DB) |
| Scope | Requested OAuth scopes |
| Discovery URL | OIDC discovery endpoint |
| Enabled | Provider active toggle |
| Button Color | Custom UI button color |
| Button Text Color | Custom UI text color |

---

## Email Settings

**Route**: `/settings/email`

SMTP configuration for email notifications.

| Parameter | Description |
|-----------|-------------|
| SMTP Host | Email server hostname |
| SMTP Port | Server port (25, 465, 587) |
| Username | SMTP authentication username |
| Password | SMTP authentication password |
| From Address | Sender email address |
| From Name | Sender display name |
| TLS Mode | None, STARTTLS, or TLS |
| Verify Certificates | Validate server TLS certificates |

---

## Data Retention

**Route**: `/settings/data-retention`

See [Monitoring & Analytics - Data Retention](monitoring-analytics.md#data-retention) for full documentation.

**Page Sections:**
1. **Active Preset**: Current retention preset with switch option
2. **Per-Table Configuration**: Override settings for individual tables
3. **Storage Usage**: Current database size breakdown
4. **Storage History**: Chart showing storage trends over time
5. **Job History**: Recent aggregation and cleanup job logs
6. **Manual Operations**: Trigger cleanup or aggregation manually

### Snapshot Configuration

| Parameter | Description |
|-----------|-------------|
| Snapshot Interval | How often storage snapshots are captured (5-1440 minutes) |
| Enabled | Snapshot collection active |

---

## DNS Settings

**Route**: `/settings/dns`

Global DNS resolver configuration.

| Parameter | Description |
|-----------|-------------|
| Upstream Servers | List of external DNS resolvers |
| Local Domains | Internal domain suffixes (e.g., `privycs.internal`) |
| Cache TTL | DNS cache duration in seconds |
| Allow Parallel Queries | Query all upstreams simultaneously |
| DNSSEC Enabled | Enable DNSSEC validation |

---

## Threat Intelligence

**Route**: `/settings/threat-intel`

External threat feed configuration for CrowdSec enrichment.

| Parameter | Description |
|-----------|-------------|
| Feed URL | Threat intelligence feed endpoint |
| API Key | Authentication key |
| Update Interval | Feed refresh frequency |
| Enabled | Feed active toggle |

---

## Database Maintenance

**Route**: `/settings/maintenance`

Tools for database health management.

| Operation | Description |
|-----------|-------------|
| VACUUM | Reclaim storage from deleted rows |
| ANALYZE | Update query planner statistics |
| REINDEX | Rebuild database indexes |
| Table Sizes | View per-table storage |
| Bloat Analysis | Detect table/index bloat |

---

## System Updates

**Route**: `/settings/updates`

Manage system package updates and agent binary distribution.

| Feature | Description |
|---------|-------------|
| Package Updates | Check for OS package updates |
| Agent Binary | Upload new agent binary versions |
| Bulk Update | Push binary to all outdated agents |
| Update History | Track update deployments |

---

## NAT Traversal

**Route**: `/settings/nat-traversal`

Global NAT traversal configuration.

| Parameter | Description |
|-----------|-------------|
| TCP Tunnel Enabled | Enable TCP tunneling for WireGuard |
| Default Port | Default TCP tunnel port |
| Auto-Detect NAT | Automatic NAT type detection |

---

## Web Access Settings

**Route**: `/settings/web-access`

See [Web Access](web-access.md) for full documentation.

---

## Compliance Reporting

**Route**: `/settings/compliance`

Configure compliance-related intervals.

### Device Posture Interval

| Parameter | Description |
|-----------|-------------|
| Check Interval | How often agents report posture (minutes) |
| Presets | 1m, 5m, 15m, 30m, 60m quick selectors |
| Custom | Manual minute input with stepper |

### Traffic Flow Interval

| Parameter | Description |
|-----------|-------------|
| Collection Interval | How often agents report flows (seconds) |
| Presets | 30s, 60s, 120s, 300s quick selectors |

---

## Per-Agent Configuration

**Route**: `/sites/{agent-id}/config/*`

Each agent has 14 configuration sub-tabs:

### Endpoints Configuration
| Parameter | Description |
|-----------|-------------|
| Public IPv4 | Agent's public IPv4 address |
| Public IPv6 | Agent's public IPv6 address |
| FQDN | Fully qualified domain name |
| Endpoint Preference | IP or FQDN for client configs |

### System Configuration
| Parameter | Description |
|-----------|-------------|
| Hostname | Agent display name |
| Location | Geographic location |
| Timezone | Agent timezone |

### VPN Software Configuration
| Parameter | Description |
|-----------|-------------|
| WireGuard | Installation status and version |
| OpenVPN | Installation status and version |
| strongSwan | Installation status and version |

### Monitoring Intervals
| Parameter | Description |
|-----------|-------------|
| System Metrics | Collection frequency |
| VPN Metrics | Collection frequency |
| Security Metrics | Collection frequency |
| Latency Check | Ping frequency |

### Security Configuration
| Section | Content |
|---------|---------|
| CrowdSec | Status, deploy button, config, alerts |
| Suricata | Status, deploy button, rules, HOME_NET |

### DNS Configuration
| Parameter | Description |
|-----------|-------------|
| CoreDNS Status | Running/stopped |
| Zone Files | Configured DNS zones |
| Upstream Servers | DNS forwarders |
| DoT Configuration | TLS settings for port 853 |

### Overlay Configuration
| Parameter | Description |
|-----------|-------------|
| Active Namespaces | Running overlay namespaces |
| Provider Configs | Imported VPN provider connections |
| Exit Status | Per-exit health metrics |

### Drift Detection
| Feature | Description |
|---------|-------------|
| Drift Status | Current vs expected config comparison |
| Drift History | Timeline of detected drifts |
| Auto-Remediation | Option to auto-fix drifts |
