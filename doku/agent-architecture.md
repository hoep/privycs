# Agent Architecture

[Back to Index](README.md) | [Architecture](architecture.md) | [WebSocket Reference](websocket-reference.md)

---

## Overview

The Privycs agent is a single Go binary (`cmd/agent/`) that runs on each VPN site. It connects to the gateway via persistent TLS WebSocket, manages local VPN infrastructure, collects metrics, and enforces security policies.

---

## Startup Flow

```
main()
  |-- Load config from JSON (serverID, location, apiPort)
  |-- Initialize logging
  |-- Create Agent via NewAgentWithPorts()
  |     |-- VPN Manager (multi-protocol lifecycle)
  |     |-- WebSocket Agent (gateway communication)
  |     |-- Metrics Collector (system/VPN metrics)
  |     |-- WireGuard Monitor (config tracking)
  |     |-- Security Services Container
  |
  |-- Start Agent
  |     |-- Initialize VPN manager
  |     |-- Start WebSocket services
  |     |     |-- Connect to gateway
  |     |     |-- Authenticate (agent_id, location, token, version)
  |     |     |-- Start message handler goroutine
  |     |     |-- Initiate route discovery
  |     |-- Start monitoring services
  |     |     |-- System metrics ticker (30s)
  |     |     |-- VPN metrics ticker (60s)
  |     |     |-- Latency monitor
  |     |     |-- WireGuard config monitor
  |     |-- Start security reporters
  |           |-- CrowdSec reporter (5min)
  |           |-- Suricata reporter (real-time)
  |           |-- Security metrics (10s)
  |           |-- WireGuard kernel monitor (5s)
  |           |-- Shield metrics (30s)
  |           |-- Posture collector (5min)
  |           |-- Traffic flow collector (60s)
  |
  |-- Wait for signal (SIGINT / SIGTERM)
  |-- Graceful shutdown (30s timeout + 3s failsafe)
```

---

## Collectors

### System Metrics Collector

**File**: `cmd/agent/system_metrics_collector.go`
**Interval**: 30s (configurable)
**Message Type**: `system_metrics`

**Collected Data:**
| Metric | Source |
|--------|--------|
| CPU Usage % | `/proc/stat` calculation |
| CPU Cores/Threads | `/proc/cpuinfo` |
| CPU Model | `/proc/cpuinfo` |
| Memory Total/Used/Available | `/proc/meminfo` |
| Memory Usage % | Calculated (same as htop/free) |
| Disk Usage % | `disk.Usage("/")` |
| Disk Total/Used GB | `disk.Usage("/")` |
| Load Average 1/5/15m | `/proc/loadavg` |
| Swap Usage | `/proc/meminfo` |
| IO Read/Write Bytes | `/proc/diskstats` |
| Process Count | `/proc` directory count |
| Uptime (seconds) | `/proc/uptime` |
| OS Name/Version | `lsb_release` / `/etc/os-release` |
| Kernel Version | `uname -r` |
| Architecture | `runtime.GOARCH` |

Also includes per-interface network metrics from `/proc/net/dev`.

---

### VPN Metrics Collector

**File**: `cmd/agent/vpn_metrics_collector.go`
**Interval**: 60s (configurable)
**Message Type**: `vpn_comprehensive`

**Collected Data:**
| Metric | Source |
|--------|--------|
| WireGuard interfaces | `wg show all` |
| Per-interface stats | Transfer RX/TX, peer count |
| Per-peer data | Connected status, endpoint, allowed IPs, last handshake, transfer bytes |
| Namespace latencies | Synchronized ICMP pings (10s timeout) |
| Config file changes | File modification time tracking |
| Fragmentation stats | `/proc/net/snmp` (IP layer) |
| Per-interface MTU | Interface MTU values |

**Important**: Latency measurements are collected synchronously BEFORE interface metrics for timing consistency.

---

### WireGuard Kernel Monitor

**File**: `cmd/agent/wireguard_kernel_monitor.go`
**Interval**: 5s
**Direction**: Agent -> Gateway (events)

Parses `dmesg` output for WireGuard kernel messages, providing near-real-time connection detection.

**Events Detected:**
| Pattern | State | Certainty |
|---------|-------|-----------|
| `Keypair X created for peer Y` | CONNECTED | Definitive |
| `Receiving handshake response` | CONNECTING | High |
| `Receiving keepalive packet` | ALIVE | High |
| `Handshake did not complete after 5s` | UNSTABLE | Warning |
| `Giving up` (20 attempts) | DISCONNECTED | Definitive |
| `Interface created/destroyed` | LIFECYCLE | Definitive |

**Performance**: Detects connections in ~5s vs ~180s with handshake timeout polling.

---

### CrowdSec Reporter

**File**: `cmd/agent/crowdsec_reporter.go`
**Interval**: 5min (configurable)
**Message Types**: `crowdsec_metrics`, `crowdsec_alerts`, `crowdsec_decision`

**Collected Data:**
- Service metrics (CPU, memory, scenario triggers) via `cscli metrics`
- Active decisions via `cscli decisions list`
- Recent alerts from CrowdSec LAPI
- Known-decisions map to avoid duplicate reporting

**Runtime**: Interval updateable via `crowdsec_config` WebSocket message.

---

### Suricata Reporter

**File**: `cmd/agent/suricata_reporter.go`
**Interval**: Real-time (EVE log tailing)
**Message Type**: `suricata_alerts`

**Collection Method:**
- Tail `/var/log/suricata/eve.json` continuously
- Parse newline-delimited JSON alert records
- Batch: 10 alerts per message or 5-second flush
- Position tracking for resume on restart (stored in `/var/lib/privycs/suricata_eve_position`)

---

### Security Metrics Collector

**File**: `cmd/agent/security_metrics_collector.go`
**Interval**: 10s
**Message Type**: `security_metrics`

Unified collector aggregating CrowdSec + Suricata metrics:
| Metric | Source |
|--------|--------|
| CrowdSec service status | `systemctl is-active` |
| CrowdSec metrics | HTTP scrape `http://127.0.0.1:6060/metrics` |
| Suricata service status | `systemctl is-active` |
| Combined alert counts | Aggregated from both |
| Combined event rates | Calculated |

---

### Posture Collector

**File**: `cmd/agent/posture_collector.go`
**Interval**: 5min (configurable)
**Message Type**: `posture_report`

**Collected Data (15+ fields):**
| Field | Collection Method |
|-------|------------------|
| OS Name/Version | `/etc/os-release` or `lsb_release` |
| Kernel Version | `uname -r` |
| Hostname | `hostname` command (without sudo) |
| Uptime | `/proc/uptime` |
| Agent Version | Built-in version constant |
| Firewall Enabled | `iptables -L` rule count + `ufw status` |
| Disk Encryption | `lsblk` CRYPTO_BACKEND check |
| Antivirus Active | `systemctl is-active clamav-daemon crowdsec` |
| CrowdSec Installed | `which cscli` + `/usr/bin/cscli` exists |
| Suricata Installed | `which suricata` + `/usr/sbin/suricata` exists |
| WireGuard Installed | `which wg` + `/usr/bin/wg` exists |
| OpenVPN Installed | `which openvpn` + `/usr/sbin/openvpn` exists |
| strongSwan Installed | `which swanctl` + `/usr/sbin/swanctl` exists |
| Auto-Updates | `systemctl is-active unattended-upgrades` |

**Important**: `isCommandAvailable()` checks both `which` AND `/usr/sbin/` fallback paths, since `which` doesn't find `/usr/sbin/` binaries when running as non-root.

**Enforcement**: When gateway detects violations, it sends `posture_enforcement` with action (warn/block/quarantine). Agent applies iptables rules accordingly via `handlePostureEnforcement()`.

---

### Traffic Flow Collector

**File**: `cmd/agent/traffic_flow_collector.go`
**Interval**: 60s
**Message Type**: `traffic_flow_report`

**Primary Method**: `conntrack -L -o extended` (CLI tool)
- Automatically enables `nf_conntrack_acct=1` sysctl for byte counters
- Parses conntrack extended output format
- `normalizeIP()` strips `::ffff:` IPv4-mapped IPv6 prefix
- `isVPNPrivateIP()` filters to VPN-relevant subnets (10.x.x.x)
- Aggregates by (protocol, src_ip, dst_ip, dst_port)

**Fallback**: `ss -tnpH` if conntrack unavailable (no byte counters).

**Note**: `/proc/net/nf_conntrack` doesn't exist on modern kernels -- must use `conntrack` CLI tool.

---

### Shield Metrics Collector

**File**: `cmd/agent/shield_metrics_collector.go`
**Interval**: 30s (configurable)
**Message Type**: `overlay_shield_metrics`

**Per overlay peer:**
| Metric | Source |
|--------|--------|
| Peer name, public key | `wg show interface` |
| Client endpoint IP | Parsed from WireGuard endpoint |
| GeoIP (country, city, lat/lon) | Resolved from endpoint IP |
| Exit point info | Namespace, country, city, lat/lon |
| Latency (ms) | Cached namespace pings |
| Bandwidth (Mbps) | Transfer rate calculation |
| Packet loss (%) | Calculated from counters |
| Transfer RX/TX | `wg show` transfer bytes |
| Connection status | Last handshake age check |

**Scope**: Only active `overlay_clients` interfaces.

---

### IPSec SA Monitor

**File**: `cmd/agent/ipsec_sa_monitor.go`
**Interval**: 10s
**Message Types**: `ipsec_client_connected`, `ipsec_client_disconnected`

**Method**: Polls `swanctl --list-sas` every 10 seconds, compares with previous state.

**Disconnect Detection**: 3 consecutive poll misses (30 seconds total) before reporting disconnect. This debounce prevents false disconnects from transient `swanctl` hiccups.

---

### Latency Monitor

**File**: `cmd/agent/websocket_latency_monitor.go`
**Interval**: 30s (configurable)
**Message Type**: `site_latency`

**Metrics:**
| Field | Description |
|-------|-------------|
| Latency (ms) | Current ping RTT |
| Min/Max/Avg | Statistical summary |
| Jitter (ms) | Variation in latency |
| Packet Loss % | Lost pings / sent pings |
| Protocol | ICMP |
| Measurement Success | Boolean |

Initial measurement 5 seconds after startup, then periodic.

---

## VPN Protocol Handlers

### WireGuard

**Files**: `cmd/agent/websocket_agent_wireguard.go`, `cmd/agent/infrastructure/wireguard/`

| Operation | Method |
|-----------|--------|
| Create interface | Write .conf, `wg-quick up` |
| Update interface | Modify .conf, restart via `wg-quick down/up` |
| Delete interface | `wg-quick down`, remove .conf |
| Add peer | `wg set` (inline, no restart) |
| Remove peer | `wg set` (inline, no restart) |
| Generate keys | `wg genkey` / `wg pubkey` |
| Config sync | `wireguard_interface_sync` message with encrypted keys |

### OpenVPN

**Files**: `cmd/agent/websocket_agent_openvpn.go`, `cmd/agent/infrastructure/openvpn/`

| Operation | Method |
|-----------|--------|
| Create interface | Generate config, start process |
| Manage clients | OpenVPN management interface (TCP) |
| PKI operations | Certificate generation/revocation |
| Status monitoring | Management interface polling (30s) |

### IPSec/strongSwan

**Files**: `cmd/agent/ipsec_*.go`

| Operation | Method |
|-----------|--------|
| Create connection | Generate swanctl.conf, `swanctl --load-all` |
| Start/stop | `swanctl --initiate` / `--terminate` |
| Certificate loading | Write to swanctl dirs (x509ca/, x509/, private/) |
| SA monitoring | `swanctl --list-sas` polling |
| Metrics | Parse traffic bytes from SA output |

**Key Detail**: `set_mark_in = 0x1/0xffffffff` in swanctl config triggers `skb_dst_drop()` for xfrm-decapsulated packets, forcing fresh FIB lookup for correct source-based routing.

---

## DNS Management

### CoreDNS

**File**: `cmd/agent/coredns_corefile_generator.go`, `cmd/agent/coredns_manager.go`

- Generates Corefile with zone-specific blocks + catch-all
- DoT block on port 853 for iOS DNS override
- Forward plugin in catch-all REQUIRED (shielded clients REDIRECT :53 -> :5353)
- `loop` plugin disabled (false positives with dnsmasq forwarding)
- Adding/removing server blocks requires service restart (reload only handles zone file changes)

### dnsmasq

**Files**: `cmd/agent/websocket_agent_domain_routing.go`, `cmd/agent/service_dns_sync.go`

Configuration files managed:
- `00-privycs-base.conf` - Base config, upstream servers
- `01-block-resolver-arpa.conf` - Block iOS DNS auto-upgrade
- `02-coredns-forwarding.conf` - Forward VPN domains to CoreDNS

---

## Command Execution

### `execCommand()`
Auto-prepends `sudo` -- NEVER pass "sudo" as first argument (double-sudo bug).

### `execCommandWithoutSudo()`
For commands that don't need root: `which`, `hostname`.

### `execCommandContext()`
Context-aware version for cancellable operations.

### `aptCommand()`
Wraps `execCommand("apt-get"...)` with `DEBIAN_FRONTEND=noninteractive` environment variable.

### `writeFileWithSudo()`, `mkdirWithSudo()`
Agent runs as `privycs` user, these helpers write to privileged paths.

### Security Validation
All commands validated via:
- `security.ValidateCommand()` - Whitelist check
- `security.ValidateInterface()` - Interface name validation
- `security.ValidateIPAddress()` - IP format validation
- `security.ValidateArguments()` - Dangerous character detection

---

## WebSocket Communication

### Connection Parameters
| Parameter | Value |
|-----------|-------|
| TLS Version | 1.3+ |
| Buffer Size | 64KB (send and receive) |
| Ping Interval | 20 seconds |
| Pong Wait | 45 seconds |
| Handshake Timeout | 10 seconds |
| Auth Timeout | 10 seconds |
| Reconnect | Exponential backoff |

### Authentication
1. Connect to gateway WebSocket URL
2. Send `auth` message: `{agent_id, location, token, version, build_number}`
3. Await `auth` response with `authenticated: true`
4. Start message handler goroutine
5. Initiate route discovery

### Message Handling
Agent handles 60+ message types routed through `messageHandler()`:
- Configuration pushes (routing, DNS, posture)
- Commands (VPN operations, security tools)
- Status requests (health checks, metrics triggers)

See [WebSocket Reference](websocket-reference.md) for complete message catalog.

---

## Graceful Shutdown

1. Receive SIGINT or SIGTERM
2. Cancel context (signals all goroutines)
3. Stop security services (CrowdSec, Suricata reporters)
4. Stop monitoring services (collectors, monitors)
5. Close WebSocket connection
6. Stop VPN manager
7. 30-second deadline for graceful completion
8. 3-second failsafe exit if still running
