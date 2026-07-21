# Grafana dashboards

Versioned Grafana dashboards for Privycs. Keeping them here (rather than only
clicking them together in a Grafana instance) means a dashboard can be reviewed,
diffed and restored like any other config.

## Data source

Metrics come from the gateway's own `/metrics` endpoint (hand-instrumented,
Prometheus exposition format — no `client_golang` dependency) and are scraped by
Prometheus running on the gateway host.

    Prometheus:  http://10.100.10.150:9090      (internal interface only)
    Scrape job:  privycs-gateway -> localhost:8090/metrics, every 15s

**Prometheus is deliberately bound to the internal interface.** It previously
listened on `*:9090` and was reachable from the public internet without
authentication, which exposed the full metric set plus its history (fleet size,
user/peer counts, exit health and latencies, system load). It is now pinned to
`10.100.10.150:9090` via `--web.listen-address` in `/etc/default/prometheus`; the
self-scrape target in `/etc/prometheus/prometheus.yml` was moved with it. Keep it
that way — a Grafana host reaches it over the internal network, the internet does
not.

## Setting up Grafana on another host

1. Install Grafana on a host that can reach `10.100.10.150:9090`.
2. Add a Prometheus data source pointing at `http://10.100.10.150:9090`.
3. Import `privycs-overview.json` (Dashboards -> New -> Import -> Upload JSON) and
   pick that data source when prompted.

The dashboard references its data source through a `datasource` template variable,
so it carries no hard-coded UID and imports cleanly into any Grafana.

## privycs-overview.json

19 panels in five rows, all queries verified against live data:

- **Overview** — gateway up/uptime, agents connected vs. total, users online,
  peers connected, exits healthy, exit-health ratio gauge.
- **VPN** — connected peers by protocol (stacked), bandwidth and average latency.
- **Exits** — the richest data: `privycs_exit_healthy` and
  `privycs_exit_latency_ms` carry `name`, `country` and `protocol` labels for
  ~280 exits. Panels: a table of currently unhealthy exits, the 20 slowest exits
  (colour-graded), and average latency per country.
- **System (per agent)** — CPU, memory, load, disk and network throughput,
  broken out by `agent_id`.
- **Gateway internals** — agent vs. browser WebSocket connections, VPN traffic
  rate.

Two template variables (`protocol`, `country`) filter the VPN and exit panels.

## Notes

- Counter metrics (`*_bytes_total`) are graphed with `rate(...[5m])`, not raw.
- `privycs_vpn_exits_healthy` / `_total` are per-protocol series, so the overview
  panels aggregate them with `sum()` to show one fleet-wide number.
- There are currently **no Prometheus alert rules** (`/api/v1/rules` is empty).
  Metrics are collected and now visualised, but nothing alerts on them; operator
  alerting still runs through the application's own notification channels, which
  by definition cannot fire when the gateway itself is down.
