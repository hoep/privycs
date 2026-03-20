# Privycs 2.0 - Platform Overview

[Back to Index](README.md) | [Architecture](architecture.md) | [Competitive Analysis](competitive-analysis.md)

---

## What is Privycs?

Privycs is a **self-hosted, enterprise-grade VPN management platform** that provides centralized control over multi-protocol VPN infrastructure with built-in security monitoring, Zero Trust compliance, and browser-based access. It runs on bare-metal Linux servers and manages VPN connections across distributed sites through a gateway-agent architecture.

Unlike cloud-dependent solutions, Privycs gives organizations **full sovereignty** over their network infrastructure while delivering feature parity with commercial VPN management platforms.

---

## Core Value Propositions

### 1. Multi-Protocol VPN Management
Privycs is protocol-agnostic. A single dashboard manages **WireGuard**, **OpenVPN**, and **IPSec/IKEv2** interfaces, peers, and connections. Users can deploy any protocol on any site and manage them through unified views.

### 2. Privacy-First Overlay Architecture
The **Shield/Overlay** model routes client traffic through VPN exit points (commercial VPN providers or self-hosted exits) via multi-hop tunnels. Clients connect to a Privycs gateway, which routes traffic through overlay provider namespaces -- the client's real IP is never exposed to the destination.

### 3. Built-In Threat Detection
Every site can run **CrowdSec** (behavioral threat detection with community blocklists) and **Suricata** (signature-based IDS/IPS) -- deployed, configured, and monitored from the dashboard. A unified Security Center aggregates bans, alerts, and threat intelligence across all sites.

### 4. Zero Trust Compliance
**Device Posture Checks** verify that connecting devices meet security policies (firewall enabled, disk encryption, antivirus active, required software installed). Non-compliant devices can be warned, blocked, or quarantined. **Traffic Flow Logging** provides visibility into what devices are doing on the network.

### 5. Browser-Based Access (Web Access)
Internal resources can be exposed through a **reverse proxy** with Cloudflare DNS integration, wildcard TLS certificates, and cross-subdomain authentication -- no VPN client required. Users access internal services through `service.yourdomain.com` in their browser.

### 6. Self-Hosted, No Cloud Dependencies
The entire platform runs on your infrastructure. No SaaS subscriptions, no cloud accounts, no data leaving your network. All data is stored in a local PostgreSQL database with configurable retention policies.

---

## Feature Summary

### VPN Infrastructure
- **WireGuard**: Full interface lifecycle, peer management, key generation, QR codes, client config export, overlay exit points, split/full tunnel modes
- **OpenVPN**: Server/client management, PKI (CA, certificates, CRL), .ovpn profile generation, overlay exits, client templates
- **IPSec/IKEv2**: Road warrior, site-to-site, overlay modes, strongSwan integration, EAP authentication, mobile profiles (iOS/Android mobileconfig)
- **Unified Views**: Protocol-agnostic interface and connection management across all three protocols
- **Site-to-Site Wizard**: One-click VPN tunnel between any two sites with automatic key exchange and peer configuration

### Overlay & Multi-Hop
- **VPN Provider Integration**: Import WireGuard or OpenVPN provider configs and route client traffic through them
- **Network Namespace Isolation**: Each overlay exit runs in its own Linux network namespace for traffic isolation
- **Round-Robin Exit Rotation**: Automatic rotation across multiple exit points
- **Active Shields Visualization**: Real-time geographic map of client-to-exit connections with bandwidth and latency metrics
- **Bypass Networks**: Configurable networks that skip the VPN tunnel (e.g., local LAN)

### Security
- **CrowdSec Integration**: Automated deployment, community blocklist subscriptions, behavioral detection, IP ban management, decision history with threat domain classification
- **Suricata IDS/IPS**: Automated deployment, ruleset management, real-time alert streaming, HOME_NET configuration
- **Device Posture Policies**: Configurable compliance rules (OS version, firewall, encryption, antivirus, installed software), enforcement actions (warn/block/quarantine), compliance dashboard
- **Traffic Flow Logging**: Conntrack-based connection tracking with 4-tier timeseries aggregation, per-agent filtering, protocol analysis
- **Kill Switch**: Network isolation mode that blocks all traffic except VPN
- **Firewall Management**: iptables rule viewing and management per site

### Connectivity & Routing
- **Domain-Based Routing**: Route traffic to specific VPN exits based on destination domain
- **Network Catalog**: Define, group, and assign networks across your infrastructure
- **Route Templates**: Reusable routing configurations for consistent deployment
- **Agent Groups**: Group sites for bulk operations
- **Service Discovery**: Register internal services with automatic DNS and health checking
- **DNS Management**: CoreDNS integration, split DNS, DNS-over-TLS for iOS, dnsmasq forwarding

### Web Access (Reverse Proxy)
- **Cloudflare DNS Integration**: Automatic subdomain creation via Cloudflare API
- **Wildcard TLS**: Automatic certificate generation for `*.yourdomain.com`
- **Per-Resource Health Checks**: Configurable intervals and check types (TCP, HTTP, HTTPS, ICMP)
- **Authentication**: Cross-subdomain auth supporting all login methods (password, OAuth, passkey, MFA)
- **Resource Management**: Enable/disable, custom headers, host preservation

### Monitoring & Analytics
- **Real-Time Dashboard**: Site health, VPN status, traffic metrics, alert counts
- **Per-Site Monitoring**: CPU, memory, disk, network metrics with historical charts
- **VPN Analytics**: Bandwidth, latency, packet loss, peer uptime heatmaps, handshake distribution
- **Security Analytics**: Threat trends, ban history, IDS alert patterns, geographic distribution
- **Fragmentation Monitoring**: IP fragmentation detection and MTU optimization
- **4-Tier Data Retention**: Raw (6h) -> 1min (7d) -> 5min (30d) -> hourly (365d) with configurable presets

### User & Access Management
- **Multi-Auth**: Email/password, OAuth (Google, GitHub, Microsoft), WebAuthn/Passkeys, TOTP MFA
- **User Groups**: Role-based grouping with per-group access policies
- **Device Management**: Device enrollment, tracking, and compliance
- **Access Control Matrix**: Visual network access grants between users/groups and resources

### Administration
- **Agent Enrollment**: Token-based agent registration with QR codes and install commands
- **Agent Binary Updates**: Push new agent versions from the dashboard
- **Agent Backup/Restore**: Configuration backup and restore via WebSocket
- **Configuration Drift Detection**: Automatic detection when agent config diverges from expected state
- **SSL/TLS Management**: Certificate lifecycle management
- **Data Retention Settings**: Preset-based or custom retention policies per metric type
- **Notification System**: Configurable thresholds with Pushover and email integrations
- **Maintenance Tools**: Database maintenance, aggregation job management, subnet calculator

---

## Technology Stack

| Layer | Technology |
|-------|-----------|
| **Backend (Gateway)** | Go 1.23+, gorilla/mux, gorilla/websocket, PostgreSQL |
| **Backend (Agent)** | Go 1.23+, WireGuard (wg-quick), OpenVPN, strongSwan (swanctl), iptables, CoreDNS, dnsmasq |
| **Frontend** | Vue 3.4+ (Composition API), TypeScript, Tailwind CSS, HeadlessUI, Heroicons, ECharts |
| **Database** | PostgreSQL 16+ with pg_cron for scheduled jobs |
| **Security** | CrowdSec, Suricata, Let's Encrypt/Cloudflare TLS |
| **Protocols** | WireGuard, OpenVPN, IPSec/IKEv2 (strongSwan), DNS-over-TLS |

---

## Deployment Model

Privycs uses a **hub-and-spoke architecture**:

- **Gateway**: Central management server running the API, WebSocket hub, frontend, and PostgreSQL database
- **Agents**: Lightweight Go binaries running on each VPN site, connecting to the gateway via persistent WebSocket

Agents are enrolled via tokens, authenticate over TLS WebSocket, and receive all configuration remotely. They report metrics, security events, and connection state back to the gateway in real time.

See [System Architecture](architecture.md) for detailed technical documentation.
