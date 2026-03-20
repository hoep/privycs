# Security Features

[Back to Index](README.md) | [Overview](overview.md) | [Frontend Pages](frontend-pages.md) | [API Reference](api-reference.md)

---

## Security Center

**Route**: `/security/:tab(metrics|bans|intrusion|analytics|audit|geo)`

The Security Center is the unified security monitoring hub. It aggregates threat data from CrowdSec and Suricata across all sites, with a global **agent filter dropdown** that applies to all six tabs simultaneously.

### Global Agent Filter
A dropdown at the top of the Security Center allows selecting a specific agent or viewing all agents. When an agent is selected:
- Stat cards update to show only that agent's data
- Tables filter to that agent's entries
- Charts and geographic views reflect the filtered data
- The filter persists across tab switches

### Tabs

#### Metrics Tab
- **Stat Cards**: Active Bans (severity-colored), Total Decisions, Avg Duration, Agents Reporting
- **Decision History Chart**: Time-series visualization of active bans, new bans, expired bans
- **Threat Domain Breakdown**: Reconnaissance, Unauthorized Access, Execution & Exploitation, Command & Control, Exfiltration & Impact, Policy & Reputation
- **Time Range**: 1H, 1D, 1W, 1M, 1Y pill buttons

#### Bans Tab
- **Active Ban List**: IP, scenario, origin, duration, threat domain, agent
- **Ban Management**: View details, whitelist IPs
- **Blocklist/Banlist Cards**: Separate cards for CrowdSec community blocklists and local banlists

#### Intrusion Tab
- **Suricata Alert Table**: Timestamp, severity, signature, source/destination IP:port, protocol, agent
- **Alert Detail Modal**: Full alert details with raw JSON, related context
- **Severity Filtering**: Critical, High, Medium, Low with color-coded badges
- **Alert Statistics**: Counts per severity level

#### Analytics Tab
- **Trend Charts**: Ban trends over time, alert patterns
- **Top Attackers**: Most-banned source IPs
- **Top Scenarios**: Most-triggered detection scenarios
- **Category Breakdown**: Alert distribution by threat category

#### Audit Tab
- **System Activity Events**: Service starts/stops, config changes, authentication events
- **Agent Activity Log**: Per-agent audit trail

#### Geo Tab
- **Geographic Map**: Global threat origin visualization
- **Country Statistics**: Attack counts by country
- **Agent-filtered**: Geo data updates based on selected agent

---

## CrowdSec Integration

CrowdSec is a behavioral threat detection engine with community-contributed blocklists.

### Deployment

**Route**: `/sites/{agent-id}/config/security` (CrowdSec section)

**CrowdSec Deployment Modal** provides a guided installation:

**Phase 1 - Configuration:**
- LAPI URL (default: `http://127.0.0.1:8080`)
- Machine ID (optional, auto-generated)

**Phase 2 - Progress Streaming (7 steps):**
1. Preparing installation
2. Adding CrowdSec repository
3. Installing CrowdSec package
4. Configuring CrowdSec
5. Updating hub and installing collections
6. Installing essential collections (crowdsecurity/linux, crowdsecurity/sshd, crowdsecurity/nginx, crowdsecurity/base-http-scenarios)
7. Verifying installation

Progress is streamed via WebSocket (`crowdsec_install_progress` messages).

### Configuration Parameters

| Parameter | Description |
|-----------|-------------|
| Service Status | Running/Stopped/Error with control buttons (Start/Stop/Restart) |
| LAPI URL | Local API endpoint |
| Active Scenarios | Enabled detection scenarios |
| Whitelist | IPs excluded from detection |
| Console URL | Link to CrowdSec console |

### API Endpoints

| Method | Endpoint | Purpose |
|--------|----------|---------|
| GET | `/api/v1/admin/agent/{id}/crowdsec/status` | CrowdSec service status |
| POST | `/api/v1/admin/agent/{id}/crowdsec/install` | Deploy CrowdSec |
| POST | `/api/v1/admin/agent/{id}/crowdsec/start` | Start service |
| POST | `/api/v1/admin/agent/{id}/crowdsec/stop` | Stop service |
| POST | `/api/v1/admin/agent/{id}/crowdsec/restart` | Restart service |
| GET | `/api/v1/admin/agent/{id}/crowdsec/alerts` | Get alerts |
| GET | `/api/v1/admin/agent/{id}/crowdsec/decisions` | Get active decisions |
| GET | `/api/v1/admin/agent/{id}/crowdsec/statistics` | Get statistics |
| POST | `/api/v1/admin/agent/{id}/crowdsec/whitelist` | Update whitelist |
| GET | `/api/v1/admin/crowdsec/decisions/history` | Decision history (all agents) |

### Decision History Query Parameters

| Parameter | Description |
|-----------|-------------|
| from | Start time (ISO 8601) |
| to | End time (ISO 8601) |
| interval | Time bucket (1h, 1d, 1W, 1M, 1Y) |
| origin | Filter by origin (crowdsec, suricata, or all) |
| agent_id | Filter by specific agent |

---

## Suricata IDS/IPS

Suricata is a signature-based Intrusion Detection/Prevention System.

### Deployment

**Route**: `/sites/{agent-id}/config/security` (Suricata section)

**Suricata Deployment** installs via system package manager with `DEBIAN_FRONTEND=noninteractive` to prevent interactive prompts.

**Installation steps:**
1. Update package lists
2. Install Suricata and dependencies
3. Configure interfaces
4. Download and install rulesets
5. Start and enable service

### Configuration Parameters

| Parameter | Description |
|-----------|-------------|
| Service Status | Running/Stopped/Error |
| Mode | IDS (detect-only) or IPS (detect and block) |
| HOME_NET | Protected network ranges |
| Interface | Monitored network interface |
| Ruleset | Active detection rules |
| Ruleset Version | Rules file date + active rule count |
| Update Interval | Automatic ruleset update schedule |

### Ruleset Management

- **View Rules**: Current ruleset info (version, update date, active rule count)
- **Update Rules**: Trigger `suricata-update` to fetch latest rules
- **Reload Rules**: Hot-reload rules without restarting service
- **HOME_NET**: Update the protected network variable

### API Endpoints

| Method | Endpoint | Purpose |
|--------|----------|---------|
| GET | `/api/v1/admin/agent/{id}/suricata/status` | Service status |
| POST | `/api/v1/admin/agent/{id}/suricata/install` | Deploy Suricata |
| POST | `/api/v1/admin/agent/{id}/suricata/start` | Start service |
| POST | `/api/v1/admin/agent/{id}/suricata/stop` | Stop service |
| GET | `/api/v1/admin/suricata/alerts` | Get alerts (all agents) |
| POST | `/api/v1/admin/agent/{id}/suricata/update-rules` | Update rulesets |
| POST | `/api/v1/admin/agent/{id}/suricata/reload-rules` | Reload rules |
| POST | `/api/v1/admin/agent/{id}/suricata/home-net` | Update HOME_NET |

---

## Device Posture Checks

**Route**: `/access-control/device-posture`

Device posture checks verify that connecting devices meet organizational security policies.

### Posture Policies

**Section 1** of the Device Posture tab manages compliance rules.

**Policy Parameters:**
| Parameter | Description |
|-----------|-------------|
| Name | Policy name |
| Description | Policy description |
| Action | Enforcement action: `warn` (notification only), `block` (iptables FORWARD DROP), `quarantine` (restricted traffic) |
| Enabled | Active/inactive toggle (HeadlessUI Switch) |
| Priority | Evaluation order (0-100, with quick presets 0/25/50/75/100 and ChevronUp/Down stepper) |

**Policy Rules (per policy):**
Each policy contains one or more check rules:

| Check Type | What it verifies |
|-----------|-----------------|
| `os_version` | Operating system version |
| `firewall_enabled` | Host firewall is active |
| `disk_encryption` | Full disk encryption enabled |
| `antivirus_active` | Antivirus service running |
| `kernel_version` | Linux kernel version |
| `client_version` | Privycs agent version |
| `crowdsec_enabled` | CrowdSec service installed and running |
| `suricata_enabled` | Suricata service installed and running |
| `wireguard_installed` | WireGuard tools installed |
| `openvpn_installed` | OpenVPN installed |
| `strongswan_installed` | strongSwan installed |
| `auto_updates_enabled` | Automatic updates enabled |

**Rule Operators:**
| Operator | Description |
|----------|-------------|
| `equals` | Exact match |
| `not_equals` | Not equal |
| `gte` | Greater than or equal |
| `lte` | Less than or equal |
| `contains` | Substring match |
| `regex` | Regular expression match |

### Enforcement Actions

- **Warn**: Send notification to admin, log violation. No network impact.
- **Block**: Apply `iptables -A FORWARD -s {agent_ip} -j DROP` with comment tag for identification. Agent's VPN traffic is completely blocked.
- **Quarantine**: Apply restricted iptables rules allowing only essential traffic (DNS, DHCP). Agent can communicate with gateway but not with other network resources.

### Device Compliance

**Section 2** of the Device Posture tab shows compliance status.

- **3 Stat Cards**: Compliant (green), Non-compliant (red), Unknown (gray)
- **Agent Table**: Hostname, compliance status (animated ping dot), last checked, violations count
- **Detail Modal**: Full posture report rendered as sections (OS, Firewall, Encryption, Antivirus) with check/cross marks, uptime formatted as Xd Xh Xm Xs

### Manual Compliance Check

A "Check Now" button triggers immediate posture collection from the agent via `posture_sync` WebSocket message.

### Collection Interval

Configurable under `/settings/compliance`:
- Default: 5 minutes
- Range: 1-60 minutes
- Quick presets: 1m, 5m, 15m, 30m, 60m

### API Endpoints

| Method | Endpoint | Purpose |
|--------|----------|---------|
| GET | `/api/v1/posture/policies` | List policies |
| POST | `/api/v1/posture/policies` | Create policy |
| GET | `/api/v1/posture/policies/{id}` | Get policy |
| PUT | `/api/v1/posture/policies/{id}` | Update policy |
| DELETE | `/api/v1/posture/policies/{id}` | Delete policy |
| GET | `/api/v1/posture/policies/{id}/rules` | List rules |
| POST | `/api/v1/posture/policies/{id}/rules` | Add rule |
| DELETE | `/api/v1/posture/policies/{id}/rules/{rule_id}` | Delete rule |
| GET | `/api/v1/posture/reports` | All agent reports |
| GET | `/api/v1/posture/reports/{agent_id}` | Agent detail |
| GET | `/api/v1/posture/compliance/summary` | Compliance counts |
| POST | `/api/v1/posture/check/{agent_id}` | Trigger manual check |
| PUT | `/api/v1/posture/config/interval` | Set check interval |

---

## Traffic Flow Logging

**Route**: `/access-control/traffic-flows`

Traffic flow logging provides visibility into network connections through VPN tunnels.

### Data Collection

The agent uses `conntrack -L -o extended` (Linux conntrack tool) to capture connection state. Requires `nf_conntrack_acct=1` sysctl setting (enabled automatically by the collector).

**Collected per flow:**
| Field | Description |
|-------|-------------|
| Protocol | TCP, UDP, or ICMP |
| Source IP | Client IP |
| Destination IP | Target IP |
| Destination Port | Target port |
| Interface | Network interface |
| State | Connection state (ESTABLISHED, etc.) |
| Process Name | Associated process (when available) |
| RX Bytes | Bytes received |
| TX Bytes | Bytes transmitted |
| Connection Count | Number of connections for this flow |

IPv4-mapped IPv6 addresses (`::ffff:10.x.x.x`) are normalized to plain IPv4.

### 4-Tier Timeseries Storage

| Tier | Retention | Granularity |
|------|-----------|-------------|
| Raw | 6 hours | Per-connection detail (includes src_ip) |
| 1-minute | 7 days | Aggregated (src_ip removed to reduce cardinality) |
| 5-minute | 30 days | Further aggregated |
| Hourly | 365 days | Long-term trends |

### Frontend Display

**Stat Cards (4):** Total Flows, Unique Destinations, TCP Connections, UDP Connections

**Filters:**
- Agent dropdown (HeadlessUI Listbox)
- Protocol dropdown (All, TCP, UDP, ICMP)
- Time range pills: 1H, 1D, 1W, 1M, 1Y
- Destination search
- Port filter

**Table (9 columns, sortable):**
Time, Agent, Protocol, Source IP, Destination:Port, Process, RX Bytes, TX Bytes, Connections

**Features:**
- Client-side pagination (20 per page)
- Raw Data / Aggregated badge (indicates which DB tier is being queried)
- Column sorting
- Top Destinations horizontal bar chart

### Adaptive Table Selection

The API automatically selects the best data tier:
- <= 2 hours: Raw timeseries (full detail)
- <= 7 days: 5-minute aggregation
- > 7 days: Hourly aggregation

### API Endpoints

| Method | Endpoint | Purpose |
|--------|----------|---------|
| GET | `/api/v1/traffic-flows` | List flows (paginated, filtered) |
| GET | `/api/v1/traffic-flows/top-destinations` | Top 10 by connections |
| GET | `/api/v1/traffic-flows/top-sources` | Top 10 source IPs |
| GET | `/api/v1/traffic-flows/by-agent/{agent_id}` | Per-agent flows |
| GET | `/api/v1/traffic-flows/summary` | Total, unique destinations, protocol breakdown |
| GET | `/api/v1/traffic-flows/protocols` | Protocol distribution |

---

## Kill Switch

The kill switch provides emergency network isolation:

- **Enable**: Blocks all traffic except VPN tunnel traffic via iptables rules
- **Disable**: Removes kill switch rules, restores normal routing
- **Update**: Modify whitelist IPs that bypass the kill switch

**WebSocket Messages:**
- `killswitch.enable` (gateway -> agent): Activate with optional timeout
- `killswitch.disable` (gateway -> agent): Deactivate
- `killswitch.update` (gateway -> agent): Update whitelist

---

## Firewall Management

**Per-agent firewall rule viewing:**

| Method | Endpoint | Purpose |
|--------|----------|---------|
| GET | `/api/v1/admin/agent/{id}/firewall/rules` | Get active iptables rules |
| DELETE | `/api/v1/admin/agent/{id}/firewall/rules/{rule_id}` | Remove specific rule |

Rules are retrieved via `get_active_firewall_rules` WebSocket message and displayed in the site configuration.

---

## DNS Security

### Open Resolver Prevention
dnsmasq exposes port 53 on all interfaces. Since `except-interface=eth0` breaks IPSec xfrm, protection is via iptables INPUT rules:
- ACCEPT from 127.0.0.0/8 (localhost)
- ACCEPT from 10.0.0.0/8 (VPN subnets)
- DROP everything else on port 53

Applied idempotently on every agent startup.

### iOS DNS Encrypted Auto-Upgrade Prevention
iOS queries `_dns.resolver.arpa` (RFC 9462) to discover DoH/DoQ support. dnsmasq blocks this with `local=/_dns.resolver.arpa/` to prevent iOS from bypassing VPN DNS.
