# System Architecture

## Overview

Privycs uses a hub-and-spoke gateway-agent architecture for centralized VPN infrastructure management. A single gateway server coordinates multiple remote agents, each deployed at a VPN site. The gateway provides the HTTP API, WebSocket hub, background processing, and serves the Vue 3 frontend. Agents are lightweight binaries that collect metrics, manage VPN protocols, and execute system-level commands on their respective hosts.

All communication between gateway and agents occurs over persistent TLS 1.3+ WebSocket connections. The gateway maintains a PostgreSQL database for configuration, metrics storage, and audit logging. A multi-tier aggregation pipeline compresses raw telemetry into progressively coarser time buckets for long-term retention with minimal storage overhead.

```mermaid
graph TB
    Browser["Browser - Vue 3 SPA"]
    Gateway["Gateway"]
    DB[(PostgreSQL)]
    AgentA["Agent A - WireGuard"]
    AgentB["Agent B - OpenVPN"]
    AgentC["Agent C - IPSec"]
    Connect["Privycs Connect"]

    Browser -->|"HTTPS API"| Gateway
    Browser -->|"WebSocket"| Gateway
    Gateway -->|"SQL"| DB
    Gateway <-->|"TLS WebSocket"| AgentA
    Gateway <-->|"TLS WebSocket"| AgentB
    Gateway <-->|"TLS WebSocket"| AgentC
    Connect -->|"WireGuard"| AgentA
    Connect -->|"Enroll"| Gateway
```

---

## Components

### Gateway (cmd/gateway/)

Single Go binary serving multiple roles within a unified process. Compiled with `make gateway` (never direct `go build`).

#### HTTP API Server

- **Router**: gorilla/mux with subrouters for organizational separation
- **Middleware chain**: Applied in order per route group:
  - `CORS` - Cross-origin resource sharing headers
  - `SecurityHeaders` - CSP, X-Frame-Options, HSTS, X-Content-Type-Options
  - `Logging` - Structured JSON request/response logging with timing
  - `RateLimit` - Per-IP and per-user rate limiting with configurable windows
  - `RequireAuth` - JWT token validation for authenticated endpoints
  - `RequireAdmin` - Admin role enforcement for administrative endpoints
- **Endpoint count**: ~400 REST endpoints across 40+ route files
- **Request/Response format**: JSON throughout, with structured error responses including error codes
- **Route organization**:
  - Public routes: health checks, Prometheus /metrics, agent binary downloads, version checks
  - Auth routes: login, register, logout, token refresh, MFA enrollment/verify, OAuth flows, passkey registration/authentication
  - Service routes: VPN management (WireGuard, OpenVPN, IPSec), security operations, monitoring, settings
  - Admin routes: certificate management, email configuration, OAuth provider admin, system configuration API

#### WebSocket Hub

- **Agent connections**: Persistent TLS 1.3+ WebSocket at `/ws/agent`, one per agent
- **Buffer sizes**: 64KB send and receive buffers per connection
- **Health checking**: Agent sends ping every 20 seconds; gateway enforces 45-second read deadline. Connection considered dead if no message received within deadline.
- **Message routing**: `processAgentMessage()` switch statement in `websocket_message_router.go` handles 80+ message type cases
- **Pre-processing on every message**:
  1. Update health monitor timestamp: `g.healthMonitor.UpdateLastMessageAt(agent.agentID)`
  2. Update metrics timestamp
  3. Rate-limited DB update: max 1 `UpdateAgentLastSeen()` call per 30 seconds per agent
- **Browser WebSocket**: Separate endpoint at `/ws/metrics` for frontend real-time updates. All connected browser clients receive broadcasts of agent events (peer connects/disconnects, metric updates, alerts).
- **Connection pool management**: `ConnectionPoolManager` handles connection rotation and cleanup

#### Background Workers

Five primary background worker systems run within the gateway process:

1. **CleanupWorker** (`cleanup_worker.go`):
   - Reads retention policy from `data_retention_config` and `data_retention_table_config` tables
   - Executes cleanup functions for each metric family at configurable intervals
   - Monitors config changes every 30 seconds for dynamic policy updates
   - Handles: peer_traffic, wireguard_metrics, network_metrics, system_metrics, security_metrics, fragmentation_metrics, traffic_flows (each with raw/1min/5min/hourly tiers), plus posture_report_history

2. **AggregationWorker** (`aggregation_worker.go`):
   - 3-tier rollup with time-aligned tickers:
     - Tier 1 (raw -> 1min): Fires at exact minute boundaries
     - Tier 2 (1min -> 5min): Fires every 5 minutes on the boundary
     - Tier 3 (5min -> hourly): Fires every hour on the boundary
   - Calculates alignment delay on startup to ensure precise boundary firing
   - Wrapped with `runWithPanicRecovery()` for crash resilience
   - Aggregation math: SUM for counters, AVG for gauges, MAX for peaks

3. **MetricWriter** (`database_metrics_writer.go`):
   - Batches incoming agent metrics for efficient DB insertion
   - Separate methods: `WriteSystemMetrics()`, `WriteVPNMetrics()`, `WriteTrafficFlows()`, etc.
   - Uses prepared statements for performance
   - Handles backpressure when DB write throughput is exceeded

4. **NotificationDispatcher**:
   - Evaluates metric values against thresholds from `notification_thresholds` table
   - `getEffectiveConfig()` reads thresholds from DB, overriding code defaults
   - `FlappingDetector` suppresses rapid state changes (connect/disconnect storms)
   - Cooldown keys: `agent_status:{ID}` for both connect/disconnect events
   - Notification channels: Pushover (push notifications), Email (SMTP)

5. **PostureReportHandler** (`posture_report_handler.go`):
   - Receives posture_report messages from agents
   - Caches enabled policies with 30-second TTL for performance
   - Evaluates reports against all active policies
   - Rule evaluation: 6 operators (equals, not_equals, gte, lte, contains, regex) against nested JSON values
   - Determines highest-severity violation action: block > quarantine > warn
   - Sends `posture_enforcement` message to agent for block/quarantine actions
   - Sends notification via dispatcher for all violations

#### Frontend Serving

- Serves static Vue 3 SPA from `/var/www/html/`
- Built and deployed via `./deploy-frontend.sh`
- Documentation site deployed via `./deploy-web.sh`
- SPA routing handled by catch-all to index.html

---

### Agent (cmd/agent/)

Lightweight Go binary deployed per VPN site. Compiled with `make agent`. Connects to gateway via persistent WebSocket and runs multiple concurrent collectors.

#### Collectors (13+)

Each collector runs in its own goroutine with a configurable interval:

| Collector | Interval | Description |
|-----------|----------|-------------|
| System Metrics | 30s | CPU, memory, disk, load average, uptime |
| VPN Metrics | 60s | Per-interface traffic counters, connection counts |
| WireGuard Kernel Monitor | 5s | Parses dmesg for WireGuard kernel events |
| Security Metrics | 10s | Firewall rule counts, blocked connections |
| CrowdSec Reporter | 5min | Decisions, alerts, bouncer status from CrowdSec API |
| Suricata Reporter | Real-time | Tails EVE JSON log for IDS/IPS alerts |
| IPSec SA Monitor | 10s | Polls swanctl for Security Association status |
| Shield Metrics | 30s | Shield overlay network health |
| Posture Collector | 5min | Device compliance data (OS version, disk encryption, firewall, antivirus) |
| Traffic Flow Collector | 60s | Parses conntrack for active flow data |
| Latency Monitor | 30s | ICMP ping to configured targets |
| Fragmentation Monitor | Configurable | IP fragmentation statistics from /proc/net/snmp |
| OpenVPN Metrics | 30s | Queries OpenVPN management TCP interface |

#### VPN Protocol Handlers

- **WireGuard**: Key generation (`wg genkey`/`wg pubkey`), interface management (`wg-quick up/down`), systemd service control (`systemctl enable/start wg-quick@`), configuration file generation at `/etc/wireguard/*.conf`, IP pool allocation, peer add/remove/update
- **OpenVPN**: Process lifecycle management, management TCP interface for real-time status, PKI certificate generation and distribution, client configuration generation, CRL management
- **IPSec**: `swanctl --load-all` / `--initiate` / `--terminate` via VICI socket, certificate deployment to swanctl directories (x509ca/, x509/, private/), SA monitoring with poll-count-based disconnect detection (3 consecutive misses), `set_mark_in` for xfrm reroute fix

#### System Integration

- **Privilege escalation**: `execCommand()` auto-prepends sudo (NEVER pass "sudo" as first argument -- causes double-sudo bug). `execCommandContext()` for context-aware operations.
- **File operations**: `writeFileWithSudo()` uses temp file + `sudo mv` pattern since agent runs as user `privycs`, not root. `mkdirWithSudo()` for directory creation.
- **Package management**: `aptCommand()` wraps with `DEBIAN_FRONTEND=noninteractive`
- **Network**: iptables rule management, `ip route`/`ip rule` for policy routing, sysctl for IP forwarding
- **DNS**: CoreDNS Corefile generation (`coredns_corefile_generator.go`), dnsmasq configuration, zone file management

---

### Privycs Connect (cmd/privycs-connect/)

Zero-touch VPN client for automated enrollment. Designed for end-user devices that need to connect to the VPN without manual configuration.

- **Platform support**: Linux, macOS, Windows
- **NAT traversal**: STUN for public IP discovery, TURN relay fallback, TCP fallback for restrictive networks
- **Enrollment**: Automated key exchange and configuration retrieval from gateway API
- **Connection management**: Automatic reconnection, protocol negotiation

---

## Communication Patterns

```mermaid
sequenceDiagram
    participant G as Gateway
    participant A as Agent

    Note over G,A: Request-Response Pattern
    G->>A: command (request_id=abc)
    A-->>G: response (request_id=abc)

    Note over G,A: Enterprise C&C Pattern
    G->>A: command (command_id=uuid)
    A-->>G: command_ack
    A-->>G: command_start
    A-->>G: command_complete

    Note over G,A: Event Streaming
    A->>G: peer_connected
    A->>G: crowdsec_alert
    A->>G: posture_report
    A->>G: traffic_flow_report

    Note over G,A: Config Push
    G->>A: routing_sync
    A-->>G: routing_sync (ack)
    G->>A: dns_config_sync
    A-->>G: dns_config_ack
```

### Request-Response (Legacy Pattern)

Used for synchronous operations where the gateway needs an immediate answer:

1. Gateway creates unique `request_id`
2. Stores response channel in `pendingCommands[request_id]`
3. Sends command to agent via WebSocket
4. Agent processes command
5. Agent sends response with same `request_id`
6. Gateway correlates via `pendingCommands` map, writes to response channel
7. Originating HTTP handler reads from channel (with configurable timeout)

### Enterprise Command and Control

Used for long-running operations that need progress tracking:

1. Gateway sends command with `command_id` (UUID)
2. Agent sends `command_ack` (received, queued)
3. Agent sends `command_start` (execution begun)
4. Agent sends progress updates as needed
5. Agent sends `command_complete` (success/failure with details)
6. Gateway tracks full lifecycle for audit and UI display

### Event Streaming

Agent continuously reports events to gateway without solicitation:

- **VPN events**: `peer_connected`, `peer_disconnected`, `peer_traffic`
- **Security events**: `crowdsec_alert`, `crowdsec_decision`, `suricata_alert`
- **Compliance events**: `posture_report`, `drift_detected`
- **System events**: `system_activity_event`, `agent_log`, `agent_log_batch`
- **Traffic events**: `traffic_flow_report`

### Configuration Push

Gateway pushes bulk state to agents for synchronization:

- `routing_sync` - Kernel route table synchronization
- `dns_config_sync` - CoreDNS zone configuration
- `domain_routing_sync` - Domain-based routing rules
- `service_dns_sync` - Service DNS entries
- `posture_enforcement` - Compliance enforcement actions (block, quarantine, warn)
- `network_access_sync` - ACL rule distribution

Each sync message may receive an acknowledgment (`_ack` suffix) from the agent.

### Background Reconciliation Workers

In addition to event-driven sync, the gateway runs scheduled
reconciliation workers that catch drift between database and
agent-side state:

| Worker | Interval | Owns |
|---|---|---|
| **Overlay-client routing cleanup** (`cleanup_worker.go`) | 5 min | Reconciles `ip rule` / routing tables on agents against `wireguard_peers` and OpenVPN client tables. Removes orphan `overlay_client_*` and `xproto_client_*` artefacts. Connected-agents-only. Filters out IPSec artefacts (which have a separate grace-period teardown). Reconnect-safe: a peer cleaned up after intentional removal rebuilds its routing on the next handshake. Kill switch: `PRIVYCS_OVERLAY_CLEANUP_WORKER_ENABLED=false`. Implements ADR-008. |
| **Round-robin rotation** (`round_robin_rotation_worker.go`) | per-interface | Rotates exit-point assignments for clients on overlay interfaces with `routing_policy = round_robin`. Honours the `dns_only` flag — DNS-only exits are excluded from the rotation pool. |
| **Aggregation pipeline** (`aggregation_worker.go`) | 1 min / 5 min / 1 h | Drives the 4-tier metric retention; see Database Architecture below. |
| **Cross-protocol cleanup** (`unified_routing_engine_cross_protocol.go`) | on demand | Removes routing entries when an exit's underlying protocol entity is deleted. Skips `dns_only=true` exits during auto-selection. |

Workers are gateway-side only; agents react to commands but do not
schedule reconciliation themselves.

---

## Database Architecture

### Engine

PostgreSQL 16+ with `pg_cron` extension for scheduled database maintenance jobs. Connection pooling via Go's `database/sql` with configurable max connections.

### 4-Tier Aggregation Pipeline

The aggregation pipeline progressively compresses raw telemetry data:

```mermaid
graph TD
    Raw["Raw Data - 6 to 24h retention"]
    M1["1-Minute Buckets - 7 days retention"]
    M5["5-Minute Buckets - 30 days retention"]
    H["Hourly Buckets - 365 days retention"]

    Raw -->|"SUM / AVG / MAX"| M1
    M1 -->|"Further aggregation"| M5
    M5 -->|"Further aggregation"| H
```

**Aggregation math per metric type**:
- **Counters** (bytes_sent, packets): SUM within bucket
- **Gauges** (CPU%, memory%): AVG within bucket
- **Peaks** (max_latency, peak_connections): MAX within bucket

**Storage efficiency**: ~98% reduction. Estimated 130GB/year raw data compresses to ~2.5GB with full aggregation pipeline.

### Key Table Families

#### VPN Tables
- `wireguard_interfaces` - WireGuard interface definitions and configuration
- `wireguard_peers` - Peer configurations with encrypted private keys
- `openvpn_*` - OpenVPN server instances, clients, certificates
- `ipsec_*` - IPSec tunnels, certificates, proposals, child SAs
- `unified_vpn_connections` - Cross-protocol unified connection view

#### Metrics Tables (each with _1min/_5min/_hourly tiers)
- `peer_traffic_metrics` - Per-peer bandwidth counters
- `wireguard_metrics_timeseries` - WireGuard-specific metrics
- `network_metrics_timeseries` - Network interface statistics
- `system_metrics_timeseries` - CPU, memory, disk, load
- `security_metrics_timeseries` - Security event counters
- `fragmentation_metrics_timeseries` - IP fragmentation statistics
- `traffic_flows_timeseries` - Connection flow records

#### Security Tables
- `crowdsec_decisions` - Active CrowdSec ban/captcha decisions
- `posture_policies` - Device compliance policy definitions
- `posture_policy_rules` - Individual rules within policies
- `posture_reports` - Agent compliance report history

#### Web Access Tables
- `web_access_resources` - Reverse proxy resource definitions
- `web_access_domains` - Domain routing configuration
- `web_pki_ca` - Internal certificate authority
- `web_pki_certificates` - Issued TLS certificates

#### Configuration Tables
- `data_retention_config` - Global retention policy settings
- `data_retention_table_config` - Per-table retention overrides
- `notification_thresholds` - Alert threshold definitions (overrides code defaults)
- `global_dns_settings` - DNS configuration parameters

---

## Security Architecture

### Transport Security

- All WebSocket connections use TLS 1.3+ with strong cipher suites
- Agent authenticates to gateway with agent-specific credentials
- Certificate validation on both ends

### Authentication

- **JWT**: Access tokens (short-lived) + refresh tokens (longer-lived) with rotation
- **WebAuthn/FIDO2**: Passkey support for passwordless authentication
- **TOTP MFA**: Time-based one-time passwords as second factor
- **OAuth**: Google, GitHub, Microsoft, and custom OIDC provider support
- **Session management**: Token blacklisting on logout, concurrent session limits

### Encryption

- **VPN private keys**: AES-256-GCM encryption per agent via `AgentKeyManager`
- **Database fields**: Sensitive data encrypted at rest in PostgreSQL
- **Key derivation**: Argon2id for password hashing

### DNS Security

- **Open resolver prevention**: iptables INPUT rules block external access to port 53. Applied idempotently on every agent startup via `handleDNSConfigSync()`. Rules: ACCEPT 127/8 + 10/8, DROP everything else.
- **iOS DNS auto-upgrade blocked**: `local=/_dns.resolver.arpa/` in dnsmasq returns NXDOMAIN, preventing iOS from discovering DoH/DoQ and bypassing VPN DNS
- **iOS DoT override**: `com.apple.dnsSettings.managed` DoT profile pointing to CoreDNS on port 853 overrides Apple Private Relay

### Posture Enforcement

Three enforcement levels for non-compliant devices:
- **warn**: Notification sent to administrators, no traffic impact
- **block**: iptables FORWARD DROP rule applied, all traffic blocked
- **quarantine**: Restricted traffic, limited to specific allowed destinations

---

## Network Architecture

### DNS Resolution Chain

```
VPN Client
    |
    v (port 53, DNAT redirected)
dnsmasq (127.0.0.1:53)
    |-- internal domains --> CoreDNS (127.0.0.1:5353) --> zone files
    |-- external domains --> upstream DNS (configured resolvers)
    |
    v (responses)
Table 100 source-based routing --> VPN interface
```

- CoreDNS `.:5353` catch-all MUST have forward plugin (shielded/overlay clients REDIRECT :53 -> :5353)
- CoreDNS `tls://.:853` forwards to dnsmasq for DoT clients (iOS)
- Table 100 MUST have routes for ALL VPN subnets (WireGuard, OpenVPN, IPSec xfrm)

### IPSec Overlay Routing (xfrm reroute fix)

- xfrm-decapsulated packets carry cached route that skips FIB lookup
- Fix: `set_mark_in = 0x1/0xffffffff` in swanctl.conf child SA triggers `skb_dst_drop()` forcing fresh FIB lookup
- Implemented in agent `buildSwanctlConfigFromRequest()` for `overlay_clients` interfaces

---

## Build and Deploy

| Command | Purpose |
|---------|---------|
| `make gateway` | Compile gateway binary |
| `make agent` | Compile agent binary |
| `./deploy-frontend.sh` | Build and deploy Vue 3 SPA to /var/www/html/ |
| `./deploy-web.sh` | Build and deploy documentation site |
| `./privycs-stop.sh && ./privycs-start.sh` | Clean system restart |

**Important**: Never use direct `go build` commands. Always use the Makefile targets.

---

## Operational Notes

- Agent runs as user `privycs`, not root. All privileged operations go through `execCommand()` which auto-prepends sudo.
- `make` may report "Nothing to be done" if timestamps match. Use `touch cmd/agent/*.go` or `touch cmd/gateway/*.go` to force recompilation.
- Database `notification_thresholds` table overrides code defaults. Always check DB first when debugging threshold issues.
- iOS mobileconfig profiles use deterministic UUID v5 (`privycsUUIDNamespace`) so reinstalling replaces the old profile.
- `resolveToIP()` in `ipsec_mobile_profiles_api.go` resolves hostname to IP for iOS profiles that require `RemoteAddress=IP`.
