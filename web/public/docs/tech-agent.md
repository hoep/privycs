# Agent Internals

Comprehensive technical reference for the Privycs agent binary, covering startup, collectors, command handling, execution patterns, and VPN protocol handlers.

---

## Startup Flow

```mermaid
graph TD
    Start["main()"] --> Config["Load Config"]
    Config --> Log["Init Logging"]
    Log --> Create["Create Agent"]
    Create --> WS["Start WebSocket"]
    WS --> Mon["Start Monitoring"]
    Mon --> Sec["Start Security Reporters"]
    Sec --> CS["CrowdSec 5min"]
    Sec --> Sur["Suricata realtime"]
    Sec --> SecM["Security 10s"]
    Sec --> WGK["WG Kernel 5s"]
    Sec --> Shield["Shield 30s"]
    Sec --> Posture["Posture 5min"]
    Sec --> Traffic["Traffic 60s"]
    CS --> Wait["Wait SIGINT/SIGTERM"]
    Sur --> Wait
    SecM --> Wait
    WGK --> Wait
    Shield --> Wait
    Posture --> Wait
    Traffic --> Wait
    Wait --> Shutdown["Graceful Shutdown"]
```

The agent binary (`cmd/agent/main.go`) follows a deterministic initialization sequence:

1. **`main()` entry point**
   - Prints version string and build number to stdout
   - Loads configuration from JSON file (command-line path or default `/etc/privycs/agent.json`)
   - Config fields: `serverID`, `location`, `apiPort`, `gatewayHost`, `gatewayPort`, `token`

2. **Initialize logging system**
   - Structured JSON logging via standard library
   - Log level configurable at runtime via gateway command

3. **Create Agent via `NewAgentWithPorts()`**
   - **VPN Manager**: `vpn.NewAgentVPNManager()` -- multi-protocol lifecycle manager for WireGuard, OpenVPN, and IPSec interfaces
   - **WebSocket Agent**: `initWebSocketAgent()` -- persistent TLS connection to gateway for bidirectional communication
   - **Metrics Collector**: `initWSMetricsCollector()` -- system and VPN telemetry collection engine
   - **WireGuard Monitor**: `initWireGuardMonitor()` -- filesystem and kernel-level config change tracking
   - **Security Services**: container struct for all security reporters (CrowdSec, Suricata, posture, traffic flow, shield)

4. **`agent.Start(ctx)`**
   - Initialize VPN manager (discovers existing interfaces on disk)
   - Start WebSocket connection sequence:
     - TCP+TLS connect to gateway
     - Send authentication message (agent_id, location, token, version, build_number)
     - Wait for `authenticated:true` response (10s timeout)
     - Start message handler goroutine (routes inbound messages to command handlers)
     - Trigger route discovery (sends current routing table to gateway)
   - Start monitoring services:
     - System metrics collector (30s interval)
     - VPN metrics collector (60s interval)
     - Latency monitor (30s interval)
     - WireGuard config monitor (filesystem watcher)
   - Start security reporters:
     - CrowdSec reporter (5min interval)
     - Suricata reporter (real-time EVE log tail)
     - Security metrics collector (10s interval)
     - WireGuard kernel monitor (5s interval)
     - Shield metrics collector (30s interval)
     - Posture collector (5min interval)
     - Traffic flow collector (60s interval)

5. **Wait for SIGINT/SIGTERM**
   - OS signal channel blocks main goroutine

6. **Graceful shutdown**
   - Cancel root context (propagates to all goroutines)
   - Stop security reporters
   - Stop monitoring services
   - Close WebSocket connection
   - Stop VPN manager
   - 30-second shutdown timeout
   - 3-second failsafe `os.Exit(0)` to prevent zombie processes

---

## Collectors

### System Metrics Collector (`system_metrics_collector.go`)

- **Interval**: 30 seconds (configurable via gateway command)
- **Message type**: `system_metrics`
- **Data sources**: `/proc/stat`, `/proc/meminfo`, `/proc/net/dev`, `/proc/loadavg`, syscalls

**Collected fields:**

| Field | Source | Notes |
|-------|--------|-------|
| CPU usage % | `/proc/stat` | Calculated from delta of user+nice+system+irq+softirq vs idle+iowait between samples |
| Memory total | `/proc/meminfo` MemTotal | Bytes |
| Memory used | `/proc/meminfo` | MemTotal - MemAvailable (same calculation as htop/free) |
| Memory available | `/proc/meminfo` MemAvailable | Bytes |
| Disk usage | `syscall.Statfs("/")` | Total, used, available, usage percentage |
| Load average | `/proc/loadavg` | 1-minute, 5-minute, 15-minute |
| Swap usage | `/proc/meminfo` SwapTotal/SwapFree | Total and used |
| IO bytes | `/proc/diskstats` | Read and write bytes |
| Process count | `/proc/loadavg` | Running/total field |
| Uptime | `/proc/uptime` | Seconds since boot |
| OS name/version | `/etc/os-release` | PRETTY_NAME |
| Kernel version | `uname -r` | Via syscall |
| Architecture | `runtime.GOARCH` | Compile-time value |
| Network interfaces | `/proc/net/dev` | Per-interface RX/TX bytes, packets, errors, drops |

### VPN Metrics Collector (`vpn_metrics_collector.go`)

- **Interval**: 60 seconds (configurable via gateway command)
- **Message type**: `vpn_comprehensive`
- **Data sources**: `wg show all`, namespace inspection, `/proc/net/snmp`, interface MTU

**Collected fields:**

| Category | Details |
|----------|---------|
| WireGuard interfaces | All interfaces via `wg show all` (root namespace + all network namespaces) |
| Per-interface stats | Interface name, listen port, public key, transfer RX/TX bytes |
| Per-peer data | Connected status, endpoint address, allowed IPs, last handshake timestamp, bytes sent/received |
| Namespace latencies | Synchronized ICMP pings to namespace gateways, 10-second timeout per ping |
| Config change detection | Tracks file modification timestamps for `/etc/wireguard/*.conf` |
| Fragmentation stats | IP reassembly counters from `/proc/net/snmp` (ReasmReqds, ReasmFails, FragCreates) |
| MTU values | Per-interface MTU from netlink or `/sys/class/net/*/mtu` |

**Important implementation detail**: Latency measurements are collected synchronously BEFORE interface metrics. This ensures timing consistency -- if latency collection takes longer than expected, it does not skew the interface metric timestamps.

### WireGuard Kernel Monitor (`wireguard_kernel_monitor.go`)

- **Interval**: 5 seconds
- **Events emitted**: `peer_connected`, `peer_disconnected`
- **Data source**: `dmesg` kernel ring buffer

Parses kernel log output using 15+ compiled regex patterns to detect WireGuard state transitions:

| Kernel Message Pattern | Detected State | Certainty |
|------------------------|----------------|-----------|
| `Keypair X created for peer Y` | CONNECTED | Definitive |
| `Receiving handshake response from peer` | CONNECTING | Probable |
| `Receiving keepalive packet from peer` | ALIVE | Definitive |
| `Sending handshake initiation to peer` | CONNECTING | Informational |
| `Handshake did not complete after 5 seconds` | UNSTABLE | Warning |
| `Giving up` (after 20 attempts) | DISCONNECTED | Definitive |

**Performance advantage**: Connection detection in approximately 5 seconds, compared to approximately 180 seconds when relying on handshake timeout polling (checking if `latest handshake` exceeds threshold).

### CrowdSec Reporter (`crowdsec_reporter.go`)

- **Interval**: 5 minutes (configurable at runtime via gateway config channel)
- **Message types**: `crowdsec_metrics`, `crowdsec_alerts`, `crowdsec_decision`
- **Data sources**: `cscli metrics`, `cscli decisions list`, HTTP scrape of Prometheus endpoint at `127.0.0.1:6060/metrics`

**Behavior details:**
- Maintains an in-memory `known-decisions` map to avoid reporting the same decision multiple times
- Gateway can update the collection interval at runtime via a buffered configuration channel
- Prometheus scrape extracts: total decisions, active bans, parsers metrics, acquisition metrics
- Decisions include: IP/range, scenario (e.g., `crowdsecurity/ssh-bf`), duration, origin

### Suricata Reporter (`suricata_reporter.go`)

- **Interval**: Real-time (continuous file tail, not periodic polling)
- **Message type**: `suricata_alerts`
- **Data source**: `/var/log/suricata/eve.json`

**Behavior details:**
- Tails the EVE JSON log file continuously using file seek and inotify
- Parses newline-delimited JSON objects
- Batches alerts: sends when batch reaches 10 alerts OR after 5-second flush timeout (whichever comes first)
- Persists file read position to `/var/lib/privycs/suricata_eve_position` for resume on agent restart
- Handles log rotation (detects inode change, reopens file from beginning)

### Security Metrics Collector (`security_metrics_collector.go`)

- **Interval**: 10 seconds
- **Message type**: `security_metrics`
- **Purpose**: Unified view of CrowdSec and Suricata operational health

**Collected fields:**
- CrowdSec service status (via `systemctl is-active crowdsec`)
- CrowdSec Prometheus metrics scrape (active decisions, total alerts)
- Suricata service status (via `systemctl is-active suricata`)
- Suricata operational stats (uptime, packets processed)
- Combined alert rates and event counts

### IPSec SA Monitor (`ipsec_sa_monitor.go`)

- **Interval**: 10 seconds
- **Events emitted**: `ipsec_client_connected`, `ipsec_client_disconnected`
- **Data source**: `swanctl --list-sas`

**Disconnect detection algorithm:**
- Polls `swanctl --list-sas` every 10 seconds
- Compares current SA list with previous snapshot
- A peer is reported as disconnected only after 3 consecutive poll misses (30 seconds total)
- This poll-count-based approach prevents false positives from transient `swanctl` command hiccups or brief IKE rekeying gaps

### Shield Metrics Collector (`shield_metrics_collector.go`)

- **Interval**: 30 seconds (configurable via gateway command)
- **Message type**: `overlay_shield_metrics`
- **Scope**: Only active `overlay_clients` interfaces

**Per overlay peer fields:**

| Field | Source |
|-------|--------|
| Peer name | WireGuard config |
| Public key | `wg show` |
| Interface name | Network namespace |
| Client endpoint IP | Parsed from `wg show` endpoint, GeoIP resolved |
| Exit point info | Overlay exit node details |
| Latency (ms) | Cached namespace ICMP pings |
| Bandwidth (Mbps) | Calculated from transfer delta over interval |
| Packet loss (%) | ICMP ping loss percentage |
| Transfer RX/TX | Cumulative bytes from `wg show` |
| Connection status | Derived from last handshake age |

### Posture Collector (`posture_collector.go`)

- **Interval**: 5 minutes (configurable via gateway command)
- **Message type**: `posture_report`

**Collected posture fields (15+):**

| Field | Method |
|-------|--------|
| OS name and version | `/etc/os-release` |
| Kernel version | `uname -r` |
| Hostname | `hostname` command (execCommandWithoutSudo) |
| Uptime | `/proc/uptime` |
| Agent version | Compiled-in constant |
| Firewall status | iptables rule count + `ufw status` |
| Disk encryption | `lsblk` CRYPTO_BACKEND column |
| Antivirus | `systemctl is-active` for clamav-daemon and crowdsec |
| CrowdSec installed | `which crowdsec` or `/usr/sbin/crowdsec` |
| Suricata installed | `which suricata` or `/usr/sbin/suricata` |
| WireGuard installed | `which wg` or `/usr/sbin/wg` |
| OpenVPN installed | `which openvpn` or `/usr/sbin/openvpn` |
| strongSwan installed | `which swanctl` or `/usr/sbin/swanctl` |
| Auto-updates | `systemctl is-active unattended-upgrades` |
| Open ports | `ss -tlnp` summary |

**Implementation note**: `isCommandAvailable()` checks both `which` AND a hardcoded `/usr/sbin/` fallback path. This is necessary because the agent runs as user `privycs`, and `/usr/sbin/` is often not in non-root user PATH.

**Enforcement**: `handlePostureEnforcement()` receives enforcement rules from the gateway and applies iptables block/quarantine rules with comment tags (e.g., `privycs-posture-block`) for later identification and cleanup.

### Traffic Flow Collector (`traffic_flow_collector.go`)

- **Interval**: 60 seconds
- **Message type**: `traffic_flow_report`
- **Data source**: `conntrack -L -o extended` (CLI tool)

**Implementation details:**
- Uses the `conntrack` CLI tool, NOT `/proc/net/nf_conntrack` (which does not exist on modern kernels with conntrack-tools)
- Auto-enables `nf_conntrack_acct=1` via sysctl for byte counter support
- `normalizeIP()` strips `::ffff:` prefix from IPv4-mapped IPv6 addresses
- `isVPNPrivateIP()` filters to `10.x.x.x` addresses (VPN traffic only)
- Aggregates flows by tuple: (protocol, source_ip, destination_ip, destination_port)
- Reports: packet counts, byte counts, connection state, protocol breakdown

### Latency Monitor (`websocket_latency_monitor.go`)

- **Interval**: 30 seconds (configurable)
- **Message type**: `site_latency`
- **Method**: ICMP ping to gateway hostname

**Reported fields:**
- `latency_ms`: Current round-trip time
- `min_ms`, `max_ms`, `avg_ms`: Running statistics
- `jitter_ms`: Variation in latency
- `packet_loss_percent`: Loss rate over measurement window
- `measurement_success`: Boolean indicating if ping succeeded

### OpenVPN Metrics (`openvpn_metrics_collector.go`)

- **Interval**: 30 seconds
- **Data source**: OpenVPN management interface (TCP connection, port 7505+)

**Per-client fields:**
- Common name (from certificate)
- Real address (client source IP:port)
- Virtual address (assigned VPN IP)
- Connection time (Unix timestamp)
- Bytes received / bytes sent

**Event detection**: Compares current client list snapshot with previous snapshot to detect connect and disconnect events. Emits `openvpn_client_connect` and `openvpn_client_disconnect` messages.

---

## Command Handler (`websocket_agent_commands.go`)

The command handler routes incoming gateway messages to specific handler functions based on the `type` field:

| Command | Handler Function | Purpose |
|---------|------------------|---------|
| `restart_service` | `restartService()` | Restart a named system service via systemctl |
| `get_status` | `getStatus()` | Return agent status report (uptime, version, services) |
| `update_config` | `updateConfig()` | Update agent runtime configuration |
| `update_wireguard_config` | `updateWireguardConfig()` | Write .conf file and restart WireGuard interface |
| `add_wireguard_peer` | `addWireguardPeer()` | Add peer to interface config file |
| `peer.add` | `addPeerToInterface()` | Add peer via live `wg set` (no restart) |
| `delete_peer` | `deletePeerFromInterface()` | Remove peer via `wg set` + config update |
| `start_wireguard_interface` | `startWireguardInterface()` | `wg-quick up` |
| `stop_wireguard_interface` | `stopWireguardInterface()` | `wg-quick down` |
| `restart_wireguard_interface` | `restartWireguardInterface()` | Down then up |
| `delete_wireguard_interface` | `deleteWireguardInterface()` | Down + remove .conf + remove systemd |
| `generate_wireguard_keypair` | `generateWireguardKeypair()` | Generate private/public key pair via `wg genkey` |
| `crowdsec_block_ip` | `crowdsecBlockIP()` | Add IP to CrowdSec decisions |
| `crowdsec_unblock_ip` | `crowdsecUnblockIP()` | Remove IP from CrowdSec decisions |
| `crowdsec_deploy` | `crowdsecDeploy()` | Install CrowdSec (7-step process with progress streaming) |
| `suricata_*` | Various handlers | Suricata install, start, stop, config, rules operations |
| `overlay_configure` | `overlayConfigureCommand()` | Configure overlay network namespace routing |
| `detect_public_ip` | `detectPublicIP()` | Detect and report agent public IP address |

---

## Exec Helper Pattern (`exec_helper.go`)

All system command execution is centralized through helper functions that handle privilege escalation and error management:

### `execCommand(name, args...)`
Auto-prepends `sudo` to every command invocation. The agent runs as user `privycs`, so most system operations require privilege escalation.

**Critical warning**: NEVER pass `"sudo"` as the first argument. This causes a double-sudo bug (`sudo sudo wg show`) which fails silently or produces unexpected behavior.

### `execCommandContext(ctx, name, args...)`
Context-aware variant. Supports cancellation via context deadline or cancellation signal. Used for long-running operations that must respect shutdown signals.

### `execCommandWithoutSudo(name, args...)`
For commands that do not require root privileges: `which`, `hostname`, `uname`, etc.

### `writeFileWithSudo(path, data, perm)`
Three-step atomic write:
1. Write content to a temporary file in `/tmp/`
2. `sudo mv` the temp file to the target path
3. `sudo chmod` to set the desired permissions

### `readFileWithSudo(path)`
Uses `sudo cat` to read files owned by root (e.g., `/etc/wireguard/*.conf`).

### `mkdirWithSudo(path, perm)`
Creates directory with `sudo mkdir -p` followed by `sudo chmod`.

### `aptCommand(args...)`
Wraps `execCommand("apt-get", args...)` with `DEBIAN_FRONTEND=noninteractive` environment variable to prevent interactive prompts during package installation.

---

## VPN Protocol Handlers

### WireGuard

| Operation | Method | Restart Required |
|-----------|--------|------------------|
| Add peer | `wg set <iface> peer <pubkey> allowed-ips <ips>` | No |
| Remove peer | `wg set <iface> peer <pubkey> remove` | No |
| Interface up | `wg-quick up <iface>` | N/A (creates) |
| Interface down | `wg-quick down <iface>` | N/A (destroys) |
| Persist on boot | `systemctl enable wg-quick@<iface>` | No |
| Config sync | Write to `/etc/wireguard/<iface>.conf` | Yes (down+up) |

Config sync via `wireguard_interface_sync` message carries the full interface configuration with encrypted private keys (AES-256-GCM, decrypted agent-side).

### OpenVPN

| Operation | Method |
|-----------|--------|
| Start/stop | `systemctl start/stop openvpn-server@<iface>` |
| Client management | TCP management interface (port 7505+) |
| Config generation | Template-based `.conf` generation from gateway specification |
| PKI | Certificate generation, revocation, CRL update via `easyrsa` or Go crypto |

### IPSec (strongSwan)

| Operation | Method |
|-----------|--------|
| Load config | `swanctl --load-all` |
| Initiate SA | `swanctl --initiate --child <name>` |
| Terminate SA | `swanctl --terminate --child <name>` |
| Deploy cert | Write to `swanctl/x509/`, `swanctl/x509ca/`, `swanctl/private/` |
| Status | `swanctl --list-sas`, `swanctl --list-conns` |

**Routing fix**: `set_mark_in = 0x1/0xffffffff` in swanctl.conf child SA configuration. This sets `XFRMA_OUTPUT_MARK` on xfrm-decapsulated packets. The non-zero mask triggers `skb_dst_drop()` in the kernel, forcing a fresh FIB (routing table) lookup instead of using the cached route from the original packet. This ensures source-based `ip rule` entries work correctly for overlay routing.

---

## Domain Routing Pipeline

The agent owns the kernel-level enforcement of domain-based routing
rules pushed from the gateway. The pipeline has four cooperating
pieces:

1. **Sync handler** (`websocket_agent_domain_routing.go`) — receives
   the gateway's `domain_routing_sync` message, serialises concurrent
   syncs through a mutex, and writes the rule set to local state.
2. **Resolver loop** — resolves each domain pattern's A and AAAA
   records every 60 seconds. Hits a small in-process cache to avoid
   re-resolving stable hosts on every tick.
3. **Bridge** (`domain_routing_bridge.go`) — installs `iptables`
   DNAT and `ip rule` entries for each resolved IP, mapping them to
   the target interface's routing table. Bridge-generated rules are
   tagged so periodic syncs preserve them across reconciliations.
4. **Learned-IPs persistence** — the union of every IP ever resolved
   by the bridge is written to disk and reloaded on agent startup.
   This means a rebooting agent restores its routing rules
   immediately at start-up, instead of waiting for the next 60-second
   resolver cycle to repopulate the table.

### DNS hardening installed alongside the rules

When the bridge runs, it also installs a DNS firewall protection
layer in the INPUT chain so the gateway's resolver does not
accidentally become an open recursive resolver on the public
internet:

- `ACCEPT` from `127.0.0.0/8` and `10.0.0.0/8` on UDP/TCP 53.
- `DROP` everything else.

The protection is re-applied on every domain-routing sync, so
manual `iptables` flushes are restored automatically. IPv6 is
covered by the parallel `ip6tables` chain.

### iOS `_dns.resolver.arpa` blocking

iOS clients that probe `_dns.resolver.arpa` (RFC 9462) for upstream
DoH/DoQ discovery would otherwise auto-upgrade their DNS to the
upstream resolver, bypassing the VPN's DNS configuration. The
agent installs an explicit dnsmasq response that returns NXDOMAIN
for that name so the auto-upgrade path is short-circuited.

---

## DNS Bypass Enforcement (`dns_enforcement.go`)

Available since v0.8.3.0. Per-agent iptables enforcement that drops
forwarded VPN-client traffic which would otherwise bypass the
gateway-pushed DNS server via DoT or DoH. Implemented entirely on the
agent — the gateway just sends a mode string in the periodic
`system_config` message and the agent (re-)builds the firewall state
to match.

### Components

- **iptables chain** `PRIVYCS_DNS_ENFORCE` in `filter`/`FORWARD`.
  Inserted at position 1 of `FORWARD` so it runs before access-control
  and overlay-routing rules.
- **ipset** `PRIVYCS_PUBLIC_DOH_IPS` (`hash:ip family inet`) and
  `PRIVYCS_PUBLIC_DOH_IPS_V6` (`family inet6`). Hardcoded curation of
  ~22 v4 and ~10 v6 IPs covering Cloudflare, Google, Quad9, OpenDNS,
  AdGuard public, AliDNS, NextDNS, ControlD, CleanBrowsing, Comodo,
  Verisign. Update by code review; the IPs are stable across years.
- **Mirror in `ip6tables`** with the v6 ipset. v6 failure is
  non-fatal — v4 enforcement remains active on dual-stack-less hosts.

### Modes and Rules

| Mode | iptables effect |
|---|---|
| `off` | Chain flushed, FORWARD jump removed. ipsets persist for fast re-enable. |
| `block_bypass` | Four DROP rules in chain: TCP/853, UDP/853, TCP/443 with `--match-set <set> dst`, UDP/443 with `--match-set <set> dst`. |
| `force_via_redirect` | Currently same as `block_bypass`. Each VPN-client subnet already has its own per-pool DNAT rule (UDP/53 → agent's DNS) installed by the routing layer, so the broader catch-all DNAT would be redundant today. The mode is kept distinct for forward compatibility. |

### Apply Path

1. Gateway loads `dns_enforcement_mode`, `dns_ipv4_primary`,
   `dns_ipv6_primary` from `agent_configurations` and includes them in
   the next `system_config` WebSocket message
   (`websocket_auth_handler.go::sendSystemConfig`).
2. Agent's `handleSystemConfig` reads the three fields and calls
   `applyDNSEnforcement(mode, dnsV4, dnsV6)` (in
   `dns_enforcement.go`).
3. `applyDNSEnforcement`:
   - Calls `tearDownDNSEnforcement` if mode is `off`. Removes the
     FORWARD jump and flushes the chain. ipsets stay populated.
   - For non-`off` modes, calls `ensureDoHIPSet(false)` and
     `ensureDoHIPSet(true)`. `ipset restore` does an atomic
     create-or-flush + bulk add so a partial rebuild can never leave
     half the set live.
   - Calls `rebuildDNSEnforceChain(false)` and
     `rebuildDNSEnforceChain(true)`. Each idempotently `-N`'s the
     chain (ignoring "Chain already exists"), `-F`'s it, and adds
     four DROP rules with `-m comment` annotations.
   - Calls `ensureDNSEnforceJump` for v4 and v6 to insert the
     FORWARD→PRIVYCS_DNS_ENFORCE jump if missing.

The whole apply takes about 30–80 ms in practice.

### Why FORWARD and Not OUTPUT

FORWARD only sees forwarded traffic — VPN clients routed through the
gateway. The gateway's own outbound (CrowdSec talking to its hub via
DoH, the agent's own resolver lookups, system services) goes through
OUTPUT and is never inspected by `PRIVYCS_DNS_ENFORCE`. That keeps
the enforcement scoped to clients without breaking the gateway's
ability to reach external services.

### Verification

Operator-facing:

```
sudo iptables -L PRIVYCS_DNS_ENFORCE -n -v
```

Each DROP row shows current packet/byte counters. Increasing counters
mean clients are actively attempting bypass and being blocked.

ipset content:

```
sudo ipset list PRIVYCS_PUBLIC_DOH_IPS
sudo ipset list PRIVYCS_PUBLIC_DOH_IPS_V6
```

### Coverage Trade-off

Curated IP set covers the open-source / well-known public DoH
operators. Apps that hardcode their own DoH endpoint behind general
Cloudflare 443 infrastructure (some chat apps with non-standard
endpoints, plus future resistant-discovery mechanisms that pick a
non-public IP per-session) can still escape. Closing that gap requires
SNI inspection on outbound TLS, which is out of scope for this
release; the layer-4 ipset block was prioritised because it doesn't
need TLS-MITM ergonomics.

---

## WebSocket Connection Details

| Parameter | Value |
|-----------|-------|
| TLS version | 1.3 minimum |
| Send buffer | 64 KB |
| Receive buffer | 64 KB |
| Agent ping interval | 20 seconds |
| Pong wait timeout | 45 seconds (agent read deadline) |
| Handshake timeout | 10 seconds |
| Auth timeout | 10 seconds |
| Reconnect strategy | Exponential backoff with jitter |

**Authentication sequence:**
1. Agent sends `{"type":"auth", "data":{"agent_id":"...", "location":"...", "token":"...", "version":"...", "build_number":"..."}}`
2. Gateway validates token against database
3. Gateway responds `{"type":"auth", "data":{"authenticated":true, "agent_id":"...", "message":"..."}}`
4. On success, agent starts message handler loop and sends initial `route_discovery`
5. On failure (timeout or `authenticated:false`), agent enters reconnect backoff

**Connection lifecycle:**
- Agent sends WebSocket ping frames every 20 seconds
- Gateway sends WebSocket ping frames every 60 seconds
- If no pong received within 45 seconds, connection is considered dead
- On disconnect, agent cleans up and enters exponential backoff reconnect loop
- Gateway updates `agent_last_seen` timestamp on every received message (not just heartbeats)

---

## Self-Update and Rollback

### Binary Update

The agent receives `agent_binary_update` messages from the gateway containing a download URL, expected checksum, and file size. The update sequence:

1. Download new binary to a temp file on the same filesystem
2. Verify SHA256 checksum and file size
3. Back up current binary to `{path}.previous`
4. Atomic rename of new binary into place (same filesystem guarantees atomicity)
5. Create `{path}.update-marker` with timestamp
6. `os.Exit(0)` -- systemd restarts with the new binary

### Crash Rollback

On every startup, before any initialization, the agent checks for a recent crash after update:

- If `{binary}.update-marker` exists and is < 2 minutes old, AND `{binary}.previous` exists: the agent just crashed after an update
- The previous binary is restored and the agent exits for restart
- A `.rollback-pending` file signals the next startup to report the rollback to the gateway

### Post-Update Health Check

After reconnecting with a new version, the agent waits 10 seconds then runs health checks:

| Check | What it verifies |
|-------|-----------------|
| Config | Agent configuration file is readable |
| WebSocket | Connection to gateway is active |
| WireGuard | At least one WireGuard interface is up (if any configured) |
| systemd | The privycs-agent service is in active state |

Results are sent to the gateway as `agent_binary_update_health` with state `healthy`, `degraded`, or `rollback`. The update marker is removed after 30 seconds of healthy operation.

---

## Performance Profile Sync

On every startup, the agent reads `/proc/sys/fs/file-max` and synchronizes systemd `LimitNOFILE` for all Privycs services via drop-in override files at `/etc/systemd/system/{service}.service.d/fd-limit.conf`. This ensures that kernel-level file descriptor limits set by sysctl performance profiles are also applied as per-process limits in systemd.

The sync also runs reactively whenever a performance profile change is applied via the UI.
