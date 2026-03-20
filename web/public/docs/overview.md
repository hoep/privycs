# Platform Overview

[Back to Index](README.md) | [Getting Started](getting-started.md) | [Competitive Analysis](competitive-analysis.md)

---

## What is Privycs?

Privycs is a **self-hosted VPN management platform** that lets you manage WireGuard, OpenVPN, and IPSec/IKEv2 connections across multiple sites from a single web interface. It runs entirely on your own infrastructure -- no cloud accounts, no SaaS subscriptions, no data leaving your network.

You install a lightweight **agent** on each VPN site. All agents connect back to a central **gateway** over a persistent encrypted WebSocket. From the gateway's web interface, you configure VPN interfaces, manage peers, monitor security events, and enforce compliance policies across your entire infrastructure.

---

## Who Is Privycs For?

- **IT administrators** managing VPN infrastructure across multiple locations
- **MSPs** providing managed VPN services to clients
- **Organizations** that need multi-protocol VPN support (WireGuard + OpenVPN + IPSec)
- **Privacy-conscious teams** that want to route traffic through VPN provider exits
- **Compliance teams** that need device posture checks and traffic flow logging

---

## Key Features at a Glance

### Multi-Protocol VPN
Manage **WireGuard**, **OpenVPN**, and **IPSec/IKEv2** from one dashboard. Create interfaces, add peers, generate keys, export client configurations. Switch protocols per site as needed. See [WireGuard Guide](vpn-wireguard.md), [OpenVPN Guide](vpn-openvpn.md), [IPSec Guide](vpn-ipsec.md).

### Privacy Overlay Routing
Route client VPN traffic through external VPN providers (Mullvad, ProtonVPN, etc.) for privacy. Each provider runs in an isolated Linux network namespace. Your clients connect to your Privycs gateway, and their traffic exits through the provider -- the client's real IP is never exposed. See [Privacy Overlay Guide](overlay-privacy.md).

### Threat Detection
Deploy **CrowdSec** (behavioral analysis, community blocklists) and **Suricata** (signature-based IDS/IPS) on any site with one click. Monitor bans, alerts, and threat intelligence from a unified Security Center. See [Security Deployment](security-deployment.md) and [Security Center](security-center.md).

### Device Posture Compliance
Define policies that check whether connecting devices have their firewall enabled, disk encryption on, antivirus running, and required software installed. Non-compliant devices can be warned, blocked from VPN traffic, or quarantined to limited access. See [Device Posture & Traffic Flows](compliance.md).

### Browser-Based Access (Web Access)
Expose internal resources (GitLab, Grafana, internal tools) through `service.yourdomain.com` with automatic Cloudflare DNS and wildcard TLS -- no VPN client needed. Users authenticate once and access all authorized resources. See [Web Access](web-access.md).

### Site-to-Site Connectivity
Connect any two sites with a WireGuard tunnel in seconds using the Quick S2S Wizard. Select two agents, choose networks to share, click deploy. See [Site-to-Site](vpn-unified.md).

### Monitoring & Analytics
Real-time dashboards show site health, VPN connections, bandwidth, latency, and security events. Drill into per-site metrics or analyze trends across your infrastructure. Data is automatically aggregated across 4 tiers for storage efficiency. See [Monitoring & Analytics](monitoring.md).

### Network Management
Define networks, create routing templates, configure domain-based routing (route traffic to different VPN exits based on destination domain), register internal services with automatic DNS. See [Connectivity & Routing](connectivity.md).

### User & Access Management
Manage user accounts with multiple authentication methods (password, OAuth, WebAuthn/Passkeys, TOTP MFA). Define user groups, assign access to networks and resources, manage per-site firewall rules. See [Users & Access Control](users-access.md).

---

## How It Works

```
Your Browser
    |
    v
Privycs Gateway (web UI + API + WebSocket hub)
    |               |              |
    v               v              v
Agent Site A    Agent Site B    Agent Site C
(WireGuard)     (OpenVPN)      (IPSec)
```

1. **Gateway**: Central server running the web interface, API, and database (PostgreSQL)
2. **Agents**: Lightweight binaries on each VPN site, connected via encrypted WebSocket
3. **Configuration flows down**: You configure in the web UI, changes push to agents automatically
4. **Metrics flow up**: Agents report health, metrics, and security events back to the gateway

All agent communication is encrypted (TLS 1.3+). Agents auto-reconnect if the connection drops.

---

## Technology Stack

| Component | Technology |
|-----------|-----------|
| Gateway | Go, PostgreSQL, gorilla/mux |
| Agent | Go (single binary per site) |
| Frontend | Vue 3, TypeScript, Tailwind CSS, HeadlessUI |
| VPN | WireGuard, OpenVPN, strongSwan (IPSec) |
| Security | CrowdSec, Suricata |
| DNS | CoreDNS, dnsmasq |

---

## Self-Hosting Requirements

- Linux server for the gateway (Ubuntu 22.04+ or Debian 12+ recommended)
- Linux servers for each agent/site
- PostgreSQL 16+ database
- Outbound internet for Cloudflare DNS (Web Access) and threat feed updates (optional)

For feature comparison with alternatives, see [Competitive Analysis](competitive-analysis.md).
