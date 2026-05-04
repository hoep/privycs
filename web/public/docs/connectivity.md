# Connectivity & Routing

[Back to Index](README.md) | [VPN Guides](vpn-wireguard.md) | [Web Access](web-access.md)

---

## Overview

The Connectivity section manages your network definitions, routing rules, DNS configuration, and service discovery. Navigate to **Connectivity** in the sidebar.

---

## Networks

**Route**: Connectivity > Networks

Networks are named CIDR ranges that represent your physical or virtual network segments. They are building blocks for routing templates, access control, and service discovery.

### Creating a Network

1. Click **Add Network**
2. Fill in:

| Field | What to enter | Required | Notes |
|-------|--------------|----------|-------|
| **Network Name** | Descriptive name | Yes | E.g., "Corporate LAN", "Development Servers" |
| **Network CIDR** | IP range in CIDR notation | Yes | E.g., `10.0.1.0/24` or `2001:db8::/32`. Validated in real-time |
| **Network Type** | Category | Yes | Datacenter, Office, Remote Office, Cloud VPC, VPN Subnet, Management, DMZ, Customer Network, Partner Network, Other |
| **Location** | Physical location | No | E.g., "Headquarters - Floor 3" |
| **Description** | Additional info | No | What this network is used for |
| **VLAN ID** | VLAN tag (1-4094) | No | Leave empty if not using VLAN tagging |
| **Active** | Enable/disable | Yes | Inactive networks are excluded from routing |

### Network Groups

**Route**: Connectivity > Network Groups

Group related networks together for bulk operations:
- Apply routing templates to groups instead of individual networks
- Assign access control by group
- Organize networks logically (e.g., "Production Networks", "Development Networks")

---

## Route Templates

**Route**: Connectivity > Route Templates

Templates define reusable routing configurations that can be applied to agents or agent groups.

### When to Use Templates

- You have multiple sites that need the same routing rules
- You want to standardize routing across your organization
- You need to quickly apply consistent routing to new sites

### Creating a Template

Define a set of routes with destination networks, target interfaces, priorities, and actions (route, block, redirect).

---

## Agent Groups

**Route**: Connectivity > Agent Groups

Group agents (sites) for bulk operations:
- Apply route templates to all agents in a group simultaneously
- Organize sites by region, function, or security level
- Simplify management of large deployments

---

## Route Assignments

**Route**: Connectivity > Assignments

This is where you connect route templates to agents or agent groups. Create an assignment to deploy a routing template across your infrastructure.

### Assignment Flow

1. Create your networks in the catalog
2. Define route templates using those networks
3. Group agents if needed
4. Create assignments linking templates to agents/groups
5. The gateway automatically pushes routes to agents

---

## Domain-Based Routing

**Route**: Connectivity > Domain Routing

Route traffic to different VPN exits based on the destination domain. This is powerful for geo-routing (e.g., US streaming through a US exit, EU banking through an EU exit).

### How It Works

1. You define rules like "route `*.netflix.com` through Exit-US"
2. The agent resolves the domain pattern to IP addresses
3. IP-based routing rules are applied in the kernel
4. DNS resolution refreshes every 60 seconds to handle CDN IP changes
5. **Learned IPs** are persisted across agent restarts so an agent that
   reboots restores its routing rules immediately, without waiting for
   the next DNS refresh cycle to repopulate them

### Creating a Domain Routing Rule

| Field | What to enter | Notes |
|-------|--------------|-------|
| **Name** | Rule name | E.g., "US Streaming" |
| **Domain** | Domain pattern | `*.netflix.com`, `*.hulu.com`, or exact domain |
| **Target Interface** | VPN exit to route through | Select from your interfaces |
| **Priority** | Rule evaluation order | Higher priority rules take precedence |
| **Action** | What to do | Route (send through VPN), Block (drop), Redirect |
| **Enabled** | Active toggle | Disable without deleting |

### Built-in Templates

To save you from typing dozens of patterns by hand, the page ships
with curated templates for popular ecosystems. Click **Add from
Template** in the top bar of the Domain Routing page to pick one:

| Template | Coverage |
|---|---|
| **Streaming — Global** | Netflix, Hulu, Disney+, Prime Video, HBO Max, Paramount+, Peacock |
| **Streaming — China** | Bilibili, iQiyi, Youku, Tencent Video, Mango TV |
| **Social & Messaging — Global** | Facebook, Instagram, X (Twitter), WhatsApp, Telegram |
| **Social & Messaging — China** | Weibo (`*.weibo.com`, `*.weibo.cn`), Weixin / WeChat (`*.weixin.qq.com`, `*.wechat.com`), QQ |
| **Payments — China** | Alipay (`*.alipay.com`, `*.alipayobjects.com`, `*.alipaylog.com`), UnionPay |
| **E-Commerce — China** | Taobao (`*.taobao.com`, `*.tmall.com`, `*.alicdn.com`), JD, Pinduoduo |
| **Banking & Finance — EU** | Common EU banking and brokerage domains |
| **Cloud & Productivity** | Google Workspace, Microsoft 365, AWS Console, GCP Console |

The China templates are particularly useful when an exit point in
mainland China is required for app login flows that geofence on
client IP — Alipay, WeChat, Weibo and Taobao all enforce this in at
least some flows. Selecting the template populates the rules table
with the domain patterns; you still pick the target interface.

### Testing Domain Routing

Before deploying, you can test your rules:

1. Click **Test** on the domain routing page
2. The system resolves domains and shows which exit each would route through
3. Results stream in real-time with pass/fail status

The test view has been polished for mobile in v0.8.1.146; on small
screens result rows stack vertically and the action buttons collapse
into an overflow menu so the page stays usable on a phone.

### IPv6 and DNS Hardening

Domain routing handles IPv4 and IPv6 destinations through the same
rule set. The IPv6 path uses `ip6tables` DNAT rules and a parallel
set of `ip -6 rule` entries; if a domain resolves to both A and AAAA
records, both routes are installed.

The agent also installs **DNS firewall protection** alongside the
routing rules so the gateway's resolver does not become an open
recursive resolver on the public internet. INPUT chain rules accept
queries from `127.0.0.0/8` and `10.0.0.0/8` and drop everything
else. The protection is re-applied on every domain-routing sync, so
manual iptables flushes are restored automatically.

---

## Service Discovery

**Route**: Connectivity > Services

Register internal services for automatic DNS resolution and health monitoring.

### Why Use Service Discovery

When you register a service:
- It gets a DNS entry (e.g., `gitlab.privycs.internal`) that VPN clients can resolve
- Health checks monitor if the service is available
- The service appears in your service catalog for documentation

### Registering a Service

1. Click **Add Service**
2. Fill in:

| Field | What to enter | Required | Notes |
|-------|--------------|----------|-------|
| **Network** | Which network this service belongs to | Yes | Select from your network catalog |
| **Service Name** | Display name | Yes | E.g., "GitLab", "Grafana" |
| **Protocol** | Service protocol | Yes | TCP, UDP, HTTP, HTTPS, or gRPC |
| **Internal IP** | Service IP address | Yes | E.g., `10.0.1.50` |
| **Port** | Service port | Yes | 1-65535, with up/down spinner buttons |
| **DNS Name** | Hostname + domain suffix | Yes | Hostname (left) + suffix dropdown (right). Shows computed FQDN preview. E.g., "gitlab" + ".privycs.internal" = `gitlab.privycs.internal` |
| **Description** | Service description | No | What this service does |
| **Health Check Type** | Monitoring method | No | See Health Checks below |
| **Health Check Interval** | Check frequency | No | 15s, 30s, 1m, or 5m (default: 30s) |
| **Health Check Path** | URL path for HTTP checks | Conditional | Only shown for HTTP/HTTPS check types. E.g., `/healthz` |
| **Tags** | Categorization | No | Comma-separated. E.g., "production, critical" |

### Health Check Types

| Type | How it works | When to use |
|------|-------------|-------------|
| **None** | No health checking | Services that don't support checks |
| **TCP Port** | Attempts TCP connection | Any TCP service |
| **HTTP GET** | Sends HTTP GET, expects 2xx | Web services with health endpoints |
| **HTTPS GET** | Same but over HTTPS | HTTPS services |
| **HTTP HEAD** | Sends HTTP HEAD, expects 2xx | Lighter check for web services |
| **ICMP Ping** | Sends ICMP echo | Basic reachability check |

### Service Status Dashboard

Four stat cards show service health:
- **Total Services**: All registered services
- **Healthy** (green): Passing health checks
- **Unhealthy** (red): Failing health checks
- **Unknown** (gray): No health check configured

Click any service to see its detail modal with full configuration, health status, and recent check history.

---

## DNS Management

**Route**: Settings > DNS

Privycs manages DNS through CoreDNS and dnsmasq working together.

### Architecture

```
VPN Client DNS query -> dnsmasq (port 53)
    |-- Internal domain? -> CoreDNS (port 5353) -> Zone file
    |-- External domain? -> Upstream DNS (8.8.8.8, etc.)
    |-- iOS DoT query? -> CoreDNS (port 853) -> Forward to dnsmasq
```

### Configuring DNS

#### Domain Suffixes

| What to configure | Where | Notes |
|-------------------|-------|-------|
| **Primary domain suffix** | First entry in the list | E.g., `privycs.internal`. Used as default for service discovery |
| **Additional suffixes** | Add via text input | For multi-tenant or multiple VPN domains |

#### Upstream Forwarders

| Field | Default | Notes |
|-------|---------|-------|
| **Primary Forwarder** | `10.100.10.8` or `8.8.8.8` | DNS server for external queries |
| **Secondary Forwarder** | `10.100.11.8` or `8.8.4.4` | Fallback DNS server |

#### CoreDNS Settings

| Setting | Options | Notes |
|---------|---------|-------|
| **DNS Port** | Default: 53 | Port CoreDNS listens on |
| **Bind Mode** | Internal IPs Only (recommended), Localhost Only, Namespace VETHs, All Interfaces | "All Interfaces" is a security risk (open resolver) |
| **Upstream Forwarding** | On/Off | Forward non-internal queries to upstream |

### DNS Security

Privycs automatically protects your DNS:
- **Firewall rules** block external access to port 53 (only VPN subnets and localhost allowed)
- **iOS DNS auto-upgrade blocking**: Prevents iOS from bypassing VPN DNS via encrypted DNS discovery
- Both are applied automatically on agent startup

### SSL Trust Packages

For internal certificate trust, download platform-specific trust packages:

| Platform | Format | How to use |
|----------|--------|-----------|
| **iOS/macOS** | `.mobileconfig` | Install as profile |
| **Windows** | `.cmd` | Run as administrator |
| **Linux** | `.sh` | Run with sudo |
| **Android** | `.crt` | Install in system certificates |
| **CA Certificate** | `.pem` | Manual installation |

---

## Site-to-Site Connectivity

See [Site-to-Site & Unified Views](vpn-unified.md) for the Quick S2S Wizard documentation.

---

## NAT Traversal

**Route**: Settings > NAT Traversal

For VPN connections through restrictive NATs/firewalls.

### STUN Server

| Setting | Default | What it does |
|---------|---------|-------------|
| **STUN Enabled** | On | Enables NAT type detection |
| **STUN Port** | 3478 | Standard STUN port |

### TURN Relay Server

When direct UDP is impossible, traffic is relayed through the TURN server.

| Setting | Default | What it does |
|---------|---------|-------------|
| **TURN Enabled** | Off | Enable relay server |
| **Relay Port Min** | 49152 | Start of relay port range |
| **Relay Port Max** | 65535 | End of relay port range |
| **External IP** | Auto-detect | Public IP for relay addresses |
| **Max Bandwidth** | 100 Mbps | Maximum relay bandwidth |
| **Max Allocations** | 500 | Maximum concurrent relay sessions |
| **Credential TTL** | 86400s (24h) | How long TURN credentials are valid |

### TURNS (TLS Encryption)

| Setting | Default | What it does |
|---------|---------|-------------|
| **TURNS Enabled** | Off | Encrypt TURN traffic via TLS |
| **TURNS Port** | 5349 | TLS TURN port |

### Active Sessions

The settings page shows active relay sessions with:
- Client IP, agent, protocol, NAT type, relay method, traffic, duration
- Ability to close individual sessions
