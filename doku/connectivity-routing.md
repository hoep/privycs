# Connectivity & Routing

[Back to Index](README.md) | [Overview](overview.md) | [VPN Management](vpn-management.md) | [API Reference](api-reference.md)

---

## Overview

Privycs provides a comprehensive routing infrastructure that goes beyond simple VPN tunneling. The connectivity layer manages network definitions, routing templates, domain-based routing, overlay multi-hop, service discovery, DNS management, and site-to-site interconnection.

---

## Network Catalog

**Route**: `/connectivity/networks`

Networks are the building blocks of routing configuration. They define named CIDR ranges that can be assigned to interfaces, peers, and routing rules.

### Network Parameters

| Parameter | Description |
|-----------|-------------|
| Name | Human-readable network name |
| CIDR | Network address with prefix (e.g., `10.100.10.0/24`) |
| Description | Optional description |
| Tags | Categorization tags |
| Type | Internal, external, or VPN |

### Network Groups

**Route**: `/connectivity/network-groups`

Networks can be grouped for bulk assignment in routing rules and access control.

---

## Route Templates

**Route**: `/connectivity/templates`

Reusable routing configurations that can be applied to multiple interfaces or agents:

| Parameter | Description |
|-----------|-------------|
| Name | Template name |
| Description | Purpose of this template |
| Routes | List of destination networks with target interface |
| Priority | Route metric/priority |
| Action | Route, block, or redirect |

---

## Agent Groups

**Route**: `/connectivity/groups`

Group agents (sites) for bulk operations:
- Apply routing templates to entire groups
- Bulk configuration changes
- Group-based access control

---

## Route Assignments

**Route**: `/connectivity/assignments`

Assign routing templates to specific agents or agent groups. This is the link between template definitions and actual deployment.

### Assignment Flow
1. Create networks in the catalog
2. Define route templates using those networks
3. Assign templates to agents/groups
4. Gateway pushes `routing_sync` to agents
5. Agents apply routes to kernel routing tables

---

## Domain-Based Routing

**Route**: `/connectivity/domain-routing`

Route traffic to different VPN exits based on the destination domain. This enables geo-routing (e.g., US streaming through US exit, EU banking through EU exit).

### Domain Routing Rule Parameters

| Parameter | Description |
|-----------|-------------|
| Name | Rule name |
| Domain | Domain pattern (e.g., `*.netflix.com`) |
| Target Interface | VPN exit to route through |
| Priority | Rule evaluation order |
| Action | Route, block, or redirect |
| Enabled | Active toggle |
| Layer | Layer 3 (IP) or Layer 7 (DNS) |

### How It Works

1. Gateway pushes `domain_routing_sync` to agents
2. Agent resolves domain patterns to IP addresses via DNS
3. Resolved IPs are added to policy-based routing tables
4. DNS resolution refreshes every 60 seconds (for CDN IP changes)
5. Per-group routing tables (base 500 + group_id) with priority 750

### Domain Routing Test

The system can test domain routing rules before deployment:
- `domain_routing_test` message triggers resolution test on agent
- `domain_routing_test_progress` streams per-domain test results
- `domain_routing_test_response` returns final pass/fail summary

---

## Overlay Multi-Hop Architecture

The overlay system routes client traffic through external VPN providers or self-hosted exit nodes for privacy.

### Architecture

```
Client Device
    |
    | WireGuard Tunnel
    v
Privycs Agent (overlay_clients interface)
    |
    | Policy-Based Routing
    v
Network Namespace (isolated)
    |
    | WireGuard/OpenVPN Tunnel
    v
VPN Provider Exit / Self-Hosted Exit
    |
    | Internet
    v
Destination Server
```

### Key Concepts

**Overlay Providers**: External VPN service connections (Mullvad, ProtonVPN, etc.) imported as WireGuard or OpenVPN configs. Each runs in its own **Linux network namespace** for traffic isolation.

**Overlay Clients Interface**: The WireGuard interface that accepts client connections. Traffic from connected clients is routed through one of the overlay provider namespaces.

**Network Namespace Isolation**: Each overlay exit runs in a separate Linux network namespace (`ip netns`), preventing traffic leakage between exits or to the host network.

### Overlay Provider Management

**Route**: `/overlay/providers`

**Import Methods:**
- WireGuard .conf file import
- OpenVPN .ovpn file import
- Manual configuration

**Provider Parameters:**
| Parameter | Description |
|-----------|-------------|
| Name | Provider/exit name |
| Type | WireGuard or OpenVPN |
| Configuration | Full VPN configuration |
| Country/Location | Geographic location for geo-selection |
| Enabled | Active toggle |

### Client Routing

**Routing Modes:**
- **Full Tunnel**: All client traffic through VPN exit (`0.0.0.0/0`)
- **Split Tunnel**: Only specific networks through VPN exit
- **Bypass Networks**: Networks excluded from VPN routing (e.g., local LAN)

**Bypass Network Management:**
- Per-peer bypass network configuration
- Applied via iptables marking + routing tables
- Updated via `update_bypass_networks` WebSocket message

### Round-Robin Exit Rotation

For clients connected to overlay_clients interfaces with multiple available exits:
- Automatic rotation across exits based on policy
- Triggered via `rotate_round_robin_exit` WebSocket message
- Transparent to connected clients

### Active Shields

**Route**: `/vpn/active-shields`

Visual dashboard showing:
- Geographic map of client-to-exit connections
- Per-exit bandwidth and latency metrics
- Connection health status
- Client endpoint locations (via GeoIP)

Data collected by the Shield Metrics Collector (30s interval).

---

## Service Discovery

**Route**: `/connectivity/services`

Register internal services for automatic DNS resolution and health monitoring.

### Service Parameters

| Parameter | Description |
|-----------|-------------|
| Network | Associated network from catalog |
| Service Name | Display name |
| Protocol | TCP, UDP, HTTP, HTTPS, or gRPC |
| Internal IP | Service IP address |
| Port | Service port (1-65535) |
| DNS Name | Auto-generated FQDN (hostname + domain suffix) |
| Description | Service description |
| Health Check Type | none, tcp_port, http_get, https_get, http_head, icmp_ping |
| Health Check Interval | 15s, 30s, 1m, or 5m |
| Health Check Path | URL path for HTTP checks |
| Tags | Categorization |

### DNS Integration

Registered services get DNS entries pushed to agents via `service_dns_sync`:
- CoreDNS zone files updated for service domains
- dnsmasq forwarding rules for `.privycs.internal` suffix
- VPN clients can resolve services by FQDN

### Health Monitoring

Health checks run per the configured interval:
- **tcp_port**: TCP connection attempt
- **http_get/https_get**: HTTP GET request, expect 2xx
- **http_head**: HTTP HEAD request
- **icmp_ping**: ICMP echo request

Results reported via `service_health_result` WebSocket message.

---

## DNS Management

### CoreDNS

**Role**: Primary DNS server for VPN clients, handling split DNS and service discovery.

**Architecture:**
```
VPN Client DNS Query
    |
    | iptables PREROUTING DNAT (port 53 -> 127.0.0.1:53)
    v
dnsmasq (port 53)
    |
    |-- Internal domains --> CoreDNS (port 5353) --> Zone files
    |
    |-- External domains --> Upstream DNS (AdGuard, Cloudflare, etc.)
    |
    |-- DoT queries (iOS) --> CoreDNS (port 853) --> Forward to dnsmasq
```

**CoreDNS Corefile Blocks:**
- `tls://.:853` - DNS-over-TLS for iOS clients, forwards to dnsmasq (127.0.0.1:53)
- `privycs.vpn:5353` - Zone-specific blocks with `file` plugin for VPN domains
- `.:5353` - Catch-all block forwarding to dnsmasq

**Configuration via WebSocket:**
- `dns_config_sync`: Push zone files and Corefile settings
- `dns_test`: Test domain resolution
- `dns_metrics`: CoreDNS query statistics

### dnsmasq

**Role**: System DNS resolver, forwarding to appropriate upstream.

**Configuration files:**
- `/etc/dnsmasq.d/00-privycs-base.conf` - Base configuration, upstream servers
- `/etc/dnsmasq.d/01-block-resolver-arpa.conf` - Block iOS DNS auto-upgrade
- `/etc/dnsmasq.d/02-coredns-forwarding.conf` - Forward VPN domains to CoreDNS
- `/etc/dnsmasq.d/privycs-services.conf` - Service discovery entries

### DNS Settings

**Route**: `/settings/dns`

| Parameter | Description |
|-----------|-------------|
| Upstream Servers | External DNS resolvers |
| Local Domains | Internal domain suffixes |
| Cache TTL | DNS cache duration |
| Parallel Queries | Query all upstreams simultaneously |
| DNSSEC | Enable DNSSEC validation |

---

## Site-to-Site VPN

**Route**: `/connectivity/site-to-site`

Quick wizard for creating VPN tunnels between sites. See [VPN Management - Site-to-Site Wizard](vpn-management.md#site-to-site-wizard) for full documentation.

### Site-to-Site Tab (Unified Connections)

Also accessible as a tab in `/vpn/unified/connections/site-to-site`.

**Displays:**
- Active S2S links as cards
- Status indicators (connected/deploying/error)
- Link metrics (traffic, latency)
- Quick actions (delete, view details)

---

## NAT Traversal

**Route**: `/settings/nat-traversal`

For WireGuard connections through restrictive NATs/firewalls:

### TCP Tunnel Configuration
When UDP is blocked, traffic can be tunneled over TCP:

| Parameter | Description |
|-----------|-------------|
| Tunnel Name | Identifier |
| Interface | Associated VPN interface |
| Local Host/Port | Local endpoint |
| Remote Host/Port | Remote endpoint |
| Protocol | TCP or other transport |
| Enabled | Active toggle |

Configuration pushed via `tcp_tunnel_config_sync` WebSocket message.

---

## Access Control

### Network Access Rules

**Route**: `/access-control/network-access`

Access control matrix defining which users/groups can access which networks.

### Firewall Rules

**Route**: `/access-control/firewall-rules`

Centralized firewall rule management across all agents:
- View active iptables rules per agent
- Add/remove rules
- Manage chains (INPUT, FORWARD, OUTPUT)

### Access Topology

**Route**: `/access-control/access-topology`

Visual network topology showing:
- Agent interconnections
- Network assignments
- Traffic flow paths
- Access control boundaries
