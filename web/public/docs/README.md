# Privycs - Administrator Guide

## Documentation Index

Welcome to the Privycs administrator documentation. This guide covers everything you need to configure, manage, and operate your VPN infrastructure.

---

### Getting Started

| Guide | What you will learn |
|-------|---------------------|
| [Platform Overview](overview.md) | What Privycs is, key features, and how it compares to alternatives |
| [Getting Started](getting-started.md) | First login, understanding the dashboard, enrolling your first site |

### VPN Configuration

| Guide | What you will learn |
|-------|---------------------|
| [WireGuard Guide](vpn-wireguard.md) | Create interfaces, add peers, generate keys, configure split tunnels, download client configs |
| [OpenVPN Guide](vpn-openvpn.md) | Set up servers, manage PKI certificates, provision clients, export .ovpn profiles |
| [IPSec/IKEv2 Guide](vpn-ipsec.md) | Configure road warrior VPN, site-to-site tunnels, create iOS/Android mobile profiles |
| [Site-to-Site & Unified Views](vpn-unified.md) | Use the Quick S2S Wizard, work with protocol-agnostic views, manage certificates |

### Privacy & Overlay Routing

| Guide | What you will learn |
|-------|---------------------|
| [Privacy Overlay Guide](overlay-privacy.md) | Route client traffic through VPN providers, import configs, manage exit points |

### Security & Compliance

| Guide | What you will learn |
|-------|---------------------|
| [Security Center](security-center.md) | Monitor bans, investigate intrusion alerts, review audit logs, analyze threat geography |
| [CrowdSec & Suricata](security-deployment.md) | Deploy, configure, and manage threat detection on your sites |
| [Device Posture & Traffic Flows](compliance.md) | Create compliance policies, enforce device security, analyze network traffic |

### Network & Connectivity

| Guide | What you will learn |
|-------|---------------------|
| [Connectivity & Routing](connectivity.md) | Define networks, set up domain-based routing, configure DNS, register services |
| [Web Access](web-access.md) | Expose internal resources through the browser without requiring a VPN client |

### Users & Access Control

| Guide | What you will learn |
|-------|---------------------|
| [Users & Access Control](users-access.md) | Manage users, groups, devices, assign access permissions, configure firewall rules |

### Monitoring & Maintenance

| Guide | What you will learn |
|-------|---------------------|
| [Monitoring & Analytics](monitoring.md) | Read dashboards, configure alerts, understand data retention, use analytics |

### Desktop VPN Client

| Guide | What you will learn |
|-------|---------------------|
| [Desktop Client Guide](desktop-client.md) | Install the cross-platform VPN client for Windows, macOS, and Linux -- import configs, switch protocols, manage connections |

### Mobile VPN Client

| Guide | What you will learn |
|-------|---------------------|
| [Android Client Guide](android-client.md) | Install the Android app -- four protocols, Connect-on-Demand by Wi-Fi, VPN pools, widgets and a kill switch |
| [iOS Client Guide](ios-client.md) | Install the iPhone & iPad app -- four protocols on Apple NetworkExtension, on-demand rules, VPN pools and encrypted cross-platform backup |

### System Settings

| Guide | What you will learn |
|-------|---------------------|
| [Settings Reference](settings.md) | Configure SSL, OAuth, email, DNS, data retention, threat intelligence, and more |

### Technical Reference

| Guide | What you will learn |
|-------|---------------------|
| [Architecture](tech-architecture.md) | Gateway, agent, frontend, and WebSocket architecture |
| [Gateway](tech-gateway.md) | HTTP API server, middleware, route registration |
| [Agent](tech-agent.md) | WebSocket agent, system commands, protocol handlers |
| [Database](tech-database.md) | PostgreSQL schema, migrations, connection pooling |
| [WebSocket Protocol](tech-websocket.md) | Agent-gateway communication protocol |
| [Frontend](tech-frontend.md) | Vue 3, Pinia stores, API client |
| [Connect Client](tech-connect.md) | Privycs Connect CLI architecture |
| [API Authentication](tech-api-auth.md) | JWT tokens, httpOnly cookies, API keys, CSRF |

### API Reference

| Guide | Endpoints |
|-------|-----------|
| [Authentication API](api-authentication.md) | Login, logout, token refresh, MFA, passkeys |
| [WireGuard API](api-wireguard.md) | Interfaces, peers, keys, status, sync |
| [OpenVPN API](api-openvpn.md) | Interfaces, clients, certificates, CAs |
| [IPSec API](api-ipsec.md) | Interfaces, connections, certificates, profiles |
| [Unified VPN API](api-vpn-unified.md) | Protocol-agnostic interfaces, connections, exits |
| [Security API](api-security.md) | CrowdSec, Suricata, threat intel, bans |
| [Users API](api-users.md) | User management, groups, roles, MFA |
| [System API](api-system.md) | Agents, settings, metrics, alerts, backup |
| [Connectivity API](api-connectivity.md) | Networks, DNS, domain routing, firewall |
| [Overlay API](api-overlay.md) | Providers, exits, shields, routing policies |
| [Web Access API](api-web-access.md) | Domains, resources, certificates, health checks |
| [Tools API](api-tools.md) | Cloud IP ranges, M365 endpoints, MTU discovery |
| [Connect API](api-connect.md) | Enrollment tokens, client enrollment, QR codes |

### Reference

| Guide | What you will learn |
|-------|---------------------|
| [Changelog](changelog.md) | Version history with all changes, fixes, and new features |
| [Competitive Analysis](competitive-analysis.md) | How Privycs compares to Pangolin, Defguard, Netmaker, and Tailscale |
