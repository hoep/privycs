# Grafana dashboards

Versioned Grafana dashboards for Privycs. Keeping them here (rather than only
clicking them together in a Grafana instance) means a dashboard can be reviewed,
diffed and restored like any other config.

## Data source

Metrics come from the gateway's own `/metrics` endpoint (hand-instrumented,
Prometheus exposition format — no `client_golang` dependency) and are scraped by
Prometheus running on the gateway host.

    Prometheus:  http://192.0.2.10:9090      (internal interface only)
    Scrape job:  privycs-gateway -> localhost:8090/metrics, every 15s

**Prometheus is deliberately bound to the internal interface.** It previously
listened on `*:9090` and was reachable from the public internet without
authentication, which exposed the full metric set plus its history (fleet size,
user/peer counts, exit health and latencies, system load). It is now pinned to
`192.0.2.10:9090` via `--web.listen-address` in `/etc/default/prometheus`; the
self-scrape target in `/etc/prometheus/prometheus.yml` was moved with it. Keep it
that way — a Grafana host reaches it over the internal network, the internet does
not.

### Who may read `/metrics`

| Request | Answer |
|---|---|
| From the gateway host itself, directly on `http://127.0.0.1:8090/metrics` | 200, no sign-in |
| Through nginx (`https://vpn.example.com/metrics`) or from another address | 401 without, 200 with an API key |

**A Prometheus on another host** reads `/metrics` over HTTPS with an API key:

1. Sign in as an administrator and create an API key with the scope `read`
   (`POST /api/v1/auth/api-keys`, or in the console). Keys of the role `user` get 403.
2. Store the key on the Prometheus host in a file only Prometheus can read:
   `/etc/prometheus/privycs-api-key`, owner `prometheus`, mode `0600`.
3. Add the job to `/etc/prometheus/prometheus.yml`:

```yaml
scrape_configs:
  - job_name: privycs-gateway
    scheme: https
    metrics_path: /metrics
    authorization:
      type: Bearer
      credentials_file: /etc/prometheus/privycs-api-key
    static_configs:
      - targets: ['vpn.example.com']
```

The gateway tells outside requests by the forwarding headers nginx sets. A
self-written nginx configuration therefore needs these lines in its
`location /metrics` block; `install.sh` and `update.sh` add them:

```nginx
proxy_set_header Host $host;
proxy_set_header X-Real-IP $remote_addr;
proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
proxy_set_header X-Forwarded-Proto $scheme;
```

## Setting up Grafana on another host

1. Install Grafana on a host that can reach `192.0.2.10:9090`.
2. Add a Prometheus data source pointing at `http://192.0.2.10:9090`.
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

## Alerting

Alerting runs in Grafana (unified alerting), not in Prometheus/Alertmanager —
Grafana is already the external observer and brings its own delivery channels, so
no extra daemon is needed. Everything is provisioned from files under
`provisioning/`:

    provisioning/datasources/privycs-prometheus.yaml       datasource, pinned uid
    provisioning/alerting/privycs-alerts.yaml              the rules
    provisioning/alerting/privycs-contactpoints.yaml.example   copy + fill in

Copy all three into `/etc/grafana/provisioning/<subdir>/` on the Grafana host and
restart Grafana. The contact-points file is an `.example` because it holds
credentials once completed — fill in the copy, never the tracked file.

**Run Grafana on a different host than the gateway.** These rules exist to cover
what Privycs cannot report about itself; an observer sharing the gateway's fate
covers nothing.

### The rules

| Rule | Fires when | For | Severity |
|---|---|---|---|
| Privycs gateway down | `up{job="privycs-gateway"} < 1`, or the query returns no data | 2m | critical |
| No VPN peers connected | `sum(privycs_vpn_peers_connected) < 1` | 10m | critical |
| Exit health degraded | healthy exits below 90 % | 10m | warning |
| Agents disconnected (backstop) | `privycs_agents_total - privycs_agents_connected > 0` | 15m | warning |
| Disk usage critical | disk above 90 % (one instance per `agent_id`) | 15m | warning |

Two deliberate design points:

- **The down-detection metric is `up{job="privycs-gateway"}`, not
  `privycs_gateway_up`.** The latter is exposed *by* the gateway, so when the
  gateway dies it stops being scraped and goes absent rather than 0. The gateway
  rule additionally sets `noDataState: Alerting`, which is what fires if Prometheus
  or the whole host is gone.
- **These rules do not duplicate the application's own notifications.** Privycs
  already alerts on agent disconnect, low disk and high CPU/memory through its
  configured channels, and does so faster. The agent and disk rules here are slow
  backstops for the case where that path itself is broken; the value of this rule
  set is the first two entries, which the application can never send.

All five expressions were verified against live data when written, and none of
them fired against the then-current healthy state (gateway up, 26 peers, 97.6 %
exits healthy, 0 agents missing, 32 % disk) — thresholds are calibrated to the
real baseline, not guessed.

## Notes

- Counter metrics (`*_bytes_total`) are graphed with `rate(...[5m])`, not raw.
- `privycs_vpn_exits_healthy` / `_total` are per-protocol series, so the overview
  panels and the exit-health rule aggregate them with `sum()` to get one
  fleet-wide number.
- Prometheus also scrapes a `node` job (node_exporter on `:9100`) and itself, so
  host-level metrics are available for future panels and rules.
