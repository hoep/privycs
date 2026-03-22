# Metrics That Scale: 4-Tier Aggregation, Automatic Retention, and Prometheus -- Built In

You deploy a VPN platform. It works. Users connect, traffic flows, latency is low. Life is good.

Then six months pass. Your database has 400 million rows of per-second metrics. Queries that took 50ms now take 12 seconds. Your dashboards time out. Your disk is 80% full. And someone asks for a latency trend from three months ago.

This is the monitoring cliff. Every platform hits it eventually. Most leave it as your problem.

Privycs solves it at the architecture level.

---

## The Problem With Raw Metrics

Real-time monitoring is easy. Store the latest data point, display it, done. The hard part is what happens to that data over time.

A single Privycs agent with 100 WireGuard interfaces generates roughly:

- **System metrics** every 10 seconds: CPU, memory, disk, load, network I/O
- **VPN metrics** every 30 seconds: per-interface bandwidth, latency, peer status, handshake times
- **Peer traffic** every 60 seconds: per-peer RX/TX bytes, connection state
- **Security events** continuously: CrowdSec decisions, Suricata alerts, firewall actions

That is thousands of data points per minute, per agent. Multiply by 50 agents across your organization, and you are looking at millions of rows per day.

Keeping all of that at full resolution forever is not just expensive -- it is pointless. Nobody needs per-second CPU readings from three months ago. But they absolutely need hourly averages for capacity planning.

---

## The 4-Tier Aggregation Pipeline

Privycs uses a time-based aggregation pipeline that automatically compresses metrics as they age. Think of it as a pyramid: high resolution at the top (recent), progressively summarized toward the bottom (historical).

### Tier 1: Raw Timeseries (6 hours)

Every metric arrives as a raw data point with full precision. Per-second granularity. This is what powers your real-time dashboards -- the live bandwidth charts, the CPU graphs, the peer connection status.

After 6 hours, these raw rows are no longer needed at full resolution. The aggregation worker rolls them up.

### Tier 2: 1-Minute Aggregates (7 days)

The first compression step. Raw data points within each minute are averaged (for gauges like CPU) or summed (for counters like bytes transferred). One row per minute instead of 60.

This tier powers your "last 24 hours" views. Still detailed enough to spot a 5-minute outage or a traffic spike, but 60x smaller than raw.

### Tier 3: 5-Minute Aggregates (30 days)

The second compression. Five 1-minute rows become one. This is where your weekly and monthly dashboards pull from. You can still see that Tuesday afternoon had higher latency than usual, but you are not storing 1,440 rows per day per metric anymore -- just 288.

### Tier 4: Hourly Aggregates (365 days)

The long-term archive. 24 rows per day per metric. Perfect for capacity planning, trend analysis, and compliance reporting. "Show me bandwidth growth over the last year" is a query against 8,760 rows, not 31 million.

Beyond hourly, a daily tier captures one data point per day for multi-year retention when compliance requires it.

---

## How It Works Under the Hood

The aggregation pipeline runs as a background worker inside the gateway process. No external job scheduler, no cron, no separate service to manage.

### Time-Aligned Tickers

Each tier runs on its own interval:

| Tier | Runs Every | Configurable |
|------|-----------|-------------|
| Raw to 1-minute | 2 minutes | Yes |
| 1-minute to 5-minute | 5 minutes | Yes |
| 5-minute to hourly | 60 minutes | Yes |
| Hourly to daily | Once at midnight | Fixed |

All intervals are configurable through the Data Retention settings in the UI. Change the 1-minute aggregation from every 2 minutes to every 5 minutes, and the worker picks up the change within 30 seconds -- no restart required.

### Catch-Up on Startup

If the gateway was down for maintenance, the aggregation worker runs a catch-up cycle on startup. It processes all tiers sequentially to fill any gaps. No data is lost between restarts.

### PostgreSQL Stored Functions

The actual aggregation logic lives in PostgreSQL stored functions, not in Go code. Each metric family has its own set of functions:

- WireGuard interface metrics
- OpenVPN traffic and interface metrics
- IPSec tunnel metrics
- Network I/O metrics
- System resource metrics
- Peer traffic metrics
- CrowdSec and Suricata security metrics
- Site gateway latency measurements
- Connected client counts
- Fragmentation metrics
- Traffic flow data

Over 50 stored functions handle the aggregation and cleanup across all metric families. They run inside the database engine, close to the data, avoiding the overhead of pulling millions of rows over the wire just to compute averages.

---

## Retention Policies: Presets and Per-Table Overrides

Not every organization has the same storage budget or compliance requirements. Privycs ships with four retention presets:

### Minimal Storage

For resource-constrained deployments. Keep raw data for 6 hours, 1-minute aggregates for 3 days, 5-minute for 7 days. No hourly tier. Aggressive cleanup, minimal disk footprint.

### Balanced (Default)

The sweet spot for most deployments. 6 hours raw, 7 days of 1-minute, 30 days of 5-minute aggregates. Enough history for meaningful trend analysis without filling your disk.

### Compliance (365 days)

For organizations that need a full year of metrics history. Extends raw retention to 24 hours and enables the hourly tier with 365-day retention. Audit-ready.

### Extended (730 days)

Two years of hourly data. 14 days of 1-minute, 90 days of 5-minute. For regulated industries where multi-year data retention is not optional.

### Per-Table Overrides

Beyond presets, you can set retention policies per metric table. Maybe you want 90 days of security event data but only 7 days of peer traffic. Privycs supports this through the Data Retention UI -- per-table, per-tier retention with named policies.

Some tables have fixed extended retention regardless of preset:

- **Audit logs**: 730 days (2 years) -- because compliance
- **Security events**: 90 days -- because incident investigation
- **VPN metrics**: 30 days -- because capacity planning

---

## The Cleanup Worker

Aggregation is half the story. The other half is deleting the data you no longer need.

The cleanup worker runs alongside the aggregation worker. It reads the active retention configuration, calculates cutoff timestamps, and deletes expired rows across all metric tables.

Key design decisions:

- **Dynamic configuration**: Cleanup functions query the active retention preset at execution time. Change the preset, and the next cleanup run uses the new values. No hardcoded retention periods anywhere.
- **Configurable interval**: Cleanup runs every 6 hours by default (configurable from 1 to 168 hours). More frequent cleanup means smaller delete batches and less I/O impact.
- **Full audit trail**: Every cleanup and aggregation run is logged to a job history table. You can see exactly when each job ran, how many rows it processed, and whether it succeeded.
- **Dry-run mode**: Test your retention changes before they delete anything.
- **Storage snapshots**: Daily snapshots track database size per tier, so you can see the impact of your retention policies over time.

---

## Prometheus: Your Metrics, Your Grafana

Privycs exposes a standard Prometheus metrics endpoint at `/metrics`. No authentication required (following Prometheus convention), no special configuration needed. Point your Prometheus instance at it and start scraping.

### What Gets Exposed

Every metric that matters for infrastructure monitoring:

**Platform Health:**

- `privycs_gateway_up` -- is the gateway running
- `privycs_gateway_uptime_seconds` -- how long has it been running
- `privycs_agents_connected` -- how many agents are online right now
- `privycs_agents_total` -- total registered agents
- `privycs_websocket_agent_connections` -- active WebSocket connections

**VPN Status:**

- `privycs_vpn_interfaces_total{protocol="wireguard"}` -- interface count per protocol
- `privycs_vpn_peers_connected{protocol="wireguard"}` -- connected peers per protocol
- `privycs_vpn_peers_total{protocol="openvpn"}` -- total configured peers
- `privycs_vpn_bandwidth_mbps` -- aggregate VPN bandwidth
- `privycs_vpn_traffic_bytes_total` -- cumulative traffic counter
- `privycs_vpn_latency_avg_ms` -- average latency across all tunnels

**Per-Exit Metrics:**

- `privycs_exit_healthy{name="mullvad-de",country="DE",protocol="wireguard"}` -- individual exit health
- `privycs_exit_latency_ms{name="mullvad-de",country="DE",protocol="wireguard"}` -- per-exit latency

**System Resources (per agent):**

- `privycs_system_cpu_usage_percent{agent_id="site-hq"}`
- `privycs_system_memory_usage_percent{agent_id="site-hq"}`
- `privycs_system_disk_usage_gb{agent_id="site-hq"}`
- `privycs_system_load_avg_1m{agent_id="site-hq"}`
- `privycs_system_network_rx_bytes_total{agent_id="site-hq"}`
- `privycs_system_network_tx_bytes_total{agent_id="site-hq"}`

All metrics use the `privycs_` prefix. Labels follow Prometheus naming conventions. Counters are counters, gauges are gauges -- your Grafana dashboards will work exactly as expected.

### Grafana Integration

Because Privycs speaks native Prometheus, integrating with Grafana is straightforward:

1. Add your Privycs gateway as a Prometheus data source
2. Import or build dashboards using the `privycs_*` metrics
3. Set up alerts on the metrics that matter: agent disconnections, bandwidth thresholds, disk usage

No custom exporters. No sidecar containers. No metric transformation pipelines. The gateway is the exporter.

### Why Not Just Use the Built-In Dashboard?

You should use both. The Privycs web interface gives you VPN-specific dashboards with context -- peer names, interface details, overlay routing status. Prometheus and Grafana give you infrastructure-wide correlation.

When your VPN latency spikes, you want to see if it correlates with CPU load on the host, or with network congestion on the upstream link, or with a noisy neighbor on the hypervisor. That cross-system correlation is what Prometheus and Grafana do best.

Privycs does not try to replace your observability stack. It plugs into it.

---

## Practical Example: What This Looks Like

Here is a real scenario. You have 5 sites, each running a Privycs agent with 20-100 WireGuard interfaces.

**Day 1:** Everything is fresh. Your database is 50 MB. Dashboards load instantly.

**Week 1:** Raw timeseries tables have grown to 2 GB. But the aggregation worker has been running every 2 minutes, creating compact 1-minute summaries. The cleanup worker deletes raw data older than 6 hours every 6 hours.

Effective database size: ~500 MB.

**Month 1:** 1-minute tables have grown, but 5-minute aggregation keeps them in check. Rows older than 7 days in the 1-minute tier are cleaned up.

Effective database size: ~800 MB.

**Month 6:** Hourly aggregates cover the full history. Daily views show bandwidth trends, latency patterns, and capacity utilization. The database is still under 2 GB.

Without the pipeline? That same deployment would be sitting on 50+ GB of raw data, with queries that take minutes instead of milliseconds.

---

## Configuration: Zero to Monitored

### Enable Aggregation

Data retention is configured under **Settings > Data Retention** in the Privycs dashboard. Select a preset that matches your needs, toggle aggregation on, and the workers start immediately.

### Connect Prometheus

Add a single scrape target to your `prometheus.yml`:

```yaml
scrape_configs:
  - job_name: 'privycs'
    scrape_interval: 30s
    static_configs:
      - targets: ['your-gateway:443']
    scheme: https
```

That is it. Metrics start flowing within 30 seconds.

### Monitor the Pipeline

The Data Retention page shows you:

- Current storage usage per tier
- Job execution history (last runs, success/failure, rows processed)
- Active retention policies per table
- Storage trend over time

You are not just trusting the pipeline to work. You can see it working.

---

## The Bottom Line

Metrics without retention management is a ticking time bomb. Retention without aggregation means losing the historical data you actually need. And metrics locked inside a proprietary dashboard are metrics you cannot correlate with the rest of your infrastructure.

Privycs gives you all three:

- **Aggregation** that compresses data intelligently as it ages
- **Retention** that is configurable, auditable, and compliance-ready
- **Prometheus** that makes your VPN metrics a first-class citizen in your observability stack

Your monitoring should scale with your network, not against it.
