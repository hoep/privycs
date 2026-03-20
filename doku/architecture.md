# System Architecture

[Back to Index](README.md) | [Overview](overview.md) | [API Reference](api-reference.md) | [WebSocket Reference](websocket-reference.md)

---

## High-Level Architecture

Privycs follows a **hub-and-spoke (gateway-agent) architecture** where a central gateway manages distributed agents across VPN sites.

```
                        +-----------------+
                        |    Frontend     |
                        |  (Vue 3 SPA)   |
                        +--------+--------+
                                 |
                            HTTPS REST API
                                 |
                        +--------+--------+
                        |    Gateway      |
                        |  (Go binary)    |
                        |                 |
                        | - HTTP Router   |
                        | - WebSocket Hub |
                        | - Auth Service  |
                        | - Metric Writer |
                        | - Cleanup Worker|
                        | - Aggregation   |
                        +--------+--------+
                                 |
                            PostgreSQL
                                 |
              +------------------+------------------+
              |                  |                  |
     TLS WebSocket      TLS WebSocket      TLS WebSocket
              |                  |                  |
      +-------+------+  +-------+------+  +-------+------+
      |   Agent A    |  |   Agent B    |  |   Agent C    |
      | (Site Alpha) |  | (Site Beta)  |  | (Site Gamma) |
      |              |  |              |  |              |
      | - WireGuard  |  | - OpenVPN   |  | - IPSec     |
      | - CrowdSec   |  | - Suricata  |  | - CrowdSec  |
      | - CoreDNS    |  | - CoreDNS   |  | - Suricata  |
      | - Collectors |  | - Collectors|  | - Collectors|
      +--------------+  +--------------+  +--------------+
```

---

## Gateway Components

The gateway is a single Go binary (`cmd/gateway/`) that serves multiple roles:

### HTTP API Server
- **Router**: gorilla/mux with middleware chain (auth, rate limiting, CORS, logging)
- **Authentication**: JWT tokens with refresh, OAuth providers, WebAuthn/Passkey, TOTP MFA
- **Authorization**: Role-based (admin/user) with per-endpoint middleware (`RequireAdmin`, `RequireAuth`)
- **Endpoints**: ~400 REST endpoints across all feature areas (see [API Reference](api-reference.md))

### WebSocket Hub
- **Persistent connections**: Each agent maintains a single TLS WebSocket to the gateway
- **Message routing**: Central `processAgentMessage()` switch statement routes incoming messages to handlers
- **Bidirectional communication**: Gateway pushes config changes, agents report state and metrics
- **67+ message types**: See [WebSocket Reference](websocket-reference.md)
- **Buffer sizes**: 64KB send/receive buffers for large metric payloads
- **Health**: Ping/pong every 20s (agent) / 60s (gateway), 45s read deadline

### Background Workers
- **Cleanup Worker**: Runs retention functions on schedule (hourly/daily/monthly)
- **Aggregation Worker**: Rolls up raw metrics into 1min/5min/hourly tiers
- **Metric Writer**: Batches incoming agent metrics for database insertion
- **Notification Dispatcher**: Evaluates thresholds and sends alerts (Pushover, email)
- **Posture Report Handler**: Evaluates device compliance against policies, triggers enforcement

### Frontend Serving
- Static file serving of the compiled Vue 3 SPA
- SPA fallback routing for client-side navigation

---

## Agent Components

Each agent is a standalone Go binary (`cmd/agent/`) that runs on a VPN site:

### Core Services
- **WebSocket Client**: Persistent connection to gateway with auto-reconnect (exponential backoff)
- **VPN Manager**: Multi-protocol lifecycle management (WireGuard, OpenVPN, IPSec)
- **Security Services**: CrowdSec reporter, Suricata reporter, posture collector, traffic flow collector

### Collectors (13+)
Each collector gathers data on a configurable interval and sends it to the gateway:

| Collector | Interval | Data |
|-----------|----------|------|
| System Metrics | 30s | CPU, memory, disk, load, uptime |
| VPN Metrics | 60s | Interface stats, peer transfers, namespace latencies |
| WireGuard Kernel Monitor | 5s | dmesg-based connection events |
| Security Metrics | 10s | CrowdSec + Suricata unified metrics |
| CrowdSec Reporter | 5min | Alerts, decisions, ban lists |
| Suricata Reporter | real-time | EVE JSON log tailing |
| IPSec SA Monitor | 10s | swanctl SA polling |
| Shield Metrics | 30s | Overlay exit point health |
| Posture Collector | 5min | Device compliance state |
| Traffic Flow Collector | 60s | Conntrack-based flow data |
| Latency Monitor | 30s | ICMP ping to gateway |
| Fragmentation Monitor | included in VPN | IP frag stats, MTU |

See [Agent Architecture](agent-architecture.md) for full details.

### System Integration
Agents interact directly with the host operating system:
- **WireGuard**: `wg`, `wg-quick`, systemd service management
- **OpenVPN**: Process management, config file generation, management interface
- **IPSec**: `swanctl` (strongSwan), VICI socket, certificate deployment
- **Firewall**: `iptables` rule management, NAT, MASQUERADE
- **DNS**: CoreDNS Corefile generation, dnsmasq config files, zone file management
- **Routing**: `ip route`, `ip rule`, policy-based routing tables
- **System**: `sysctl`, `/proc` filesystem reads, `systemctl`

All privileged operations use `execCommand()` which auto-prepends `sudo`.

---

## Database Architecture

PostgreSQL 16+ with pg_cron for scheduled jobs.

### Schema Organization
- **VPN Protocol Tables**: wireguard_interfaces, wireguard_peers, openvpn_*, ipsec_*, unified_vpn_connections
- **Timeseries Metrics**: 4-tier aggregation pipeline (raw -> 1min -> 5min -> hourly) for each metric type
- **Security**: crowdsec_decisions, suricata alerts (via API), posture_policies, traffic_flows
- **Connectivity**: networks, network_groups, domain_routing_rules, route_templates, agent_routes
- **Web Access**: web_access_resources, web_access_domains, web_pki_ca, web_pki_certificates
- **Configuration**: agent_configurations, data_retention_config, notification_thresholds
- **Auth**: users, sessions, oauth_providers, passkey credentials

See [Database Schema](database-schema.md) for complete table documentation.

### Data Retention Pipeline
```
Raw Data (6h)
    |
    v
1-Minute Aggregation (7d)  <-- SUM for counters, AVG for gauges
    |
    v
5-Minute Aggregation (30d)
    |
    v
Hourly Aggregation (365d)
    |
    v
Cleanup (expired data deleted by pg_cron jobs)
```

Storage efficiency: ~98.3% reduction (16 GB raw -> ~280 MB retained).

---

## Communication Patterns

### 1. Request-Response (Legacy Commands)
```
Gateway                          Agent
  |-- command (request_id) -->     |
  |                           [process]
  |  <-- response (request_id) --|
```

### 2. Enterprise Command & Control
```
Gateway                          Agent
  |-- command (command_id) -->     |
  |  <-- command_ack -----------|
  |  <-- command_start ---------|
  |  <-- command_complete ------|
```

### 3. Event Streaming
Agents continuously report state changes:
```
Agent --> peer_connected / peer_disconnected
Agent --> crowdsec_alert / crowdsec_decision
Agent --> suricata_alert
Agent --> posture_report
Agent --> traffic_flow_report
```

### 4. Configuration Push
Gateway pushes bulk configuration to agents:
```
Gateway --> routing_sync (all routes)
Gateway --> dns_config_sync (zone files)
Gateway --> domain_routing_sync (domain rules)
Gateway --> service_dns_sync (service entries)
Gateway --> posture_enforcement (compliance actions)
```

---

## Security Architecture

### Transport Security
- TLS 1.3+ for all WebSocket connections
- JWT tokens for API authentication (short-lived access + refresh tokens)
- WebAuthn/FIDO2 for passwordless authentication
- TOTP for time-based OTP as second factor

### Network Security
- Agent-to-gateway communication only (agents never communicate directly)
- All VPN keys encrypted in transit
- CrowdSec + Suricata for threat detection at each site
- iptables firewall rules managed centrally
- DNS amplification protection (port 53 restricted to VPN subnets)
- Kill switch for emergency network isolation

### Compliance
- Device posture checks with configurable enforcement
- Traffic flow logging for audit
- Full audit trail via agent activity events
- Configurable data retention for regulatory compliance
- Field-level encryption for sensitive data

---

## Build & Deploy

| Command | Purpose |
|---------|---------|
| `make gateway` | Compile gateway binary |
| `make agent` | Compile agent binary |
| `./deploy-frontend.sh` | Build and deploy Vue frontend |
| `./privycs-stop.sh && ./privycs-start.sh` | Restart all services |

Never use direct `go build` commands -- always use `make`.
