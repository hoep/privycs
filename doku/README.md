# Privycs 2.0 - Enterprise VPN Management Platform

## Complete Documentation Index

Privycs is a self-hosted, enterprise-grade VPN management platform supporting WireGuard, OpenVPN, and IPSec/IKEv2 protocols with built-in threat detection, browser-based access, multi-hop overlay routing, and Zero Trust compliance. See [Platform Overview](overview.md) for a detailed description and [Competitive Analysis](competitive-analysis.md) for comparison with alternatives.

---

### Architecture & Technical Reference

| Document | Description |
|----------|-------------|
| [Platform Overview](overview.md) | What Privycs is, core value propositions, feature summary |
| [System Architecture](architecture.md) | Gateway/Agent model, WebSocket communication, database design |
| [Competitive Analysis](competitive-analysis.md) | Feature comparison vs Pangolin, Defguard, Netmaker, Tailscale |

### Backend Reference

| Document | Description |
|----------|-------------|
| [API Reference](api-reference.md) | Complete HTTP REST API (~400 endpoints) |
| [WebSocket Reference](websocket-reference.md) | All 67+ WebSocket message types, payloads, flow diagrams |
| [Database Schema](database-schema.md) | All tables, migrations, retention tiers, aggregation pipeline |
| [Agent Architecture](agent-architecture.md) | 13+ collectors, VPN protocol handlers, security services |

### Frontend Reference

| Document | Description |
|----------|-------------|
| [Frontend Pages](frontend-pages.md) | All views, routes, tabs, navigation hierarchy |
| [Frontend Components](frontend-components.md) | All 49+ dialogs/modals, reusable components, form fields |

### Feature Documentation

| Document | Description |
|----------|-------------|
| [VPN Management](vpn-management.md) | WireGuard, OpenVPN, IPSec/IKEv2 interface and peer management |
| [Security Features](security-features.md) | CrowdSec, Suricata IDS/IPS, Device Posture, Kill Switch |
| [Connectivity & Routing](connectivity-routing.md) | Domain routing, overlay multi-hop, site-to-site, DNS management |
| [Web Access](web-access.md) | Browser-based reverse proxy with Cloudflare DNS and wildcard TLS |
| [Monitoring & Analytics](monitoring-analytics.md) | Metrics pipeline, dashboards, alerting, data retention |
| [Settings & Configuration](settings-configuration.md) | All settings pages and configurable parameters |

---

### Quick Links

- **Authentication**: `POST /api/v1/auth/login` - See [API Reference](api-reference.md#authentication--authorization)
- **Agent Enrollment**: See [Agent Architecture](agent-architecture.md#startup-flow)
- **VPN Setup Wizards**: See [Frontend Components](frontend-components.md#vpn-setup-wizards)
- **Security Center**: See [Security Features](security-features.md)
- **Data Retention**: See [Monitoring & Analytics](monitoring-analytics.md#data-retention)
