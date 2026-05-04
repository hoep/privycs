# Monitoring & Analytics

[Back to Index](README.md) | [Security Center](security-center.md) | [Settings](settings.md)

---

## Dashboard

Navigate to **Dashboard** in the sidebar for the operational overview.

### Reading the Dashboard

| Card | Healthy State | Warning Signs |
|------|---------------|---------------|
| **Sites Health** | All green, 0 degraded | Degraded count > 0 means check that site's CPU/memory/latency |
| **VPN Status** | All expected interfaces running | Missing interfaces means a service may have crashed |
| **System Health** | All indicators green | Yellow = approaching limits, Red = immediate attention needed |
| **Traffic** | Consistent with your usage patterns | Sudden drops may indicate outages |

### Key Metrics

Below the cards:
- **Avg Latency**: Target < 50ms for LAN sites, < 200ms for remote
- **Avg CPU**: Target < 80%. Sustained > 80% needs capacity planning
- **Avg Memory**: Target < 85%. Approaching limits risks OOM kills

### Agent Updates

If any agents are running outdated binary versions, a banner shows with a **Bulk Update** button to push the latest version to all outdated agents.

---

## Per-Site Monitoring

Click any site in the **Sites** list to see its detail page, then navigate to the **Monitoring** tab.

### Available Metrics

| Metric | What it shows | Collection Interval |
|--------|---------------|-------------------|
| **CPU Usage** | Processor utilization over time | 30 seconds |
| **Memory Usage** | RAM utilization (same calculation as htop/free) | 30 seconds |
| **Disk Usage** | Root filesystem usage | 30 seconds |
| **Network Bandwidth** | Per-interface bytes in/out | 30 seconds |
| **VPN Connections** | Active peers/clients over time | 60 seconds |
| **Latency** | Ping RTT to gateway | 30 seconds |

### Adjusting Collection Intervals

Navigate to **Sites** > your site > **Monitoring Intervals** tab:

| Metric Type | Default | Adjustable Range |
|-------------|---------|-----------------|
| System metrics | 30s | 10s - 5min |
| VPN metrics | 60s | 15s - 5min |
| Security metrics | 10s | 5s - 60s |
| Latency | 30s | 10s - 5min |

Lower intervals provide more detail but increase database storage. See Data Retention below.

---

## Analytics

Navigate to **Analytics** in the sidebar. Five tabs provide deep analysis:

### Security Analytics

- Threat trends over time
- Top attack scenarios
- Attack source distribution
- Decision type breakdown (ban, captcha, throttle)

**Use case**: Identify if attacks are increasing, which scenarios trigger most, and which IPs are repeat offenders.

### Network Analytics

- Bandwidth by interface
- Packet rates and error rates
- Traffic patterns over time

**Use case**: Capacity planning. Identify bandwidth bottlenecks or unusual traffic patterns.

### VPN Analytics

- Connection counts over time per protocol
- Protocol distribution
- Per-protocol bandwidth
- Client connection duration

**Use case**: Understand usage patterns. Which protocols are most used? When are peak connection times?

### Peers Analytics

- Peer uptime heatmaps (calendar view of when peers are connected)
- Handshake distribution charts
- Per-peer bandwidth trends
- Connection stability metrics

**Use case**: Identify unstable peers or users who frequently disconnect.

### Fragmentation Analytics

- IP fragmentation events per interface
- MTU analysis
- Fragment creation/reassembly failure rates
- Per-interface TX errors and drops

**Use case**: Diagnose connectivity issues caused by MTU mismatches. If fragmentation is high, lower the MTU on the affected interface.

### Analytics Filters

Each analytics tab carries its own filter bar. The available
dimensions differ per tab because the underlying timeseries
tables are keyed differently:

| Tab | Filters |
|---|---|
| **Security Analytics** | Agent dropdown, time range, scenario filter |
| **Network Analytics** | Agent dropdown, interface dropdown, time range |
| **VPN Analytics** | Protocol filter (WireGuard / OpenVPN / IPSec / All), agent dropdown, time range |
| **Peers Analytics** | Agent → Interface → Peer cascading dropdowns plus a free-text peer search. Selecting an agent narrows the interface list; selecting an interface narrows the peer list. Text search filters the resulting peer set by name. |
| **Fragmentation Analytics** | Agent dropdown, interface dropdown, time range |

The cascading filters in Peers Analytics are reactive: if you
change the agent after selecting an interface, the interface
selection clears so it can't point at an interface that doesn't
exist on the new agent. This is intentional — orphan filter state
caused stale-data bugs in earlier versions.

### Adaptive Tier Selection for Analytics Queries

Analytics endpoints use **adaptive table selection** to keep
short-range queries fast and long-range queries cheap. The
gateway picks the right aggregation tier automatically:

| Time range | Tier the gateway reads from |
|---|---|
| Up to ~2 hours | Raw (per-collection-interval data points, full detail) |
| ~2 hours to ~7 days | 1-minute buckets |
| ~7 to ~30 days | 5-minute buckets |
| > 30 days | Hourly buckets |

The exact thresholds depend on the per-table retention you've
configured — adaptive selection always picks the most-detailed
tier still available for the requested range.

**Forcing a specific tier**: most analytics endpoints accept an
`?adaptive=false` query parameter that disables tier selection
and forces a raw-table read. Use this only for short ranges or
debugging — running a 30-day raw query will be slow and may time
out.

**UI signal**: the analytics views render an **AdaptiveTableBadge**
component in the chart header that shows which tier was actually
used (e.g. "143 datapoints from 5min bucket"). If a chart looks
unexpectedly coarse, the badge confirms that tier selection
chose an aggregated source.

**Posture history**: posture compliance data follows the same
tiering. Long-term posture trend queries fall through to
`posture_report_history` which retains 90 days of compliance
state per agent.

---

## Alerts

Navigate to **Alerts** in the sidebar for real-time security alerts.

### Alert Severity

| Severity | Color | What it means | Action |
|----------|-------|---------------|--------|
| **Critical** | Red | Active exploitation or major security event | Investigate immediately |
| **High** | Orange | Significant threat detected | Investigate within 1 hour |
| **Medium** | Blue | Potentially malicious activity | Review during normal operations |
| **Low** | Gray | Informational, minor anomaly | Log review, no immediate action needed |

### Filtering Alerts

- **Severity buttons**: Toggle which severity levels are shown (default: Critical + High)
- **Time Range**: 1H, 1D, 1W, 1M, 1Y
- **Refresh**: Reload alert data

### Alert Table

Each alert shows:
- **Agent + IP**: Which site detected it, with source IP and country flag
- **Scenario + Category**: What was detected and threat classification
- **Events**: How many events triggered the alert
- **Time**: How long ago the alert occurred
- **Status**: "Active" (real) or "Sim" (simulated/test)

Click any alert for detailed information including full raw JSON data.

---

## Data Retention

Privycs uses a **4-tier aggregation pipeline** to balance storage efficiency with historical analysis.

### How It Works

```mermaid
aggregation-pipeline
```

### Default Retention (Balanced Preset)

| Tier | Retention | What you can see |
|------|-----------|-----------------|
| **Raw** | 6 hours | Individual data points at collection frequency |
| **1-Minute** | 7 days | Per-minute trends |
| **5-Minute** | 30 days | 5-minute averages and totals |
| **Hourly** | 365 days | Hourly trends for long-term analysis |

### Available Presets

| Preset | Raw | 1min | 5min | Hourly | Use Case |
|--------|-----|------|------|--------|----------|
| **Minimal Storage** | 2h | 2d | 7d | 90d | Small deployments, limited disk |
| **Balanced** (default) | 6h | 7d | 30d | 365d | Most deployments |
| **Compliance 365** | 24h | 14d | 60d | 365d | Regulatory requirements |
| **Extended 730** | 48h | 30d | 90d | 730d | Maximum historical data |

### Changing Retention Settings

1. Go to **Settings** > **Data Retention**
2. Click **Change Policy**
3. Select a preset or configure custom values
4. Click **Apply**

### Per-Table Overrides

Override retention for specific metric types if needed. For example, keep security metrics longer than VPN metrics.

### Storage Monitoring

The Data Retention page shows:
- **Current Size**: Total database storage
- **Per-table breakdown**: Which metric tables use the most space
- **Storage History Chart**: Size trend over time
- **Job History**: Recent aggregation and cleanup job results

### Manual Operations

| Action | What it does | When to use |
|--------|-------------|-------------|
| **Trigger Aggregation** | Run aggregation job immediately | After changing retention settings |
| **Trigger Cleanup** | Run cleanup job immediately | Free space immediately |

### Storage Efficiency

With the Balanced preset, typical storage reduction is **~98%**:
- 16 GB of raw data compresses to ~280 MB of aggregated data
- 1 year projected: ~130 GB raw → ~2.5 GB retained

---

## Prometheus Integration

Privycs exposes a Prometheus-compatible `/metrics` endpoint for integration with external monitoring tools (Grafana, Prometheus, etc.).

**Endpoint**: `https://<gateway>/metrics`

No authentication required for the metrics endpoint.

**Available Metric Categories:**
- `privycs_agent_*` -- Per-agent health
- `privycs_vpn_*` -- VPN connections
- `privycs_security_*` -- Security events
- `privycs_system_*` -- System resources

---

## Notification System

### Configuring Alerts

Set thresholds in **Settings** that trigger notifications:

| Threshold | What it monitors |
|-----------|-----------------|
| **CPU** | Alert when CPU usage exceeds % |
| **Memory** | Alert when memory usage exceeds % |
| **Disk** | Alert when disk usage exceeds % |
| **Latency** | Alert when gateway latency exceeds ms |

### How Effective Thresholds Are Resolved

The gateway has **default thresholds compiled into the binary**
that ship with sensible values out of the box. Once you change
any threshold in Settings, those overrides land in the
`notification_thresholds` table in the database, and the
gateway's `getEffectiveConfig()` resolver reads them on every
evaluation. The effective threshold for any given check is:

1. **DB row, if present.** A row in `notification_thresholds`
   keyed to the admin user wins over everything else.
2. **Compiled default, otherwise.** No DB row means the gateway
   falls back to the value that ships in the binary.

This split exists so a fresh deployment is immediately useful
without configuration, but operators can tune thresholds
independently of releases. Two consequences worth knowing:

- After upgrading the gateway binary, your customised thresholds
  do **not** revert to the new compiled defaults — your DB rows
  still win. Resetting requires explicit deletion of the rows
  via Settings.
- When debugging "why didn't this alert fire", check the DB
  override first. The compiled defaults are documented in code
  but the DB row is the actual source of truth at evaluation
  time.

### Notification Channels

| Channel | Configuration Required |
|---------|-----------------------|
| **Pushover** | API token, user key |
| **Email** | SMTP server (see Settings > Email) |

### Flap Suppression

Health-state changes can be noisy: a peer at the edge of a
threshold crossing it back and forth would otherwise produce a
storm of `connect` / `disconnect` notifications that drown out
real signal. The gateway's `FlappingDetector` suppresses these.

**How it works**:

- Connect / disconnect events are keyed per entity
  (`agent_status:<id>`, `peer:<public_key>`, etc.).
- The detector tracks recent state changes per key and applies a
  cooldown window. Events arriving during a cooldown are recorded
  but produce no notification.
- For poll-based detection (e.g. IPSec SA monitor), a state
  change is only believed after **three consecutive** observations
  agree, so a single missed poll doesn't tip the state machine.
- Cooldowns are read alongside thresholds via the same
  `getEffectiveConfig()` path, so they participate in the same
  DB-override resolution described above.

Flap-suppression decisions are logged with the suppressed event
type and the cooldown remaining. If a notification you expected
didn't arrive, grep the gateway log for the entity key — the
log line will say whether suppression kicked in.

---

## Audit Log

A separate observation surface for security-relevant events
(login / logout / failed-login, MFA actions, configuration
changes). See the [Audit Log guide](audit-log.md) for filtering,
export, and retention details.

The audit log is the right place to look when "did anyone change
this setting" is the question; the alert / monitoring views
above are the right place to look when "is the system healthy"
is the question.

---

## Active Shields & Domain Routing Test View

Two operational views live outside this page but pair with it:

- **Active Shields** ([Privacy Overlay
  guide](overlay-privacy.md)) — real-time map of overlay-client
  connections to exit points. Useful when monitoring alerts
  point at a shield-routing issue.
- **Domain Routing Test** ([Connectivity & Routing
  guide](connectivity.md#testing-domain-routing)) — resolves
  configured domain patterns against the routing rules and
  streams pass / fail per pattern. Useful when alerts about
  reachability point at a possible DNS resolution drift.

---

## Maintenance

Navigate to **Maintenance** in the sidebar.

### Aggregation Tab

- View aggregation job status and history
- Trigger manual aggregation
- Monitor job success/failure rates

### Database Tab

- View per-table storage sizes
- Run VACUUM (reclaim space from deleted rows)
- Run ANALYZE (update query planner statistics)
- Run REINDEX (rebuild indexes)
- Check for table/index bloat

### Backup Tab

Agent configuration backup and restore:
- Trigger backup on any agent
- List available backups
- Restore from backup
- Download backup archives
