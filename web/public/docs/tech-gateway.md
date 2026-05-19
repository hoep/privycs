# Gateway Internals

## Overview

The gateway is the central coordination point of the Privycs architecture. It is a single Go binary (`cmd/gateway/`) that manages all API traffic, agent WebSocket connections, background processing, and frontend serving. This document covers the internal structure, key data types, message routing, background workers, route registration, and common operational patterns.

---

## GatewayCore Struct

The central struct managing all gateway state, defined in `gateway_core_types.go`. All map fields are protected by their respective `sync.RWMutex` to ensure concurrent safety.

### Connection State

- **`agents`** (`map[string]*AgentConnection`): Active agent WebSocket connections keyed by agent ID. RWMutex protected. Each `AgentConnection` holds the WebSocket conn, agent metadata, send channel, and health state.
- **`browserClients`** (`map[*BrowserClient]bool`): Frontend WebSocket connections for real-time UI updates. Each browser client receives broadcasts of agent events.
- **`pendingCommands`** (`map[string]chan *GatewayMessage`): Correlates command `request_id` with response channels for synchronous request-response patterns. RWMutex protected. Entries are created when sending a command and cleaned up on response receipt or timeout.
- **`pendingConfigUpdates`** (`map[string]*ConfigUpdateContext`): Tracks two-phase commit lifecycle for configuration changes pushed to agents. Contains the original request context, timestamp, and completion status.

### Service Components

- **`dbManager`** (`*DatabaseManager`): PostgreSQL connection pool management. Handles prepared statements, transaction support, and connection health monitoring.
- **`httpServer`** (`*http.Server`): HTTP/HTTPS server instance. Configured with timeouts, TLS settings, and graceful shutdown support.
- **`authManager`** (`*AuthManager`): Authentication orchestration. Coordinates JWT validation, MFA verification, and session management.
- **`jwtManager`** (`*JWTManager`): JWT token creation and validation. Manages access token and refresh token lifecycles, token blacklisting on logout.
- **`passkeyService`** (`*PasskeyService`): WebAuthn/FIDO2 passkey registration and authentication. Manages credential storage and challenge generation.
- **`oauthService`** (`*OAuthProviderService`): OAuth2/OIDC integration for external identity providers (Google, GitHub, Microsoft, custom OIDC).
- **`emailService`** (`*EmailService`): SMTP notification delivery. Handles template rendering and send queuing.
- **`agentKeyManager`** (`*AgentKeyManager`): Per-agent AES-256-GCM encryption key management. Each agent has a unique encryption key used to encrypt VPN private keys stored in the database.
- **`connectionPool`** (`*ConnectionPoolManager`): WebSocket connection rotation and lifecycle management. Handles connection upgrades and cleanup.
- **`firewallService`** (`*FirewallService`): iptables rule management. Translates high-level firewall policies into iptables commands sent to agents.
- **`unifiedRoutingEngine`** (`*UnifiedRoutingEngine`): Cross-protocol routing coordination. Manages routing table synchronization across WireGuard, OpenVPN, and IPSec interfaces.

### Monitoring and Security Components

- **`healthMonitor`**: Tracks last message timestamp per agent for health determination.
- **`systemMetricsChecker`** (`*SystemMetricsChecker`): Evaluates system health metrics against configured thresholds.
- **`alertsGenerator`** (`*SystemAlertsGenerator`): Generates alerts based on metric threshold violations and system events.
- **`latencyMonitor`** (`*LatencyMonitor`): Tracks and records latency measurements from agent ICMP probes.
- **`suricataSessionManager`** (`*SuricataSessionManager`): Manages streaming WebSocket sessions for Suricata deployment progress. Bridges agent deployment events to browser clients watching the deployment.
- **`crowdsecSessionManager`** (`*CrowdSecDeploySessionManager`): Same pattern as Suricata for CrowdSec deployment streaming.
- **`postureReportHandler`** (`*PostureReportHandler`): Device compliance evaluation engine. Processes posture reports from agents, evaluates against cached policies, and dispatches enforcement actions.
- **`networkAccessRepo`** (`*NetworkAccessRepository`): Data access layer for network ACL rules. Provides CRUD operations for access control lists.

### Metrics State

- **`throughputHistory`** (`map[string]*ThroughputData`): Per-peer rate calculation cache. Stores previous counter values and timestamps to compute bytes/second throughput rates.
- **`peerConnectionStates`** (`map[string]bool`): Tracks current peer connection status (connected/disconnected) for deduplication of connection events.
- **`lastBroadcastTimes`** (`map[string]time.Time`): Deduplication timestamps to prevent flooding browser clients with rapid repeated events.

---

## Message Router

```mermaid
flowchart LR
    Agent["Agent WebSocket"] --> Pre["Pre-Processing"]
    Pre --> Switch{"msg.Type switch"}
    Switch -->|metrics| MW["Metric Writer"]
    Switch -->|peer_connected| PH["Peer Handler"]
    Switch -->|crowdsec_alert| SH["Security Handler"]
    Switch -->|posture_report| PostH["Posture Handler"]
    Switch -->|routing_sync| RH["Routing Handler"]
    Switch -->|"75+ more"| Other["Other Handlers"]

    MW --> DB[(PostgreSQL)]
    PH --> DB
    PH --> BC["Browser Clients"]
    SH --> DB
    SH --> ND["Notifications"]
    PostH --> DB
```

The message router is implemented in `processAgentMessage()` within `websocket_message_router.go`. It is the core dispatch mechanism for all agent-to-gateway communication.

### Pre-Processing (Every Message)

Before the type-based switch, every incoming message undergoes:

1. **Health monitor update**: `g.healthMonitor.UpdateLastMessageAt(agent.agentID)` -- records the timestamp of the last received message for health determination.
2. **Metrics timestamp update**: Updates internal tracking of when the last metric was received from this agent.
3. **Rate-limited DB update**: Calls `UpdateAgentLastSeen()` at most once per 30 seconds per agent to avoid excessive database writes from high-frequency messages.

### Routing (80+ Cases)

The switch statement on `msg.Type` dispatches to handler functions. Each case typically follows this pattern:

1. Log message receipt with agent ID for traceability
2. Extract data from `msg.Data` (typed as `map[string]interface{}`)
3. Call the appropriate handler function
4. Handler validates the data structure
5. Handler processes the business logic
6. Handler stores results in the database
7. Handler optionally broadcasts to browser clients for real-time UI updates

### Key Message Groups

#### VPN Events
- `wireguard_interface_sync` - Full interface state synchronization from agent
- `peer_traffic` - Per-peer bandwidth counter updates
- `peer_connected` / `peer_disconnected` - Real-time peer connection state changes
- `wireguard_metrics` - Aggregated WireGuard interface metrics

#### OpenVPN Events
- `openvpn_status_update` - Server status with connected client list
- `openvpn_client_connect` / `openvpn_client_disconnect` - Client lifecycle events
- `openvpn_client_stats` - Per-client traffic statistics
- `openvpn_config_sync` - Configuration state report

#### IPSec Events
- `ipsec_client_connected` / `ipsec_client_disconnected` - SA establishment/teardown
- `ipsec_metrics` - Security Association metrics and counters
- `ipsec_sa_status` - Current SA table state

#### Security Events
- `crowdsec_status` - CrowdSec daemon health and configuration
- `crowdsec_metrics` - CrowdSec decision/alert counters
- `crowdsec_alert` - New alert from CrowdSec
- `crowdsec_decision` - New ban/captcha decision
- `suricata_alert` - IDS/IPS alert from Suricata EVE
- `suricata_status` - Suricata daemon health

#### System Events
- `metrics` - System metrics (CPU, memory, disk, load)
- `status` - Agent status report
- `heartbeat` - Keep-alive signal
- `agent_log` / `agent_log_batch` - Log entries from agent
- `drift_detected` - Configuration drift alert

#### Compliance Events
- `posture_report` - Device compliance data from agent
- `system_activity_event` - User/system activity audit events

#### Configuration Acknowledgments
- `routing_sync` (ack response) - Route table sync confirmation
- `dns_config_ack` - DNS configuration applied confirmation
- `domain_routing_ack` - Domain routing rules applied confirmation

---

## Background Workers

### Cleanup Worker (`cleanup_worker.go`)

Responsible for enforcing data retention policies by deleting expired records.

**Operation**:
1. Reads retention policy from `data_retention_config` table (global defaults)
2. Reads per-table overrides from `data_retention_table_config`
3. Runs on a configurable interval (default varies by deployment)
4. Executes cleanup functions for each metric family and tier:

| Cleanup Target | Tiers |
|---------------|-------|
| peer_traffic | raw, 1min, 5min, hourly |
| wireguard_metrics | raw, 1min, 5min, hourly |
| network_metrics | raw, 5min, hourly |
| system_metrics | raw, 5min, hourly |
| security_metrics | raw, 5min, hourly |
| fragmentation_metrics | raw, 1min, 5min, hourly |
| traffic_flows | raw, 1min, 5min, hourly |
| posture_report_history | single tier |

5. Monitors config changes every 30 seconds for dynamic policy updates without restart

### System Metrics Checker (`system_metrics_checker.go`)

Reads `/proc/stat`, `/proc/meminfo`, and the load-average so the
dashboard can render the gateway host's resource state. The checker
caches CPU samples to defeat a race that otherwise inflated
displayed percentages:

- The CPU calculation is delta-based: each call to
  `getCPUUsagePercent()` compares the current `/proc/stat` reading
  to the previous one and divides busy-ticks by total-ticks.
- When two callers land within milliseconds of each other (typical
  with concurrent metric collectors), the second sample's delta
  window collapses to a tiny fraction of a second, which mathematically
  amplifies any non-idle ticks into a percentage that can read
  > 90% even on a quiet host.
- The checker now records `lastCPUSampleAt` and serves the cached
  `cachedCPUPercent` to any caller arriving within
  `minCPUSampleInterval` (1 s) of the previous reading. The first
  caller after the window expires takes a fresh sample.
- A genuinely overloaded host still reads high — the cache only
  removes the artificial inflation from the race window, not real
  load.

This was added in v0.8.1.170 as a stable fix for dashboard CPU
percentages drifting out of agreement with `top` and Proxmox host
view.

### Aggregation Worker (`aggregation_worker.go`)

Performs the 3-tier rollup that compresses raw telemetry into time buckets.

**Tier Architecture**:
- **Tier 1** (raw -> 1min): Runs at exact minute boundaries. Aggregates all raw data points within each 1-minute window.
- **Tier 2** (1min -> 5min): Runs every 5 minutes on the boundary. Aggregates twelve 1-minute buckets into one 5-minute bucket.
- **Tier 3** (5min -> hourly): Runs every hour on the boundary. Aggregates twelve 5-minute buckets into one hourly bucket.

**Alignment Mechanism**:
On startup, the worker calculates the delay needed to fire at exact boundaries. For example, if the process starts at 14:03:27, Tier 1 will first fire at 14:04:00, Tier 2 at 14:05:00, and Tier 3 at 15:00:00.

**Crash resilience**: All tier goroutines are wrapped with `runWithPanicRecovery()`. A panic in one tier does not crash the process; the goroutine is restarted.

**Metric families aggregated**: peer_traffic, wireguard_metrics, network_metrics, system_metrics, security_metrics, fragmentation_metrics, traffic_flows.

### Metric Writer (`database_metrics_writer.go`)

Handles efficient database insertion of incoming agent metrics.

**Design**:
- Separate methods for each metric type: `WriteSystemMetrics()`, `WriteVPNMetrics()`, `WriteTrafficFlows()`, `WriteSecurityMetrics()`, etc.
- Uses prepared statements for performance (avoid repeated query parsing)
- Batches multiple data points into single INSERT statements where possible
- Handles backpressure gracefully when DB write throughput is exceeded

### Notification Dispatcher

Evaluates metric values against configured thresholds and sends alerts.

**Threshold evaluation**:
- Reads thresholds from `notification_thresholds` database table via `getEffectiveConfig()`
- DB values override any code-level defaults (always check DB first when debugging)
- Supports comparison operators: greater_than, less_than, equals, not_equals

**Flap suppression**:
- `FlappingDetector` tracks rapid state changes to suppress notification storms
- Use case: agent rapidly connecting/disconnecting would generate excessive alerts
- Cooldown keys use format `agent_status:{ID}` for both connect and disconnect events
- `shouldSuppressFlapping()` wired into disconnect/reconnect dispatch

**Notification channels**:
- **Pushover**: Push notifications to mobile devices and desktops
- **Email**: SMTP-based notifications with configurable templates

### Posture Report Handler (`posture_report_handler.go`)

Evaluates device compliance against organizational policies.

**Processing flow**:
1. Receives `posture_report` message from agent containing device state (OS version, disk encryption status, firewall state, antivirus status, etc.)
2. Loads enabled policies from cache (30-second TTL) or database
3. Evaluates report against each active policy's rules
4. Each rule specifies: field path (dot-notation into JSON), operator, expected value
5. Six operators supported: `equals`, `not_equals`, `gte`, `lte`, `contains`, `regex`
6. Determines highest-severity violation across all rules: `block` > `quarantine` > `warn`
7. For `block`/`quarantine`: sends `posture_enforcement` message to agent with enforcement details
8. For all violations: sends notification via dispatcher to alert administrators

---

## Middleware Stack

Every HTTP request passes through a fixed-order middleware chain
registered in `gateway_core.go`. Order matters because each layer
relies on what runs before it:

1. **`RequestIDMiddleware`** (`request_id_middleware.go`) — runs
   first so the ID is available to every downstream layer.
   - If the incoming request carries an `X-Request-ID` header that
     matches the safe pattern (alphanumeric, dash, underscore, max
     64 chars), the value is honoured verbatim. The pattern check
     prevents log injection via crafted headers.
   - Otherwise, the middleware generates a 16-character hex ID.
   - The ID is stored in the request context under `RequestIDKey`
     and echoed back on the response as `X-Request-ID`.
   - Downstream code reads the ID via `RequestIDFromContext(ctx)`
     for log correlation. A single request can be traced across
     goroutine boundaries and handler layers by grepping the gateway
     log for one ID.
2. **CORS / Security Headers** — standard browser-safety headers.
3. **Logging** — structured request log line with method, path,
   status, duration, and the request ID.
4. **Auth** — `RequireAuth` or `RequireAdmin` depending on route.

The ID is also persisted into command-tracking pending maps so
WebSocket round-trips can be correlated with the originating HTTP
request in incident debugging.

## Connection & Resource Defaults

Tunable knobs that ship as opinionated defaults:

| Knob | Default | Override | Notes |
|---|---|---|---|
| Postgres `MaxOpenConns` | 50 | `PRIVYCS_DB_MAX_OPEN_CONNS` env var | Doubled from 25 in v0.8.1.139. Sized to leave roughly 40% headroom on a default Postgres `max_connections=100` for pg_cron, admin sessions, and backup jobs. |
| Postgres `MaxIdleConns` | 25 | `PRIVYCS_DB_MAX_IDLE_CONNS` env var | Half of `MaxOpenConns` is the conventional starting point. |
| HTTP read / write timeout | 60s / 60s | not configurable yet | Tracks the 30s WebSocket command timeout plus a margin. |
| Cleanup-worker interval | 5 min | `PRIVYCS_OVERLAY_CLEANUP_WORKER_ENABLED=false` to disable | See `cleanup_worker.go` and the [overlay-privacy guide](overlay-privacy.md#overlay-client-routing-cleanup-worker). |

Environment-variable overrides land at startup before the gateway
opens its DB pool, so they don't require a code change to tune for
a different Postgres ceiling.

## Input Validation Discipline

Internal helpers that previously panicked on bad input have been
converted to recoverable error returns. The original
`assertValidIdentifier` would crash the entire gateway process if
its regex check failed, which made any future caller passing a
DB-derived or user-influenced value an outsized risk. The new
`checkValidIdentifier` returns an error instead, and callers now
either propagate it or log-and-continue. None of the existing call
sites have ever triggered the failure path (all current callers pass
hardcoded string literals from in-tree slices), but the change
removes the latent hazard surface for future contributors.

## Route Registration

Routes are organized across multiple files for maintainability. Each file registers routes on the appropriate subrouter with the correct middleware stack.

### Public Routes (`gateway_core_routes_public.go`)

No authentication required:
- **WebSocket endpoints**: `/ws/agent` (agent connections), `/ws/metrics` (browser real-time updates)
- **Health checks**: `/health`, `/ready` for load balancer probes
- **Prometheus metrics**: `/metrics` in Prometheus exposition format
- **Agent downloads**: Binary download endpoints for agent installation
- **Version checks**: Agent version compatibility verification

### Auth Routes (`gateway_core_routes_auth.go`, `auth_endpoints.go`)

Handle authentication lifecycle:
- **Login**: `POST /api/v1/auth/login` - Credential validation, JWT issuance
- **Register**: `POST /api/v1/auth/register` - New user registration
- **Logout**: `POST /api/v1/auth/logout` - Token blacklisting
- **Refresh**: `POST /api/v1/auth/refresh` - Access token renewal via refresh token
- **MFA TOTP**: Enrollment, verification, disable endpoints
- **MFA Passkey**: WebAuthn registration begin/finish, authentication begin/finish
- **OAuth**: Authorization URL generation, callback handling, token exchange
- **Password**: Change, reset request, reset confirmation

### Service Routes (`gateway_core_routes_services.go`)

Protected endpoints requiring authentication (RequireAuth middleware):
- **VPN Management**: CRUD for WireGuard interfaces/peers, OpenVPN servers/clients, IPSec tunnels/certificates
- **Security Operations**: CrowdSec management, Suricata deployment, firewall rules, network ACLs
- **Monitoring**: Metrics queries, alert configuration, health status
- **Settings**: System configuration, DNS settings, data retention policies
- **Web Access**: Reverse proxy resource management, domain configuration, PKI operations

### Admin Routes (`gateway_core_routes_admin.go`)

Require admin role (RequireAdmin middleware):
- **Certificate Management**: CA operations, certificate issuance and revocation
- **Email Configuration**: SMTP settings, test email sending
- **OAuth Admin**: Provider configuration, client ID/secret management
- **Configuration API**: System-wide settings, feature flags

---

## Key Patterns

### Command Tracking (Request-Response)

Used when the gateway needs a synchronous response from an agent (e.g., API handler needs to return agent data to the frontend):

1. Gateway generates a unique `request_id` (UUID)
2. Creates a buffered channel: `ch := make(chan *GatewayMessage, 1)`
3. Stores in map: `g.pendingCommands[request_id] = ch`
4. Sends command message to agent via WebSocket with the `request_id` in the message
5. Agent receives, processes, sends response with the same `request_id`
6. Gateway's message router detects the `request_id`, writes response to the channel
7. Original HTTP handler reads from channel with a timeout (typically 10-30 seconds)
8. On receive or timeout, cleans up: `delete(g.pendingCommands, request_id)`

**Timeout handling**: If the agent does not respond within the deadline, the HTTP handler returns a 504 Gateway Timeout to the frontend. The pending command entry is cleaned up to prevent memory leaks.

### Two-Phase Config Commit

Used for configuration changes that must be confirmed as applied before being marked complete:

1. Gateway prepares configuration payload and generates `request_id`
2. Stores context in `pendingConfigUpdates[request_id]` with timestamp and metadata
3. Sends configuration to agent via WebSocket
4. Agent receives and begins applying configuration
5. Agent sends `config_applied` message with the same `request_id` on success
6. Gateway receives acknowledgment, marks config as complete in database
7. If no acknowledgment within timeout, config is marked as failed and may trigger retry

**Use cases**: DNS configuration updates, routing table synchronization, firewall rule changes -- any operation where the gateway needs confirmation that the agent successfully applied the change.

### Browser Broadcast

Enables real-time UI updates without polling:

1. Agent sends an event (e.g., `peer_connected`) via WebSocket to gateway
2. Gateway message router dispatches to the appropriate handler
3. Handler processes the event: validates data, updates database
4. Handler calls broadcast function to send event to all `browserClients`
5. Each connected browser client receives the event via its WebSocket connection
6. Frontend Vue 3 application receives the message and updates reactive UI state

**Deduplication**: `lastBroadcastTimes` map prevents flooding browser clients with rapid repeated events of the same type for the same entity.

### Agent Key Management

Protects VPN private keys at rest in the database:

1. When an agent first connects, `AgentKeyManager` generates or retrieves the agent's unique AES-256-GCM encryption key
2. When storing a VPN private key (WireGuard, IPSec), the key is encrypted with the agent's encryption key before database insertion
3. When the agent needs the private key (e.g., interface configuration generation), it is decrypted from the database
4. Encryption keys are stored separately from encrypted data

### Error Handling

Gateway follows consistent error handling patterns:

- **HTTP handlers**: Return structured JSON error responses with appropriate HTTP status codes
- **WebSocket handlers**: Log errors with agent context, do not crash the connection
- **Background workers**: Wrapped with panic recovery, log errors and continue processing
- **Database operations**: Retry transient errors, log and alert on persistent failures

---

## Startup Sequence

The gateway startup follows this sequence:

1. **Configuration loading**: Read config from file and environment variables
2. **Database initialization**: Connect to PostgreSQL, run pending migrations
3. **Service initialization**: Create all service instances (auth, email, firewall, etc.)
4. **Agent key manager**: Initialize encryption key management
5. **Background workers**: Start cleanup, aggregation, metric writer, notification dispatcher
6. **HTTP server**: Register routes, apply middleware, start listening
7. **WebSocket hub**: Begin accepting agent and browser connections
8. **Health monitoring**: Start health check routines

### Graceful Shutdown

On SIGTERM/SIGINT:
1. Stop accepting new connections
2. Close all agent WebSocket connections (agents will reconnect)
3. Drain background worker queues
4. Flush pending metric writes to database
5. Close database connections
6. Exit process

---

## Concurrency Model

The gateway uses Go's goroutine-based concurrency throughout:

- **Per-agent goroutines**: Each agent connection spawns read and write goroutines
- **Per-browser goroutines**: Each browser WebSocket has dedicated read/write goroutines
- **Worker goroutines**: Each background worker runs in its own goroutine
- **Map access**: All shared maps protected by `sync.RWMutex` with read locks for lookups and write locks for mutations
- **Channel-based coordination**: `pendingCommands` uses channels for cross-goroutine response delivery
- **Context propagation**: `context.Context` used throughout for cancellation and timeout propagation

---

## OpenVPN CCD Generation

### Overview

OpenVPN uses Client Configuration Directory (CCD) files to apply per-client settings. Each file is named after the client's Common Name and is read by the OpenVPN server when that client connects. Privycs generates these files automatically from the database and deploys them to agents via WebSocket.

### CCD File Location

CCD files are stored on the agent at the path configured for the OpenVPN server instance, typically `/etc/openvpn/server/ccd/`. Each file is named after the client's Common Name (e.g., `/etc/openvpn/server/ccd/branch-office-01`).

### CCD File Structure

A generated CCD file contains some or all of these directives:

```
push-reset
ifconfig-push 10.100.50.2 255.255.255.0
push "route 10.100.0.0 255.255.0.0"
push "route 192.168.1.0 255.255.255.0"
push "route 10.0.0.0 255.0.0.0 net_gateway"
push "route 172.16.0.0 255.240.0.0 net_gateway"
iroute 192.168.1.0 255.255.255.0
```

### push-reset Behavior

When `push-reset` is present, all server-level push directives are cleared for this client. The client receives only the directives in its CCD file. This is required for per-client split tunnel routing -- without it, server-level defaults (typically a full tunnel redirect) would conflict with client-specific routes.

Privycs inserts `push-reset` automatically when the client has custom push routes or excluded networks configured.

### Push Routes and the route Prefix Stripping Fix

Users enter routes in CIDR notation in the UI (e.g., `10.100.0.0/16`). The gateway converts these to OpenVPN format:

- CIDR `10.100.0.0/16` becomes `push "route 10.100.0.0 255.255.0.0"`
- CIDR `192.168.1.0/24` becomes `push "route 192.168.1.0 255.255.255.0"`

If the user pastes pre-formatted OpenVPN routes (e.g., `route 10.100.0.0 255.255.0.0`), the gateway strips the redundant `route` prefix before wrapping it in the `push "route ..."` directive. This prevents double-prefixed output like `push "route route 10.100.0.0 255.255.0.0"`.

### Excluded Networks as net_gateway

Excluded networks are written with the `net_gateway` keyword:

```
push "route 10.0.0.0 255.0.0.0 net_gateway"
```

This tells the client's OS to route traffic for this network through the client's original default gateway (before VPN connection), not through the VPN tunnel. This is critical after `push-reset` because the client loses all implicit local routing.

### iroute for Networks Behind Peers

`iroute` directives are server-side only -- they affect the OpenVPN server's internal routing table, not the client's OS routing table:

```
iroute 192.168.1.0 255.255.255.0
```

This tells the server: "packets destined for `192.168.1.0/24` should be forwarded through this client's tunnel." Used when a client acts as a gateway for a LAN behind it (e.g., branch office scenarios).

Note that `iroute` does NOT use a `push` prefix because it is not pushed to the client.

### CCD Update Flow

The full lifecycle of a CCD update:

1. **User edits client** in the Privycs dashboard (push routes, excluded networks, or networks behind peer)
2. **Gateway saves to DB**: The client record in the database is updated with the new routing configuration
3. **Gateway generates CCD content**: Converts CIDR notation to OpenVPN format, assembles all directives
4. **Gateway sends WebSocket command**: An `openvpn_ccd_update` message is sent to the agent that hosts the OpenVPN server, containing the client Common Name and the full CCD file content
5. **Agent writes CCD file**: The agent writes the content to `/etc/openvpn/server/ccd/<common-name>` on the filesystem
6. **Agent sends acknowledgment**: A response message confirms the file was written successfully
7. **Changes take effect**: For already-connected clients, the new routes take effect on the next reconnection. For new connections, they apply immediately.

### Related Database Columns

| Column | Table | Content |
|--------|-------|---------|
| `push_routes` | `openvpn_clients` | JSON array of CIDR strings to push as VPN routes |
| `excluded_networks` | `openvpn_clients` | JSON array of CIDR strings to push as net_gateway routes |
| `networks_behind_peer` | `openvpn_clients` | JSON array of CIDR strings for iroute directives |

---

## Debugging and Operations

### Common Diagnostic Approaches

- **Agent not responding**: Check `healthMonitor` last message timestamp. If stale beyond read deadline (45s), connection is likely dead.
- **Metrics not appearing**: Verify collector is running on agent (check agent logs), verify message type is handled in router switch, verify metric writer is processing the data.
- **Notification not firing**: Check `notification_thresholds` table in DB (overrides code defaults). Check flapping detector state. Check cooldown expiry.
- **Config sync failures**: Check `pendingConfigUpdates` for timeout entries. Review agent logs for application errors.

### Performance Considerations

- **UpdateAgentLastSeen** rate-limited to 1 call per 30 seconds per agent to reduce DB load
- **Posture policy cache** with 30-second TTL avoids repeated DB queries for every posture report
- **Prepared statements** in metric writer avoid query parsing overhead on high-frequency inserts
- **Time-aligned aggregation** ensures clean bucket boundaries and prevents data overlap
- **Broadcast deduplication** prevents UI flooding from rapid agent events

---

## Backup System Architecture

### Backup Scheduler

The `BackupScheduler` runs inside the gateway process. It polls every 60 seconds, checking whether the current time matches the configured schedule and no backup has run today.

**Source files:**
- `cmd/gateway/backup_scheduler.go` -- Scheduler loop, backup execution, retention enforcement
- `cmd/gateway/backup_schedule_api.go` -- REST API for schedule CRUD and manual triggers
- `cmd/gateway/backup_mount_service.go` -- Remote storage mount/unmount, fstab management
- `cmd/gateway/backup_mount_api.go` -- REST API for mount configuration and control
- `cmd/gateway/backup_mount_migration.go` -- DB schema migration for mount columns

**Backup execution sequence:**

1. Verify mount availability (fallback to local if remote mount is down)
2. `pg_dump -d privycs | gzip` for database backup
3. `sudo tar czf` for gateway config files
4. Send `agent_backup.create` WebSocket message to all connected agents
5. Run retention (local + remote agents via `agent_backup.delete` messages)
6. Dispatch notification (maintenance category)

### Remote Mount Service

The gateway runs as user `privycs`, so mount operations use `exec.Command("sudo", ...)`. Credential files are written with mode 0600.

**Mount types and persistence:**

| Protocol | Mount Command | Boot Persistence | Credential Storage |
|----------|---------------|-----------------|-------------------|
| SMB/CIFS | `mount -t cifs` | fstab entry with `_netdev,nofail` | `/etc/privycs/backup-cifs-credentials` |
| NFS | `mount -t nfs` | fstab entry with `_netdev,nofail` | None (IP-based access) |
| SFTP | `sshfs` | systemd mount unit | `/etc/privycs/backup-sftp-key` |

SFTP uses a systemd mount unit instead of fstab because sshfs (FUSE-based) requires network and user session context that fstab entries do not guarantee at boot time.

**On gateway startup**, `ensureMountOnBoot()` runs in a goroutine (30s timeout) to restore the mount without blocking service initialization. If mount fails, backups fall back to the local directory.

### Consolidated Backup Listing

The backup list APIs (`HandleListBackups`, `HandleListGatewayBackups`) scan both the active backup location and the local fallback directory. A `seen` map prevents duplicates. Each entry includes a `location` field (`"local"` or `"remote"`).

Download and delete operations use `findBackupFile()` / `findGatewayBackupFile()` which search both paths, so files are accessible regardless of where they are stored.

### Backup Migration (Copy/Move)

`HandleMigrateBackups` supports two modes via the `mode` JSON field:

- `copy` -- transfers files to remote, keeps local originals
- `move` -- transfers files to remote, deletes local originals (including skipped files that already exist on remote)

For local backups (DB, gateway), files are copied with `cp -p`. For agent backups, the gateway downloads each file from the agent via WebSocket (`agent_backup.download` with base64 encoding) and writes it to the remote share. Agent backups on the agents themselves are never deleted by the migration.

### WebSocket Panic Recovery

The read loop in `websocket_connection_handler.go` spawns goroutines for JSON parsing and message enqueuing. If the agent disconnects while a goroutine is still running, sending on the closed `messageQueue` channel would panic. A `defer recover()` in each goroutine catches this and logs a warning instead of crashing the gateway process.

---

## Agent Binary Update System

### Update Flow

The gateway pushes binary updates to agents via WebSocket. The full flow:

1. Admin triggers update via `POST /api/v1/admin/agents/{id}/binary-update` (single) or `POST /api/v1/admin/agents/binary-update` (bulk)
2. Gateway computes SHA256 checksum of the local agent binary and sends `agent_binary_update` WebSocket message
3. Agent downloads the binary over HTTPS, verifies checksum and file size
4. Agent backs up the current binary to `{path}.previous`
5. Atomic rename of new binary into place
6. Agent creates an update marker file (`{path}.update-marker`) with timestamp
7. Agent calls `os.Exit(0)` -- systemd `Restart=always` brings it back with the new binary

### Automatic Rollback

On every startup, the agent runs `checkAndRollbackAfterCrash()` before any initialization:

1. Check if `{binary}.update-marker` exists and is less than 2 minutes old
2. Check if `{binary}.previous` exists (the backup from step 4 above)
3. If both conditions met: restore the previous binary via `os.Rename`, write a `.rollback-pending` indicator, and exit for systemd restart
4. On the next startup with the old binary, the rollback is reported to the gateway

This catches the case where a new binary crashes immediately after update -- the marker file is still fresh, the previous backup exists, so the agent reverts automatically.

### Post-Update Health Check

After a successful update and reconnection, the agent runs `postUpdateHealthCheck()`:

1. Wait 10 seconds for services to stabilize
2. Run 4 health checks: config readable, WebSocket connected, WireGuard interfaces up, systemd service active
3. Send `agent_binary_update_health` message to gateway with state `healthy` or `degraded` plus individual check results
4. Wait 30 seconds, then remove the update marker (confirming health)

The gateway tracks this via `checkAndCompleteBinaryUpdate()`:
- On agent reconnect with correct version: transition to `awaiting_health` state
- On health message received: transition to `completed` with health details
- 60-second timeout: transition to `completed_no_health_check` (warning state)
- On rollback message: mark update as `rollback` (failed state)

### Error Response Consistency

All gateway API endpoints use the centralized `respondWithError()` helper (defined in `network_access_api_routes_core.go`). The unified format is:

```json
{
  "success": false,
  "message": "Human-readable description",
  "error": "technical error detail (optional)"
}
```

This ensures CORS headers are always set (via `respondWithJSON()` which sets `Content-Type: application/json`) and clients can rely on a single error format across all 300+ endpoints.

---

## Disk Cleanup Service

The disk cleanup service prevents disk exhaustion by automatically cleaning old log files and deployment artifacts.

**Source files:**
- `cmd/gateway/disk_cleanup_service.go` -- Cleanup execution logic
- `cmd/gateway/disk_cleanup_api.go` -- REST API + scheduled cleanup integration
- `cmd/gateway/disk_cleanup_migration.go` -- DB schema migration

**What gets cleaned:**

| Target | Method | Default Retention |
|--------|--------|-------------------|
| Suricata logs (eve.json, fast.log) | `find -mtime +N -delete` | 3 days |
| Suricata stats.log | Truncate if > max size | 500 MB |
| OpenVPN logs | `find -mtime +N -delete` | 7 days |
| PostgreSQL logs | `find -mtime +N -delete` | 7 days |
| Web deploy backups (/var/www/*.backup.*) | Keep N newest, delete rest | 3 backups |

**Scheduling:** Runs automatically after the daily backup in `backup_scheduler.go` via `runScheduledDiskCleanup()`. Can also be triggered manually via `POST /api/v1/settings/disk-cleanup/run-now`.

**Disk monitoring:** `getDiskUsage()` parses `df /` output to return total/used/free/percent. The warning threshold triggers a notification when exceeded.

---

## API Key Authentication

API keys provide stateless authentication for programmatic access. Keys use the format `pvcs_` + 32 hex characters.

**Source files:**
- `cmd/gateway/api_key_service.go` -- Key generation, validation, CRUD
- `cmd/gateway/api_key_api.go` -- REST API handlers
- `cmd/gateway/api_key_migration.go` -- DB schema

**Authentication flow:**
1. Client sends `Authorization: Bearer pvcs_a1b2c3...`
2. `RequireAuthentication()` middleware detects `pvcs_` prefix
3. Key is hashed with SHA-256 and looked up in `api_keys` table
4. If valid (not revoked, not expired): user data loaded via JOIN with `users` table
5. `JWTClaims`-compatible context set for downstream handlers
6. `last_used_at` and `request_count` updated asynchronously

All existing endpoints work automatically with API keys -- no per-endpoint changes needed.

---

## LDAP / Active Directory Sync

The gateway includes a built-in LDAP sync engine that connects to Active Directory or any LDAP-compliant directory server and imports user accounts into the local database.

### Architecture

LDAP sync runs inside the gateway process. No external service is required.

- **Configuration** is stored in the `ldap_config` database table (one row, upserted on save). The bind password is encrypted at rest using AES-256-GCM via the gateway's encryption service.
- **Sync execution** connects to the configured LDAP server, performs a subtree search from the configured base DN, and upserts each matched entry into the `users` table with `ldap_source = true`.
- **Auto-sync** is managed by a background ticker goroutine that fires at the configured interval. It checks `auto_sync_enabled` and `sync_interval_hours` from the stored configuration.
- **Status tracking** records `last_sync_at`, `last_sync_result`, and `last_sync_error` in the configuration row so the UI can display sync health.

### Authentication Flow

When a user with `ldap_source = true` logs in:

1. The `/api/v1/auth/login` handler detects the LDAP flag on the user record.
2. The gateway attempts an LDAP bind with the user's DN and the submitted password.
3. If the bind succeeds, a JWT is issued normally.
4. If the LDAP server is unreachable, the handler falls back to bcrypt verification against the local password hash (if one exists). This covers temporary directory outages without locking users out.
5. If both LDAP bind and bcrypt fail, the login is rejected.
6. Local users and OAuth users with the same email are never converted to LDAP users.

**LDAP as additional auth method**: When the sync encounters an existing user (local or OAuth) whose email matches a directory entry, the existing account is left intact. LDAP is added as an additional authentication method rather than replacing the existing one. The user can then authenticate via any method associated with their account.

### Key Files

| File | Purpose |
|------|---------|
| `ldap_sync_api.go` | HTTP handlers for `/api/v1/settings/ldap`, `/api/v1/settings/ldap/test`, `/api/v1/settings/ldap/sync`, `/api/v1/settings/ldap/status` |
| `ldap_sync_service.go` | LDAP connection, search, user upsert, and auto-sync ticker |
| `ldap_auth.go` | LDAP bind authentication at login time |

### Group Filtering and Role Mapping

- When **group filter** is enabled, only users who are members of the configured group DN are imported.
- Members of the **admin group DN** receive the `admin` role; all others receive the configured default role.
- Group membership is resolved via the `memberOf` attribute on each user entry.

### Role Override Mechanism

The `users` table includes a `role_override` boolean column (default `false`). When an administrator manually changes a synced user's role through the UI, the gateway sets `role_override = true` on that record.

During each sync cycle, the upsert logic checks this flag:
- If `role_override = false`: the user's role is set according to LDAP group membership (admin group -> `admin`, otherwise -> default role).
- If `role_override = true`: the role field is excluded from the upsert. The manually assigned role survives the sync.

This prevents the common problem of an LDAP sync demoting a hand-picked admin who is not a member of the LDAP admin group.

## Digital Twin Autosync

A digital twin links a source interface to a managed clone interface (per protocol) so the clone mirrors the source. The link is stored in the `interface_twins` table (`source_interface_id`, `clone_interface_id`, `protocol`, `autosync`, last-sync status). Convergence is strictly one-directional: source -> clone.

### Clone-Lock Guard

Every mutating interface/peer/client/connection/bypass handler calls `enforceNotManagedTwinClone(ctx, w, protocol, interfaceID)` before applying a change. If the interface is a managed clone the call writes a `409` and the handler returns -- the clone is server-side read-only across all protocols. The autosync engine is exempt: it carries an engine-writer marker in the context (`WithTwinEngineWriter`), which the guard checks first and returns early for, so the engine can write the clone without tripping the lock.

### Event Engine (central wiring)

The guard is also the single propagation trigger. On an allowed source-side mutation (not a clone, not the engine), the same guard call schedules `propagateToTwins(protocol, interfaceID)`. This means there is exactly one wiring point covering every mutation site, with no per-handler sprawl and no risk of a loop -- the engine writes the clone through direct service calls, not HTTP handlers, so it never re-enters the guard.

`propagateToTwins` is debounced per twin (`twinSched`, window from `event_debounce_s`). A burst of changes (e.g. a bulk import) coalesces into a single reconcile. The debounced callback runs `reconcileTwinAddUpdate`, which adds missing entities (via the multi-protocol clone path) and, for WireGuard, syncs matched peers in place. Clone-only entities are detected and flagged as drift.

### Backstop Worker

`TwinBackstopWorker` is a periodic safety-net for twins the event path missed (a gateway restart mid-debounce, a failed reconcile, an external DB change). It is stale-only (a twin reconciled within the backstop interval is skipped), bounded (`max_per_tick`), and never overlaps a twin already in flight -- the `twinReconcileGate` makes a concurrently-reconciling twin a no-op, so the worker holds no gate itself. It stays resident even when disabled so a re-enable needs no restart.

### Delete Propagation

Source deletions propagate to the clone, but only from the backstop (never the bursty event path), and only after a clone-only entity has been observed for `delete_confirm_passes` consecutive backstop ticks -- genuinely time-separated confirmations. Removal reuses the existing, tested per-protocol delete handlers (`HandleDeletePeer`, `HandleDeleteOpenVPNClient`, `HandleDeleteIPSecConnection`) invoked in-process under engine-writer context, including the agent-side teardown. In-flight (`pending_deletion`) entities are excluded from detection for WireGuard/OpenVPN so an in-flight delete is never re-issued; IPSec deletes synchronously and needs no exclusion. Re-invocation is idempotent on all three.

### Settings

Tunables live in the single-row `twin_autosync_settings` table (migration 137) and are read with a short cache and code-default fallback. An environment kill-switch (`PRIVYCS_TWIN_AUTOSYNC_ENABLED`, `PRIVYCS_TWIN_BACKSTOP_ENABLED`) can hard-disable either subsystem without DB access; an env override can only turn a subsystem off, never on.

### Key Files

| File | Purpose |
|------|---------|
| `interface_twins_repo.go` | `interface_twins` CRUD, clone-lock guard, `twinInfoFor`, engine-writer context |
| `interface_twin_api.go` | Create-twin (clone job) and marry-existing (`/link`) handlers |
| `interface_twin_lifecycle_api.go` | `/unlink`, `/autosync`, `/status` handlers |
| `interface_twin_settings_api.go` | `GET`/`PUT /api/v1/interfaces/twin/settings` |
| `twin_autosync.go` | Event dispatch, debouncer, reconcile, in-process delete invoke, reconcile gate |
| `twin_backstop_worker.go` | Periodic stale-only backstop reconcile worker |
| `twin_autosync_settings.go` | Settings struct, cache, clamp, env overrides |
